//go:build !windows

package handler

import "os/exec"

func detachCmdFromConsole(cmd *exec.Cmd) {}
