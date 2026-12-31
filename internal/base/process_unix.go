//go:build !windows

package base

import (
	"io/fs"
	"os"
	"syscall"
)

// Alive says whether a process of this user is running. One of somebody else's
// is not the one relevio wrote down: its number was given out again.
func Alive(pid int) bool { return pid > 0 && syscall.Kill(pid, 0) == nil }

// OwnedByUser says whether a file belongs to whoever runs this.
func OwnedByUser(info fs.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Geteuid()
}

// FreeBytes is the room left for this user on the disk that holds a folder.
func FreeBytes(dir string) (int64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, err
	}
	return int64(st.Bavail) * int64(st.Bsize), nil
}
