# RenalSafe: comparison of LLMs for renal rule extraction from Polish ChPLs

Status report, 28 November 2026. Branch `experiment/modal-model-comparison`.
This file is self-contained so it can be handed to another assistant or a reviewer
without access to the repository. Next to it: `runs.csv` (one row per request) and
`METHODS.md` (the thesis Methods section). Section 10 describes the repository layout.

## 1. Summary

Nine models extracted renal dose-adjustment rules from 7 official Polish Summaries of Product
Characteristics (ChPL), 3 times each: 189 requests, 10.54 USD of a 30 USD budget. Eight open-weight
models ran on Modal shared endpoints (26 November 2026). The application's production model,
**gpt-5.4-mini**, ran through the unchanged production OpenAI adapter as a baseline (28 November 2026).

- **gpt-5.4-mini, the production model, had the highest validity: 12 of 21 (57%)**, passed
  Meronem 7/7 in all three repeats, answered in about 7 s and cost 0.24 USD for 21 requests.
  Its schema-enforced output never failed as malformed JSON and never truncated.
- **Under the application's own validator (v1), 77 of 189 answers (41%) were accepted.**
  Per model, the validity rate ranged from 14% (GLM 5.3) to 57% (gpt-5.4-mini).
- **Much of the rejection comes from the validator, not the models.** Polish ChPLs often print
  renal bands in words ("mniejszy niż 50 ml/min") or as descending ranges ("50-31"), which
  v1 cannot accept. An exploratory validator (v2) that accepts them raises acceptance to
  107 of 189 (57%); Kimi K3.1 Pro rises from 43% to 76%, DeepSeek from 52% to 86%,
  gpt-5.4-mini only from 57% to 67%, because it copies descending ranges in reversed order.
- **Accepted answers are consistent and, where checked, correct.** Every accepted Meronem
  answer from every model passed all 7 automatic source checks, and models with accepted
  answers extracted the same renal bands for each document (one Kimi answer added one extra Meronem row).
- **The GLM family fails by over-reasoning.** Reasoning consumed the whole 32,768-token output
  budget on 37 requests (GLM 5.3: 18 of 21). Their `reasoning_effort: none` setting did not stop it.
- **4-bit quantisation showed no measurable effect:** GLM 5.3 Flash NVFP4 and GLM 5.3 Flash
  behaved almost identically, at a third of the price.
- **Polish surface handling is mostly sound.** No model dropped diacritics, and worded Polish
  comparisons were understood by every model that answered. The only translations came from
  gpt-5.4-mini (6 unit values written as "hours" instead of the printed Polish unit).
- **Correctness beyond Meronem is not yet measured.** A blind gold-label template exists; labelling is pending.

## 2. Context

RenalSafe is an academic clinical decision support prototype (Go backend, React frontend,
PostgreSQL). It assesses renal function and checks drug dosing against **approved** rules. Rules
are prepared from official SmPC/ChPL documents; an optional LLM step suggests rules, which are
saved only as PENDING candidates for pharmacist review. The model never approves a rule. Only
synthetic patients are used.

The experiment asks four questions:

1. **Usability:** how often does each model return an answer the application accepts?
2. **Failure causes:** model behaviour (truncation, malformed output, unsupported values) or validator design?
3. **Rule quality:** how complete and consistent are the extracted rules and the pending candidates formed from them?
4. **Language:** do models not optimised for Polish show Polish-specific errors?

## 3. Setup

### Pipeline (unchanged production code; only endpoint, model and settings vary)

1. **Source:** pinned PDF → `pdftotext -layout` → text hash verified → sections 4.1, 4.2, 4.3,
   4.4 and 5.2 split into numbered evidence blocks (`e0001`, …) with product context. Full
   input, no retrieval, within a 120,000-byte limit.
2. **Prompt:** production system prompt + JSON schema in the system message; source blocks in the
   user message; OpenAI-compatible Chat Completions, no streaming, no provider-side schema enforcement.
   The prompt requires: values copied in the source language; one finding per renal band; operators
   only when printed; no unit conversion; no assumed estimation method; abstain if nothing renal.
