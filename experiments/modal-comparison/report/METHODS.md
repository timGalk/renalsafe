# Methods: LLM rule extraction from Polish ChPLs

Nov 28, 2026 · @Tim

## Aim and research questions

This study evaluated whether hosted open-weight large language models (LLMs) can extract renal dose-adjustment rules from Polish Summaries of Product Characteristics (ChPL) and turn them into reviewable rule candidates. Eight open-weight models served on Modal were compared on seven documents, three times each, in the same extraction pipeline the RenalSafe application uses. The application's production model, gpt-5.4-mini, was run the same way as a baseline.

The comparison addressed four research questions:

1. **Usability.** How often does each model return an answer the application accepts?
2. **Failure causes.** When an answer is rejected, is the cause model behaviour (truncation, malformed output, unsupported values) or the design of the application's validator?
3. **Rule quality.** How complete and consistent are the extracted rules and the pending rule candidates formed from them?
4. **Language.** Do models that are not specifically optimised for Polish show Polish-specific handling errors?

Cost and latency were recorded as secondary outcomes. The design is descriptive and repeated-measures: 9 models × 7 documents × 3 repeats, 189 requests in total. It compares configured pipelines, not raw model capability.

## System under evaluation

Every model ran through the unchanged production extraction pipeline of RenalSafe (Go, `core/internal/extraction`), followed by an offline rule-formation step. For the Modal models, only the endpoint, served model and generation settings varied. gpt-5.4-mini ran through the application's own OpenAI adapter, unchanged.

1. **Source preparation.** The pinned PDF was converted with Poppler `pdftotext -layout`, and the text hash was verified against the source manifest. Sections 4.1, 4.2, 4.3, 4.4 and 5.2 were retained and split into numbered evidence blocks, with the declared product context (product, route, form, indication) attached. The complete input was sent, without retrieval filtering, within the application's 120,000-byte input limit.
2. **Prompt.** The production system prompt and the output JSON schema were sent as the system message, and the source blocks as the user message, through an OpenAI-compatible Chat Completions request with streaming disabled. For gpt-5.4-mini, the production adapter sends the same prompt and source through the OpenAI Responses API, with the schema enforced by the provider (strict JSON schema). The prompt requires values to be copied in the source language, one finding per renal band, operators only where printed, no unit conversion, and an explicit abstention when no renal instruction exists.
3. **Output contract.** Each finding holds one renal band (printed range, upper bound, lower bound or bounded interval), metric, method, renal unit, adjusted dose and interval. Each value references the evidence block it is copied from. Qualifiers (population, dialysis, baseline dose, monitoring) are given as evidence references, never as model-written text. The application attaches the exact source quotation itself.
4. **Resolution and validation (validator v1).** The answer is decoded strictly, so unknown or missing fields are rejected. Every value must occur literally in its cited block (whitespace collapsed, decimal comma normalised). Numbers must be single decimals, operators must be printed, bands must match the printed pattern, and the lower bound must not exceed the upper. As in production, a single failing value rejects the whole answer.
5. **Rule formation (offline).** Each validated finding was converted into a PENDING rule draft, mirroring the application's review form and its candidate-saving logic. The draft takes its renal range from the band, its dose text and interval from the finding, and an anchor quotation that must occur exactly once in its passage. All unresolved conditions and qualifiers are retained as unmodelled conditions, which block approval. The renal metric (Cockcroft–Gault CrCl or CKD-EPI eGFR), the action, and the inclusivity of unprinted boundaries are left as human decisions. No rule was written to the database or approved.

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

Colistin (rpl-1541) was initially selected but excluded. Its PDF begins with an XMP metadata packet before the `%PDF-` header, which the application's upload check rejects; four other corpus PDFs share this property. The declared product contexts were taken from section 1 and section 4.1 of each document. Input size was roughly 10,000 to 15,000 prompt tokens per request.

## Models and deployment

Eight models were served as Modal "Model APIs": shared, per-token-billed endpoints exposing an OpenAI-compatible `/v1/chat/completions` interface. Each model had its own endpoint in the same Modal workspace (region us-west), authenticated with a workspace proxy token.

Of the 13 shared models listed in the Modal library on 26 November 2026, five were excluded as duplicates of included models: an EU-hosted copy, a superseded version, the predecessor of Kimi K3.1 Pro, and two vision variants. The set was chosen to support four planned contrasts:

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

