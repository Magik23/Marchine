"""Build a deterministic *candidate* offline catalogue from local Steam CSV snapshots.

Current snapshot first; optional historical snapshots in newest-to-oldest order.
Merge only exact Steam AppIDs. Never copy storefront prose or fuzzy-match titles.
Normal application builds do not fetch or regenerate metadata.
"""
import argparse
import ast
import csv
import gzip
import hashlib
import io
import json
import re
import sys
import unicodedata
import zipfile
from collections import Counter, defaultdict
from contextlib import contextmanager
from pathlib import Path

csv.field_size_limit(16 * 1024 * 1024)
ROOT = Path(__file__).resolve().parents[1]
MAX_TAGS = 96
GENRES = {'Action', 'Adventure', 'Casual', 'Simulation', 'Strategy', 'RPG',
          'Sports', 'Racing', 'Massively Multiplayer'}
MODES = {
    'Single-player': 'single', 'Multi-player': 'multiplayer',
    'Online PvP': 'online-multiplayer', 'Shared/Split Screen PvP': 'local-multiplayer',
    'Online Co-op': 'online-coop', 'Shared/Split Screen Co-op': 'local-coop',
}
FEATURES = (
    '2D', '3D', 'Pixel Graphics', 'First-Person', 'Third Person', 'Top-Down',
    'Side Scroller', 'Isometric', 'Open World', 'Story Rich', 'Turn-Based Combat',
    'Real Time Tactics', 'Platformer', 'Precision Platformer', 'Puzzle',
    'Exploration', 'Survival', 'Crafting', 'Building', 'Management', 'Stealth',
    'Shooter', 'FPS', 'Twin Stick Shooter', "Shoot 'Em Up", "Beat 'em up",
    'Run and Gun', 'Hack and Slash', 'Action RPG', 'JRPG', 'CRPG', 'Visual Novel',
    'Point & Click', 'Metroidvania', 'Roguelike', 'Roguelite', 'Deckbuilding',
    'Card Game', 'Tower Defense', 'Rhythm', 'Fighting', '2D Fighter', '3D Fighter',
    'Traditional Fighter', 'Arcade', 'Horror', 'Psychological Horror', 'Space',
    'Sci-fi', 'Fantasy', 'Historical', 'Cyberpunk', 'Post-apocalyptic',
    'Zombies', 'Detective', 'Mystery', 'Driving', 'Football', 'Pinball',
    'Sandbox', 'Physics', 'Tactical', 'Turn-Based Strategy', 'RTS', 'City Builder',
    'Colony Sim', 'Bullet Hell', 'Bullet Heaven', 'Top-Down Shooter',
    'Third-Person Shooter',
)
REQUIRED = {'AppID', 'Name', 'Windows', 'Linux', 'Mac', 'Genres',
            'Release date', 'Developers', 'Categories', 'Tags'}
REJECT_NAME = re.compile(r'\b(playtest|demo|dedicated server|soundtrack)\s*$', re.I)
PUNCTUATION = str.maketrans({'’': "'", '‘': "'", '–': '-', '—': '-', '‑': '-'})


def clean(value, limit):
    if not isinstance(value, str):
        return ''
    value = ' '.join(''.join(' ' if unicodedata.category(c) in ('Cc', 'Cf') else c
                             for c in value).split())
    return value if len(value) <= limit else ''


def canonical_label(value):
    return clean(value, 80).translate(PUNCTUATION).casefold()


FEATURE_MAP = {canonical_label(t): t for t in FEATURES}
FEATURE_MAP.update({
    'shoot em up': "Shoot 'Em Up",
    'shmup': "Shoot 'Em Up",
    'beat em up': "Beat 'em up",
    'run & gun': 'Run and Gun',
    'run-and-gun': 'Run and Gun',
    'twin-stick shooter': 'Twin Stick Shooter',
    'top down shooter': 'Top-Down Shooter',
    'third person shooter': 'Third-Person Shooter',
})


def fields(value, limit, maximum):
    return list(dict.fromkeys(v for s in (value or '').split(',')
                              if (v := clean(s, limit))))[:maximum]


def valid_appid(app):
    return bool(re.fullmatch(r'[1-9][0-9]{0,9}', app or '')) and int(app) <= 4294967295


