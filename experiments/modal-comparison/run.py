#!/usr/bin/env python3
# Author: Tsimur Halkin
# Written with the help of Claude Code, an AI coding assistant by Anthropic.
"""Compare Modal-hosted models on ChPL rule extraction and candidate formation.

Makes one paid request per model, document and repeat; no automatic retries.
Live runs read configured provider keys from the environment or ignored .env.
Offline reports need no credentials. Drafts remain outside the database.
"""
import argparse
import csv
import json
import os
import random
import shlex
import subprocess
import sys
import time
import urllib.error
import urllib.request
from collections import Counter, defaultdict
from datetime import datetime, timezone
from pathlib import Path
from statistics import mean

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
# Every run and combined report is stored here and versioned with the experiment.
RESULTS = HERE / 'results'
# Conservative per-request input estimate for the cost ceiling; the pinned
# documents serialize to about 10-15k tokens, under half of this.
CEILING_INPUT_TOKENS = 40000
REVIEW_COLUMNS = ['evidence_supported', 'band_dose_correct', 'qualifiers_complete',
                  'unsupported_additions', 'usable_as_pending_candidate', 'notes']


def load_dotenv(names):
    env = {}
    dotenv = ROOT / '.env'
    if not dotenv.exists():
        return env
    for line in dotenv.read_text().splitlines():
        if not line.strip() or line.lstrip().startswith('#') or '=' not in line:
            continue
        name, value = line.split('=', 1)
        name = name.strip().removeprefix('export ')
        if name in names:
            env[name] = ' '.join(shlex.split(value, comments=True))
    return env


def key_name(model):
    if model.get('provider') == 'openai':
        return 'OPENAI_API_KEY'
    return model.get('api_key_env') or 'MODAL_API_KEY'


def modal_env(models):
    """Environment with each model's token; MODAL_API_KEY may come from a proxy ID/secret pair."""
    key_names = {key_name(m) for m in models}
    proxy = {'MODAL_PROXY_TOKEN_ID', 'MODAL_PROXY_TOKEN_SECRET'}
    env = os.environ.copy()
    for name, value in load_dotenv(key_names | proxy).items():
        env.setdefault(name, value)
    if not env.get('MODAL_API_KEY') and all(env.get(name) for name in proxy):
        env['MODAL_API_KEY'] = f"{env['MODAL_PROXY_TOKEN_ID']}.{env['MODAL_PROXY_TOKEN_SECRET']}"
    missing = sorted(name for name in key_names if not env.get(name))
    if missing:
        raise SystemExit(f'{", ".join(missing)} missing; add the Modal token(s) to the ignored .env file '
                         '(or MODAL_PROXY_TOKEN_ID and MODAL_PROXY_TOKEN_SECRET).')
    return env, key_names


def check_connection(models, env):
    """One tiny request per model; prints status, model and latency, never the token."""
    failed = 0
    for m in models:
        token = env[key_name(m)]
        if m.get('provider') == 'openai':
            # Same request shape as the production adapter (Responses API, reasoning low).
            url = 'https://api.openai.com/v1/responses'
            body = {'model': m['model'], 'input': 'Reply with exactly: OK', 'store': False,
                    'max_output_tokens': 512, 'reasoning': {'effort': 'low'}}
        else:
            url = m['endpoint'].rstrip('/')
            if not url.endswith('/chat/completions'):
                url = url.removesuffix('/v1') + '/v1/chat/completions'
            body = {**m.get('settings', {}), 'model': m['model'], 'stream': False, 'max_tokens': 512,
                    'messages': [{'role': 'user', 'content': 'Reply with exactly: OK'}]}
        request = urllib.request.Request(url, json.dumps(body).encode(), method='POST', headers={
            'Content-Type': 'application/json', 'Accept': 'application/json', 'Authorization': f'Bearer {token}'})
        started = time.monotonic()
        try:
            with urllib.request.urlopen(request, timeout=300) as response:
                data = json.loads(response.read())
            if 'choices' in data:
                finish, reply = data['choices'][0].get('finish_reason'), data['choices'][0]['message'].get('content') or ''
            else:
                finish = data.get('status')
                reply = ''.join(part.get('text', '') for item in data.get('output', []) if item.get('type') == 'message'
                                for part in item.get('content', []))
            print(f'{m["label"]}: HTTP 200 in {time.monotonic() - started:.1f}s; model={data.get("model")}; '
                  f'finish={finish}; usage={data.get("usage")}; reply={reply[:80]!r}')
            if data.get('model') != m['model'] and not str(data.get('model', '')).startswith(m['model'] + '-'):
                print(f'  served model differs from configured {m["model"]}; the comparison would reject it.')
                failed += 1
        except urllib.error.HTTPError as error:
            detail = error.read(300).decode(errors='replace').replace(token, '[REDACTED]')
            print(f'{m["label"]}: HTTP {error.code} after {time.monotonic() - started:.1f}s: {detail}')
            failed += 1
        except (urllib.error.URLError, TimeoutError, KeyError, ValueError) as error:
            print(f'{m["label"]}: failed after {time.monotonic() - started:.1f}s: {type(error).__name__}: {error}')
            failed += 1
    return 1 if failed else 0


