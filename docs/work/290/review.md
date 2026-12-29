---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#290
created: 2026-12-29
attempt: 2
verdict: pass
safety: [F1]
findings:
  - {id: F1, severity: important, kind: claim-without-proof, status: fixed}
  - {id: F2, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F3, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F4, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F5, severity: nice-to-have, kind: other, status: fixed}
  - {id: F6, severity: nice-to-have, kind: other, status: fixed}
  - {id: F7, severity: nice-to-have, kind: other, status: fixed}
  - {id: F8, severity: nice-to-have, kind: fail-open, status: open}
---

# Work item 290: review against the ticket

**Spec source:** issue ae-lexs/ai-software-factory#290. **Diff:** PR #297, `main...6750e6e12fa9c6da2b0653e680a6bc642a0b21de`.
**Reviewer:** an independent agent, 2026-12-29, fresh context, given the spec, the diff, the PR body, review 1, the check results and a clone at the head. **Attempt:** 2

No critical or important finding is open. F1 is fixed: a clone that holds a file git ignores is now kept and named. Two unusual states still slip past the cleanup (F8); no target repo has either today.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Short public form: problem, measurements, decision, done-when, out of scope, threat class. No separate test or measurement plan. |
| Decision section: every concern answered; no needs-human-approval left | Yes, five rows, all decided |
| Definition of done: each item testable; Documents row present | Eight testable items; no Documents row. The PR body lists the documents. |

**Grade:** usable with the gaps above.

## Diff stat

55 files outside `docs/work`, +1184 -226. No predicted file set was handed over.

| Area | Files | Inside the spec? |
|---|---|---|
| Scratch clones and cleanup | `internal/scratchclone`, `internal/run`, `internal/runattempt` | yes |
| Skill-eval wall | `internal/skilleval`, `cmd/factory` | yes, a consequence of the clones |
| Here-documents, `TMPPREFIX` | `scripts`, `hooks`, `.githooks`, `Makefile`, `internal/sessiontmp` | yes |
| Assignee | `internal/prompt`, `stages/execute.md` | no; recorded as an exception in the PR body |

Since review 1, outside `docs/work`: `internal/scratchclone`, the help text in `internal/run/cmd.go`, and `standards/hooks-and-checks.md`.

## Red-first proof

| Red commit | Failing output | Precedes the implementation? |
|---|---|---|
| `995ed86` | `docs/work/290/red-1.log`: `undefined: New`; the snapshot is a worktree; no `TMPPREFIX`; no here-document check | yes |
| `5379523` | `docs/work/290/red-2.log` | yes |
| `4073bbc` | `docs/work/290/red-3.log`: the prompt has no assignee | yes |
| `c930f24` | `docs/work/290/red-4.log`: a finished clone is kept for `pr-body.md` | yes |
| `b5450df` | `docs/work/290/red-5.log`: two ignored-file cases, `err <nil>, want one saying "git ignores"` | yes, before `6750e6e` |

