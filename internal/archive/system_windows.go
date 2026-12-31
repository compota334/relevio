package archive

import (
	"os/exec"
	"syscall"
)

// restrictNewFiles has nothing to do: the folder is inside the user's profile,
// which only that user and the administrators can read.
func restrictNewFiles() {}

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
