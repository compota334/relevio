package archive

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"filippo.io/age"

	"github.com/compota334/relevio/internal/base"
)

// A bundle is one session: a tar of MANIFEST, <id>.jsonl and what is in <id>/,
// compressed with gzip and encrypted with age.

const manifestHeader = "relevio-archive-manifest " + formatNumber

// snapshot is what a transcript and its side folder look like right now. Two that
// are equal, before and after, mean nothing was written meanwhile.
type snapshot struct {
	bytes, mtime int64
	files        int // in the side folder
	newest       int64
}

func (a *archive) snapshot(folder, id string) (snapshot, error) {
	info, err := os.Lstat(a.projects + "/" + folder + "/" + id + ".jsonl")
	if err != nil {
		return snapshot{}, err
	}
	s := snapshot{bytes: info.Size(), mtime: info.ModTime().Unix()}
	err = filesUnder(a.projects+"/"+folder+"/"+id, func(_ string, info fs.FileInfo) error {
		s.files++
		s.newest = max(s.newest, info.ModTime().Unix())
		return nil
	})
	return s, err
}

// errChanging is a session that was written to while it was being archived.
var errChanging = errors.New("changed while archiving, deferred")

// member is one file of a bundle.
type member struct {
	name string // inside the tar, with slashes
	path string
	size int64
	sha  string
}

// writeBundle packs a session and returns its row for the index.
func (a *archive) writeBundle(folder, id string) (row, error) {
	src, dst := a.projects+"/"+folder, a.home+"/archive/"+folder
	before, err := a.snapshot(folder, id)
	if err != nil {
		return row{}, err
	}
	members := []member{{name: id + ".jsonl", path: src + "/" + id + ".jsonl"}}
	// Regular files only: a link in the side folder is not archived.
	err = filesUnder(src+"/"+id, func(p string, _ fs.FileInfo) error {
		members = append(members, member{name: strings.TrimPrefix(p, base.Slash(src)+"/"), path: p})
		return nil
	})
	if err != nil {
		return row{}, err
	}
	var about facts
	for i := range members {
		m := &members[i]
		if strings.ContainsAny(m.name, "\t\n\r") {
			return row{}, fmt.Errorf("a file name in session %s holds a tab or a line break", id)
		}
		var watch *facts
		if i == 0 {
			watch = &about
		}
		if m.size, m.sha, err = hashFile(m.path, watch); err != nil {
			return row{}, err
		}
	}
	now := utcISO()
	var manifest bytes.Buffer
	fmt.Fprintf(&manifest, "%s\nsession %s\nfolder %s\ncwd %s\ncc_version %s\nrelevio_version %s\narchived_at %s\ncontainer tar\ncompression gzip\nencryption age-v1\n",
		manifestHeader, id, folder, field(about.cwd), field(about.version), base.Version, now)
	for _, m := range members {
		fmt.Fprintf(&manifest, "file %s %d %s\n", m.sha, m.size, m.name)
	}
	to, err := a.recipients(a.keyFile("recipients.txt"))
	if err != nil {
		return row{}, err
	}
	if err := privateDir(dst); err != nil {
		return row{}, err
	}
	file := dst + "/" + id + ".tgz.age"
	err = writeWith(file, func(w io.Writer) error {
		if err := pack(w, to, manifest.Bytes(), members); err != nil {
			return err
		}
		// Checked before the rename: until then, the previous bundle stands.
		if after, err := a.snapshot(folder, id); err != nil || after != before {
			return errChanging
		}
		return nil
	})
	if err != nil {
		return row{}, err
	}
	return row{"active", id, field(folder), field(about.cwd), field(about.version),
		strconv.FormatInt(before.bytes, 10), members[0].sha, strconv.FormatInt(before.mtime, 10), strconv.Itoa(len(members)),
		id + ".tgz.age", strconv.FormatInt(size(file), 10), now}, nil
}

func pack(w io.Writer, to []age.Recipient, manifest []byte, members []member) error {
	sealed, err := age.Encrypt(w, to...)
	if err != nil {
		return err
	}
	zipped, _ := gzip.NewWriterLevel(sealed, 6)
	t := tar.NewWriter(zipped)
	err = t.WriteHeader(&tar.Header{Name: "MANIFEST", Mode: 0o600, Size: int64(len(manifest))})
	if err == nil {
		_, err = t.Write(manifest)
	}
	for _, m := range members {
		if err == nil {
			err = packFile(t, m)
		}
	}
	for _, c := range []io.Closer{t, zipped, sealed} {
		if closed := c.Close(); err == nil {
			err = closed
		}
	}
	return err
}

