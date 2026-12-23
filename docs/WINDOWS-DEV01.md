# Marchine — native Windows DEV01

Baseline: supplied Git archive commit `a5319a58037ee81b77f31f7b63a432228581cee7` (v1.28.2).
This development build is for Windows 11 x64 and Windows Terminal, no WSL, Python, MSYS2 or extra controller middleware. Work on `windows-port`, not `main`. Marchine on Windows and Linux is licensed under GPL-3.0-only. This development kit builds from source.

## Development launch — DEV01F fullscreen private host

DEV01F supersedes the uninstalled DEV01E and applies directly over DEV01D. It is the first isolated-host milestone, now with true fullscreen startup. The Windows Terminal host is the official stable unpackaged Microsoft release v1.25.3131.0 (x64). The development installer retrieves the release asset through Microsoft's official GitHub repository, validates its SHA256 against release metadata, preserves the distribution, and stages it under `%LOCALAPPDATA%\Marchine-dev\host`. A `.portable` marker and app-owned `settings\settings.json` place host runtime state and settings there, not in the system Terminal's profile fragment or settings. No system installation, PATH change, registry change, change to global Terminal settings, or fallback to `wt.exe`. The old DEV01D profile fragment is intentionally untouched for rollback.

The installer runs native Windows host tests and builds both binaries from vendored source. It uses installed Go 1.26+ when available; otherwise it verifies and extracts the official Go 1.26.0 x64 development ZIP into Marchine's local build tools folder, without a system install. The planned itch.io installer will ship ready-to-run binaries. Source and new host are staged; DEV01D binaries are backed up. Ordinary Terminal can remain open. No commit/push.

Private settings live in `packaging/windows/portable-terminal-settings.json`; the installer configures a single Marchine profile with a fixed 10pt Cascadia Mono default (retained static startup preference). It controls native borderless fullscreen startup, F11 native toggle, native centering, initial 124 x 48 grid, default profile, no persistent window layout restore, no tabs in caption and no always-visible tab strip, dark opaque host, padding 8,0,8,8, hidden scrollbar, no bell, app-specific color/font defaults, built-in profile hiding, and unbinding accidental host shortcuts for new tabs, split panes, command palette, search, and settings. Font zoom, OS window motion/resize/snap/minimize/maximize/close/fullscreen and ordinary paste/copy are not blocked. No security lockdown is intended; dev can inspect private settings on disk. App renders runtime background and DWM theme matching as before.

The launcher uses the exact sibling `host\WindowsTerminal.exe`, .portable marker and installed private settings. The display simplification removes the previous adaptive 10–5pt font tiers, primary work-area/DPI estimates, percentage-based restored grid and per-launch settings regeneration. The private settings specify a native initial 124 x 48 grid because the default Terminal grid is too small for Marchine. Native centering remains enabled and initialPosition is omitted. The grid is a startup preference, not a window lock. Windows Terminal owns DPI, fullscreen, centering and window sizing; the normal launcher passes neither --size nor --pos. The previous reactive DPI repair is removed after visually unacceptable native acceptance. No automatic resizing remains. F11 FULL/WINDOW remains in Windows private-host footers, including the too-small recovery screen where space permits. The shared 124 x 48 content gate is unchanged. Keyboard and controller font zoom remain native and session-only. The 10pt trial restores the previously used nominal font without expanding the 124 x 48 grid. It requires native acceptance, especially on smaller/high-DPI displays; smaller-window fit is not yet qualified. The verified native adapter still requires both the unique launch title and exact private host process image before styling or controller input; cold-start discovery allows up to eight seconds.

Owner tests: leave ordinary Terminal open; launch existing Marchine DEV01 shortcut; confirm private terminal process path and local settings, true fullscreen (no border/title bar/taskbar), F11 to native normal window with blank title and icon-free caption, branded taskbar, automatic theme/border matching, resize/snap/maximize/restore and Ctrl+plus/minus; verify accidental Ctrl+Shift+T, Ctrl+Shift+P, Ctrl+, and pane shortcuts do not open host UI. Ordinary Terminal and reader apps remain unchanged. Check at 100%, 125% and 150% Windows scaling and on the smaller laptop. Portable Terminal may show a one-time official first-run notice; accept and relaunch if needed. All native behavior requires this acceptance on the real machine. The current kit is development-only and not production distribution.

## Appearance