The order of the first four is review 1's check. I checked the fifth.

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| Every working copy is a clone, never a worktree | `internal/run/exec.go` (`worktree`), `internal/runattempt/runattempt.go` (`snapshot`) | holds |
| A clone goes only with no uncommitted file, no ignored file but `bin/factory`, and no commit missing from `origin` | `internal/scratchclone/scratchclone.go` (`Remove`), the experiments under F1 | holds, except the two states in F8 |
| The posted `pr-body.md` doesn't keep a clone | `internal/run/exec.go` (`dropPosted`); a tracked, different or empty one stays | holds |
| No factory script uses a here-document, and lint refuses a new one | `scripts/heredoc-check.sh`: clean on the head; its suite: 23 passed | holds, with F4 |
| The snapshot has no git data and no labels; the wall hides a clone's source and the run folders | `internal/runattempt`, `internal/skilleval` and `cmd/factory` tests pass | holds; one wiring untested (F2) |
| Neither live run is on the final code | `docs/work/290/live-2.log` is on `a29103d`; the only later code change is in `Remove`, and it only adds refusals | holds, and the PR body says so |
| The gate passes on `6750e6e` | `docs/work/290/gate-6750e6e12fa9c6da2b0653e680a6bc642a0b21de.log`: six targets exit 0, last line `PASS` | holds |
| The PR body's file links | every `blob/<sha>/<path>` link names a file that exists at that commit in the clone | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Working copies by `git clone --local`; source untouched | `scratchclone_test.go`, `clone290_test.go`, rerun here | yes |
| 2 | `origin` is the source's origin URL; `origin/*` are GitHub's | same | yes |
| 3 | A push runs the hook; a failing hook stops it | `TestAPushFromTheCloneRunsTheHook`, rerun here | yes |
| 4 | Cleanup removes only what loses nothing, names the rest | `TestRemove`, and 26 experiments here (F1, F8) | yes, with F8 |
| 5 | No here-document; `make lint` refuses a new one | `heredoc-check.test.sh` | yes, with F4 |
| 6 | `TMPPREFIX` next to `TMPDIR` | `sessiontmp_test.go`, rerun here | yes |
| 7 | realtime-messaging-platform targets | realtime-messaging-platform#162 is closed | closed; that diff not reviewed here |
| 8 | A live host run passes | `docs/work/290/live-2.log`, factory-fixture#21 | yes, on `a29103d` |
| D | Documents: `CONTRIBUTING.md`, `stages/execute.md`, `standards/hooks-and-checks.md`, `--help` | in the diff, and they match the code | yes, with F3 (c) |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link | no | the claims are linked or cite a commit or issue |
| L3 Reading outside the handed set | yes, listed | Read scope; F8's severity also rests on the handed clone's `factory.yaml` |
| L4 Go skill | no | F7's departure is now recorded in the skill's form, and its reason holds |
| L5 Terraform skill | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important, safety | claim-without-proof | **Cleanup deleted files git ignores, and didn't say so.** `Remove` now lists ignored files one by one and keeps the clone for any but the top-level `bin/factory`. The PR body, `--help` and the standard say the same. | Kept and named: a nested `*.log`; a nested ignored folder; a folder whose own `.gitignore` ignores itself; `sub/bin/factory`; `bin/factory.log`; a rule from a global `core.excludesFile`; a name with a newline, quotes and an accent; a name that starts with `:(exclude)`; an ignored folder that is a git repo, also deeper down or with an empty work tree, also at `bin/factory`. Also kept with `status.showUntrackedFiles=no`, `status.short`, `status.relativePaths=false` or `core.untrackedCache` set in the clone. The normal case still works: a clean clone, one with only the `bin/factory` binary or a link there, one with an empty ignored folder, and one with `status.branch`, `status.showStash`, `status.displayCommentPrefix` or `status.submoduleSummary` set are all removed. Turning the new check off, or dropping its `bin/factory` exception, fails `TestRemove`. | fixed |
| F2 | nice-to-have | test-gap | **Two of the four behaviours still have no test:** (a) the `e.Cleanup()` call and its `run: kept` output in `internal/run/cmd.go`; (b) passing `Hide: hide` to the wall in `cmd/factory/main.go`. | Mutated here: (a) and (b) survive their packages' tests. (c) the `GIT_*` filter and (d) `set-head --delete` are now caught by `TestNewIgnoresTheCallersGitVariables`. | open, in part |
| F3 | nice-to-have | docs-code-mismatch | **One of three places still lags:** (c) `standards/hooks-and-checks.md` line 129 says `git worktree add -b` works in the sandbox with `--no-track`, and line 131 says `.git/worktrees` is read-only there. `CONTRIBUTING.md` §3 step 1 and `skills/factory-run/SKILL.md` ("Worktrees, always") still give the worktree command. | Read on the head. (a) `TMPPREFIX` in the hook's paragraph and (b) `--render`'s clone in `--help` are fixed. | open, in part |
| F4 | nice-to-have | fail-open | **The lint misses some here-documents:** a delimiter that doesn't start with a letter or underscore, a `#!/usr/bin/env -S bash` shebang, a `# shellcheck shell=` line that isn't the first, and a `#!/bin/zsh` script. | Rerun here on `<<1` and a zsh script: `heredoc-check: clean`, exit 0. The PR body says it stays open. | open |
| F5 | nice-to-have | other | **The recommended replacement leaks file descriptors in bash 3.2.** The standard now says so and gives the way round it. | macOS bash 3.2.57, limit 256: inside a function, the loop stopped after 350 of 1,500 passes. With the inner read in a function called in `$( )`, all 1,500 ran. The plain loop outside a function didn't leak here, so the sentence is a little broader than what I measured, on the safe side. | fixed |
| F6 | nice-to-have | other | **Committed logs held local paths.** `red-4.log` and `live-1.log` no longer do. | A search of `docs/work/290` finds no home-folder path but a test's made-up one. The gate logs still print the system temp folder, as three files under `docs/work` on `main` print temp paths. | fixed |
| F7 | nice-to-have | other | **G-CTX-1:** `Make` and `Clear` start from `context.Background()`. | `// go-skill: G-CTX-1: <reason>` is on both, and the reason holds: the run loop has no context, and only local git runs. | fixed |
| F8 | nice-to-have | fail-open | **Two states still pass the cleanup and are lost.** (a) `bin/factory` as a folder: the exception covers everything under it. (b) A git submodule in the clone: a file its own rules ignore, or a commit made in it and never pushed while the outer commit is. The outer `git status` and `rev-list` show neither. | `Remove` returned nil and the clone was gone for `bin/factory/notes`, for an ignored `x.log` in a submodule, and for an unpushed submodule commit. An untracked file in a submodule was kept. | open. For (a), except `bin/factory` only when it is a regular file; for (b), refuse a clone that has a submodule. |