def title_key(title):
    # Matching evidence only. Do not normalize punctuation, numbers or editions.
    return ' '.join(title.lower().split())


def raw_tags(value):
    """Return (labels, format); recognize CSV labels and structured exports."""
    value = (value or '').strip()
    if not value or value.casefold() in ('nan', 'none', 'null'):
        return [], 'empty'
    if len(value) > 262144:
        return [], 'malformed'
    if value.startswith(('[', '{')):
        try:
            try:
                data = json.loads(value)
            except ValueError:
                data = ast.literal_eval(value)
            if isinstance(data, dict):
                data = list(data)
            if isinstance(data, (list, tuple)) and all(isinstance(t, str) for t in data):
                return list(data), 'structured'
        except (ValueError, SyntaxError, RecursionError, MemoryError):
            pass
        return [], 'malformed'
    return value.split(','), 'comma'


def normalize_tags(value, stats):
    labels, fmt = raw_tags(value)
    stats['tags_format_' + fmt] += 1
    tags = list(dict.fromkeys(FEATURE_MAP[key] for t in labels
                              if (key := canonical_label(t)) in FEATURE_MAP))
    if labels:
        stats['raw_tags_present'] += 1
    if labels and not tags:
        stats['raw_tags_no_controlled_match'] += 1
    if tags:
        stats['controlled_tags_present'] += 1
    if len(tags) > 6:
        stats['controlled_tags_beyond_display_limit'] += 1
    if len(tags) > MAX_TAGS:
        stats['controlled_tags_capped'] += 1
    return tags[:MAX_TAGS]


@contextmanager
def open_csv(path):
    if path.suffix.lower() == '.zip':
        with zipfile.ZipFile(path) as z, io.TextIOWrapper(
            z.open('games.csv'), encoding='utf-8-sig', newline=''
        ) as f:
            yield f
    else:
        with path.open(encoding='utf-8-sig', newline='') as f:
            yield f


def sha256(path):
    digest = hashlib.sha256()
    with path.open('rb') as f:
        for block in iter(lambda: f.read(1024 * 1024), b''):
            digest.update(block)
    return digest.hexdigest()


def row_record(row, stats):
    title = clean(row['Name'], 240)
    if not title:
        stats['rejected_title'] += 1
        return None
    if not any((row[k] or '').strip().lower() == 'true' for k in ('Windows', 'Linux', 'Mac')):
        stats['rejected_non_desktop'] += 1
        return None
    if REJECT_NAME.search(title):
        stats['rejected_non_game_name'] += 1
        return None
    # Some exports include explicit application type; prefer it if present.
    kind = (row.get('Type') or row.get('type') or '').strip().lower()
    if kind and kind != 'game':
        stats['rejected_non_game_type'] += 1
        return None
    genres = list(dict.fromkeys(g for g in fields(row['Genres'], 80, 30) if g in GENRES))
    # Without reliable app type keep the prior conservative game filter.
    if not genres and kind != 'game':
        stats['rejected_no_game_genre'] += 1
        return None
    app = row['AppID']
    rec = {'id': 'steam:' + app, 'title': title, 'steam': [app]}
    year = re.search(r'\b(19\d\d|20\d\d)\b', row['Release date'] or '')
    if year and 1950 <= int(year[0]) <= 2100:
        rec['year'] = int(year[0])
    developers = fields(row['Developers'], 120, 8)
    if developers:
        rec['developers'] = developers
    if genres:
        rec['genres'] = genres[:4]
    categories = set(fields(row['Categories'], 80, 100))
    modes = [v for k, v in MODES.items() if k in categories]
    if modes:
        rec['modes'] = modes
    tags = normalize_tags(row['Tags'], stats)
    if tags:
        rec['tags'] = tags
    # Measure source prose availability without exporting or copying it.
    for col in ('About the game', 'Short description', 'Detailed description',
                'about_the_game', 'short_description', 'detailed_description'):
        value = (row.get(col) or '').strip()
        if value and value.casefold() not in ('nan', 'null', 'none'):
            stats['source_prose_' + col] += 1
    stats['accepted'] += 1
    return rec


