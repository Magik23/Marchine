# Marchine core scope

The filename is retained for project history; this document describes the current restrained core rather than a version-specific prototype.

## In scope

- Terminal-native TUI.
- Three top-level sources: **ARCADE** (MAME ROMs), **GAMES** (configured local launch targets), and **PLAYLISTS** (mixed collections).
- User-managed PLAYLISTS: create, rename, open, search, launch and delete collections containing both ARCADE and GAMES entries in one playable view; keep insertion order.
- `P` / controller View + Y saves a highlighted ARCADE/GAMES title to an existing collection, without changing the browsing source; playlists are created/opened only in PLAYLISTS.
- Playlist names require keyboard text input and destructive playlist operations require keyboard `Y`; controller navigation/launch/save remain available.
- Stable GAMES identity, lazy migration of legacy entries, atomic config persistence and unavailable-reference placeholders; removing collection references never removes original games.
- Flat generic GAMES entries managed through in-app Add/Import/Edit/Remove Setup actions or manually in TOML.
- Path-driven, multi-select import of local executables, scripts, AppImages, and standard Linux `.desktop` shortcuts; no file browser or account integration.
- Keyboard `Y` required to confirm bulk import or removal, with no changes to the referenced files on disk.
- Automatic MAME Arcade indexing from local data.
- Name/year/manufacturer from MAME XML.
- MAME launching leaves display orientation and rotation under MAME's own configuration.
- CatVer-backed Arcade categories and Hide Non-Arcade presentation filter.
- Search.
- Direct process handoff and return.
- In-app emulator executable + primary ROM-path setup.
- Multiple explicit ROM paths in config without Setup destroying secondary paths.
- Cache-first startup, explicit refresh, current-schema cache validation, and saved-library fallback.
- Four unchanged legacy themes plus eighteen coordinated Signal themes.
- Procedural cell-responsive fightstick; metadata-first detail panel.
- Consistently styled, active-theme-colored shortcut hints and responsive footer within the supported layout.
- Shared functional minimum at **80×34** cells; native terminal manages window geometry.
- Separate Info and Credits screens.
- Offline-capable vendored Go builds.

## Out of scope

- Artwork scraping.
- Game ratings or reviews.
- Achievements.
- Provider/store walls.
- Cloud accounts.
- ROM repair, renaming, or deletion.
- RetroArch core management.
- BIOS management.
- General console encyclopedia metadata.
- Automatically discovering CHD-only/directory-only MAME entries without a parent ROM archive.
- Automatic broad console-system drivers in the current release line.

Future emulator drivers are possible when they preserve Marchine's simple relationship:

```text
EMULATOR + LOCAL SOURCE -> INDEX -> EXECUTE
```
