package base

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Beside is a temporary name in a file's own folder, so that the rename over it
// stays in one disk.
func Beside(file string) string { return file + ".tmp." + strconv.Itoa(os.Getpid()) }

// Replace writes a file whole or not at all. It reaches the disk before it takes
// the name: a power cut must not leave an empty file in the place of a good one.
func Replace(file string, mode fs.FileMode, write func(io.Writer) error) error {
	return replace(file, mode, write, func() error { return nil })
}

// ErrChanged is what ReplaceIf says when it left the file as it was.
var ErrChanged = errors.New("the file changed meanwhile")

// ReplaceIf replaces a file that others write too, in a folder that may not be there
// yet: same is asked at the very end, and a no leaves it alone. The file gets exactly
// that mode, whatever the umask.
func ReplaceIf(file string, mode fs.FileMode, content []byte, same func() bool) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return replace(file, mode, func(w io.Writer) error {
		_, err := w.Write(content)
		return err
	}, func() error {
		if err := os.Chmod(Beside(file), mode); err != nil {
			return err
		}
		if !same() {
			return ErrChanged
		}
		return nil
	})
}

func replace(file string, mode fs.FileMode, write func(io.Writer) error, ready func() error) error {
	tmp := Beside(file)
	// The name can be guessed, and a project can bring a link with it, to a file of the
	// user's: what is there is removed, never followed, and the file has to be a new one.
	create := func() (*os.File, error) { return os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode) }
	f, err := create()
	if errors.Is(err, fs.ErrExist) {
		if err = os.Remove(tmp); err == nil {
			f, err = create()
		}
	}
	if err != nil {
		return err
	}
	if err = write(f); err == nil {
		err = f.Sync()
	}
	if closed := f.Close(); err == nil {
		err = closed
	}
	if err == nil {
		err = ready()
	}
	if err == nil {
		err = Rename(tmp, file)
	}
	if err != nil {
		_ = os.Remove(tmp)
	}
	return err
}

// ReplaceWith is Replace for content that is already made, in a folder that may
// not be there yet.
func ReplaceWith(file string, mode fs.FileMode, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return Replace(file, mode, func(w io.Writer) error { _, err := w.Write(content); return err })
}

// Rename insists for a moment on Windows, where an antivirus or a sync client
// that is reading a file keeps it from being replaced.
func Rename(from, to string) error {
	err := os.Rename(from, to)
	for i := 0; err != nil && OnWindows && !errors.Is(err, os.ErrNotExist) && i < 20; i++ {
		time.Sleep(100 * time.Millisecond)
		err = os.Rename(from, to)
	}
	return err
}
