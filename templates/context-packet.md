---
type: context-packet
schema_version: 1
work_item: <OWNER/REPO#N>
created: <YYYY-MM-DD>
---

# Work item <id>: context for <title>

<!--
Context packet template v0.2. Lives at docs/work/<id>/context.md. The context
Frontmatter: checked against schemas/context-packet.schema.yaml (standards/artifacts.md).
Create the file with /factory-new (scripts/factory-new.sh context-packet OWNER/REPO#N),
never by hand.
stage fills it (stages/context.md); spec starts from it. Shape taken from the
first instance, RMP docs/work/40/context.md.

Rules:
- The world as it is, not as intended. No design, no code.
- Every claim cites code at a commit, a document section, or an evidence record.
- Public repos: redact project numbers, billing IDs, IPs, tokens and personal data.
-->

**Stage:** context · **Issue:** #<id> · **Read against:** `main` @ `<sha>`, <YYYY-MM-DD>

<One or two lines: the scope, and what sources this packet used (live data, or committed evidence only and why).>

## 1. Governing text

<!-- What the ADRs, the execution plan and the feature documents already settle. Cite the section. -->

| Source | What it settles |
|---|---|
| ADR-NNN §x | |
| Execution plan, <item> | |

## 2. Code genealogy (`main` @ `<sha>`)

<!-- Where each concern lives today, what it does, and the commits/PRs that shaped it. -->

| Concern | Where | Today | History |
|---|---|---|---|
| | `path:line` | | `<sha>` (#PR) |

## 3. Evidence records

<!-- One row per data access or search. The command is exact and re-runnable. -->

| # | Question | Exact command | Output (redacted) | Meaning |
|---|---|---|---|---|
| E1 | | | | |

## 4. Current metrics

<!--
Baselines the measurement plan will compare against, each from an evidence record.
If nothing is deployed, say so and name the committed evidence used instead, or "none".
-->

| Metric | Value | Source (evidence #) | Measured when |
|---|---|---|---|
| | | E<n> | |

## 5. Checkable predictions (against `main` today)

<!--
Statements that are true today and that the change will flip or must keep.
Execute writes failing tests for these first. The last one predicts the files
the change will touch; review checks it against the diff stat.
-->

| # | Prediction | How to check |
|---|---|---|
| P1 | | |
| Pn | The change touches only: <paths>. Nothing in: <paths> | `git diff --stat main...` at review |

## 6. Documentation gaps

<!-- Feature docs, ADRs, runbooks or plan entries that are missing, outdated or contradicted by the code. "None found" is a valid answer. -->

| Document | Gap | Evidence |
|---|---|---|
| | | |

## 7. Unknowns

<!-- What this packet could not establish, and what would settle each one (a live run, a query, a decision). -->

- 

## Changelog

| Date | Change |
|---|---|
| <YYYY-MM-DD> | Context stage for #<id>. |
