---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#278
created: 2026-12-27
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: other, status: open}
  - {id: F2, severity: nice-to-have, kind: other, status: open}
  - {id: F3, severity: nice-to-have, kind: other, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F6, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 278: review against the ticket

**Spec source:** issue #278, as `spec.md` in the handed set. **Diff:** the pull request for #278, `main...1b8a90d4db8bcb283fe6e76cd45c36878d929d54`.
**Reviewer:** fresh-context Claude agent, 2026-12-27, given the handed set only (spec, PR body, diff, head tree, checks, review 2 of #12). **Attempt:** 1

**In short:** the main fix works: #215 no longer counts as fixed, and its left-out findings are listed again. One important finding: a review's pull request is read from anywhere in the file, not only from its Diff line. A review that quotes such a line can lose its next round with nothing said, where `main` pairs the two correctly. No record under `docs/work/` does this today. The fix is small.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, outcome, test plan, measurement plan, decision and definition of done are there. No separate context section; the problem holds it |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Two concerns, both decided: one cites the issue, one this spec |
| Definition of done: each item tagged and naming an artifact; Documents row present | Yes |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Metrics | `internal/metrics/work.go`, `dora.go`, `metrics.go` (help), `metrics_test.go` | yes |
| Pin | `factory.yaml` 0.39.0 to 0.39.1 | yes |
| Evidence | `docs/work/278/` (spec, red, green, compare) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| not named in the handed set | `docs/work/278/red-1.log`: the new tests fail on the missing behaviour, not on a build error | Can't be told from the handed set, which has no git history |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. Same finding only when id, kind and severity match, in both commands | `sameFinding`, `settled`, `closes` | holds (run). #215: `dora` goes from 1 of 2 to "not known"; `corrections` lists F1 open, F1 fixed, F2 fixed and N1 open |
| 2. The pull request is read from the Diff line | `diffRE`, `readReview` | does not hold when the line names none and the text quotes one (F1) |
| 2. Another pull request's review is never the next round; the next one of the same is | `apart`, `next` | holds (run), except across two file-name forms (F5) |
| 2. Pairs with an unnamed pull request are kept, and such stops counted | `stops`, `unread` | holds (run) except in F1's case. A finding left out by such a pair isn't always counted (F4) |
| 3. Exact copies count once, also with no attempt | `same` | holds (run), but the copy kept can be the wrong one (F2) |
| 3. Reviews of two pull requests are never copies | `same`, `apart` | holds when both name theirs (F3 when one doesn't) |
| 4. Dropped repairs, and finished repairs with no merged pull request of their own, are counted | `work.item`, `repaired` | holds (run): `wont-do`, `merged`, `duplicate`, `pr: null`, another letter case, a slash at the end |
| 5. Subfolder reviews counted; `corrections` counts bad records; an odd name counts only for the period | `readReviews`, `corrections` | holds (run): `docs/work/149/prep/` gives 2 |
| The spec's 19 to 18 of 48 on `docs/work/` | `stops` | holds (run) without #276's reviews. With them: 20 to 19 of 50 |
| PR body and `compare.log`: the counts on the notes, and on the combined set | none | not run: the notes aren't in the handed set |
| `compare.log`: neither folder alone holds an exact copy | none | holds for `docs/work/` (run); the notes not checked |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Outcome 1 to 5 | table above | 1, 3, 4 and 5 yes; 2 not in F1's case |
| D | Documents: `factory metrics --help` | in the diff | yes, but for F1: a reader takes "after" the Diff mark as the Diff line |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no keys |
| L2 A PR claim without a link to its source | no | the counts are backed by the linked `compare.log` |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | no goroutine, no new interface; errors are returned once; the clock stays injected |
| L5 Terraform | no | none in the diff |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | other | **A review's pull request is taken from the first match anywhere in the file, not from its Diff line.** Where the Diff line names none and a finding quotes one that does, the quoted number is used. The stop then loses its next round, or an unsure pair is no longer counted. Details below. | Run on head and on `main`; `diffRE.FindSubmatch(b)` in `readReview` | open |
| F2 | nice-to-have | other | **An exact copy under the other file-name form can hide a fix that `main` counts.** `review-1.md`, its exact copy `review-pr2-1.md`, then `review-pr2-2.md` with the finding fixed: the copy under the split name is dropped, so the round left has no next review. `main` says "at least 1 of 2"; the head says "not known, over 1", and `corrections` lists the finding both open and fixed. Asking for the same group, or keeping the copy that has a next round, closes it. No folder under `docs/work/` holds such a pair. | Run on both; the first half of `same` has no group check | open |
| F3 | nice-to-have | other | **Two reviews of attempt 1 with equal lists become one when only one names its pull request**, and nothing says so. Two pull requests of one item reviewed by hand both say attempt 1. As on `main`; the PR body's "never copies" is wider than the code. | Run: "over 1", no unsure count; `same` | open |
| F4 | nice-to-have | other | **A finding can be left out by an unsure pair that isn't counted.** Review 1 names no pull request and has F1 deferred; review 2 is of another one and has its own F1, same severity and kind, fixed. `corrections` leaves the second out. Only stops are counted as unsure, and review 1 isn't one. As on `main`. | Run; `closes`, `stops` | open |
| F5 | nice-to-have | docs-code-mismatch | **Two rounds that name the same pull request aren't paired across file-name forms.** `review-pr2-1.md` and `review.md`, both naming one pull request, give "1 have no later review". Outcome 2 says that the next one of the same pull request is the next round; `--help` says "under the same `<pr>`". As on `main`. #141's last pair has mixed names too, but its Diff lines name none. | Run; `next` | open |
| F6 | nice-to-have | test-gap | **No test covers F1 or F2.** Two changes to the code pass every test: reading a pull request with no Diff mark before it, and asking an exact copy to have the same group. The other 17 changes I tried were caught. | Run, 19 changes | open |

**F1 in detail.** Review 1 says "the pull request for #1" in its Diff line, and one of its findings quotes a Diff line that names #216. Review 2 names its real pull request, #279, and has F1 fixed.

| | `main` | This head |
|---|---|---|
| `dora` | at least 1 of 1 | not known, over 1; "1 have no later review" |
| `corrections` | F1, fixed | F1 open, and F1 fixed as another finding |

Nothing under the table says that the pair was dropped. When both reviews name none and quote the same number, the pair is made, but the count of unsure stops is missing.

- **Why important:** outcome 2 promises that such a pair is kept and counted. It is a wrong reading that nothing tells, and `main` reads the first case right.
- **How likely:** none of the review files under `docs/work/` has it; in each, the only match is on the Diff line. But "the pull request for #N" is the form that recent reviews use (#11, #12, #274, #276), and a review of this code has reason to quote the other form.
- **What limits it:** the printed number stays a floor, since a pair is lost, not invented.
- **A fix:** find the first Diff mark, and read the number only right after it.

No critical findings. No safety finding: nothing here loses data, leaks a secret, destroys anything or gets around a guard.

**Is `main` worse for an open finding?** F1 and F2: yes, for those inputs, a number that `main` gets right. No check reads either number. F3, F4 and F5 behave as on `main`; F6 is about tests.

## Read scope

Only the handed set.

## What I ran, and what I read

- **Run**, in the pinned Go container on copies of `head/`, and on a copy with the diff taken back out (`main`'s code): the tests of `internal/metrics` (pass); my own tests for F1 to F5, for repairs and for records that can't be read; the reviews in `docs/work/`, each item with a bare manifest. A separate count in Python over the same files agrees: 50 stops, 19 fixed, 18 with no later review, 8 unsure. 19 deliberate breaks of the code. The public-artifact check on the PR body, with an empty deny list (clean).
- **Read only:** the gate log (PASS on the head), the CI results (6 passed), `red-1.log`, `green-1.log`, `compare.log`, and the counting of repairs for a repo with a deploy train.

## Raise the bar (not blocking)

- "Records that can't be read" counts items: two bad reviews in one item print 1. The names on stderr give both.
- The known limit in the PR body has a second effect: in `corrections`, a finding whose severity or kind changed is listed twice.
- Put the pull request's number in a review's frontmatter. Then nothing has to be read from prose.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1 is open)
- [ ] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 1 of the pull request for #278. |
