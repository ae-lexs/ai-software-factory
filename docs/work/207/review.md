---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#207
created: 2026-12-19
findings:
  - {id: F1, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F2, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F3, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F4, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 207: review against the ticket

**Spec source:** issue #207 (the issue body's "Done when", `spec/issue.md`; the orchestrator decision of 2026-12-14 as the PR body cites it). **Diff:** PR #208, `main...5c185ac6315211c6c1bd26cfd5224cae800d04b5`.
**Reviewer:** fresh-context reviewer child, 2026-12-19, handed set only (spec, PR body, diff, head tree, earlier review 1, checks, contracts, deny.txt). **Attempt:** 2

**Verdict: PASS.** Review 1's three important findings are fixed on this head: `docs/ADOPTING.md` starts at its H1 and its merge-checks row names `--late` (F1). All nine statements that said execute ends only on a green head are reworded (F2), and my own search of `head/` found no others. The PR body's Tests, Lint and CI lines now link their CI jobs (F3). Review 1's F4 and F5 are still open, as the PR body says, and they stay nice-to-have. This pass adds two nice-to-haves: a sentence in `factory iteration --help` that leaves out the late checks, and a red-first claim with no output log. The guard that matters still holds: the merge and verify wait for every check, `test-macos` included. Critical: none. Important: none. In-class safety finding: none.

## Status of review 1's findings

| Review 1 | Severity | Status on `5c185ac` | Evidence |
|---|---|---|---|
| F1 `docs/ADOPTING.md` line 1 corrupted; merge-checks row unchanged | important | **fixed** | `head/docs/ADOPTING.md:1` is `# Adopting the factory in a new project` (bytes checked with `od -c`: no prefix). `:219`: the row ends `; --late NAME lets execute's wait pass with NAME still pending (#207)`. The diff's first hunk no longer touches line 1. |
| F2 statements that execute ends only on a green head, instances (a)-(i) | important | **fixed, all nine** | (a) `stages/execute.md:28` "green on the PR head, except the late checks ... the merge waits for every check"; (b) `:51` "review, on a head green except the late checks"; (c) `stages/review.md:8` "on a head green except the late checks"; (d) `scripts/merge-checks.sh:2-4` and `:56` name `--late`; (e) `docs/ADOPTING.md:62`; (f) `stages/README.md:23`; (g) `factory.yaml:121` comment, and also the order-rules comment at `:93-95`; (h) `skills/factory-run/SKILL.md:44`; (i) `internal/run/cmd.go:45-46` `factory run --help`. A grep of `head/` (outside `docs/work/`) for "green head", "only on a green", "finished green", "checks are green", "green on the head" and "all green" finds no statement left that execute ends only on a green head. The hits that remain are about verify on a merge commit (`stages/verify.md:26-27`, correct: no `--late` there), the merge (`stages/review.md:45`, `:50`, `:55`, `exec.go:580-587`, `cmd.go:54`, all correct), or other topics (`CONTRIBUTING.md:50`, `docs/design/STANDARDS.md`). One sentence I count separately is F3 below. Regression test: `scripts/tests/late-checks-docs.test.sh`, 20 checks; my run from a copy gave `20 passed, 0 failed`. |
| F3 PR-body claims with no link: (a) Tests, (b) Lint, (c) CI, (d) `TestMergeRefusesUntilMacOSIsGreen` on the red commit | important | **(a)-(c) fixed; (d) reworded, now nice-to-have (F4 below)** | Tests: links to the test-linux, test-macos and go jobs of run 50557913834, and SHA-pinned links to each test. Lint: link to the lint job. CI: link to run 50557913834. (d) now names the red commit `2ca0a40` and links the test source, so it meets lens L2's form (a commit SHA). But no log of that run is in the handed set (see F4). |
| F4 a pending late check satisfies the "no check runs yet" guard | nice-to-have | open (left open, as the PR body says) | `head/scripts/merge-checks.sh:189` still counts a late check run toward `n_runs`. Carried as F1 below. |
| F5 the merge's cap reports no pending name | nice-to-have | open (left open, as the PR body says) | `head/internal/run/exec.go:837-844`: `waitChecks` still builds its error from stderr only. Carried as F2 below. |

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Partly. Problem and context are in "What happens" (3 cases), and the solution is in "Done when". Tests and documents sit inside Done when. There is no separate decision, test plan or measurement section. The handed `spec/issue.md` has an empty Comments section, so the orchestrator decision (2026-12-14) is cited only from the PR body and `stages/execute.md:29`. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | No needs-human-approval is open. The decision is the orchestrator's. "Branch protection's required checks also hold the merge" is stated without a source. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Five bullets, each naming its artifacts. They are not tagged pre- or post-merge, but all are pre-merge. The documents bullet names `stages/execute.md`, `stages/review.md` and the merge-checks header. |

**Grade:** usable with the gaps above. None of them changes the verdict.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Script and its tests | `scripts/merge-checks.sh`, `scripts/tests/merge-checks.test.sh`, `scripts/tests/late-checks-docs.test.sh` (new, attempt 2) | yes |
| Go: iteration | `internal/iteration/iteration.go`, `iteration_test.go`, `exec_test.go`, `late207_test.go` (new) | yes |
| Go: run | `internal/run/exec.go`, `run.go`, `cmd.go`, `late207_test.go` (new) | yes |
| Config | `factory.yaml` (`late_checks`, two comments, pin 0.16.0 to 0.18.0) | yes (the pin bump is routine; CI `pin-bump` passed, `checks/merge-checks-5c185ac.log`) |
| Docs | `stages/execute.md`, `stages/review.md`, `stages/README.md`, `skills/factory-run/SKILL.md`, `docs/design/DESIGN.md`, `docs/ADOPTING.md` | yes (README and SKILL are the F2 (f) and (h) fixes) |
| Work item | `docs/work/207/review.md` (review 1) | yes (the review artifact) |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `c42cbc7` (rebased `2ca0a40`), attempt 1 | `checks/red-execute-1.log`: 13 `--late` cases fail with `unknown option: --late`; `TestReadConfigLateChecks`, `TestFactoryYAMLLateChecks`, `TestCIGreenLateOnlyAtExecute`, `TestExecCILate`, `TestExecuteWaitPassesWithMacOSQueued` and the 4 subtests of `TestExecuteWaitRefusesAnUnreadableConfig` fail | yes, per the log and the PR body (green `d88994b` / `205af2f`). There is no git in the handed set, so I could not check the order myself. |
| `4f29a65`, attempt 2 | `checks/red-execute-2.log`: `scripts/tests/late-checks-docs.test.sh`, `0 passed, 20 failed`, with each F1/F2 phrase named | yes. Green is `5c185ac`: `checks/gate-5c185ac….log:954-975`, `20 passed, 0 failed`, and my run from a copy gives the same. |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| `--late NAME`, repeatable; a late check still pending reads `pending (late)` and doesn't hold the exit code | `merge-checks.sh` `evaluate()`: the verdict changes only when it is exactly `pending`, and `"pending (late)"` is not counted in `n_pend` | holds |
| With everything else green it exits 0, and the summary names it | summary `; late: NAME (not finished; the merge waits for it)`; test "207: the summary names the late check" | holds |
| A late check that failed is still FAILED (exit 1) | FAILED, FAILED-THEN-PASSED and a queue cancel are untouched; tests l207-fail, l207-qc, l207-ftp | holds |
| Without `--late` nothing changes | with `late_names` empty the loop never runs; every earlier case passes (`merge-checks: 90 passed, 0 failed` in the gate log at `:1237`, and in my run from a copy) | holds |
| `--wait --late` stops once only late checks are pending | rc 0 ends the poll; tests "--wait --late returns on the first read" and "Linux finishes, macOS still queued" | holds |
| `factory.yaml` `stages.execute.late_checks: [test-macos]` | `head/factory.yaml:128`; `TestFactoryYAMLLateChecks` | holds |
| `factory iteration` refuses a non-list, an empty name or a name twice (exit 3) | `readLate` (`iteration.go:863-892`); it also refuses a non-string, null or map item, a leading `-`, a tab or line break, and the key on another stage. `TestReadConfigLateChecks`: 11 refusals | holds |
| It passes the list to `ci-green` at execute only | `run()` `iteration.go:630-634`; `TestCIGreenLateOnlyAtExecute` (execute gets `test-macos`, review gets none) | holds |
| `factory run`'s execute wait passes the late checks | `Exec.WaitChecks` (`exec.go:819-825`) reads `factory.yaml` and fails closed when it can't (K1, `TestExecuteWaitRefusesAnUnreadableConfig`, 4 cases); its only caller is the execute step (`run.go:313`) | holds |
| The merge's own wait and read pass none | `Exec.Merge` `exec.go:583-588`: `waitChecks(head, nil)`, then one `merge-checks.sh` read with no `--late` that must exit 0. `TestMergeRefusesUntilMacOSIsGreen`: queued and failed are refused with no `gh pr merge`, green merges, and no call carries `--late` | holds |
| Tests named in Done when | all present; `checks/native-macos-5c185ac….log`: every package `ok`, `exit=0`; gate log `gate-check: PASS 5c185ac…`. No Go toolchain is on PATH here, so the Go tests rest on those logs | holds (on the handed logs) |
| `stages/execute.md` (Gate) and `stages/review.md` (Agent merge) state the rule; the merge-checks header documents `--late` | `execute.md:28-29`, `review.md:50`, `merge-checks.sh:2-4`, `:39-46`, `:56`; their neighbouring text now agrees (review 1 F2 fixed) | holds |

**Late checks against the protective guards (threat class: mistakes).** I looked for any path where "late checks" could let a check that is pending or red through the merge, or let verify pass with one.
- **Merge:** `Exec.Merge` never reads `late_checks` and passes no `--late`. Its single read must exit 0. Without `--late`, a pending `test-macos` is exit 3 and a failed one is exit 1, and both are refused before `gh pr merge`. `--match-head-commit` and branch protection still apply.
- **Verify, and main's green read before the next item:** `MainGreen` (`exec.go:104`) and `stages/verify.md:27` call `--wait` with no `--late`. A grep of `head/` finds `--late` passed only by `WaitChecks` and by `ci-green` at execute.
- **`factory iteration` at review:** it passes no late list, and the review exit has no `ci-green` anyway.
- **Attempt cap:** untouched (`retry_budget: 2`).

No path merges or passes verify with a check pending or failed. **No in-class safety finding.**

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | merge-checks `--late`, with the behaviour as specified | script plus 18 new cases; 90/90 | yes |
| 2 | `factory.yaml` list; `factory iteration` reads it, refuses bad shapes with exit 3, passes it only at execute | `factory.yaml:128`, `readLate`, `run()` | yes |
| 3 | `factory run`'s execute wait passes the list; the merge passes none | `exec.go` `WaitChecks`, `waitChecks`, `Merge` | yes |
| 4 | Tests: execute wait, iteration's `ci-green`, merge refusal, merge-checks cases | `internal/run/late207_test.go`, `internal/iteration/late207_test.go`, `merge-checks.test.sh` | yes |
| D | Documents: `stages/execute.md` (Gate), `stages/review.md` (Agent merge), the merge-checks header; the PR body also names `DESIGN.md`, `ADOPTING.md`, `stages/README.md`, `skills/factory-run/SKILL.md`, `factory.yaml`, and the `--help` of `factory iteration` and `factory run` | Every one is updated and matches the code. `docs/ADOPTING.md` is whole again. The only gap is one leftover sentence in `factory iteration --help` (F3, nice-to-have) | yes |

## Public artifacts

`scripts/public-artifact-check.sh` (the head's copy, run from `out/scratch/`) with `PUBLIC_ARTIFACT_DENY_FILE=deny.txt` on `pr-body.md`: `public-artifact-check: clean (1 input(s), 17 patterns)`. A grep for `/Users`, `/private`, `/tmp`, the word vault and the wiki-link opener finds nothing. The PR body's line references (`execute.md:28` and `:51`, `review.md:8`, `README.md:23`, `ADOPTING.md:62` and `:219`, `factory.yaml:93-95` and `:121`, `SKILL.md:44`, `merge-checks.sh:2-4` and `:56`, the test links `#L286-L318`, `late207_test.go#L23/63/74/89` and `run/late207_test.go#L69/81/112`) all point to the lines they describe on the head. Lens L2: see F4.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | partly (nice-to-have) | F4: the claim names its commit, but no output is linked |
| L3 Reading outside the handed set | no | only the handed set |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have (not safety: it applies at execute only; the merge and verify still wait for every check) | fail-open | **Carried from review 1 F4.** Under `--late`, a pending late check run still counts toward `n_runs`, so it satisfies the "no check runs yet" guard. A commit whose only finished checks are commit statuses, plus one queued late check run, exits 0 at execute. The factory's own CI is all check runs, so this doesn't happen today. | `head/scripts/merge-checks.sh:189` (`n_runs` counted before the verdict switch), `:203` | open, as the PR body says |
| F2 | nice-to-have | docs-code-mismatch | **Carried from review 1 F5.** The PR body's "Not covered" says the merge's cap "reports the pending name". `waitChecks` builds its error from stderr only, and the real script prints the pending names to stdout. So the park reason at the cap is `merge-checks exit 3:` with no name. | `head/internal/run/exec.go:837-844`; the run-package stub writes "still pending" to stderr (`late207_test.go:43`), unlike the real script | open, as the PR body says |
| F3 | nice-to-have | docs-code-mismatch | **`factory iteration --help` still says a pending check fails the predicate.** The help says "Call it only once the head's checks have finished: a pending CI check fails the predicate". At execute, a pending late check now passes `ci-green`, and `factory run` calls iteration after a wait that leaves `test-macos` pending. The `ci-green` line in the same help text (`:43-45`) states the late-checks rule correctly, so a reader still gets it right. | `head/internal/iteration/iteration.go:63-64` | open: add "(at execute, except the late checks)" |
| F4 | nice-to-have (lens L2) | claim-without-proof | **The red-first claim that `TestMergeRefusesUntilMacOSIsGreen` "passes on the red commit `2ca0a40` too (native run, 2026-12-19)" has no output.** It names the commit and links the test source, which meets L2's form. No log of that run is in the handed set or linked, and `checks/red-execute-1.log` is a non-verbose run that prints only failures. The claim isn't load-bearing: the test is a guard and passes on the head (`checks/native-macos-5c185ac….log`, `internal/run ok`). | `pr-body.md`, Red first | open: link or attach the `-run TestMergeRefusesUntilMacOSIsGreen -v` output, or write `(no link: local native run)` |

No critical or important findings. None is a safety finding. In the threat class (mistakes), none can lose data, leak a secret, make a destructive change or get around a guard. The merge guard is checked above.

## Read scope

Only the handed set. The probes ran on a copy of `head/` in `out/scratch/h2/`:
- `scripts/tests/late-checks-docs.test.sh`: 20 passed, 0 failed.
- `scripts/tests/merge-checks.test.sh`: 90 passed, 0 failed.
- `public-artifact-check.sh` on `pr-body.md`: clean.
- `od -c` of the first bytes of `docs/ADOPTING.md`.

No Go toolchain is on PATH, so the Go results rest on `checks/gate-5c185ac….log` and `checks/native-macos-5c185ac….log`.

## Raise the bar (not blocking)

- `stages/execute.md:29` hard-codes `--late test-macos` in the hand-run command. One `--late` per name in `stages.execute.late_checks` would keep it from going stale (repeated from review 1).
- `late-checks-docs.test.sh` checks fixed phrases, so a new wording of the same claim ("review only after green CI") would pass it. A short comment on the phrases it guards against is enough. A wider regex risks false hits.
- Queue cancellations of a late check still fail execute, as the ticket specifies. Only a check still queued at the cap is helped (repeated from review 1).
- Two edited lines are much longer than their neighbours: `internal/run/cmd.go:46` in the `--help` text, and `scripts/merge-checks.sh:56`. Rewrapping them would match the file style.

## Gate

- [ ] `review.md` committed on the PR head (the coordinator commits it)
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [x] Head green before this commit: `checks/merge-checks-5c185ac.log`, 6 passed (test-macos included), 0 pending, 0 failed; `checks/gate-5c185ac….log` ends `gate-check: PASS 5c185ac6315211c6c1bd26cfd5224cae800d04b5`; `checks/native-macos-5c185ac….log` `exit=0`. Still to be read after the review commit.

## Changelog

| Date | Change |
|---|---|
| 2026-12-19 | Review attempt 2 of PR #208 against #207. |
