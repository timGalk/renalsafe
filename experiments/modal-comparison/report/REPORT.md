# RenalSafe model comparison for renal rule extraction from Polish ChPLs

26 and 28 November 2026 · [Methods](METHODS.md) · [Request data](runs.csv) · [Generated tables](../results/generated-report.md) · [Rebuild the report from saved responses](../results/README.md)

## 1. Summary

Nine hosted model configurations processed seven Polish Summaries of Product Characteristics (ChPLs) three times each. Of **189 requests**, the RenalSafe validator accepted **77 (40.7%)**. Only **27 (14.3%)** yielded a draft with the fields needed for pharmacist review.

Those 27 requests produced **53 draft instances**. Meronem accounted for 39 and Linezolid Eugia for 14. **All 53 retained unresolved conditions that blocked approval.** The experiment wrote no rules to the database. Independent clinical reference labels were unavailable.

GPT-5.4 mini had the most strict acceptances (12 of 21) and the lowest estimated cost per strict acceptance (USD 0.0199). Muse Spark Open yielded drafts on the most requests (6 of 21). The two outcomes answer different questions. A response can pass the software checks while supplying no renal interval or dose information suitable for a draft.

## 2. Research questions

1. How often did the application accept a complete response?
2. Which products and model configurations yielded drafts, and what still required review?
3. Which failures arose during generation, and how did alternative range parsing affect acceptance?
4. How consistently did models extract the same ranges and copy Polish source phrases?

## 3. Study design

The experiment used the same seven pinned documents, extraction instructions and application validator for every model. The [methods](METHODS.md) list product identifiers, model IDs, prices and generation settings.

- **Online generation.** Eight models ran on Modal on 26 November. Each received the schema in the prompt and a 32,768-token output limit. The RenalSafe OpenAI adapter ran GPT-5.4 mini on 28 November with a provider-enforced schema and a 10,000-token limit. The comparison used a 600-second HTTP deadline per request and no automatic retries.
- **Offline analysis.** The archive stores the inputs, responses, strict outcomes and draft records. The local harness can rebuild the tables, run diagnostics and apply an exploratory validator to the saved answers. Generating new answers requires access to the hosted models.
- **Pilot.** Two earlier GLM 5.3 Flash NVFP4 requests on Meronem tested the output limit. The first reached 10,000 tokens. The second completed within 32,768 tokens but failed the strict range check. Both are excluded from the 189 main requests.

## 4. How to read the results

| Unit | Definition |
| --- | --- |
| Request | One model, one document and one repeat. Failures count in the denominator. |
| Strict acceptance (v1) | The whole response passed the application’s format, source evidence and range checks. One failing value rejects the response. |
| Exploratory acceptance (v2) | The same response passed a revised check that recognises additional worded comparisons and descending ranges. This check was developed after inspecting failures. |
| Finding | One extracted statement. A response may contain several findings, including statements without a renal band. |
| Formable draft | A banded finding with a valid numeric renal interval, dose text or a dosing interval, a nonempty quotation and a source passage ID. The harness flags a non-unique quotation for review separately from the `Formable` decision. |
| Request yielding a draft | A strictly accepted response with at least one formable draft. Each request counts once, regardless of the number of drafts. |

Draft counts include repeated instances across models and runs. A reviewer still needs to confirm the renal metric, action, any unstated boundary inclusivity and unresolved conditions.

## 5. Results

### 5.1 Outcomes by model

Each row covers 21 requests. The first four outcome columns sum to 21. The final two columns count requests and draft instances under v1.

