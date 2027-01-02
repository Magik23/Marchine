# Marchine validation checklist

This file is a reproducible release checklist, not a claim that every command was run in every environment.

## Source gate

Run from the repository root:

```bash
make clean
make check
make build VERSION=production-check
./dist/marchine --version
./dist/marchine --demo
bash -n scripts/install.sh
bash -n packaging/finalize-aur.sh
bash -n packaging/verify-aur.sh
```

Expected version output for the command above:

```text
marchine production-check
```

`make check` verifies:

- `gofmt` cleanliness for `cmd/` and `internal/`;
- `go test -mod=vendor -count=1 ./...`;
- `go vet -mod=vendor ./...`.

## Toolchain matrix

CI must pass on the supported Go lines declared in `.github/workflows/ci.yml`.

Before a release, the current CI also runs:

```text
govulncheck ./...
staticcheck ./...
shellcheck scripts/install.sh packaging/finalize-aur.sh packaging/verify-aur.sh
desktop-file-validate /tmp/marchine-foot.desktop
desktop-file-validate packaging/marchine.desktop
```

## Functional smoke checks

Use a real MAME installation and a small known ROM set to verify:

1. cache-first startup opens without a forced `mame -listxml` scan;
2. `R` performs one refresh at a time;
3. explicit `rom_paths` index and launch using the same paths;
4. multiple explicit ROM paths survive editing the primary path in Setup;
5. clearing the primary Setup path restores auto-detection;
6. MAME games launch without Marchine-injected rotation flags and follow MAME's own display configuration;
7. temporarily removing/unmounting the ROM source keeps a valid saved library and reports the degraded state;
8. `marchine --doctor --rescan` exits nonzero for a real operational diagnostic failure;
9. GAMES entries can be added, edited, removed, saved and reloaded after restarting; removal never deletes the executable;
10. the GAMES source launches both a directly configured executable and an executable with arguments/working directory, and returns to Marchine according to the launched process's behavior;
11. Foot `Ctrl+Shift+V` paste works in active game/Arcade fields and `Ctrl+S` saves the active value without pressing Enter first;
12. `Ctrl+C` does not quit Marchine, while `Q` and View + Menu still do;
13. saving Arcade settings and refreshing Arcade are separate operations; Setup `R` doesn't save pending edits or refresh GAMES;
14. View + X / View + A adjust Foot font size on a focused Marchine Hyprland desktop window, preserving standalone View/X/A behaviors and previous View chords.

## v1.27.0 import and safety smoke checks

From **Setup → GAMES** verify:

1. `IMPORT GAMES` accepts an exact path, immediate directory, and a simple glob for native executables, scripts, AppImages, and `.desktop` files; no candidate runs during discovery.
2. Preview navigation (`↑/↓`, `Home`, `End`, `PgUp`, `PgDown`) scrolls a large list without losing off-screen selections. `Space`/`Enter` toggle one entry, `A` selects all, `N` selects none; the count tracks the selection.
3. Duplicates are visibly identified and cannot be imported twice. Importing adds only selected new entries and retains them after restart.
4. `I`/`Ctrl+S` opens the final import warning, **`Y`** confirms on keyboard; Enter and controller A alone do not. Right then A explicitly selects YES. `N` and `Esc` cancel without saving.
5. Linux `.desktop` files launch via GIO when their underlying launch targets are available; a short-lived handoff does not forcibly refocus Marchine.
6. `REMOVE GAME` removes one entry with confirmation; `A`/controller Menu requests Remove All. **`Y`** completes either removal on keyboard; Enter and controller A alone cannot accept. Right then A explicitly selects YES. No physical files or Arcade configuration are deleted.
7. Setup is reachable with `S` from Help, About, and Categories; navigation back does not get stuck in earlier screens. `Tab` does not switch sources from Help or Setup.
8. All 22 themes show accent-colored keys, ordinary action labels, and whitespace between hints across Library, Help, About, Categories, Setup, GAMES editor/removal, and import/confirmation footers.

## v1.28.0 playlist, identity and UI smoke checks

This is an acceptance checklist, **not a claim that every step has been performed**. Use a disposable test game/collection for destructive actions; protect the real `config.toml` with a backup before testing migration or downgrade behavior.

