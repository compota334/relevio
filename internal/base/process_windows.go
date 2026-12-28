package base

import (
	"io/fs"
	"syscall"
)

const (
	queryLimited = 0x1000 // PROCESS_QUERY_LIMITED_INFORMATION
	stillActive  = 259
)

// Alive says whether a process is running.
func Alive(pid int) bool {
	if pid <= 0 {
		return false
	}
	process, err := syscall.OpenProcess(queryLimited, false, uint32(pid))
	if err != nil {
		return err == syscall.ERROR_ACCESS_DENIED // somebody else's, but running
	}
	defer syscall.CloseHandle(process)
	var code uint32
	return syscall.GetExitCodeProcess(process, &code) == nil && code == stillActive
}

// OwnedByUser is true: Windows has no owner number to compare, and the folder is
// inside the user's own profile, which other accounts cannot write to.
func OwnedByUser(fs.FileInfo) bool { return true }
