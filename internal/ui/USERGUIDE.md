# Marchine User Guide

Game Machinery. — Albenoir Studio

## Getting started

Marchine is a terminal-native game launcher. ARCADE indexes MAME games, GAMES launches installed applications and games, and PLAYLISTS brings both together in personal collections.

Install Marchine using the package or build instructions in the repository README. Marchine does not supply commercial games or ROMs. Install MAME separately if you want to use ARCADE.

Open SETUP with S or F3. Configure your emulator executable and ROM path, or select ADD GAMES to configure installed games. Return to the library, select a title and press Enter or controller A.

## Navigation and controls

Use Up/Down or the controller D-pad or left stick to navigate. Tab or View switches sources. Enter/A selects or launches; Esc/B returns. Q or View+Menu requests exit. Confirm destructive operations deliberately; NO is selected by default.

I/F1 or controller X opens HELP, the searchable shortcut reference. G or F2 opens this guide from ordinary screens, including HELP. On Windows, hold View and tap Y; on Linux, press A in HELP. Ctrl+K or F1 opens contextual Help during editing. Select READ COMPLETE GUIDE to scroll through the entire manual, or select an individual chapter. Enter/A switches between the directory and reading; Left/Right selects a chapter in the directory, jumps between chapter headings in the complete guide or switches individual chapters. Esc/B or G/F2 returns to the originating screen. When entered from HELP, I/F1 or X also returns to its existing filter and reading position.

F switches keyboard/controller footer hints; on Windows LT does the same outside text entry. HELP separates the keyboard reference from the controller reference and lists platform-specific controls. Active text entry and confirmation dialogs take priority over ordinary shortcuts. Ordinary HELP, SETUP, APPEARANCE and ABOUT (O/F9/Ctrl+G, Windows View+B or Linux Menu) switch directly between sections. Nested form operations keep their drafts: open contextual HELP, then GUIDE, and return before switching sections.

## ARCADE — MAME

In SETUP, enter the MAME executable and primary ROM directory. Ctrl+S saves Arcade settings. On Windows, controller Menu saves both paths; Y requests refresh. R refreshes the Arcade index using saved settings, not unsaved drafts.

An empty primary ROM path enables automatic detection through MAME settings and supported common locations. Additional explicit ROM paths can be configured in TOML. Saving launch paths does not itself rebuild the index.

Marchine caches Arcade metadata for fast startup. Refresh when the ROM collection or metadata changes. Select a game and launch it with Enter/A. Marchine does not replace MAME's own video, audio or input configuration.

## GAMES — installed games

SETUP > ADD GAMES opens the import workflow. Ctrl+N or controller Menu opens manual entry from the import path screen (Menu with the controller keyboard closed). Cancel manual entry to return to the import path.

Manual entries contain a display name, executable, optional arguments and optional working directory. Use an installed executable or a command on PATH. Quote arguments containing spaces. Marchine passes arguments directly, without shell operators or redirection. For a compatibility runner, specify the runner as executable and the game path as an argument.

Enter edits or applies a field; Ctrl+S saves the game. Controller A opens a field keyboard, Menu applies it, and Menu outside field editing saves the game. Esc/B cancels the current operation. EDIT GAME preserves the entry's identity. REMOVE GAME removes launcher entries, not files on disk.

## Importing games and Steam

Enter an executable path, directory or glob in ADD GAMES. Append /** to a directory for recursive scanning. Preview candidates before importing. On Windows, type steam or enter a Steam library root or steamapps/common path. Windows .lnk and Steam .url shortcuts are supported. On Linux, supported .desktop launchers use gio launch.

In the preview, Space/Enter or A on the controller toggles a candidate. Keyboard A/N or controller LB/RB selects all/none. I or Ctrl+S, or controller Menu, requests import. Confirm with keyboard Y or deliberate Right then controller A. Esc/B cancels. Imported entries appear in GAMES; no game files are moved.

## PLAYLISTS — collections

Switch to PLAYLISTS using Tab/View. Create a named collection, then return to ARCADE or GAMES and use P to save the selected game into a playlist. On Windows use LB outside an open playlist; consult HELP for the platform-specific save shortcut.

Open a collection with Enter/A and launch its entries as usual. Collections can mix Arcade and Games entries. Switching sources preserves the open collection during the session. Back closes the collection after clearing any active search filter.

Use the playlist manager to rename or delete a collection. D removes a selected entry from an open playlist after confirmation; controller LB requests removal. Deleting a collection or removing an entry does not delete the underlying games.

## Search and categories

Press / in a library or HELP to search. Windows controller Y opens the virtual keyboard; Linux uses View+B. Search updates matches as you type. Enter applies; Esc cancels and restores the previous filter and position. After applying, Esc/B clears the filter before normal Back navigation.

C opens Arcade categories; on Windows use RT. ALL and ARCADE ONLY control the persistent Arcade scope; H toggles Hide Non-Arcade. Other categories respect that scope. Keyboard [/] or controller Left/Right in a library previews first-letter navigation; Enter/A confirms, Esc/B cancels.

## Virtual keyboard

The controller keyboard edits the same field used by physical typing. Its local controller hints are shown whenever it is open, regardless of the session hint mode. Navigate with the D-pad or left stick and press A to insert a character. X deletes, Y inserts space, LB switches case, RB switches symbols, LT/RT moves the insertion point. SPACE, DEL, CLEAR and APPLY are available in the action row. Menu applies; B cancels.

In form keyboards, View opens contextual HELP. Back resumes the draft and keyboard. Physical text editing supports arrow keys, Home/End and Ctrl+U to clear. Terminal clipboard shortcuts depend on the host.

## Appearance and display

A or F4 opens Appearance. On Windows use View+RB; on Linux use View+LB. Left/Right or Tab/Shift+Tab switches between themes and backgrounds. Enter/A applies the selection. Match Theme restores the theme's recommended background. T or Ctrl+T cycles themes, Shift+T reverses; RB cycles outside contextual overrides.

On Windows, Ctrl+F, F11 or View+LT toggles native fullscreen. Ctrl+R or View+RT rotates the focused display. Ctrl+plus/minus adjusts terminal font size; View+X/A adjusts it with the controller. Ctrl+0 resets terminal zoom where supported. Zoom is session-local. If the viewport becomes too small, reduce font size or enlarge the window.

Linux display rotation uses the optional Hypr Rotate utility; see HELP for the current mapping. Linux window management and fullscreen behavior depend on the terminal and compositor.

## Configuration and troubleshooting

Keep a backup of your configuration and playlists before moving installations. Linux normally stores configuration under ~/.config/marchine. Windows development installations use the Marchine-dev directory under LOCALAPPDATA; use the paths shown in SETUP for the active installation.

If Arcade games are missing, verify the emulator and ROM paths, save settings, then refresh. If a native game fails to launch, check the executable, arguments and working directory. If import finds nothing, verify the path and supported file types. Removing entries does not uninstall games.

If the interface is too small, enlarge the terminal or reduce font size. On Windows, Marchine uses native terminal pointer hiding. If Hide pointer while typing is disabled in Windows Mouse Properties, the pointer remains visible. Marchine respects that preference and does not modify it.

Use HELP for the exact controls supported by your platform. The Windows and Linux editions may differ while platform synchronization is in progress.
