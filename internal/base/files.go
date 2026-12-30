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
	tmp := Beside(file)
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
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
