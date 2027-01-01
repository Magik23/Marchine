# Marchine

**Game Machinery.**

**Linux-first, terminal-native game launcher. Built on Arch. At home in Omarchy. MAME-first by design.**

[Get Marchine](#get-marchine) · [Windows development](https://github.com/Magik23/Marchine/tree/windows-port) · [Albenoir Lab](https://albenoir.com/lab/)

![Marchine browsing a local MAME library on Linux](docs/images/marchine-library.png)

Marchine is a focused, keyboard-and-controller launcher for games you already own and can run locally.

It is intentionally **not** a game encyclopedia. There is no artwork scraping, account layer, ratings wall, achievements feed, store metadata, or cloud library. Marchine indexes what you can launch, keeps useful local metadata close, and gets out of the way.

## Get Marchine

Marchine is free and open source on Linux and Windows. Linux is the stable platform. The [Windows port](https://github.com/Magik23/Marchine/blob/windows-port/docs/WINDOWS-DEV01.md) is in development.

Official ready-to-run builds are planned for itch.io with optional contributions, including $0. Everyone gets the full application. Future GitHub releases will provide source and release notes. Follow the [Linux build instructions](#build-from-source) to build locally. The instructions below cover Linux.

### Existing Linux downloads

For older releases with a **Linux amd64** archive and SHA-256 checksum, use the following steps.

1. Choose a [release with Linux binaries](https://github.com/Magik23/Marchine/releases).
2. Download:
   - `marchine-X.Y.Z-linux-amd64.tar.gz`
   - `marchine-X.Y.Z-linux-amd64.tar.gz.sha256`
3. Verify and install the executable and its icons (replace `1.28.2` with the version you downloaded):

```bash
VERSION=1.28.2
ARCHIVE="marchine-${VERSION}-linux-amd64"

sha256sum -c "${ARCHIVE}.tar.gz.sha256"
tar -xzf "${ARCHIVE}.tar.gz"
install -Dm755 "${ARCHIVE}/marchine" "$HOME/.local/bin/marchine"

for size in 128 256 512; do
  install -Dm644 "${ARCHIVE}/share/icons/hicolor/${size}x${size}/apps/marchine.png" \
    "$HOME/.local/share/icons/hicolor/${size}x${size}/apps/marchine.png"
done

"$HOME/.local/bin/marchine" --init-config
"$HOME/.local/bin/marchine"
```

The prebuilt archive includes icons but **does not automatically install a desktop entry**. The source installer below creates a Foot desktop launcher where Foot is available. Running Marchine directly in an existing terminal is supported without Foot.

If `~/.local/bin` is not already on your `PATH`, add it through your shell configuration.

**Launch modes:**

- `marchine` — runs inside your current terminal window.
- `marchine --desktop` — opens Marchine in a dedicated fullscreen Foot window (requires Foot).

### Requirements

- Linux
- A Unicode-capable terminal; truecolor is recommended
- MAME for the automatic **ARCADE** source
- No MAME requirement for manually configured **GAMES** entries
- Foot only when using Marchine's packaged/local desktop launcher

Marchine is developed on Arch Linux and fits naturally into keyboard-driven desktops such as Omarchy and Hyprland. It is not tied to Omarchy itself.

## What Marchine does

Marchine has three intentionally simple sources: **ARCADE | GAMES | PLAYLISTS**. `Tab` / controller View cycles among them. The source bar shows the appropriate game or playlist count and updates with source changes, category filters, searches, and Hide Non-Arcade.

### ARCADE

The current automatic Arcade driver is **MAME**.

Marchine discovers installed ROMs, asks MAME for canonical machine identity and metadata, applies bundled or local CatVer category data, and builds a persistent local Arcade library.

Typical visible metadata is deliberately restrained:

```text
NAME                     YEAR   MANUFACTURER
DoDonPachi               1997   Cave
Battle Garegga           1996   Raizing
R-Type                   1987   Irem
```

Marchine does not rename, move, repair, or delete ROMs.

### GAMES

A flat list of native Linux executables, scripts, commands on `PATH`, and standard Linux `.desktop` launchers. Use **`S` → GAMES → ADD GAMES** for individual paths or multiple local launch targets. Apply an exact supported file to open a prefilled game editor; apply a directory, glob or Steam library (Windows) to preview matches. Select **CUSTOM GAME** for explicit command entry. **EDIT GAME** and **REMOVE GAME** manage saved entries without touching files on disk.

GAMES metadata is optional and offline. The current development catalogue contains 142,320 mostly Steam-derived pilot records; coverage and redistribution rights still require qualification. Known store identifiers or conservative exact titles can enrich the selected game and search with year, developer, genre and verified play mode. Missing records never prevent launch. For advanced manual correction, optional `metadata_ref = "wikidata:Q16267625"` or `metadata_ref = "none"` can be set per game in TOML. See `docs/GAMES-METADATA.md` for the catalogue generator and limitations.

Each entry has a display name, executable, optional arguments, and optional working directory. Arguments are passed to the chosen executable, without shell interpretation. For example, this manually configured entry is equivalent to one created through Setup:

```toml
[[games]]
name = "OpenTyrian"
command = "opentyrian"
args = []
```

Games added, imported, or edited in Setup appear in GAMES immediately and persist across restarts; no library refresh is required. Launch targets requiring external applications or compatibility runners depend on those tools being installed separately.

### PLAYLISTS

PLAYLISTS is Marchine's third source: your own collections of **ARCADE and GAMES titles in one playable list**. A playlist may contain MAME ROMs alongside native executables, scripts, or configured emulator commands. Each game can belong to several playlists, and titles stay in the order you added them.

**The distinction is intentional:** ARCADE and GAMES browse the original libraries and let you **save to an existing playlist**; only PLAYLISTS creates, manages, opens, and plays collections. Playlists are never loaded as category filters in ARCADE or GAMES. Switch sources with `Tab` or controller **View**.

#### 1. Create a playlist

1. Switch to **PLAYLISTS** using `Tab` / View.
2. Press **`N`** to create a playlist, enter a name (for example, `Favorites`), and press `Enter` to save.
3. Repeat for other collections such as `SHMUP Essentials` or `Couch Gaming`. Empty playlists are allowed. Names cannot be blank, exceed 48 characters, or duplicate another playlist name (case-insensitive).

Playlist names can be typed directly or with the same controller virtual keyboard; `Esc` / B cancels without saving. You must create the playlist here **before** it appears as a save destination in ARCADE or GAMES.

#### 2. Add games from ARCADE or GAMES

1. Browse **ARCADE** or **GAMES** and highlight a title.
2. Press **`P`** or controller **LB (Windows) / View + Y (Linux)** to open **SAVE TO PLAYLIST**.
3. Select an existing destination with Up/Down; press **Enter / A** to save, or **Esc / B** to cancel.
4. Repeat to add titles from either source to the **same** playlist. A game can be in multiple playlists; saving the same game to one playlist twice does not add a duplicate.

If no playlists exist, Marchine tells you to create one in PLAYLISTS first. **Saving a game does not switch the current source or open the playlist.**

#### 3. Open and play a collection

1. Switch to **PLAYLISTS** and highlight a playlist.
2. Press **Enter / A** to open its unified game list.
3. Navigate, search with `/`, and launch any available game with **Enter / A**, as in the normal library.
4. Press **Esc / B** to return to the PLAYLISTS manager. At the top-level manager, **Esc / B does not switch sources**; use `Tab` / View for that.

Switching sources with `Tab` / View remembers the open playlist, search and selected game for the current session. Returning to PLAYLISTS resumes that collection; Esc / B closes it explicitly. Restarting Marchine starts with no open playlist.

Marchine uses the original ARCADE or GAMES launch configuration automatically. A missing game reference stays visible as **`[UNAVAILABLE]`**, rather than being silently replaced or deleted; it cannot launch until that source game is restored.

In an opened playlist, the game list displays **clean titles without repeated `[ARCADE]` or `[GAMES]` suffixes**. The selected game’s detail panel identifies its origin as **`SOURCE: ARCADE`** or **`SOURCE: GAMES`**. This is a presentation change only; playlists still preserve the original game reference and launch behavior.

#### 4. Rename, remove, or delete

| Where | Keyboard | Controller | Action |
| --- | --- | --- | --- |
| PLAYLISTS manager | `N` | Y | Create a playlist |
| PLAYLISTS manager | `R` | RB | Rename the selected playlist |
| PLAYLISTS manager | `Enter` | A | Open the selected playlist |
| PLAYLISTS manager | `D` | LB | Request deletion of the selected playlist |
| Inside a playlist | `D` | LB | Request removal of the selected game *from this playlist* |
| In a deletion/removal prompt | **`Y`** | Right, then A | Explicitly select and confirm YES |
| In a deletion/removal prompt | `N` / `Esc` | B (cancel) | Cancel |
| Inside a playlist | `Esc` | B | Back to the PLAYLISTS manager |
| At the PLAYLISTS manager | `Tab` | View | Switch to the next source |

Deleting a playlist or removing an entry changes **only the saved collection**. It never deletes a ROM, an executable, a desktop shortcut, or a configured GAMES entry. Confirmation starts on NO. A alone cannot delete; select YES with Right, then press A. B cancels. Physical Y/N confirmation is unchanged.

#### Storage and upgrades

Playlists and GAMES entries are stored in `~/.config/marchine/config.toml`. Each configured GAMES entry now has a **stable `id`**, so editing, removing, or reordering other games doesn't redirect playlist references to the wrong executable. MAME entries use their ROM identity.

When upgrading from earlier Marchine versions, existing `[[games]]` entries without IDs **load normally and receive stable IDs in memory**. Marchine writes them on the next successful configuration save (for example, when creating a playlist); merely launching the new version does not rewrite the file. **No reimport is necessary.** Saves are atomic. Manual TOML edits remain possible, but saving reserializes the file, so back up custom formatting/comments and your configuration before deliberately downgrading.

## Fast startup, explicit refresh

Marchine keeps the indexed Arcade library locally so normal startup does not need to rescan thousands of ROM files or ask MAME for metadata every time.

```text
Normal launch
    ↓
Load saved Arcade library
    ↓
Browse / search / filter
```

When your ROM collection changes, press:

```text
R
```

in ARCADE or Arcade Setup to **Refresh Arcade Library**. In GAMES, the same key resolves offline metadata again. In an open playlist it refreshes the sources represented by the collection, including both when mixed; in the playlist manager it still renames the collection.

The refresh pipeline uses the configured ROM source, MAME metadata, and CatVer data to rebuild the saved library.

A temporarily unavailable ROM drive or missing MAME executable should not silently erase a previously valid library.

The normal cache lives at:

```text
~/.cache/marchine/arcade-<source-key>.json
```

For diagnostics:

```bash
marchine --doctor
marchine --doctor --rescan
```

## Categories without the encyclopedia

![Marchine arcade categories and local metadata filters](docs/images/marchine-categories.png)

Marchine treats categories as filters over ARCADE and GAMES, separate from user-created collections in PLAYLISTS. Each game has one primary browsing category, selected from offline source evidence and reviewed corrections. The same category appears in the wide list and details, including opened playlists; gameplay summaries remain descriptive. Missing classifications are accessible through UNCATEGORIZED. ADD/EDIT GAME accepts a single manual category; blank restores automatic classification. Press `C` to open the centered category overlay without leaving the arcade library. `Enter` applies the filter; `Esc` returns to the unchanged selection.

Marchine interprets optional CatVer metadata through its own arcade-specific classification rules and exposes launcher-oriented groups such as:

```text
SHMUPS
FIGHTING
RUN & GUN
BEAT 'EM UP
RACING
PUZZLE
```

`HIDE NON-ARCADE` is non-destructive. It changes what the interface presents; it does not delete entries from the underlying index or touch ROM files.

## Built-in help, small by design

![Marchine built-in help, shortcuts and Linux-first workflow](docs/images/marchine-help.png)

Marchine keeps setup, shortcuts, project information, and credits inside the TUI. Shortcut hints use accent-colored keys, regular action text drawn from the **active theme**, and comfortable whitespace between hints (Marchine, Plasma, Phosphor, Ember, or one of 18 coordinated Signal themes), without decorative keycap boxes.

Read the [complete User Guide](internal/ui/USERGUIDE.md) online or offline inside Marchine. Press G or F2 (Windows controller View+Y), including from HELP. Back returns to the originating screen.

**Windows mouse pointer:** Marchine respects the Windows Mouse Properties option “Hide pointer while typing”. If disabled, the pointer remains visible; Marchine does not change the system preference.

### Main controls (built-in defaults)

The shortcuts below describe the built-in assignments. HELP, USER GUIDE and the in-app footers reflect effective assignments after restart. Marchine needs no binding file. For optional customization, copy the generated `keybindings.example.toml` beside the active `config.toml` to `keybindings.toml`; the example is maintained by Marchine, while the override is entirely user-owned. See the [configuration chapter](internal/ui/USERGUIDE.md#configuration-and-troubleshooting) for syntax and recovery. The former `keyboard.manual_game` action is retired and ignored with a HELP warning; other valid overrides still apply. Remove that assignment and restart to clear the warning. No user override file is changed automatically.

| Keyboard | Controller | Action |
| --- | --- | --- |
| `↑` / `↓`, `j` / `k` | D-Pad / LS ↑ / ↓ | Navigate |
| `[` / `]` | D-Pad / LS ← / → | Prev / Next Letter |
| `Enter` | A | Launch / Apply |
| `Esc` | B | Back / Cancel / exit confirmation at root |
| `Tab` | View | Cycle Arcade / Games / Playlists |
| `P` | LB (Windows) / View + Y (Linux) | Save selected ARCADE/GAMES game to playlist |
| `C` | RT (Windows) / Y (Linux) | Categories (ARCADE / GAMES) |
| `I` / `F1` / `Ctrl+K` | X | Help |
| `G` / `F2` | View + Y (Windows) / A (Linux HELP) | User Guide |
| `O` / `F9` / `Ctrl+G` | View + B (Windows) / Menu (Linux) | About |
| `H` | LB (Linux only) | Hide Non-Arcade |
| `T` / `Ctrl+T` / `Shift+T` | RB / — | Next / previous theme |
| `Ctrl+R` (Windows) | View + RT (Windows) / View + RB (Linux) | Rotate Display |
| `Ctrl+F` / `F11` | View + LT (L2) | Toggle fullscreen (Windows private host) |
| `Ctrl++` / `Ctrl+=` / `Ctrl+-` | View + X / View + A | Increase (+ or =) / decrease (-) terminal font size |
| `Ctrl+0` | — | Reset terminal font size (keyboard only, where supported) |
| `Q` | View + Menu | Quit |
| `/` | Y (Windows) / View + B (Linux) | Search library or HELP |
| `S` / `F3` | View + LB (Windows) | Setup |
| `F` | LT (Windows) | Switch keyboard / controller footer hints for this session |
| `A` / `F4` | View + RB (Windows) / View + LB (Linux) | Appearance |
| `R` | Y (Arcade Setup only) | Refresh ARCADE index, GAMES metadata, or both represented sources in an open playlist; Arcade Setup always refreshes ARCADE |

For playlist-specific creation, rename, removal, and confirmation controls, see [PLAYLISTS](#playlists). Collections open and play only in PLAYLISTS, never as filters on ARCADE or GAMES.

Standalone View switches sources; RB cycles themes in ordinary contexts. View/Menu/RB standalone actions fire on release. Hold View first for chords. On Windows, View+LB opens Setup, View+RB opens Appearance, View+LT toggles fullscreen, View+RT rotates the display, and LB saves to a playlist. Y searches and View+B opens About; View+Y opens the User Guide; standalone Menu is reserved outside contextual actions. RT opens Categories in the library; contextual Y and trigger actions in editors are unchanged. LT switches footer hints for the session. Each fresh trigger press fires once; chords suppress standalone actions. View+X increases font size and View+A decreases it. A opens editable form fields. View+Menu requests quit. Linux retains its existing controller mappings. L3/R3 have no launcher action.

**Desktop icons:** The source installer puts Marchine icons in `~/.local/share/icons/hicolor/` and creates a desktop entry when Foot is available. Release archives include the same 128/256/512 px icons; see the prebuilt install commands above.

**Running version:** The HELP screen's source bar shows the compact release number derived from the running executable. Development commit details are hidden there; use `marchine --version` for the full build identifier. The searchable HELP reference and embedded User Guide provide controls and detailed guidance.

**Font zoom:** Foot already supports `Ctrl++`/`Ctrl+=` (larger), `Ctrl+-` (smaller) and `Ctrl+0` (reset). The View+X/A controller chords send those existing Foot zoom keys to the **focused Marchine desktop window on Hyprland**; they require `hyprctl` and do not change global Foot settings. Outside Hyprland or when run inside another terminal, use that terminal's own font shortcuts. No font size or window size is saved by Marchine. The shared layout adapts to terminal cells: the original complete fightstick appears only when it fits, and optional metadata uses remaining space, and HELP keeps search accessible while the reference scrolls. If the terminal falls below 80×34 cells, a resize hint replaces the full UI; View+A is still accepted to shrink the font. The terminal manages all window geometry. Signal themes match the terminal canvas where runtime default-color commands are supported; the original four retain their prior appearance.

**Optional display rotation (Linux):** `View + RB` invokes the [Hypr Rotate](https://github.com/Magik23/hypr-rotate) executable (`hypr-rotate`) from `PATH` if installed. Marchine does not install, configure, or depend on that utility, Hyprland, or Omarchy. Without the utility, Marchine remains fully functional and displays a nonfatal status message. Keyboard display rotation is configured separately in the desktop environment (for example `Super + Alt + R` in Hyprland), not by Marchine.

**Windows:** `Ctrl+R` or `View + RT` cycles through all four orientations (0°, 90°, 180°, 270°) on the focused private host display, without saving the mode to the registry. Windows may adjust desktop layout; use Display settings for recovery. Native acceptance pending.

**For developers modifying bindings:** Windows XInput mapping lives in `internal/gamepad/xinput_state.go`, legacy Linux chords in `internal/gamepad/chords.go`, and contextual dispatch in `internal/ui/gamepad.go`. Keep platform-specific Help, footer hints and tests synchronized.

Marchine also supports `PgUp`, `PgDown`, `Home`, and `End` for longer lists (where applicable). These navigation keys are keyboard-only.

On Linux, controller Setup does not yet have a dedicated chord; use S/F3. Compatible evdev controllers are discovered by capabilities rather than fixed `/dev/input/event*` paths. Hotplug and multiple connected controllers are supported, and held D-Pad / left-stick navigation accelerates automatically. Search supports physical typing and the controller virtual keyboard. The Windows donor uses revised XInput mapping; the Linux evdev trigger reassignment and runtime qualification are deferred to the separate Linux integration.

**Prev / Next Letter** uses only first-character buckets present in the current list. Keyboard `[` / `]` and D-pad/left stick Left/Right cycle with wraparound (the legacy Linux backend also maps LT/RT to letters); `Enter` / A confirms the jump, while `Esc` / B cancels and restores the original position.

## Setup

**Controller workflow (Windows):** View+LB opens Setup; A edits an Arcade or game field using the same existing draft, Menu applies the field, and B cancels it. On Arcade path rows, Menu saves both draft paths and Y refreshes using only saved settings. In the GAMES editor, Menu saves the whole game after individual fields are applied. ADD GAMES opens the path screen; A opens the keyboard. Menu/APPLY discovers a nonempty path without launching or saving: an exact supported file opens the game editor, while a scan opens the import preview. An empty path clears the field. Select CUSTOM GAME with the D-pad and A to configure an explicit command instead. The virtual keyboard supports lowercase, uppercase, numbers, all printable ASCII punctuation, spaces and cursor-based edits, including Windows paths and quoted arguments. Physical typing, arrow/Home/End editing, Ctrl+U, paste and Ctrl+S remain available without the virtual keyboard.

Open Setup with `S` from the library, Help, About, or Categories. Source switching with `Tab` remains restricted to the library.

Setup lists **ARCADE** first, then **GAMES**. In GAMES, select **ADD GAMES**, **EDIT GAME**, or **REMOVE GAME**. Add/Edit uses four fields (Name, Executable, Arguments, Working Directory); `Enter` edits/applies a field and `Ctrl+S` saves. In REMOVE GAME, `Enter` requests removal of the highlighted entry, while `A` (controller Menu) requests **Remove All**. Both removal actions require a separate explicit confirmation: keyboard Y, or select YES with Right and then press A. NO is the default and B cancels. Removing entries never deletes executables, shortcuts, ROMs, or Arcade settings.

**Bulk import:** On Windows, type `steam` or paste a Steam library root or steamapps/common path to preview installed Steam apps. Windows .lnk and Steam .url shortcuts are also supported. For other games, append `/**` to a directory for a recursive scan (results start unselected). Enter an exact path, immediate directory, or glob such as `~/.local/share/applications/*.desktop` or `~/Games/*.AppImage`. Marchine previews candidates in a scrolling, multi-select list (including large collections). Use `Space`/`Enter` to toggle, `A` to select all, `N` for none, and `I`/`Ctrl+S` to request import. The final save requires keyboard Y or a deliberate Right then A selection of YES; N/Esc/B cancels. In the controller preview, A toggles a row, LB selects all, RB selects none, Menu requests import. Standard Linux `.desktop` launchers use the system `gio launch` mechanism; they remain in their original locations. See the [Setup guide](docs/SETUP.md#batch-import--import-games).

Executables can be native Linux binaries, scripts, or commands on `PATH`. For Windows `.exe` games, provide a compatibility runner as the executable (for example, `wine`) and the Windows game path as an argument. Arguments support quoted paths containing spaces. While editing a field, use **Ctrl+Shift+V** to paste clipboard text in Foot. **Ctrl+S** applies the current text and saves immediately (no separate Enter required); Enter applies (and moves to the next field in the game editor), and Esc cancels the field edit. Foot uses Ctrl+Shift+C to copy selected terminal text. Marchine ignores Ctrl+C on all screens; use Q to quit. In Arcade Setup, Ctrl+S saves the Arcade settings; R refreshes the Arcade index using the saved settings **without saving pending edits**. GAMES entries update as soon as they are saved in Add/Edit; R does not refresh GAMES.

The two primary Arcade fields are deliberately neutral:

```text
EMULATOR EXECUTABLE
PRIMARY ROM PATH
```

The current automatic driver is MAME, but the executable + ROM-path relationship is intentionally reusable for future command-line emulator drivers.

Configuration is stored at:

```text
~/.config/marchine/config.toml
```

Help is a searchable, continuously scrolling reference. Up/Down scrolls one row, Left/Right scrolls a page. Legacy Linux triggers also scroll the reference. / searches shortcuts and descriptions from the first character; Enter retains matching entries and Esc restores the previous filter and position. Y (Windows) / View+B (Linux) opens a floating virtual keyboard in every library and Help. The alphabetical grid starts on A and includes digits and common title punctuation; SPACE and DEL are grouped on the left, CLEAR and APPLY on the right; A confirms a character or action, X deletes before the cursor, Y inserts space, LB switches case, RB switches symbol page, LT/RT moves the insertion point, APPLY or Menu applies, B cancels and restores the previous filter and selection or Help reading position. Physical search edits the permanent search field directly; the floating virtual keyboard types into that same field without a duplicate input. Enter applies, Ctrl+U clears the draft, and Esc cancels. Esc/B after acceptance clears the filter before normal Back navigation, including in open playlists and Help. Help retains matching entries and section headings until cleared or Help is reopened. Both input methods preview matches without allowing underlying result navigation until acceptance. The virtual keyboard is centered in the terminal. The underlying view and artwork are preserved outside the opaque keyboard rectangle and restored on dismissal. H (or LB on Linux) toggles Hide Non-Arcade in the library or categories. ALL and ARCADE ONLY are always available in Categories and set the same persistent scope; other categories respect that scope. A/F4 or View+RB (Windows) / View+LB (Linux) opens Appearance; Left/Right or Tab/Shift+Tab switches lists (controller D-pad/left stick Left/Right or View), Enter/A applies, Esc/B returns. I/F1 Help, S/F3 Setup, A/F4 Appearance and O/F9 About switch directly between ordinary main sections; pressing the current section key returns to the source root. G/F2 opens the User Guide; Esc/B or G/F2 returns to its origin. I/F1 from GUIDE opened over HELP restores the existing filtered reference. Active text entry and confirmation dialogs retain priority. Nested form operations are protected from section changes that would replace their drafts; HELP and GUIDE (once text entry is suspended) remain available. Ctrl+K/F1 (controller X outside the virtual keyboard, View inside a form keyboard) opens Help from nested editors, pickers and import workflows without discarding drafts; Esc/B clears an accepted Help filter first, then resumes the operation. I remains text or Import where applicable. F6 or controller View toggles footer hints during physical text editing. While the controller keyboard is open, its local hints are shown in either session hint mode. Hold Up/Down in large libraries to accelerate on controller and terminals that report key repeats. Confirmation dialogs do not offer Help. Backgrounds are independent of themes; Match Theme restores the recommended canvas. Existing background identifiers are retained. T/RB cycles themes outside contextual overrides; Shift+T reverses. Theme identifiers and persistence are unchanged. Q or View+Menu requests exit directly; Esc/B at a library root also requests exit with NO selected by default.

You can create a starter configuration explicitly with:

```bash
marchine --init-config
```

An empty ROM path allows Marchine to use MAME's configured `rompath` and common Linux MAME locations.

### Arcade category metadata

Marchine does not scrape online game databases.

The development build can embed CatVer 0.289 (revision 11.05) by AntoPISA / progetto-SNAPS (https://www.progettosnaps.net/catver/). Embedding and redistribution of CatVer and derived classifications remain subject to explicit applicable rights. A local-only build uses `-tags marchine_no_catver` and requires no bundled file; public source distribution must also exclude uncleared data files. Do not treat this build option as resolving rights for the retained development package.

A local CatVer file overrides matching entries in the bundled copy; missing entries retain bundled classifications. A compatible saved index is reclassified from raw source values when the classification policy revision changes, without probing MAME, ROM paths or external CatVer. Changed local files are picked up on explicit refresh. Without any category source, installed games remain launchable and unknown genres are not invented. The CLI arcade diagnostic reports source hashes, source coverage and the policy revision. Configure it explicitly or place it in the Windows MAME directory (or its `folders` subdirectory), or use common Linux locations such as:

```text
~/.mame/catver.ini
~/.attract/metadata/catver.ini
~/MAME-Curation/catver.ini
/usr/share/mame/catver.ini
```

## Built with

- **Go**
- **Bubble Tea**
- **Lip Gloss**
- **go-evdev** for native Linux controller input
- **MAME** for the current automatic Arcade driver
- **TOML** for local configuration
- **CatVer** for offline category metadata

The interface is a native terminal UI. There is no Electron shell, browser renderer, artwork service, or online account layer.

## Build from source

Requirements:

- Linux
- Go **1.26 or newer**
- Git
- `make`

```bash
git clone https://github.com/Magik23/Marchine.git
cd Marchine

make test
make build

./dist/marchine --version
./dist/marchine --demo
```

For the **full local desktop installation** (binary, default config if absent, icons, and a Foot desktop entry when Foot is installed), run:

```bash
./scripts/install.sh
"$HOME/.local/bin/marchine" --version
```

The installer preserves an existing `~/.config/marchine/config.toml`. If you want only the binary with no desktop integration, `make install` remains available.

Marchine vendors its Go dependencies, so normal build and test targets can use the committed dependency snapshot.

### Desktop launch behavior

The packaged Linux desktop entry and the local Foot template both use `marchine --desktop`. Desktop launch opens Marchine fullscreen through Foot using the active monitor geometry. Marchine does not persist or manage a separate window-size preference.

Users can leave fullscreen and resize or place the existing Marchine window through their desktop compositor. On Hyprland, Marchine remembers only whether its window was compositor-fullscreen immediately before a game launch: if it was fullscreen, that fullscreen state is restored when the game exits; if it was windowed, the user's live geometry is left untouched. Other compositors receive no Marchine-specific runtime window management. Running `marchine` directly inside an existing terminal remains supported and bypasses the desktop bootstrap. Marchine never changes MAME fullscreen/window settings.

An optional Omarchy/Hyprland rule is provided at `packaging/omarchy/marchine.lua` to give Marchine a monitor-sized floating backing window for clean fullscreen handoffs. Packaging does not modify the user's compositor configuration.

## Project structure

```text
cmd/marchine/        program entry point and CLI flags
internal/config/     TOML configuration and path handling
internal/gamepad/    Linux evdev discovery, normalization and repeat handling
internal/library/    normalized launchable game model
internal/mame/       MAME indexing, local metadata and Arcade cache
internal/ui/         Bubble Tea model, views, themes and terminal sculpture
docs/                architecture and project notes
packaging/           distribution packaging work
scripts/             local install helpers
```

## Design boundary

Marchine deliberately separates responsibilities:

```text
MAME
  machine identity
  machine metadata
  ROM dependency rules
  emulation

CatVer
  bundled or external category metadata

Marchine
  local indexing
  saved records
  search and filters
  category views
  launch orchestration
  terminal interface
```

The guiding idea is simple:

> **MAME defines what the games are. CatVer helps describe what kind of games they are. Marchine remembers the result. The user decides when to refresh it.**

## Small by design

Marchine deliberately does not try to become a game database.

- no artwork scraping
- no account layer
- no ratings or reviews
- no achievement system
- no ROM-file modification
- no provider/store wall
- no encyclopedia sprawl

It indexes what you own and launches it cleanly.

## Status

Marchine is an active Linux-first project. The current automatic Arcade driver is MAME; additional command-line emulator drivers are possible when they fit Marchine's simple model:

```text
EMULATOR + ROM PATH → INDEX → EXECUTE
```

## Make it yours

Restoring an arcade cabinet? Turning an old computer into a dedicated game machine? Building a vertical TATE setup or putting the finishing touches on a Hyprland desktop?

Change the artwork, adapt the controls or try a new layout. If you share your build, tell us what you changed and what you learned along the way. A small detail from your setup might help the next builder.

**You’ve got the tools. We can’t wait to see what you’ll build with them.**

*Built by Albenoir Studio. Reimagined by you.*

## Credits

**Marchine — Game Machinery.**

Created and developed by **Pierre Dionne**.

An [**Albenoir Studio**](https://albenoir.com) project.


## License

Copyright © 2026 Pierre Dionne (Albenoir Studio).

Marchine for Linux and Windows is licensed under the [GNU General Public License version 3](LICENSE) (GPL-3.0-only).

