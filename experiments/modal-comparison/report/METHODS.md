# Methods for evaluating renal rule extraction from Polish ChPLs

26 and 28 November 2026 · [Results](REPORT.md) · [Request data](runs.csv) · [Rebuild the analysis](../results/README.md)

## Aim and research questions

This study measured how often RenalSafe accepted a hosted model’s extraction from a Polish Summary of Product Characteristics (ChPL) and how often the response supplied a draft for pharmacist review. It also examined failure causes, agreement on renal bands, copying of Polish source phrases, latency and estimated cost.

Eight models ran on Modal and GPT-5.4 mini ran through RenalSafe’s OpenAI adapter. Each configuration processed seven documents three times, giving 189 main requests. Two preliminary requests tested the output limit. The models generated their answers online. All subsequent analyses used the saved responses and records.

## System under evaluation

Every model ran through the unchanged production extraction pipeline of RenalSafe (Go, `core/internal/extraction`), followed by an offline rule-formation step. For the Modal models, only the endpoint, served model and generation settings varied. gpt-5.4-mini ran through the application's own OpenAI adapter, unchanged.

1. **Source preparation.** The pinned PDF was converted with Poppler `pdftotext -layout`, and the text hash was verified against the source manifest. Sections 4.1, 4.2, 4.3, 4.4 and 5.2 were retained and split into numbered evidence blocks, with the declared product context (product, route, form, indication) attached. The complete input was sent, without retrieval filtering, within the application's 120,000-byte input limit.
2. **Prompt.** The production system prompt and the output JSON schema were sent as the system message, and the source blocks as the user message, through an OpenAI-compatible Chat Completions request with streaming disabled. For gpt-5.4-mini, the production adapter sends the same prompt and source through the OpenAI Responses API, with the schema enforced by the provider (strict JSON schema). The prompt requires values to be copied in the source language, one finding per renal band, operators only where printed, no unit conversion, and an explicit abstention when no renal instruction exists.
3. **Output contract.** Each finding holds one renal band (printed range, upper bound, lower bound or bounded interval), metric, method, renal unit, adjusted dose and interval. Each value references the evidence block it is copied from. Qualifiers (population, dialysis, baseline dose, monitoring) are given as evidence references, never as model-written text. The application attaches the exact source quotation itself.
4. **Resolution and validation (validator v1).** The answer is decoded strictly, so unknown or missing fields are rejected. Every value must occur literally in its cited block (whitespace collapsed, decimal comma normalised). Numbers must be single decimals, operators must be printed, bands must match the printed pattern, and the lower bound must not exceed the upper. As in production, a single failing value rejects the whole answer.
5. **Draft formation.** The harness created an offline candidate record for each validated finding. It used the first dose-text fact as the quotation anchor when available, otherwise the first cited fact. A banded finding passed the [`Formable` check](../../../core/internal/extraction/experiment_comparison_test.go) when its numeric bounds parsed and formed a valid renal interval, it supplied dose text or a dosing interval, and both its quotation and passage ID were nonempty. If the quotation did not occur exactly once in its passage, the harness recorded a separate review issue. Uniqueness was not a condition of `Formable`.
6. **Review requirements.** The harness retained unresolved conditions and qualifiers and set the approval block whenever any remained. Reviewers still need to decide the renal metric, action and inclusivity of unstated boundaries. The experiment neither wrote rules to the database nor approved them.

## Source documents

Seven official Polish ChPLs were drawn from a pinned corpus of 46 documents. The corpus was retrieved on 9 November 2026 from the Polish medicinal products register (RPL), and each PDF and its extracted text are fixed by SHA-256 hashes.

Documents were chosen for clinical relevance and for diversity in how renal bands are printed: dash ranges, descending ranges, comparisons written in words, and separate tables per population or administration mode. One document with little or no renal adjustment was included as a likely negative case.

