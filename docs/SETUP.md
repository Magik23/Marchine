# Marchine Setup

Shortcut examples in this document are built-in defaults. The in-app HELP and USER GUIDE show effective bindings; see the [User Guide](../internal/ui/USERGUIDE.md#configuration-and-troubleshooting) for optional configuration.

Press `S` to open Setup. **ARCADE comes first, followed by GAMES**, matching the launcher source bar.

## ARCADE Setup

The current automatic Arcade driver is MAME. Two editable fields are provided:

```text
EMULATOR EXECUTABLE
PRIMARY ROM PATH
```

The neutral executable label allows future command-line emulator drivers to reuse the model.

| Key | Behavior |
| --- | --- |
| `↑` / `↓`, `Tab` | Select a field |
| `Enter` | Edit the selected field; while typing, apply its text |
| `Ctrl+Shift+V` | Paste into the active field in Foot |
| `Ctrl+U` | Clear the active field buffer |
| `Ctrl+S` | Save Arcade settings, including the currently edited value |
| `R` | **Refresh Arcade only**, using the last saved settings; never save pending edits |
| `Esc` | Cancel the current field edit or return to the library |

`Ctrl+S` does not force a metadata refresh. After saving, current MAME command/ROM-path launch settings are applied in memory immediately. Refresh with `R` when the indexed ROM collection or metadata needs rebuilding. Only one refresh runs at a time.

### ROM-path behavior

- An empty primary ROM path restores MAME `rompath` / Marchine auto-detection. Explicit relative paths resolve against Marchine’s working directory at indexing; launch uses the same absolute directories. Saving changed scan inputs leaves the old visible list stale until explicit Refresh.
- Cache files are scoped by configuration and scan inputs. The old unscoped arcade.json is not reused; refresh once with the real ROM library available.
- Before a config save, Marchine checks for intervening changes from other sessions/editors and refuses a stale save. Restart Marchine on a conflict.
- Configurations saved by this version contain literal_paths = true: stored launch paths and args are literal. Older configurations migrate their existing home/environment expansion once; new typed paths may expand home or environment variables when no literal path exists. Arguments entered in the editor are literal tokens.
- TOML supports multiple explicit ROM paths.
- Setup edits the **first** path and normally preserves additional configured paths; intentionally clearing the primary field resets the explicit list to auto-detection.
- Explicit Marchine ROM paths are passed to MAME when launching Arcade games.

## GAMES Setup

GAMES is a general-purpose executable launcher. It does not require MAME or online game accounts.

Select **ADD GAMES**, **EDIT GAME**, or **REMOVE GAME** with the arrows/Tab and press Enter. Edit/Remove show existing entries in a selection list. In **REMOVE GAME**, `Enter` requests removal of the highlighted entry; `A` (controller **Menu**) requests **Remove All**. Both display a confirmation: **keyboard `Y` or controller Right then A** proceeds; `N`, `Esc` or controller B cancels. Neither Enter nor A alone confirms removal. Remove All clears only configured GAMES entries in one atomic save; it never changes ARCADE settings or deletes executables, desktop shortcuts, or game files.

From ADD GAMES, select CUSTOM GAME with the arrows/Tab or D-pad, then confirm to open a blank editor. Applying an exact supported file opens this same editor with prefilled fields. Add/Edit provide four fields:

| Field | Meaning |
| --- | --- |
| **NAME** | Display name in the GAMES library |
| **EXECUTABLE** | Executable path or a command available on `PATH`; Windows also supports Steam game URIs and absolute .lnk paths |
| **ARGUMENTS** | Optional arguments passed directly to that executable |
| **WORKING DIRECTORY** | Optional directory in which to start the process |

Press `Enter` to edit a field. `Enter` applies its text and advances to the next field. **`Ctrl+S` saves immediately, even if you are still typing.** `Ctrl+Shift+V` pastes in Foot; `Ctrl+U` clears the active input, and `Esc` cancels the current field edit. Missing required fields or malformed quoting are reported without silently discarding the entry.

For example, to launch VS Code with a fresh window:

```text
NAME               Visual Studio Code
EXECUTABLE         code
ARGUMENTS          --new-window
WORKING DIRECTORY  (leave empty)
```

Quote an argument when a filename contains spaces. Marchine splits the entered arguments into individual values; it **does not run a shell** or interpret shell operators (`&&`, `|`, redirection, etc.). To start a Windows `.exe`, specify an installed runner such as `wine` as EXECUTABLE and the game path as an argument. A script may require executable permission or an interpreter. Windows Steam URI and .lnk handoffs do not accept extra arguments or a working directory. Custom entry deliberately permits future/missing commands: saving configuration is not proof a target will launch.

Saving changes `~/.config/marchine/config.toml` and updates the visible GAMES list **immediately**, without restarting Marchine or pressing `R`. In the GAMES section, `R` has no action. GAMES entries have persistent internal IDs: editing an entry preserves its ID so that references from [PLAYLISTS](../README.md#playlists) continue to resolve to the same game. Older configurations acquire IDs automatically on the next normal save; no reimport is necessary.

### Add games — single path or batch import

Use **ADD GAMES** to bring in multiple native executables, executable scripts, AppImages, and standard Linux `.desktop` launchers. Import is path-driven: it has **no file browser**, performs no installation or downloads, and never executes a candidate during discovery.

1. Select PATH OR PATTERN and press Enter (controller A opens the virtual keyboard). Enter one path or filename pattern, for example `~/.local/share/applications/*.desktop`, `~/Games/*.AppImage`, `~/Games/*/start.sh`, or a directory of launchers. A regular directory lists its immediate files. Append /** (Windows: \**) for an explicit recursive scan; those results start unselected.
2. Apply the path (Enter or virtual keyboard Menu/APPLY). Empty clears the field without scanning; other inputs discover immediately without saving or executing. An exact supported file opens the prefilled editor: save with Ctrl+S or controller Menu. An identical launch identity cannot be added by this route; change arguments or working directory to create a distinct entry. Directory, glob, recursive and Steam inputs always go to the selection preview, even with one match. Failed discovery remains on ADD GAMES; CUSTOM GAME is an explicit choice, not a fallback. Large sets remain navigable; selection persists off-screen. New nonrecursive matches start selected; duplicates are marked `[-]` and cannot be selected again.
3. Use **Up/Down** to scroll, **Space/Enter** to toggle the highlighted entry, **A** to select all, **N** to clear all, and **Home/End/PageUp/PageDown** for fast navigation. The selected count stays visible.
4. Press **I** or **Ctrl+S** to request import. At the final prompt, **keyboard `Y` or controller Right then A saves**; `N`/`Esc` or controller B cancels. Neither Enter nor A alone confirms. Before the prompt, controller A toggles a candidate and controller Menu requests import. `Esc` from the preview returns to the path input without modifying configuration.

Standard Linux `.desktop` shortcuts are launched through `gio launch <path-to-shortcut>`; the GIO utility and anything referenced by the shortcut must already be available. Shortcuts are **referenced**, not copied, so moving or deleting the original shortcut may break its GAMES entry. A desktop launcher may return immediately after handing off to another process; Marchine avoids forcibly restoring focus at that moment. Deleting the Marchine entry never deletes the shortcut. Windows accepts local `.exe` files, standard `.lnk` shortcuts and Steam game `.url` shortcuts. Windows ShellExecute handles .lnk files and custom Steam handlers. The private host can pass a Steam game URI directly to the registered Steam executable to suppress Windows startup feedback. For URL imports, only Steam game URLs are accepted, and arbitrary websites are ignored. Steam URL entries retain the App ID rather than the shortcut file; ordinary .lnk entries retain the shortcut path.

**Windows Steam:** Edit the path to `steam` in ADD GAMES, apply to discover libraries from Steam's local installation and libraryfolders.vdf. Alternatively paste a Steam library root, steamapps, or steamapps/common directory. Marchine reads installed app manifests and titles and launches through Steam using the App ID; it does not search for or copy game executables. Steam must be installed with its URL handler registered. Installed non-game Steam applications may also appear; deselect anything you do not want. No API key is required.

A relative path is interpreted relative to Marchine's process working directory. Simple Go `filepath.Glob` patterns and the explicit directory/** recursive suffix are supported. Discovery skips unrelated files; recursive scans are bounded and require manual selection because utilities may be present.


The ADD GAMES screen uses Tab to select the path or CUSTOM GAME, not to switch sources. Outside active field editing, `S` opens Setup from Info, Credits, and Categories as well as from the main library. Across screens, shortcut hints separate theme-colored **keys** from normal-colored **actions**, with muted separators.

## Common controls and storage

- `Q` quits Marchine when not editing text. `Ctrl+C` is intentionally ignored, including in active fields.
- `T` cycles theme from Setup.
- Foot uses `Ctrl+Shift+C` for copying selected terminal text and `Ctrl+Shift+V` for pasting.
- Configuration is saved atomically, normally to `~/.config/marchine/config.toml`. Manual TOML editing remains supported.

Q / View+Menu opens exit confirmation, default No; A/Enter applies, B/Esc cancels.
