---
type: review
schema_version: 1
work_item: <OWNER/REPO#N>
created: <YYYY-MM-DD>
attempt: null
verdict: null
safety: null
findings: []
---

# Work item <id>: review against the ticket

<!--
Review template v0.6 (v0.6: attempt, verdict and safety in the frontmatter, which scripts/merge-eligible.sh reads, factory#231; v0.5: the Read scope section, lens L3, factory#140; v0.4: the findings list in the frontmatter, each finding's kind from stages/review.md's fixed list, factory#139; v0.3: every instance of each kind of finding in one pass, #125). Lives at docs/work/<id>/review.md and is committed to the
Frontmatter: checked against schemas/review.schema.yaml (standards/artifacts.md).
Create the file with /factory-new (scripts/factory-new.sh review OWNER/REPO#N),
never by hand.
PR head before the merge (stages/review.md). Shape taken from RMP
docs/work/34/review.md and the review cycle on RMP #40 (attempt 1 failed
and went back to execute, so the Attempt field exists).

Rules:
- The reviewer is given the spec (the ticket) and the diff. State what else it saw.
- Every result cites a path, a commit, a check run or a command.
- Severity: critical (wrong or unsafe; blocks), important (a ticket promise not
  kept, a weakened check, a document not updated; blocks), nice-to-have (does not block).
- Fill attempt (the number), verdict (pass or fail) and safety in the frontmatter:
  safety lists the ids of the safety findings in the item's threat class
  (stages/review.md, Standing rules), fixed ones too, [] for none. Left null, an
  agent merge is refused.
- "Raise the bar" is separate: improvements beyond the ticket, never blocking.
-->

**Spec source:** issue #<id> (ticket template v<x>). **Diff:** PR #<n>, `main...<head sha>`.
**Reviewer:** <who>, <YYYY-MM-DD>, <context given: spec and diff only / full context>. **Attempt:** <n>

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | |
| Definition of done: each item tagged and naming an artifact; Documents row present | |

**Grade:** <usable as is / usable with the gaps below / send back to spec>

## Diff stat

<!-- `git diff --stat main...<head>`, summarised. Compare with the context packet's file prediction. -->

| Area | Files | Inside the predicted set? |
|---|---|---|
| | | yes / no (finding) |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `<sha>` | `docs/work/<id>/red-<n>.log`: <summary> | yes / no |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| | `path` (symbol) | holds / does not hold |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| | | | |
| D | Documents: <list> | <diff paths, and whether each matches the code> | |

## Lenses

<!-- Apply every lens in standards/review-lenses.md to the diff. One row per lens; a hit is also a finding below. -->

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no / yes | `path:line` |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | | | | | |

<Every row here is also an entry of the frontmatter's findings list, the
record `factory iteration` reads (factory#139 D1):
  findings:
    - {id: F1, severity: important, kind: test-gap, status: open}
severity: critical, important or nice-to-have. kind: one value from the fixed
list in stages/review.md (**Finding kinds**); artifact-check refuses any other.
status: open, fixed (on this head) or deferred (under a written rule); a
critical finding is never deferred. A review with no findings keeps
`findings: []`.>

<Every instance of each kind of finding, in this one pass: a kind found in several places lists each place (stages/review.md, #125).>

<If none: "No critical or important findings.">

## Read scope

<!-- Lens L3. Every source read outside the review folder (spec.md, pr-body.md, diff.patch, head/, earlier/, checks/): one row each, and whether a finding or the verdict rests on it. If none: "Only the handed set." -->

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| | | |

## Raise the bar (not blocking)

- 

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings
- [ ] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit: <check run link>

## Changelog

| Date | Change |
|---|---|
| <YYYY-MM-DD> | Review attempt <n> of PR #<n> against #<id>. |