| ID | Product | Active substance | Route, form | Renal content of note |
| --- | --- | --- | --- | --- |
| rpl-4282 | Meronem 1 g | meropenem | IV, powder | Table of three printed ranges; dialysis statements. Development document with automatic checks |
| rpl-24542 | Ceftazidime Kabi 1000 mg | ceftazidime | IV, powder | Descending ranges ("50-31"); tables for adults, children under 40 kg, continuous infusion and haemofiltration |
| rpl-2112 | Edicin 1 g | vancomycin | IV, powder | Worded bands ("w zakresie 20 do 49", "poniżej 20"); eGFR table for children |
| rpl-1036 | Biodacyna 250 mg/ml | amikacin | IV, solution | Worded bound ("mniejszy niż 50 ml/min"); dose calculation from clearance |
| rpl-39270 | Tramadol Krka 100 mg/ml | tramadol | Oral drops | Interval extension in severe impairment |
| rpl-36542 | Linezolid Eugia 2 mg/mL | linezolid | IV, solution | Likely no adjustment; caution below 30 ml/min |
| rpl-1905 | DIGOXIN WZF 250 µg | digoxin | Oral tablets | Renal dosing given mainly in prose |

Colistin (rpl-1541) was initially selected but excluded. Its PDF begins with an XMP metadata packet before the `%PDF-` header, which the application's upload check rejects; four other corpus PDFs share this property. The declared product contexts were taken from section 1 and section 4.1 of each document. Individual requests used 8,847 to 18,538 input tokens. Mean input size by model ranged from 10,850 to 14,713 tokens.

## Models and deployment

Eight models were served as Modal "Model APIs": shared, per-token-billed endpoints exposing an OpenAI-compatible `/v1/chat/completions` interface. Each model had its own endpoint in the same Modal workspace (region us-west), authenticated with a workspace proxy token.

Of the 13 shared models listed in the Modal library on 26 November 2026, five were excluded as duplicates of included models: an EU-hosted copy, a superseded version, the predecessor of Kimi K3.1 Pro, and two vision variants. The study included four comparisons among Modal models and an application baseline.

- **Quantisation:** GLM 5.3 Flash against its NVFP4 checkpoint.
- **Size within a family:** GLM 5.3 Flash against GLM 5.3.
- **Low-cost models across families:** GLM Flash, DeepSeek V4.1 Flash 1017 and Inkling 2 Small.
- **Frontier-scale models:** Kimi K3.1 Pro, Qwen3.8-Max and Muse Spark Open.
- **Production baseline:** gpt-5.4-mini, the model RenalSafe uses, in its deployed configuration.

| Model | Served model ID | Parameters, total / active per token | Precision (as published) | Price in / cached / out, USD per 1M tokens |
| --- | --- | --- | --- | --- |
| GLM 5.3 Flash NVFP4 | `nvidia/GLM-5.3-Flash-NVFP4` | 320B / 18B | NVFP4 weights, FP8 KV cache | 0.15 / 0.03 / 0.50 |
| GLM 5.3 Flash | `zai-org/GLM-5.3-Flash` | 320B / 18B | not stated | 0.45 / 0.09 / 1.50 |
| GLM 5.3 | `zai-org/GLM-5.3` | 753B / 40B | not stated | 1.40 / 0.26 / 4.40 |
| DeepSeek V4.1 Flash 1017 | `deepseek-ai/DeepSeek-V4.1-Flash-1017` | 552B / 8B (input), 16B (output) | FP8, FP4 experts | 0.25 / 0.005 / 1.00 |
| Inkling 2 Small | `thinkingmachines/inkling-2-small` | 594B / 17B | not stated | 0.30 / 0.03 / 1.00 |
| Muse Spark Open | `meta-models/Muse-Spark-Open-816B-A42B` | 816B / 42B | not stated | 1.25 / 0.15 / 4.25 |
| Qwen3.8-Max | `Qwen/Qwen3.8-2.4T-A95B` | 2.4T / 95B | not stated | 2.00 / 0.25 / 6.00 |
| Kimi K3.1 Pro | `moonshotai/Kimi-K3.1-Pro` | 2.8T / 104B | not stated | 2.00 / 0.20 / 10.00 |
| gpt-5.4-mini (OpenAI) | `gpt-5.4-mini`, served as `gpt-5.4-mini-2026-03-17` | not published | not published | 0.75 / 0.075 / 4.50 |

