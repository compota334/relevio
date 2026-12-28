package archive

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/compota334/relevio/internal/base"
)

// The records are tab-separated lines, and NO FIELD IS EVER EMPTY: one with
// nothing to say holds base.None. The bash versions of relevio read a run of
// tabs as one, and an archive has to go on working with them.
const (
	indexHeader = "#relevio-archive-index\t1"
	copyHeader  = "#relevio-remote\t1"
	stampHeader = "#relevio-stamps\t1"
)

// row is one bundle in index.tsv.
type row [12]string

// The columns of a row. state is active, deleted-in-claude or superseded (an
// older generation).
const (
	colState = iota
	colID
	colFolder
	colCwd
	colVersion
	colBytes // of the transcript, as its sha and its mtime
	colSha
	colMtime
	colFiles
	colBundle
	colBundleBytes
	colAt
)

func (r row) current() bool { return r[colState] == "active" || r[colState] == "deleted-in-claude" }
func (r row) key() string   { return r[colFolder] + "/" + r[colID] }
func (r row) path() string  { return r[colFolder] + "/" + r[colBundle] }

const (
	uuid       = `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`
	generation = `(\.[0-9]{8}T[0-9]{6}Z|\.orphan-[0-9]{8}T[0-9]{6}Z)?`
)

var (
	sessionID = pattern(`^` + uuid + `$`)
	bundle    = pattern(`^(` + uuid + `)` + generation + `\.tgz\.age$`)
	digits    = pattern(`^[0-9]{1,12}$`)
	hexText   = pattern(`^[0-9a-f]+$`)
)

// pattern compiles when it is first used: this package is part of the program that
// runs on every tool call, and compiling them all at the start took a third of it.
func pattern(p string) func() *regexp.Regexp {
	return sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(p) })
}

func isNumber(s string) bool     { return digits().MatchString(s) }
func isHex(s string, n int) bool { return len(s) == n && hexText().MatchString(s) }

// isFolder accepts one plain folder name. What it accepts becomes part of a path,
// and is shown: a control character could draw a false command on the screen.
func isFolder(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.Contains(s, "/") && base.Printable(s) == s &&
		!(base.OnWindows && strings.ContainsAny(s, `\:*?"<>|`))
}

// namesFit says whether a folder and a bundle are the names this session may
// have, before either becomes part of a path that is written or removed.
func namesFit(id, folder, name string) bool {
	m := bundle().FindStringSubmatch(name)
	return isFolder(folder) && m != nil && m[1] == id
}

func orNone(s string, ok func(string) bool) bool { return s == base.None || ok(s) }

func isHash(s string) bool { return isHex(s, 64) }

// valid says whether a line is a record of that kind. age encrypts but does not
// say who wrote a file: anyone who holds the public keys, which are in the copy,
// can make a catalog that the owner's key opens. So every record is checked field
// by field before it is used in a path, a number or the config.
func valid(kind string, f []string) bool {
	switch kind {
	case "index":
		return len(f) == 12 && slices.Contains([]string{"active", "deleted-in-claude", "superseded"}, f[0]) && sessionID().MatchString(f[1]) &&
			namesFit(f[1], f[2], f[9]) && isNumber(f[5]) && isHash(f[6]) && isNumber(f[7]) && isNumber(f[8]) && isNumber(f[10])
	case "remote":
		return len(f) == 8 && isHex(f[0], 32) && isFolder(f[1]) && bundle().MatchString(f[2]) && isNumber(f[3]) && isNumber(f[4]) &&
			isHash(f[5]) && (isHex(f[6], 32) || isHex(f[6], 40))
	case "stamps":
		return len(f) == 10 && slices.Contains([]string{"pending", "stamped", "complete", "needs-key"}, f[0]) && sessionID().MatchString(f[1]) &&
			namesFit(f[1], f[2], f[3]) && orNone(f[4], isHash) && orNone(f[5], isHash) && isNumber(f[6]) &&
			orNone(f[7], isNumber) && orNone(f[8], isNumber) && isHash(f[9])
	case "forgotten":
		return sessionID().MatchString(f[0])
	case "folders":
		return len(f) >= 3 && isFolder(f[0]) && isNumber(f[2])
	}
	return false
}