def run_path(record):
    """A saved run directory; paths are stored relative to the repository root."""
    path = Path(record['run_dir'])
    return path if path.is_absolute() else ROOT / path


def select(items, key, only, kind):
    if not only:
        return items
    wanted = set(only.split(','))
    unknown = wanted - {item[key] for item in items}
    if unknown:
        raise SystemExit(f'Unknown {kind}: {", ".join(sorted(unknown))}')
    return [item for item in items if item[key] in wanted]


def run_models(args):
    models_path = Path(args.models)
    if not models_path.exists():
        raise SystemExit(f'{models_path} is missing; copy models.example.json to models.json and fill in your endpoints.')
    models = select(json.loads(models_path.read_text())['models'], 'label', args.only_models, 'model labels')
    documents = select(json.loads(Path(args.documents).read_text())['documents'], 'product_id', args.only_documents, 'documents')
    if args.check:
        return check_connection(models, modal_env(models)[0])
    requests = len(models) * len(documents) * args.repeats
    print(f'{len(models)} models x {len(documents)} documents x {args.repeats} repeats = {requests} paid requests.')
    per_model = len(documents) * args.repeats
    worst = 0.0
    for m in models:
        limit = ceiling(m)
        if limit is None:
            raise SystemExit(f'{m["label"]} has no price_usd_per_mtok; add it so spending can be bounded.')
        worst += limit * per_model
        if args.dry_run:
            print(f'  {m["label"]}: {m["model"]} {m.get("settings", {})}; worst case ${limit * per_model:.2f}')
    already, unpriced = spent({m['label']: m['price_usd_per_mtok'] for m in models})
    print(f'Worst case for this run: ${worst:.2f}. Spent so far on saved runs: ${already:.2f}'
          + (f' (+{unpriced} unpriced requests)' if unpriced else '') + '.')
    if args.budget is not None and already + worst > args.budget:
        raise SystemExit(f'Refusing: ${already:.2f} spent + ${worst:.2f} worst case exceeds the ${args.budget:.2f} budget. '
                         'Reduce models, documents, repeats or max_tokens.')
    if args.dry_run:
        print('  documents:', ', '.join(d['product_id'] for d in documents))
        return 0

    env, _ = modal_env(models)

    out = RESULTS / datetime.now(timezone.utc).strftime('%Y%m%dT%H%M%SZ')
    out.mkdir(parents=True, mode=0o700)
    (out / 'models.json').write_text(json.dumps({'models': models}, indent=2) + '\n')
    (out / 'documents.json').write_text(json.dumps({'documents': documents}, indent=2) + '\n')
    env.update({
        'RENALSAFE_LIVE_COMPARISON': '1',
        'RENALSAFE_COMPARISON_MODELS': str(out / 'models.json'),
        'RENALSAFE_COMPARISON_DOCUMENTS': str(out / 'documents.json'),
        'RENALSAFE_COMPARISON_OUTPUT_DIR': str(out),
        'RENALSAFE_COMPARISON_REPEATS': str(args.repeats),
        'RENALSAFE_LIVE_HTTP_TIMEOUT_SECONDS': str(args.timeout_seconds),
        'RENALSAFE_EXTRACTION_RETRIEVAL': 'full',
    })
    env.setdefault('GOCACHE', '/tmp/renalsafe-go-cache')
    # Models run concurrently; each model's requests are sequential.
    deadline = len(documents) * args.repeats * (args.timeout_seconds + 30) + 120
    command = ['go', 'test', './internal/extraction', '-run', '^TestLiveModelComparison$',
               '-count=1', f'-timeout={deadline}s', '-v']
    process = subprocess.run(command, cwd=ROOT / 'core', env=env)
    if not (out / 'runs.json').exists():
        print('No runs.json was written; see the test output above.', file=sys.stderr)
        return process.returncode or 1
    rediagnose(out)
    build_report(out, args.seed)
    return process.returncode


def tokens(usage, *names):
    for name in names:
        if isinstance((usage or {}).get(name), int):
            return usage[name]
    return None


def request_cost(usage, price):
    """Actual USD cost of one request from reported usage; None without a price."""
    if not price or not usage:
        return None
    prompt = tokens(usage, 'prompt_tokens', 'input_tokens') or 0
    output = tokens(usage, 'completion_tokens', 'output_tokens') or 0
    details = usage.get('prompt_tokens_details') or usage.get('input_tokens_details') or {}
    cached = min(details.get('cached_tokens') or 0, prompt)
    rate = lambda name: price.get(name, price['input'] if name == 'cached_input' else 0) / 1e6
    return (prompt - cached) * rate('input') + cached * rate('cached_input') + output * rate('output')


def ceiling(model):
    """Worst-case USD for one request: full output cap and a generous input estimate."""
    price = model.get('price_usd_per_mtok')
    if not price:
        return None
    max_tokens = model.get('settings', {}).get('max_tokens', 10000)
    return CEILING_INPUT_TOKENS * price['input'] / 1e6 + max_tokens * price['output'] / 1e6


# Finished runs are packed into one archive; see results/README.md.
ARCHIVE = 'runs.tar.xz'


