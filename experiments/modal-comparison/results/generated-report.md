# Modal model comparison

Generated from `combined-nine-models` inside `runs.tar.xz`.

| Model | Valid | Meronem checks | Findings | Banded | Formable | Formation rate | Issues | Human decisions | Latency s | In / out tokens | Cost $ |
|---|---|---|---|---|---|---|---|---|---|---|---|
| glm-5.3-flash-nvfp4 | 0.381 | – | 26 | 3 | 2 | 0.667 | 24 | 2 | 175.6 | 12168 / 23444 | 0.2732 |
| deepseek-v4.1-flash-1017 | 0.524 | 7/7, 7/7 | 44 | 9 | 6 | 0.667 | 38 | 2.12 | 42.7 | 12105 / 10409 | 0.2523 |
| glm-5.3-flash | 0.429 | 7/7 | 36 | 5 | 4 | 0.8 | 32 | 2.06 | 193.3 | 12168 / 24427 | 0.8460 |
| glm-5.3 | 0.143 | – | 8 | 1 | 1 | 1.0 | 7 | 2 | 118.2 | 12168 / 31682 | 3.0762 |
| inkling-2-small | 0.19 | 7/7, 7/7 | 21 | 6 | 6 | 1.0 | 15 | 2.33 | 18.6 | 14713 / 4390 | 0.1525 |
| kimi-k3.1-pro | 0.429 | 7/7 | 35 | 6 | 6 | 1.0 | 29 | 2.06 | 96.1 | 14056 / 18571 | 4.1551 |
| muse-spark-open | 0.524 | 7/7, 7/7, 7/7 | 35 | 12 | 12 | 1.0 | 23 | 2.25 | 6.0 | 10850 / 1924 | 0.2754 |
| qwen3.8-max | 0.476 | 7/7 | 31 | 6 | 6 | 1.0 | 25 | 2.07 | 27.7 | 11758 / 8169 | 1.2526 |
| gpt-5.4-mini | 0.571 | 7/7, 7/7, 7/7 | 31 | 12 | 10 | 0.833 | 21 | 2.23 | 6.8 | 11234 / 1764 | 0.2389 |

## Failures

- glm-5.3-flash-nvfp4: {'invalid_output': 4, 'truncated': 9, 'ok': 8}
- deepseek-v4.1-flash-1017: {'invalid_output': 10, 'ok': 11}
- glm-5.3-flash: {'truncated': 9, 'ok': 9, 'malformed_output': 1, 'invalid_output': 2}
- glm-5.3: {'truncated': 18, 'ok': 3}
- inkling-2-small: {'malformed_output': 13, 'ok': 4, 'invalid_output': 4}
- kimi-k3.1-pro: {'invalid_output': 11, 'ok': 9, 'truncated': 1}
- muse-spark-open: {'invalid_output': 9, 'ok': 11, 'malformed_output': 1}
- qwen3.8-max: {'invalid_output': 8, 'ok': 10, 'malformed_output': 3}
- gpt-5.4-mini: {'invalid_output': 9, 'ok': 12}

## Rejected answers, per-finding diagnostic

The outcome above is what the application decides. Here each finding of a complete but rejected answer is re-validated alone.

- glm-5.3-flash-nvfp4: 21/25 findings valid in 4 rejected answer(s); Meronem checks on valid findings 7/7, 7/7, 7/7; failures {'unsupported renal band': 3, 'missing or ambiguous source evidence': 1}
- deepseek-v4.1-flash-1017: 100/142 findings valid in 10 rejected answer(s); Meronem checks on valid findings 7/7; failures {'unsupported renal band': 33, 'unsupported source phrase': 3, 'invalid numeric bounds': 6}
- glm-5.3-flash: 14/19 findings valid in 3 rejected answer(s); Meronem checks on valid findings 7/7, 7/7; failures {'provider output is not a strict finding envelope': 3, 'unsupported renal band': 2}
- inkling-2-small: 40/176 findings valid in 17 rejected answer(s); Meronem checks on valid findings 7/7; failures {'provider output is not a strict finding envelope': 117, 'unsupported renal band': 7, 'invalid numeric bounds': 6, 'unsupported source phrase': 6}
- kimi-k3.1-pro: 145/186 findings valid in 11 rejected answer(s); Meronem checks on valid findings 7/7, 7/7; failures {'unsupported renal band': 29, 'invalid numeric bounds': 4, 'unsupported source phrase': 5, 'missing or ambiguous source evidence': 3}
- muse-spark-open: 14/59 findings valid in 10 rejected answer(s); Meronem checks on valid findings –; failures {'unsupported renal band': 43, 'unsupported source phrase': 2, 'answer is not a JSON object with a findings array': 1}
- qwen3.8-max: 74/124 findings valid in 11 rejected answer(s); Meronem checks on valid findings 6/7, 4/7; failures {'unsupported renal band': 45, 'unsupported numeric fact': 2, 'answer is not a JSON object with a findings array': 2, 'missing finding field': 2, 'unsupported source phrase': 1}
- gpt-5.4-mini: 21/74 findings valid in 9 rejected answer(s); Meronem checks on valid findings –; failures {'unsupported renal band': 28, 'invalid numeric bounds': 13, 'unsupported source phrase': 10, 'unsupported numeric fact': 2}

