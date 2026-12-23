---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#231
created: 2026-12-23
attempt: 1
verdict: pass
safety: []
findings:
  - {id: F1, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F2, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F3, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F4, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 231: review against the ticket

**Spec source:** issue #231. **Diff:** PR #232, `main...de7983e14880bafc64dafd571728083f0aafe4b7`.
**Reviewer:** fresh-context reviewer (Claude), 2026-12-23, given the spec, the PR body, the diff, both trees and the check results. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Yes: problem, done when, scope and class, decision, measurement plan. The tests are done-when 4 and 5 |
| Decision section | Two rows. The first cites a brief that has no public link, beside a linked section of `stages/review.md` that states the landing condition |
| Definition of done | Six items, each checkable; the documents are item 6 |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the spec's scope? |
|---|---|---|
| Check | `internal/mergeeligible/mergeeligible.go`, `internal/iteration/iteration.go` | yes |
| Prompt, template, schema | `internal/prompt/prompt.go` and two golden files, `templates/review.md`, `schemas/review.schema.yaml` | yes |
| Tests | `internal/mergeeligible/*_test.go`, `scripts/tests/merge-eligible.test.sh`, `scripts/tests/artifact-check.test.sh` | yes |
| Documents, pin, red log | `stages/review.md`, `docs/ADOPTING.md`, `factory.yaml` (version only), `docs/work/231/red-1.log` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `acd7411` | `docs/work/231/red-1.log`: 38 failing subtests, each a yes from `main`'s code | By the PR body and the log's header (`d5e8124` plus the tests). The handed set has no git history, so the order itself was not checked |

Reproduced: the head's Go tests on `main`'s tree fail the same 38 subtests. `TestUnreadable` fails there too, only because the condition that reports the error is now called `verdict`. The shell and schema cases are not in the red log.

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| Yes on a pass at any attempt; from attempt 2 on, yes on a fail with nothing critical open | `mergeeligible.go` (`verdict`) | holds |
| A finding named as safety has to be fixed at any attempt, deferred ones too | `mergeeligible.go` (`verdict`) | holds |
| The verdict is read from the frontmatter, never from the prose | `iteration.go` (`ReviewVerdict`) | holds |
| Missing, null or malformed fields, an unknown safety id, two findings with one id, a pass with a blocking finding open and a fail with none are refused | `iteration.go` (`ReviewVerdict`) | holds |
| A fail that counts on the landing condition needs an earlier `review-<k>.md` | `mergeeligible.go` (`earlierReview`) | holds |
| The template starts at null, which is refused; the schema keeps older reviews valid | `templates/review.md`, `schemas/review.schema.yaml` | holds |
| Pin 0.32.0 | `factory.yaml` | holds |
| The four live results | the live check's output in the handed set | holds; see F4 |
| `de7983e` only renames test constants | no history in the handed set | not checked; the gate passed on both `67599be` and `de7983e` |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Exit 0 only when the review passes | code, tests, and the probes below | yes |
| 2 | Missing, malformed or contradictory fields refuse; a fail at attempt 2 or later with no earlier review refuses | `TestReviewVerdict`, `TestLandingNeedsTheEarlierReview` | yes |
| 3 | Template, schema and reviewer prompt carry the fields; older reviews stay valid | the three files; the golden prompts; the schema cases pass in the gate log | yes |
| 4 | Tests, red first | 38 red subtests reproduced; gaps in F1 | yes |
| 5 | Live check: a failed review is refused | live output: exit 1 at attempt 1, exit 1 with a safety finding, exit 2 with no verdict | yes |
| 6 | Documents: `stages/review.md`, `docs/ADOPTING.md`, help | all in the diff and matching the code, but for the details in F2 and F3 | yes |

Checks on the head: the gate log is PASS for `de7983e`, with a clean tree before and after (`merge-eligible` 30 passed, `artifact-check` 170 passed). All six CI checks passed.

## Attempts to get a yes it should not give

No honest mistake tried got a yes on a failed review.

| Input | Answer | Needs crafted input? |
|---|---|---|
| Attempt `1e0`, `1.0`, `true`, quoted, 2^63 or larger | refused, exit 2 | - |
| Attempt `0x2`, `0o2`, `02`, `+2` | read as 2, which is its value | correct reading |
| The prompt's placeholders left in (`pass\|fail`, `[ids]`); `PASS`; `Verdict:` alone | refused, exit 2 | - |
| A repeated `verdict` or `findings` key | refused, exit 2 | - |
| Safety as a word, a map, a nested list, or an id in another case | refused, exit 2 | - |
| Severity `Important`, status `OPEN`, a null finding, no findings list, a critical finding deferred | refused, exit 2 | - |
| A deferred important finding with a pass | yes | no: `stages/review.md` says deferred is not open, and `factory iteration` on `main` reads it so |
| A second key in another case (`Verdict: fail` beside `verdict: pass`, or `Findings:` beside `findings: []`) | yes | crafted; `main`'s reader ignores unknown keys too |
| A second YAML document after `...` or after `---` with a trailing space | yes, by the first document | crafted; `main`'s reader does the same |
| A verdict given through an alias or a merge key | yes, by its value | crafted, and read correctly |
| Attempt 9 with only `review-1.md` beside it | yes | the spec asks for an earlier review, not a count |

- **How GitHub is asked:** `review.md` is asked raw and the folder as JSON. The shell test's stub refuses either one asked the other way.
- **`factory run`:** its merge still needs `factory iteration` to say done, then this check to exit 0. A review without the new fields parks the item and does not merge.
- **Healthy cases:** block-style lists, fixed findings, open nice-to-haves and quoted words all pass. A review with CRLF line endings is refused, as on `main`.
- **Compared with `main`:** nothing it touches got worse. An open pull request whose review predates template v0.6 is now refused, which the spec asks for.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | partly | F4 |
| L3 Reading outside the handed set | no | |
| L4 Go that breaks a rule of the Go skill | no | rules walked over the diff; no broken invariant |
| K1 Fail closed | no | each new read refuses what it does not know |
| K2-K5 | no | no make call, no write sequence and no make value in the diff |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | test-gap | Three behaviours, and one shape the spec names, have no test of their own. (a) The check of the verdict's word: without it, `verdict: failed` with an important finding open would land at attempt 2. (b) A critical finding listed before an important one: if only the last finding counted, it would land at attempt 2. (c) A fixed critical finding beside an open important one, a healthy case at attempt 2. (d) `attempt:` left empty; only `null`, the same value, is tested | The Go tests of the four packages concerned stay green with (a), (b) or (c) changed in the code. The code itself is right in each case | open; new in this PR, not a safety finding, since the guard holds |
| F2 | nice-to-have | docs-code-mismatch | The schema says `attempt` is "the review attempt on this pull request, 1 for the first". `factory run` fills in the item's count, across all its runs and pull requests, and the earlier-review rule is by item too. For an item with several pull requests the two differ, and a reviewer who writes the item's count makes the landing condition apply to a pull request's first review | `schemas/review.schema.yaml` (`attempt`); `internal/run/exec.go` (`Review`); `internal/clock/clock.go` (`Attempts`) | open; new in this PR. Not a safety finding: the spec's rule is by item, and `factory run` never merges a fail |
| F3 | nice-to-have | docs-code-mismatch | At attempt 1 the check also refuses a pass whose safety list names an open or deferred finding, a nice-to-have included. The help says so. `stages/review.md`, Agent merge, says only that the review "passes at attempt 1" | `mergeeligible.go` (`verdict`); `stages/review.md`, Agent merge | open; new in this PR. The code is the stricter side, so not a safety finding |
| F4 | nice-to-have | claim-without-proof | The live table links each fixture commit, but not the check's output. The rows are four different heads of one pull request, and the check refuses any but its current head, so a reader can rerun one row at most. The output is in the handed set and matches the table | PR body, Verification; no live log under `docs/work/231/`, while #104 has `live-1.log` | open; new in this PR, not a safety finding. A link or a committed log settles it |

No critical or important findings.

## Read scope

Only the handed set. The pull request body's public-artifact check could not run here, because it needs the private deny file. Links were not opened, since the review has no network.

## Raise the bar (not blocking)

- Refuse unknown top-level keys and a second YAML document in `ReviewVerdict`. `yamlio.Mapping` already refuses a second document. The schema refuses unknown keys, but this check does not run the schema.
- Let `factory run` read the verdict fields before it commits the review, so that a review without them is caught before the merge step.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code (details in F2 and F3)
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-23 | Review attempt 1 of PR #232 against #231. |

**Verdict: PASS.** No critical or important finding is open. Every done-when item is met, a failed or unreadable review is refused in every honest case tried, and nothing the PR touches is worse than `main`. The four open findings are nice-to-have.
