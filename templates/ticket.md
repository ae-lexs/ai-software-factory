# <Title: the outcome, in one line>

<!--
Ticket template v0.2. The spec stage fills it; review grades it in step zero.
Every section is present for every change. A section that does not apply says
"None" and gives the reason. Every claim cites a link or an evidence record.
Public repos: redact project numbers, billing IDs, IPs, tokens and personal data.
-->

**Work item:** `docs/work/<id>/manifest.md` · **PR:** <link or "none yet"> · **Stage:** spec

## Problem

<!-- What is wrong or missing today, for whom, and how we know. Observed, not intended. -->

## Context

<!--
Links: ADRs (with section), execution-plan items, feature documents, code at a
commit (path:line@sha), prior PRs.
Evidence: one row per data access. Raw output lives in the linked evidence record.
-->

| Claim | Source |
|---|---|
| | |

**Evidence records**

| Question | Exact query | Output (redacted) | Meaning |
|---|---|---|---|
| | | | |

## Proposed solution

<!-- The change, at the level a reviewer can check against the diff. -->

## Decision

<!--
Ownership rule (v0.1): Alexis owns essential design decisions.
- An agent may present options, evidence and trade-offs, and may flag a missing decision.
- An agent may never choose an option or write "we decided".
- A decision already in an ADR or the execution plan: cite it; the gate passes without asking.
- A new design concern: mark it needs-human-approval (and add the label); the gate
  stays blocked until Alexis answers in this section.
-->

| Concern | Recorded in | Status |
|---|---|---|
| | ADR-NNN §x / plan item | cited |
| | none | needs-human-approval |

## Test plan

<!-- The tests that prove the behaviour: unit, integration, live gate. Name each one. -->

| Test | Kind | Proves |
|---|---|---|
| | | |

## Measurement plan

<!--
Each item is a runnable query. The baseline comes from the context stage.
Environment: test env or production (in a single-environment project, say which).
-->

| # | Query | Baseline | Expected value | Observation window | Environment |
|---|---|---|---|---|---|
| 1 | | | | | |

## Definition of done

<!--
Each item is tagged pre-merge, test env or production, and names the artifact
whose state changes when the item is met (a file, a check, a log, a dashboard).
Row D (Documents) is always present. Review checks every document it names.
-->

| # | Item | When | Artifact whose state changes |
|---|---|---|---|
| 1 | | pre-merge | |
| 2 | | test env | |
| 3 | | production | |
| D | **Documents:** <each document this change creates or updates (feature doc, ADR or amendment, runbook, execution plan), with path; or "none" and the reason> | pre-merge | <the document paths> |
