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
or script paths may be checked for a matching local GOG base-product manifest
and primary launch file (experimental, synthetic fixtures only; no claim of
native GOG validation). Otherwise a meaningful, unique exact title or alias
can match. Generic filenames, arbitrary arguments, unrecognized store IDs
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
description is optional and shown only when it fits without displacing the
original sculpture. Search also includes the known structured fields.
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