def saved_comparisons():
    """Yield (name, models.json text or None, [summary dicts]) for every saved run,
    unpacked under results/ or packed in the archive; a run unpacked from the
    archive is counted once."""
    unpacked = set()
    for comparison in sorted(RESULTS.iterdir()) if RESULTS.exists() else []:
        if comparison.is_dir():
            unpacked.add(comparison.name)
            saved = comparison / 'models.json'
            yield (comparison.name, saved.read_text() if saved.exists() else None,
                   [json.loads(f.read_text()) for f in comparison.glob('runs/*/*/run-*/summary.json')])
    archive = RESULTS / ARCHIVE
    if archive.exists():
        import tarfile
        configs, summaries = {}, defaultdict(list)
        with tarfile.open(archive, 'r:xz') as tar:
            for member in tar:
                parts = member.name.split('/')
                if not member.isfile() or parts[0] in unpacked:
                    continue
                if len(parts) == 2 and parts[1] == 'models.json':
                    configs[parts[0]] = tar.extractfile(member).read().decode()
                elif parts[-1] == 'summary.json' and len(parts) >= 3 and parts[1] == 'runs':
                    summaries[parts[0]].append(json.loads(tar.extractfile(member).read()))
        for name in sorted(set(configs) | set(summaries)):
            yield name, configs.get(name), summaries[name]


def pack():
    """Fold every unpacked run under results/ into the archive, then remove the folders."""
    import io
    import lzma
    import shutil
    import tarfile
    archive = RESULTS / ARCHIVE
    unpacked = sorted(d for d in RESULTS.iterdir() if d.is_dir())
    if not unpacked:
        print('Nothing to pack.')
        return 0
    files = {}
    if archive.exists():
        with tarfile.open(archive, 'r:xz') as tar:
            for member in tar:
                if member.isfile() and member.name.split('/')[0] not in {d.name for d in unpacked}:
                    files[member.name] = tar.extractfile(member).read()
    for directory in unpacked:
        for f in directory.rglob('*'):
            if f.is_file():
                files[f.relative_to(RESULTS).as_posix()] = f.read_bytes()
    buffer = io.BytesIO()
    with tarfile.open(fileobj=buffer, mode='w', format=tarfile.PAX_FORMAT) as tar:
        for name in sorted(files):   # fixed order and metadata: the same runs give the same archive
            info = tarfile.TarInfo(name)
            info.size, info.mtime, info.mode = len(files[name]), 1795737600, 0o644
            tar.addfile(info, io.BytesIO(files[name]))
    data = lzma.compress(buffer.getvalue(), preset=9 | lzma.PRESET_EXTREME)
    temporary = archive.with_suffix('.tmp')
    temporary.write_bytes(data)
    with tarfile.open(temporary, 'r:xz') as tar:
        if sorted(m.name for m in tar if m.isfile()) != sorted(files):
            temporary.unlink()
            raise SystemExit('Archive verification failed; nothing was removed.')
    temporary.replace(archive)
    for directory in unpacked:
        shutil.rmtree(directory)
    print(f'Packed {len(unpacked)} run folder(s); {archive.name} holds {len(files)} files, {len(data) / 1e6:.1f} MB.')
    return 0


def model_key(model):
    return model['label'], model.get('model')


def saved_prices(configs):
    """Use a sibling batch as a fallback only for the same model at an unambiguous price."""
    prices = {}
    for model in configs:
        price = model.get('price_usd_per_mtok')
        if price and prices.setdefault(model_key(model), price) != price:
            prices[model_key(model)] = None
    return prices


def configured_prices():
    path = HERE / 'models.json'
    if not path.exists():
        return {}
    return {m['label']: m['price_usd_per_mtok'] for m in json.loads(path.read_text())['models']
            if m.get('price_usd_per_mtok')}


def model_prices(models, archived, configured):
    prices = dict(configured)
    for model in models:
        price = model.get('price_usd_per_mtok') or archived.get(model_key(model))
        if price:
            prices[model['label']] = price
    return prices


def spent(prices_by_label):
    """Prefer each run's prices, then other archived batches, then local settings."""
    total, unpriced = 0.0, 0
    configured = configured_prices()
    configured.update(prices_by_label)
    batches = [(json.loads(saved)['models'] if saved else [], summaries)
               for _, saved, summaries in saved_comparisons() if summaries]
    archived = saved_prices(m for models, _ in batches for m in models)
    for models, summaries in batches:
        prices = model_prices(models, archived, configured)
        for r in summaries:
            cost = request_cost(r.get('usage'), prices.get(r['label']))
            if cost is None:
                unpriced += 1
            else:
                total += cost
    return total, unpriced