| Model | Accepted v1 | Rejected | Malformed | Truncated | Accepted v2 | Requests yielding drafts | Draft instances |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| GPT-5.4 mini | 12 | 9 | 0 | 0 | 14 | 4 | 10 |
| DeepSeek V4.1 Flash 1017 | 11 | 10 | 0 | 0 | 18 | 2 | 6 |
| Muse Spark Open | 11 | 9 | 1 | 0 | 15 | 6 | 12 |
| Qwen3.8-Max | 10 | 8 | 3 | 0 | 14 | 4 | 6 |
| Kimi K3.1 Pro | 9 | 11 | 0 | 1 | 16 | 4 | 6 |
| GLM 5.3 Flash | 9 | 2 | 1 | 9 | 11 | 2 | 4 |
| GLM 5.3 Flash NVFP4 | 8 | 4 | 0 | 9 | 11 | 2 | 2 |
| Inkling 2 Small | 4 | 4 | 13 | 0 | 5 | 2 | 6 |
| GLM 5.3 | 3 | 0 | 0 | 18 | 3 | 1 | 1 |
| **Total** | **77** | **57** | **18** | **37** | **107** | **27** | **53** |

Of the 37 truncated responses, **36 came from GLM models and one from Kimi K3.1 Pro**. All reached the 32,768-token cap. Both GLM Flash variants truncated on the same nine requests by product and repeat. Their strict acceptance counts differed by one and their v2 counts were equal. This sample cannot establish whether quantisation affected performance.

### 5.2 Draft yield by product

Each product received 27 requests. The last three columns use strict acceptances only.

| Product | Accepted v1 | Accepted v2 | Banded findings | Requests yielding drafts | Draft instances |
| --- | ---: | ---: | ---: | ---: | ---: |
| Meronem | 13 | 21 | 39 | 13 | 39 |
| Linezolid Eugia | 21 | 21 | 21 | 14 | 14 |
| Tramadol Krka | 23 | 23 | 0 | 0 | 0 |
| Digoxin WZF | 20 | 20 | 0 | 0 | 0 |
| Biodacyna | 0 | 12 | 0 | 0 | 0 |
| Edicin | 0 | 9 | 0 | 0 | 0 |
| Ceftazidime Kabi | 0 | 1 | 0 | 0 | 0 |
| **Total** | **77** | **107** | **60** | **27** | **53** |

Of the 77 strict acceptances, 43 contained no renal band and seven contained a band without the dose or dosing interval needed for a draft. The remaining 27 produced 53 formable drafts. Across all strict acceptances, 53 of 60 banded findings (88.3%) met the draft criteria. Every formable draft had its approval block set. The absence of a draft does not establish that the source contained no relevant instruction.

All 13 strictly accepted Meronem responses passed all seven source checks. Meronem was used to develop the prompt, so these checks provide regression evidence only.

### 5.3 Strict outcomes by repeat

Each cell shows repeats 1, 2 and 3 in order. **✓** means accepted, **✗** rejected by validation, **M** malformed output and **T** truncated output.

| Model | Meronem | Ceftazidime Kabi | Edicin | Biodacyna | Tramadol Krka | Linezolid Eugia | Digoxin WZF |
|---|---|---|---|---|---|---|---|
| GLM 5.3 Flash NVFP4 | ✗✗✗ | TTT | TTT | TTT | ✓✓✓ | ✓✓✓ | ✗✓✓ |
| DeepSeek V4.1 Flash 1017 | ✓✗✓ | ✗✗✗ | ✗✗✗ | ✗✗✗ | ✓✓✓ | ✓✓✓ | ✓✓✓ |
| GLM 5.3 Flash | ✓✗✗ | TTT | TTT | TTT | ✓✓✓ | M✓✓ | ✓✓✓ |
| GLM 5.3 | TTT | TTT | TTT | TTT | ✓T✓ | ✓TT | TTT |
| Inkling 2 Small | ✗✓✓ | ✗MM | M✗M | MM✗ | MMM | MMM | ✓M✓ |
| Kimi K3.1 Pro | ✗✗✓ | ✗✗T | ✗✗✗ | ✗✗✗ | ✓✓✓ | ✓✓✓ | ✓✓✗ |
| Muse Spark Open | ✓✓✓ | ✗✗M | ✗✗✗ | ✗✗✗ | ✓✓✓ | ✓✓✓ | ✓✓✗ |
| Qwen3.8-Max | ✓MM | ✗✗✗ | ✗M✗ | ✗✗✗ | ✓✓✓ | ✓✓✓ | ✓✓✓ |
| **gpt-5.4-mini** | ✓✓✓ | ✗✗✗ | ✗✗✗ | ✗✗✗ | ✓✓✓ | ✓✓✓ | ✓✓✓ |