The four original Marchine foreground palettes are unchanged. T cycles theme immediately, and Info (I) > Quick Settings > Background > Enter cycles Match theme (default), Original Dark, Midnight Navy, Charcoal, Amber Night independently. Only the verified dedicated session displays the background setting. Legacy canvas preferences remain private-Windows-only. The eighteen Signal themes use the same coordinated terminal defaults on Windows and Linux; their matching canvas overrides any saved legacy fixed color without discarding that preference. The actual canvas is controlled by Bubble Tea's native View.BackgroundColor, including empty space; the caption follows it and the border blends with theme accent/rule. No top blank application row in the dedicated Windows view; keep one bottom gutter plus physical bottom padding. DEV01A reclaims two unused separator rows above the anchored footer across all dedicated Windows views. Existing Linux geometry is retained. Owner approved DEV01 overall look, then requested tighter footer spacing and a slightly smaller window. DEV01A adjusts only those proportions and corrects the MAME ROM-path example; native host identity and runtime behavior remain unchanged. No fixed production size or custom titlebar.

Native window binding verifies a unique random launch marker, Windows Terminal window class, live PID, exact private host image path and handle. It does not use an arbitrary foreground HWND. Window colors, icons and shell identity are scoped to that window; title is blanked; restore on normal exit where still safe. DEV01D corrects the transparent small icon creation by supplying the actual executable module handle (matching our reader ports), applies the branded large icon first and transparent small icon last, and logs native icon readback. Native DWM colors and taskbar identity are unchanged. Icon persistence and real Windows geometry still require owner visual acceptance. Shell property store sets relaunch metadata before AlbenoirStudio.Marchine.Dev and verifies readback. Caption control hover/focus follows the OS. There may be a transient marker at startup or after Terminal-managed window changes; ordinary Terminal stays unchanged. Log: `%LOCALAPPDATA%\Marchine-dev\native-window.log` (native icon readback). No controller events are delivered if the dedicated window cannot be verified.

## Runtime, MAME and controllers

Config: `%LOCALAPPDATA%\Marchine-dev\config\config.toml`, cache: `%LOCALAPPDATA%\Marchine-dev\cache\arcade.json`. No Linux data migration, ROM copying or file removal. Config and cache replacement use MoveFileEx with replace/write-through. Explicit Windows absolutes recommended for MAME EXE and ROM paths. MAME discovery, showconfig/listxml/version and launch use the MAME executable directory on Windows to support portable MAME installations. Existing cache-first and non-destructive refresh policy remains. Game import previews trusted .exe files, installed Steam apps, .lnk and Steam .url shortcuts; .bat/.cmd and Linux .desktop import are not automatically imported on Windows. Native Windows argument quoting preserves backslashes. Windows graphical EXEs launch in their configured directory or executable folder; Marchine remains behind the game; console-interactive games and detached game launchers may need future explicit handling.

XInput polls up to four slots, maps the existing generic actions/chords and repeats navigation. No input from a background or non-verified host, while a game owns the session, or until neutral after focus/reconnect. View+Menu Quit, View+Y save, RB theme, LB hide non-arcade, triggers/axes letter navigation. View+X/A requests native Terminal font zoom through a foreground-verified private host shortcut; physical Windows acceptance pending. View+RB or Ctrl+R requests native runtime-only rotation of the focused private host monitor, cycling through all four orientations (0°, 90°, 180°, 270°). The current mode is tested before applying; no registry update or Hyprland command. Native acceptance pending. Windows may adjust desktop layout; use Display settings for recovery.

## Acceptance

1. Launch desktop shortcut (real mode, no ROMs is fine), screenshot home and Info. Confirm brand taskbar icon and caption/canvas/border match, no top title text/icon, footer fits inside viewport; move/resize/minimize/maximize/snap normally.
2. Press T through all 22 palettes; Info background choose two fixed colors then Match theme; exit Q and reopen, verify saved choices and titlebar updates. Check ordinary PowerShell and both sister apps unchanged.
3. Test MAME real local install: S Setup MAME EXE and ROM path; save Ctrl+S, R rescan. Launch one owned ROM, return, compare path and existing MAME settings. Test one installed GUI EXE through GAMES, playlist save, native quoting and import.
4. Plug XInput pad; D-pad/left stick, A/B, X/Y, shoulders/triggers, View/Menu; confirm no action while other app or game focused, hold a button while switching back, verify neutral re-arm.
5. DEV01 is not a verified Windows-native release. Linux test results and Windows cross-build prove compilation, not actual DWM/Terminal COM behavior. Verify the native-window log and screenshots on the owner machine before release.