1. `Tab` / controller View cycles **ARCADE → GAMES → PLAYLISTS**. At the PLAYLISTS manager root, `Esc`/B does nothing; inside an opened playlist it returns to the manager.
2. Create (`N`) and rename (`R`) a playlist, reject blank/duplicate names, and cancel naming with Esc. Empty collections are allowed.
3. From both ARCADE and GAMES, save a highlighted game with `P` / LB (Windows) / View + Y (Linux) to the **same existing playlist**. Verify the picker marks an already-added entry `[ADDED]`, does not duplicate it and leaves the user in the original source.
4. Open that playlist and launch an available MAME game and a configured executable from the same mixed list. Search filters only the opened list; restarting retains the chosen order and both references.
5. `D` removes an entry inside an opened playlist or a whole collection in the manager. Physical Y or Right then A explicitly confirms; NO is default, and N/Esc/B cancel. Underlying games, executable files, ROMs and GAMES entries are untouched.
6. Remove a disposable configured GAMES entry referenced by a playlist; the missing item must remain `[UNAVAILABLE]` and must not launch another game. Reordering or editing other GAMES entries cannot retarget its reference.
7. For a copied **v1.27.0** config lacking game IDs, confirm Marchine loads without reimport. IDs appear on the next normal save, not at mere startup; a subsequent restart resolves the original playlist items.
8. Across ARCADE, GAMES and PLAYLISTS, source-bar counts stay inside the frame, the playlist manager uses normal panel geometry, and shortcut footers prioritize local actions before `TAB SOURCE`, Info and Quit. Check singular/plural labels and all 22 themes at **80×34** or larger.
9. HELP shows `ABOUT MARCHINE`, a **SOURCES** explanation, the documentation URL, and optional Hypr Rotate with `Super+Alt+R` labeled **Suggested** (not preinstalled/default). The running version appears once in the source bar.
10. On a supported Hyprland/Foot desktop, the temporary cursor timeout must not hide the pointer on the desktop after blur/game launch/exit. Marchine must not set global `cursor.invisible`, persist Hyprland settings, or require Hypr Rotate to run.
11. In a mixed PLAYLISTS collection, confirm game rows no longer append `[ARCADE]` / `[GAMES]`; selecting MAME and native entries shows the correct `SOURCE: ARCADE` / `SOURCE: GAMES` in the detail panel. Confirm metadata and launches still work, and `[UNAVAILABLE]` remains visible for missing references.

Suggested pre-tag checks from the repository root:

```bash
go test ./...
git diff --check
git status -sb
```

## UI smoke checks

Verify at **80×34**, 90×36, the observed 116×48 and 123×48 mixed-DPI
restored sizes, 124×48 and large fullscreen/portrait grids:

- Library remains two-column with progressive metadata columns; selected title,
  detail, status and both bottom panel borders are visible.
- Original ASCII fightstick retains native glyph geometry and theme Accent;
  graceful omission protects metadata on small grids.
- All 22 themes remain legible; Signal themes coordinate the entire canvas;
  the original four retain legacy palette/canvas behavior.
- Help, About, Categories, Setup and Library retain an anchored footer.
  Help search remains pinned; Up/Down scrolls and Left/Right advances by a viewport.
- Below 80×34 only the resize/zoom hint is shown; View+A still decreases font size.
- Info's compact version label has no Git hash.
- Setup ARCADE precedes GAMES, picker/editor/import/playlist actions and
  confirmation text remain accessible, including the final row of long lists.
- Verify native manual resize, font zoom/reset, F11 and mixed-DPI transitions;
  the actual grid need not be 124×48. Do not require pixel-identical sizes.
- Confirm ordinary Terminal/Foot settings and other apps are unaffected.

## Release artifact gate

For a real tag `vX.Y.Z`:

```bash
make clean
make check
make build VERSION=X.Y.Z
test "$(./dist/marchine --version)" = "marchine X.Y.Z"
```

The GitHub release workflow is responsible for the final archive and SHA-256 file. After publication, verify the archive contains the executable at `marchine-X.Y.Z-linux-amd64/marchine` plus all three icon files under its `share/icons/hicolor/` tree. Check the README's prebuilt installation instructions against that exact layout, then apply `docs/releases/vX.Y.Z.md` as the GitHub Release body (the workflow currently generates notes by default).

## AUR gate

Only after the real GitHub tag exists:

```bash
./packaging/finalize-aur.sh X.Y.Z
./packaging/verify-aur.sh
```

Before submitting/updating the AUR repository, confirm:

- `packaging/PKGBUILD` contains the real source SHA-256;
- `packaging/.SRCINFO` exactly matches `makepkg --printsrcinfo`;
- `makepkg --cleanbuild --force` succeeds on Arch;
- `namcap` is clean or every remaining warning is understood and intentional;
- ideally, repeat the package build in a clean Arch chroot.

## HELP, appearance and controller search (development candidate)

- Test HELP browsing and search at 80×34, default restored, fullscreen, portrait and after resizing. Verify Setup settings remain reachable, every directory section can be scrolled, single-character and multi-word matching, deletion back to one character, no-match and clear behavior, Enter returns to a match and Esc restores the previous directory position.
- Test F1 Help, F2 User Guide, F3 Setup, F4 Appearance and F9 About from each main section, including same-key return, text focus, unsaved Setup drafts and destructive confirmation. Verify View+RB opens Appearance and selection highlights only the label. Test Esc/B at each root, nested Back, NO default and direct exit cancellation. Cycle all 22 themes forward/backward, including rapid changes; check the temporary notice, restart persistence, save-failure feedback and legacy fixed/Signal matched canvas behavior.
- On a real XInput controller, tap Y and type in each open game list and HELP. Check D-pad/left stick repeat, X delete, Y space, LT/RT caret, LB case, RB symbols, Menu apply and B close/cancel; never launch or delete while editing. Verify LB saves to playlist without changing scope, View+Y opens User Guide, View+B opens About, standalone Menu does nothing outside contextual actions, View+RB, View+Menu, View+X/A, standalone B/LB/RB/View/Menu, focus loss and neutral rearm.
- Recheck artwork omission/restoration, primary footer anchoring, native F11/rotation and ordinary launch/return. Qualify the shared code separately on Linux/Foot/evdev before synchronization; no Windows host or configuration format changes in this iteration.