3. **Output contract:** per finding, one band (`printed_range`, `upper_bound`, `lower_bound`,
   `bounded_interval`) with values/operators, plus metric, method, renal unit, adjusted dose and
   interval; every value cites the evidence block it is copied from; qualifiers (population,
   dialysis, baseline dose, monitoring) are evidence references only. The application, not the
   model, attaches quotations.
4. **Validation (v1, production):** strict JSON (unknown/missing fields rejected); every value
   must occur literally in its cited block; numbers single decimals; operators printed; band must
   match the printed pattern; lower ≤ upper. **One failing value rejects the whole answer.**
5. **Rule formation (offline):** each accepted finding becomes a PENDING rule draft, mirroring the
   review form: renal range, dose text, interval, anchor quotation (must occur once in its passage),
   and all qualifiers kept as "unmodelled conditions" that block approval. Metric (CrCl vs eGFR),
   action and unprinted boundary inclusivity remain human decisions. Nothing is written to the database.

### Documents (all Polish, from the official RPL register, pinned by SHA-256)

| ID | Product | Substance | Notes |
|---|---|---|---|
| rpl-4282 | Meronem 1 g, IV | meropenem | 3 printed ranges; dialysis statements; prompt development document with 7 automatic checks |
| rpl-24542 | Ceftazidime Kabi 1000 mg, IV | ceftazidime | descending ranges ("50-31"); tables for adults, children < 40 kg, continuous infusion, haemofiltration |
| rpl-2112 | Edicin 1 g, IV | vancomycin | worded bands ("w zakresie 20 do 49", "poniżej 20"); paediatric eGFR table |
| rpl-1036 | Biodacyna 250 mg/ml, IV | amikacin | worded bound ("mniejszy niż 50 ml/min") |
| rpl-39270 | Tramadol Krka 100 mg/ml, oral drops | tramadol | interval extension in severe impairment |
| rpl-36542 | Linezolid Eugia 2 mg/mL, IV | linezolid | likely no adjustment |
| rpl-1905 | DIGOXIN WZF 250 µg, tablets | digoxin | renal dosing mostly in prose |

Colistin was excluded: its PDF starts with an XMP packet before `%PDF-`, which the app's upload
check rejects (4 other corpus PDFs too). Inputs were about 10,000–15,000 prompt tokens.

### Models

Eight open-weight models ran on Modal "Model APIs" (shared per-token endpoints, region us-west).
The production model ran through the app's own OpenAI adapter; see the note under the table.

| Model | Served ID | Total / active params | Price in / cached / out (USD per 1M) | `reasoning_effort` sent |
|---|---|---|---|---|
| GLM 5.3 Flash NVFP4 | nvidia/GLM-5.3-Flash-NVFP4 | 320B / 18B (NVFP4) | 0.15 / 0.03 / 0.50 | none |
| GLM 5.3 Flash | zai-org/GLM-5.3-Flash | 320B / 18B | 0.45 / 0.09 / 1.50 | none |
| GLM 5.3 | zai-org/GLM-5.3 | 753B / 40B | 1.40 / 0.26 / 4.40 | not sent |
| DeepSeek V4.1 Flash 1017 | deepseek-ai/DeepSeek-V4.1-Flash-1017 | 552B / 8–16B (FP8, FP4 experts) | 0.25 / 0.005 / 1.00 | low |
| Inkling 2 Small | thinkingmachines/inkling-2-small | 594B / 17B | 0.30 / 0.03 / 1.00 | low |
| Muse Spark Open | meta-models/Muse-Spark-Open-816B-A42B | 816B / 42B | 1.25 / 0.15 / 4.25 | low |
| Qwen3.8-Max | Qwen/Qwen3.8-2.4T-A95B | 2.4T / 95B | 2.00 / 0.25 / 6.00 | low |
| Kimi K3.1 Pro | moonshotai/Kimi-K3.1-Pro | 2.8T / 104B | 2.00 / 0.20 / 10.00 | not sent |
| **gpt-5.4-mini** (production) | gpt-5.4-mini (served snapshot gpt-5.4-mini-2026-03-17) | not published | 0.75 / 0.075 / 4.50 | low |

**The gpt-5.4-mini arm differs by design:** it uses OpenAI's Responses API with a **strict,
provider-enforced JSON schema**, a **10,000-token output cap** (the production value) and
`store: false`, exactly as the app runs it. Prompt, documents, validator and scoring are identical.
Schema enforcement rules out malformed JSON, which the Modal models (prompt-only schema) could produce.

