---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#290
created: 2026-12-29
attempt: 1
verdict: fail
safety: [F1]
findings:
  - {id: F1, severity: important, kind: claim-without-proof, status: open}
  - {id: F2, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F3, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F4, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F5, severity: nice-to-have, kind: other, status: open}
  - {id: F6, severity: nice-to-have, kind: other, status: open}
  - {id: F7, severity: nice-to-have, kind: other, status: open}
---

# Work item 290: review against the ticket

**Spec source:** issue ae-lexs/ai-software-factory#290. **Diff:** PR #297, `main...13d67b999096f7f5d851b1549125aae465f21772` (last code commit a29103d).
**Reviewer:** an independent agent, 2026-12-29, given the spec, the diff, the PR body, the check results and a clone at the head. **Attempt:** 1

One finding blocks. Cleanup deletes files that git ignores without naming them, while done-when 4 and the PR body say nothing is lost. The rest of the change held up under the experiments below.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Short public form: problem, measurements, decision, done-when, out of scope, threat class. No separate test or measurement plan. |
| Decision section: every concern answered; no needs-human-approval left | Yes, five rows, all decided |
| Definition of done: each item testable; Documents row present | Eight testable items; no Documents row. The PR body lists the documents. |

**Grade:** usable with the gaps above. Done-when 4 says "nothing in it would be lost" and doesn't say whether files git ignores count (F1).

## Diff stat

55 files outside `docs/work`, +1128 -225 (`git diff --stat dd87aa1 HEAD -- . ':!docs/work'`). No predicted file set was handed over.

| Area | Files | Inside the spec? |
|---|---|---|
| Scratch clones and cleanup | `internal/scratchclone`, `internal/run`, `internal/runattempt` | yes |
| Skill-eval wall | `internal/skilleval`, `cmd/factory` | yes, a consequence of the clones |
| Here-documents, `TMPPREFIX` | `scripts`, `hooks`, `.githooks`, `Makefile`, `internal/sessiontmp` | yes |
| Assignee | `internal/prompt`, `stages/execute.md` | no; recorded as an exception in the PR body |

## Red-first proof