All eight Modal models are mixture-of-experts; OpenAI publishes no architecture details for gpt-5.4-mini. Specifications and prices are as published on each model's Modal library page on 26 November 2026, and on OpenAI's model page for gpt-5.4-mini on 28 November 2026. Before the experiment, one short request per endpoint confirmed that the returned model ID matched the configured one and that the endpoint accepted the configured settings.

GPT-5.4 mini served as the application baseline. Its adapter uses the OpenAI Responses API, a strict provider-enforced JSON schema, a 10,000-token output limit, low reasoning effort, `store: false` and disabled input truncation. Differences in output limits and schema enforcement restrict direct comparisons between providers.

## Generation settings

All Modal models received the same prompt, schema, source input and output cap of 32,768 tokens; only reasoning controls differed. gpt-5.4-mini kept its production settings. The cap was raised from the application's production value of 10,000 after a pilot request was truncated, so that reasoning models could finish an answer.

| Setting | Modal models | gpt-5.4-mini (production) |
| --- | --- | --- |
| API | Chat Completions | Responses |
| Output cap | `max_tokens` 32,768 | `max_output_tokens` 10,000 |
| `stream` | false | not applicable |
| `temperature`, `top_p` | provider defaults (not sent) | provider defaults (not sent) |
| Output format | schema given in the prompt; no provider-side enforcement | schema enforced through `text.format` (`json_schema`, strict) |
| Retrieval | disabled (full input) | disabled (full input) |
| Reasoning | `low` for DeepSeek, Inkling, Muse and Qwen; `none` for both GLM 5.3 Flash variants; not sent for GLM 5.3 and Kimi K3.1 Pro | `low` |
| Other | none | `store: false`, `truncation: disabled` |

The two GLM Flash endpoints received the same reasoning setting. Both returned reasoning tokens even with `reasoning_effort: none`. The Modal configurations relied on the schema in the prompt, so the results also reflect differences in providers’ handling of structured output.

## Experimental procedure

The 168 Modal requests were made on 26 November 2026 and the 21 gpt-5.4-mini requests on 28 November 2026: one per model, document and repeat, with no automatic retries. A failed request was recorded as a result, not repeated.

1. **Pilot.** Two Meronem requests with GLM 5.3 Flash NVFP4, at output caps of 10,000 and 32,768 tokens, set the final cap. They are reported separately and excluded from the main analysis.
2. **Repeat 1.** GLM 5.3 Flash NVFP4 started first on all seven documents; the other seven models started while it was still running.
3. **Repeats 2 and 3.** All eight Modal models ran together.
4. **Production baseline.** gpt-5.4-mini ran all three repeats with the same harness, documents and scoring, after a connection check confirmed the served snapshot `gpt-5.4-mini-2026-03-17`.

Requests ran sequentially within each model and concurrently across Modal endpoints. The study set a 600-second HTTP deadline per request using `--timeout-seconds 600`. The runner defaults to 300 seconds. Both providers required HTTP 200. Modal responses had to contain one choice, a stop finish reason, no tool calls and the requested model ID. The OpenAI adapter required a completed response with one assistant output text and allowed a dated snapshot of the requested model.

The runner checked the USD 30 budget against estimated prior spending and an upper estimate for each proposed batch using 40,000 input tokens and the configured output limit per request. Estimated costs were USD 10.52 for the 189 main requests and USD 10.54 including both pilots. Connection checks were excluded. These figures use reported token usage and the archived rates. Provider invoices determine actual charges.

## Outcome measures

The primary outcome was the validity rate: the share of a model's 21 requests whose answer the application's validator (v1) accepted. Every request received exactly one outcome.

| Outcome | Definition |
| --- | --- |
| Valid | complete answer accepted by the validator |
| Rejected | complete JSON answer in which at least one value failed validation |
| Malformed | answer that is not the required JSON envelope: invalid JSON, missing or extra fields, wrongly typed references |
| Truncated | generation stopped at the output cap (Responses status incomplete for gpt-5.4-mini; otherwise finish reason `length`) |
| Timeout / error | no answer within 600 s, connection failure or non-200 HTTP status |

Secondary measures:

