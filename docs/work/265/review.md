---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#265
created: 2026-12-26
attempt: 1
verdict: pass
safety: []
findings:
  - {id: F1, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F2, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 265: review against the ticket

**Spec source:** issue #265. **Diff:** PR #268, `main...5f581985d04d1283428fc0cda4331893f18e5d9e` (base `58244be`).
**Reviewer:** fresh-context agent, 2026-12-26, given the handed set, plus read-only GitHub calls that its brief allowed (Read scope). **Attempt:** 1

**Verdict: pass.** I removed each of the seven behaviours again, on the head: each time a new test failed, and the unchanged code passed. No critical or important finding. The diff adds tests, a record and the pin; it changes no product code and weakens no check, so it doesn't make `main` worse.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, Done when, Decision, Scope and class. No separate test plan: the item is the tests. Enough for this change |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Three rows, all decided, 2026-12-26 |
| Definition of done: each item tagged and naming an artifact; Documents row present | Three checkable items, the first naming seven behaviours. Not tagged, and no Documents row; none is needed, since nothing documented changes |

**Grade:** usable as is.

## Diff stat

7 files, 286 insertions, 2 deletions. The handed set has no context packet, so "predicted" means named or implied by the spec.

| Area | Files | Inside the predicted set? |
|---|---|---|
| Go tests: `cmd/factory/fresh265_test.go` | 1 | yes |
| Shell tests: `build-commit.test.sh`, `pin-bump-report.test.sh` | 2 | yes |
| The pin: `factory.yaml` | 1 | yes, a file under `cmd/` changed |
| `docs/work/265` | 3 | yes, the record |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| none, a recorded exception in the PR body | `docs/work/265/red-1.log`: seven sections, one behaviour removed in each, a failing test in each | not applicable |

The exception holds: the code under test is already on `main`, so a commit with only the tests would be green. Item 3 of the spec asks for each test to fail with its behaviour removed, and the log shows that. Part of the log predates the final test file (F2).

## Claims checked against the diff

I ran every mutation below on a copy of the head, in the pinned Go container.

| Claim | Where it holds | Result |
|---|---|---|
| 1. `factory run`'s fetch is held | `TestRunRefusesAGoChangeTheCloneHasNotFetched`. Fails with `stale.Check` in place of `stale.FetchAndCheck`, and also with the fetch turned into a dry run | holds |
| 2. `preflight` getting the commit is held | `TestPreflightGetsTheCommit`. Fails without `Commit: commit`, and also when `preflight` ignores a stale result | holds |
| 3. `cmd` in `build-commit.sh` | "a change under cmd/: -dirty" fails | holds |
| 4. `go.sum` in `build-commit.sh` | "a new go.sum: -dirty" and "a new GO.SUM: -dirty" fail | holds |
| 5. The any-case match in `build-commit.sh` | "a new GO.SUM: -dirty" fails when `icase` is removed from all four paths | holds; one path only (F1) |
| 6. `github.event.before` as the report's base | "the report's base is the push's old tip" fails with `github.sha`. Swapping the head fails too | holds |
| 7. `continue-on-error` on the install step | "a failed make install stops a pull request, not the report on a push" fails | holds |
| The refusal is held in a worktree as `/factory-run` makes one | The fixture runs `git worktree add -b BRANCH DIR origin/main`, the command in `skills/factory-run/SKILL.md`; the `worktree` subtest fails under mutation 1 | holds |
| The new tests catch a wrong refusal too | Both Go tests first run a current binary and require that it isn't refused as stale | holds |
| `green-1.log`: the suites pass on the unchanged code | Mine: `cmd/factory` ok, `build-commit` 18 passed, `pin-bump-report` 15 passed, the same counts | holds |
| The tests are repeatable | The Go tests passed 15 times in shuffled order, and with `GIT_DIR` and `GIT_WORK_TREE` set to a wrong path | holds |
| "Tests only: no behaviour changes" | The only file outside tests and the record is `factory.yaml`: 0.35.9 to 0.35.10 | holds |
| Links in the PR body | All resolve; the public-artifact check is clean on the PR body, the spec and both logs | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | A test fails when any one of the seven is removed | The table above | yes |
| 2 | The refusal is held in a worktree and in a clone | Both subtests of `TestRunRefusesAGoChangeTheCloneHasNotFetched` | yes |
| 3 | Red, then green | `red-1.log`, `green-1.log`, and my own runs | yes; F2 on the log |
| D | Documents: none named | No behaviour, command or contract changes | yes |

The gate log handed over ends in `gate-check: PASS` for this head. All six checks passed on the head: `go`, `lint`, `pin-bump`, `test-linux`, `test-macos` and `gitleaks`.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | the gate run is marked "a local run, no link" |
| L3 Reading outside the handed set | listed, not relied on for a finding | Read scope |
| L4 Go that breaks a rule of the Go skill | no | The tests check the exit code and the message, not calls (G-TEST-1); package variables and the environment are put back after each test (G-TEST-4); `gh` is a working stand-in (G-TEST-5); each `//nolint` has its reason |
| L5 Terraform that breaks a rule of the Terraform skill | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | test-gap | **The any-case match is tested for one of its four paths.** In `scripts/build-commit.sh`, `icase` can be dropped from `cmd`, from `internal` or from `go.mod`, one at a time, and the suite stays green. Only `go.sum` is held | Three mutants, each `build-commit: 18 passed, 0 failed`: `:(top)cmd`, `:(top)internal`, `:(top)go.mod`. The fourth, `:(top)go.sum`, fails "a new GO.SUM: -dirty" | Open. The code is right, and removing the match as a whole is caught, which is what the spec asks. The Go check and `pin-bump-check.sh` have their own case tests. Fix: loop over `CMD/x.go`, `Internal/x.go` and `Go.mod`, as `pin-bump-check.test.sh` does |
| F2 | nice-to-have | claim-without-proof | **Section 2 of `red-1.log` wasn't made with the test file on the head.** It reports the failure at `fresh265_test.go:131`. On the head that line is a closing brace, and the same assertion is at line 133. The PR body gives the log as the red run of `5f58198` and doesn't say the file changed after it | `docs/work/265/red-1.log`, section 2; `cmd/factory/fresh265_test.go` lines 131 and 133. My run of the same mutation on the head fails at 133 with the same message | Open. The result is the same, so the claim is true; only the record is slightly old. The two extra lines may be the comment above the `run` call, but the handed set doesn't show it. Section 1's line, 101, matches the head |

No critical or important findings. No safety finding in the item's threat class (`mistakes`).

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Issue #265, body | Compare with `spec.md`: the same text, plus the changelog | no |
| PR #268: head, base, commit, check runs; the tip of `main` | Confirm the head, that its parent is the tip of `main`, and the checks | only for the note that the six checks passed |
| The links in the PR body | Lens L2: they resolve | no |

## Raise the bar (not blocking)

- **The report step's own condition has no test.** With `if: github.event_name == 'push'` changed to `'pull_request'` on the `make pin-bump-report` step, `pin-bump-report.test.sh` still passes (15 of 15), and a push to `main` would report nothing, without a sign. It isn't one of the spec's seven and the gap is already on `main`. The new `step` and `has` helpers make it one more line.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit: to check once it is committed

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Review attempt 1 of PR #268 against #265. |
