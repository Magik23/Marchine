"""Standard-library regression tests for the development-only Steam builder."""
import csv
import importlib.util
import json
import tempfile
import unittest
import zipfile
from pathlib import Path

SCRIPT = Path(__file__).with_name('build-steam-catalog.py')
spec = importlib.util.spec_from_file_location('steam_catalog', SCRIPT)
catalog = importlib.util.module_from_spec(spec)
spec.loader.exec_module(catalog)

COLS = sorted(catalog.REQUIRED) + ['About the game', 'Type']


def row(app, title, tags='', **overrides):
    record = dict.fromkeys(COLS, '')
    record.update({
        'AppID': app, 'Name': title, 'Windows': 'True', 'Linux': 'False',
        'Mac': 'False', 'Genres': 'Action', 'Release date': 'Jan 1, 2025',
        'Developers': 'Example Studio', 'Categories': 'Single-player, Shared/Split Screen Co-op',
        'Tags': tags, 'About the game': 'SOURCE PROSE MUST NOT BE EXPORTED',
    })
    record.update(overrides)
    return record


def write_csv(path, records):
    with path.open('w', encoding='utf-8', newline='') as handle:
        writer = csv.DictWriter(handle, fieldnames=COLS)
        writer.writeheader()
        writer.writerows(records)


