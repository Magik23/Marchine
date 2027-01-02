# Marchine User Guide

Game Machinery. — Albenoir Studio

## Getting started

Marchine is a terminal-native game launcher. ARCADE indexes MAME games, GAMES launches installed applications and games, and PLAYLISTS brings both together in personal collections.

Install Marchine using the package or build instructions in the repository README. Marchine does not supply commercial games or ROMs. Install MAME separately if you want to use ARCADE.

Open SETUP with `S / F3`<!--kb:open_setup-->. Configure your emulator executable and ROM path, or select ADD GAMES to configure installed games. Return to the library, select a title and press `Enter`<!--kb:confirm--> or controller `A`<!--pad:confirm-->.

## Navigation and controls

Use `Up / Down / J / K`<!--kb:navigate_up,navigate_down--> or the controller D-pad or left stick to navigate. Hold a direction in a large library to accelerate (controller and terminals reporting keyboard repeats). A fresh press moves one item; release stops movement. `Tab`<!--kb:cycle_source--> or `View`<!--pad:cycle_source--> switches sources. `Enter`<!--kb:confirm--> / controller `A`<!--pad:confirm--> selects or launches; `Esc`<!--kb:back--> / `B`<!--pad:back--> returns. `Q`<!--kb:quit--> or `View+Menu`<!--pad:quit--> requests exit. All confirmation overlays start on NO. Left/Right selects NO/YES; Enter or controller A accepts the selected choice. Esc/B cancels; keyboard Y/N remain direct shortcuts.

`I / F1`<!--kb:open_help--> or controller `X`<!--pad:open_help--> opens HELP, the searchable shortcut reference. `G / F2`<!--kb:open_guide--> opens this guide from ordinary screens, including HELP. Controller guide: `View+Y on Windows; A in HELP on Linux`<!--pad:open_guide-->. `Ctrl+K / F1`<!--kb:contextual_help--> opens contextual Help during editing. Select READ COMPLETE GUIDE to scroll through the entire manual, or select an individual chapter. Confirm switches between the directory and reading; `Left / Right`<!--kb:navigate_left,navigate_right--> selects a chapter in the directory, jumps between chapter headings in the complete guide or switches individual chapters. Back or the guide shortcut returns to the originating screen. When entered from HELP, its shortcut also returns to the existing filter and reading position.

`F`<!--kb:toggle_hints--> switches keyboard/controller footer hints; on Windows `LT`<!--pad:toggle_hints--> does the same outside text entry. HELP separates keyboard and controller references and lists platform-specific controls. Active text entry and confirmation dialogs take priority over ordinary shortcuts. Ordinary HELP, SETUP, APPEARANCE and ABOUT (`O / F9 / Ctrl+G`<!--kb:open_about-->, controller `View+B on Windows; Menu on Linux`<!--pad:open_about-->) switch directly between sections. Nested form operations keep their drafts: open contextual HELP, then GUIDE, and return before switching sections.

## ARCADE — MAME

ARCADE, GAMES and opened playlists share a responsive library layout. Wide lists show NAME, YEAR, MANUFACTURER (ARCADE), DEVELOPER (GAMES) or COMPANY (PLAYLISTS), and CATEGORY. Narrow lists show only NAME to protect title space. Every entry has one primary category, shared by the list and detail views. Rich gameplay descriptions remain separate. Missing metadata is left blank. Playlists display each game's original metadata without category filtering; the playlist manager is unchanged.

In SETUP, enter the MAME executable and primary ROM directory. `Ctrl+S`<!--kb:save_configuration--> saves Arcade settings. Controller `Menu`<!--pad:save_configuration--> saves both paths; `Y`<!--pad:refresh_arcade--> requests refresh. `R`<!--kb:refresh_arcade--> refreshes the Arcade index using saved settings, not unsaved drafts, in ARCADE or Arcade Setup.

An empty primary ROM path enables automatic detection through MAME settings and supported common locations. Additional explicit ROM paths can be configured in TOML. Saving launch paths does not itself rebuild the index.

Marchine caches Arcade metadata for fast startup. Refresh when the ROM collection or metadata changes. Select a game and launch it with `Enter`<!--kb:confirm--> or controller `A`<!--pad:confirm-->. Marchine does not replace MAME's own video, audio or input configuration.

## GAMES — installed games

Known games can display optional offline metadata. The embedded development catalogue contains 142,320 mostly Steam-derived records; coverage varies and distribution rights still require review. Search also matches available year, developer, genre and play mode. Unknown games remain playable and have no extra setup. Metadata resolves automatically at startup and after adding, editing or removing games. Press `R`<!--kb:refresh_arcade--> in GAMES to resolve metadata again from the saved game entries, without changing their launch commands or scanning for new games. The source bar shows indexing/refresh progress; success displays GAMES REFRESHED. No extra network access or config save is needed.

SETUP > ADD GAMES is the single entry point. Enter a supported file to configure it, or scan a directory/pattern for batch import. To enter a command yourself, select CUSTOM GAME with the normal navigation keys or D-pad, then `Enter`<!--kb:confirm--> / `A`<!--pad:confirm-->. Cancel the editor to return to ADD GAMES.

