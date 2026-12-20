---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#204
created: 2026-12-20
findings:
  - {id: F1, severity: important, kind: other, status: open}
  - {id: F2, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F3, severity: nice-to-have, kind: fail-open, status: open}
---

# Work item 204: review against the ticket

**Spec source:** issue #204 (the ticket's Problem, Done when 1-5, Not in scope). **Diff:** PR #205, `main...f95e968f19102dcb1e9faf916438146a38671450` (main `b40def0`).
**Reviewer:** fresh-context Claude reviewer child, 2026-12-20, the handed set only (spec/issue.md, pr-body.md, diff.patch, head/, checks/, contracts/, deny.txt). **Attempt:** 1

**Verdict: FAIL.** One important finding (F1): the ticket's own problem, execute can't pass under `factory run` in RMP or the fixture, is moved one step later, not removed. No critical finding. No safety finding in the threat class (`mistakes`): every new path fails closed.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Partly: Problem (with the reproduction and the contract it should follow), Done when, Not in scope. No separate decision, test-plan or measurement section; Done when 2, 3 and 5 stand in for the test plan ("Red first"). Adequate for a bug of this size |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | No decision section; nothing open. The one gap (gate targets read from the target repo's own `factory.yaml`) is recorded as Not in scope |
| Definition of done: each item tagged and naming an artifact; Documents row present | Items name artifacts (`scripts/manifest.sh`, `factory iteration`, `factory run`, `factory.yaml`); item 5 is the Documents row (`stages/execute.md`, iteration's help, ADOPTING §9). Items are not tagged pre/post-merge; all read as pre-merge |

**Grade:** usable with the gaps above. One spec gap matters for F1: Done when 3 says only that `factory run` doesn't run gate-check; it doesn't say that the run must then get the item from execute to review. The Problem paragraph does ("execute can't pass in any repo but the factory"), so F1 is judged against the Problem.

## Diff stat

`diff.patch`: 12 files.

| Area | Files | Inside the predicted set? |
|---|---|---|
| Shell rule | `scripts/manifest.sh` (`needs_gate_log`, the `needs-gate-log` op, advance refactor) | yes (Done when 1) |
| Shell tests | `scripts/tests/gate-check-advance.test.sh` (#204 section) | yes |
| Iteration | `internal/iteration/iteration.go` (`Checks.NeedsGateLog`, `Exec.NeedsGateLog`, gate-pass, help), `exec_test.go`, `iteration_test.go` | yes (Done when 2) |
| Run | `internal/run/exec.go` (`Exec.Gate`), `cmd.go` (help), `gate204_test.go` (new), `review1_test.go` (stub `manifest.sh`) | yes (Done when 3); the `review1_test.go` stub is a recorded exception in the PR body, adds only, removes nothing |
| Config | `factory.yaml` (fixture entry, pin 0.18.0 to 0.19.0) | yes (Done when 4, 5) |
| Docs | `stages/execute.md`, `docs/ADOPTING.md` | yes (Done when 5) |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `15398e0` (rebased `a4a7c04`) | `checks/red-execute-1.log`: `TestExecNeedsGateLog`, `TestPredicates` (the new row gives `next=retry` on `gate:no-log`), `TestGatePassNeedsGateLog`, `TestGateOnlyWhereAGateLogIsNeeded` fail; 6 `#204` shell cases fail with "manifest.sh has no needs-gate-log" (33 passed, 6 failed) | yes per the PR body (green `7e4ad26`/`3b42d96`, docs `aa69465`/`f95e968`); commit order not checkable here (no `.git` in `head/`), the log's content matches a red-before-green commit |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| DW1: `needs-gate-log` gives manifest.sh's own rule; exit 0 direct-push or `gate` key; 1 pull-request no `gate`; 2 can't tell (unreadable, not listed, other mode, non-canonical) | `scripts/manifest.sh` `needs_gate_log` (head lines 227-246): `merge_mode` empty or other value is 2; `has_gate` 0/1/2 mapped to 0/1/2. Tests: factory 0, RMP 1, fixture 1, unlisted 2, direct-push no gate 0, `factory.yaml` missing 2, comment line 2 naming `factory.yaml:<n>`, manifest unchanged, extra argument 2 | holds, except the argument form (F2): `MANIFEST`, not `OWNER/REPO` |
| DW1: `advance` uses the same function | `scripts/manifest.sh` advance (head lines 457-465): `needs_gate_log "$(get repo)" \|\| ng=$?`; 0 sets `needlog=1`, 1 none, other exit 2 "stage not advanced". The two refusal reasons now come from the function; the old trailing "; stage not advanced" is a separate line (as the PR body says) | holds |
| DW2: gate-pass holds with no log on exit 1, fails closed on exit 2, unchanged on exit 0 | `internal/iteration/iteration.go` `observe` gate-pass: `NeedsGateLog(f.manifest)` first; error returns an error (exit 3 refused, no `next=`); `!need` skips `Gate`; `need` calls `Gate` as before. `Exec.NeedsGateLog`: only `ExitCode()==1` is false; 0 true; any other exit, a missing script or an exec error is an error carrying stderr. Tests: `TestExecNeedsGateLog` (0, 1, 2, 3, 127, no script), `TestGatePassNeedsGateLog` (no Gate call, the item's manifest passed, error never logs a pass, need=true calls Gate once), `TestPredicates` new row | holds |
| DW3: `factory run` doesn't run gate-check where no log is needed | `internal/run/exec.go` `Exec.Gate`: exit 1 returns nil before gate-check; exit 0 runs gate-check as before; other exit or exec error is an error, gate-check not run. `TestGateOnlyWhereAGateLogIsNeeded` (0, 1, 2, 127) | holds. Note: `run.go` line 310 discards `Gate`'s error (`_ = l.env.Gate(it, head)`, unchanged); a needs-gate-log exit 2 then resurfaces as `factory iteration`'s refusal and the item parks: closed |
| DW4: fixture entry, `merge: pull-request`, `standards:`, no `gate` | `factory.yaml` lines 57-65; `has_gate` reads it in canonical form (the trailing comments are on value lines); the shell test asserts fixture 1 against the real file | holds |
| DW5: docs say the same; pin bumped | `stages/execute.md` Gate bullet; `iteration` help; `run` help (`cmd.go`); `manifest.sh` usage; ADOPTING §9 (the `factory run` paragraph is in "## 9."); pin `0.19.0` (CI `pin-bump` passed, `checks/merge-checks-f95e968.log`) | holds |
| Problem: under `factory run`, execute can pass in RMP and the fixture | `internal/run/run.go` 310-322 then `Exec.Advance` (`exec.go` 716-734) | **does not hold** (F1) |
| Rebase: #207's late checks intact (CI with `--late` at execute only; the merge waits for every check) | `iteration.go` 636-641: `late` only when `f.stage == "execute"`; `Exec.CI` passes `--late NAME`. `run/exec.go` `WaitChecks` reads `stages.execute.late_checks` (error on a read it can't make); `Merge` calls `waitChecks(head, nil)` then `merge-checks.sh` with no `--late` (594-599). The iteration stub keeps `ciLate`; help texts keep both rules; `factory.yaml` 136-137 keeps `late_checks: [test-macos]`; `stages/execute.md` keeps both bullets; both changelogs keep both rows | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | `needs-gate-log` with advance's rule; advance uses it | `scripts/manifest.sh`; `gate-check-advance.test.sh` #204 section; CI `test-linux` green (`checks/merge-checks-f95e968.log`) | yes, with F2 (argument form) |
| 2 | gate-pass on needs-gate-log 1/2/0 | `iteration.go`, `exec_test.go`, `iteration_test.go`; native `internal/iteration ok` (`checks/native-macos-…log`) | yes |
| 3 | run doesn't run gate-check where no log is needed | `run/exec.go`, `gate204_test.go`; native `internal/run ok` | yes as written; the run still can't leave execute in such a repo (F1) |
| 4 | fixture entry in `factory.yaml` | `factory.yaml` 57-65 | yes |
| 5 | red first; docs agree; pin bumped | `checks/red-execute-1.log`; docs below; pin 0.19.0 | yes |
| D | Documents: `stages/execute.md`, iteration help, ADOPTING §9 | all three in the diff and each matches the code it describes (none of them claims the run advances such an item to review); also run help and `manifest.sh` usage | yes |

Gate on the head: `checks/gate-f95e968….log` ends `gate-check: PASS f95e968f19102dcb1e9faf916438146a38671450`; CI 6 of 6 passed, `test-macos` included (`checks/merge-checks-f95e968.log`); native macOS `go test -race -count=1 ./...` every package `ok`.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | CI, tests and lint lines link runs, jobs and files at `f95e968`; red, green and docs commits are named by SHA; the gate and native lines name the SHA and say "a local artifact" (the reason there is no public link) |
| L3 Reading outside the handed set | no | only the handed set |

## Public artifacts

`PUBLIC_ARTIFACT_DENY_FILE=deny.txt head/scripts/public-artifact-check.sh pr-body.md`: `clean (1 input(s), 17 patterns)`. A manual read finds no local path, vault name or wiki-link opener. Tracker comments for the item were not in the handed set, so they are not checked here.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | other | **The run still can't take a no-gate repo's item from execute to review.** With this PR, in RMP or the fixture, `Exec.Gate` writes no log and `factory iteration` passes, so `run.go` calls `Advance(it, "review", head)`. `Exec.Advance` always passes the evidence `gate-<head>.log`. `manifest.sh advance` skips the gate-log block (`needlog=0`) but still calls `evidence_check` on it, and that refuses an evidence word matching `^[A-Za-z0-9_.-]+\.(md\|log\|txt)$` whose file is missing or empty in the work folder. Nothing writes that file now, so advance exits 2 and the item parks ("execute passed, but the manifest can't be advanced to review"). The ticket's problem (RMP and the fixture can't pass execute under `factory run`) moves one step later instead of going away, and the PR body's live gate (#201 (c) on the fixture) will park at that step. No test covers it: `run_test.go`'s fake `Advance` accepts anything, and `gate204_test.go` stops at `Gate`. **Not a safety finding:** it fails closed (a park), loses nothing and gets around no guard. Fix direction: in a repo where `needs-gate-log` exits 1, pass CI evidence to advance (the head's check-run or PR link, which advance's free-text rule accepts), plus a test that takes a no-gate item through `Advance` | `head/internal/run/exec.go` 716-734 (`ev = "gate-" + head + ".log"`); `head/internal/run/run.go` 310-322; `head/scripts/manifest.sh` 349-361 (`evidence_check`), 457-465, 490; probe `out/scratch/p1/probe.sh` (the head's `evidence_check` on `gate-1111….log` in a folder without it: "the evidence names gate-1111….log, which is missing or empty in w; stage not changed", exit 2). A full `advance` probe could not run here (it needs `bin/factory`, which the handed set lacks) | open: back to execute |
| F2 | nice-to-have | docs-code-mismatch | Done when 1 specifies `scripts/manifest.sh needs-gate-log OWNER/REPO`; the code takes `MANIFEST` and reads its `repo`. The choice is sound (manifest.sh's argument parsing requires a readable file as `$2`, and both Go callers hold the manifest, so the repo can't be mistyped), but the PR body states the new form without listing it under **Recorded exceptions**, as it does for the other two departures | `spec/issue.md` Done when 1; `head/scripts/manifest.sh` 16 (usage), 555-558 (the op); `pr-body.md` Summary and Recorded exceptions | open: record it in the PR body (no new commit) |
| F3 | nice-to-have | fail-open | Exit 1 means "needs no gate log", and 1 is also what bash's `set -e` and `set -u` exit with on an unexpected failure. In the `needs-gate-log` path, anything that fails before the decision exits 1 and the Go callers read it as "no log needed". The one reachable case found: the `echo … >&2` on the exit-2 branch failing to write (a closed or broken stderr) turns "can't tell" into exit 1 (bash 3.2 here: a failing `echo` under `set -e` exits 1). Both Go callers capture stderr into a buffer, so it can't happen through them; no other instance found in `needs_gate_log`, `merge_mode`, `has_gate` or the op's lines. Not in the threat class and not a safety finding: a latent K1 weakness of the exit-code contract | `head/scripts/manifest.sh` 84 (`set -euo pipefail`), 227-246, 555-558; `head/internal/iteration/iteration.go` `Exec.NeedsGateLog` (`ExitCode() == 1`); `head/internal/run/exec.go` `Exec.Gate` (`code == 1`) | open: see Raise the bar |

Every instance of each kind, in this pass:
- **other (F1):** one instance, `Exec.Advance`'s execute-to-review evidence. The review-to-verify evidence is a URL and isn't affected; the manual `/factory-run` path passes its own evidence and isn't affected.
- **docs-code-mismatch (F2):** one instance, the argument form. The docs in the diff all say `MANIFEST` and agree with the code.
- **fail-open (F3):** one instance, the exit-1 overlap. The paths checked for a fail-open on an unreadable or odd `factory.yaml`: missing, unreadable or directory file (`merge_mode` gives `''`, exit 2; `has_gate` `-f && -r`, exit 2); repo not listed (exit 2); merge mode other than the two (exit 2); a non-canonical entry line (exit 2, named); a manifest with no `repo` (exit 2); an unreadable manifest (exit 2, before the op). The known line-scanner gap (#136: a CR-only blank line or multi-line value ending the entry early, so a later `gate:` reads as none, exit 1) predates this PR and is in advance's rule already. The PR now lets the Go callers use the same rule; it is documented in `stages/execute.md` and is outside the threat class (crafting it needs a deliberate edit of `factory.yaml`).

No critical findings. One important finding (F1).

## Read scope

Only the handed set. One probe ran on a copy under `out/scratch/p1/`: the head's `needs-gate-log` on a fixture manifest (exit 1), an `advance` attempt that stopped at the work-folder check for lack of `bin/factory`, and the head's `evidence_check` extracted and run alone (F1's evidence).

## Raise the bar (not blocking)

- F3: make the "not needed" answer something errexit can't produce: for example print `needed` or `not-needed` on stdout with exit 0, any other output or exit being an error; or use a distinct exit code (say 10) for "not needed". Either closes the exit-1 overlap for good.
- `run.go` line 310 still discards `Gate`'s error. With this PR, a needs-gate-log refusal is now one of those errors; it reaches the report only through `factory iteration`'s later refusal. Logging it where it happens would make a park easier to read.
- `Exec.NeedsGateLog` and `Exec.Gate` both run `needs-gate-log` on every execute iteration; a test that a run's `Gate` and its iteration agree on the same manifest would pin that they can't diverge.
- The ADOPTING and `stages/execute.md` changelog rows are dated 2026-12-14 while the PR's verification is 2026-12-20; harmless, but a date matching the commit would read better.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1 open)
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit: to be read after the review commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-20 | Review attempt 1 of PR #205 against #204. |
