//go:build !windows

package archive

import (
	"os/exec"
	"syscall"
)

// restrictNewFiles makes everything relevio and rclone create readable only by
// the user.
func restrictNewFiles() { syscall.Umask(0o077) }

func freeBytes(dir string) (int64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, err
	}
	return int64(st.Bavail) * int64(st.Bsize), nil
}

// detach gives a program its own session, so that it outlives the hook, the
// agent and the terminal that started it.
func detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

// lowPriority lets the user's work go first. It names the process group, which a
// detached run has to itself: on Linux, naming the process changes one thread.
func lowPriority() { _ = syscall.Setpriority(syscall.PRIO_PGRP, 0, 10) }