Policy: `low` where a model documents `reasoning_effort` (the app's production value); not sent
where undocumented; `none` for both GLM Flash variants to keep that pair identical. All models:
`max_tokens` 32,768 (production uses 10,000; raised after the pilot), `stream: false`,
temperature/top_p at provider defaults.

### Procedure

One request per model × document × repeat, no retries, 600 s deadline. Models ran in parallel,
each on its own endpoint; each model's requests ran sequentially. A response counted only with
HTTP 200, one choice, `finish_reason: stop`, no tool calls and the requested model ID. Costs were
computed from reported token usage × list price; a runner guard refused any run whose worst case
could exceed 30 USD.

The gpt-5.4-mini run (21 requests, sequential) was made on 28 November 2026 with the same harness.

**Pilot (excluded from the main results):** GLM 5.3 Flash NVFP4 on Meronem, twice.
At 10,000 tokens it was truncated after 65 s (9,337 of 10,000 output tokens were reasoning).
At 32,768 tokens it finished in 161 s (18,231 of 20,949 reasoning) but was rejected: 6 of its 7
findings were valid, and the 7th encoded "większym niż 50" ("greater than 50") as `>` 50, which v1 forbids.

## 4. Definitions

| Outcome | Meaning |
|---|---|
| ✓ valid | answer accepted by the validator |
| ✗ rejected | complete JSON answer, at least one value failed validation |
| M malformed | not the required JSON envelope (invalid JSON, missing or extra fields, wrongly typed references) |
| T truncated | stopped at the 32,768-token output cap, no usable answer |

- **Validator v2 (exploratory, defined after seeing results; the app still uses v1):** also accepts a
  worded comparison directly before the number (*mniejszy/niższy niż*, *poniżej* → `<`;
  *większy/wyższy niż*, *powyżej* → `>`; *co najmniej* → `≥`; a preceding *nie* turns it into the
  inclusive opposite, so "nie większy niż 50" is `≤` 50, never `>` 50), "A do B" ranges, and
  descending dash ranges when the model gives the lower value first. Same saved answers, re-scored offline.
- **Meronem source checks (7):** three distinct adult rows (26–50, 10–25, < 10 ml/min); relative doses
  not converted, with 12/12/24-hour intervals; baseline dose dependencies kept; no method assumed;
  printed boundaries not interpolated; dialysis timing kept; absence of a peritoneal-dialysis recommendation kept.
- **Per-finding diagnostic:** for a rejected or malformed complete answer, each finding is re-validated
  alone; reported as diagnostic only.
- **Formable draft:** banded finding whose draft has a valid interval, an adjusted dose or interval,
  and a unique anchor quotation. Formation rate = formable / banded.
- **Band agreement:** per document, Jaccard similarity between models' sets of printed bands (first valid answer each).

## 5. Results

### 5.1 Per model (21 requests each)

| Model | Valid v1 | Valid v2 | Outcomes v1 | Meronem checks (valid answers, v2) | Formable drafts v1 / v2 | Mean time | Mean out tokens (reasoning) | Cost |
|---|---|---|---|---|---|---|---|---|
| **gpt-5.4-mini** (production) | **57%** | 67% | 12 ✓, 9 ✗ | 7/7 ×3 | 10 / 11 | 7 s | 1,764 (524) | $0.24 |
| DeepSeek V4.1 Flash 1017 | 52% | **86%** | 11 ✓, 10 ✗ | 7/7 ×3 | 6 / 23 | 43 s | 10,409 (8,268) | $0.25 |
| Muse Spark Open | 52% | 71% | 11 ✓, 9 ✗, 1 M | 7/7 ×3 | 12 / 21 | **6 s** | 1,924 (679) | $0.28 |
| Qwen3.8-Max | 48% | 67% | 10 ✓, 8 ✗, 3 M | 7/7 ×1 | 6 / 12 | 28 s | 8,169 (6,011) | $1.25 |
| Kimi K3.1 Pro | 43% | 76% | 9 ✓, 11 ✗, 1 T | 7/7 ×3 | 6 / **32** | 96 s | 18,571 (14,209) | $4.16 |
| GLM 5.3 Flash | 43% | 52% | 9 ✓, 2 ✗, 1 M, 9 T | 7/7 ×3 | 4 / 11 | 193 s | 24,427 (23,133) | $0.85 |
| GLM 5.3 Flash NVFP4 | 38% | 52% | 8 ✓, 4 ✗, 9 T | 7/7 ×3 | 2 / 11 | 176 s | 23,444 (22,300) | $0.27 |
| Inkling 2 Small | 19% | 24% | 4 ✓, 4 ✗, 13 M | 7/7 ×2 | 6 / 6 | 19 s | 4,390 (1,040) | $0.15 |
| GLM 5.3 | 14% | 14% | 3 ✓, 18 T | none valid | 1 / 1 | 118 s | 31,682 (31,422) | $3.08 |

Mean prompt size was 10,850–14,713 tokens. Cost per valid v1 answer: gpt-5.4-mini $0.02, DeepSeek $0.02, Muse $0.03,
NVFP4 $0.03, Inkling $0.04, GLM Flash $0.09, Qwen $0.13, Kimi $0.46, GLM 5.3 $1.03.

### 5.2 Outcome per document and repeat (three symbols = repeats 1, 2, 3)

**v1 (application validator)**

| Model | Meronem | ceftazidime | vancomycin | amikacin | tramadol | linezolid | digoxin |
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

Under v2, gpt-5.4-mini becomes valid on amikacin in 2 of 3 repeats; vancomycin and ceftazidime stay
rejected (reversed descending bounds).

**Accepted answers per document (of 27, all nine models):**

| Document | v1 | v2 | What v1 trips on |
|---|---|---|---|
| Meronem | 13 | 21 | elderly row "większym niż 50" |
| ceftazidime | 0 | 1 | descending ranges; several tables; other strict checks |
| vancomycin | 0 | 9 | worded bands; reversed descending bounds |
| amikacin | 0 | 12 | worded bound |
| tramadol | 23 | 23 | (mostly GLM truncation / Inkling format) |
| linezolid | 21 | 21 | (same) |
| digoxin | 20 | 20 | (same) |

Overall (189 requests): v1 77 ✓, 57 ✗, 37 T, 18 M; v2 107 ✓, 27 ✗, 37 T, 18 M.

### 5.3 Why answers were rejected (per-finding diagnostic, v1)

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

"Unsupported renal band" is almost entirely worded or descending bands (section 5.2).

### 5.4 Agreement and stability (v2-valid answers)

Models agreed on the bands for every document where at least two had a valid answer:

| Document | Bands extracted by the models with valid answers |
|---|---|
| Meronem | < 10, 10–25, 26–50 ml/min (one Kimi answer also added the elderly "> 50" row) |
| amikacin | < 50 ml/min |
| vancomycin | 20–49 and < 20 ml/min (adults); < 10, 10–29, 30–50 ml/min/1.73 m² (paediatric eGFR table) |
| linezolid | < 30 mL/min |
| ceftazidime | only Kimi valid once: 31–50, 16–30, 6–15, < 5 and ≤ 15 (continuous infusion) |
| tramadol, digoxin | no banded findings (non-banded statements only) |

Within-model stability (identical bands across valid repeats): Muse 3/3 documents, Qwen 3/3,
NVFP4 2/2, DeepSeek 3/4, Kimi 2/3, GLM Flash 1/2.

### 5.5 Polish-language handling (128 complete answers, valid or not)

| Model | Exact phrases | Wrong block cited | Translated | Diacritics lost | Inflection / reorder | Worded or descending bands understood | Reversed bounds copied | Single value as range | Summaries pl / en |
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

"Wrong block cited" = the phrase is copied exactly but attributed to a different evidence block
(a citation error, not a language error). Inkling also had 9 other unsupported phrases.

Non-exact phrases are mostly dose phrases joined across table columns ("1 g do 3 g na 24 godziny"),
a table-layout effect. gpt-5.4-mini's 6 translations were all the interval unit ("hours"). Ten Qwen and ten Muse bands were single values (haemofiltration table, residual
clearance 0/5/10/15/20 ml/min) forced into ranges such as 5–5: the schema has no single-value kind.
Summaries in English are allowed by the prompt.