def summarize_model(runs):
    ok = [r for r in runs if r['outcome'] == 'ok']
    formations = [r['formation'] for r in ok]
    banded = sum(f['banded_findings'] for f in formations)
    checks = [r for r in ok if 'source_checks_passed' in r]
    inputs = [t for r in runs if (t := tokens(r.get('usage'), 'prompt_tokens', 'input_tokens')) is not None]
    outputs = [t for r in runs if (t := tokens(r.get('usage'), 'completion_tokens', 'output_tokens')) is not None]
    return {
        'runs': len(runs),
        'outcomes': dict(Counter(r['outcome'] for r in runs)),
        'valid_output_rate': round(len(ok) / len(runs), 3) if runs else None,
        'meronem_checks_passed': [f'{r["source_checks_passed"]}/{r["source_checks_total"]}' for r in checks],
        'meronem_all_checks_runs': sum(r['source_checks_passed'] == r['source_checks_total'] for r in checks),
        'findings': sum(f['findings'] for f in formations),
        'banded_findings': banded,
        'formable_candidates': sum(f['formable_candidates'] for f in formations),
        'formation_rate': round(sum(f['formable_candidates'] for f in formations) / banded, 3) if banded else None,
        'candidates_with_issues': sum(f['candidates_with_issues'] for f in formations),
        'abstentions': sum(bool(r.get('abstain')) for r in ok),
        'mean_human_decisions': round(mean(f['mean_human_decisions'] for f in formations), 2) if formations else None,
        'mean_retained_qualifiers': round(mean(f['mean_retained_qualifiers'] for f in formations), 2) if formations else None,
        'mean_elapsed_seconds': round(mean(r['elapsed_seconds'] for r in runs), 1) if runs else None,
        'rejected_answers_diagnosed': len(diagnosed := [r['finding_diagnostic'] for r in runs if r.get('finding_diagnostic')]),
        'diagnostic_valid_findings': f'{sum(d["valid_findings"] for d in diagnosed)}/{sum(d["findings"] for d in diagnosed)}' if diagnosed else None,
        'diagnostic_meronem_checks': [f'{d["source_checks_passed"]}/{d["source_checks_total"]}' for d in diagnosed if 'source_checks_passed' in d],
        'diagnostic_failures': dict(Counter(f['error'] for d in diagnosed for f in d['failures'])),
        'v2': summarize_v2(runs),
        'language': summarize_language(runs),
        'cost_usd': round(sum(r['cost_usd'] for r in runs), 4) if all(r.get('cost_usd') is not None for r in runs) else None,
        'mean_input_tokens': round(mean(inputs)) if inputs else None,
        'mean_output_tokens': round(mean(outputs)) if outputs else None,
    }


def summarize_v2(runs):
    """Same answers re-scored offline with validator v2 (worded and descending bands)."""
    scores = [r['validator_v2'] for r in runs if r.get('validator_v2')]
    ok = [v for v in scores if v.get('outcome') == 'ok']
    checks = [v for v in ok if 'source_checks_passed' in v]
    return {
        'valid_output_rate': round(len(ok) / len(runs), 3) if runs else None,
        'outcomes': dict(Counter(v.get('outcome') for v in scores)),
        'banded_findings': sum(v['formation']['banded_findings'] for v in ok),
        'formable_candidates': sum(v['formation']['formable_candidates'] for v in ok),
        'meronem_checks_passed': [f'{v["source_checks_passed"]}/{v["source_checks_total"]}' for v in checks],
    }


def summarize_language(runs):
    """Pool language diagnostics for responses the analysis parser could decode."""
    pooled = {'phrase_values': Counter(), 'bands': Counter(), 'summary_language': Counter(),
              'unresolved_language': Counter()}
    examples = defaultdict(list)
    answers = 0
    for r in runs:
        language = r.get('language')
        if not language:
            continue
        answers += 1
        for key in pooled:
            pooled[key].update(language.get(key, {}))
        for cls, items in (language.get('phrase_examples') or {}).items():
            examples[cls].extend(i for i in items if i not in examples[cls])
    phrases = pooled['phrase_values']
    total = sum(phrases.values())
    return {'answers': answers, **{k: dict(v) for k, v in pooled.items()},
            'phrase_exact_rate': round(phrases['exact'] / total, 3) if total else None,
            'phrase_examples': {k: v[:4] for k, v in examples.items()}}


def band_agreement(runs, labels, scored=lambda r: r if r['outcome'] == 'ok' else None):
    """Pairwise Jaccard over printed band sets from each model's first valid run."""
    by_doc = defaultdict(dict)
    for r in sorted(runs, key=lambda r: r['repeat']):
        if (score := scored(r)) is not None:
            by_doc[r['product_id']].setdefault(r['label'], set(score['formation']['bands']))
    agreement = {}
    for doc, bands in by_doc.items():
        present = [label for label in labels if label in bands]
        counts = Counter(band for label in present for band in bands[label])
        pairs = {}
        for i, a in enumerate(present):
            for b in present[i + 1:]:
                union = bands[a] | bands[b]
                # Two models without banded findings agree on nothing measurable.
                pairs[f'{a} vs {b}'] = round(len(bands[a] & bands[b]) / len(union), 3) if union else None
        agreement[doc] = {
            'bands_by_model': {label: sorted(bands[label]) for label in present},
            'majority_bands': sorted(b for b, n in counts.items() if n > len(present) / 2),
            'pairwise_jaccard': pairs,
        }
    return agreement


