# Experiments

The hosted comparison tests how well models extract renal rules from Polish product documents. It creates draft candidates offline and leaves the application database unchanged.

| Experiment | Question | Models | Status | Results |
|---|---|---|---|---|
| [modal-comparison](modal-comparison/README.md) | Which hosted models extract usable renal rules from Polish ChPLs, and why do they fail? | 8 open-weight models on Modal + gpt-5.4-mini (production) | Run 26–28 Nov 2026; gold labels pending | [report](modal-comparison/report/REPORT.md), [methods](modal-comparison/report/METHODS.md), [data](modal-comparison/report/runs.csv), [all runs](modal-comparison/results/README.md) |

## Related work

- **Provider smoke tests** (`scripts/smoke-online-extraction.py`): single-document Meronem
  checks of the application's OpenAI and NVIDIA adapters (gpt-5.4-mini, Kimi K3.1 Pro,
  Mistral Large 4, Muse Glimmer, GLM 5.3 Flash), 10–17 Nov 2026. Their outputs stay in the
  ignored `outputs/` folder; findings are summarised in
  [the online extraction guide](../docs/online-extraction-guide.md).

The earlier Qwen and MedGemma [notebook experiments](https://github.com/timGalk/renalsafe/tree/c5fefba291cb424e51653fb5a0fc6c0a4cec5176/experiments) remain available in the repository history.

## Conventions

- One folder per experiment, holding its code, configuration, report and results.
- Secrets stay in the repository's ignored `.env`; configurations with private
  endpoints use an ignored `models.json` next to a committed `*.example.json`.
- Failed, truncated and rejected runs are results: they are kept and reported, never
  rerun over or deleted.
