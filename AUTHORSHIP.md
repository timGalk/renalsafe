# Authorship and LLM assistance

**Tsimur Halkin** developed [RenalSafe](README.md) as an engineering thesis project in Medical Informatics at Wrocław University of Science and Technology.

## Author’s contribution

I directed the design and implementation of RenalSafe, including how the decision engine handles uncertain inputs and when it requires manual review. My work also covered the synthetic assessment scenarios and interpretation of the model comparison. I take responsibility for the submitted software and the conclusions and limitations reported in the thesis.

## LLM-assisted development

I used large language models (LLMs) to write and revise code, test the software, investigate failures and prepare documentation.

| Tool | Models | Examples of assistance |
| --- | --- | --- |
| OpenAI Codex | Astra and Sol model families | Implementing the Go decision engine and API, building the React workspace, writing database migrations and automated tests, and documenting setup and recovery |
| Anthropic Claude Code | Claude Opus 5.5 | Building the hosted model comparison in Go and Python, debugging scoring logic, analysing saved responses and preparing the experimental reports |

## Models used by RenalSafe

The development tools above are separate from the models described in the [extraction guide](docs/online-extraction-guide.md) and [model comparison](experiments/modal-comparison/report/REPORT.md).

RenalSafe can ask a configured model to suggest rules from a product document. A saved suggestion starts as `PENDING` and requires pharmacist review. The decision engine runs without a language model and can apply only eligible, approved rules. The model comparison leaves the application’s rule database unchanged.

The [verification results](docs/release-evidence.md) cover software behaviour. Independent clinical validation remains open.
