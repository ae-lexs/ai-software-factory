---
type: verify-report
schema_version: 1
work_item: <OWNER/REPO#N>
created: <YYYY-MM-DD>
---

# Work item <id>: verify report

<!--
Verify report template v0.3 (v0.3: Mutation report, #83). Lives at docs/work/<id>/verify.md (stages/verify.md).
Frontmatter: checked against schemas/verify-report.schema.yaml (standards/artifacts.md).
Create the file with /factory-new (scripts/factory-new.sh verify-report OWNER/REPO#N),
never by hand.
Written after the merge, in the environment the measurement plan names.

No verify report exists yet: the first one will be RMP #40 (M1.4), in the paid
session after merge. This shape comes from the ticket's measurement plan and
definition of done (templates/ticket.md) and from the live-gate evidence logs
RMP already keeps (docs/artifacts/evidence/). Revise it after that first run.

Rules:
- Each item comes from the ticket's measurement plan, with the same query.
- Verdict: pass, fail or inconclusive. Inconclusive says what more data or time it needs.
- Rollback criteria are written before any production item is measured.
- Public repos: redact project numbers, billing IDs, IPs, tokens and personal data.
-->

**Issue:** #<id> · **Merged as:** `<sha>` (PR #<n>) · **Deployed:** <commit, when, how> · **Environment:** <test env / production>
**Verifier:** <who>, <YYYY-MM-DD>, through <identity, e.g. the read-only viewer by impersonation>

## Rollback criteria

<!-- Written before measuring. What observation means "roll back", and how. -->

| Trigger | Action |
|---|---|
| | |

## Measurements

| # | Query (exact) | Baseline | Expected | Observed | Window | Verdict | Evidence |
|---|---|---|---|---|---|---|---|
| 1 | | <from context packet> | | | | pass / fail / inconclusive | `docs/artifacts/evidence/<log>` |

## Definition of done (test env and production items)

| # | Item | Verdict | Evidence or deferral |
|---|---|---|---|
| | | | <evidence, or Alexis's deferral note and follow-up issue> |

## Mutation report

<!-- A merge that changes Go code: the section scripts/mutation-report.sh prints
for the merge commit, as it is (stages/verify.md), in place of this heading.
Stopped or not run is recorded too. No Go change: one line that says so. -->

## Unknowns closed and still open

<!-- Which of the context packet's unknowns this run settled, and which remain. -->

- 

## Outcome

<done: every item pass or deferred by Alexis / fail: rollback triggered, new ticket #<n> / inconclusive: stays in verify, next window>

## Changelog

| Date | Change |
|---|---|
| <YYYY-MM-DD> | Verify run for #<id>. |