class SteamBuilderTest(unittest.TestCase):
    def test_historical_merge_and_tag_normalization(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            current = root / 'current.csv'
            historic = root / 'historic.csv'
            write_csv(current, [
                row('1', 'Same Game', ''),
                row('2', 'Changed Edition', ''),
                row('3', 'Excluded Demo'),
                row('4', 'Latest Tags', 'RPG, Arcade, Shoot ’Em Up'),
                row('5', 'Specialized Tags', '2D,3D,Arcade,Space,Fantasy,Pixel Graphics,Beat \'em up,Run & Gun'),
                row('6', 'Explicit Game Type', '', Type='game', Genres=''),
                row('7', 'Explicit Non-game', 'Pinball', Type='dlc'),
                row('8', 'Unclassified', 'Unknown Tag'),
                row('9', 'JSON Tags', '{"Shoot \'Em Up":20,"Run and Gun":3}'),
                row('10', 'Malformed Tags', '{bad'),
            ])
            write_csv(historic, [
                row('1', 'Same Game', "Shoot 'Em Up, Bullet Hell"),
                row('2', 'Different Edition', 'Pinball'),
                row('3', 'Excluded', 'Pinball'),
                row('4', 'Latest Tags', 'Fighting'),
                row('11', 'Retired Game', "Beat 'em up"),
                row('12', 'Same Game', 'Pinball'),
            ])
            archive = root / 'historic.zip'
            with zipfile.ZipFile(archive, 'w') as z:
                z.write(historic, 'games.csv')
            records, observed, titles = {}, set(), {}
            now = catalog.merge_snapshot(current, records, observed, titles)
            old = catalog.merge_snapshot(archive, records, observed, titles)
            self.assertEqual(records['1']['tags'], ["Shoot 'Em Up", 'Bullet Hell'])
            self.assertNotIn('tags', records['2'])
            self.assertNotIn('3', records)
            self.assertEqual(records['4']['tags'], ['Arcade', "Shoot 'Em Up"])
            self.assertEqual(records['5']['tags'][-2:], ["Beat 'em up", 'Run and Gun'])
            self.assertNotIn('genres', records['6'])
            self.assertNotIn('7', records)
            self.assertNotIn('tags', records['8'])
            self.assertEqual(records['9']['tags'], ["Shoot 'Em Up", 'Run and Gun'])
            self.assertNotIn('tags', records['10'])
            self.assertEqual(records['11']['tags'], ["Beat 'em up"])
            self.assertEqual(now['counts']['tags_format_malformed'], 1)
            self.assertEqual(now['counts']['source_prose_About the game'], now['counts']['accepted'])
            self.assertEqual(old['counts']['historical_tag_backfills'], 1)
            self.assertEqual(old['counts']['historical_title_conflict'], 1)
            self.assertEqual(old['counts']['new_appids'], 2)
            final = catalog.apply_pilot(records)
            self.assertEqual(catalog.audit_catalogue(final)['ambiguous_title_keys'], 1)
            self.assertEqual(final['Q3182559']['description'],
                             'Explore Night City, complete quests and develop your character through combat and customization.')
            out = root / 'candidate.jsonl'
            catalog.write_jsonl(out, final)
            self.assertNotIn('SOURCE PROSE', out.read_text(encoding='utf-8'))
            first = catalog.sha256(out)
            catalog.write_jsonl(out, final)
            self.assertEqual(catalog.sha256(out), first)
            self.assertIn('local-coop', records['1']['modes'])

    def test_reviewed_summary_overlay(self):
        with tempfile.TemporaryDirectory() as d:
            file = Path(d) / 'summaries.jsonl'
            records = {'steam:1': {'id': 'steam:1', 'title': 'Test'}}
            file.write_text(json.dumps({'id': 'steam:1', 'description': 'Original sentence.',
                                        'source': 'Editorial; reviewed factual evidence'}) + '\n',
                            encoding='utf-8')
            self.assertEqual(catalog.add_reviewed_summaries(records, file), 1)
            self.assertEqual(records['steam:1']['description'], 'Original sentence.')
            file.write_text(json.dumps({'id': 'steam:999', 'description': 'Wrong identity.',
                                        'source': 'Test'}) + '\n', encoding='utf-8')
            with self.assertRaises(ValueError):
                catalog.add_reviewed_summaries(records, file)

    def test_historical_discount_dlc_header_repair(self):
        with tempfile.TemporaryDirectory() as d:
            file = Path(d) / 'historical.csv'
            # The actual April 2025 header has 39 names for 40 data cells.
            header = ['AppID', 'Name', 'Release date', 'Estimated owners',
                      'Peak CCU', 'Required age', 'Price', 'DiscountDLC count',
                      'About the game', 'Supported languages', 'Full audio languages',
                      'Reviews', 'Header image', 'Website', 'Support url', 'Support email',
                      'Windows', 'Mac', 'Linux', 'Metacritic score', 'Metacritic url',
                      'User score', 'Positive', 'Negative', 'Score rank', 'Achievements',
                      'Recommendations', 'Notes', 'Average playtime forever',
                      'Average playtime two weeks', 'Median playtime forever',
                      'Median playtime two weeks', 'Developers', 'Publishers',
                      'Categories', 'Genres', 'Tags', 'Screenshots', 'Movies']
            actual = header[:7] + ['Discount', 'DLC count'] + header[8:]
            values = dict.fromkeys(actual, '')
            values.update(row('42', 'Historical Shooter', "Shoot 'Em Up"))
            values.update({'Discount': '50', 'DLC count': '2'})
            with file.open('w', encoding='utf-8', newline='') as f:
                writer = csv.writer(f)
                writer.writerow(header)
                writer.writerow([values[k] for k in actual])
            records = {}
            audit = catalog.merge_snapshot(file, records, set(), {})
            self.assertEqual(audit['counts']['header_repair_discount_dlc_count'], 1)
            self.assertEqual(audit['counts']['source_prose_About the game'], 1)
            self.assertEqual(audit['columns'], actual)
            self.assertEqual(records['42']['developers'], ['Example Studio'])
            self.assertEqual(records['42']['genres'], ['Action'])
            self.assertEqual(records['42']['tags'], ["Shoot 'Em Up"])
            self.assertIn('local-coop', records['42']['modes'])

    def test_reviewed_store_links_reject_conflicts(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d) / 'links.jsonl'
            records = {'steam:1': {'id': 'steam:1', 'title': 'Game'},
                       'steam:2': {'id': 'steam:2', 'title': 'Another', 'gog': ['123']}}
            item = {'id': 'steam:1', 'gog': ['456'], 'gog_slugs': ['game/test'],
                    'source': 'reviewed evidence'}
            path.write_text(json.dumps(item), encoding='utf-8')
            self.assertEqual(catalog.add_reviewed_store_links(records, path), 1)
            self.assertEqual(records['steam:1']['gog'], ['456'])
            item['gog'] = ['123']
            path.write_text(json.dumps(item), encoding='utf-8')
            with self.assertRaisesRegex(ValueError, 'conflicting'):
                catalog.add_reviewed_store_links(records, path)
            item['gog'] = ['invalid']
            path.write_text(json.dumps(item), encoding='utf-8')
            with self.assertRaisesRegex(ValueError, 'invalid'):
                catalog.add_reviewed_store_links(records, path)

    def test_reviewed_demo_does_not_inherit_edition_facts(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d) / 'demos.jsonl'
            records = {'steam:1': {'id': 'steam:1', 'title': 'Game', 'steam': ['1'],
                                    'year': 2025, 'developers': ['Parent Studio'],
                                    'genres': ['Action'], 'tags': ['Run and Gun'],
                                    'modes': ['local-coop'], 'description': 'Full game summary.'}}
            item = {'app_id': '2', 'parent_app_id': '1', 'title': 'Game Demo',
                    'year': 2024, 'developers': ['Demo Studio'], 'source': 'reviewed evidence'}
            path.write_text(json.dumps(item), encoding='utf-8')
            self.assertEqual(catalog.add_reviewed_demos(records, path), 1)
            demo = records['steam:2']
            self.assertEqual(demo['steam'], ['2'])
            self.assertEqual(demo['tags'], ['Run and Gun'])
            self.assertEqual(demo['year'], 2024)
            self.assertEqual(demo['developers'], ['Demo Studio'])
            self.assertNotIn('modes', demo)
            self.assertNotIn('description', demo)
            with self.assertRaises(ValueError):
                catalog.add_reviewed_demos(records, path)
            item.update(app_id='3', parent_app_id='999')
            path.write_text(json.dumps(item), encoding='utf-8')
            with self.assertRaises(ValueError):
                catalog.add_reviewed_demos(records, path)

    def test_reviewed_aliases_collision_checked(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d) / 'links.jsonl'
            records = {'steam:1': {'id': 'steam:1', 'title': 'Game: Subtitle'},
                       'steam:2': {'id': 'steam:2', 'title': 'Unrelated'}}
            item = {'id': 'steam:1', 'aliases': ['Game - Subtitle'], 'source': 'reviewed title'}
            path.write_text(json.dumps(item), encoding='utf-8')
            self.assertEqual(catalog.add_reviewed_store_links(records, path), 1)
            self.assertEqual(records['steam:1']['aliases'], ['Game - Subtitle'])
            item['aliases'] = ['  unrelated  '.strip()]
            path.write_text(json.dumps(item), encoding='utf-8')
            with self.assertRaisesRegex(ValueError, 'ambiguous reviewed alias'):
                catalog.add_reviewed_store_links(records, path)

    def test_reviewed_gameplay_and_independent_demo(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d) / 'facts.jsonl'
            records = {'steam:1': {'id': 'steam:1', 'title': 'Game', 'steam': ['1'], 'tags': ['Arcade']}}
            item = {'id': 'steam:1', 'tags': ["Beat 'em up", 'Arcade'], 'source': 'reviewed gameplay'}
            path.write_text(json.dumps(item), encoding='utf-8')
            self.assertEqual(catalog.add_reviewed_gameplay(records, path), 1)
            self.assertEqual(records['steam:1']['tags'], ["Beat 'em up", 'Arcade'])
            item['tags'] = ['not a controlled label']
            path.write_text(json.dumps(item), encoding='utf-8')
            with self.assertRaises(ValueError):
                catalog.add_reviewed_gameplay(records, path)
            item = {'app_id': '2', 'parent_app_id': '999', 'title': 'New Game Demo',
                    'year': 2023, 'developers': ['Studio'], 'genres': ['Action'],
                    'tags': ["Beat 'em up"], 'source': 'direct demo evidence'}
            path.write_text(json.dumps(item), encoding='utf-8')
            self.assertEqual(catalog.add_reviewed_demos(records, path), 1)
            self.assertEqual(records['steam:2']['tags'], ["Beat 'em up"])
            self.assertNotIn('modes', records['steam:2'])

    def test_missing_columns_are_rejected(self):
        with tempfile.TemporaryDirectory() as d:
            file = Path(d) / 'bad.csv'
            file.write_text('AppID,Name\n1,Not sufficient\n', encoding='utf-8')
            with self.assertRaisesRegex(ValueError, 'missing required columns'):
                catalog.merge_snapshot(file, {}, set(), {})


if __name__ == '__main__':
    unittest.main()