## Windows controller accessibility iteration

- Verify F/LT switches only footer presentation; restart resets to keyboard hints. F stays literal in text. No automatic switching by input device. View+LB opens Setup; RT opens Categories; View+RT rotates display; View+LT toggles native fullscreen once per fresh press and suppresses standalone hints and source cycling. Test both release orders, focus loss, and holding LT/RT without repeats. D-pad/stick horizontal still previews letter jumps; all existing View chords survive.
- From the controller alone, configure both Arcade paths, apply each field, save the paths, then refresh (without accidentally saving any pending draft). Use mixed case, drive letters, backslashes, spaces, digits and symbols. Test moving the caret, inserting inside existing text, deleting, clearing, cancellation and physical keyboard/paste in the same field.
- Manually add and edit a game with name, executable, arguments and working directory. Preview and select an import (including Steam on Windows). Verify validation failures retain editable text and never save until explicitly accepted. Create, rename, populate, open, resume and delete a disposable playlist.
- For each game removal, Remove All, playlist removal/deletion and import confirmation: NO is selected initially, repeated A and held directions cannot authorize it, B cancels, fresh Right then A accepts. Verify the selected target remains fixed, including during an Arcade refresh. Physical Y/N/Esc retain their established behavior.
- Exercise searchable fixed fields in ARCADE, GAMES, opened PLAYLISTS and HELP. Test cancel, accepted-filter clearing, nested F1/View Help and restoration of active form, cursor and virtual keyboard page. Check both footer modes and all editable fields at 80×34, 124×48, portrait and fullscreen; the keyboard must not hide the active field or anchored footer. No new Linux evdev mapping is authorized by the Windows donor tests.

## Windows startup busy-pointer refresh (development candidate)

- With the mouse stationary over the launch area, start Marchine repeatedly from the desktop shortcut. Confirm a persistent busy spinner no longer remains after startup; a brief shell startup flash is acceptable. Test default fullscreen and the restored window, including mixed DPI/negative monitor coordinates.
- Launch with the pointer outside Marchine, then enter normally. Verify no forced cursor change over an unrelated foreground window, native caption, resize border, or when moving the pointer during startup. Direct console/core launch and ordinary Windows Terminal must remain unchanged.
- Check first mouse movement, keyboard/controller cursor hiding, Alt+Tab, F11, zoom, rotation, game launch/return and exit. The refresh must not steal focus or leave cursor visibility altered.
- Inspect the single `Startup cursor initialization:` entry in the existing native-window log for a failed visual test. "message queued" confirms only native message queue acceptance, not visible cursor clearance. No retry or delayed repair is expected when eligibility fails.
- Run the full Windows Go vendor suite and qualify on a second Windows machine when available. Keep the existing private Terminal version; do not transfer to other products or Linux until native acceptance.

- With Windows Mouse Vanish enabled, allow the pointer to remain visible at startup until normal keyboard or controller interaction. Verify smooth restoration on mouse movement. With Mouse Vanish disabled, verify normal pointer visibility and independent busy-image correction. Restore the original preference after testing.
- Hold a keyboard modifier during startup and verify no synthetic keyboard input or unexpected application input. Startup and game return use the same guarded busy-pointer refresh; neither requests pointer hiding.

## Windows launch feedback and game return

- Close Marchine, install the tested development build and launch from the desktop shortcut. Compare pointer visibility and first movement with the previous build. A brief Explorer flash can occur before Marchine controls any process.
- Leave the pointer stationary inside the private Terminal. Repeat a previously affected game twice, then compare a direct EXE, a Steam URI with Steam open and closed, a Windows shortcut, a direct GOG game, and MAME. Include a mixed playlist and controller launch. Check the pointer on return before moving it.
- Check an executable with arguments and a custom working directory. Verify a missing target reports failure and leaves input usable. A Shell request can complete before the game opens.
- Try an unrelated app switch after browsing resumes, a pointer outside the client, F11, rotation and regular keyboard/controller input. No focus stealing, altered game pointer, or new cursor hiding is expected.
- If a case fails, capture the launch type and the matching `Startup cursor initialization` and `Game cursor refresh` lines in `%LOCALAPPDATA%\Marchine-dev\native-window.log`. Check the Steam handoff route and Alt+Tab back twice before exiting. Expect checks on completion and focus returns until browsing resumes. A refused check while another application owns the foreground is intentional.
