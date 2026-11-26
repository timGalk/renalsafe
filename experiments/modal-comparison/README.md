# Modal model comparison: rule extraction and formation

Compares models served on Modal shared endpoints on the same pipeline the
application uses: the production extraction prompt, evidence resolver and
validator, then an offline conversion of each finding into a PENDING rule draft.
No rule is written to the database or approved.

## Configure

1. Create a shared endpoint for each model in the Modal dashboard.
2. Copy `models.example.json` to `models.json` (ignored by Git) and add one entry
   per model. Use the endpoint URL from the dashboard's API example (hostname,
   `/v1`, or full `/v1/chat/completions`) and the exact served model ID.
   `settings` accepts only `max_tokens` (default 10000), `reasoning_effort`,
   `temperature` and `top_p`. Leave any of them out to use the provider default.
   Add `price_usd_per_mtok` (`input`, `cached_input`, `output`) from the model's
   library page. The runner needs it to bound and report spending.
3. Put the bearer token in the repository's ignored `.env` as `MODAL_API_KEY`, or keep the
   dashboard's `MODAL_PROXY_TOKEN_ID` and `MODAL_PROXY_TOKEN_SECRET`; the runner joins them.
   A model can name a different `MODAL_*` variable through `api_key_env`.

`documents.json` fixes the document set: Meronem (with the seven automatic source
checks) plus six corpus ChPLs, including linezolid as a likely no-adjustment case.
Colistin was left out because its pinned PDF begins with an XMP packet, which the
application's upload check rejects.

## Run

```sh
python3 experiments/modal-comparison/run.py --check
python3 experiments/modal-comparison/run.py --dry-run
python3 experiments/modal-comparison/run.py --only-documents rpl-4282
python3 experiments/modal-comparison/run.py --repeats 3 --budget 30
```

Each model × document × repeat is one paid request with no retries. Every plan
prints its worst case (output cap reached on every request) and the actual cost of
all saved runs so far. `--budget 30` refuses to start a run that could push the
total past $30; `--spent` prints the running total. Costs are computed from
reported token usage and the configured prices. Modal's billing dashboard is
authoritative, and `--check` requests are not counted. Every run
sends full input (no retrieval) with a 300-second deadline (`--timeout-seconds`).
Results go to `outputs/modal-comparison/<timestamp>/`. To rebuild a report
without new requests, use `--report <dir>`.

## What is measured

| Stage | Measure |
|---|---|
| Extraction | Outcome per request: `ok`, `timeout`, `http_error`, `truncated`, `provider_error` or `invalid_output` (failed evidence/schema validation) |
| Extraction | Meronem: seven printed-band, dose, interval, dependency and dialysis source checks |
| Formation | Per finding: banded vs non-banded, *formable* draft (valid interval, adjusted dose or interval, unique anchor quote), automatic issues |
| Formation | Human decisions still required (action, metric, unprinted bound inclusivity) and retained qualifiers that block approval |
| Agreement | Per document, pairwise Jaccard over printed renal bands and majority bands across models |
| Cost | Latency, input and output tokens |

`blind_review.csv` lists every draft with the model hidden and blank reviewer
columns. Give reviewers only that file. `blind_review_key.json` maps rows back
to models.

## Limits

Only Meronem has automatic checks. Agreement measures consistency, not
correctness, and formation scores structure, not clinical validity. Generation
settings can differ between models, so this compares configured pipelines rather
than ranking raw model capability. Treat a few repeats as indicative only.