| Red commit | Failing output | Precedes the implementation? |
|---|---|---|
| `995ed86` | `docs/work/290/red-1.log`: `undefined: New`; the snapshot is a worktree; no `TMPPREFIX`; no here-document check | yes, before `1542346` |
| `5379523` | `docs/work/290/red-2.log`: snapshot holds `.git` and labels; hidden untracked files; source tags | yes, before `5139a05` |
| `4073bbc` | `docs/work/290/red-3.log`: the prompt has no assignee | yes, before `b004fdb` |
| `c930f24` | `docs/work/290/red-4.log`: a finished clone is kept for `pr-body.md` | yes, before `35fe374` |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| Every working copy is a clone, never a worktree | `internal/run/exec.go` (`worktree`), `internal/runattempt/runattempt.go` (`snapshot`) | holds |
| Making the clone writes nothing in the source | `TestNewIsACloneOfGitHubNotAWorktree`; repeated here with 9,000 files in the source, eight clones | holds |
| "Cleanup loses nothing" | `internal/scratchclone/scratchclone.go` (`Remove`) | **does not hold** for files git ignores (F1) |
| No factory script uses a here-document, and lint refuses a new one | `scripts/heredoc-check.sh`; my own search of tracked files found none left | holds for today's scripts; the lint misses some forms (F4) |
| The snapshot has no git data and no labels | `TestFactoryHomeIsTheSnapshotSHA` | holds |
| The wall hides a clone's source and the run folders | `internal/skilleval/wall_test.go`, `cmd/factory/runfolders290_test.go` | holds; the wiring between them isn't tested (F2) |
| Two live runs, one review PASS each, assignee is the operator | factory-fixture#19 and #21: author and assignee `ae-lexs`, commits by the agent account, `review.md` verdict `pass` | holds |
| The second run removed its clone and added no worktree | `docs/work/290/live-2.log` | holds |
| The gate passes on a29103d | `docs/work/290/gate-a29103d6d1dafd2508d817312a27d82f6004289b.log`, last line | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Working copies by `git clone --local`; source untouched | tests above | yes |
| 2 | `origin` is the source's origin URL; `origin/*` are GitHub's | `scratchclone_test.go`, `clone290_test.go` | yes |
| 3 | A push runs the hook; a failing hook stops it | `TestAPushFromTheCloneRunsTheHook`, a real push | yes |
| 4 | Cleanup removes only what loses nothing, names the rest | `TestRemove`; experiment in F1 | **no** (F1) |
| 5 | No here-document; `make lint` refuses a new one | `heredoc-check.test.sh`: 23 passed, macOS bash 3.2 | yes, with F4 |
| 6 | `TMPPREFIX` next to `TMPDIR` | `sessiontmp_test.go` | yes |
| 7 | realtime-messaging-platform targets | realtime-messaging-platform#162, closed by its #163 | closed; that diff not reviewed here |
| 8 | A live host run passes | `docs/work/290/live-2.log`, factory-fixture#21 | yes |
| D | Documents: `CONTRIBUTING.md`, `stages/execute.md`, `standards/hooks-and-checks.md`, `--help` | all in the diff | yes, with F1 and F3 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link | no | the claims are linked or cite a commit; F1 is a linked claim its link doesn't support |
| L3 Reading outside the handed set | yes, listed | Read scope; no finding rests on it alone |
| L4 Go skill | yes | `internal/scratchclone/scratchclone.go` (`Make`, `Clear`), F7 |
| L5 Terraform skill | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important, safety | claim-without-proof | **Cleanup deletes files git ignores, and doesn't say so.** `Remove` reads `git status --porcelain --untracked-files=normal`, which leaves out ignored files, then deletes the clone. Done-when 4 allows removal only when "nothing in it would be lost" and wants any other clone kept and named. The PR body says "Cleanup loses nothing", and `run.sh --help` says a clone goes when it has "no uncommitted file". Only a code comment on `Remove` says ignored files don't count. The factory's own `.gitignore` ignores `*.log` outside `docs/`, `.env*` and `*-key.json`, so a child's test log at the top of its clone is lost. `main` never removed a working copy, so this loss is new. | Experiment on the head: a clone with `*.log` in a pushed `.gitignore` and an ignored `red.log` holding text. `Remove` returned nil and the clone was gone. No test covers an ignored file. | open. Either keep and name a clone that holds ignored files (with an allowance for known build output such as `bin/`), or have the decision recorded in the spec and stated in the PR body, `--help` and `standards/hooks-and-checks.md`, with a test. |
| F2 | nice-to-have | test-gap | **Four behaviours can be removed with their packages' tests still green:** (a) the `e.Cleanup()` call and its `run: kept` output in `internal/run/cmd.go`; (b) passing `Hide: hide` to the wall in `cmd/factory/main.go`; (c) dropping `GIT_*` variables in `scratchclone.go` (`git`); (d) `remote set-head origin --delete` in `New`. Only the live runs show (a). | Each was mutated in a throwaway copy; `go test` passed on `internal/run` and `cmd/factory` for (a), `cmd/factory` for (b), `internal/scratchclone` for (c) and (d). Five other mutations were caught. | open |
| F3 | nice-to-have | docs-code-mismatch | **Three places in the documents lag the code:** (a) `standards/hooks-and-checks.md` line 82 still says the session hook writes only `export TMPDIR`; `TMPPREFIX` is named only at line 209; (b) `--help` describes cleanup "at the run's end" but doesn't say that a `--render` clone is never removed (`render` in `internal/run/cmd.go` doesn't call `Cleanup`); (c) `standards/hooks-and-checks.md` line 129 says `git worktree add -b` works in the sandbox with `--no-track`, and line 131 says `.git/worktrees` is read-only there. `CONTRIBUTING.md` §3 step 1 and `skills/factory-run/SKILL.md` ("Worktrees, always") still give the worktree command. | the lines named | open |
| F4 | nice-to-have | fail-open | **The lint misses some here-documents:** a delimiter that doesn't start with a letter or underscore (`<<1`, `<<"!"`, `<<$X`), a `#!/usr/bin/env -S bash` shebang, a `# shellcheck shell=` line that isn't the first, and a `#!/bin/zsh` script. The header calls it a heuristic but doesn't list these. | Four such files in a throwaway repo: `heredoc-check: clean`, exit 0. No tracked factory script has one today. | open |
| F5 | nice-to-have | other | **The recommended replacement leaks file descriptors in bash 3.2.** A builtin `read … < <(…)` inside a loop that is itself fed by `< <(…)` keeps one descriptor per pass. At a limit of 256 the outer loop ends early, with one stderr line. The standard and the lint's message recommend the form without this limit. | macOS bash 3.2.57, `ulimit -n 256`: a 1,500-line loop stopped after 249 passes. `grep` in the same place, and a `for` loop, were fine. I searched the changed scripts and found no loop of this shape; `count_of` in `scripts/shellcheck-baseline.sh` runs in a subshell. | open; one sentence in the standard is enough |
| F6 | nice-to-have | other | **Committed logs hold local paths:** `docs/work/290/red-4.log` has a path in the operator's home folder, and `docs/work/290/live-1.log` a temp-folder path. The gate for this rule covers the PR body and tracker comments, not logs. | `standards/public-artifacts.md`, *Where it is a gate* | open |
| F7 | nice-to-have | other | **G-CTX-1:** `Make` and `Clear` start from `context.Background()` inside a library package. The doc comment gives the reason (the run loop has no context, local git only), and it holds, but not in the skill's `// go-skill: G-CTX-1: <reason>` form. Rated below the lens's default because the reason is recorded. | `internal/scratchclone/scratchclone.go` | open |