## Validator v2, offline re-score of the same answers

v1 is the application validator. v2 also accepts bands printed in words ("mniejszy niż 50", "20 do 49") and descending ranges ("50-31"). No new requests.

| Model | Valid v1 | Valid v2 | Banded v2 | Formable v2 | Meronem v2 | v2 outcomes |
|---|---|---|---|---|---|---|
| glm-5.3-flash-nvfp4 | 0.381 | 0.524 | 15 | 11 | 7/7, 7/7, 7/7 | {'ok': 11, 'truncated': 9, 'invalid_output': 1} |
| deepseek-v4.1-flash-1017 | 0.524 | 0.857 | 32 | 23 | 7/7, 7/7, 7/7 | {'ok': 18, 'invalid_output': 3} |
| glm-5.3-flash | 0.429 | 0.524 | 13 | 11 | 7/7, 7/7, 7/7 | {'truncated': 9, 'ok': 11, 'malformed_output': 1} |
| glm-5.3 | 0.143 | 0.143 | 1 | 1 | – | {'truncated': 18, 'ok': 3} |
| inkling-2-small | 0.19 | 0.238 | 7 | 6 | 7/7, 7/7 | {'malformed_output': 13, 'ok': 5, 'invalid_output': 3} |
| kimi-k3.1-pro | 0.429 | 0.762 | 33 | 32 | 7/7, 7/7, 7/7 | {'ok': 16, 'invalid_output': 4, 'truncated': 1} |
| muse-spark-open | 0.524 | 0.714 | 28 | 21 | 7/7, 7/7, 7/7 | {'ok': 15, 'invalid_output': 5, 'malformed_output': 1} |
| qwen3.8-max | 0.476 | 0.667 | 18 | 12 | 7/7 | {'ok': 14, 'invalid_output': 4, 'malformed_output': 3} |
| gpt-5.4-mini | 0.571 | 0.667 | 15 | 11 | 7/7, 7/7, 7/7 | {'ok': 14, 'invalid_output': 7} |

## Polish-language handling (all complete answers, valid or not)

Source-phrase values (dose text, units, metric) checked against the cited Polish block. Bands: symbols as printed vs Polish wording/descending ranges correctly converted vs reversed bounds copied.

| Model | Answers | Phrases exact | Wrong block cited | Translated | Diacritics lost | Inflection/reorder | Other | Bands as printed | Worded/descending understood | Reversed copied | Point value as range | Unsupported | Summaries pl/en |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| glm-5.3-flash-nvfp4 | 12 | 1.0 | 0 | 0 | 0 | 0 | 0 | 12 | 3 | 0 | 0 | 0 | 5/46 |
| deepseek-v4.1-flash-1017 | 21 | 0.974 | 6 | 0 | 0 | 5 | 0 | 24 | 33 | 8 | 0 | 0 | 6/180 |
| glm-5.3-flash | 12 | 1.0 | 0 | 0 | 0 | 0 | 0 | 12 | 2 | 0 | 0 | 0 | 4/51 |
| glm-5.3 | 3 | 1.0 | 0 | 0 | 0 | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 2/6 |
| inkling-2-small | 21 | 0.901 | 27 | 0 | 0 | 17 | 9 | 25 | 31 | 8 | 0 | 0 | 95/102 |
| kimi-k3.1-pro | 20 | 0.989 | 0 | 0 | 0 | 7 | 0 | 21 | 29 | 4 | 0 | 0 | 10/211 |
| muse-spark-open | 20 | 0.952 | 10 | 0 | 0 | 4 | 0 | 19 | 32 | 0 | 10 | 1 | 2/92 |
| qwen3.8-max | 19 | 0.985 | 0 | 0 | 0 | 7 | 0 | 20 | 35 | 0 | 10 | 0 | 2/153 |
| gpt-5.4-mini | 21 | 0.86 | 25 | 6 | 0 | 13 | 0 | 21 | 6 | 22 | 14 | 8 | 29/76 |

