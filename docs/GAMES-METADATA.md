# Offline PC game metadata — development pilot

GAMES is a launcher, not a comprehensive catalogue. It resolves known entries
against a bundled offline reference pack, with no runtime internet requests,
credentials, database server, configuration migration or new controls. Launching
and editing games do not depend on metadata. ARCADE continues to use MAME and
CatVer unchanged; mixed playlists retain the entry's own metadata and identity.

The original **six-record development pilot** (pilot.jsonl) is retained separately. The current embedded 142,320-record development pack is mostly Steam-derived; it is not qualified for public distribution yet.
Only structured Wikidata CC0 facts and one original short editorial summary are
included. See the auditable `internal/gamemetadata/pilot.jsonl` and
https://www.wikidata.org/wiki/Wikidata:Licensing. The original Cyberpunk summary
was authored from factual context in the official store listing
(https://store.steampowered.com/app/1091500/Cyberpunk_2077/); no store prose is
copied. Pilot records are identified by their Wikidata QIDs. This describes the six-record pilot only; see the bulk-catalogue section for the current embedded dataset and its outstanding provenance/rights gate.

## Recognition and display

Canonical Steam launch identities are first-class. Direct absolute executable
or script paths and Windows local .lnk targets may be checked for an installed
GOG base-product manifest, using its stored product name as title evidence.
The shortcut reader uses native read-only Shell Link COM methods without
calling Resolve, launching the game, modifying the shortcut or using Galaxy.
It does not follow chains of shortcuts or search network shares. The scan is
bounded to five ancestors and 1,024 directory entries per ancestor. A primary
file task must match the actual target and stored shortcut arguments. A
different argument-free executable within a single base-product installation
can identify a launcher bypass only if an existing primary task and the
user's display title both corroborate the product. A resolved direct shortcut
with no matching manifest may supply an alternate exact title from its game
folder when its name differs only in formatting; no global fuzzy/compact
catalogue matching is introduced. Conflicting identities and ambiguous title
matches fail closed. Otherwise a meaningful, unique exact title or alias
can match. These behaviors require real Windows sample acceptance; Linux
keeps direct-path and exact-title handling without the Windows COM reader. Generic filenames, arbitrary arguments, unrecognized store IDs
and ambiguous matches are not guessed. Metadata is never a launch prerequisite.
An unresolved Steam ID remains strict. An automatically detected, verified GOG ID absent from the catalogue may fall back to a meaningful, unique exact title or alias. An ambiguous ID, explicit metadata reference or opt-out never enables this fallback.
GOG recognition is read-only and re-evaluated on reload, not automatically
persisted. Press R in GAMES to re-resolve metadata for saved game entries (no
import or config write); open playlists refresh their represented source(s). Native Linux GOG metadata discovery is not yet validated.

Optional power-user TOML in an existing game entry:

```toml
metadata_ref = "wikidata:Q16267625"
# or: metadata_ref = "none"
```

Other recognized references are `steam:<numeric AppID>`, `gog:<numeric product ID>`,
`gog-slug:game/<slug>` and `itch:<numeric game ID>`. The manual reference is
consulted only in the absence of a verified store identity; `none` always
suppresses enrichment. Changing command, arguments or working directory
clears the non-opt-out reference in the in-app editor. Changing the display
title alone preserves it. Invalid or unavailable references remain harmless.

Metadata is loaded asynchronously once per configuration generation. The
launcher retains only matches and does not touch the configuration on lookup.
The detail pane places year/developer and genre/mode in existing spare cells;
description is optional and uses spare cells without displacing the
original sculpture. Overflowing detail text is shortened with an ellipsis
rather than being hidden completely, when at least one description row
plus the existing separator fits. Search also includes the known structured fields.
Missing values are not invented. Generic multiplayer does not imply local
co-op, and description is not required. All keyboard and controller actions
remain unchanged.

## Reproducible generation (developer only)

From the repository root, use the existing Go toolchain, with vendor mode:

```powershell
$go = "$env:LOCALAPPDATA\Marchine-dev\build-tools\go1.26.0\go\bin\go.exe"
if (-not (Test-Path $go)) { $go = (Get-Command go.exe -ErrorAction Stop).Source }
& $go run -mod=vendor ./cmd/marchine-metadata -input internal/gamemetadata/pilot.jsonl -out .\pilot-catalog.jsonl.gz -source "Wikidata CC0; hand-selected 2026-12-31; original editorial summary" -status pilot
```

The `marchine-metadata` command accepts normalized JSONL (see pilot file) or
a local fact CSV with columns `game,field,value`. It validates IDs, text and
limits, sorts QIDs, and writes a deterministic gzip JSONL file through a
temporary file. The normal app embeds this file; no generator or network
access is required at runtime. Keep sources, date, extraction parameters,
reviewed corrections, and hash with a qualified data snapshot.

The starter query in `scripts/wikidata-pc-metadata.rq` is **not a verified
production extraction**. It uses a small PC-platform subset and structured
facts only. At https://query.wikidata.org/, load and run the query against a
manageable subset when the service is available, export CSV, and inspect
the results. Do not repeatedly retry a rate-limited endpoint. For a full
snapshot, use responsibly bounded partitions or an official Wikidata dump;
review omitted subclasses/platforms, redirects, rank/qualifier semantics,
release chronology, title collisions and source-specific identity. Keep
uncertain IDs and metadata out of the reference pack. CSV rows can be combined
as long as the header appears only once; the generator groups by QID and
deduplicates exact repeated facts. Some unknown genre labels are deliberately
discarded and the earliest available publication year is used as a candidate,
not an independently verified PC-specific release date.

Generate a separate candidate pack before qualifying it:

```powershell
& $go run -mod=vendor ./cmd/marchine-metadata -input .\pc-facts.csv -out .\candidate-catalog.jsonl.gz -source "Wikidata CC0; ADD SNAPSHOT DATE AND QUERY REVISION" -status pilot
Get-FileHash .\candidate-catalog.jsonl.gz -Algorithm SHA256
```

Do not replace the bundled pack or set `-status qualified` merely because the
generator succeeds. Qualification requires the independent 100-title / 25
negative-case benchmark and performance checks described in the GAMES
Metadata Implementation Plan; real Windows GOG manifest samples and Linux
launch compatibility must also be verified. Record actual coverage by store,
false bindings, field completeness, pack size, memory, startup and import
latency (including N100). The initial extraction attempt was rate-limited
(HTTP 429 on December 31, 2026), so this release gate remains open. No production
catalogue is claimed by this pilot.

## Bulk Steam candidate (2026-12-31)

The embedded pack now contains 142,320 records from the supplied Fronkon Games
Steam CSV and the six original pilot records. Independent Steam records use
`steam:<AppID>` as catalogue identity; existing QIDs and storefront references
remain intact. The input contained 157,332 rows. Desktop records with recognized
game genres were retained, excluding obvious test/demo/server/soundtrack names.
This is a candidate, not a fully qualified catalogue. Tag summaries are generated
from controlled labels, not copied store descriptions or narrative synopses.
The source dataset's stated MIT license does not establish rights to store prose;
no store prose is imported. GOG/standalone coverage remains limited, and exact
title matches are conservative. Release dates are Steam dates, not necessarily
original release dates. Community tags and storefront categories can be wrong.

Rebuild from the local ZIP (Python 3.8+), then use the existing Go generator:

```text
python scripts/build-steam-catalog.py games.zip steam-normalized.jsonl
go run -mod=vendor ./cmd/marchine-metadata -input steam-normalized.jsonl -out internal/gamemetadata/catalog.jsonl.gz -source "Fronkon Games Steam CSV supplied 2026-12-31; Wikidata pilot" -status pilot
```

The bulk pack was validated using the generator and isolated standard-library
metadata tests with Go 1.23.2. Go 1.26.0 could not be downloaded in the execution
environment, so full application regression and Windows acceptance remain pending.

### Multi-snapshot Steam catalogue candidate (2027-01-01)

Steam is the primary broad PC-game reference source. The development builder
now processes a current snapshot and optional older snapshots in explicitly
newest-to-oldest order. Historical rows can recover retired or delisted
Steam AppIDs; a previously observed but rejected ID is not resurrected.
For an existing AppID, older tags backfill missing tags only when the
case/whitespace-normalized title agrees. No title-only cross-edition merge,
unverified GOG mapping, or runtime network lookup is introduced. Historical
editions can create new exact-title collisions; the resolver still refuses
ambiguous matches. Review the audit before promoting a new pack.

The source's recognized gameplay tags are now retained independently as a
bounded structured `tags` array. Controlled apostrophe/dash/case variants,
including Shoot 'Em Up, Beat 'em up and Run and Gun, are normalized. The
six-tag display limit no longer discards classification evidence. The UI
builds the familiar tag summary only if a reviewed description is absent.
Legacy packs without structured tags remain readable; no TOML migration.
A standalone Bullet Hell label in new structured data does not assert SHMUPS.

On Windows, run the developer-only preparation script from the repository
root; Python 3.8+ and curl.exe are required only for this operation:

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\prepare-steam-catalog.ps1
```

It downloads and checks the provider SHA-256 for the December 27, 2026 CSV
(revision c0d8e25) and April 26, 2025 CSV
(revision 4e097c3a4fa5dbab56e1d2f24170a50160b8ef8c), which precedes the
October 2025 Psikyo delistings. The two files total approximately 884 MB.
They are cached outside the repository in the Marchine development directory.
The resulting `steam-candidate.jsonl` and `steam-candidate.audit.json` are also
stored there. No embedded pack is replaced. The audit includes source
hashes, raw/prose availability counts (not prose), tag completeness,
historical additions/backfills, title conflicts and baseline differences.
Exact monitored AppIDs report candidate data or null, not guessed matches.

The equivalent offline builder accepts plain CSV or ZIP containing games.csv
on Windows and Linux:

```text
python scripts/build-steam-catalog.py current.csv candidate.jsonl --historical historical.csv --baseline internal/gamemetadata/catalog.jsonl.gz --audit candidate.audit.json
python scripts/test-build-steam-catalog.py
```

Repeat --historical for further descending-date inputs. Optional --summaries
accepts a reviewed local JSONL with `id`, `description` (at most 220 runes)
and `source` per entry, keyed by the candidate's exact catalogue ID.
Only independently authored or properly licensed summaries may be used;
the bulk source prose is counted but never imported. Store and data rights
remain a release gate. Do not set -status qualified until the independent
benchmark and performance/rights review have passed. This change prepares
a candidate; the 142,320-record embedded pack has not yet been replaced.

### Store identities, demos and local acceptance (2027-01-01)

The developer generator loads reviewed same-edition GOG identity links from
`internal/gamemetadata/reviewed-store-links.jsonl` and verified Steam demos
from `internal/gamemetadata/reviewed-steam-demos.jsonl`. Evidence URLs and
review context are required. The first links the Toaplan/Bitwave Hellfire
edition (Steam AppID 2237190, GOG product 1826514265), not the unrelated
Steam title sharing its name. The second adds Contra: Operation Galuga Demo
(AppID 2400350, parent 2235020) as an independent catalogue record with
verified demo-specific year and developer. It may inherit work-level
genre/gameplay classification, never the parent's modes, year or prose.
These are development-time data inputs, not hard-coded runtime exceptions.
The normal builder rejects unrecognized identities and conflicting store
IDs. The audit includes review counts and source file hashes. Further
reviewed store links/parent relationships can be added without runtime code
changes. Unknown IDs remain strict; automatic demo-suffix stripping is
not supported. Source rights and release qualification remain open.

After regenerating the candidate with the preparation script, a developer
may explicitly activate it as the **local development** embedded pack:

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\prepare-steam-catalog.ps1
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\activate-steam-candidate.ps1
```

Activation verifies hashes, the previous pack identity and no removed
baseline IDs; generates a separate validated gzip; keeps a verified
previous-pack backup outside the repository; runs the full Go regression
suite; and audits the selected GAMES configuration using the actual request
builder and new embedded resolver. A failure restores the previous pack.
The audit reports matching, missing and description/summary coverage per
identity kind, without game paths. It is read-only and can also be run
independently:

```powershell
$env:MARCHINE_METADATA_AUDIT_CONFIG = "$env:LOCALAPPDATA\Marchine-dev\config\config.toml"
& $go test -mod=vendor ./internal/ui -run '^TestDevGameMetadataLibrary$' -count=1 -v
Remove-Item Env:MARCHINE_METADATA_AUDIT_CONFIG
```

The audit intentionally does not fail merely because some configured games
remain unmatched. Review those rows before broadening identity data.
Successful activation does not build/install binaries, modify config, push,
commit or make the pack rights-qualified. Use the existing development
installer separately; test real Windows shortcuts and the N100 before
qualification. This iteration is only a local-development candidate until
the user confirms actual results.

### End-to-end development update and library benchmark (2027-01-01)

The initial real Windows library audit matched 65 of 70 entries in the
148,189-record candidate, 63 with description/tag-summary text, but the
installed executable did not contain that catalogue. This is distinct from
upstream incompleteness. A source pack and successful Go tests do not prove
that the installed executable was rebuilt.

The same reviewed store-link input now accepts exact, collision-checked
aliases and additional same-edition GOG identities (Fixeight, Oniken:
Unstoppable Edition, NINJA GAIDEN: Ragebound and Vengeful Guardian:
Moonrider). This does not broaden runtime fuzzy matching. The demo input
can include independently reviewed, controlled genres and tags when the
verified full-game parent is not present in the snapshot; the Toxic
Crusaders demo (2431060) is such a case. The full-game release date and
modes remain separate. The new reviewed-gameplay input is an exact-ID
development-time classification overlay, with evidence URLs, controlled
labels and collision/limit checks. It can fill missing tag lists or add
verified classifications without importing store prose. The audit includes
its SHA-256 and count; activation verifies it alongside the other reviews.

Use the coordinated Windows development workflow after closing Marchine
and its private Terminal host:

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\update-steam-catalog.ps1
```

It prepares the candidate using cached verified snapshots, validates and
activates the source pack (with the existing regression-test rollback),
runs the real-library audit, then invokes the existing development
installer. Finally, it verifies that the exact compressed source pack
is present in the installed executable. No success is reported for a
stale binary or failed installation. A failed installer may leave the
validated updated source pack in place; the previous application
installation is handled by the existing installer rollback policy.

Optional `-RequireCompleteLibrary` makes the selected library an explicit
strict acceptance benchmark: every non-opt-out configured entry must
resolve and have an editorial description or structured tag summary.
This is useful for the developer's 70-entry regression library but is
not a normal requirement for other users' arbitrary games. Unresolved
games remain launchable. The check does not qualify the entire catalogue,
verify the visual layout at every screen size or resolve third-party
redistribution rights.

### GAMES primary category

Each game has a single primary category in the list, detail, category filter and opened playlists. Gameplay summaries, original genres and structured tags remain descriptive; they are not additional memberships. Classification prefers distinctive gameplay mechanics over broad Action/Adventure and thematic tags, with exact catalogue-ID exceptions for reviewed ambiguous titles (e.g. Contra, Huntdown, Out Zone, Cuphead, Gunbarich, Ghosts 'n Goblins Resurrection, Terminator 2D, Pinball FX, SNK's mixed compilation). No title substring guesses, no changes to launch identity, no network and no catalogue rebuild required. Legacy packs use the controlled `Gameplay and themes:` prefix; Bullet Hell alone is not evidence of a shmup.

In ADD/EDIT GAME, leave CATEGORY blank for automatic classification, or enter one of these names (case-insensitive): ACTION, ADVENTURE, BALL & PADDLE, BEAT'EM UP, FIGHTING, HORROR, METROIDVANIA, PLATFORM, PUZZLE, RACING, RHYTHM, RPG, RUN&GUN, SHMUPS, SHOOTER, SIMULATION, SPORTS, STRATEGY, PINBALL. UNCATEGORIZED explicitly suppresses automatic classification. The existing `categories` TOML key remains for compatibility; old valid comma-separated overrides use their first value and are normalized only on explicit save of that game. New comma-separated overrides are rejected. Invalid stored overrides remain uncategorized until corrected. ALL is a filter, not a category assignment. Counts are exclusive, unknown games remain accessible and launchable, and PLAYLISTS preserves original source categories without filtering.

The exact-ID corrections are browsing judgments, not scraped descriptions or transferred proprietary assets. Validate them against the matched edition; they never affect launch, metadata identity, or original tags. Representative evidence: https://store.steampowered.com/app/2235020/Contra_Operation_Galuga/ ; https://store.steampowered.com/app/598550/HUNTDOWN/ ; https://store.steampowered.com/app/2022920/Out_Zone/ ; https://store.steampowered.com/app/268910/Cuphead/ ; https://store.steampowered.com/app/1342240/GUNBARICH/ ; https://store.steampowered.com/app/1375400/Ghosts_n_Goblins_Resurrection/ ; https://store.steampowered.com/app/1718460/Terminator_2D_NO_FATE/ ; https://store.steampowered.com/app/2328760/Pinball_FX/ ; https://store.steampowered.com/app/865940/SNK_40th_ANNIVERSARY_COLLECTION/. The actual local catalogue was inspected for exact IDs and retained tag evidence. These links identify records; no new external metadata was downloaded in this implementation.