Both exact-file and custom entry share the game editor: display name, executable, optional arguments and optional working directory. Exact files prefill the launch details; custom entry begins blank. A duplicate direct-file launch is blocked on save, but distinct arguments or working directory can identify another game. Custom entry and editing retain their existing permissive configuration behavior. Use an installed executable or a command on PATH. Quote arguments containing spaces. Marchine passes arguments directly, without shell operators or redirection. For a compatibility runner, specify the runner as executable and the game path as an argument.

`Enter`<!--kb:confirm--> edits a field; the fixed text-entry Enter applies it, and `Ctrl+S`<!--kb:save_configuration--> saves the game. Controller `A`<!--pad:confirm--> opens a field keyboard, `Menu`<!--pad:text_apply--> applies it, and `Menu`<!--pad:save_configuration--> outside field editing saves the game. `Esc`<!--kb:back--> / `B`<!--pad:back--> cancels the current operation outside text entry. EDIT GAME preserves the entry's identity. REMOVE GAME removes launcher entries, not files on disk.

## Importing games and Steam

In ADD GAMES, the selected path is not actively editing. Confirm opens the editor (controller opens the virtual keyboard). Apply discovers the nonempty path immediately; a blank value clears it and remains on ADD GAMES. Cancel discards edits. An exact supported file opens the prefilled editor for review and save, whereas directories, globs, recursive scans and Windows Steam libraries always open the batch preview, even for one match. Invalid inputs remain on ADD GAMES with an error; they never become custom games. Use the normal footer toggle outside active text entry; F6 or controller View switches the footer during physical text editing without inserting characters. The virtual keyboard always uses its own controller instructions. D-pad Left/Right moves the caret during physical input; inside the virtual keyboard, D-pad selects keys and LT/RT moves the caret. Enter an executable path, directory or glob. Append /** to a directory for recursive scanning. Review the editor or preview before saving. On Windows, type steam or enter a Steam library root or steamapps/common path. Windows .lnk and Steam .url shortcuts are supported. On Linux, supported .desktop launchers use gio launch.

In the preview, `Space / Enter`<!--kb:toggle_candidate,confirm--> or `A`<!--pad:confirm--> on the controller toggles a candidate. Keyboard `A / N`<!--kb:select_all_candidates,select_no_candidates--> or controller `LB / RB`<!--pad:select_all_candidates,select_no_candidates--> selects all/none. `I / Ctrl+S`<!--kb:import_candidates--> or controller `Menu`<!--pad:import_candidates--> requests import. Choose YES with Right, then Enter or controller A (keyboard Y also works). Esc/B cancels the confirmation. Imported entries appear in GAMES; no game files are moved.

## PLAYLISTS — collections

Switch to PLAYLISTS using `Tab`<!--kb:cycle_source--> / `View`<!--pad:cycle_source-->. Create a named collection, then return to ARCADE or GAMES and use `P`<!--kb:save_to_playlist--> to save the selected game into a playlist. Controller: `LB on Windows; View+Y on Linux`<!--pad:save_to_playlist--> outside an open playlist.

The open collection name appears beside the game or match count in the source bar when space permits. Open a collection with `Enter`<!--kb:confirm--> / `A`<!--pad:confirm--> and launch its entries as usual. Collections can mix Arcade and Games entries. They inherit source updates automatically; press `R`<!--kb:refresh_arcade--> inside an open collection to refresh its represented source(s), including both for a mixed playlist. The completion notice waits for all requested sources; a partial or failed update is not reported as success. The rename shortcut still renames a collection in the overview. Switching sources preserves the open collection during the session. Back closes the collection after clearing any active search filter.

Use the playlist manager to create, rename or delete a collection with `N / R / D`<!--kb:new_playlist,rename_playlist,delete_playlist--> or controller `Y / RB / LB`<!--pad:new_playlist,rename_playlist,delete_playlist-->. `D`<!--kb:remove_playlist_item--> removes a selected entry from an open playlist after confirmation; controller `LB`<!--pad:remove_playlist_item--> requests removal. Deleting a collection or removing an entry does not delete the underlying games.

## Search and categories

Press `/`<!--kb:search--> in a library or HELP to search. Controller `Y on Windows; View+B on Linux`<!--pad:search--> opens the virtual keyboard. Search updates matches as you type. Enter applies; Esc cancels and restores the previous filter and position. After applying, `Esc`<!--kb:back--> / `B`<!--pad:back--> clears the filter before normal Back navigation.

`C`<!--kb:categories--> opens ARCADE or GAMES categories; controller `RT on Windows; Y on Linux`<!--pad:categories-->. ALL and ARCADE ONLY control the persistent Arcade scope; `H`<!--kb:hide_non_arcade--> toggles Hide Non-Arcade. Other ARCADE categories respect that scope. ARCADE interprets optional CatVer categories; GAMES uses offline metadata genres, controlled tags and reviewed classification rules. Each game belongs to only one primary category. ALL includes every game; UNCATEGORIZED includes games without a usable classification. In ADD/EDIT GAME, leave CATEGORY blank for automatic classification or enter one category name to replace it (UNCATEGORIZED disables classification). Old valid manual lists use their first category; saving that game normalizes the override. PLAYLISTS has no category filter. Available manual names: ACTION, ADVENTURE, BALL & PADDLE, BEAT'EM UP, FIGHTING, HORROR, METROIDVANIA, PLATFORM, PUZZLE, RACING, RHYTHM, RPG, RUN&GUN, SHMUPS, SHOOTER, SIMULATION, SPORTS, STRATEGY, PINBALL. Keyboard `[ / ]`<!--kb:previous_letter,next_letter--> or controller Left/Right in a library previews first-letter navigation; `Enter`<!--kb:confirm--> / A confirms, `Esc`<!--kb:back--> / B cancels.

## Virtual keyboard

The controller keyboard edits the same field used by physical typing. It appears centered in the terminal and displays local controller hints regardless of the session hint mode. Navigate with the D-pad or left stick and press A to insert a character. X deletes, Y inserts space, LB switches case, RB switches symbols, LT/RT moves the insertion point. SPACE, DEL, CLEAR and APPLY are available in the action row. Menu applies; B cancels. These controls are fixed.

In form keyboards, View opens contextual HELP. Back resumes the draft and keyboard. Physical text editing supports arrow keys, Home/End and Ctrl+U to clear. Terminal clipboard shortcuts depend on the host.

## Appearance and display

`A / F4`<!--kb:open_appearance--> opens Appearance. Controller: `View+RB on Windows; View+LB on Linux`<!--pad:open_appearance-->. `Left / Right / Tab / Shift+Tab`<!--kb:navigate_left,navigate_right,next_field,previous_field--> switches between themes and backgrounds. `Enter`<!--kb:confirm--> / A applies the selection. Match Theme restores the theme's recommended background. `T / Ctrl+T`<!--kb:next_theme--> cycles themes, `Shift+T`<!--kb:previous_theme--> reverses; controller `RB`<!--pad:next_theme--> cycles outside contextual overrides.

On Windows, Ctrl+F, F11 or View+LT toggles native fullscreen (fixed host controls). `Ctrl+R`<!--kb:rotate_display--> or View+RT rotates the focused display. Ctrl+plus/minus adjusts terminal font size; View+X/A adjusts it with the controller. Ctrl+0 resets terminal zoom where supported. Zoom is session-local. If the viewport becomes too small, reduce font size or enlarge the window.

Linux display rotation uses the optional Hypr Rotate utility; see HELP for the current mapping. Linux window management and fullscreen behavior depend on the terminal and compositor.

## Configuration and troubleshooting

Keep a backup of your configuration and playlists before moving installations. Linux normally stores configuration under ~/.config/marchine. Windows development installations use %LOCALAPPDATA%\Marchine-dev\config; use the path shown in SETUP for the active installation. With --config, binding files live alongside the selected config.toml.

No binding file is required. Marchine maintains keybindings.example.toml, a reference generated from its built-in default registry. It is regenerated if missing and refreshed when the defaults change. Do not edit the example itself.

For optional customization, copy the example to keybindings.toml in the same directory, or create a minimal override file. Under [keyboard], use a quoted array for each action, e.g. open_guide = ["f6", "g"]. Under [controller], assign one supported gesture per action. The generated example identifies configurable actions and their defaults. Omitted actions inherit defaults; an explicit assignment replaces the action's aliases. Use lower-case key names and shift+letter for uppercase.

A conflict with an inherited default in an overlapping context, unknown action, unsupported input, invalid TOML or empty binding rejects the entire override file. Marchine uses defaults and reports the problem in HELP. Text-entry and destructive confirmation controls, controller directions/confirm/back, and native terminal-owned controls remain protected. Ordinary section HELP and text-safe contextual HELP have separate scopes; use Ctrl or function keys for text-context operations.

Restart Marchine to apply edits. Remove an individual assignment to restore its default; rename or remove keybindings.toml to restore all defaults. Marchine never creates, edits or overwrites this optional user-owned file, including during updates. The retired keyboard.manual_game assignment is ignored with a HELP warning; other valid overrides still apply atomically. Remove it and restart to clear the warning. There is no in-app editor or reset command.

Launch acknowledgements and return messages disappear after three seconds. Other temporary status feedback expires after six seconds; short footer notices retain their existing duration. Active operations and unresolved Arcade or keybinding diagnostics remain visible in their relevant contexts. Confirmation dialogs require an explicit response.

If Arcade games are missing, verify the emulator and ROM paths, save settings, then refresh. If a native game fails to launch, check the executable, arguments and working directory. If import finds nothing, verify the path and supported file types. Removing entries does not uninstall games.

If the interface is too small, enlarge the terminal or reduce font size. On Windows, Marchine uses native terminal pointer hiding. If Hide pointer while typing is disabled in Windows Mouse Properties, the pointer remains visible. Marchine respects that preference and does not modify it.

Use HELP for the exact controls supported by your platform. The Windows and Linux editions may differ while platform synchronization is in progress.