// badLine is the first line of a record file that is malformed, or 0. A file with
// a header has it on its first line, already checked.
func badLine(kind string, content []byte) int {
	n := 0
	for line := range strings.Lines(string(content)) {
		n++
		if n == 1 && kind != "forgotten" && kind != "folders" {
			continue
		}
		if !valid(kind, strings.Split(strings.TrimSuffix(line, "\n"), "\t")) {
			return n
		}
	}
	return 0
}

// firstLine is the header of a record file.
func firstLine(content []byte) string {
	line, _, _ := strings.Cut(string(content), "\n")
	return line
}

// field makes a value fit a record: never empty, never two.
func field(s string) string {
	if s == "" {
		return base.None
	}
	return strings.NewReplacer("\t", "?", "\n", "?", "\r", "?").Replace(s)
}

// --- the index ---

func (a *archive) indexFile() string { return a.home + "/index.tsv" }

// readIndex is the index as it is, for whoever only shows it. Lines with fewer
// fields than a row are left out.
func (a *archive) readIndex() ([]row, error) {
	content, err := os.ReadFile(a.indexFile())
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	var rows []row
	first := true
	for line := range strings.Lines(string(content)) {
		f := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		if !first && len(f) == len(row{}) {
			rows = append(rows, row(f))
		}
		first = false
	}
	return rows, nil
}

// loadIndex reads the current sessions for a run that will archive, and refuses
// an index that is not whole.
func (a *archive) loadIndex() error {
	a.rows = map[string]row{}
	content, err := os.ReadFile(a.indexFile())
	if os.IsNotExist(err) || err == nil && len(content) == 0 {
		return writeFile(a.indexFile(), []byte(indexHeader+"\n"))
	}
	if err != nil {
		return err
	}
	if h := firstLine(content); h != indexHeader {
		return base.Failf("%s is not a format %s index (first line: '%s').", a.indexFile(), formatNumber, base.Safe(cut(h, 60)))
	}
	if n := badLine("index", content); n != 0 {
		return base.Failf("%s line %d is malformed; nothing was archived (it is checked like every record that can come back from a copy).", a.indexFile(), n)
	}
	rows, err := a.readIndex()
	for _, r := range rows {
		if r.current() {
			a.rows[r.key()] = r
		}
	}
	return err
}

// editIndex rewrites the current line of a session: change returns the line that
// takes its place, or false to drop it. add, when it is not nil, goes at the end.
// Only under the lock.
func (a *archive) editIndex(key string, change func(row) (row, bool), add *row) error {
	rows, err := a.readIndex()
	if err != nil {
		return err
	}
	delete(a.rows, key)
	kept := rows[:0]
	for _, r := range rows {
		if r.current() && r.key() == key {
			var keep bool
			if r, keep = change(r); !keep {
				continue
			}
			if r.current() {
				a.rows[key] = r
			}
		}
		kept = append(kept, r)
	}
	if add != nil {
		kept = append(kept, *add)
		a.rows[key] = *add
	}
	return a.writeIndex(kept)
}

func (a *archive) writeIndex(rows []row) error {
	var b strings.Builder
	b.WriteString(indexHeader + "\n")
	for _, r := range rows {
		b.WriteString(strings.Join(r[:], "\t") + "\n")
	}
	return writeFile(a.indexFile(), []byte(b.String()))
}

func drop(r row) (row, bool) { return r, false }

func (a *archive) loadForgotten() {
	a.forgot = map[string]bool{}
	content, _ := os.ReadFile(a.home + "/forgotten.tsv")
	for line := range strings.Lines(string(content)) {
		id, _, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		a.forgot[id] = id != ""
	}
}
