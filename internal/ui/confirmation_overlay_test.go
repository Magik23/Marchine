package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/gamepad"
	"github.com/magik23/marchine/internal/library"
	"strings"
	"testing"
)

func TestConfirmationOverlayInputParity(t *testing.T) {
	cases := []struct {
		name, heading string
		setup         func(*Model)
	}{
		{"exit", "EXIT MARCHINE?", func(m *Model) { m.exitPending = true }},
		{"game", "REMOVE GAME?", func(m *Model) { m.screen = screenGamePicker; m.gameDeletePending = true }},
		{"all", "REMOVE ALL 1 GAMES?", func(m *Model) { m.screen = screenGamePicker; m.gameDeletePending = true; m.gameDeleteAllPending = true }},
		{"playlist", "DELETE PLAYLIST?", func(m *Model) { m.screen = screenPlaylists; m.playlistDeletePending = true }},
		{"entry", "REMOVE FROM PLAYLIST?", func(m *Model) {
			m.screen = screenLibrary
			m.source = library.SourcePlaylists
			m.playlistIndex = 0
			m.playlistRemovePending = true
		}},
		{"import", "IMPORT 1 SELECTED GAMES?", func(m *Model) { m.screen = screenGameImportPreview; m.importConfirm = true }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := accessibilityModel(t)
			m.cfg.Games = []config.GameConfig{{Name: "Example", Command: "example", ID: "example"}}
			m.cfg.Playlists = []config.PlaylistConfig{{Name: "Example list"}}
			m.importCandidates = []importCandidate{{selected: true, game: config.GameConfig{Name: "Example", Command: "example"}}}
			tc.setup(&m)
			selected := func() bool {
				if m.exitPending {
					return m.exitYes
				}
				return m.confirmYes
			}
			if selected() {
				t.Fatal("default must be NO")
			}
			plain := ansi.Strip(m.View().Content)
			if !strings.Contains(plain, tc.heading) || strings.Contains(plain, "Y YES") || strings.Contains(plain, "←→ CHOOSE") {
				t.Fatal("missing modal or stale hints")
			}
			keyboardSend(&m, specialKey(tea.KeyRight))
			if !selected() {
				t.Fatal("keyboard right")
			}
			controllerSend(&m, gamepad.ActionLeft)
			if selected() {
				t.Fatal("controller left")
			}
			controllerSend(&m, gamepad.ActionRight)
			if !selected() {
				t.Fatal("controller right")
			}
			keyboardSend(&m, specialKey(tea.KeyLeft))
			if selected() {
				t.Fatal("keyboard left")
			}
			controllerSend(&m, gamepad.ActionRepeatRight)
			if selected() {
				t.Fatal("repeat selected YES")
			}
			keyboardSend(&m, textKey("q"))
			if !m.confirmationPending() {
				t.Fatal("unrelated key escaped modal")
			}
			keyboardSend(&m, specialKey(tea.KeyEnter))
			if m.confirmationPending() {
				t.Fatal("Enter on NO did not cancel")
			}
			tc.setup(&m)
			controllerSend(&m, gamepad.ActionConfirm)
			if m.confirmationPending() {
				t.Fatal("A on NO did not cancel")
			}
			if len(m.cfg.Games) != 1 || len(m.cfg.Playlists) != 1 {
				t.Fatal("cancel changed library")
			}
		})
	}
}