def blind_review(out, runs, seed):
    rows, key = [], {}
    for r in runs:
        if r['outcome'] == 'ok':
            status, name = 'valid_answer', 'candidates.json'
        elif r.get('finding_diagnostic'):
            status, name = 'rejected_answer_diagnostic', 'diagnostic-candidates.json'
        else:
            continue
        drafts = json.loads((run_path(r) / name).read_text())
        for d in drafts:
            qualifiers = (d['rule'].get('conditions') or {}).get('unmodeled', [])
            band = d.get('printed_band') or {}
            rows.append({
                'product_id': r['product_id'], 'answer_status': status, 'finding_index': d['finding_index'], 'summary': d['summary'],
                'band': ' '.join(filter(None, [band.get('lower_operator'), band.get('lower_value'), '..',
                                              band.get('upper_operator'), band.get('upper_value'), band.get('renal_unit')])) if band else '',
                'dose_text': d['rule'].get('dose_text', ''), 'interval': d.get('interval', ''),
                'qualifiers': ' | '.join(qualifiers), 'quote': d['rule']['citation'].get('quote', ''),
                'automatic_issues': ' | '.join(d['issues']),
                '_key': {'label': r['label'], 'repeat': r['repeat'], 'run_dir': r['run_dir']},
            })
    random.Random(seed).shuffle(rows)
    rows.sort(key=lambda row: row['product_id'])
    for index, row in enumerate(rows, 1):
        row['review_id'] = f'R{index:04d}'
        key[row['review_id']] = row.pop('_key')
    columns = ['review_id', 'product_id', 'answer_status', 'finding_index', 'summary', 'band', 'dose_text', 'interval',
               'qualifiers', 'quote', 'automatic_issues', *REVIEW_COLUMNS]
    with (out / 'blind_review.csv').open('w', newline='') as handle:
        writer = csv.DictWriter(handle, columns)
        writer.writeheader()
        writer.writerows({**row, **{c: '' for c in REVIEW_COLUMNS}} for row in rows)
    (out / 'blind_review_key.json').write_text(json.dumps(key, indent=2) + '\n')
    return len(rows)


def fmt_cost(value):
    return 'n/a' if value is None else f'{value:.4f}'