def merge_snapshot(path, records, observed, prior_title_keys):
    """Newer data wins. Older rows recover retired AppIDs and missing tags only.

    An AppID observed but rejected by a newer snapshot is never resurrected.
    A conflicting title under the same ID is not backfilled.
    """
    stats = Counter()
    seen_here = set()
    with open_csv(path) as f:
        reader = csv.DictReader(f)
        columns = list(reader.fieldnames or [])
        # Fronkon's 2025-04-26 CSV header omitted the comma between
        # Discount and DLC count; the data rows have both fields.
        # Repair only this exact known defect, never shift arbitrary rows.
        combined = 'DiscountDLC count'
        if combined in columns:
            if columns.count(combined) != 1 or 'Discount' in columns or 'DLC count' in columns:
                raise ValueError(f'{path.name}: ambiguous Discount/DLC header')
            index = columns.index(combined)
            columns[index:index + 1] = ['Discount', 'DLC count']
            reader.fieldnames = columns
            stats['header_repair_discount_dlc_count'] += 1
        if len(columns) != len(set(columns)):
            raise ValueError(f'{path.name}: duplicate CSV columns')
        missing = REQUIRED - set(columns)
        if missing:
            raise ValueError(f'{path.name}: missing required columns: {sorted(missing)}')
        for row in reader:
            stats['input'] += 1
            if None in row or any(row.get(k) is None for k in REQUIRED):
                raise ValueError(f'{path.name}: malformed CSV row {reader.line_num}')
            app = row['AppID']
            if not valid_appid(app):
                stats['rejected_appid'] += 1
                continue
            if app in seen_here:
                stats['duplicate_appid'] += 1
                continue
            seen_here.add(app)
            rec = row_record(row, stats)
            if app in observed:
                if rec is None or app not in records:
                    stats['historical_blocked_or_rejected'] += 1
                    continue
                if prior_title_keys[app] != title_key(rec['title']):
                    stats['historical_title_conflict'] += 1
                    continue
                if not records[app].get('tags') and rec.get('tags'):
                    records[app]['tags'] = rec['tags']
                    stats['historical_tag_backfills'] += 1
                else:
                    stats['historical_kept_newer'] += 1
            else:
                observed.add(app)
                if rec is not None:
                    records[app] = rec
                    prior_title_keys[app] = title_key(rec['title'])
                    stats['new_appids'] += 1
    return {
        'file': path.name,
        'sha256': sha256(path),
        'columns': reader.fieldnames,
        'counts': dict(sorted(stats.items())),
    }


def apply_pilot(records):
    result = {r['id']: r for r in records.values()}
    for line in (ROOT / 'internal/gamemetadata/pilot.jsonl').read_text(encoding='utf-8').splitlines():
        pilot = json.loads(line)
        steam = pilot.get('steam', [])
        if len(steam) > 1:
            raise ValueError('multiple Steam editions in a pilot record require review')
        upstream = records.get(steam[0]) if steam else None
        merged = dict(upstream or {})
        merged.update(pilot)
        if upstream and upstream.get('modes'):
            merged['modes'] = upstream['modes']
        if upstream and upstream.get('tags'):
            merged['tags'] = upstream['tags']
        if upstream:
            del result[upstream['id']]
        result[merged['id']] = merged
    return result


def reviewed_rows(path):
    for n, line in enumerate(path.read_text(encoding='utf-8').splitlines(), 1):
        item = json.loads(line)
        if not isinstance(item, dict) or not isinstance(item.get('source'), str) or not item['source'].strip():
            raise ValueError(f'{path.name}:{n}: missing reviewed source')
        yield item


def valid_gog_id(value):
    return (isinstance(value, str) and bool(re.fullmatch(r'[1-9][0-9]{0,19}', value))
            and int(value) <= 18446744073709551615)