The exploratory check accepted 30 additional responses, including 12 for Biodacyna, nine for Edicin, eight for Meronem and one for Ceftazidime Kabi. The number of malformed and truncated responses stayed the same. The [generated tables](../results/generated-report.md) include the corresponding v2 matrix.

### 5.4 Findings in failed responses

The diagnostic tested findings individually where possible. A finding that passed in isolation contributed neither to strict acceptance nor to draft yield. GLM 5.3 had only accepted or truncated responses.

| Model | Valid findings inside rejected answers | Main failure reasons |
|---|---|---|
| Kimi K3.1 Pro | 145 / 186 | unsupported renal band 29, unsupported source phrase 5, invalid bounds 4 |
| DeepSeek V4.1 Flash 1017 | 100 / 142 | unsupported renal band 33, invalid bounds 6 |
| Qwen3.8-Max | 74 / 124 | unsupported renal band 45 |
| Muse Spark Open | 14 / 59 | unsupported renal band 43 |
| Inkling 2 Small | 40 / 176 | malformed envelope 117 (evidence references written as bare strings) |
| GLM 5.3 Flash NVFP4 | 21 / 25 | unsupported renal band 3 |
| GLM 5.3 Flash | 14 / 19 | malformed envelope 3 (extra top-level "notes" field) |
| gpt-5.4-mini | 21 / 74 | unsupported renal band 28, invalid (reversed) bounds 13, unsupported source phrase 10 |

The most frequent failure for several models was an unsupported renal band. For example, the strict check could reject a numeric interpretation of a comparison written in words. The exploratory check accepted additional forms while retaining the requirement that the lower bound must not exceed the upper bound.

### 5.5 Agreement on renal bands

For each product and validator, the harness compares the sets of bands in each model’s first accepted response. A mean pairwise Jaccard index of 1 indicates identical sets among comparable pairs. The figures below describe agreement on bands alone.

| Product | Mean v1 Jaccard (pairs) | Mean v2 Jaccard (pairs) | Observed variation under v2 |
| --- | ---: | ---: | --- |
| Meronem | 1.000 (21) | 0.893 (28) | GLM Flash NVFP4 and Kimi included an additional `>50` band. |
| Linezolid Eugia | 1.000 (28) | 1.000 (28) | All eight represented models returned the same band. |
| Biodacyna | — | 0.833 (15) | All six represented models returned `<50`. GPT-5.4 mini also returned `≥50`. |
| Edicin | — | 1.000 (6) | Four models returned the same five bands. |
| Ceftazidime Kabi | — | — | Only Kimi had an accepted response. |
| Tramadol Krka and Digoxin WZF | — | — | No accepted response contained a band. |

A dash indicates no comparable pair. Repeated answers from the same model could also differ. Under v2, the Meronem band sets varied across accepted repeats for DeepSeek, GLM Flash and Kimi. The Biodacyna sets varied for GPT-5.4 mini.

### 5.6 Polish source phrases

The language analysis covered **149 responses**. The parser excluded 37 truncated responses and three malformed answers it could not decode. It could read the other 15 malformed answers even though they failed the strict schema. The percentages refer to phrase values, and the remaining columns count individual observations.

| Model | Exact phrases | Wrong block cited | Translated | Diacritics lost | Inflection / reorder | Worded or descending bands matched | Reversed bounds copied | Single value as range | Summaries pl / en |
|---|---|---|---|---|---|---|---|---|---|
| GLM 5.3 Flash NVFP4 | 100% | 0 | 0 | 0 | 0 | 3 | 0 | 0 | 5 / 46 |
| GLM 5.3 Flash | 100% | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 4 / 51 |
| GLM 5.3 | 100% | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 2 / 6 |
| Kimi K3.1 Pro | 99% | 0 | 0 | 0 | 7 | 29 | 4 | 0 | 10 / 211 |
| Qwen3.8-Max | 99% | 0 | 0 | 0 | 7 | 35 | 0 | 10 | 2 / 153 |
| DeepSeek V4.1 Flash 1017 | 97% | 6 | 0 | 0 | 5 | 33 | 8 | 0 | 6 / 180 |
| Muse Spark Open | 95% | 10 | 0 | 0 | 4 | 32 | 0 | 10 | 2 / 92 |
| Inkling 2 Small | 90% | 27 | 0 | 0 | 17 | 31 | 8 | 0 | 95 / 102 |
| **gpt-5.4-mini** | 86% | 25 | **6** | 0 | 13 | 6 | **22** | 14 | 29 / 76 |