def build_report(out, seed=2026):
    runs = json.loads((out / 'runs.json').read_text())
    config = out / 'models.json'
    models = json.loads(config.read_text())['models'] if config.exists() else []
    archived = {}
    if any(not m.get('price_usd_per_mtok') for m in models):
        archived = saved_prices(m for _, saved, summaries in saved_comparisons() if saved and summaries
                                for m in json.loads(saved)['models'])
    prices = model_prices(models, archived, {})
    if any(r['label'] not in prices for r in runs):
        prices = {**configured_prices(), **prices}
    for r in runs:
        r['cost_usd'] = request_cost(r.get('usage'), prices.get(r['label']))
    labels = list(dict.fromkeys(r['label'] for r in runs))
    models = {label: summarize_model([r for r in runs if r['label'] == label]) for label in labels}
    per_document = defaultdict(dict)
    for r in runs:
        f = r.get('formation') or {}
        per_document[r['product_id']].setdefault(r['label'], []).append({
            'repeat': r['repeat'], 'outcome': r['outcome'], 'findings': r.get('findings'),
            'banded': f.get('banded_findings'), 'formable': f.get('formable_candidates'),
            'checks': f'{r["source_checks_passed"]}/{r["source_checks_total"]}' if 'source_checks_passed' in r else None,
            'diagnostic': r.get('finding_diagnostic'),
        })
    v2_ok = lambda r: r['validator_v2'] if (r.get('validator_v2') or {}).get('outcome') == 'ok' else None
    report = {
        'models': models, 'per_document': per_document, 'band_agreement': band_agreement(runs, labels),
        'band_agreement_v2': band_agreement(runs, labels, v2_ok),
        'blind_review_rows': blind_review(out, runs, seed),
        'limitations': [
            'Only Meronem has automatic source checks; other documents have no gold labels.',
            'Band agreement measures consistency between models, not correctness.',
            'Formation scores structural completeness of offline drafts, not clinical validity.',
            'Generation settings may differ per model; this compares configured pipelines.',
            'Small repeat counts cannot establish failure rates.',
            'Diagnostic findings come from answers the application rejects; they show partial quality, not usable output.',
            'Validator v2 is a comparison-only re-score; the application still uses v1.',
        ],
    }
    (out / 'report.json').write_text(json.dumps(report, indent=2) + '\n')

    lines = ['# Modal model comparison', '', f'Artifacts: `{out.relative_to(ROOT) if out.is_relative_to(ROOT) else out}`', '',
             '| Model | Valid | Meronem checks | Findings | Banded | Formable | Formation rate | Issues | Human decisions | Latency s | In / out tokens | Cost $ |',
             '|---|---|---|---|---|---|---|---|---|---|---|---|']
    for label, m in models.items():
        lines.append(f'| {label} | {m["valid_output_rate"]} | {", ".join(m["meronem_checks_passed"]) or "–"} | '
                     f'{m["findings"]} | {m["banded_findings"]} | {m["formable_candidates"]} | {m["formation_rate"]} | '
                     f'{m["candidates_with_issues"]} | {m["mean_human_decisions"]} | {m["mean_elapsed_seconds"]} | '
                     f'{m["mean_input_tokens"]} / {m["mean_output_tokens"]} | {fmt_cost(m["cost_usd"])} |')
    lines += ['', '## Failures', '']
    failures = [f'- {label}: {dict(m["outcomes"])}' for label, m in models.items() if set(m['outcomes']) - {'ok'}]
    lines += failures or ['None.']
    lines += ['', '## Rejected answers, per-finding diagnostic', '',
              'The outcome above is what the application decides. Here each finding of a complete but rejected '
              'answer is re-validated alone.', '']
    diagnostics = [f'- {label}: {m["diagnostic_valid_findings"]} findings valid in {m["rejected_answers_diagnosed"]} rejected answer(s); '
                   f'Meronem checks on valid findings {", ".join(m["diagnostic_meronem_checks"]) or "–"}; failures {m["diagnostic_failures"]}'
                   for label, m in models.items() if m['rejected_answers_diagnosed']]
    lines += diagnostics or ['None.']
    lines += ['', '## Validator v2, offline re-score of the same answers', '',
              'v1 is the application validator. v2 also accepts bands printed in words ("mniejszy niż 50", '
              '"20 do 49") and descending ranges ("50-31"). No new requests.', '',
              '| Model | Valid v1 | Valid v2 | Banded v2 | Formable v2 | Meronem v2 | v2 outcomes |', '|---|---|---|---|---|---|---|']
    for label, m in models.items():
        v2 = m['v2']
        lines.append(f'| {label} | {m["valid_output_rate"]} | {v2["valid_output_rate"]} | {v2["banded_findings"]} | '
                     f'{v2["formable_candidates"]} | {", ".join(v2["meronem_checks_passed"]) or "–"} | {v2["outcomes"]} |')
    lines += ['', '## Polish-language handling (decodable responses only)', '',
              'Source-phrase values (dose text, units, metric) checked against the cited Polish block. Bands: '
              'symbols as printed vs Polish wording/descending ranges correctly converted vs reversed bounds copied.', '',
              '| Model | Answers | Phrases exact | Wrong block cited | Translated | Diacritics lost | Inflection/reorder | Other | '
              'Bands as printed | Worded/descending understood | Reversed copied | Point value as range | Unsupported | Summaries pl/en |',
              '|---|---|---|---|---|---|---|---|---|---|---|---|---|---|']
    for label, m in models.items():
        lang = m['language']
        p, b, sl = lang['phrase_values'], lang['bands'], lang['summary_language']
        lines.append(f'| {label} | {lang["answers"]} | {lang["phrase_exact_rate"]} | {p.get("wrong_block_cited", 0)} | {p.get("translated_to_english", 0)} | '
                     f'{p.get("diacritics_lost", 0)} | {p.get("inflection_or_reordering", 0)} | '
                     f'{p.get("other_unsupported", 0) + p.get("case_changed", 0) + p.get("unknown_evidence", 0)} | '
                     f'{b.get("symbol_or_dash_as_printed", 0)} | {b.get("worded_or_descending_understood", 0)} | '
                     f'{b.get("reversed_bounds_copied", 0)} | {b.get("point_value_as_range", 0)} | {b.get("unsupported", 0) + b.get("unknown_evidence", 0)} | '
                     f'{sl.get("pl", 0)}/{sl.get("en", 0)} |')
    lines += ['', 'All documents are Polish; without an English control these show Polish-handling symptoms, '
              'not that Polish caused them.']
    lines += ['', '## Outcome per document and repeat, v1', ''] + outcome_matrix(runs, labels)
    lines += ['', '## Outcome per document and repeat, v2', ''] + outcome_matrix(
        runs, labels, lambda r: (r.get('validator_v2') or {}).get('outcome', r['outcome']))
    for title, agreement in [('## Band agreement, v1 (consistency, not correctness)', report['band_agreement']),
                             ('## Band agreement, v2', report['band_agreement_v2'])]:
        lines += ['', title, '']
        lines += agreement_lines(agreement)
    lines += ['', f'Blind review: `blind_review.csv` ({report["blind_review_rows"]} drafts). '
              'Keep `blind_review_key.json` away from reviewers.', '', '## Limitations', '']
    lines += [f'- {item}' for item in report['limitations']]
    (out / 'report.md').write_text('\n'.join(lines) + '\n')
    print('\n'.join(lines))


OUTCOME_CODES = {'ok': '✓', 'invalid_output': '✗', 'malformed_output': 'M', 'truncated': 'T',
                 'timeout': 'O', 'http_error': 'E', 'provider_error': 'E', 'connection_error': 'E', 'canceled': 'E'}


def outcome_matrix(runs, labels, outcome=lambda r: r['outcome']):
    """Markdown table: one row per model, one cell per document with each repeat's outcome."""
    docs = list(dict.fromkeys(r['product_id'] for r in runs))
    cells = defaultdict(list)
    for r in sorted(runs, key=lambda r: r['repeat']):
        cells[r['label'], r['product_id']].append(OUTCOME_CODES.get(outcome(r), '?'))
    lines = ['| Model | ' + ' | '.join(docs) + ' |', '|---|' + '---|' * len(docs)]
    for label in labels:
        lines.append(f'| {label} | ' + ' | '.join(''.join(cells[label, d]) or '–' for d in docs) + ' |')
    return lines + ['', '✓ valid · ✗ rejected by validator · M malformed JSON · T truncated at output cap · O timeout · E provider/HTTP error']