All documents are Polish; without an English control these show Polish-handling symptoms, not that Polish caused them.

## Outcome per document and repeat, v1

| Model | rpl-4282 | rpl-24542 | rpl-2112 | rpl-1036 | rpl-39270 | rpl-36542 | rpl-1905 |
|---|---|---|---|---|---|---|---|
| glm-5.3-flash-nvfp4 | ✗✗✗ | TTT | TTT | TTT | ✓✓✓ | ✓✓✓ | ✗✓✓ |
| deepseek-v4.1-flash-1017 | ✓✗✓ | ✗✗✗ | ✗✗✗ | ✗✗✗ | ✓✓✓ | ✓✓✓ | ✓✓✓ |
| glm-5.3-flash | ✓✗✗ | TTT | TTT | TTT | ✓✓✓ | M✓✓ | ✓✓✓ |
| glm-5.3 | TTT | TTT | TTT | TTT | ✓T✓ | ✓TT | TTT |
| inkling-2-small | ✗✓✓ | ✗MM | M✗M | MM✗ | MMM | MMM | ✓M✓ |
| kimi-k3.1-pro | ✗✗✓ | ✗✗T | ✗✗✗ | ✗✗✗ | ✓✓✓ | ✓✓✓ | ✓✓✗ |
| muse-spark-open | ✓✓✓ | ✗✗M | ✗✗✗ | ✗✗✗ | ✓✓✓ | ✓✓✓ | ✓✓✗ |
| qwen3.8-max | ✓MM | ✗✗✗ | ✗M✗ | ✗✗✗ | ✓✓✓ | ✓✓✓ | ✓✓✓ |
| gpt-5.4-mini | ✓✓✓ | ✗✗✗ | ✗✗✗ | ✗✗✗ | ✓✓✓ | ✓✓✓ | ✓✓✓ |

✓ valid · ✗ rejected by validator · M malformed JSON · T truncated at output cap · O timeout · E provider/HTTP error

## Outcome per document and repeat, v2

| Model | rpl-4282 | rpl-24542 | rpl-2112 | rpl-1036 | rpl-39270 | rpl-36542 | rpl-1905 |
|---|---|---|---|---|---|---|---|
| glm-5.3-flash-nvfp4 | ✓✓✓ | TTT | TTT | TTT | ✓✓✓ | ✓✓✓ | ✗✓✓ |
| deepseek-v4.1-flash-1017 | ✓✓✓ | ✗✗✗ | ✓✓✓ | ✓✓✓ | ✓✓✓ | ✓✓✓ | ✓✓✓ |
| glm-5.3-flash | ✓✓✓ | TTT | TTT | TTT | ✓✓✓ | M✓✓ | ✓✓✓ |
| glm-5.3 | TTT | TTT | TTT | TTT | ✓T✓ | ✓TT | TTT |
| inkling-2-small | ✗✓✓ | ✗MM | M✗M | MM✓ | MMM | MMM | ✓M✓ |
| kimi-k3.1-pro | ✓✓✓ | ✓✗T | ✓✗✗ | ✓✓✓ | ✓✓✓ | ✓✓✓ | ✓✓✗ |
| muse-spark-open | ✓✓✓ | ✗✗M | ✓✓✓ | ✓✗✗ | ✓✓✓ | ✓✓✓ | ✓✓✗ |
| qwen3.8-max | ✓MM | ✗✗✗ | ✓M✓ | ✓✓✗ | ✓✓✓ | ✓✓✓ | ✓✓✓ |
| gpt-5.4-mini | ✓✓✓ | ✗✗✗ | ✗✗✗ | ✓✓✗ | ✓✓✓ | ✓✓✓ | ✓✓✓ |

✓ valid · ✗ rejected by validator · M malformed JSON · T truncated at output cap · O timeout · E provider/HTTP error

## Band agreement, v1 (consistency, not correctness)

