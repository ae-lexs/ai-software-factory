---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#201
created: 2026-12-13
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: claim-without-proof, status: open}
  - {id: F3, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: other, status: open}
  - {id: F6, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F7, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 201: review against the ticket

**Spec source:** issue #201 (follow-up of #141; the handed `spec.md`). **Diff:** PR #203, `origin/main...2d08ff0`.
**Reviewer:** fresh-context Claude reviewer, 2026-12-13. It was given only the handed set (spec, PR body, diff, head tree, checks). **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Partly. It is a follow-up issue: the two findings stand in for the problem, "Done when" (a)/(b)/(c) is the solution and test plan, and the threat class and appetite are stated. There is no measurement plan, which a follow-up doesn't need. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | The orchestrator's ruling (`checks/orchestrator-ruling-on-141.md`) classes N1 and N2 as safety. Nothing is left open. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Each item names its function and its tests. There is no Documents row; the PR lists the documents it changed itself. |

**Grade:** usable with the gaps above.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Go code | `internal/run/exec.go` (+106/-9), `run.go` (+5/-3), `cmd.go` (+9/-4) | yes |
| Tests | `internal/run/followup201_test.go` (new, 296 lines), `run_test.go` (fake `Merge` signature) | yes |
| Docs | `stages/review.md`, `docs/design/DESIGN.md` §5.5, `docs/ADOPTING.md` §9 | yes |
| Pin | `factory.yaml` 0.14.0 → 0.15.0 | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `903f9db` (linked in the PR body) | Only in the PR body's `<details>`: 7 tests fail. There is no red log in the handed set. | Cannot be checked from the handed set (no git history). The PR body puts green at `bd4ba6f`, after the red commit. |

## Claims checked against the diff

| Ticket / PR claim | Where it holds | Result |
|---|---|---|
| `commitReview` takes the reviewed head and refuses when `origin/<branch>` is not that head, writing and pushing nothing | `exec.go` `commitReview`: fetch, `rev-parse origin/<br>`, compare with `reviewed`, return before checkout/commit/push | holds; `TestReviewRefusedWhenTheBranchMovedDuringTheReview` |
| It commits on the reviewed head and pushes without force, so a push that lands meanwhile is rejected | `git checkout --detach <reviewed>`; `push origin HEAD:refs/heads/<br>` with no `+` and no `--force` | holds by reading it, and by probe `TestProbePushAfterCheckRejected` (a stale tracking ref passes the check, then the push is rejected as non-fast-forward and origin keeps the other commit). No test in the PR covers it (F3). |
| `Merge` takes the reviewed head and refuses unless origin's head is the review commit, its one parent is the reviewed head, and it changes only `docs/work/<id>/review*.md` | `reviewCommitOnly`: tip == head; `rev-list --parents -n 1` gives exactly 2 fields and `f[1]==reviewed`; `diff --no-renames --name-only` against an anchored regex | holds. Probes: id 70, a path with a newline, a path with a quote, `review.md/x`, `review-1.mdx` and an empty commit are all refused. A second review (the `review-1.md` add plus the `review.md` change) is accepted (`TestProbeSecondReviewRenameAccepted`). |
| `--match-head-commit` kept | `Merge`, the last call: `gh pr merge … --match-head-commit head` | holds. A push between `reviewCommitOnly` and the merge is refused by GitHub. |
| The loop keeps the reviewed head and passes it | `run.go` sets `reviewed := head` before `Review` in each review pass, and calls `Merge(it, reviewed, head)` | holds. An item that enters at review gets `head` from `Head()` (origin's tip), so reviewed = the folder's `--head`. A retry after a FAIL sets `reviewed` again on the next review pass. When the reviewer reports an empty session (no error, no commit), head == reviewed, and `Merge` refuses because head's parent is not head itself. When `Review` errs, the item parks. |
| `Advance` creates a missing branch | `moveBranch`: `rev-parse --verify -q` exits 1, then `git branch --no-track` | holds; `TestAdvanceCreatesAMissingBranch` |
| Fast-forward only, by compare-and-swap, never `branch -f` | `merge-base --is-ancestor old head`, then `update-ref ref head old` | holds; also with packed refs (`TestProbeMoveBranchPacked`) |
| A move that would drop commits is refused and names them | `git log --oneline head..old` in the error | holds; `TestAdvanceRefusesToDropAnUnpushedCommit`. The message is wrong when `is-ancestor` errs (F4). |
| A branch checked out in any worktree is never moved | `worktree list --porcelain`, exact `branch refs/heads/<br>` line | holds for ordinary checkouts, a second worktree, a path with a space, and `fix/7-xy`/`fix/7` prefixes (probes). Does **not** hold for a worktree that is rebasing (or bisecting) the branch (F1). |
| Pin bumped | `factory.yaml` 0.15.0; CI `pin-bump` passed (`checks/merge-checks-2d08ff0.log`) | holds |
| `go test -race ./internal/run` passes | My run in the pinned container on a copy: `ok … internal/run`; CI `go`, `test-linux` and `test-macos` passed | holds, but the PR body gives no link (F2) |
| "15 new tests … 7 of 15 fail" | `followup201_test.go` has 11 test functions and 3 subtests, 14 runs counted either way | does not match (F7) |
| Gate PASS on `2d08ff0` | `checks/gate-2d08ff0….log`, last line `gate-check: PASS 2d08ff0…` | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| a1 | `commitReview` on the reviewed head, refusal, no-force push | `exec.go` `commitReview` | yes |
| a2 | `Merge` takes reviewed; three conditions; keeps `--match-head-commit` | `exec.go` `Merge`, `reviewCommitOnly` | yes |
| a3 | Tests: push during the review refused; commit on top refused; other path refused; happy path merges | `followup201_test.go` (4 tests plus subtests) | yes |
| b1 | Creates a missing branch; fast-forward via `is-ancestor` plus `update-ref` CAS; never `branch -f`; refuses and names the commits | `moveBranch` | yes |
| b2 | A branch checked out in any worktree is never moved; at head, nothing to do; otherwise refuse, naming the worktree | `moveBranch` worktree loop | partly (F1: a worktree that is rebasing) |
| b3 | Tests: missing, behind, diverged, checked out and behind, checked out at head | `followup201_test.go` (6 tests) | yes |
| (c) | A real run | out of scope for this PR | n/a |
| D | Documents: `stages/review.md`, DESIGN §5.5, ADOPTING §9, `run --help` (`cmd.go`) | each matches the code, except one nuance in ADOPTING (F6) | yes, with F6 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | yes | `pr-body.md` Verification: "`go test -race ./internal/run` passes in the pinned Go container" has no link and no `(no link: reason)` (F2) |
| L3 Reading outside the handed set | no | Only the handed set |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | `moveBranch` moves a branch that a worktree of the clone is **rebasing** (the same holds for bisect). During a rebase, `git worktree list --porcelain` shows that worktree as `detached`, so the check misses it. `git branch -f`, the command this PR replaces, refused this case ("cannot force update the branch … used by worktree"). Then `git rebase --continue` fails with `cannot lock ref … is at <head> but expected <orig>`, and the user's mid-rebase commit sits only on the worktree's detached HEAD, on no branch. The DoD says a branch checked out in any worktree is never moved, and git counts a rebasing branch as checked out. **Safety: no.** Nothing is dropped from a ref; the work stays on that HEAD and in its reflog, and git reports the failure loudly. **In class: yes** (an honest person mid-rebase in the clone). Fix: also refuse when any worktree's git dir has `rebase-merge/head-name`, `rebase-apply/head-name` or `BISECT_START` naming `<br>`, and add a test. | Probes `TestProbeMidRebase` and `TestProbeMidRebaseWithLocalWork` (`out/run/internal/run/probe201_test.go`, `probe201b_test.go`; output in `out/probe.log`, `out/probe2.log`) | open |
| F2 | important (per lens L2) | claim-without-proof | The PR body's Verification line "`go test -race ./internal/run` passes in the pinned Go container" has no link and no `(no link: reason)`. The claim is true: my run passed, and CI `go` passed. | `pr-body.md` Verification; `checks/merge-checks-2d08ff0.log` | open. Fix: link the CI run, or add a no-link reason as the Gate line does. **Safety: no. In class: n/a.** |
| F3 | nice-to-have | test-gap | DoD (a) says "a push that lands meanwhile is rejected, not overwritten". No PR test covers a push between the tip check and the push. All of the PR's tests push before `commitReview` runs. | My probe `TestProbePushAfterCheckRejected` shows the guard holds. | open. **Safety: no** (the guard works). **In class: yes.** |
| F4 | nice-to-have | other | In `moveBranch`, when `merge-base --is-ancestor` exits with anything other than 1 (for example 128, head not in the clone), the code reports "is not a fast-forward; it would drop: " with an empty list. It fails closed, but the message is misleading. | `TestProbeHeadMissingObject` | open. **Safety: no.** |
| F5 | nice-to-have | other | `reviewCommitOnly` accepts a commit on the reviewed head that **deletes** an earlier `review-<k>.md`, because `--name-only` lists deletions too. No code is merged unreviewed and the history keeps the file, but `commitReview` never makes such a commit. Use `--diff-filter=AM` (refuse D/T) to accept only what `commitReview` produces. | `TestProbeDeletionOfEarlierReview` (Merge returns nil) | open. **Safety: no** (no guard got around; the content is review records only). **In class: yes.** |
| F6 | nice-to-have | docs-code-mismatch | ADOPTING §9 says "a branch you have checked out … is never moved, and the item parks". A checked-out branch already at the head passes and the item does not park (by design, DoD b). | `docs/ADOPTING.md:228`; `moveBranch` `old == head` returns nil | open. **Safety: no.** |
| F7 | nice-to-have | claim-without-proof | The PR body says "15 new tests … 7 of 15 fail". The head has 11 test functions and 3 subtests, 14 runs either way, and the handed set has no red log to check the count against. | `followup201_test.go`; `pr-body.md` Red first | open. **Safety: no.** |

## Read scope

Only the handed set. I ran the pinned Go container on a copy under `out/run` and added probe tests there.

## Raise the bar (not blocking)

- `commitReview` and `reviewCommitOnly` read `origin/<br>` after a `git fetch origin <br>`. That depends on the remote's fetch refspec covering `<br>`. Checking the tip against `FETCH_HEAD`, or `git ls-remote`, would not depend on clone config. The no-force push and `--match-head-commit` cover this today (probe).
- `moveBranch` could pass `--` / `git check-ref-format --branch` on `br`, which comes from the manifest. This predates the PR; `branch -f` had the same exposure.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1 and F2 are open)
- [x] Every document in the definition of done updated and matching the code (F6 nuance only)
- [x] Head green: `checks/merge-checks-2d08ff0.log` (6 passed)

**Verdict: FAIL** (F1 and F2 important, open; neither is safety).

## Changelog

| Date | Change |
|---|---|
| 2026-12-13 | Review attempt 1 of PR #203 against #201. |
