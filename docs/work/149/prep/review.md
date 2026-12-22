---
type: review
schema_version: 1
work_item: "ae-lexs/ai-software-factory#149"
created: 2026-12-21
findings:
  - {id: F1, severity: important, kind: claim-without-proof, status: fixed}
  - {id: N1, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 149 (preparation): re-check of the PR body

**Verdict: PASS.** F1 is fixed in all four places. Every other claim in the body holds. One new nice-to-have (N1), not blocking.

**Spec source:** the orchestrator's brief and Alexis's licence answer (`spec.md`), not a ticket-template issue. **Diff:** PR #220, `main...e91e69a976da4b131194b13ca6bd51546e1ce49c`, base `0fd589e`. No commit since review 1.
**Reviewer:** independent Claude agent, 2026-12-21, fresh context: the handed set, plus the sources in Read scope. **Attempt:** 1, re-check of the PR body (`stages/review.md`, On fail: a finding fixable with no new commit)

**Relied on review 1** (`docs/work/149/prep/review-1.md`), not redone here: the byte comparison of the nine chapters with the handbook at `010b9b9`, the comparison of `LICENSE` with the MIT template, and the drift mutations.

## Step zero: grade the spec

Unchanged from review 1: a short brief, usable as is for this preparation PR.

## Diff stat

14 files, the same list through the API as in `diff.patch`: 12 added in `third_party/go-senior-level-handbook/`, `docs/work/149/prep/red-1.log` added, `README.md` modified. All inside the predicted set.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `3d17772` | `docs/work/149/prep/red-1.log`: both tests fail. The body's excerpt matches lines of the log | yes: it holds only the test and the log, and `e91e69a` follows it |

## F1, claim by claim

| Part | The body now | Result |
|---|---|---|
| (a) One space added to chapter 03 fails the first test | `(no link: local run)` | fixed; review 1 reproduced the failure |
| (b) Gate and native run | `(no link: both logs are local)`, with the SHA | fixed; both logs in `checks/` name `e91e69a`: `gate-check: PASS`, and every package `ok` with `exit 0` on go1.26.11 |
| (c) CI 6/6 | links to runs [50980619300](https://github.com/ae-lexs/ai-software-factory/actions/runs/50980619300) and [50980619309](https://github.com/ae-lexs/ai-software-factory/actions/runs/50980619309) | fixed; both runs are on `e91e69a` and succeeded, with 5 jobs and 1 job |
| (d) The contents API gives the same sums | `(no link: local run)` | fixed; review 1 got the same sums through that API |

## Other claims in the body

| Claim | Where it holds | Result |
|---|---|---|
| Chapters 01 to 09, unmodified, at `010b9b9` | nine files in the tree; the bytes by review 1 | holds |
| What `SOURCE.md` records | repo, commit, both dates, licence, nine sums, "Moving the pin" | holds |
| No `LICENSE` at the commit; the README says MIT and links one | the file list at the commit; README lines 165-167 | holds |
| Alexis confirmed MIT and the copyright line | `spec.md`; the body gives a no-link reason; `LICENSE` has the line | holds |
| The repo's README says this folder is MIT | `README.md`, License. It names the chapters in the folder | holds |
| When the test fails | `drift` and `TestTheSourceRecordMatchesTheSums` in `handbook_test.go`. For `SOURCE.md` it compares the commit and the sums, which is all the test holds | holds |
| No change to workflows, `Makefile`, `factory.yaml`, `cmd/`, `internal/`; no pin bump | the file list; CI `pin-bump` passed | holds |
| CI's `go` job runs the test | `ci.yaml` runs `make go`, `go-test` runs `go test -race ./...` (with `-buildvcs=false`); the job's log line in `checks/` has the package `ok` | holds |
| `TestDriftIsFound` has a row per kind of drift, line endings included | rows for changed bytes, CRLF, an empty file, a missing chapter, a file with no sum | holds |
| Documents table | both files are in the diff as described | holds |
| #149's own run doesn't read this PR's review as its own | `internal/reviewscope/reviewscope.go` reads only regular files directly in the item's work folder; `internal/prompt/prompt.go` names only `docs/work/<id>/review.md`. Neither looks in `prep/` | holds |
| #149 isn't finished by this PR | #149 is open; no skill in the diff | holds |

**Links:** all repo, tree, file, commit and run links resolve, and the README's `#license` heading exists.

## Definition of done (pre-merge items)

Unchanged from review 1: items 1 to 3 and Documents are met.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | the code is unchanged since review 1 |
| L2 A PR claim without a link to its source | no blocking hit | F1 is fixed; N1 meets the lens's form with an issue reference, but a better source exists |
| L3 Reading outside the handed set | yes, by instruction | Read scope. The coordinator asked for the public GitHub reads |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important (lens L2; not safety) | claim-without-proof | Verification claims with no link and no reason | The table above | **fixed** in the PR body, no commit |
| N1 | nice-to-have | claim-without-proof | The opening note says the child and its reviewer can read only this repo's tree, "(orchestrator, 2026-12-21)". It references #149, which shows that the handbook is only a link but holds neither the reading limit nor that decision | #149's body and its one comment. [#218](https://github.com/ae-lexs/ai-software-factory/issues/218) part (c) does record the limit and the case | open, not blocking. Add a reference to #218 there |

No critical or important findings are open.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| PR #220 through `gh`: live body, head, checks, file list, the red commit's files | the body under review; it equals the handed `pr-body.md` | yes |
| CI runs 50980619300 and 50980619309: head, result, jobs | F1 (c) | yes |
| `ae-lexs/go-senior-level-handbook` at `010b9b9`: file list, README, commit | the licence claims | yes |
| `Makefile` and `ci.yaml` at `0fd589e` | the links on where the test runs | yes; `head/` holds the same lines |
| The body's links, fetched without signing in | whether they resolve | yes |
| Issues #149 and #218 | the opening note | yes, N1 |
| Issue #79; the bodies of PRs #217 and #219 | a search for a public source of the opening note | no |

## Raise the bar (not blocking)

Nothing beyond review 1's two items.

## Gate

- [ ] `review.md` committed on the PR head (as `docs/work/149/prep/review.md`)
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-21 | Re-check of PR #220's body after review 1 (F1). |
