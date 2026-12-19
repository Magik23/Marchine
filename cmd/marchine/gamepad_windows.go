//go:build windows

package main

import (
	tea "charm.land/bubbletea/v2"
	"github.com/magik23/marchine/internal/gamepad"
	"github.com/magik23/marchine/internal/ui"
	"github.com/magik23/marchine/internal/winhost"
)

func startGamepads(p *tea.Program) func() {
	return gamepad.StartXInput(func() bool {
		return !ui.GamepadSuspended() && winhost.Foreground()
	}, func(a gamepad.Action) {
		p.Send(ui.GamepadMsg{Action: a, Native: true})
	})
}