**Why F8 is nice-to-have, and not in `safety`.** What it loses is real, but I found nothing in the factory that produces either state. `make install` writes `bin/factory` as a file. None of the three repos in `factory.yaml` has a `.gitmodules`, and `New` never checks a submodule out. An agent would have to add a submodule or make that folder itself, which I read as outside the item's threat class, *mistakes* on input the factory produces. If a target repo gains a submodule, (b) becomes important.

### Also checked

- **Never worse than `main`:** the guard scripts (`hooks/claude-delete-guard`, `hooks/lib/delete-guard-analysis.sh`, `.githooks/pre-push`) change only the form of their input, from here-strings to process substitutions, and the gate's suites for them pass. I found no check that is weaker.
- **Fix range:** the code change since review 1 only adds refusals to `Remove`. A target repo whose checks leave ignored build output keeps its clones, each named in the run's output.
- **ADR amendments:** `scripts/adr-amendment-check.sh dd87aa1 6750e6e`: no ADR changed.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Top-level file lists of realtime-messaging-platform, factory-fixture and ai-software-factory on GitHub | whether a target repo has submodules | yes, F8's severity |
| factory-fixture#21; the state of #293, #296 and realtime-messaging-platform#162 | cited in the PR body | claims table only |
| `.gitignore` of realtime-messaging-platform; `Makefile` of factory-fixture | what ignored files a normal run leaves | no |

## Not checked

- `make ci-local` as a whole, and `test-macos`, which was still queued at this head. The gate log covers the shell suites and native Go tests on macOS.
- A live run on `6750e6e`: there is none. The cleanup on this head is shown by tests only.
- The Go experiments ran in the pinned Linux container (git 2.47.3). On macOS (git 2.50.1) I ran only the new `git status` command: it listed the ignored files and left `bin/factory` out.
- `scripts/public-artifact-check.sh` on the PR body: it needs the private deny file. Read by eye, the body has no local path or wiki-link.
- A sandboxed `run.sh --render`.

## Raise the bar (not blocking)

- Remove a `--render` clone after the prompt check, or print the command that does.
- Say in the `run: kept` line how many ignored files there are, not only the first.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-29 | Review attempt 2 of PR #297 against #290. |