The gpt-5.4-mini arm is a baseline, not a like-for-like arm. It ran through the unchanged production adapter: OpenAI Responses API, provider-enforced strict JSON schema, a 10,000-token output cap, `reasoning.effort: low`, `store: false` and truncation disabled. This measures the production model exactly as deployed. Schema enforcement rules out malformed output, and the lower cap makes truncation more likely; both are properties of the deployed configuration and are reported as such.

## Generation settings

All Modal models received the same prompt, schema, source input and output cap of 32,768 tokens; only reasoning controls differed. gpt-5.4-mini kept its production settings. The cap was raised from the application's production value of 10,000 after a pilot request was truncated, so that reasoning models could finish an answer.

| Setting | Modal models | gpt-5.4-mini (production) |
| --- | --- | --- |
| API | Chat Completions | Responses |
| Output cap | `max_tokens` 32,768 | `max_output_tokens` 10,000 |
| `stream` | false | not applicable |
| `temperature`, `top_p` | provider defaults (not sent) | provider defaults (not sent) |
| Output format | schema given in the prompt; no provider-side enforcement | schema given in the prompt and enforced (`json_schema`, strict) |
| Retrieval | disabled (full input) | disabled (full input) |
| Reasoning | `low` for DeepSeek, Inkling, Muse and Qwen; `none` for both GLM 5.3 Flash variants; not sent for GLM 5.3 and Kimi K3.1 Pro | `low` |
| Other | none | `store: false`, `truncation: disabled` |

The reasoning policy followed one rule: where a model documents `reasoning_effort`, use `low`, the value the application sends to its other providers. GLM 5.3 and Kimi K3.1 Pro document no control, so none was sent. Both GLM 5.3 Flash variants were given `none`, the value in the endpoint's example request, to keep that quantisation pair identical. These endpoints still produced reasoning tokens with `none`, as did a check on the NVFP4 endpoint with `chat_template_kwargs: {"enable_thinking": false}`, so reasoning could not be disabled for the GLM family.

For the Modal models, schema enforcement was deliberately not used, although some support it (for example Qwen3.8-Max). This kept their output contract identical and matched the production adapter for providers without structured output. gpt-5.4-mini keeps the enforcement its production adapter uses.

## Experimental procedure

The 168 Modal requests were made on 26 November 2026 and the 21 gpt-5.4-mini requests on 28 November 2026: one per model, document and repeat, with no automatic retries. A failed request was recorded as a result, not repeated.

1. **Pilot.** Two Meronem requests with GLM 5.3 Flash NVFP4, at output caps of 10,000 and 32,768 tokens, set the final cap. They are reported separately and excluded from the main analysis.
2. **Repeat 1.** GLM 5.3 Flash NVFP4 started first on all seven documents; the other seven models started while it was still running.
3. **Repeats 2 and 3.** All eight Modal models ran together.
4. **Production baseline.** gpt-5.4-mini ran all three repeats with the same harness, documents and scoring, after a connection check confirmed the served snapshot `gpt-5.4-mini-2026-03-17`.

Within each model, requests ran sequentially in document order. Models ran concurrently, each on its own endpoint, so no endpoint received parallel requests from the harness. Each request had a 600-second HTTP deadline. A response was accepted for validation only with HTTP 200, a single choice (for gpt-5.4-mini, one output text and response status completed), finish reason `stop`, no tool calls, and a returned model ID equal to the requested one.

Spending was capped at 30 USD. Before each run, the runner added the actual cost of all saved requests to a worst-case estimate (every request reaching the output cap, with 40,000 input tokens) and refused to start if the total exceeded the cap. Total spend for all 189 requests and the pilot was 10.54 USD, of which gpt-5.4-mini cost 0.24 USD, computed from reported token usage and the list prices above; Modal's billing is authoritative.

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
- **Rule formation.** For each finding: whether it has a renal band; whether its draft is formable (a valid interval, an adjusted dose or interval, and a unique anchor quotation); how many human decisions it still needs; and how many qualifiers it retains. The formation rate is formable drafts divided by banded findings.
- **Band agreement.** For each document, the set of printed bands in each model's first valid answer, compared pairwise with the Jaccard index, plus the bands produced by a majority of models. Within-model stability is whether a model's valid answers gave identical bands across repeats. Agreement measures consistency, not correctness.
- **Polish-language handling.** Every source-phrase value in every complete answer was classified against its cited block: exact, cited from the wrong block, translated into English, diacritics lost, inflection or word order changed, or other. Every band was classified as printed with a symbol or dash, correctly converted from words or a descending range, copied with reversed bounds, a single value forced into a range, or unsupported. Summary language was detected heuristically from Polish characters and common words.
- **Cost and latency.** Prompt, cached, completion and reasoning tokens as reported by the endpoint; cost from usage and list prices; wall-clock time per request.