def add_reviewed_store_links(records, path):
    """Reviewed factual same-edition crosswalk, never a title-derived merge."""
    owners = {}
    title_owners = defaultdict(set)
    for record in records.values():
        for title in [record['title']] + record.get('aliases', []):
            title_owners[title_key(title)].add(record['id'])
        for field in ('gog', 'gog_slugs'):
            for value in record.get(field, []):
                key = (field, value)
                if key in owners and owners[key] != record['id']:
                    raise ValueError(f'ambiguous existing store identity: {key}')
                owners[key] = record['id']
    seen = set()
    for item in reviewed_rows(path):
        identity = item.get('id')
        if not isinstance(identity, str) or identity not in records or identity in seen:
            raise ValueError(f'{path.name}: unknown or duplicate catalogue identity: {identity}')
        seen.add(identity)
        for field, valid in (
                ('gog', valid_gog_id),
                ('gog_slugs', lambda v: isinstance(v, str) and bool(re.fullmatch(r'game/[a-z0-9_]{1,128}', v)))):
            values = item.get(field, [])
            if not isinstance(values, list) or not all(valid(v) for v in values):
                raise ValueError(f'{path.name}: invalid {field} for {identity}')
            if len(set(values)) != len(values):
                raise ValueError(f'{path.name}: duplicate {field} for {identity}')
            for value in values:
                key = (field, value)
                if key in owners and owners[key] != identity:
                    raise ValueError(f'{path.name}: conflicting {field}: {value}')
                owners[key] = identity
            if values:
                merged = list(dict.fromkeys(records[identity].get(field, []) + values))
                if len(merged) > 24:
                    raise ValueError(f'{path.name}: too many {field} for {identity}')
                records[identity][field] = merged
        aliases = item.get('aliases', [])
        if (not isinstance(aliases, list) or
                not all(isinstance(a, str) and a and clean(a, 240) == a for a in aliases)):
            raise ValueError(f'{path.name}: invalid aliases for {identity}')
        for alias in aliases:
            key = title_key(alias)
            if title_owners[key] - {identity}:
                raise ValueError(f'{path.name}: ambiguous reviewed alias: {alias}')
            title_owners[key].add(identity)
        if aliases:
            merged = list(dict.fromkeys(records[identity].get('aliases', []) + aliases))
            if len(merged) > 24:
                raise ValueError(f'{path.name}: too many aliases for {identity}')
            records[identity]['aliases'] = merged
        if not item.get('gog') and not item.get('gog_slugs') and not aliases:
            raise ValueError(f'{path.name}: empty store link for {identity}')
    return len(seen)


def reviewed_tags(values):
    return (isinstance(values, list) and 1 <= len(values) <= MAX_TAGS
            and all(isinstance(v, str) and FEATURE_MAP.get(canonical_label(v)) == v for v in values)
            and len(set(values)) == len(values))


def reviewed_genres(values):
    return (isinstance(values, list) and 1 <= len(values) <= 4
            and all(isinstance(v, str) and v in GENRES for v in values)
            and len(set(values)) == len(values))


def add_reviewed_gameplay(records, path):
    """Development-time factual classification backfill, no store prose."""
    seen = set()
    for item in reviewed_rows(path):
        identity, tags = item.get('id'), item.get('tags')
        if (not isinstance(identity, str) or identity not in records
                or identity in seen or not reviewed_tags(tags)):
            raise ValueError(f'{path.name}: invalid or conflicting gameplay facts: {identity}')
        seen.add(identity)
        merged = list(dict.fromkeys(tags + records[identity].get('tags', [])))
        if len(merged) > MAX_TAGS:
            raise ValueError(f'{path.name}: too many tags for {identity}')
        records[identity]['tags'] = merged
    return len(seen)


