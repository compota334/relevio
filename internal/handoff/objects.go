package handoff

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// object is one thing git stores. kind is empty when git has nothing by the
// name asked for.
type object struct {
	id, kind string
	data     []byte
	tooBig   bool // a file over the limit: it was not kept
}

// objects reads any number of objects through one git process. Starting git once
// per handoff is what used to make the index take seconds, more so on Windows.
// Not safe for use from several goroutines.
type objects struct {
	dir  string
	cmd  *exec.Cmd
	in   io.WriteCloser
	out  *bufio.Reader
	seen map[string]object
}

func newObjects(dir string) *objects { return &objects{dir: dir, seen: map[string]object{}} }

// load reads every name not read before. A name is anything git resolves, with
// no line break in it.
func (o *objects) load(names []string) error {
	var missing []string
	for _, name := range names {
		if _, done := o.seen[name]; !done {
			o.seen[name] = object{} // also keeps a repeated name from being asked twice
			missing = append(missing, name)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	if o.cmd == nil {
		cmd := exec.Command("git", "cat-file", "--batch")
		cmd.Dir = o.dir
		in, err := cmd.StdinPipe()
		if err != nil {
			return err
		}
		out, err := cmd.StdoutPipe()
		if err != nil {
			return err
		}
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("git cat-file could not start: %w", err)
		}
		o.cmd, o.in, o.out = cmd, in, bufio.NewReaderSize(out, 1<<16)
	}
	// Written from the side: with many names, git would wait for its answers to
	// be read while we waited for our questions to be.
	go io.WriteString(o.in, strings.Join(missing, "\n")+"\n")
	for _, name := range missing {
		got, err := o.answer()
		if err != nil {
			return fmt.Errorf("git cat-file stopped answering: %w", err)
		}
		o.seen[name] = got
		if got.kind != "" {
			o.seen[got.id] = got
		}
	}
	return nil
}

func (o *objects) answer() (object, error) {
	line, err := o.out.ReadString('\n')
	if err != nil {
		return object{}, err
	}
	f := base.Words(line)
	// Anything else is "<name> missing" or "<name> ambiguous".
	if len(f) != 3 || !isHash(f[0]) {
		return object{}, nil
	}
	size, err := strconv.Atoi(f[2])
	if err != nil {
		return object{}, nil
	}
	if f[1] == "blob" && size > biggest {
		_, err := io.CopyN(io.Discard, o.out, int64(size)+1)
		return object{id: f[0], kind: f[1], tooBig: true}, err
	}
	data := make([]byte, size+1) // git ends each object with a line break
	if _, err := io.ReadFull(o.out, data); err != nil {
		return object{}, err
	}
	return object{id: f[0], kind: f[1], data: data[:size]}, nil
}

func (o *objects) get(name string) (object, error) {
	err := o.load([]string{name})
	return o.seen[name], err
}

// close ends the git process. On Windows a folder that some process still has open
// cannot be moved or deleted.
func (o *objects) close() {
	if o.cmd != nil {
		o.in.Close()
		_ = o.cmd.Wait()
		o.cmd = nil
	}
}

// commit is the id of the commit a name leads to, or "".
func (o *objects) commit(name string) (string, error) {
	got, err := o.get(name + "^{commit}")
	return got.id, err
}

func isHash(s string) bool {
	return (len(s) == 40 || len(s) == 64) && strings.Trim(s, "0123456789abcdef") == ""
}

// entry is one line of a folder stored in git.
type entry struct {
	name, id string
	folder   bool
	link     bool
}

// entries of a tree object: "<mode> <name>\0<raw id>", one after the other. A
// submodule is neither a file nor a folder of this repository, so it is left out.
func (o object) entries() []entry {
	var list []entry
	width := len(o.id) / 2
	for data := o.data; o.kind == "tree" && len(data) > 0; {
		mode, rest, _ := bytes.Cut(data, []byte(" "))
		name, rest, _ := bytes.Cut(rest, []byte{0})
		if len(rest) < width {
			break
		}
		if string(mode) != "160000" {
			list = append(list, entry{string(name), hex.EncodeToString(rest[:width]), string(mode) == "40000", string(mode) == "120000"})
		}
		data = rest[width:]
	}
	return list
}

// stamp is who signed a commit, and when.
type stamp struct {
	email string
	at    int64
	day   string // YYYY-MM-DD, on the clock of whoever made it
}

// signed reads the "author" or the "committer" line of a commit.
func (o object) signed(role string) stamp {
	header, _, _ := bytes.Cut(o.data, []byte("\n\n"))
	for line := range strings.Lines(string(header)) {
		rest, is := strings.CutPrefix(line, role+" ")
		open, end := strings.Index(rest, "<"), strings.LastIndex(rest, "> ")
		if !is || open < 0 || end < open {
			continue
		}
		when := base.Words(rest[end+2:])
		s := stamp{email: rest[open+1 : end]}
		if len(when) == 2 {
			s.at, _ = strconv.ParseInt(when[0], 10, 64)
			zone, _ := strconv.Atoi(when[1])
			offset := (zone/100*60 + zone%100) * 60
			s.day = time.Unix(s.at, 0).In(time.FixedZone("", offset)).Format(time.DateOnly)
		}
		return s
	}
	return stamp{}
}