One check was corrected before analysis. The Meronem interval check originally required the unit `godzin` on every row, but the source prints `co 24 godziny` on the third row. Exact copying was therefore failing, so on that row the check was changed to accept the printed `godziny` as well as the shared stem `godzin`, and all saved answers were re-scored.

## Validator v1 and exploratory v2

All primary results use validator v1, the application's production validator. A second, comparison-only validator (v2) was defined after the first results and is reported as exploratory.

The first round showed that v1 has no valid encoding for two common ways Polish ChPLs print renal bands. Bands written in words ("mniejszy niż 50 ml/min", "poniżej 20", "w zakresie 20 do 49") fail because v1 accepts operators only as printed symbols. Descending ranges ("50-31") fail whichever way they are encoded: ascending values do not match the printed pattern, and the printed order gives a lower bound above the upper. A model that understands such a band correctly therefore has its whole answer rejected.

Validator v2 differs from v1 in these respects only:

- A worded comparison directly before the number is accepted as its operator: *mniejszy/niższy niż* and *poniżej* as `<`; *większy/wyższy niż* and *powyżej* as `>`; *co najmniej* as `≥`; plus their English equivalents.
- A preceding *nie* ("not") turns a comparison into the inclusive opposite: "nie większy niż 50" is accepted as `≤` 50 and never as `>` 50.
- "A do B" ranges are accepted as printed ranges, and descending dash ranges are accepted when the model reports the lower value first.

The same saved responses were re-scored under v2 offline, with no new requests. In the application code, band and operator checks were routed through a named policy whose default is the unchanged strict rule, and the existing test suite confirmed production behaviour did not change. Because v2 was designed after the results were seen, v2 figures show how much of the rejection rate is attributable to the validator; they are not a pre-specified outcome.

## Reference labels

Correctness beyond Meronem is assessed against reference labels prepared from the original PDFs, blind to all model outputs. At the time of writing, the labelling protocol and template are fixed and labelling is pending.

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

All outcomes are reported, including truncated, malformed and rejected requests. Rejected answers contribute only to the per-finding diagnostic, never to validity. For human assessment of the drafts, a review sheet lists every candidate draft in shuffled order with the model identity hidden, its key held separately, and blank rating columns for evidence support, band and dose correctness, qualifier completeness, unsupported additions and usability as a pending candidate.

## Reproducibility and data handling

The input and raw output of every request are saved, so every score can be recomputed offline without contacting a model. Repeating a request may produce a different answer.

- **Code.** The harness is a Go live test in the extraction package plus a Python runner (`experiments/modal-comparison/run.py`), selecting either a Modal endpoint or, with `provider: openai`, the unchanged production OpenAI adapter, on the branch `experiment/modal-model-comparison` of the RenalSafe repository. Offline unit tests cover the endpoint contract, draft formation, the per-finding diagnostic, the v2 band rules, the language classifier and report building.
- **Configuration.** Each run directory stores the model list (endpoints, served IDs, settings, prices) and the document list with declared product contexts.
- **Per request:** the raw provider response, a summary (outcome, timings, token usage, settings, prompt and schema hash), the validated result, the candidate drafts, and the diagnostic and v2 scores.
- **Per document:** the exact source input sent, with the PDF hash.

Scoring changes were applied by re-scoring saved responses; raw responses were never modified. Access tokens were read from an untracked environment file and redacted from all saved artifacts. Only public product documents were sent, with no patient data. Because the models are hosted, weights and serving configuration may change after the experiment; served model IDs, dates and published specifications were therefore recorded.

## Threats to validity

The results describe how these configured pipelines behaved on seven Polish documents; they do not establish a general ranking of the models.

| Threat | Effect | Mitigation |
| --- | --- | --- |
| Correctness measured only on Meronem so far | "Valid" means correctly formatted and cited, not clinically correct | Blind reference labels for all seven documents; blinded human review sheet |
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