- **Meronem source checks.** Seven automatic checks against the printed Meronem table: three distinct adult rows; relative doses kept unconverted with correct intervals; baseline dose dependencies preserved; no estimation method assumed; printed boundaries not interpolated; dialysis timing preserved; and the absence of a peritoneal-dialysis recommendation preserved. These are engineering regression checks, not independent clinical labels.
- **Per-finding diagnostic.** For complete answers that were rejected or malformed, each finding was re-validated on its own. The number of findings that would pass, and the failure reason for each one that would not, were recorded as a diagnostic only; the request outcome was unchanged.
- **Draft yield.** Each strictly accepted response with at least one formable draft counted once. The denominator was all 189 requests, or 21 for a single model. Draft instances counted each formable finding, including repeats. The formation rate divided formable drafts by banded findings in accepted responses. The harness recorded human decisions, retained qualifiers and approval blocks separately. Diagnostic candidates and v2 results were excluded from strict yield.
- **Band agreement.** For each document, the set of printed bands in each model's first valid answer, compared pairwise with the Jaccard index, plus the bands produced by a majority of models. Pairs with two empty sets were excluded. For documents with at least two accepted repeats and at least one band, stability concerned whether the band sets were identical across accepted repeats. Agreement measures consistency, not correctness.
- **Polish-language handling.** The analysis covered 149 responses with decodable findings, including 15 that failed the strict schema. It excluded 37 truncated responses and three malformed answers that could not be decoded. The classifier compared each source-phrase value with its cited block and assigned a category of exact, cited from the wrong block, translated into English, diacritics lost, inflection or word order changed, or other. Every band was classified as printed with a symbol or dash, correctly converted from words or a descending range, copied with reversed bounds, a single value forced into a range, or unsupported. Summary language was detected heuristically from Polish characters and common words.
- **Cost and latency.** The runner estimated cost from input and output tokens at archived rates, using the cached input rate where applicable. Reasoning tokens were reported separately as part of output usage. Cost per strict acceptance divided the cost of all requests for that model by its number of v1 acceptances. Latency was wall-clock time per request.

One check was corrected before analysis. The Meronem interval check originally required the unit `godzin` on every row, but the source prints `co 24 godziny` on the third row. Exact copying was therefore failing, so on that row the check was changed to accept the printed `godziny` as well as the shared stem `godzin`, and all saved answers were re-scored.

## Validator v1 and exploratory v2

All primary results use validator v1, the application's production validator. A second, comparison-only validator (v2) was defined after the first results and is reported as exploratory.

The first round showed that v1 has no valid encoding for two common ways Polish ChPLs print renal bands. Bands written in words ("mniejszy niż 50 ml/min", "poniżej 20", "w zakresie 20 do 49") fail because v1 accepts operators only as printed symbols. Descending ranges ("50-31") fail whichever way they are encoded: ascending values do not match the printed pattern, and the printed order gives a lower bound above the upper. A model that understands such a band correctly therefore has its whole answer rejected.

Validator v2 differs from v1 in these respects only:

- A worded comparison directly before the number is accepted as its operator: *mniejszy/niższy niż* and *poniżej* as `<`; *większy/wyższy niż* and *powyżej* as `>`; *co najmniej* as `≥`; plus their English equivalents.
- A preceding *nie* ("not") turns a comparison into the inclusive opposite: "nie większy niż 50" is accepted as `≤` 50 and never as `>` 50.
- "A do B" ranges are accepted as printed ranges, and descending dash ranges are accepted when the model reports the lower value first.

The same saved responses were re-scored under v2 offline, with no new requests. In the application code, band and operator checks were routed through a named policy whose default is the unchanged strict rule, and the existing test suite confirmed production behaviour did not change. The difference between v1 and v2 describes the effect of those parsing changes on the saved responses. The v2 results are exploratory.

## Reference labels

Independent reference labels were unavailable. The [annotation protocol and templates](../gold/README.md) describe planned work using the original PDFs, with annotators blinded to model outputs. The seven automatic Meronem checks are software regression tests.

Annotators record one row per renal regimen or renal statement in each document. Row kinds are banded regimen, dialysis instruction, no-adjustment statement, explicit absence of a recommendation, renal contraindication, and caution or monitoring. Separate tables for different populations or administration modes give separate rows. Each row holds:

