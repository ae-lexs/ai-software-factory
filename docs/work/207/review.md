---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#207
created: 2026-12-19
findings:
  - {id: F1, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F2, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F3, severity: important, kind: claim-without-proof, status: open}
  - {id: F4, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 207: review against the ticket

**Spec source:** issue #207 (the issue body's "Done when" and the orchestrator comment, `spec/issue.md`). **Diff:** PR #208, `main...205af2f7b2bffe083cf86810c47cd3621ae16cf7`.
**Reviewer:** fresh-context reviewer child, 2026-12-19, handed set only (spec, PR body, diff, head tree, checks, contracts, deny.txt). **Attempt:** 1

**Verdict: FAIL.** The code does what the ticket asks, and the guard that matters holds: the merge and verify wait for every check, `test-macos` included. Three findings are important: a corrupted `docs/ADOPTING.md`, with the row the PR body says it changed left unchanged (F1); documents that still say execute ends only on a green head (F2); and PR-body claims with no source (F3, lens L2). Critical: none. In-class safety finding: none.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Partly. Problem and context are there ("What happens", with a table of 3 cases), and so is the solution ("Done when"). Tests and documents sit inside Done when. There is no separate decision section, test plan or measurement plan; the decision is the orchestrator comment ("Tracked in #207 ... orchestrator decision, 2026-12-14"). |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | No open needs-human-approval. The orchestrator made the decision. Branch protection still holding the merge is stated as a fact, without a source. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Five bullets, each naming an artifact (`scripts/merge-checks.sh`, `factory.yaml`, `factory iteration`, `factory run`, the test files, `stages/execute.md`, `stages/review.md`, the merge-checks header). The items are not tagged pre-/post-merge, but they are all pre-merge. |

**Grade:** usable with the gaps above. None of them changes the verdict.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Script and its tests | `scripts/merge-checks.sh`, `scripts/tests/merge-checks.test.sh` | yes |
| Go: iteration | `internal/iteration/iteration.go`, `iteration_test.go`, `exec_test.go`, `late207_test.go` (new) | yes |
| Go: run | `internal/run/exec.go`, `run.go`, `late207_test.go` (new) | yes |
| Config | `factory.yaml` (`late_checks`, pin 0.16.0 to 0.18.0) | yes (the pin bump is routine) |
| Docs | `stages/execute.md`, `stages/review.md`, `docs/design/DESIGN.md`, `docs/ADOPTING.md` | yes (ADOPTING.md is damaged, F1) |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `c42cbc7` (rebased `2ca0a40`) | `checks/red-execute-1.log`: `merge-checks: 77 passed, 13 failed` (13 fail with `unknown option: --late`; the 5 that pass are the no-`--late` and usage cases); `TestReadConfigLateChecks`, `TestFactoryYAMLLateChecks`, `TestCIGreenLateOnlyAtExecute`, `TestExecCILate` FAIL; `TestExecuteWaitPassesWithMacOSQueued` FAIL (`exit 3: still pending`); `TestExecuteWaitRefusesAnUnreadableConfig` FAIL in 4 subtests | yes. The PR body names green `d88994b` / `205af2f` after it. I could not inspect the commit order directly (no git in the handed set); this rests on the log header and the PR body. |

The red log does not show `TestMergeRefusesUntilMacOSIsGreen` passing on `main`. A non-verbose `go test` prints only failures, so its absence there proves nothing (F3).

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| `--late NAME`, repeatable; a late check still pending reads `pending (late)` and doesn't hold the exit code | `scripts/merge-checks.sh` evaluate(): the verdict is changed only when it is `pending`; the `"pending (late)"` case doesn't count toward `n_pend` | holds |
| With everything else green it exits 0, and the summary names it | `late: NAME (not finished; the merge waits for it)`; test "207: the summary names the late check" | holds |
| A late check that failed is still FAILED (exit 1) | FAILED, FAILED-THEN-PASSED and a queue cancel are untouched; tests l207-fail, l207-qc, l207-ftp; probe P3 (same name in two suites, one failed and one queued): exit 1 | holds |
| Without `--late` nothing changes | `late_names` is empty, so the loop doesn't run; all 72 earlier cases pass (90/90 in my run from a copy, and `checks/gate-…log:1215`) | holds |
| `--wait --late` stops once only late checks are pending | rc 0 ends the poll (line 217), then the final read; tests "207: --wait --late returns on the first read" and "Linux finishes, macOS still queued" | holds |
| Parsing: NAME non-empty and not an option | line 75 `$# -ge 2 && -n "$2" && "$2" != -*`; tests for no name, an empty name and `--late --wait`; probe P7 `--late=test-macos`: usage, 2 | holds |
| Name matching is literal | the comparison quotes both sides; probe P5 `--late 'test-*'` doesn't match `test-macos` (exit 3); P8, a trailing space, doesn't match (exit 3); P2, a name with a space (`Unit Tests`), works | holds |
| `factory.yaml` `stages.execute.late_checks: [test-macos]` | `factory.yaml:127` | holds |
| `factory iteration` refuses a non-list, an empty name or a name twice (exit 3) | `readLate`, `iteration.go`; also refuses a non-string, null or map item, a leading `-`, a tab or line break, `~`, and the key on another stage. `TestReadConfigLateChecks` has 11 refusal cases | holds |
| `ci-green` gets the list at execute only | `run()`: `if f.stage == "execute" { late = c.Late }`; `TestCIGreenLateOnlyAtExecute` | holds |
| `CIFailing` doesn't count `pending (late)` as failing | the switch matches `pending` exactly; `TestExecCILate` | holds |
| `factory run`'s execute wait passes the late checks | `Exec.WaitChecks` reads `iteration.ReadConfig(<clone>/factory.yaml)` and calls `waitChecks(head, c.Late)`; a config it can't read is an error (K1), and merge-checks doesn't run (`TestExecuteWaitRefusesAnUnreadableConfig`) | holds |
| The merge's wait and read pass none | `Exec.Merge`: `e.waitChecks(head, nil)`, then `must(merge-checks.sh, repo, head)`, and only exit 0 goes on. Queued gives a wait error (exit 3); failed gives a wait nil (exit 1), then the read refuses. `TestMergeRefusesUntilMacOSIsGreen` covers queued, failed and green, with no `--late` on any call and no `gh pr merge` while red | holds |
| Verify is unchanged | `stages/verify.md:27` and `MainGreen` (`exec.go:104`) call `--wait` with no `--late`; nothing else in head passes `--late` (grep over head) | holds |
| Tests named in Done when | all present in the diff; `checks/native-macos-205af2f….log`: every package `ok`; gate log lines 1747 and 1754 show `ok` for iteration and run. My Go probe couldn't run (the modules are not in the local module cache and downloads are off) | holds (on the handed logs) |
| `stages/execute.md` (Gate) and `stages/review.md` (Agent merge) state the rule; the merge-checks header documents `--late` | all three diffs state it; neighbouring text contradicts it (F2) | holds, but see F2 |

**Late checks against the protective guards (threat class: mistakes).** I looked for every path where a late check could let a red or unfinished check through at merge or verify.
- **Merge:** `Exec.Merge` never reads the config and passes no `--late`. The single read must exit 0, and no `--late` means a pending `test-macos` is exit 3. `gh pr merge --match-head-commit head` still applies.
- **Verify and the next item's main-green read:** no `--late`.
- **`factory iteration`:** at the review stage it passes no late list. The review exit in `factory.yaml` doesn't include `ci-green` anyway.

I found no path that merges or passes verify with a check pending or failed. The only weakening is at execute (F4), where the merge still holds. **No in-class safety finding.**

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | merge-checks `--late` | script plus 18 new cases; 90/90 | yes |
| 2 | `factory.yaml` list; `factory iteration` reads it, with refusals; passes it at execute only | `factory.yaml:127`, `readLate`, `run()` | yes |
| 3 | `factory run`'s execute wait passes the list; the merge passes none | `exec.go` WaitChecks / waitChecks / Merge | yes |
| 4 | Tests (execute wait, iteration ci-green, merge refusal, merge-checks cases) | `internal/run/late207_test.go`, `internal/iteration/late207_test.go`, `merge-checks.test.sh` | yes |
| D | Documents: `stages/execute.md` (Gate), `stages/review.md` (Agent merge), merge-checks header; also claimed in the PR body: `DESIGN.md`, `ADOPTING.md`, `factory iteration --help` | execute.md, review.md, the header, DESIGN.md and the `--help` text are updated and match the code. **ADOPTING.md is damaged** (F1). Execute.md, review.md, the header and ADOPTING.md each keep a statement that now contradicts the code (F2). | no |

## Public artifacts

`scripts/public-artifact-check.sh` (head's copy) with `PUBLIC_ARTIFACT_DENY_FILE=deny.txt` on `pr-body.md`: `clean (1 input(s), 17 patterns)`. A grep for local paths (`/Users`, `/private`, `/tmp`), the word vault and the wiki-link opener finds nothing. "the work item's folder on the maintainer's machine" names no path. Lens L2 (claims without a link) is F3.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | yes | F3 |
| L3 Reading outside the handed set | no | only the handed set |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important (not safety: a document defect) | docs-code-mismatch | **`docs/ADOPTING.md` is corrupted, and the row the PR claims to update is unchanged.** The text meant for the merge-checks row was put in front of the title. Line 1 is now ``; `--late NAME` lets execute's wait pass with NAME still pending (#207)# Adopting the factory in a new project``, so the document's H1 heading no longer renders. The scripts-table row for `scripts/merge-checks.sh` (line 219) still says only "Verify's check on a merge commit ..." and doesn't mention `--late`. The PR body's Documents table says "`docs/ADOPTING.md`: the merge-checks row; changelog row". Only the changelog row (line 246) is true. Instances: (a) line 1, (b) line 219. | `diff.patch` first hunk (`-# Adopting…` / `+; \`--late NAME\`…# Adopting…`); `head/docs/ADOPTING.md:1`, `:219` | open: restore line 1 and put the fragment on the row at line 219 |
| F2 | important (not safety: the code holds the merge; only the docs are wrong) | docs-code-mismatch | **Documents still say execute ends only on a green head.** Execute now passes with `test-macos` pending, so review can start on a head that isn't green, but every statement below still says otherwise. The ones in definition-of-done documents contradict the code directly. Instances: (a) `stages/execute.md:28` Gate, "Required checks are green on the PR head ... review starts only on a green head", in the same Gate list as the new Late checks bullet; (b) `stages/execute.md:51`, "review, only on a green head"; (c) `stages/review.md:8` Inputs, "The pull request, **on a green head**: review starts only after execute's gate"; (d) `scripts/merge-checks.sh:2-3`, "passes only once every check on the commit has finished green", and `:55`, "Exit 0: every check finished green", both false under `--late`; (e) `docs/ADOPTING.md:62`, "require every CI check that execute must make green ... review starts only on a green head, so the required list is the factory's definition of green" (test-macos may be required but execute need not make it green); (f) `stages/README.md:23`, "review starts only on a green head"; (g) `factory.yaml:121` comment, `next: review # only on a green head`; (h) `skills/factory-run/SKILL.md:44`, execute's done condition "the checks are green on the head"; (i) `internal/run/cmd.go` `factory run --help`, "waits for the head's checks (merge-checks.sh --wait)", with no mention of the late checks. (f) to (i) are outside the definition of done but carry the same claim. | `head/` paths and lines as listed | open: reword each to "green except the late checks, which the merge waits for" (or point to execute's Late checks rule) |
| F3 | important (lens L2; not safety) | claim-without-proof | **PR-body claims with no link and no `(no link: reason)`.** Instances: (a) Verification, **Tests**: "`merge-checks.test.sh` 90/90 ..." and the Go test list (the Gate bullet's no-link reason covers only the gate line); (b) Verification, **Lint**: "golangci-lint 0 issues; `make lint` reports no findings beyond the baseline"; (c) Verification, **CI**: "the required checks on the head, read before review" has no link to the check runs; (d) Red first: "`TestMergeRefusesUntilMacOSIsGreen` already passes on `main`", which no log shows (a non-verbose red log prints only failures). | `pr-body.md` Verification and Red first sections | open: fixable in the PR body with no new commit (`stages/review.md` On fail exception). Add the links or `(no link: reason)`, and give (d) a log or drop it |
| F4 | nice-to-have (not safety: execute only; the merge and verify still wait for every check) | fail-open | **Under `--late`, a pending late check satisfies the "no check runs yet" guard (#44 N3).** `n_runs` counts the late check run, so a commit whose only finished checks are commit statuses, plus one queued late check run, exits 0. Without `--late` the same state is exit 3 (`no check runs yet`). The factory's own CI is all check runs, so this doesn't happen today. | probe P1, from a copy in `out/scratch/`: a green status `ci/legacy` plus `test-macos` queued with `--late test-macos` gives exit 0, `1 passed ... late: test-macos`; merge-checks.sh lines 188 and 202 | open: count only finished, non-late check runs toward `n_runs`, or require at least one passed check run |
| F5 | nice-to-have | docs-code-mismatch | **"The merge's own cap then stops the run and reports the pending name" (PR body, Not covered) doesn't hold.** At the cap, `merge-checks.sh` prints the pending lines and the "still pending" message to stdout (lines 219-220). `waitChecks` discards stdout and builds its error from stderr, which is empty, so the park reason is `merge-checks exit 3: ` with no name. The run-package stub writes "still pending" to stderr, unlike the real script, so the tests don't show this. Execute's wait has the same gap, but that predates this PR. | probe from a copy (`--wait`, test-macos queued, cap 2 s): stderr empty, stdout holds `pending: test-macos` and the cap line; `exec.go` waitChecks `_, errs, code, err := sh(...)` | open: include the summary line from stdout in the error, or reword the PR body |

No critical findings. F1-F3 are important and none of them is a safety finding. In the threat class (mistakes), none can lose data, leak a secret, make a destructive change or get around a guard. The merge guard is checked above.

## Read scope

Only the handed set. Probes ran on copies in `out/scratch/`: the merge-checks suite (90/90), 8 edge probes (7 as expected, P1 is F4) and a cap probe (F5). The Go tests could not run locally: `go.yaml.in/yaml/v4` and `mvdan.cc/sh/v3` are not in the module cache, and downloads are off. The Go results rest on `checks/gate-205af2f….log` and `checks/native-macos-205af2f….log`.

## Raise the bar (not blocking)

- `stages/execute.md` hard-codes `--late test-macos` in the hand-run command. Tell a hand session to pass one `--late` per name in `stages.execute.late_checks`, so the doc can't go stale when the list changes.
- Queue cancels still fail execute. The #177 and #197 cases, and #206's first run, were **cancellations** in the queue, which stay FAILED under `--late`, as the ticket specifies. Only a check still *queued* at the cap is helped. If cancellations recur, a follow-up could treat a late check's no-runner, 0-step cancel (the #200 shape) as pending (late), but only at execute.
- `late_checks` comes from the factory clone's `factory.yaml` and applies to every target repo the run drives (RMP included). If a target repo ever has a check named `test-macos`, it becomes late there too. A note in the `factory.yaml` comment would prevent surprise.
- The run-package merge-checks stub writes "still pending" to stderr, but the real script writes it to stdout (F5). Match the stub to the real script.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1, F2, F3 open)
- [ ] Every document in the definition of done updated and matching the code (F1, F2)
- [x] Head green before this commit: `checks/merge-checks-205af2f.log`, 6 passed, 0 pending, 0 failed; `checks/gate-205af2f….log` `gate-check: PASS 205af2f7b2bffe083cf86810c47cd3621ae16cf7`

## Changelog

| Date | Change |
|---|---|
| 2026-12-19 | Review attempt 1 of PR #208 against #207. |
