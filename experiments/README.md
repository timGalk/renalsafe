# Experiments

Model experiments for RenalSafe's optional rule-extraction step. None of them changes
how the application decides doses: model suggestions only ever become PENDING
candidates for pharmacist review.

| Experiment | Question | Models | Status | Results |
|---|---|---|---|---|
| [modal-comparison](modal-comparison/README.md) | Which hosted models extract usable renal rules from Polish ChPLs, and why do they fail? | 8 open-weight models on Modal + gpt-5.4-mini (production) | Run 26–28 Nov 2026; gold labels pending | [report](modal-comparison/report/REPORT.md), [methods](modal-comparison/report/METHODS.md), [data](modal-comparison/report/runs.csv), [all runs](modal-comparison/results/README.md) |
| [model-comparison-v2](model-comparison-v2/README.md) | Paired local comparison with annotation, frozen protocol and blinded review | Qwen and MedGemma (Kaggle/Colab GPU) | Protocol, tests and ChPL pilot in the repository | none versioned |
| [model-comparison](model-comparison/README.md) | First local notebook harness | Qwen and MedGemma | Superseded by v2 | none versioned |

## Related, outside this folder

- **Provider smoke tests** (`scripts/smoke-online-extraction.py`): single-document Meronem
  checks of the application's OpenAI and NVIDIA adapters (gpt-5.4-mini, Kimi K3.1 Pro,
  Mistral Large 4, Muse Glimmer, GLM 5.3 Flash), 10–17 Nov 2026. Their outputs stay in the
  ignored `outputs/` folder; findings are summarised in
  [the online extraction guide](../docs/online-extraction-guide.md).
- **Single-model GLM 5.3 plan** on branch `codex/glm-5-3-experiment`: superseded by
  modal-comparison, which covers both GLM 5.3 variants.

## Conventions

- One folder per experiment, holding its code, configuration, report and results.
- Secrets stay in the repository's ignored `.env`; configurations with private
  endpoints use an ignored `models.json` next to a committed `*.example.json`.
- Failed, truncated and rejected runs are results: they are kept and reported, never
  rerun over or deleted.