- metric and unit as printed;
- lower and upper bound, with operators taken from the meaning, so "mniejszy niż 50" is labelled `<` 50, while a plain printed range keeps no operators;
- the band exactly as printed;
- adjusted dose as an exact source phrase, never converted from a relative dose;
- interval;
- the qualifiers a correct extraction must retain;
- section, physical page and a short exact source quotation;
- confidence and notes.

Ideally two annotators label independently and agree a final set, with disagreements recorded; a single annotator is reported as a limitation. A format checker verifies kinds, operators, numbers, bound order, page numbers, and that each quotation occurs in the pinned PDF text. It does not judge clinical correctness.

Planned measures are regimen-level precision and recall per model, qualifier recall, and abstention accuracy on documents without renal adjustment. A model finding will match a reference row when its bounds, operators and dose or interval agree; the full matching rule will be fixed before scoring.

## Analysis

The analysis is descriptive. With seven documents, no significance tests are performed and no overall ranking of models is claimed.

- **Per model:** validity rates under v1 and v2 over 21 requests, outcome counts by category, Meronem checks for valid answers, formation measures, language measures, mean latency, mean tokens and total cost.
- **Per document and repeat:** an outcome matrix (model × document, one symbol per repeat), which shows both document difficulty and run-to-run stability.
- **Across models:** band agreement and majority bands per document, under each validator.

All outcomes are reported, including truncated, malformed and rejected requests. Rejected responses count in the denominator and may contribute to diagnostics, language analysis and exploratory rescoring. They never contribute to strict draft yield. For human assessment of the drafts, a review sheet lists every candidate draft in shuffled order with the model identity hidden, its key held separately, and blank rating columns for evidence support, band and dose correctness, qualifier completeness, unsupported additions and usability as a pending candidate.

## Reproducibility and data handling

The [offline procedure](../results/README.md) verifies the analysis of fixed responses. It uses stored strict outcomes and candidate records, revisits output classifications and Meronem checks, reruns the per-finding diagnostics and computes v2 and language scores. The Python runner then combines the four main batches for comparison with the archived reference report. A separate [live run](../README.md) sends new requests to providers and may produce different answers.

Each batch records document contexts, input data, model identifiers and settings. Per-request records include the provider response, outcome, timings, usage and applicable findings and drafts. The first GLM Flash NVFP4 batch lacks rates. The runner recovers them from a later batch with the same label and model ID. The archive excludes credentials and masks the private Modal workspace. The study sent public product information and no patient data.

## Threats to validity

The results describe how these configured pipelines behaved on seven Polish documents; they do not establish a general ranking of the models.

| Threat | Effect | Mitigation |
| --- | --- | --- |
| No independent reference labels | Acceptance measures software checks only | Seven Meronem regression checks and a protocol for future blinded review |
| Small sample: 7 documents, 3 repeats | Rates are imprecise; documents differ greatly in difficulty | Descriptive reporting only; per-document outcome matrix |
| Meronem was the prompt's development document | Its results are not held out | Reported as development data; other documents unseen during prompt design |
| Validator v2 and the Meronem unit fix were made after seeing results | Risk of tuning the scoring to the data | v1 remains primary; both changes documented, with raw responses unchanged |
| Reasoning controls differ and cannot always be disabled | Results depend on configuration, notably for the GLM family under a 32,768-token cap | Single stated policy; settings recorded per request |
| No schema enforcement for the Modal models | Penalises models that support enforced output, such as Qwen3.8-Max | Same output contract for every Modal model, matching the production adapter |
| gpt-5.4-mini ran in its production configuration | Schema enforcement and a 10,000-token cap differ from the Modal arm, so it is not a like-for-like comparison | Reported as a baseline of the deployed system; differences stated per setting |
| The prompt was developed with gpt-5.4-mini | The production model may be favoured by the prompt's wording | Stated as a limitation; Meronem results treated as development data |
| No English control | Polish-specific effects cannot be separated from task difficulty | Language-handling measures reported as symptoms only |
| Convenience selection of documents | Not representative of all ChPLs; five corpus PDFs were unusable | Selection criteria and exclusions stated |
| Hosted models may change | Later reruns may differ | Served model IDs and snapshots, dates and published specifications recorded |
| Single annotator, if two are not available | Reference labels may contain errors | Notes on judgement calls; format checker; second annotator preferred |
