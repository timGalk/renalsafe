<h1 align="center">RenalSafe</h1>

<p align="center">
  <strong>Renal dose assessment with traceable evidence and pharmacist review</strong>
</p>

<p align="center">
  <a href="https://github.com/timGalk/renalsafe/actions/workflows/core.yml"><img src="https://github.com/timGalk/renalsafe/actions/workflows/core.yml/badge.svg?branch=main" alt="Core CI"></a>
  <a href="core/"><img src="https://img.shields.io/badge/Go-1.25-007D9C?logo=go&amp;logoColor=white" alt="Go 1.25"></a>
  <a href="web/"><img src="https://img.shields.io/badge/React-TypeScript-3178C6?logo=react&amp;logoColor=white" alt="React and TypeScript"></a>
  <a href="docs/architecture.md#database"><img src="https://img.shields.io/badge/PostgreSQL-18%20%2B%20pgvector-4169E1?logo=postgresql&amp;logoColor=white" alt="PostgreSQL 18 and pgvector"></a>
  <a href="compose.yaml"><img src="https://img.shields.io/badge/Docker-Compose-1D63ED?logo=docker&amp;logoColor=white" alt="Docker Compose"></a>
</p>

<p align="center">
  <a href="#installation">Quick start</a> ·
  <a href="#first-sign-in">First sign-in</a> ·
  <a href="#architecture">Architecture</a> ·
  <a href="#experiments">Experiments</a> ·
  <a href="docs/README.md">Documentation</a> ·
  <a href="AUTHORSHIP.md">Authorship</a>
</p>

RenalSafe is a local clinical decision support prototype for studying how kidney function and product-specific prescribing rules affect a medication assessment. It calculates creatinine clearance (Cockcroft–Gault) and eGFR (CKD-EPI 2021), checks for an applicable approved rule and shows the evidence behind the result.

> [!IMPORTANT]
> **Use synthetic patients only.** RenalSafe has no clinically approved dosing rules and has not undergone clinical validation. When no approved rule applies, the engine returns **Manual review required** and withholds an automated dose.

## Installation

Install **Git**, **Python 3** and **Docker with Compose**. Start Docker, then run the following commands in a terminal.

```sh
git clone https://github.com/timGalk/renalsafe.git
cd renalsafe
python3 scripts/bootstrap-local.py
docker compose up -d --build
```

Bootstrap creates private credentials in `.env` and `.local/` once per checkout. If you already have these files, skip bootstrap. Docker builds the frontend and backend, installs Poppler and starts PostgreSQL. The application applies migrations at startup.