A wrong-block citation means the phrase appeared in a different evidence block. The classifier also recorded nine other unsupported phrases for Inkling. All six translations flagged for GPT-5.4 mini involved the interval unit “hours”. The classifier detected no loss of diacritics. Without an English control, the study cannot isolate the effect of source language.

## 6. Latency and estimated cost

Costs use the archived token counts and rates. Cost per acceptance divides the cost of **all 21 requests** for a configuration by the number accepted under v1. Mean input sizes ranged from 10,850 to 14,713 tokens by model. Individual requests ranged from 8,847 to 18,538 input tokens.

| Model | Mean time (s) | Mean output tokens | Mean reasoning tokens | Total (USD) | USD per v1 acceptance |
| --- | ---: | ---: | ---: | ---: | ---: |
| GPT-5.4 mini | 6.8 | 1,764 | 524 | 0.2389 | 0.0199 |
| DeepSeek V4.1 Flash 1017 | 42.7 | 10,409 | 8,268 | 0.2523 | 0.0229 |
| Muse Spark Open | 6.0 | 1,924 | 679 | 0.2754 | 0.0250 |
| Qwen3.8-Max | 27.7 | 8,169 | 6,011 | 1.2526 | 0.1253 |
| Kimi K3.1 Pro | 96.1 | 18,571 | 14,209 | 4.1551 | 0.4617 |
| GLM 5.3 Flash | 193.3 | 24,427 | 23,133 | 0.8460 | 0.0940 |
| GLM 5.3 Flash NVFP4 | 175.6 | 23,444 | 22,300 | 0.2732 | 0.0342 |
| Inkling 2 Small | 18.6 | 4,390 | 1,040 | 0.1525 | 0.0381 |
| GLM 5.3 | 118.2 | 31,682 | 31,422 | 3.0762 | 1.0254 |

The estimated cost was **USD 10.52 for the 189 main requests** and **USD 10.54 including both pilots**. Connection checks are excluded. The estimates use unrounded token costs before presentation. Provider invoices determine actual charges.

## 7. Scoring and reporting history

- The Meronem interval check was corrected to accept the printed Polish form *godziny* on the third row. Saved results were rescored.
- The diagnostic distinguishes malformed output from provider errors. Empty pairs of band sets are excluded from agreement averages.
- The first GLM Flash NVFP4 batch omitted token prices. The later batch supplies the rates for the same label and model ID. Rebuilding the report therefore requires no private pricing file.

## 8. Reproducibility

The [offline instructions](../results/README.md) rebuild the four main batches and compare the combined JSON report with the archived reference. The [request CSV](runs.csv) contains one row per main request. The [archive](../results/runs.tar.xz) also contains the two pilots, source inputs, provider responses, candidate records and blinded review materials. The review sheet includes diagnostic candidates from rejected responses, so its row count differs from the 53 strict drafts.

The [runner](../run.py) calls the [Go comparison harness](../../../core/internal/extraction/experiment_comparison_test.go). The [experiment guide](../README.md) describes how to configure a separate live run.

## 9. Limitations and Future Work

Seven products and three repeats per configuration provide descriptive evidence. The prompt was developed with GPT-5.4 mini and Meronem. Schema enforcement, output limits and reasoning controls differed across providers. These differences limit conclusions about model capability or quantisation. The exploratory validator was designed after inspecting failures.

Independent reference regimens are still needed to measure omissions, incorrect extractions and retained conditions. A future study could use the [blinded annotation protocol](../gold/README.md) on held-out documents and compare configurations under matched output limits and schema settings. A matched language comparison would help separate translation effects from table layout and task difficulty.
