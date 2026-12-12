# Author: Tsimur Halkin
# Written with the help of Claude Code, an AI coding assistant by Anthropic.
"""Offline checks for the comparison report; no Modal requests."""
import contextlib
import csv
import io
import json
import tempfile
import unittest
from collections import Counter
from pathlib import Path
from unittest.mock import patch

import run


def record(directory, label, product, outcome='ok', bands=(), checks=None):
    run_dir = Path(directory) / 'runs' / label / product / 'run-1'
    run_dir.mkdir(parents=True)
    r = {'label': label, 'product_id': product, 'repeat': 1, 'outcome': outcome, 'elapsed_seconds': 2.0,
         'run_dir': str(run_dir), 'usage': {'prompt_tokens': 100, 'completion_tokens': 20}}
    if outcome == 'ok':
        drafts = [{'finding_index': i, 'summary': band, 'printed_band': {'lower_value': band}, 'interval': '12 godzin',
                   'issues': [], 'rule': {'dose_text': 'pół dawki', 'citation': {'quote': 'q'},
                                          'conditions': {'unmodeled': ['dependency: 1 g']}}} for i, band in enumerate(bands)]
        (run_dir / 'candidates.json').write_text(json.dumps(drafts))
        r.update(findings=len(bands), abstain=not bands, formation={
            'findings': len(bands), 'banded_findings': len(bands), 'formable_candidates': len(bands),
            'candidates_with_issues': 0, 'mean_human_decisions': 3, 'mean_retained_qualifiers': 1,
            'bands': [f'{b}.. ml/min' for b in bands]})
    if checks is not None:
        r.update(source_checks_passed=checks, source_checks_total=7)
    return r


class ReportTest(unittest.TestCase):
    def test_report_agreement_and_blinding(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp)
            runs = [record(tmp, 'a', 'rpl-4282', bands=['26', '10'], checks=7),
                    record(tmp, 'b', 'rpl-4282', bands=['26'], checks=5),
                    record(tmp, 'b', 'rpl-1905', outcome='truncated')]
            rejected = record(tmp, 'b', 'rpl-2112', outcome='invalid_output')
            rejected['finding_diagnostic'] = {'findings': 3, 'valid_findings': 2,
                                              'failures': [{'finding': 3, 'error': 'unsupported renal band'}]}
            (Path(rejected['run_dir']) / 'diagnostic-candidates.json').write_text(json.dumps([
                {'finding_index': 0, 'summary': 's', 'issues': [], 'rule': {'citation': {'quote': 'q'}}}]))
            runs.append(rejected)
            (out / 'runs.json').write_text(json.dumps(runs))
            run.build_report(out)
            report = json.loads((out / 'report.json').read_text())
            self.assertEqual(report['models']['a']['meronem_all_checks_runs'], 1)
            self.assertIsNone(report['models']['a']['cost_usd'])  # no prices configured
            self.assertEqual(report['models']['b']['outcomes'], {'ok': 1, 'truncated': 1, 'invalid_output': 1})
            self.assertEqual(report['models']['b']['valid_output_rate'], 0.333)
            self.assertEqual(report['models']['b']['diagnostic_valid_findings'], '2/3')
            self.assertEqual(report['models']['b']['diagnostic_failures'], {'unsupported renal band': 1})
            self.assertEqual(report['band_agreement']['rpl-4282']['pairwise_jaccard'], {'a vs b': 0.5})
            self.assertEqual(run.band_agreement([record(tmp, 'x', 'none'), record(tmp, 'y', 'none')], ['x', 'y'])
                             ['none']['pairwise_jaccard'], {'x vs y': None})
            self.assertEqual(report['band_agreement']['rpl-4282']['majority_bands'], ['26.. ml/min'])
            matrix = run.outcome_matrix(runs, ['a', 'b'])
            self.assertIn('| b | ✓ | T | ✗ |', matrix)
            with (out / 'blind_review.csv').open() as handle:
                rows = list(csv.DictReader(handle))
            self.assertEqual(len(rows), 4)
            self.assertEqual(Counter(row['answer_status'] for row in rows),
                             {'valid_answer': 3, 'rejected_answer_diagnostic': 1})
            self.assertNotIn('label', rows[0])
            self.assertFalse(any('runs/a' in value or 'runs/b' in value for row in rows for value in row.values()))
            key = json.loads((out / 'blind_review_key.json').read_text())
            self.assertEqual(sorted(k['label'] for k in key.values()), ['a', 'a', 'b', 'b'])


