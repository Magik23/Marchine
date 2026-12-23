// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package ui

import "charm.land/lipgloss/v2"

// Signal Collection: source palette roles from the owner-supplied Oldstroner
// source (THEMES and THEME_BACKGROUNDS). xterm-256 fixed cube/ramp values are
// converted exactly to RGB; canvas colors are the reader's matched presets.
// Names that collide with Marchine's legacy themes have independent IDs.
// Roles: title, accent, body, muted, divider, status, selection, selection text.
// Success uses the secondary accent; warning uses the status role.
func signalTheme(id, label, canvas, title, accent, body, muted, rule, status, selection, selectText string) Theme {
	return Theme{
		Name: id, DisplayName: label, Background: canvas,
		Accent: lipgloss.Color(title), Accent2: lipgloss.Color(accent),
		Text: lipgloss.Color(body), Muted: lipgloss.Color(muted), Border: lipgloss.Color(rule),
		Success: lipgloss.Color(accent), Warning: lipgloss.Color(status),
		Selection: lipgloss.Color(selection), SelectText: lipgloss.Color(selectText),
	}
}

var signalThemes = []Theme{
	signalTheme("signal-archive-blue", "ARCHIVE BLUE", "#182633", "#D7AF5F", "#D7AFD7", "#FFD7AF", "#87AFAF", "#5F8787", "#87AFAF", "#3A3A3A", "#FFD7AF"),
	signalTheme("signal-midnight-violet", "MIDNIGHT VIOLET", "#0B1228", "#AFAFD7", "#AFAFD7", "#E4E4E4", "#B2B2B2", "#5F5F87", "#8787D7", "#262626", "#E4E4E4"),
	signalTheme("signal-lunar-frequency", "LUNAR FREQUENCY", "#0B1228", "#C6C6C6", "#C6C6C6", "#E4E4E4", "#8787AF", "#5F5F87", "#8787AF", "#303030", "#E4E4E4"),
	signalTheme("signal-neon-district", "NEON DISTRICT", "#0D0F1C", "#FF5FD7", "#FF5FD7", "#FFD7FF", "#5FD7FF", "#875FD7", "#5FD7FF", "#262626", "#FFD7FF"),
	signalTheme("signal-ultraviolet-neo", "ULTRAVIOLET NEO", "#0D0F1C", "#D7AFFF", "#D7AFFF", "#FFD7FF", "#AF5FFF", "#5F00D7", "#AF5FFF", "#1C1C1C", "#FFD7FF"),
	signalTheme("signal-night-city", "NIGHT CITY", "#0B1228", "#AFD7FF", "#AFD7FF", "#E4E4E4", "#D7AF5F", "#5F5F87", "#D7AF5F", "#262626", "#E4E4E4"),
	signalTheme("signal-phosphor-crt", "PHOSPHOR CRT", "#0C0C0C", "#5FFF87", "#5FFF87", "#AFFFD7", "#00AF5F", "#005F00", "#00AF5F", "#1C1C1C", "#AFFFD7"),
	signalTheme("signal-amber-signal", "AMBER SIGNAL", "#211913", "#FFAF5F", "#FFAF5F", "#FFD7AF", "#AF875F", "#4E4E4E", "#AF875F", "#262626", "#FFD7AF"),
	signalTheme("signal-pastel-archive", "PASTEL ARCHIVE", "#0D0F1C", "#D7AFAF", "#D7AFAF", "#D7D7AF", "#87D7D7", "#AFAFD7", "#87D7D7", "#303030", "#D7D7AF"),
	signalTheme("signal-midnight-transmission", "MIDNIGHT TRANSMISSION", "#0B1228", "#D78787", "#D78787", "#D7D7D7", "#87AFD7", "#AFAFD7", "#87AFD7", "#262626", "#D7D7D7"),
	signalTheme("signal-night-signal", "NIGHT SIGNAL", "#0C0C0C", "#D7AFFF", "#D7AFFF", "#DADADA", "#87AFAF", "#5F5F87", "#FFAF5F", "#303030", "#FFFFFF"),
	signalTheme("signal-arcade-neon", "ARCADE NEON", "#0B1228", "#FF87FF", "#87D7FF", "#EEEEEE", "#AFAFD7", "#5F5F87", "#5FD7FF", "#5F0087", "#FFFFFF"),
	signalTheme("signal-phosphor-grid", "PHOSPHOR GRID", "#002B36", "#AFD787", "#87D787", "#D7FFD7", "#87AF87", "#5F875F", "#87FF87", "#005F00", "#D7FFD7"),
	signalTheme("signal-ultraviolet", "ULTRAVIOLET", "#0D0F1C", "#D787FF", "#D7AFFF", "#EEEEEE", "#AFAFD7", "#5F5F87", "#FF5FFF", "#5F005F", "#FFFFFF"),
	signalTheme("signal-glacier", "GLACIER", "#002B36", "#00FFFF", "#87D7FF", "#D7FFFF", "#87AFD7", "#5F87AF", "#AFFFFF", "#005F5F", "#FFFFFF"),
	signalTheme("signal-ember-ash", "EMBER ASH", "#211913", "#FF875F", "#D7AF87", "#FFD7AF", "#AF8787", "#875F5F", "#FF5F5F", "#5F0000", "#FFFFD7"),
	signalTheme("signal-cobalt", "COBALT", "#0B1228", "#5FAFFF", "#AFD7FF", "#EEEEEE", "#87AFD7", "#5F5F87", "#87AFFF", "#0000AF", "#FFFFFF"),
	signalTheme("signal-amber-crt", "AMBER CRT", "#211913", "#FFD700", "#D7AF87", "#FFFFAF", "#AFAF87", "#878700", "#FFAF00", "#5F5F00", "#FFFFD7"),
}
