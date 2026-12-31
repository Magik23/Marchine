//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
)

func launchDesktop(configPath string, demo, rescan bool) error {
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate Marchine executable: %w", err)
	}
	args := desktopFootArgs(self, configPath)
	if demo {
		args = append(args, "--demo")
	}
	if rescan {
		args = append(args, "--rescan")
	}
	cmd := exec.Command("foot", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
func openNativeWindow(_ string) func() { return func() {} }