## 6. Tendencies per model

- **gpt-5.4-mini (production):** the most reliable under the app's validator (57%), fast (~7 s),
  terse (~1,800 output tokens, ~500 reasoning) and cheap; Meronem 7/7 in every repeat; stable bands.
  Thanks to schema enforcement and a short output it never truncated or produced malformed JSON. Its
  weaknesses are literal-mindedness on layout: it copies descending ranges in printed (reversed) order
  most often of all models (22 bands), forces single values into ranges, cites the wrong block more
  often (25), and is the only model that translated values (interval unit "hours").
- **Muse Spark Open:** terse and fast (6 s, ~1,900 output tokens, little reasoning); passed Meronem in all
  3 repeats; most stable bands; most formable drafts under v1. Never valid on ceftazidime; forces single
  values into ranges.
- **DeepSeek V4.1 Flash 1017:** best value (cheapest per valid answer) and highest v2 validity (86%); stable.
  Always fails ceftazidime; sometimes copies descending ranges in printed (reversed) order.
- **Kimi K3.1 Pro:** most thorough (most findings and formable drafts under v2); the only model ever valid on
  ceftazidime. Most v1 rejections are worded bands. 40% of total spend; varies more between repeats.
- **Qwen3.8-Max:** precise, stable bands, but drifts from the JSON schema (3 malformed answers) despite
  supporting enforced structured output, which this experiment did not use.