**Try it without an account or API key.** Open the [fictional prescription demo](http://127.0.0.1:8080/demo.html), select **Try the fictional prescription check without signing in**, then **Check prescription**. Under **Edit patient and prescription**, change the creatinine value and repeat the check. This demo uses fictional rules and saves no patient records.

## First sign-in

For the full [workspace](http://127.0.0.1:8080), choose a local demonstration or create a staff account.

### Local demonstration

On an isolated machine, enable quick sign-in for the three staff roles. Anyone who can reach the application can use these roles, including administrator access.

```sh
RENALSAFE_DEMO_LOGIN=true docker compose up -d --build
```

1. Open [Sign in](http://127.0.0.1:8080/login) and select **Demo as physician**.
2. Load the synthetic example if the form is empty. Select **Calculate and save assessment**.
3. Open **Medicines and sources** in the saved result and inspect the cited passage. On a fresh installation the candidate rule is pending, so the expected result is **Manual review required**.

To disable quick sign-in, run `RENALSAFE_DEMO_LOGIN=false docker compose up -d`. This revokes demo sessions and retains saved synthetic records. See the [walkthrough](docs/demo-guide.md) for pharmacist review and the two-drug example.

### Staff accounts

Create the first administrator while the application is running.

```sh
python3 scripts/setup-accounts.py workspace-admin --role admin \
  --output .local/workspace-admin-activation.json
```

Open the output file privately. Enter its username and one-time secret on the [activation page](http://127.0.0.1:8080/activate) and choose a password of at least 15 characters. The secret expires after 30 minutes. Sign in and open **Staff accounts** to create physician and pharmacist accounts. See [account recovery](docs/accounts.md) if activation expires.

## Architecture

The React workspace and Go API share one origin. PostgreSQL stores versioned source documents, rules, synthetic cases and assessment history. Each saved assessment retains the inputs and knowledge snapshot needed for replay.

```mermaid
flowchart TD
    Source["Polish product document (ChPL)"] -->|Manual entry| Candidate["Pending rule with source quotation"]
    Source -. Optional LLM extraction .-> Draft["Suggested rule"]
    Draft -->|Save for review| Candidate
    Candidate --> Review{"Pharmacist approval"}
    Review -->|Approved| Rules["Approved rules"]
    Patient["Synthetic case and laboratory results"] --> Engine["Go decision engine"]
    Rules --> Engine
    Engine -->|Eligible match| Match["Rule matched with citation"]
    Engine -->|No eligible match| Manual["Manual review required"]
```

### Optional LLM extraction

A pharmacist can prepare a rule manually or use **Documents → Extract rule suggestions**. To enable suggestions, add provider settings from [.env.example](.env.example) to the generated `.env`, then run `docker compose up -d --build`.

The [extraction guide](docs/online-extraction-guide.md) covers OpenAI and NVIDIA configuration. The provider receives selected public product text and product context. Patient records stay local. The model cannot approve a rule or change a saved assessment.

## Experiments

The [hosted model comparison](experiments/modal-comparison/README.md) tested nine models on seven Polish Summaries of Product Characteristics (ChPL), with three requests per model and document. Both validators scored the same **189 responses**.

| Validator | Responses accepted | Acceptance rate |
| --- | ---: | ---: |
| Application validator (v1) | 77 / 189 | 40.7% |
| Experimental validator (v2) | 107 / 189 | 56.6% |

The experimental validator also recognises ranges written in words and descending order. Of the 77 strict acceptances, 27 yielded at least one draft. All 53 draft instances came from Meronem or Linezolid Eugia and retained conditions that blocked approval. Clinical accuracy remains unverified.

[Methods](experiments/modal-comparison/report/METHODS.md) · [Full report](experiments/modal-comparison/report/REPORT.md) · [Request data (CSV)](experiments/modal-comparison/report/runs.csv) · [Rebuild the report from saved responses](experiments/modal-comparison/results/README.md) · [All experiments](experiments/README.md)

## Developer resources

| Task | Resources |
| --- | --- |
| Explore the code | [Architecture and repository layout](docs/architecture.md) · [Go backend](core/) · [React frontend](web/) · [OpenAPI contract](api/openapi.json) |
| Build and test | [Development guide](docs/development.md) · [Scripts](scripts/README.md) · [CI workflow](.github/workflows/core.yml) |
| Inspect the evidence | [Calculator references](docs/calculator-sources.md) · [Source documents](docs/polish-chpl-acquisition.md) · [Synthetic cases](docs/user-cases-and-logic-review.md) |
| Review limitations | [Software verification](docs/release-evidence.md) · [Clinical review](docs/clinical-review.md) |
| Maintain a local installation | [Staff accounts](docs/accounts.md) · [Backup and recovery](docs/release-recovery.md) |

<details>
<summary>Common Docker Compose commands</summary>

| Task | Command |
| --- | --- |
| Check services | `docker compose ps` |
| Read recent application logs | `docker compose logs --tail=100 core` |
| Stop or resume services | `docker compose stop` or `docker compose start` |
| Rebuild after code changes | `docker compose up -d --build` |

The database volume persists across restarts. Keep `.env` and `.local/` private and back up the database before upgrading.

</details>

## Authorship

**Tsimur Halkin** developed RenalSafe as an engineering thesis project at Wrocław University of Science and Technology. [Authorship and LLM assistance](AUTHORSHIP.md) describes the author’s contribution and the use of OpenAI Codex (Astra and Sol) and Anthropic Claude Code (Claude Opus 5.5).
