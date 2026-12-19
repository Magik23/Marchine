//go:build !windows

package mame

import "os/exec"

func configureMAMEProcess(_ *exec.Cmd) {}
