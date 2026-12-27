---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#278
created: 2026-12-27
attempt: 2
verdict: pass
safety: []
findings:
  - {id: F1, severity: important, kind: other, status: fixed}
  - {id: F2, severity: nice-to-have, kind: other, status: fixed}
  - {id: F3, severity: nice-to-have, kind: other, status: fixed}
  - {id: F4, severity: nice-to-have, kind: other, status: fixed}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F6, severity: nice-to-have, kind: test-gap, status: fixed}
  - {id: N1, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: N2, severity: nice-to-have, kind: other, status: open}
  - {id: N3, severity: nice-to-have, kind: other, status: open}
  - {id: N4, severity: nice-to-have, kind: other, status: open}
  - {id: N5, severity: nice-to-have, kind: other, status: open}
  - {id: N6, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 278: review against the ticket

**Spec source:** issue #278, as `spec.md` in the handed set. **Diff:** the pull request for #278, `main...16f17fc31ec5c94f26eeec7902a5acba5fee096f`.
**Reviewer:** fresh-context Claude agent, 2026-12-27, given the handed set only (spec, PR body, both diffs, head tree, checks, review 1 of this item, review 2 of #12). **Attempt:** 2

**In short:** review 1's six findings are fixed, each checked in a run. On the reviews in `docs/work/`, the program and my own count agree. Six new findings, all nice-to-have. The one to read first is N1: on a real record, #141, a stop that has a later review is printed as having none, and the spec says that such a pair is kept and counted. It doesn't change the printed gate precision.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | All but a separate context section; the problem holds it |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Two concerns, both decided: one cites the issue, one this spec |
| Definition of done: each item tagged and naming an artifact; Documents row present | Yes |

**Grade:** usable as is. One gap: it doesn't say what happens when one file name says a pull request and the other is plain (N1).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Metrics | `internal/metrics/work.go`, `dora.go`, `metrics.go` (help), `metrics_test.go` | yes |
| Pin | `factory.yaml`, 0.39.1 | yes |
| Evidence | `docs/work/278/` (spec, review 1, red and green logs, compare) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| not named in the handed set | `docs/work/278/red-1.log` and `red-2.log`: the new tests fail on the missing behaviour, not on a build error | Can't be told: the handed set has no git history |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. Same finding only when id, kind and severity match, in both commands | `sameFinding`, `settled`, `closes` | holds (run). #215 no longer counts as fixed; `corrections` lists its F1 open, F1 fixed, F2 fixed and N1 open |
| 2. The pull request is read from the Diff line | `diffRE`, `readReview` | holds (run). In all 83 review files under `docs/work/` the one Diff mark is above the first section |
| 2. Another pull request's review is never the next round; the next one of the same is | `together`, `next` | holds (run) when all name theirs. An unnamed review in between is taken first (N4) |
| 2. Pairs with an unnamed pull request are kept, and such stops counted | `stops`, `unread` | holds (run) for two plain names. Not for a plain name and a split one (N1) |
| 3. Exact copies count once, also with no attempt | `same` | holds (run). The copy can take the wrong place in the order (N2) |
| 3. Reviews of two pull requests are never copies | `same`, `together` | holds (run) when at least one names its own; not when neither does (N5) |
| 4. Dropped repairs, and finished repairs with no merged pull request of their own, are counted | `work.item`, `repaired` | holds: unchanged since attempt 1; its tests pass, and fail when I break it |
| 5. Subfolder reviews counted; `corrections` counts bad records; an odd name counts only for the period | `readReviews`, `corrections` | holds (run): `docs/work/149/prep/` gives 2 |
| `compare.log` and PR body: counts on the notes and on the combined set | none | not run: the notes aren't in the handed set. The PR body's numbers match the log |
| PR body: "with a plain name they are still paired" | `together` | only when both names are plain (N1) |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Outcome 1 to 5 | table above | yes, with the gaps N1, N2, N4 and N5 in outcomes 2 and 3 |
| D | Documents: `factory metrics --help` | in the diff | yes; unclear on N1's case |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no keys |
| L2 A PR claim without a link to its source | no | counts and test claims link their logs |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | no goroutine, no new interface; errors are returned once; the clock stays injected |
| L5 Terraform | no | none in the diff |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | other | A review's pull request was taken from the first match anywhere in the file. | Run: review 1's case now gives "at least 1 of 1", with the pair counted as unsure. Also right: both reviews quote a number, a number later on the Diff line, a quote in the header after the review's own line | fixed |
| F2 | nice-to-have | other | An exact copy under the other form of file name could hide a fix. | Run: `TestTwoFormsOfName` has the case, and fails when the names aren't merged. A narrower case is N2 | fixed |
| F3 | nice-to-have | other | Two reviews with equal lists became one when only one names its pull request. | Run: "over 2", counted as unsure. When neither names one: N5 | fixed |
| F4 | nice-to-have | other | A finding could be left out by an unsure pair that isn't counted. | Run: the second finding is listed now | fixed |
| F5 | nice-to-have | docs-code-mismatch | Two rounds that name the same pull request weren't paired across file-name forms. | Run: "at least 1 of 1". When one names none: N1 | fixed |
| F6 | nice-to-have | test-gap | No test covered F1 or F2. | Run: undoing either fix fails a test. Other gaps: N6 | fixed |
| N1 | nice-to-have | docs-code-mismatch | **A split file name and a plain one aren't paired when a review names no pull request, and nothing says so.** #141's `review-pr199-1.md` and `review.md` are rounds 1 and 2 of one pull request. The stop is printed among those that "have no later review". Outcome 2 says that such a pair is kept and counted; the PR body reads that way too, and `--help` doesn't cover the case. The test "rounds under two forms, one not named" asserts the opposite. As on `main`. | Run on `docs/work/` and on made files; `together` | open |
| N2 | nice-to-have | other | **A copy keeps the place of the name that is read first, so a known fix can be lost.** With no `attempt`: `review-3.md`, its copy `review-pr6-1.md`, then `review-pr6-2.md` with the finding fixed, all naming one pull request. The copy keeps place 3, so round 2 sorts before round 1. The head says "not known, over 1" and "1 have no later review"; `main` says "at least 1 of 2". Right is 1 of 1. | Run on both; `readReviews` | open |
| N3 | nice-to-have | other | **An edited copy can count as a second stop, and as the first one's next review.** (a) Copies that differ only in the Diff line, one naming the pull request and one not: "over 2" where `main` says 1. It is counted as unsure. (b) Two copies of round 2 that name one pull request, one with a finding more: "1 of 2", with nothing said; `main` also says 1 of 2. | Run on both; `same`, `next` | open |
| N4 | nice-to-have | other | **An unnamed review between two rounds that name the same pull request takes the place of the next round.** Rounds 1 and 3 name #5 and round 2 names none: round 3's fix isn't seen. The stop is counted as unsure, so it isn't silent. As on `main`. | Run on both; `next` | open |
| N5 | nice-to-have | other | **Two reviews with the same attempt and equal lists become one, silently, in two cases.** (a) Neither names its pull request, though they are of two. The PR body's "never copies" is wider than that. (b) Only the statuses differ, so a fix in the second is lost. As on `main`. | Run on both; `same` | open |
| N6 | nice-to-have | test-gap | **Three changes to the code pass every test:** no longer asking that the number comes first after the Diff mark; removing the sort by round; no longer reading the round from the file name. N2 is in that part. | Run, 28 changes, 25 caught | open |

**Why N1 isn't important.** Read strictly, outcome 2 isn't kept for one real record. But the gate precision number doesn't change: the two reviews of #141 share no finding id. Only "19 have no later review" is one too high and the unsure count one too low. Review 1 saw this record and ranked it the same. Pairing a plain name with a split one, as unsure, would close it.

No critical or important findings are open. No safety finding: nothing here loses data, leaks a secret, destroys anything or gets around a guard.

**Is `main` worse for an open finding?** N1, N4 and N5 behave as on `main`, and N6 is about tests. In N2's made-up case the head loses a fix that `main` sees, though `main`'s total is wrong there. In N3 (a) it counts one stop too many, and says that it is unsure. I found neither under `docs/work/`, and couldn't look in the notes. No check reads these numbers.

## Read scope

Only the handed set.

## What I ran, and what I read

- **Run**, in the pinned Go container on copies of `head/`, and on a copy with the diff taken back out (`main`'s code):
  - the tests of `internal/metrics` (pass);
  - 23 made-up sets of reviews of my own on the head, 19 of them also on `main`'s code;
  - the reviews in `docs/work/`, each item with a bare manifest. Head: 51 stops, 19 fixed, 19 with no later review, 8 unsure. `main`, without this item's review 1: 50, 20 and 15;
  - a separate count in Python, written from the rules: 51, 19, 19 and 8. It uses the same rules, so it can't show that a rule is wrong;
  - 28 deliberate changes to the code;
  - the public-artifact check on the PR body, with an empty deny list (clean).
- **Read only:** the gate log (PASS on the head); the CI results (5 passed, `test-macos` not finished, so the merge waits for it); the red and green logs; `compare.log`; the counting of repairs, whose code hasn't changed since attempt 1.

## Raise the bar (not blocking)

- Put the pull request's number in a review's frontmatter. It would close N1, N3 (a), N4 and N5 (a) for new reviews.
- Test the order of rounds with `review-2.md` and `review-10.md`, which sort the other way by name.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 2 of the pull request for #278. |
