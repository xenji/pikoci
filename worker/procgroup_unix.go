//go:build unix

package worker

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// startInOwnProcessGroup makes the command the leader of a new process group,
// so that cancelling it can signal every process the task started.
func startInOwnProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// terminateProcessGroup sends SIGTERM to the command's process group.
func terminateProcessGroup(cmd *exec.Cmd) error {
	err := syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	if errors.Is(err, syscall.ESRCH) {
		// The whole group has already exited: tell exec it was a race, not a failure.
		return os.ErrProcessDone
	}
	return err
}

// killProcessGroup sends SIGKILL to the command's process group. It is a
// no-op once every process of the group has exited.
func killProcessGroup(cmd *exec.Cmd) {
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}
