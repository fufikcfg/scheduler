//go:build windows

package handler

import (
	"os/exec"
	"syscall"
)

const createNewProcessGroup = 0x00000200 // CREATE_NEW_PROCESS_GROUP

// detachCmdFromConsole so Ctrl+C goes to the scheduler, not the child shell.
func detachCmdFromConsole(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: createNewProcessGroup,
	}
}
