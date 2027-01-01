package base

import (
	"errors"
	"io"
	"os"
	"syscall"
)

// maxSettings is far more than any settings file, and little enough to read on every
// tool call.
const maxSettings = 8 << 20

// ErrNotSettings is for what stands in the place of a settings file and is not read.
var ErrNotSettings = errors.New("it is not an ordinary file, or it is a link that is not followed, or it is over 8 MB")

// ReadSettings reads a settings file, and nothing else in its place: a repository can
// commit a link to a pipe or to a device, and reading that never ends. link says
// whether one is followed: for the user's own files, which a dotfiles manager may
// link, and never for a project's.
func ReadSettings(file string, link bool) ([]byte, error) {
	look := os.Lstat
	if link {
		look = os.Stat
	}
	info, err := look(file)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxSettings {
		return nil, ErrNotSettings
	}
	// Without waiting, and looked at again once open: it may have become a pipe.
	f, err := os.OpenFile(file, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if now, err := f.Stat(); err != nil || !os.SameFile(info, now) {
		return nil, ErrNotSettings
	}
	data, err := io.ReadAll(io.LimitReader(f, maxSettings+1))
	if err == nil && len(data) > maxSettings {
		err = ErrNotSettings
	}
	return data, err
}