- **GLM 5.3 Flash and NVFP4:** truncate on the same three long antibiotic documents in every repeat
  (reasoning ~22,000–23,000 tokens); flawless Polish copying when they answer. Quantisation: no measurable difference.
- **GLM 5.3:** truncated 18 of 21; the larger model reasons longer and does worse under a fixed output budget.
- **Inkling 2 Small:** fast and cheap but undisciplined format (13 malformed: evidence references as bare
  strings) and frequent wrong-block citations; about half its summaries in Polish.

## 7. Scoring corrections made during the analysis (all applied by re-scoring saved answers)

1. The Meronem interval check required `godzin` on every row, but the source prints "co 24 **godziny**"
   on the third row; exact copying was failing. It now accepts `godziny` (and the stem `godzin`) on that row.
   All earlier "6/7" Meronem scores were this bug.
2. JSON envelope failures were first labelled "provider_error"; they are now "malformed_output" and get the diagnostic.
3. Band agreement reported Jaccard 1.0 when no model produced a band; now "not comparable".
4. Runs saved before prices were configured showed $0 cost; they now use the configured list prices.

## 8. Limitations

- Correctness is measured only on Meronem (the prompt's development document, not held out); elsewhere
  "valid" means correctly formatted and cited, and agreement is not correctness.
- 7 documents × 3 repeats: descriptive only, no significance tests or overall ranking.
- Validator v2 and correction 1 were made after seeing results; v1 remains the primary measure.
- Reasoning controls differ and cannot be disabled for GLM; results depend on configuration and the 32,768 cap.
- No schema enforcement for the Modal models, which penalises models such as Qwen that support it;
  gpt-5.4-mini ran with enforcement and a 10,000-token cap, as in production, so it is a baseline, not a like-for-like arm.
- No English control, so Polish effects cannot be separated from task difficulty.
- Convenience sample of documents; hosted models may change after the run dates (26 and 28 November 2026).

## 9. Status and next steps

Done: harness, 189 requests, repository restructured for review (results archived), v1/v2 scoring, diagnostics, language analysis, Methods section draft,
gold-label template, production-model baseline. Remaining budget: 19.46 USD.

1. **Gold labels (no API cost, highest value):** fill `gold/gold_regimens.csv` from the PDFs, blind to model
   output (ideally two annotators), then score regimen-level precision, recall, qualifier recall and
   abstention accuracy for all saved answers. Open choice: label every ceftazidime table or only the adult
   intermittent one.
2. **English control (a few dollars):** the same products' EMA English SmPCs on 3–4 models
   (e.g. DeepSeek, Muse, Kimi, Qwen) to test whether Polish costs anything.
3. **Schema-enforcement arm (optional):** rerun Qwen and Inkling with provider-side JSON schema to measure
   how much format discipline matters.
4. **Held-out documents (optional):** 5–10 new labelled ChPLs, one run each.
5. **Application decision (after the thesis numbers):** whether to adopt v2-style band parsing in the app;
   that needs a prompt change and new runs.

## 10. Repository layout

Repository: github.com/timGalk/renalsafe, branch `experiment/modal-model-comparison`,
not merged into `main`. On 28 November 2026 the branch history was rewritten once
(commit `bc7d06a`) so that the raw results are stored only in compressed form.

```
renalsafe/
├── README.md                          project overview; links to the experiments index
├── core/internal/extraction/          production extraction pipeline (Go)
│   ├── openai.go, nvidia.go, evidence.go, model.go, …     the code under test
│   └── experiment_*_test.go           the experiment's Go harness (see below)
├── data/sources/pl-2026-11-09/        pinned ChPL PDFs, extracted text and manifest
└── experiments/
    ├── README.md                      index of all experiments, status and results
    ├── modal-comparison/              THIS experiment
    │   ├── README.md                  layout and how to run
    │   ├── run.py, test_run.py        runner (requests, scoring, reports, budget) and offline tests
    │   ├── documents.json             the 7 documents and their declared product context
    │   ├── models.example.json        model configuration template (real one is private)
    │   ├── report/                    REPORT.md (this file), METHODS.md, runs.csv
    │   ├── results/
    │   │   ├── README.md              what is in the archive; how to reproduce
    │   │   ├── generated-report.md    harness-generated tables for all nine models
    │   │   └── runs.tar.xz            all 191 requests, unmodified (1.9 MB; 30 MB unpacked)
    │   └── gold/                      blind gold-label template, guide, format checker
    ├── model-comparison-v2/           earlier local Qwen/MedGemma notebook experiment
    └── model-comparison/              superseded first notebook harness
```

| Path | Contents |
|---|---|
| `report/REPORT.md`, `report/METHODS.md` | this report and the Methods section |
| `report/runs.csv` | one row per request (189), all metrics in this report |
| `results/generated-report.md` | outcome matrices, diagnostics, band agreement and language tables as generated |
| `results/runs.tar.xz` | per request: raw provider response (tokens redacted), summary with every score, validated findings and PENDING drafts; per run: configuration, source inputs, report; plus the blinded review sheet and its key |
| `gold/` | `gold_documents.csv` (pages to read per document), `gold_regimens.csv` (empty rows to fill from the PDFs) and the labelling guide |
| `core/internal/extraction/experiment_modal_test.go` | test-only Modal chat provider |
| `core/internal/extraction/experiment_comparison_test.go` | live comparison, outcome classification, rule-formation drafts, per-finding diagnostic, offline re-scoring |
| `core/internal/extraction/experiment_bands_v2_test.go` | exploratory validator v2 |
| `core/internal/extraction/experiment_language_test.go` | Polish-language analysis |

The Go harness sits in the production package because it must call the pipeline's
unexported functions, which Go allows only from the same directory. As `_test.go`
files it is never compiled into the application. The only production-code change is
that band and operator checks go through a named policy (`bandPolicy`) whose default
is the unchanged strict rule.

Private files stay out of Git: API tokens (`.env`) and the real `models.json` with the
Modal endpoints. Saved configurations show the endpoint host as `<workspace>`.

**Reproduce the scores offline** (no model is contacted):

```sh
tar -xJf experiments/modal-comparison/results/runs.tar.xz -C experiments/modal-comparison/results
python3 experiments/modal-comparison/run.py --report experiments/modal-comparison/results/20261128T103243Z
```

`runs.csv` columns: model, provider (modal or openai), served_model, document, active_substance, repeat, outcome_v1, outcome_v2,
error_v1, findings/banded/formable (v1 and v2), meronem_checks_v1/v2, diag_valid_findings,
diag_total_findings, elapsed_s, prompt/cached/completion/reasoning tokens, cost_usd,
reasoning_effort, max_tokens, schema_enforced, phrases_exact, phrases_non_exact, phrases_translated, bands_as_printed,
bands_worded_or_descending, bands_reversed, bands_point_value, summaries_pl, summaries_en.
Empty cells mean "not applicable" (for example, no complete answer).