func packFile(t *tar.Writer, m member) error {
	f, err := os.Open(m.path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if err := t.WriteHeader(&tar.Header{Name: m.name, Mode: int64(info.Mode().Perm() &^ 0o077), Size: m.size, ModTime: info.ModTime()}); err != nil {
		return err
	}
	// The bytes that go in are the ones the manifest has the hash of, or none do.
	h := sha256.New()
	n, err := io.CopyN(io.MultiWriter(t, h), f, m.size)
	if err == io.EOF || err == nil && (n != m.size || hex.EncodeToString(h.Sum(nil)) != m.sha) {
		return errChanging
	}
	return err
}

// facts are what a transcript says about itself.
type facts struct{ cwd, version string }

// hashFile reads a file once: its size, its hash and, when asked, its facts.
func hashFile(file string, about *facts) (int64, string, error) {
	f, err := os.Open(file)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	h := sha256.New()
	var in io.Reader = io.TeeReader(f, h)
	var n int64
	if about == nil {
		n, err = io.Copy(io.Discard, in)
	} else {
		n, err = about.read(in)
	}
	return n, hex.EncodeToString(h.Sum(nil)), err
}

var (
	cwdMark     = []byte(`"cwd":`)
	versionMark = []byte(`"version":"`)
)

// read takes the folder from the first line that names one, and Claude Code's
// version from the last line that does.
func (a *facts) read(in io.Reader) (int64, error) {
	lines := bufio.NewReaderSize(in, 1<<20)
	var n int64
	asked := false
	for {
		line, err := lines.ReadBytes('\n')
		n += int64(len(line))
		if !asked && bytes.Contains(line, cwdMark) {
			a.cwd, asked = cwdIn(line), true
		}
		if i := bytes.LastIndex(line, versionMark); i >= 0 {
			if v, _, ok := bytes.Cut(line[i+len(versionMark):], []byte(`"`)); ok {
				a.version = string(v)
			}
		}
		if err == io.EOF {
			return n, nil
		}
		if err != nil {
			return n, err
		}
	}
}

// firstCwd is the folder a transcript names, reading no further than it has to.
func firstCwd(file string) string {
	f, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer f.Close()
	lines := bufio.NewReaderSize(f, 1<<16)
	for {
		line, err := lines.ReadBytes('\n')
		if bytes.Contains(line, cwdMark) {
			return cwdIn(line)
		}
		if err != nil {
			return ""
		}
	}
}

func cwdIn(line []byte) string {
	var record struct {
		Cwd *string `json:"cwd"`
	}
	if json.Unmarshal(line, &record) != nil || record.Cwd == nil {
		return ""
	}
	return *record.Cwd
}

// prefixHash is the hash of the first n bytes of a file, "" when it is shorter.
func prefixHash(file string, n int64) string {
	f, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.CopyN(h, f, n); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

func fileHash(file string) string {
	_, sum, err := hashFile(file, nil)
	if err != nil {
		return ""
	}
	return sum
}

// --- opening one ---

var (
	errKey     = errors.New("the key does not open it")
	errDamaged = errors.New("it is damaged")
)

// eachEntry decrypts a tar.gz.age file and calls do for each thing in it, with
// nothing written to disk. errKey and errDamaged tell why it could not.
func eachEntry(file string, key age.Identity, do func(*tar.Header, io.Reader) error) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	open, err := age.Decrypt(f, key)
	if err != nil {
		return errKey
	}
	plain, err := gzip.NewReader(open)
	if err != nil {
		return errDamaged
	}
	t := tar.NewReader(plain)
	for {
		h, err := t.Next()
		if err == io.EOF {
			// The rest is padding, but reading it proves the last bytes too.
			if _, err := io.Copy(io.Discard, plain); err != nil {
				return errDamaged
			}
			return nil
		}
		if err != nil {
			return errDamaged
		}
		if err := do(h, t); err != nil {
			return err
		}
	}
}

// entryKind sorts what a tar may hold: a file, a folder, or something that has no
// place in relevio's.
func entryKind(h *tar.Header) byte {
	switch h.Typeflag {
	case tar.TypeReg:
		return 'f'
	case tar.TypeDir:
		return 'd'
	}
	return '?'
}

// sessionEntry accepts only the names a bundle of that session may hold.
func sessionEntry(name, id string) bool {
	return name == "MANIFEST" || name == id+".jsonl" || name == id+"/" || strings.HasPrefix(name, id+"/")
}

// escapes says whether a name inside a tar could leave the folder it is unpacked
// in, here or on Windows, where a backslash and a colon mean something too.
func escapes(name string) bool {
	return path.IsAbs(name) || slices.Contains(strings.Split(name, "/"), "..") ||
		base.OnWindows && (strings.ContainsAny(name, `\:`) || !filepath.IsLocal(name))
}
