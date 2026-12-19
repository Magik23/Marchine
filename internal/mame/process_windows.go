//go:build windows

package mame

import (
	"os/exec"
	"syscall"
)

func configureMAMEProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
}
