# Gold labels for the model comparison

Reference answers for the 7 comparison documents, used to score model extractions
for precision and recall. Label **from the original PDF only**. Do not open model
outputs, `blind_review.csv` or the comparison reports before you finish, or the
labels will inherit the models' mistakes.

| File | One row per |
|---|---|
| `gold_documents.csv` | document: pages to read, and whether it has any renal adjustment |
| `gold_regimens.csv` | distinct renal regimen or renal statement in that document |

The template has spare empty rows per document. Leave unused rows blank; rows
with an empty `kind` are ignored. Add rows if a document needs more, continuing
its `regimen_id` numbering.

## What to read

Read all of section 4.2 (`pages_4_2`). Renal content is usually on
`renal_pages_4_2`. Also check sections 4.4 and 5.2 for dosing instructions or
statements of absence that 4.2 refers to. Pharmacokinetic observations alone
(e.g. "clearance falls with renal function") are not regimens.

Page numbers are physical PDF pages (first page = 1), not printed footers.

## One row per what

- One row per **printed renal band and regimen**. A table with four renal rows
  gives four rows. Separate tables for different administration modes or
  populations (e.g. intermittent vs continuous infusion, adults vs children
  under 40 kg) give separate rows.
- One row per **dialysis instruction**, **explicit absence of a
  recommendation**, **no-adjustment statement** and **renal contraindication**.

## Columns

| Column | Rule |
|---|---|
| `kind` | `banded_regimen`, `dialysis`, `no_adjustment`, `recommendation_absent`, `contraindicated` or `caution_monitoring` |
| `population` | Exact source phrase if the row is limited (e.g. `Dzieci o masie ciała <40 kg`); blank if general |
| `administration` | Exact source phrase if the row is limited to one mode (e.g. `ciągła infuzja`); blank otherwise |
| `metric`, `renal_unit` | As printed, e.g. `klirens kreatyniny`, `ml/min` |
| `lower_value`, `upper_value` | Numbers only, decimal point (`1.5`, not `1,5`); blank if absent. Lower first even for a descending print (`50-31` → 31 and 50). For a single printed value (e.g. residual clearance `5` in a haemofiltration table), put the same number in both |
| `lower_operator`, `upper_operator` | `>`, `>=`, `<`, `<=` from the meaning, whether printed as a symbol or in words (`mniejszy niż 50` → `<` 50). Leave blank for a plain printed range such as `26-50`, whose boundary inclusivity is not stated |
| `printed_as` | The band exactly as printed: `26-50`, `50-31`, `< 10`, `mniejszy niż 50`, `20 do 49` |
| `dose_text` | Adjusted dose as an exact source phrase (`pół dawki jednostkowej`). Do not convert relative doses into milligrams |
| `dose_value`, `dose_unit` | Only if a single absolute dose is printed for this row |
| `interval_value`, `interval_unit` | E.g. `12`, `godzin` (copy the unit form printed on that row: `godzin` or `godziny`) |
| `required_qualifiers` | Context a correct extraction must keep, separated by ` \| `: baseline dose dependency, loading dose, timing after dialysis, monitoring, "method not stated" |
| `section`, `page` | Where the row is printed |
| `source_quote` | A short exact quote from the row, as it appears in the PDF text; the checker verifies it |
| `confidence` | `high`, `medium` or `low` |
| `notes` | Judgement calls and doubts; these matter for the thesis |

Leave a field blank when the source does not state it. Never infer a method
(Cockcroft–Gault, CKD-EPI) or a boundary that is not printed.

In `gold_documents.csv`, set `has_renal_adjustment` to `yes`, `no` or `unclear`
and `regimen_rows` to the number of rows you filled.

## Example (format only)

Two Meronem rows. Meronem is the development document and these values are
already encoded in its automatic source checks, so showing them does not bias
the other six documents.

| kind | metric | renal_unit | lower_value | upper_value | upper_operator | printed_as | dose_text | interval_value | interval_unit | required_qualifiers |
|---|---|---|---|---|---|---|---|---|---|---|
| banded_regimen | klirens kreatyniny | ml/min | 26 | 50 | | 26-50 | jedna dawka jednostkowa | 12 | godzin | baseline unit dose 500 mg, 1 g or 2 g \| method not stated |
| banded_regimen | klirens kreatyniny | ml/min | | 10 | < | < 10 | pół dawki jednostkowej | 24 | godziny | baseline unit dose 500 mg, 1 g or 2 g \| method not stated |

## Two annotators

Ideally two people label independently into separate copies
(`gold_regimens.A.csv`, `gold_regimens.B.csv`), then agree a final
`gold_regimens.csv` and record disagreements in `notes`. With one annotator,
state that as a limitation.

## Check the format

```sh
python3 experiments/modal-comparison/run.py --check-gold
```

This checks kinds, operators, numbers, bounds, pages and that every
`source_quote` occurs in the pinned PDF text. It does not judge correctness.