## Follow-up: Windows game import (Steam)

Extends the existing Import Games preview with local Steam manifest discovery, standard Windows Shell Link and Steam URL shortcuts, and explicit recursive directory scans. Existing DEV01 behavior above is the historical baseline. Windows live acceptance is pending: import an installed library with multiple drives, reimport, launch through Steam and verify focus/playlist persistence; test a trusted .lnk and a recursive standalone games folder. No new configuration schema or dependency.

## Mixed-DPI evidence and rejected recovery (2026-12-23)

The 8pt simplified launch's settled restored grid was 124×48 at DPI 96 (outer 776×623), 116×48 after transfer to DPI 120 (970×779), and 124×48 on fresh DPI 120 launch (1030×777). Explicit `--size 124,48` did not help. Fullscreen at 120 DPI was 237×79 on both paths. The independent console viewport agrees with settled events.

The two-stage reactive correction was functionally successful but rejected for visible secondary resizing and a brief black window. Native log 798–805 shows a 124×48 request settling at 123×48, then a 125×48 request settling at 124×48 (outer 1034×785). Native fullscreen remained usable; reverse transfer reached 132×48 (827×628), not the original geometry. Repeated drift was not ruled out. Both active repair/compensation policies and their timers/CSI window requests are removed; no redraw suppression, hiding, synthesized resize event or substitute resize path.

The historical archive differs in four relevant startup mechanisms: adaptive 10–5pt profiles, primary monitor PMv2 work-area planning with thread context restored before process creation, matching private defaultProfile/new-tab profile and settings regenerated before spawn, and percentage-based initial geometry passed via settings and --size. Both accepted historical launch plans selected **10pt** (167×57 at DPI 96, 136×51 at DPI 120; estimated outer geometry, not measured cells after transfer). A larger historical grid could have concealed grid loss. Explicit 8pt per-profile and --size experiments did not remove the current loss. The Terminal maintainer describes proportional physical window resizing versus nonlinear rounded font metrics in [#11462](https://github.com/microsoft/terminal/issues/11462). Actual 10pt metrics on this host and their proportionality are not established.

## Current native-first responsive candidate (2026-12-23)

Marchine adapts to the terminal; the terminal manages the window. The private
Terminal version, native fullscreen/centering, initial 124×48 grid and fixed 10pt
Cascadia Mono profile in this source snapshot are unchanged. These are static
preferences, not minimum content dimensions or a request issued after motion.
No reactive sizing, adaptive font, monitor-based geometry, DPI measurement,
F12 interception, resize filtering or delayed correction. DPI diagnostics and
the internal diagnostic CLI flag are removed; ordinary native-window logging
continues. The shared renderer now supports 80×34; exact transferred capacity
need not equal fresh capacity. 10pt alone was not proven a DPI fix.

### Native acceptance (development only)

1. Close Marchine and its private host, build/install DEV01F, then use the normal
   shortcut (no environment variable). In fullscreen verify the new sculpture,
   metadata and source navigation. Press F11 and resize the restored window
   smaller/larger; verify the art scales or disappears without losing controls.
2. Drag from 100% to 125%, then back, with the window restored. F11 on each monitor;
   manual zoom larger/smaller/reset and controller zoom must remain native.
   No secondary forced resize/black flash. The grid may change; the app remains
   usable when it is at least 80×34. Try 150%, smaller laptop, and all four display
   orientations; restore orientation afterwards. Below the minimum verify recovery.
3. Cycle all four legacy and eighteen Signal palettes; confirm full canvas, caption,
   borders, overlays, selection, artwork and saved preferences after restart.
   On a legacy theme change the fixed canvas, visit Signal, return to legacy.
   Leave ordinary Terminal and sister apps unchanged.
4. Exercise category modal, library launch/return, GAMES/Steam import preview,
   playlist operations, setup/editing, Info help pages and exit confirmation.
   Use non-destructive fixtures for removal and import; cancel confirmations
   with B/Esc. Test both keyboard and controller.

These checks and the full Go suite must pass before promotion. No claim of native
runtime acceptance is made by the source-only patch.
