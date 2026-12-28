package archive

import (
	"os/exec"
	"syscall"
	"unsafe"
)

// restrictNewFiles has nothing to do: the folder is inside the user's profile,
// which only that user and the administrators can read.
func restrictNewFiles() {}

var getDiskFreeSpaceEx = syscall.NewLazyDLL("kernel32.dll").NewProc("GetDiskFreeSpaceExW")

func freeBytes(dir string) (int64, error) {
	name, err := syscall.UTF16PtrFromString(dir)
	if err != nil {
		return 0, err
	}
	var free uint64
	if ok, _, err := getDiskFreeSpaceEx.Call(uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&free)), 0, 0); ok == 0 {
		return 0, err
	}
	return int64(free), nil
}

const (
	createNewProcessGroup = 0x00000200
	belowNormalPriority   = 0x00004000
	createNoWindow        = 0x08000000
)

// detach gives a program a console nobody sees, not none: without one, every git
// it runs would open a window. Its low priority is given here too.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewProcessGroup | belowNormalPriority | createNoWindow}
}

func lowPriority() {}