def add_reviewed_demos(records, path):
    """Separate demo AppIDs with verified parent links and demo-specific facts.

    Only work-level genre/gameplay classification is inherited. A full game's
    release year, developer, mode and description do not become demo facts.
    """
    by_app = {app: r for r in records.values() for app in r.get('steam', [])}
    added = 0
    for item in reviewed_rows(path):
        app, parent_app = item.get('app_id'), item.get('parent_app_id')
        title, year, devs = item.get('title'), item.get('year'), item.get('developers')
        if (not isinstance(app, str) or not isinstance(parent_app, str)
                or not valid_appid(app) or not valid_appid(parent_app)
                or app in by_app or 'steam:' + app in records
                or app == parent_app or not isinstance(title, str)
                or clean(title, 240) != title or not title.lower().endswith(' demo')
                or type(year) is not int or not 1950 <= year <= 2100
                or not isinstance(devs, list) or not 1 <= len(devs) <= 8
                or not all(isinstance(d, str) and d and clean(d, 120) == d for d in devs)):
            raise ValueError(f'{path.name}: invalid/conflicting reviewed demo: {app}')
        parent = by_app.get(parent_app)
        if parent is not None and REJECT_NAME.search(parent['title']):
            raise ValueError(f'{path.name}: parent is not a full game: {parent_app}')
        # An unavailable or unreleased full game must not exclude an already
        # released demo. Require independently reviewed demo facts in this case.
        for field, valid in (('genres', reviewed_genres), ('tags', reviewed_tags)):
            if field in item and not valid(item[field]):
                raise ValueError(f'{path.name}: invalid demo {field}: {app}')
            if parent is None and field not in item:
                raise ValueError(f'{path.name}: missing parent and independent demo {field}: {app}')
        record = {'id': 'steam:' + app, 'title': title, 'steam': [app],
                  'year': year, 'developers': devs}
        for field in ('genres', 'tags'):
            values = item.get(field) or (parent or {}).get(field)
            if values:
                record[field] = list(values)
        records[record['id']] = record
        by_app[app] = record
        added += 1
    return added


def add_reviewed_summaries(records, path):
    """Optional developer-authored, rights-qualified summaries only.

    JSONL fields: id (catalogue ID), description, source. Never auto-import prose.
    """
    seen = set()
    for n, line in enumerate(path.read_text(encoding='utf-8').splitlines(), 1):
        item = json.loads(line)
        if not isinstance(item, dict):
            raise ValueError(f'{path.name}:{n}: expected a summary object')
        identity = item.get('id')
        desc = item.get('description')
        source = item.get('source')
        if (not isinstance(identity, str) or identity not in records or identity in seen
                or not isinstance(desc, str)
                or not desc.strip() or len(desc) > 220 or clean(desc, 220) != desc
                or desc.startswith('Gameplay and themes: ')
                or not isinstance(source, str) or not source.strip()):
            raise ValueError(f'{path.name}:{n}: invalid or unreviewable summary')
        records[identity]['description'] = desc
        seen.add(identity)
    return len(seen)


def audit_catalogue(records):
    years = defaultdict(Counter)
    titles = defaultdict(set)
    coverage = Counter()
    for r in records.values():
        y = years[str(r.get('year', 'unknown'))]
        y['records'] += 1
        for k in ('steam', 'gog', 'aliases', 'year', 'developers', 'genres', 'modes',
                  'tags', 'description'):
            if r.get(k):
                coverage[k] += 1
                y[k] += 1
        for title in [r['title']] + r.get('aliases', []):
            titles[title_key(title)].add(r['id'])
    collisions = {k: sorted(v) for k, v in titles.items() if len(v) > 1}
    return {
        'records': len(records),
        'coverage': dict(sorted(coverage.items())),
        'years': {y: dict(sorted(c.items())) for y, c in sorted(years.items())},
        'ambiguous_title_keys': len(collisions),
        'records_with_ambiguous_titles': len({v for ids in collisions.values() for v in ids}),
    }



def compare_baseline(records, path):
    with gzip.open(path, 'rt', encoding='utf-8') as f:
        header = json.loads(next(f))
        previous = {}
        for line in f:
            record = json.loads(line)
            if record['id'] in previous:
                raise ValueError('baseline contains duplicate IDs')
            previous[record['id']] = record
            if len(previous) > 300000:
                raise ValueError('baseline exceeds runtime record limit')
    if header.get('schema') != 1 or header.get('records') != len(previous):
        raise ValueError('invalid baseline catalogue header')
    before, after = set(previous), set(records)
    return {
        'sha256': sha256(path),
        'records': len(previous),
        'added_ids': len(after - before),
        'removed_ids': len(before - after),
        'removed_sample': sorted(before - after)[:100],
        'old_tag_summaries': sum(r.get('description', '').startswith('Gameplay and themes: ')
                                 for r in previous.values()),
        'old_structured_tags': sum(bool(r.get('tags')) for r in previous.values()),
        'new_structured_tags': sum(bool(r.get('tags')) for r in records.values()),
        'old_ambiguous_title_keys': audit_catalogue(previous)['ambiguous_title_keys'],
    }