def agreement_lines(agreement):
    lines = []
    for doc, a in agreement.items():
        scored = {k: v for k, v in a['pairwise_jaccard'].items() if v is not None}
        if not any(a['bands_by_model'].values()):
            lines.append(f'- **{doc}**: no valid answer contained a renal band; not comparable')
            continue
        mean_j = round(mean(scored.values()), 3) if scored else None
        lines.append(f'- **{doc}**: majority bands {a["majority_bands"] or "none"}; mean pairwise Jaccard {mean_j} '
                     f'over {len(scored)} pair(s); bands by model: '
                     + '; '.join(f'{label} {sorted(b) or "none"}' for label, b in a['bands_by_model'].items()))
    return lines


def combine(sources, name):
    """Merge saved comparisons into one report; repeats are renumbered per model and document."""
    out = RESULTS / f'combined-{name}'
    out.mkdir(parents=True, exist_ok=True, mode=0o700)
    runs, models, documents, count = [], {}, {}, Counter()
    for source in sources:
        source = Path(source).resolve()
        for m in json.loads((source / 'models.json').read_text())['models']:
            first = models.setdefault(m['label'], m)
            if model_key(first) != model_key(m):
                raise ValueError(f"Different models share label {m['label']}")
            price = m.get('price_usd_per_mtok')
            if price and first.get('price_usd_per_mtok') and first['price_usd_per_mtok'] != price:
                raise ValueError(f"Conflicting prices for {m['label']}")
            if price:
                first['price_usd_per_mtok'] = price
        for d in json.loads((source / 'documents.json').read_text())['documents']:
            documents.setdefault(d['product_id'], d)
        for r in sorted(json.loads((source / 'runs.json').read_text()), key=lambda r: r['repeat']):
            count[r['label'], r['product_id']] += 1
            runs.append({**r, 'source_repeat': r['repeat'], 'repeat': count[r['label'], r['product_id']],
                         'source_comparison': source.name})
    (out / 'models.json').write_text(json.dumps({'models': list(models.values())}, indent=2) + '\n')
    (out / 'documents.json').write_text(json.dumps({'documents': list(documents.values())}, indent=2) + '\n')
    (out / 'runs.json').write_text(json.dumps(runs, indent=2) + '\n')
    (out / 'sources.json').write_text(json.dumps([Path(s).resolve().name for s in sources], indent=2) + '\n')
    build_report(out)


GOLD_KINDS = {'banded_regimen', 'dialysis', 'no_adjustment', 'recommendation_absent', 'contraindicated', 'caution_monitoring'}


def check_gold(directory=HERE / 'gold'):
    """Format check for filled gold labels; it does not judge clinical correctness."""
    import re
    with (directory / 'gold_documents.csv').open(encoding='utf-8', newline='') as handle:
        documents = {row['product_id']: row for row in csv.DictReader(handle)}
    texts, page_counts = {}, {}
    manifest = {d['product_id']: d for d in json.loads((ROOT / 'data/sources/pl-2026-11-09/manifest.json').read_text())['documents']}
    for product in documents:
        text = (ROOT / 'data/sources/pl-2026-11-09' / manifest[product]['text_path']).read_text(encoding='utf-8')
        texts[product] = ' '.join(text.split())
        page_counts[product] = manifest[product]['physical_page_count']
    problems, filled = [], Counter()
    number = re.compile(r'^(0|[1-9][0-9]*)(\.[0-9]+)?$')
    with (directory / 'gold_regimens.csv').open(encoding='utf-8', newline='') as handle:
        regimens = list(csv.DictReader(handle))
    for line, row in enumerate(regimens, 2):
        where = f'gold_regimens.csv line {line} ({row["product_id"]} #{row["regimen_id"]})'
        if not row['kind'].strip():
            if any(v.strip() for k, v in row.items() if k not in ('product_id', 'regimen_id')):
                problems.append(f'{where}: values filled but kind is empty')
            continue
        filled[row['product_id']] += 1
        if row['product_id'] not in documents:
            problems.append(f'{where}: unknown product_id')
            continue
        if row['kind'] not in GOLD_KINDS:
            problems.append(f'{where}: kind must be one of {sorted(GOLD_KINDS)}')
        for side, allowed in [('lower', {'', '>', '>='}), ('upper', {'', '<', '<='})]:
            value, op = row[f'{side}_value'].strip(), row[f'{side}_operator'].strip()
            if op not in allowed:
                problems.append(f'{where}: {side}_operator must be one of {sorted(allowed - {""})} or blank')
            if value and not number.match(value):
                problems.append(f'{where}: {side}_value must be a plain number with a decimal point')
            if op and not value:
                problems.append(f'{where}: {side}_operator without {side}_value')
        for field in ['dose_value', 'interval_value']:
            if row[field].strip() and not number.match(row[field].strip()):
                problems.append(f'{where}: {field} must be a plain number with a decimal point')
        lo, hi = row['lower_value'].strip(), row['upper_value'].strip()
        if lo and hi and number.match(lo) and number.match(hi) and float(lo) > float(hi):
            problems.append(f'{where}: lower_value must not exceed upper_value (write 31 and 50 for a printed "50-31")')
        if row['kind'] == 'banded_regimen':
            if not (lo or hi):
                problems.append(f'{where}: banded_regimen needs a lower or upper value')
            if not row['printed_as'].strip():
                problems.append(f'{where}: banded_regimen needs printed_as')
            if not (row['dose_text'].strip() or row['dose_value'].strip() or row['interval_value'].strip()):
                problems.append(f'{where}: banded_regimen needs a dose or an interval')
        page = row['page'].strip()
        if not page.isdigit() or not 1 <= int(page) <= page_counts[row['product_id']]:
            problems.append(f'{where}: page must be a physical page between 1 and {page_counts[row["product_id"]]}')
        quote = ' '.join(row['source_quote'].split())
        if not quote:
            problems.append(f'{where}: source_quote is required')
        elif quote not in texts[row['product_id']]:
            problems.append(f'{where}: source_quote not found in the pinned PDF text (copy a shorter exact fragment)')
        if row['confidence'].strip() not in {'high', 'medium', 'low'}:
            problems.append(f'{where}: confidence must be high, medium or low')
    for product, doc in documents.items():
        if doc['has_renal_adjustment'].strip() not in {'yes', 'no', 'unclear', ''}:
            problems.append(f'gold_documents.csv {product}: has_renal_adjustment must be yes, no or unclear')
        declared = doc['regimen_rows'].strip()
        if declared and declared != str(filled[product]):
            problems.append(f'gold_documents.csv {product}: regimen_rows says {declared}, {filled[product]} rows are filled')
    labelled = sum(1 for p in documents if filled[p] or documents[p]['has_renal_adjustment'].strip())
    print(f'{labelled}/{len(documents)} documents labelled, {sum(filled.values())} regimen rows filled.')
    for problem in problems:
        print('  -', problem)
    print('No format problems.' if not problems else f'{len(problems)} problem(s).')
    return 1 if problems else 0


