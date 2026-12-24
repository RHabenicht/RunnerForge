import copy
import json
import pathlib
import tempfile
import unittest

import build_catalog as catalog


class CatalogTests(unittest.TestCase):
    def test_adept_attribute_modifier_correction(self):
        data = json.loads((pathlib.Path(__file__).parent / 'go/srcapp/catalog.json').read_text())
        powers = [copy.deepcopy(row) for row in data['entries']
                  if 4832 <= row['id'] <= 4837]
        self.assertEqual(len(powers), 6)
        for power in powers:
            mod = power['fields']['Mods']
            power['fields']['Mods'] = mod[:2] + 'R' + mod[3:]
        catalog.verify_adept_attribute_corrections(powers)
        self.assertEqual([power['fields']['Mods'] for power in powers],
                         ['+1BOD', '+1BOD', '+1STR', '+1STR', '+1QCK', '+1QCK'])
        before = copy.deepcopy(powers)
        catalog.verify_adept_attribute_corrections(powers)
        self.assertEqual(before, powers)

    def test_policy(self):
        for sources, expected in [
            ([], False), (['sr3'], True), (['sr3', 'sr2'], False),
            (['tss'], False), (['r3'], False), (['r3r'], True),
            (['unknown'], False),
        ]:
            with self.subTest(sources=sources):
                self.assertEqual(catalog.valid({'sources': sources}, catalog.APPROVED), expected)

    def test_citation_extraction(self):
        self.assertEqual(catalog.refs(['sr3.90|tss.13|newbook.12'], set()),
                         ['newbook', 'sr3', 'tss'])
        self.assertEqual(catalog.refs(['Bioware.dat target.w/SM2 1.50'], set()), [])

    def test_embedded_citation_and_stable_ids(self):
        books = [{'code': 'sr3', 'allowed': True}]
        records = [
            dict(id=8, kind='skills', sources=['sr3'],
                 fields={'specializations': ['Specialty|tss.13|']}),
            dict(id=42, kind='gear', sources=['sr3'], fields={}),
        ]
        with tempfile.TemporaryDirectory() as directory:
            output = pathlib.Path(directory) / 'catalog.json'
            excluded = pathlib.Path(directory) / 'quarantine.json'
            result = catalog.write_catalog(books, records, [], output, excluded)
            self.assertEqual([item['id'] for item in result['entries']], [42])
            self.assertEqual(json.loads(excluded.read_text())[0]['id'], 8)
            first = (output.read_bytes(), excluded.read_bytes())
            catalog.write_catalog(books, records, [], output, excluded)
            self.assertEqual(first, (output.read_bytes(), excluded.read_bytes()))

    def test_duplicate_ids_rejected_before_write(self):
        with tempfile.TemporaryDirectory() as directory:
            output = pathlib.Path(directory) / 'catalog.json'
            with self.assertRaises(ValueError):
                catalog.write_catalog([], [{'id': 1}, {'id': 1}], [],
                                      output, pathlib.Path(directory) / 'quarantine.json')
            self.assertFalse(output.exists())

    def test_mythos_skill_stays_custom(self):
        books = [{'code': 'sr3', 'allowed': True}]
        records = [dict(id=8436, kind='skills', name='AC:Mythos:Folklore',
                        sources=['sr3'], fields={'page_reference': 'sr3.XXX'})]
        with tempfile.TemporaryDirectory() as directory:
            output = pathlib.Path(directory) / 'catalog.json'
            excluded = pathlib.Path(directory) / 'quarantine.json'
            result = catalog.write_catalog(books, records, [], output, excluded)
            self.assertEqual(result['entries'], [])
            self.assertEqual([item['id'] for item in json.loads(excluded.read_text())], [8436])

    def test_printed_skill_names_and_custom_only_rows(self):
        data = json.loads((pathlib.Path(__file__).parent / 'go/srcapp/catalog.json').read_text())
        excluded = json.loads((pathlib.Path(__file__).parent / 'go/data/quarantine.json').read_text())
        names = {item['name'] for item in data['entries'] if item['kind'] == 'skills'}
        custom = {item['name'] for item in excluded if item['kind'] == 'skills'}
        self.assertTrue({'Pole Arms/Staffs', 'Unarmed Combat'} <= names)
        self.assertTrue(catalog.CUSTOM_ONLY_SKILLS <= custom)
        self.assertFalse(catalog.CUSTOM_ONLY_SKILLS & names)
        self.assertFalse(any(item['group'] in catalog.TYPED_SKILL_GROUPS
                             for item in data['entries'] if item['kind'] == 'skills'))
        typed = [item for item in excluded if item['kind'] == 'skills'
                 and item['group'] in catalog.TYPED_SKILL_GROUPS]
        self.assertEqual(len(typed), 16)

    def test_revised_bikes_cars_and_remaining_legacy_exclusions(self):
        root = pathlib.Path(__file__).parent
        active = json.loads((root / 'go/srcapp/catalog.json').read_text())
        excluded = json.loads((root / 'go/data/quarantine.json').read_text())
        with tempfile.TemporaryDirectory() as directory:
            output = pathlib.Path(directory) / 'catalog.json'
            quarantine = pathlib.Path(directory) / 'quarantine.json'
            result = catalog.write_catalog(
                copy.deepcopy(active['books']), copy.deepcopy(active['entries'] + excluded),
                active['parser_warnings'], output, quarantine,
            )
            by_id = {row['id']: row for row in result['entries']}
            self.assertEqual(by_id[5162]['sources'], ['r3r', 'sr3'])
            self.assertEqual(by_id[5162]['fields']['Book.Page'], 'sr3.308, r3r.158')
            self.assertEqual(by_id[5227]['name'], 'LAV-98 Devil Rat')
            self.assertEqual(by_id[5297]['fields']['$Cost'], '341200')
            self.assertEqual(by_id[5315]['fields']['Cargo/Load'], '4/340')
            self.assertEqual(by_id[5291]['fields']['Seating'], '2+1b')
            self.assertEqual(by_id[5291]['fields']['Entry'], '2d+1x')
            self.assertEqual(by_id[2490]['name'], 'Sony CB5000 Cybercam')
            self.assertEqual(result['statistics']['vehicles']['retained'], 135)
            remaining = json.loads(quarantine.read_text())
            self.assertTrue(any(row['kind'] == 'vehicles' and 'sr2' in row['sources']
                                for row in remaining))
            first = (output.read_bytes(), quarantine.read_bytes())
            catalog.write_catalog(result['books'], result['entries'] + remaining,
                                  active['parser_warnings'], output, quarantine)
            self.assertEqual(first, (output.read_bytes(), quarantine.read_bytes()))


if __name__ == '__main__':
    unittest.main()