def write_jsonl(path, records):
    temporary = path.with_name(path.name + '.tmp')
    try:
        with temporary.open('w', encoding='utf-8', newline='\n') as f:
            for key in sorted(records):
                f.write(json.dumps(records[key], ensure_ascii=False, separators=(',', ':')) + '\n')
        temporary.replace(path)
    finally:
        if temporary.exists():
            temporary.unlink()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('current', type=Path, help='current games.csv or games.zip')
    parser.add_argument('output', type=Path, help='normalized JSONL candidate')
    parser.add_argument('--historical', action='append', default=[], type=Path,
                        help='older CSV/ZIP, newest-to-oldest; repeat for more inputs')
    parser.add_argument('--store-links', type=Path,
                        default=ROOT / 'internal/gamemetadata/reviewed-store-links.jsonl',
                        help='reviewed GOG same-edition identifier JSONL')
    parser.add_argument('--demos', type=Path,
                        default=ROOT / 'internal/gamemetadata/reviewed-steam-demos.jsonl',
                        help='reviewed Steam demo identity and parent JSONL')
    parser.add_argument('--gameplay', type=Path,
                        default=ROOT / 'internal/gamemetadata/reviewed-gameplay.jsonl',
                        help='reviewed factual gameplay classification JSONL')
    parser.add_argument('--summaries', type=Path,
                        help='reviewed original or licensed summary JSONL (optional)')
    parser.add_argument('--audit', type=Path, help='audit JSON (defaults to OUTPUT.audit.json)')
    parser.add_argument('--baseline', type=Path, help='existing embedded gzip catalogue for comparison')
    parser.add_argument('--watch-appid', action='append', default=[],
                        help='include resolved candidate record for this exact AppID in audit')
    args = parser.parse_args()
    audit_path = args.audit or args.output.with_name(args.output.name + '.audit.json')
    inputs = [args.current] + args.historical
    inputs += [p for p in (args.summaries, args.baseline, args.store_links, args.demos, args.gameplay) if p is not None]
    if len({p.resolve() for p in inputs + [args.output, audit_path]}) != len(inputs) + 2:
        parser.error('inputs, candidate output and audit must be distinct files')
    records, observed, title_keys = {}, set(), {}
    snapshots = [merge_snapshot(path, records, observed, title_keys)
                 for path in [args.current] + args.historical]
    final = apply_pilot(records)
    reviewed_links = add_reviewed_store_links(final, args.store_links)
    reviewed_demos = add_reviewed_demos(final, args.demos)
    reviewed_gameplay = add_reviewed_gameplay(final, args.gameplay)
    if len(final) > 300000:
        raise ValueError('candidate exceeds runtime record limit')
    summaries = add_reviewed_summaries(final, args.summaries) if args.summaries else 0
    by_app = {app: r for r in final.values() for app in r.get('steam', [])}
    if not all(valid_appid(app) for app in args.watch_appid):
        parser.error('invalid --watch-appid')
    audit = {
        'status': 'pilot', 'snapshots': snapshots, 'catalogue': audit_catalogue(final),
        'reviewed_store_links': reviewed_links,
        'store_links_sha256': sha256(args.store_links),
        'reviewed_demos': reviewed_demos,
        'demos_sha256': sha256(args.demos),
        'reviewed_gameplay': reviewed_gameplay,
        'gameplay_sha256': sha256(args.gameplay),
        'reviewed_summaries': summaries,
        'summary_source_sha256': sha256(args.summaries) if args.summaries else None,
        'baseline': compare_baseline(final, args.baseline) if args.baseline else None,
        'watch_appids': {app: by_app.get(app) for app in args.watch_appid},
    }
    write_jsonl(args.output, final)
    audit['output_sha256'] = sha256(args.output)
    audit_path.write_text(json.dumps(audit, ensure_ascii=False, indent=2, sort_keys=True) + '\n',
                          encoding='utf-8')
    print(json.dumps(audit['catalogue']['coverage'], sort_keys=True))
    print(f"{len(final)} candidate records; audit: {audit_path}")


if __name__ == '__main__':
    try:
        main()
    except (OSError, ValueError, csv.Error, zipfile.BadZipFile) as error:
        sys.exit(str(error))