def rediagnose(out):
    """Re-apply the Go per-finding diagnostic to saved answers; no requests."""
    env = dict(os.environ, RENALSAFE_COMPARISON_REDIAGNOSE=str(out))
    env.setdefault('GOCACHE', '/tmp/renalsafe-go-cache')
    command = ['go', 'test', './internal/extraction', '-run', '^TestRecordedComparisonDiagnostic$', '-count=1']
    if subprocess.run(command, cwd=ROOT / 'core', env=env, stdout=subprocess.DEVNULL).returncode:
        raise SystemExit('Re-diagnosis failed; run it with -v for details.')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--models', default=str(HERE / 'models.json'))
    parser.add_argument('--documents', default=str(HERE / 'documents.json'))
    parser.add_argument('--only-models', help='Comma-separated model labels to run.')
    parser.add_argument('--only-documents', help='Comma-separated product IDs to run, e.g. rpl-4282.')
    parser.add_argument('--repeats', type=int, default=1, help='Requests per model and document, 1-5 (default: 1).')
    parser.add_argument('--timeout-seconds', type=int, default=300, help='Per-request HTTP deadline, 1-600 (default: 300).')
    parser.add_argument('--budget', type=float, help='Refuse to start if spent + worst-case cost would exceed this many USD.')
    parser.add_argument('--spent', action='store_true', help='Print the actual cost of all saved comparison runs.')
    parser.add_argument('--seed', type=int, default=2026, help='Shuffle seed for the blinded review sheet.')
    parser.add_argument('--dry-run', action='store_true', help='Print the plan and request count without calling Modal.')
    parser.add_argument('--check', action='store_true', help='Send one tiny request per model to test the connection.')
    parser.add_argument('--combine', nargs='+', metavar='DIR', help='Merge saved comparisons (already re-scored) into one report.')
    parser.add_argument('--name', default='all', help='Name for --combine output (results/combined-NAME).')
    parser.add_argument('--check-gold', action='store_true', help='Check the format of the gold labels in gold/.')
    parser.add_argument('--pack', action='store_true', help='Fold unpacked runs under results/ into results/runs.tar.xz.')
    parser.add_argument('--report', metavar='DIR', help='Rebuild the report from an existing output directory; no requests.')
    args = parser.parse_args()
    if not 1 <= args.repeats <= 5:
        parser.error('--repeats must be between 1 and 5')
    if not 1 <= args.timeout_seconds <= 600:
        parser.error('--timeout-seconds must be between 1 and 600')
    if args.spent:
        models_path = Path(args.models)
        labels = {m['label']: m['price_usd_per_mtok'] for m in json.loads(models_path.read_text())['models']
                  if m.get('price_usd_per_mtok')} if models_path.exists() else {}
        total, unpriced = spent(labels)
        print(f'Spent on saved comparison runs: ${total:.4f}' + (f' (+{unpriced} unpriced requests)' if unpriced else ''))
        return 0
    if args.pack:
        return pack()
    if args.check_gold:
        return check_gold()
    if args.combine:
        combine(args.combine, args.name)
        return 0
    if args.report:
        out = Path(args.report).resolve()
        rediagnose(out)
        build_report(out, args.seed)
        return 0
    return run_models(args)


if __name__ == '__main__':
    sys.exit(main())