### Tried, and it held

- **Lost commits:** a commit on a side branch then deleted, on a detached HEAD left behind, in a linked worktree of the clone, and after a failed push: each clone was kept. So was one with a nested git repo.
- **Paths:** a scratch folder reached through a symlink whose name has a space and a quote, and an item folder with a space: made and removed correctly.
- **Sources:** a linked worktree and a shallow clone both work as the source.
- **Background git work:** with 9,000 files in the source, no `gc` was seen, and removing `.git` at once succeeded.
- **Hooks and identity:** the source's local `user.email` isn't carried into the clone. That is safe, because `run-attempt` and `identityEnv` set the agent's identity in the environment.
- **Objects no longer shared:** `commitReview` now fetches the review commit into the target clone, and a test fails without it.
- **Not detected, by choice:** an edit to a file marked `--assume-unchanged`, and a stash the child itself dropped. Both need a deliberate step, so they are not findings.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| factory-fixture#19, #21 and their `review.md` files | the PR body's live-run claims | claims table only |
| #293, #296, realtime-messaging-platform#162 | cited in the PR body | claims table only |
| `.gitignore` of realtime-messaging-platform | how common ignored files are in a target repo (`tmp/`, `*.out`, `.env`) | no; F1 rests on this repo's own `.gitignore` |

## Not checked

- `make ci-local` as a whole, and `test-macos`, which was still queued at this head. The gate log covers the shell suites on macOS.
- The deletion guard's analysis, compared with `main` on the same commands. My comparison script was refused by the installed guard, so I rely on the gate's 338 passing cases.
- `scripts/public-artifact-check.sh` on the PR body: it needs the private deny file. Read by eye, the body has no local path or wiki-link.
- A sandboxed `run.sh --render`, and the behaviour of here-documents inside the sandbox.

## Raise the bar (not blocking)

- Remove a `--render` clone after the prompt check, or print the command that does. Each is now a full copy of the repo's objects.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1 is open)
- [ ] Every document in the definition of done updated and matching the code (F1, F3)
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-29 | Review attempt 1 of PR #297 against #290. |
