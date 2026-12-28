---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#289
created: 2026-12-28
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F4, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F5, severity: nice-to-have, kind: other, status: open}
---

# Work item 289: review against the ticket

**Spec source:** issue #289 and `docs/work/289/spec.md`. **Diff:** `main...c5b9e21c3a99f2214bf18152aeb3eb813f0f3ca4`; the pull request isn't open yet.
**Reviewer:** Claude, fresh context, 2026-12-28, given the spec, the issue, the PR body, the diff, the commit list and the head's tree. **Attempt:** 1

**Verdict: fail**, on F1 and F2. F1 is also worse than `main`. Neither is a safety finding by the definition in `stages/review.md`: branch protection, the deletion guard, the sandbox and the attempt cap are untouched.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, decisions, design, done-when, threat class and out of scope are there. No separate test or measurement plan; done-when 6 and 7 cover them |
| Decision section: every concern cited or answered; no needs-human-approval left | Yes: the issue's five questions are answered (orchestrator, 2026-12-28) |
| Definition of done: each item tagged and naming an artifact; Documents row present | Eight checkable items, untagged; item 8 is the documents |

**Grade:** usable as is. One gap: it covers a failure and a pass on two commits with the same code, not a second gate run on the same commit (F2).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Scripts | `scripts/macos-native.sh`, `scripts/macos-native-status.sh`, `scripts/merge-checks.sh`, `Makefile`, `factory.yaml` | yes |
| Go | `internal/mergeeligible`, `internal/run`, `cmd/factory/main.go` | yes |
| Tests | four shell suites, three Go test files | yes |
| Documents | `CONTRIBUTING.md`, `docs/ADOPTING.md`, `stages/`, `standards/hooks-and-checks.md`, `docs/work/289/` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `3528c6c` | `docs/work/289/red-1.log`: the tests of all three parts fail | yes (`c5b9e21` follows it) |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| The native run refuses another system, checksum or Go version, and fails on a failing test | `scripts/macos-native.sh` | holds. Run for real with the pinned archive on small modules: a passing test gives exit 0; a data race and a module with no packages give exit 1 |
| The pinned checksums are go.dev's | `Makefile` | holds: both equal go.dev's published list |
| The status is posted on the head, by the agent account, with the log's path and link | `scripts/macos-native-status.sh` | holds on fixtures with a stand-in `gh` |
| Nothing is posted for a log that is missing, cut short, or for other code | `judge`, and the stop at the first other change | holds. Also tried: `main` merged after the gate, a rebase, a change and its revert, a non-ASCII file name, a newline in a file name, a nested log, a `dirty-after` log |
| A failure wins over a pass on the same code | `scripts/macos-native-status.sh` | does not hold in three cases (F2) |
| A pending check that isn't required doesn't hold the merge; a pending required one does | `scripts/merge-checks.sh` `evaluate` | holds, also for a required name in two suites, one that never ran, and a head with no check runs |
| Any failed check holds the merge | the same | does not hold once the failed check is re-run (F1) |
| Execute's wait and verify are as before | `WaitChecks`, `merge-checks.sh` without the new option | holds; only the text of the summary's late note changed |
| `factory run --agent-merge` waits through `merge-eligible --wait` | `Exec.Merge` | holds. The branch is compared with `main` again after the wait (`current`), and the merge names the head |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | `make macos-native` refuses and fails as listed | suite, and the real runs above | yes |
| 2 | The gate runs it on the clean worktree | `factory.yaml`, `scripts/gate-check.sh` | yes by reading; the gate's own log was not part of this review |
| 3 | The status on the head, with path and link | suite | yes on fixtures; live still to do |
| 4 | A run that didn't start or finish never posts `success` | suite and extra fixtures | yes |
| 5 | Pending and failed checks at the merge | F1 | **no** |
| 6 | Each has a test that failed first | `docs/work/289/red-1.log` | yes, except the cases in F1 and F2 |
| 7 | Live: `failure` on a fixture pull request, `success` on this one | needs open pull requests | to do before the merge |
| 8 | Documents | all named ones are in the diff | they match the code except for F1, F2 and F4 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | one claim is wrong, not unlinked (F3) |
| L3 Reading outside the handed set | yes, listed under Read scope | F5 rests partly on one such source; the verdict doesn't |
| L4 Go that breaks a rule of the Go skill | no | `internal/mergeeligible`, `internal/run`, `cmd/factory`: no broken rule seen, no new goroutine or context, `go vet` clean |
| L5 Terraform that breaks a rule of the Terraform skill | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | **A check that failed no longer refuses the merge once it is re-run.** With `--required-only`, a check that isn't required, whose first attempt failed and whose re-run is queued, reads `pending (not required)`, exit 0, and `merge-eligible` says yes. `main` refuses it, first as pending and then, when the re-run passes, as FAILED-THEN-PASSED. So a failed `test-macos` can be merged over by re-running it. A commit status that failed and then went pending passes the same way. Done-when 5 ("so does any failed one") and these say otherwise: the PR body, `scripts/merge-checks.sh`'s header ("one that failed still fails"), `merge-eligible --help`, `stages/review.md`, `docs/ADOPTING.md` | `scripts/merge-checks.sh`: `read_checks` drops the earlier failures when the latest attempt is pending, and `evaluate` lets it by. Fixture: `test-macos` id 10 completed/failure, id 11 queued, same suite. With `--require gitleaks --required-only`: exit 0; with no option: exit 3. `merge-eligible` on the same shape: `merge-eligible: yes` | open. Let a check stay pending only when no earlier attempt failed, keeping the exception for a job cancelled in the runner queue (#200). Add the tests |
| F2 | important | fail-open | **`success` is posted although the branch holds a committed log of a native failure of the same code.** Three ways: (a) the gate is run again on the same commit, and its PASS log overwrites `gate-<C>.log`, the same file name; (b) the FAIL log is deleted, and a later commit with the same code passes; (c) the commit is amended with the same tree: the FAIL log is still in the head's tree, but its commit isn't on the first-parent line, so the log is never read. (a) is what an honest agent does with a flaky run. `standards/hooks-and-checks.md` says "a later pass on the same code doesn't hide it", and the script's header says "One failure posts `failure`, whatever else passed" | `scripts/macos-native-status.sh`: the loop over `rev-list --first-parent`, and `judge`, which reads only the head's tree. Three fixtures in the style of `scripts/tests/macos-native-status.test.sh`: each posts `success`, exit 0 | open. Judge every version of each `gate-<sha>.log` in the branch's history, and take the logs from the folder, not from the first-parent commits: each whose commit differs from the head only in the item's own files. Add the three tests. If a second run on one commit is meant to count, say so in the spec and both texts |
| F3 | nice-to-have | claim-without-proof | The PR body says "two tests of #207 held the old rule" and are replaced by one. The diff replaces one, `TestMergeRefusesUntilMacOSIsGreen`; the other two in that file stay | `internal/run/late207_test.go`, compared with `main` | open; fixed in the PR body, no commit needed |
| F4 | nice-to-have | docs-code-mismatch | "The caller's Go settings don't reach the run" is wider than the code, in two places: the header of `scripts/macos-native.sh` and `standards/hooks-and-checks.md`. `GOWORK`, `GORACE`, `GODEBUG` and others are not cleared. The two tried didn't turn a failure into a pass: a foreign `GOWORK` fails the run, and a race still fails with `GORACE=exitcode=0` | the `unset` line of `scripts/macos-native.sh` | open. Clear them too, or name the ones that are cleared |
| F5 | nice-to-have | other | Gate logs are now committed to a public repo. A gate log holds the machine's temp-folder paths on its suite lines, and `scripts/public-artifact-check.sh` fails on the one tried. That log had no person's email address and no home-folder path. Six logs already committed hold local paths too, so this isn't new in kind | `scripts/gate-check.sh` copies the targets' output as it is; `scripts/run-tests.sh` prints each suite's full path | open. Say in `stages/execute.md` that the log becomes public and is read before the commit, or print the suites' relative paths |

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| go.dev's published download list | To check the two pinned checksums | For the claim row; not for a finding or the verdict |
| One earlier gate log in the clone's git folder | To see what a committed gate log would show | F5 only |

## What was run, and what was not

**Run:** the suites `macos-native` (23 passed), `macos-native-status` (28), `merge-checks` (144), `merge-eligible` (56) and `late-checks-docs` (20); `go test` of `internal/mergeeligible`, and of `internal/run` for `Merge|Wait|EveryScript`; `go vet` of the three changed packages; `scripts/macos-native.sh` with the real archive on small modules; the public-artifact check on the PR body and `docs/work/289/`, clean, with a stand-in list of private names; and extra fixtures for F1, F2 and the cases in the claims table.

**Not run:** the gate, `make test`, the whole Go suite, lint, the nine mutants again, any write to GitHub, and the live checks of done-when 7. The public-artifact check with the real list of private names is still to run.

## Raise the bar (not blocking)

- Say what an agent does after a flaky native failure. By the written rule, a committed FAIL can only be cleared by changing code.
- `merge-eligible --wait` polls for up to 10 minutes even when the pull request was already refused, for example as a draft.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F1 and F2 are open
- [ ] Every document in the definition of done updated and matching the code: after F1, F2 and F4
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-28 | Review attempt 1 against #289. |
