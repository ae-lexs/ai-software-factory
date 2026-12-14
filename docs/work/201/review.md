---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#201
created: 2026-12-13
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: claim-without-proof, status: open}
  - {id: F3, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F4, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 201: review against the ticket

**Spec source:** issue #201 (the handed `spec.md`; parts (a) and (b); (c) follows the merge). **Diff:** PR #203, `origin/main...e2e694c` (the head merges main in).
**Reviewer:** fresh-context Claude reviewer, 2026-12-13, given only the handed set. **Attempt:** 2

## Review 1 findings

| Review 1 | Status on e2e694c | Evidence |
|---|---|---|
| F1 important fail-open (rebase/bisect moved) | fixed for rebase and bisect: `inProgress` reads `rebase-merge/head-name`, `rebase-apply/head-name`, `BISECT_START` in the common dir and `worktrees/*`; `TestAdvanceRefusesABranchInARebaseOrBisect` (4 subtests). One more instance of the same gap remains: F1 below (`rebase --update-refs`). | `exec.go` `inProgress`; my probes |
| F2 important claim-without-proof (go test line unlinked) | fixed: `(no link: run on the maintainer's machine; CI's go job ...)` | `pr-body.md` Verification |
| F3 nice-to-have test-gap (push between check and push) | open, stated in the PR body under "Not covered by a test"; carried as F3 | `pr-body.md` |
| F4 nice-to-have (misleading "would drop:" on merge-base error) | fixed: `c > 1` gives "can't tell whether ..." | `moveBranch`; `TestAdvanceNamesAHeadItCantCompare` (see F4 below) |
| F5 nice-to-have (deletion accepted) | fixed: `--name-status -z`, only `A`/`M` | `reviewCommitOnly`; `TestMergeRefusesAReviewCommitThatDeletes`; my probe: a type change `T` (review.md to a symlink) is refused |
| F6 nice-to-have (ADOPTING: checked out at head) | fixed: "(unless it is already at the new head)" | `docs/ADOPTING.md` §9 |
| F7 nice-to-have (test count) | fixed: 11 functions / 14 runs (attempt 1), 3 functions / 6 runs (attempt 2); both match `followup201_test.go` | `followup201_test.go` |

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Partly, as in review 1: a follow-up issue; findings stand for the problem, "Done when" for solution and test plan; threat class and appetite stated. |
| Decision section | The orchestrator ruling (`checks/orchestrator-ruling-on-141.md`) classes N1/N2 safety; nothing open. |
| Definition of done | Each item names its function and tests. No Documents row; the PR lists its documents. |

**Grade:** usable with the gaps above.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Go code | `internal/run/exec.go`, `run.go`, `cmd.go` | yes |
| Tests | `internal/run/followup201_test.go` (new), `run_test.go` (fake `Merge` signature) | yes |
| Docs | `stages/review.md`, `docs/design/DESIGN.md` §5.5, `docs/ADOPTING.md` §9, `docs/work/201/review.md` (review 1) | yes |
| Pin | `factory.yaml` 0.14.0 → 0.15.0 | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `903f9db` (attempt 1), `71d698b` (attempt 2), both linked | Only in the PR body (`<details>` for attempt 1; a prose list for attempt 2). No red log in the handed set. | Cannot be checked from the handed set (no `.git`). The body puts green at `bd4ba6f` and `81af065` after each red. |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| `commitReview` refuses when `origin/<br>` is not the reviewed head, nothing committed or pushed | fetch, `rev-parse --verify origin/<br>^{commit}`, compare, return before checkout | holds; `TestReviewRefusedWhenTheBranchMovedDuringTheReview` |
| Commits on the reviewed head, pushes without force | `checkout --detach <reviewed>`; unforced push | holds by reading; no PR test for the race (F3) |
| `Merge` refuses unless tip == review commit, one parent == reviewed, only A/M of `docs/work/<id>/review(-k)?.md` | `reviewCommitOnly`, called before the merge rules and `gh pr merge` | holds. Parse: empty diff → one empty field → refused; odd counts refused; `T` refused (probe); no `C`/`R` with `--no-renames` and no `-C`. A mode-only change to `review.md` is accepted (probe; raise the bar). |
| `--match-head-commit` kept | `Merge` | holds |
| The loop keeps the reviewed head | `run.go` `reviewed := head` before `Review`; `Merge(it, reviewed, head)`; a `Merge` error parks before `Advance` | holds |
| Missing → created; at head → left; FF by `is-ancestor` + `update-ref ref head old` | `moveBranch` | holds; tests |
| A branch checked out in any worktree is never moved, naming the worktree | `worktree list --porcelain` exact `branch refs/heads/<br>` line | holds; also during `git am` (stays attached, probe `TestProbeAm`) |
| A branch a worktree is rebasing or bisecting is never moved; unreadable state file refuses | `inProgress` | holds: worktree and main checkout (tests); a stale worktree git dir left mid-rebase is refused (fail-closed; probe); exact match, so `fix/7` and `fix/7-x-y` don't block `fix/7-x` (probe); `BISECT_START` holding a full ref refused (probe); a state path that can't be read (a directory) refuses (probe; root container, so EACCES argued only by the same `rerr != nil` branch). Non-git dir: `rev-parse` exit 128 refuses. **Does not hold** for a branch in another rebase's `update-refs` list (F1). |
| `merge-base` error is its own refusal | `c > 1` case | holds |
| A refusal stops `manifest.sh advance` / `gh pr merge` | `Advance` returns before `manifest.sh`; `Merge` returns before `gh`; tests check both records | holds |
| Pin 0.15.0 | `factory.yaml`; CI `pin-bump` passed | holds |
| `go test -race ./internal/run` passes | my run in the pinned container: `ok` (`out/probe-r2.log`); CI `go` on e2e694c passed | holds |
| Gate PASS on 81af065 | the handed gate log is for e2e694c (PASS); 81af065's gate log is not handed | e2e694c holds; 81af065 not checkable here (body says local artifact) |
| CI | `checks/merge-checks-e2e694c.log` 6/6. `merge-checks-81af065.log`: `go` FAILED-THEN-PASSED on `TestWatchdogKillsGroup` (`internal/runattempt`, not in this diff; flake #191) | holds |
| Review-1 links in the PR body | `[review 1]("+B+"/docs/work/201/review.md)` and the Documents row link the same broken target | does not hold (F2) |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| a1 | `commitReview` on the reviewed head; refusal; no-force push | `commitReview` | yes |
| a2 | `Merge` takes reviewed; three conditions; `--match-head-commit` | `Merge`, `reviewCommitOnly` | yes |
| a3 | Tests: push during review; commit on top; other path; happy path | `followup201_test.go` | yes |
| b1 | Create; FF via `is-ancestor` + CAS `update-ref`; never `branch -f`; refuse naming commits | `moveBranch` | yes |
| b2 | A branch checked out in any worktree never moved; at head passes; else refuse naming the worktree | `moveBranch`, `inProgress` | partly (F1: `update-refs`) |
| b3 | Tests: missing, behind, diverged, checked-out behind, checked-out at head | `followup201_test.go` | yes |
| (c) | Real run | after merge | n/a |
| D | `stages/review.md`, DESIGN §5.5, ADOPTING §9, `run --help` | match the code; `run --help` omits the rebase/bisect refusal (F5) | yes, with F5 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | none in the diff |
| L2 A PR claim without a link to its source | yes | `pr-body.md` lines 28 and 54: `("+B+"/docs/work/201/review.md)`, an unexpanded placeholder, not a resolvable link (F2) |
| L3 Reading outside the handed set | no | handed set only |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | `moveBranch` moves a branch that another rebase in the clone will update: `git rebase --update-refs` (or `rebase.updateRefs=true`) lists it in `rebase-merge/update-refs`, which `inProgress` doesn't read. `git branch -f`, the command replaced, refused it ("cannot force update the branch 'fix/7-x' used by worktree"); `moveBranch` returned nil and moved it, and the rest of the rebase then failed to update that ref. Same gap as review 1 F1 (a branch git counts as in use, re-implemented by hand). **Safety: no** (the move is a fast-forward; the user's rewritten commits stay on the stacked branch; git fails loudly). **In class: yes** (honest person with stacked branches). Fix that covers every case git knows: before the CAS, run git's own in-use check with a no-op `git branch -f <br> <old>` (probe: refused for checked out, rebase in a worktree, bisect and update-refs; passes when free), or read `update-refs` too, and add a test. | `out/run/internal/run/probe201r2_test.go` `TestProbeUpdateRefs` (`out/probe-r2-updaterefs.log`); `probe201r2b_test.go` `TestProbeNoopBranchF` (`out/probe-r2-noop.log`) | open |
| F2 | important (lens L2) | claim-without-proof | The PR body links review 1 as `("+B+"/docs/work/201/review.md)` twice (Red first, attempt 2; Documents table). An unexpanded placeholder: the claims "F1 important fail-open, not safety" and "Review 1 (FAIL)" have no working link. `public-artifact-check` (link-check.txt) checks secrets/paths, not targets. **Safety: no. In class: n/a.** Fixable in the PR body with no new commit (`stages/review.md`, rule for findings fixable with no commit). | `pr-body.md:28`, `pr-body.md:54` | open |
| F3 | nice-to-have | test-gap | Carried from review 1 F3: no PR test for a push between `commitReview`'s tip check and its unforced push. Disclosed in the body; review 1's probe showed git rejects it. **Safety: no. In class: yes.** | `pr-body.md` Verification | open |
| F4 | nice-to-have | test-gap | `TestAdvanceNamesAHeadItCantCompare` only asserts the error lacks "would drop"; any error passes (e.g. an earlier failure). Assert "can't tell" instead. **Safety: no.** | `followup201_test.go:341` | open |
| F5 | nice-to-have | docs-code-mismatch | `run --help` (`cmd.go`) says a move "of a branch checked out in a worktree" is refused, but not one being rebased or bisected; ADOPTING §9 says both. **Safety: no.** | `internal/run/cmd.go` | open |

## Read scope

Only the handed set. Tests ran in the pinned Go container on a copy under `out/run` (git 2.47.3), with probe tests added there.

## Raise the bar (not blocking)

- `reviewCommitOnly` accepts a mode-only change to `review.md` (status `M`, probe `TestProbeTypeAndModeChange`); `commitReview` never makes one. Harmless; `--diff-filter` plus a mode check would match exactly what `commitReview` produces.
- From review 1, still applicable: the `origin/<br>` reads depend on the fetch refspec (`FETCH_HEAD` or `ls-remote` would not); `br` from the manifest could be checked with `git check-ref-format --branch`.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1, F2 open)
- [x] Every document in the definition of done updated and matching the code (F5 nuance)
- [x] Head green: `checks/merge-checks-e2e694c.log` (6 passed)

**Verdict: FAIL** (F1 and F2 important, open; neither is safety, so neither blocks under the landing condition from attempt 2 on).

## Changelog

| Date | Change |
|---|---|
| 2026-12-13 | Review attempt 2 of PR #203 against #201. |
