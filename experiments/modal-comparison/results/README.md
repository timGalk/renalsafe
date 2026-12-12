# Rebuild the comparison report from saved responses

[Methods](../report/METHODS.md) · [Results](../report/REPORT.md) · [Request data](../report/runs.csv) · [Generated tables](generated-report.md)

The [archive](runs.tar.xz) contains **191 provider responses**. The four main batches account for 189 requests. Two preliminary requests tested output limits and are excluded from the main analysis. The combined directory contains a summary of the four batches, with no additional requests.

## What runs offline

The original requests went to Modal and OpenAI over the network. The steps below read the answers those providers returned. For example, the Go validator can check how a saved answer represented a descending range without asking the model to read the document again. Python then aggregates the results. The archive contains no model weights. To generate answers for a different prompt or document, [run a new comparison online](../README.md#generate-new-responses-online).

## Offline verification

Use a fresh checkout, Python 3, Go 1.25 or later, and `tar` with XZ support. Have the Go dependencies available in the module cache before working offline. Run the following from the repository root. No private `models.json`, API credentials, database or live inference are required.

### 1. Extract the archive and rebuild the four main batches

Use a clean results directory. Extraction restores the saved directories, and `--report` rewrites derived files in the unpacked copies. The compressed archive and provider responses stay unchanged.

```sh
set -e
exp=experiments/modal-comparison
results="$exp/results"
tar -xJf "$results/runs.tar.xz" -C "$results"
for batch in 20261126T215153Z 20261126T220650Z 20261126T223653Z 20261128T103243Z
do
  python3 "$exp/run.py" --report "$results/$batch" > /dev/null
done
```

The runner uses the stored strict outcomes and draft records, re-applies the diagnostic checks, and recomputes exploratory v2 and language scores from the saved responses. It does not generate new answers. Use the individual batch directories for this step, since each holds its own source inputs.

### 2. Combine in chronological order and compare

Continue in the same shell. The order determines repeat numbering. A new output name preserves the archived reference report.

```sh
python3 "$exp/run.py" --combine \
  "$results/20261126T215153Z" "$results/20261126T220650Z" \
  "$results/20261126T223653Z" "$results/20261128T103243Z" \
  --name reproduced > /dev/null
python3 - "$results" <<'PY'
import json
import sys
from pathlib import Path

root = Path(sys.argv[1])
expected = json.loads((root / 'combined-nine-models/report.json').read_text())
actual = json.loads((root / 'combined-reproduced/report.json').read_text())
if actual != expected:
    raise SystemExit('Rebuilt report differs from the archived report')
print('All nine model summaries, diagnostics and agreement tables match.')
PY
```

Open `results/combined-reproduced/report.md` for the tables. The JSON comparison avoids the output-directory name in the Markdown heading. The first GLM Flash NVFP4 batch lacks prices. The later batch supplies the rates for the same label and model ID. The combined estimate for its 21 requests is **USD 0.2732**.

### 3. Check draft yield and approval flags

The following check counts requests once even if they yielded several drafts. It uses only strict acceptances and excludes diagnostic and exploratory drafts.

```sh
python3 - "$results" <<'PY'
from collections import Counter
import json
import sys
from pathlib import Path

root = Path(sys.argv[1])
runs = json.loads((root / 'combined-reproduced/runs.json').read_text())
yielding, drafts = Counter(), Counter()
blocked = 0
for run in runs:
    if run['outcome'] != 'ok':
        continue
    path = Path(run['run_dir']) / 'candidates.json'
    candidates = [d for d in json.loads(path.read_text()) if d['formable']]
    if candidates:
        yielding[run['product_id']] += 1
        drafts[run['product_id']] += len(candidates)
        blocked += sum(d['approval_blocked_by_qualifiers'] for d in candidates)
print('Requests with drafts', dict(yielding))
print('Draft instances', dict(drafts))
print('Drafts blocked by qualifiers', blocked)
PY
```

Expected results are 13 requests and 39 drafts for Meronem (`rpl-4282`), 14 requests and 14 drafts for Linezolid Eugia (`rpl-36542`), and 53 drafts blocked by qualifiers. The other five products yielded no strict drafts.

## Archive contents

| Directory | Models and purpose | Requests |
| --- | --- | ---: |
| `20261126T214201Z` | GLM Flash NVFP4 pilot, 10,000-token cap | 1 |
| `20261126T214339Z` | GLM Flash NVFP4 pilot, 32,768-token cap | 1 |
| `20261126T215153Z` | GLM Flash NVFP4, repeat 1 | 7 |
| `20261126T220650Z` | Other seven Modal models, repeat 1 | 49 |
| `20261126T223653Z` | All eight Modal models, repeats 2 and 3 | 112 |
| `20261128T103243Z` | GPT-5.4 mini, repeats 1 to 3 | 21 |
| `combined-nine-models` | Reference report and blinded review materials | 189 already counted above |

Each batch contains configuration files, source inputs and a report. Under `runs/<model>/<document>/run-N/`, each request has a provider response and summary. Successful responses also have validated findings and candidate records. File paths are relative to the repository root. The archive omits credentials and replaces the Modal workspace name with `<workspace>`.

The review sheet includes diagnostic candidates from rejected responses. Its row count therefore differs from the strict draft count. Give reviewers only `blind_review.csv` and keep `blind_review_key.json` separate.

The runner writes new results under ignored timestamp directories. The budget check counts archived and unpacked copies of a batch once. Avoid `--pack` during reproduction because it replaces the archive and removes unpacked directories.