class CostTest(unittest.TestCase):
    def test_cached_tokens_and_ceiling(self):
        price = {'input': 0.15, 'cached_input': 0.03, 'output': 0.50}
        usage = {'prompt_tokens': 10134, 'completion_tokens': 20949, 'prompt_tokens_details': {'cached_tokens': 10112}}
        self.assertAlmostEqual(run.request_cost(usage, price), (22 * 0.15 + 10112 * 0.03 + 20949 * 0.50) / 1e6)
        self.assertIsNone(run.request_cost(usage, None))
        model = {'settings': {'max_tokens': 32768}, 'price_usd_per_mtok': price}
        self.assertAlmostEqual(run.ceiling(model), (40000 * 0.15 + 32768 * 0.50) / 1e6)


class CombineTest(unittest.TestCase):
    def test_missing_first_price_with_no_private_config(self):
        with tempfile.TemporaryDirectory() as tmp, patch.object(run, 'HERE', Path(tmp)), \
                patch.object(run, 'RESULTS', Path(tmp) / 'results'), contextlib.redirect_stdout(io.StringIO()):
            price = {'input': 1.0, 'output': 2.0}
            first, second = run.RESULTS / 'first', run.RESULTS / 'second'
            for folder in (first, second):
                result = record(folder, 'a', 'doc', bands=['26'])
                (Path(result['run_dir']) / 'summary.json').write_text(json.dumps(result))
                (folder / 'runs.json').write_text(json.dumps([result]))
                (folder / 'documents.json').write_text(json.dumps({'documents': [{'product_id': 'doc'}]}))
                model = {'label': 'a', 'model': 'same-id', 'endpoint': folder.name}
                if folder == second:
                    model['price_usd_per_mtok'] = price
                (folder / 'models.json').write_text(json.dumps({'models': [model]}))
            spent, unpriced = run.spent({})
            self.assertEqual(unpriced, 0)
            self.assertAlmostEqual(spent, 0.00028)
            run.build_report(first)
            self.assertEqual(json.loads((first / 'report.json').read_text())['models']['a']['cost_usd'], 0.0001)
            for name, sources in [('forward', [first, second]), ('reverse', [second, first])]:
                run.combine(sources, name)
                out = run.RESULTS / ('combined-' + name)
                config = json.loads((out / 'models.json').read_text())['models'][0]
                self.assertEqual(config['endpoint'], sources[0].name)
                self.assertEqual(config['price_usd_per_mtok'], price)
                self.assertEqual(json.loads((out / 'report.json').read_text())['models']['a']['cost_usd'], 0.0003)
            self.assertNotIn('price_usd_per_mtok', (first / 'models.json').read_text())

    def test_only_borrow_prices_for_matching_unambiguous_model(self):
        m = {'label': 'a', 'model': 'X'}
        priced = dict(m, price_usd_per_mtok={'input': 1})
        other = dict(m, price_usd_per_mtok={'input': 2})
        self.assertNotIn('a', run.model_prices([m], run.saved_prices([dict(priced, model='Y')]), {}))
        prices = run.saved_prices([priced, other])
        self.assertNotIn('a', run.model_prices([m], prices, {}))
        self.assertEqual(run.model_prices([priced], prices, {})['a'], {'input': 1})

    def test_conflicting_model_ids_or_prices_are_not_combined(self):
        with tempfile.TemporaryDirectory() as tmp, patch.object(run, 'RESULTS', Path(tmp)):
            first, second = run.RESULTS / 'first', run.RESULTS / 'second'
            model = {'label': 'a', 'model': 'X', 'price_usd_per_mtok': {'input': 1}}
            for folder in (first, second):
                folder.mkdir()
                (folder / 'documents.json').write_text('{"documents": []}')
                (folder / 'runs.json').write_text('[]')
            (first / 'models.json').write_text(json.dumps({'models': [model]}))
            for change, message in [({'model': 'Y'}, 'Different models'),
                                    ({'price_usd_per_mtok': {'input': 2}}, 'Conflicting prices')]:
                with self.subTest(change=change):
                    (second / 'models.json').write_text(json.dumps({'models': [{**model, **change}]}))
                    with self.assertRaisesRegex(ValueError, message):
                        run.combine([first, second], 'test')

    def test_repeats_renumbered_across_comparisons(self):
        with tempfile.TemporaryDirectory() as tmp:
            dirs = []
            for name in ['first', 'second']:
                d = Path(tmp) / name
                d.mkdir()
                runs = [record(d, 'a', 'rpl-4282', bands=['26'])]
                (d / 'runs.json').write_text(json.dumps(runs))
                (d / 'models.json').write_text(json.dumps({'models': [{'label': 'a'}]}))
                (d / 'documents.json').write_text(json.dumps({'documents': [{'product_id': 'rpl-4282'}]}))
                dirs.append(d)
            original = run.RESULTS
            run.RESULTS = Path(tmp) / 'results'
            try:
                run.combine(dirs, 'test')
            finally:
                run.RESULTS = original
            merged = json.loads((Path(tmp) / 'results/combined-test/runs.json').read_text())
            self.assertEqual([(r['repeat'], r['source_comparison']) for r in merged], [(1, 'first'), (2, 'second')])


