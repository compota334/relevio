package archive

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/compota334/relevio/internal/base"
)

func exists(file string) bool { _, err := os.Lstat(file); return err == nil }
func isDir(file string) bool  { info, err := os.Stat(file); return err == nil && info.IsDir() }

// isFile is about the file itself: a link to one is not one.
func isFile(file string) bool {
	info, err := os.Lstat(file)
	return err == nil && info.Mode().IsRegular()
}

// size is 0 for a file that is not there.
func size(file string) int64 {
	info, err := os.Stat(file)
	if err != nil {
		return 0
	}
	return info.Size()
}

func remove(file string) error {
	if err := os.Remove(file); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func privateDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return os.Chmod(dir, 0o700)
}

// unfinished are the temporary files and folders in use, for a run that is
// interrupted to take them away: a signal ends the program with no defer run.
var unfinished sync.Map

func removeUnfinished() {
	unfinished.Range(func(file, _ any) bool { _ = os.RemoveAll(file.(string)); return true })
}

// temporary notes a file or a folder that must not outlive this step, and returns
// what takes it away.
func temporary(file string) (remove func()) {
	unfinished.Store(file, true)
	return func() { _ = os.RemoveAll(file); unfinished.Delete(file) }
}

// writeFile replaces a file whole or not at all.
func writeFile(file string, content []byte) error {
	return writeWith(file, func(w io.Writer) error { _, err := w.Write(content); return err })
}

// writeWith is writeFile for content that is made as it is written.
func writeWith(file string, write func(io.Writer) error) error {
	tmp := base.Beside(file)
	unfinished.Store(tmp, true)
	defer unfinished.Delete(tmp)
	return base.Replace(file, 0o600, write)
}

func rename(from, to string) error { return base.Rename(from, to) }

// copyFile copies a file whole or not at all.
func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	return writeWith(to, func(w io.Writer) error { _, err := io.Copy(w, in); return err })
}

// filesUnder calls do for every regular file below a folder. A folder that is not
// there has none; one that cannot be read is an error, never "nothing found".
func filesUnder(dir string, do func(path string, info fs.FileInfo) error) error {
	return filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if errors.Is(err, os.ErrNotExist) {
			return nil // gone since its folder was listed
		}
		if err != nil {
			return err
		}
		if !e.Type().IsRegular() {
			return nil
		}
		info, err := e.Info()
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		return do(base.Slash(path), info)
	})
}

// samePath and under compare paths as the system does: Windows does not tell C:
// from c:.
func samePath(a, b string) bool {
	a, b = cleanPath(a), cleanPath(b)
	return a == b || base.OnWindows && strings.EqualFold(a, b)
}

func under(file, dir string) bool {
	file, dir = cleanPath(file), strings.TrimSuffix(cleanPath(dir), "/")+"/"
	return samePath(file, dir) || len(file) >= len(dir) &&
		(file[:len(dir)] == dir || base.OnWindows && strings.EqualFold(file[:len(dir)], dir))
}

func cleanPath(p string) string { return base.Slash(filepath.Clean(base.Slash(p))) }
