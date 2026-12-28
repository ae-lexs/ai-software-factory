---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#289
created: 2026-12-28
attempt: 2
verdict: pass
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: important, kind: fail-open, status: fixed}
  - {id: F3, severity: nice-to-have, kind: claim-without-proof, status: fixed}
  - {id: F4, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F5, severity: nice-to-have, kind: other, status: fixed}
  - {id: N1, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N2, severity: nice-to-have, kind: other, status: open}
  - {id: N3, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 289: review against the ticket

**Spec source:** issue #289 and `docs/work/289/spec.md`. **Diff:** `main...329094982f78998cfd8feb6e3da34851a769c571`; the pull request isn't open yet.
**Reviewer:** Claude, fresh context, 2026-12-28, given the spec, the issue, the PR body, review 1, the diff, the changes since review 1, the commit list and the head's tree. The review was done on `a4f88df` and then extended to `3290949`, one commit later, in the same context (see **The last commit**). **Attempt:** 2

**Verdict: pass.** F1 to F5 are fixed. The three new findings are nice-to-have. The last commit adds none.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, decisions, design, done-when, threat class and out of scope. No separate test or measurement plan; done-when 6 and 7 cover them |
| Decision section: every concern cited or answered; no needs-human-approval left | Yes: the issue's five questions are answered |
| Definition of done: each item tagged and naming an artifact; Documents row present | Eight checkable items, untagged; item 8 is the documents |

**Grade:** usable as is. It now covers a second gate run on the same commit, the gap review 1 named.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Scripts | `scripts/macos-native.sh`, `scripts/macos-native-status.sh`, `scripts/merge-checks.sh`, `Makefile`, `factory.yaml` | yes |
| Go | `internal/mergeeligible`, `internal/run`, `cmd/factory/main.go` | yes |
| Tests | five shell suites, three Go test files | yes; `scripts/tests/tmp.test.sh` came with the last commit |
| Documents | `CONTRIBUTING.md`, `docs/ADOPTING.md`, `stages/`, `standards/hooks-and-checks.md`, `docs/work/289/` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the implementation commit? |
|---|---|---|
| `3528c6c` | `docs/work/289/red-1.log`: the tests of all three parts fail | yes (`c5b9e21`) |
| `221b510` | `docs/work/289/red-2.log`: ten tests for F1, F2 and F4 fail on `c5b9e21` | yes (`a4f88df`) |

## Review 1's findings

| # | Result | How it was checked |
|---|---|---|
| F1 | fixed | `test-macos` failed, its re-run queued: `main` exits 3, `c5b9e21` with `--required-only` exits 0, this head exits 3 and says an earlier attempt failed. Same for a commit status, and for a job cancelled while it ran. A job cancelled in the runner queue may still wait (#200) |
| F2 | fixed | The log overwritten on the same commit, deleted, and left behind by an amend: `c5b9e21` posts `success` for each, this head posts `failure`. Also `failure`: the log renamed, a failure only a merge commit holds, a change and its revert, 150 later versions |
| F3 | fixed | The PR body says one test of #207, as the diff does |
| F4 | fixed | Every exported `GO*` variable is unset. Tried with bash 3.2: seven variables, one holding a newline, and none at all. Both texts match |
| F5 | fixed | `stages/execute.md` says that the log becomes public and is read before the commit |

## The last commit (`a4f88df` to `3290949`)

A gate run failed in `scripts/tests/tmp.test.sh`, which wants one target, run with a temp command that fails, for each script that sources `scripts/lib/tmp.sh`. This review had not run that suite on `a4f88df`. The commit adds the two targets, writes the `source` line in the form the suite looks for, and moves `tmp_dir` and its cleanup trap in `scripts/macos-native-status.sh` ahead of the GitHub reads.

| Question | Result |
|---|---|
| Does the move change a guarantee? | No. Nothing between the old place and the new one uses the folder, and the trap is still on the line after `tmp_dir`. A failing temp command now stops the script before any call to GitHub; before, it called `gh` first. The status suite and the extra fixtures give the same results as on `a4f88df` |
| Do the two targets exercise the scripts? | Yes. With a failing temp command, and stand-ins that record `gh`, `curl` and `tar`, each script reaches its own `tmp_dir`, says `tmp: FAILED CLOSED`, exits 2, calls none of the three and leaves the folder as it was. The status script of `a4f88df`, run the same way, calls `gh` and never reaches the helper, so its target tests the move too |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| A run that failed, didn't finish or wasn't for this code never posts `success` | `scripts/macos-native-status.sh` | holds in a full clone with git's default settings; two exceptions in N1. Also tried: a mode change after the gate, coloured git output, other git settings, a run from a subfolder and from a second worktree |
| A pending check that isn't required doesn't hold the merge; a required or failed one does | `scripts/merge-checks.sh` | holds: 220 random sets of checks gave the exit code that a separate model of the rule gives |
| Without `--required-only` the script is as on `main` | the same | holds: on the same 220 sets with four option lists each, the output, exit code and job reads are identical, except the reworded late note |
| `merge-eligible` passes `--required-only`, and `--wait` when asked | `internal/mergeeligible` | holds |
| `factory run --agent-merge` leaves the checks to `merge-eligible --wait` | `internal/run`, `Exec.Merge` | holds by reading; the merge still names the head |

**Worse than `main`?** No. The one case `main` refuses that this lets through is a check that isn't required and is pending with no earlier failure, which is the decision of 2026-12-28.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | `make macos-native` refuses and fails as listed | `scripts/tests/macos-native.test.sh` | yes |
| 2 | The gate runs it on the clean worktree | `factory.yaml`, `scripts/gate-check.sh` | yes by reading; the gate was still running |
| 3 | The status on the head, with path and link | suite | yes on fixtures; live still to do |
| 4 | A run that didn't start or finish never posts `success` | suite and extra fixtures | yes |
| 5 | Pending and failed checks at the merge | suite and extra fixtures | yes |
| 6 | Each has a test that failed first | `red-1.log`, `red-2.log` | yes |
| 7 | Live: `failure` on a fixture pull request, `success` on this one | needs open pull requests | to do before the merge |
| 8 | Documents | `CONTRIBUTING.md`, `docs/ADOPTING.md`, `stages/`, `standards/hooks-and-checks.md`, help texts | yes; they match the code, except the exit code in N3 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | links or file names throughout |
| L3 Reading outside the handed set | no | only the handed set |
| L4 Go that breaks a rule of the Go skill | no | no broken rule seen in the changed Go, by reading; `go vet` and lint not run here |
| L5 Terraform that breaks a rule of the Terraform skill | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1-F5 | as in review 1 | as in review 1 | See the table above | See the table above | fixed |
| N1 | nice-to-have | fail-open | **Two set-ups hide a committed failure, and `success` is posted.** (a) A shallow clone whose cut history held the failed log. (b) The git setting `log.diffMerges=off`, for a failed log that only a merge commit's own content holds. Both are unlikely: `scripts/gate-check.sh` refuses a shallow clone, so the clone that ran the gate isn't one, and (b) needs an unusual setting and an unusual merge | `scripts/macos-native-status.sh`, the `git log ... -m` call. (a): commit a FAIL log, delete it, commit a PASS log for the deleting commit, clone with `--depth 2`: exit 0, `success`; the full clone gives `failure` | open. Refuse a shallow clone as `gate-check.sh` does, and write `--diff-merges=separate` for `-m` |
| N2 | nice-to-have | other | **A failed log whose commit is lost blocks the item's later pull requests.** The squash merge brings the log to `main` but not its commit. In a clone without that commit, a second pull request of the same item gets no status (exit 2). The message says to fetch it, which can't work for a commit that was never pushed, such as one amended away. It fails closed | `scripts/macos-native-status.sh`, the `cat-file -e` check. Fixture: `main` holds a FAIL log for an unknown commit; a new branch with its own PASS log: exit 2 | open. Skip log versions that `origin/main` already holds, or say in `stages/execute.md` that a person decides |
| N3 | nice-to-have | docs-code-mismatch | **A gate commit with no `factory.yaml` ends the script with exit 128 and no message.** The header promises exit 2 with a reason. Nothing is posted, and `gate-check.sh` writes no log for such a commit unless its targets are given by hand | `scripts/macos-native-status.sh`, the `targets=` line: `git show` fails and `pipefail` ends the script | open. Add a `die` or a `note` on that line |

No critical or important findings.

## Read scope

Only the handed set.

## What was run, and what was not

**Run:** the suites `macos-native` (23 passed), `macos-native-status` (34), `merge-checks` (151) and `merge-eligible` (56), on `a4f88df`; on `3290949`, `tmp` (105 passed, 59 targets) and `macos-native-status` (34) again, with the extra status fixtures and the two new targets by hand; `go test ./internal/mergeeligible`; extra fixtures for F1, F2 and the new findings, F1 and F2 also on `c5b9e21`; the `GO*` loop under bash 3.2; `scripts/merge-checks.sh` against `main`'s and against a model, on random fixtures.

**Not run:** the other suites again on `3290949`, whose code they test is unchanged; the gate, `make test`, the whole Go suite, the tests of `internal/run`, `go vet`, lint, the mutants, the real Go archive, the checksums against go.dev (review 1 did both), the public-artifact check, any write to GitHub, and the live checks of done-when 7.

## Raise the bar (not blocking)

- `scripts/macos-native.sh` exits 2 when nothing was run, for example when the download fails. The gate logs that as `FAIL ... macos-native`, so once committed it counts as a failure of the code. A separate last line would tell the two apart.
- `merge-eligible --wait` still polls for up to 10 minutes when the pull request was already refused (review 1).

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code (N3 is nice-to-have)
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-28 | Review attempt 2 against #289. |
