//go:build !unix

package worker

import "os/exec"

// startInOwnProcessGroup is a no-op where process groups do not exist.
func startInOwnProcessGroup(cmd *exec.Cmd) {}

// terminateProcessGroup kills the command itself: there is no group to signal.
func terminateProcessGroup(cmd *exec.Cmd) error {
	return cmd.Process.Kill()
}

// killProcessGroup is a no-op: terminateProcessGroup already killed the command.
func killProcessGroup(cmd *exec.Cmd) {}
