# Extracting renal rules from Polish product documents

[Methods](report/METHODS.md) · [Results and interpretation](report/REPORT.md) · [Request data](report/runs.csv) · [Analyse saved responses](results/README.md)

## Research question

How often can a hosted language model extract information from a Polish Summary of Product Characteristics (ChPL) that RenalSafe can turn into a draft rule for pharmacist review?

## Study design

Nine model configurations processed the same seven documents three times each on 26 and 28 November 2026. The main analysis includes **189 requests**, including failures. Two preliminary requests set the output limit for the eight models hosted on Modal. The ninth configuration used RenalSafe’s OpenAI adapter with GPT-5.4 mini.

## Principal findings

| Stage | Requests | What the count means |
| --- | ---: | --- |
| Strict acceptance (v1) | 77 / 189 | The entire response passed the application’s format and evidence checks. |
| Draft yield under v1 | 27 / 189 | At least one finding in the accepted response contained the fields needed for a draft. |
| Exploratory acceptance (v2) | 107 / 189 | The same responses were checked again with additional support for ranges written in words or descending order. |

The 27 requests yielded **53 draft instances** across two products. All 53 retained conditions that blocked approval. No rules entered the database. The [report](report/REPORT.md) breaks down these counts by product and explains why acceptance alone cannot establish clinical accuracy.

## Methodology

The [methods](report/METHODS.md) describe document selection, model settings, output validation and the distinction between requests, findings and drafts. The strict check is primary. The exploratory check was developed after inspecting failures. Both use the same saved responses.

## Rebuild the report from saved responses

The models generated the answers online. The [archive instructions](results/README.md) show how to analyse those answers offline and compare the rebuilt report with the original. This step runs local Go and Python code and needs no model weights, API credentials, private configuration, GPU or database.

Run the offline Python tests from the repository root.

```sh
python3 -m unittest discover -s experiments/modal-comparison -p 'test_*.py'
```

## Generate new responses online

New requests incur provider charges and can produce different answers. Use Python 3, Go 1.25 or later and Poppler with `pdftotext`. Run commands from the repository root.

1. Copy [models.example.json](models.example.json) to the ignored `experiments/modal-comparison/models.json`. The example contains two models. The archive records the full study configuration with private endpoint names removed.
2. For each Modal model, supply the endpoint URL, exact served model ID, generation settings and `price_usd_per_mtok` rates for input, cached input and output. Supported settings are `max_tokens`, `reasoning_effort`, `temperature` and `top_p`. For the application baseline use `provider: openai` and the model settings in the archived baseline configuration.
3. Set `MODAL_API_KEY` or the pair `MODAL_PROXY_TOKEN_ID` and `MODAL_PROXY_TOKEN_SECRET` in the ignored root `.env`. A model can select a different `MODAL_*` key through `api_key_env`. The OpenAI baseline uses `OPENAI_API_KEY`.
4. Check the planned request count and estimated cost before starting a live run.

```sh
python3 experiments/modal-comparison/run.py --dry-run --repeats 3 --timeout-seconds 600
```

The runner defaults to **300 seconds** per request. The study used **600 seconds**, full document input without retrieval filtering, no automatic retries and a USD 30 budget. The following commands contact providers.

```sh
python3 experiments/modal-comparison/run.py --check
python3 experiments/modal-comparison/run.py --repeats 3 --timeout-seconds 600 --budget 30
```

The budget check includes saved runs and estimates new costs using 40,000 input tokens and the configured output cap per request. It excludes connection checks. Provider invoices determine actual charges. Use `--only-documents rpl-4282` to select a single document or `--spent` to inspect estimated costs from saved usage.

## Limitations

The sample contains seven products. Meronem was used to develop the prompt and has seven automatic regression checks. Independent reference labels are pending. The OpenAI baseline and Modal configurations differ in schema enforcement and output limits, so the results describe the tested configurations.

## Repository layout

| Path | Contents |
| --- | --- |
| [documents.json](documents.json) | Product identifiers and contexts for the seven input documents |
| [run.py](run.py) and [test_run.py](test_run.py) | Runner, cost accounting, reporting and offline tests |
| [Go extraction package](../../core/internal/extraction/) | The `experiment_*_test.go` files use the application’s internal resolver and validator. Go excludes these files from the application build. |
| [report/](report/) | Methods, interpretation and one CSV row per main request |
| [results/](results/) | Archived responses, generated tables and reproduction steps |
| [gold/](gold/README.md) | Blank templates and protocol for future independent annotation |