- **rpl-39270**: no valid answer contained a renal band; not comparable
- **rpl-36542**: majority bands ['..<30 mL/min']; mean pairwise Jaccard 1.0 over 28 pair(s); bands by model: glm-5.3-flash-nvfp4 ['..<30 mL/min']; deepseek-v4.1-flash-1017 ['..<30 mL/min']; glm-5.3-flash ['..<30 mL/min']; glm-5.3 ['..<30 mL/min']; kimi-k3.1-pro ['..<30 mL/min']; muse-spark-open ['..<30 mL/min']; qwen3.8-max ['..<30 mL/min']; gpt-5.4-mini ['..<30 mL/min']
- **rpl-1905**: no valid answer contained a renal band; not comparable
- **rpl-4282**: majority bands ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min']; mean pairwise Jaccard 1.0 over 21 pair(s); bands by model: deepseek-v4.1-flash-1017 ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min']; glm-5.3-flash ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min']; inkling-2-small ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min']; kimi-k3.1-pro ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min']; muse-spark-open ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min']; qwen3.8-max ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min']; gpt-5.4-mini ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min']

## Band agreement, v2

- **rpl-4282**: majority bands ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min']; mean pairwise Jaccard 0.893 over 28 pair(s); bands by model: glm-5.3-flash-nvfp4 ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min', '>50.. ml/min']; deepseek-v4.1-flash-1017 ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min']; glm-5.3-flash ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min']; inkling-2-small ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min']; kimi-k3.1-pro ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min', '>50.. ml/min']; muse-spark-open ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min']; qwen3.8-max ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min']; gpt-5.4-mini ['..<10 ml/min', '10..25 ml/min', '26..50 ml/min']
- **rpl-39270**: no valid answer contained a renal band; not comparable
- **rpl-36542**: majority bands ['..<30 mL/min']; mean pairwise Jaccard 1.0 over 28 pair(s); bands by model: glm-5.3-flash-nvfp4 ['..<30 mL/min']; deepseek-v4.1-flash-1017 ['..<30 mL/min']; glm-5.3-flash ['..<30 mL/min']; glm-5.3 ['..<30 mL/min']; kimi-k3.1-pro ['..<30 mL/min']; muse-spark-open ['..<30 mL/min']; qwen3.8-max ['..<30 mL/min']; gpt-5.4-mini ['..<30 mL/min']
- **rpl-1036**: majority bands ['..<50 ml/min']; mean pairwise Jaccard 0.833 over 15 pair(s); bands by model: deepseek-v4.1-flash-1017 ['..<50 ml/min']; inkling-2-small ['..<50 ml/min']; kimi-k3.1-pro ['..<50 ml/min']; muse-spark-open ['..<50 ml/min']; qwen3.8-max ['..<50 ml/min']; gpt-5.4-mini ['..<50 ml/min', '≥50.. ml/min']
- **rpl-1905**: no valid answer contained a renal band; not comparable
- **rpl-2112**: majority bands ['..<10 ml/min/1,73 m2', '..<20 ml/min', '10..29 ml/min/1,73 m2', '20..49 ml/min', '30..50 ml/min/1,73 m2']; mean pairwise Jaccard 1.0 over 6 pair(s); bands by model: deepseek-v4.1-flash-1017 ['..<10 ml/min/1,73 m2', '..<20 ml/min', '10..29 ml/min/1,73 m2', '20..49 ml/min', '30..50 ml/min/1,73 m2']; kimi-k3.1-pro ['..<10 ml/min/1,73 m2', '..<20 ml/min', '10..29 ml/min/1,73 m2', '20..49 ml/min', '30..50 ml/min/1,73 m2']; muse-spark-open ['..<10 ml/min/1,73 m2', '..<20 ml/min', '10..29 ml/min/1,73 m2', '20..49 ml/min', '30..50 ml/min/1,73 m2']; qwen3.8-max ['..<10 ml/min/1,73 m2', '..<20 ml/min', '10..29 ml/min/1,73 m2', '20..49 ml/min', '30..50 ml/min/1,73 m2']
- **rpl-24542**: majority bands ['..<5 (ml/min.)', '..≤15 (ml/min.)', '16..30 (ml/min.)', '31..50 (ml/min.)', '6..15 (ml/min.)']; mean pairwise Jaccard None over 0 pair(s); bands by model: kimi-k3.1-pro ['..<5 (ml/min.)', '..≤15 (ml/min.)', '16..30 (ml/min.)', '31..50 (ml/min.)', '6..15 (ml/min.)']

Blind review: `blind_review.csv` (696 drafts). Keep `blind_review_key.json` away from reviewers.

## Limitations

- Only Meronem has automatic source checks; other documents have no gold labels.
- Band agreement measures consistency between models, not correctness.
- Formation scores structural completeness of offline drafts, not clinical validity.
- Generation settings may differ per model; this compares configured pipelines.
- Small repeat counts cannot establish failure rates.
- Diagnostic findings come from answers the application rejects; they show partial quality, not usable output.
- Validator v2 is a comparison-only re-score; the application still uses v1.