class GoldTest(unittest.TestCase):
    def test_empty_template_passes_and_bad_rows_are_reported(self):
        self.assertEqual(run.check_gold(), 0)
        with tempfile.TemporaryDirectory() as tmp:
            gold = Path(tmp)
            (gold / 'gold_documents.csv').write_text((run.HERE / 'gold/gold_documents.csv').read_text(encoding='utf-8'), encoding='utf-8')
            rows = (run.HERE / 'gold/gold_regimens.csv').read_text(encoding='utf-8').splitlines()
            header = rows[0].split(',')
            good = dict.fromkeys(header, '')
            good.update(product_id='rpl-4282', regimen_id='1', kind='banded_regimen', lower_value='26', upper_value='50',
                        printed_as='26-50', dose_text='jedna dawka jednostkowa', interval_value='12', interval_unit='godzin',
                        section='4.2', page='3', source_quote='26-50 jedna dawka jednostkowa', confidence='high')
            bad = dict(good, regimen_id='2', lower_value='50', upper_value='31', upper_operator='>', page='99',
                       source_quote='not in the document', confidence='sure')
            with (gold / 'gold_regimens.csv').open('w', newline='', encoding='utf-8') as handle:
                writer = csv.DictWriter(handle, header)
                writer.writeheader()
                writer.writerows([good, bad])
            buffer = io.StringIO()
            with contextlib.redirect_stdout(buffer):
                self.assertEqual(run.check_gold(gold), 1)
            output = buffer.getvalue()
            self.assertNotIn('#1)', output)
            for message in ['upper_operator', 'lower_value must not exceed', 'page must be', 'source_quote not found', 'confidence']:
                self.assertIn(message, output)


class ArchiveTest(unittest.TestCase):
    def test_spent_reads_packed_runs_once(self):
        import tarfile
        with tempfile.TemporaryDirectory() as tmp:
            results = Path(tmp) / 'results'
            run_dir = results / '20260101T000000Z' / 'runs' / 'a' / 'rpl-4282' / 'run-1'
            run_dir.mkdir(parents=True)
            (results / '20260101T000000Z' / 'models.json').write_text(json.dumps(
                {'models': [{'label': 'a', 'price_usd_per_mtok': {'input': 1.0, 'output': 2.0}}]}))
            (run_dir / 'summary.json').write_text(json.dumps(
                {'label': 'a', 'usage': {'prompt_tokens': 1000000, 'completion_tokens': 1000000}}))
            with tarfile.open(results / run.ARCHIVE, 'w:xz') as tar:
                tar.add(results / '20260101T000000Z', arcname='20260101T000000Z')
            original = run.RESULTS
            run.RESULTS = results
            try:
                self.assertEqual(run.spent({}), (3.0, 0))      # unpacked and packed: counted once
                import shutil
                shutil.rmtree(results / '20260101T000000Z')
                self.assertEqual(run.spent({}), (3.0, 0))      # packed only
                second = results / '20260102T000000Z' / 'runs' / 'a' / 'rpl-4282' / 'run-1'
                second.mkdir(parents=True)
                (results / '20260102T000000Z' / 'models.json').write_text(
                    json.dumps(
                        {'models': [{'label': 'a', 'price_usd_per_mtok': {'input': 1.0, 'output': 2.0}}]}))
                (second / 'summary.json').write_text(json.dumps(
                    {'label': 'a', 'usage': {'prompt_tokens': 1000000, 'completion_tokens': 0}}))
                with contextlib.redirect_stdout(io.StringIO()):
                    self.assertEqual(run.pack(), 0)
                self.assertFalse(second.exists())
                with tarfile.open(results / run.ARCHIVE, 'r:xz') as tar:
                    self.assertEqual(len([m for m in tar if m.isfile()]), 4)
                self.assertEqual(run.spent({}), (4.0, 0))      # both runs, from the archive
            finally:
                run.RESULTS = original


if __name__ == '__main__':
    unittest.main()
