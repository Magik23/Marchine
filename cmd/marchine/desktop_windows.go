//go:build windows

package main

import (
	"os"

	"github.com/magik23/marchine/internal/winhost"
)

func launchDesktop(configPath string, demo bool) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	return winhost.LaunchDesktop(self, configPath, demo)
}

func openNativeWindow(marker string) func() { return winhost.Open(marker) }
