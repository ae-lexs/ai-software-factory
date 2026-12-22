---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#218
created: 2026-12-22
findings:
  - {id: F1, severity: important, kind: claim-without-proof, status: fixed}
  - {id: F2, severity: important, kind: other, status: fixed}
  - {id: F3, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F6, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: N1, severity: important, kind: docs-code-mismatch, status: open}
  - {id: N2, severity: nice-to-have, kind: other, status: open}
  - {id: N3, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 218: review against the ticket

**Spec source:** issue #218. **Diff:** PR #226, `main...2c808ed036588fa6287debfd71dc9b5bb6b31db3`. Planned PR 2 of 3: part (b), done-when 3 to 5. Parts (a) and (c) are out of scope and not graded.
**Reviewer:** independent Claude agent, 2026-12-22, fresh context: spec, diff, PR body, the head's tree, review attempt 1 and the check logs. **Attempt:** 2

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem with evidence, done-when, scope and class are present; the test plan is done-when 5. No measurement plan |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | The split in three PRs is attributed to Alexis, 2026-12-21. No open decision for part (b) |
| Definition of done: each item tagged and naming an artifact; Documents row present | Done-when 3 to 5 are testable. Not tagged, and no Documents row for part (b); the PR body's Documents table is used below |

**Grade:** usable as is for part (b).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| The limit | `internal/netcall/`, `scripts/lib/net.sh`, `cmd/factory/main.go` | yes |
| Callers | `internal/run/exec.go`, `internal/runattempt/runattempt.go`, `internal/preflight/preflight.go`, `scripts/tracker-gh.sh`, `scripts/merge-checks.sh`, `scripts/sync-check.sh` (message) | yes |
| Tests and evidence | `internal/run/timeout218_test.go`, `internal/netcall/netcall_test.go`, two shell suites, `docs/work/218/` (three red logs, the reviews) | yes |
| Documents and pin | `adapters/github-issues.md`, `internal/run/cmd.go` (help), `factory.yaml` (0.29.0) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `b38657e` | `docs/work/218/red-3.log`: the hung fetch, `gh` call and board write, and the bare script calls | yes, before `a083236` |
| `a82d8df` | `docs/work/218/red-3b.log`: a hung branch fetch gave a worktree from `main` | yes, before `8619556` |
| `5a5fa85` | `docs/work/218/red-3c.log`: a signal didn't stop the call, SIGTERM wasn't sent first, a hung check read left stderr empty | yes, before `dac4595` |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| Every `gh` call and remote `git` call of the two commands has a limit | `shEnv` (`internal/run/exec.go`), `git` (`internal/runattempt/runattempt.go`), `Exec.Output` (`internal/preflight/preflight.go`), `call` (`scripts/tracker-gh.sh`), five calls in `scripts/merge-checks.sh`. I listed every non-test `exec.Command` and every script line with `gh`, `curl` or remote `git`: none is bare but the two scripts the PR names | holds |
| An override can't turn the limit off | `For` (`internal/netcall/netcall.go`), `TestFor` | holds |
| At the limit: SIGTERM to the group, SIGKILL 5 s later if it is still there | `bounded`, `TestTheLimitAsksBeforeItKills` | holds for the call; SIGKILL can come at once for the rest of its group (F4) |
| The error names the call and its limit | direct calls, `tracker-gh.sh`, and now `merge-checks.sh`'s check reads on stderr | holds (F1 fixed) |
| Stopping the run stops its call: SIGINT, SIGTERM and SIGHUP are passed on | `Bounded`, for the calls the Go code makes itself. Ctrl-C also ends a script's call, through the terminal's group. A SIGTERM or SIGHUP sent to the run doesn't reach a script's call | **does not hold for script calls (N1)** |
| A board write that hung is never sent again | `set-stage`; the test counts one write | holds at the limit; one other path in N2 |
| Only `git ls-remote`'s "not found" starts from `main` | `worktree`, `TestAHungBranchFetchGivesNoWorktree` | holds |
| `git push` has 30 minutes | `PushLimit`, `TestFor` | holds |
| Gate and native race run pass on `2c808ed` | both logs in the handed set | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 3 | Every board, git and GitHub call has a timeout | the call sites above | yes |
| 4 | A clear stop reason naming the call and its limit; parks or stops; no process left | F1 fixed; the hung cases leave nothing. A nested call can survive in a corner case (F4) | yes |
| 5 | Tests, red first, for a hung board write and a hung `git fetch` | `red-3.log`; green when I ran them | yes |
| D | Documents: `adapters/github-issues.md`, the help texts, `sync-check.sh`'s message | `factory run --help` contradicts the code on SIGTERM (N1); small gaps in N3 | **no** |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | claims link commits, logs or #218; the local logs carry a reason |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no new break | The `Wait` goroutine in `bounded` is always waited for (G-CONC-1, G-CONC-3), and the race detector is clean. G-SHUT-1 now holds for direct calls. Script calls have no stop path of their own, as on `main` (N1) |

Failure classes K1 to K5 (`standards/hooks-and-checks.md`): no fail-open found. A missing binary, a refused override, a call at its limit and a stopped call all fail the caller.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | claim-without-proof | Review 1: a hung check read in `merge-checks.sh` gave an empty reason. On exit 2 the output now goes to stderr too. It is printed on both streams; the four callers in Go read them apart, and nothing in the repo merges them, so only a person sees it twice | the two "218 F1" cases of `merge-checks.test.sh`, with and without `--wait`, read stderr alone: pass | fixed |
| F2 | important | other | Review 1: a stop didn't reach a call the run makes directly. It now does | SIGTERM to the process during a hung `gh` call through `must`: back at once. SIGINT during a real `git push` with a slow pre-push hook: back at once, nothing pushed, the hook's nested call gone, 3 of 3. `TestBoundedEndsWithASignal`: pass | fixed; what the new text claims beyond this is N1 |
| F3 | nice-to-have | test-gap | **Partly fixed.** Every spelling review 1 named is now recognised. Still open: (a) the Go side has no completeness test, and the PR body doesn't say so; (b) `bareCall` misses `echo "x"; gh api y` and `warn "x" && gh api y` (it drops the rest of the line), and `until`, `time`, `xargs` or `timeout 5` before `gh`, `x=1 y="${z}" gh ...`, `git --git-dir X fetch`, `/usr/bin/gh`; (c) it flags `log "then gh api x"`, a message; (d) `netcall.Is` is false for `git remote show origin`, `git remote -v update`, `git remote add -f`, `git submodule --quiet update`, `git submodule add`, `git archive --remote=`, `git --config-env a=b fetch`, `git --attr-source t fetch`. So the PR body's "fails on any script line" is too wide. No call at this head uses any of these | a throwaway test over both functions | open |
| F4 | nice-to-have | other | **Partly fixed.** SIGTERM now comes first, and a nested call normally ends. But `bounded` sends SIGKILL as soon as the group's leader has exited, not after the grace, so a nested `factory timeout` can be killed before it has ended its own child. The comment on `limitGrace` says that can't happen. On a stop, both graces are 1 s, so a nested call that ignores SIGTERM can also outlive a leader that waits | An outer limit around a nested `factory timeout`: idle machine, nothing left; 60 at once under CPU load, 1 nested child left running. With a nested command that ignores SIGTERM: left running at the limit, on a stop, and from a push's hook. Waiting out the grace while the group still has a process would close it | open |
| F5 | nice-to-have | docs-code-mismatch | Review 1's three texts: the adapter's **set stage** row and its new **Limit** line, `sync-check.sh`'s message, and the PR body's **Not limited** list | read against the code | fixed; a new gap in the **Limit** line is in N3 |
| F6 | nice-to-have | claim-without-proof | **Partly fixed.** `TestMainAtTheLimit` now checks its process. The PR body still says each hung case in Go does: the first half of the new `TestTheLimitAsksBeforeItKills` starts a background `sleep` and doesn't check it | by reading | open |
| N1 | important | docs-code-mismatch | **`factory run --help` says "Ctrl-C or SIGTERM to the run stops the call it is in". For a call made by a script, SIGTERM doesn't.** `shEnv` passes signals on only when `netcall.Is` is true for the command itself; a script is started with a plain `cmd.Run`, and `main` catches the signal, so nothing happens. That covers every board read and write, every park comment and every check read, including the board write that hung for 31 minutes in the issue. The call goes on to its limit, and `merge-checks.sh --wait` goes on polling. The PR body makes the same claim, for SIGINT, SIGTERM and SIGHUP. Ctrl-C at a terminal does work for scripts, because it signals the whole group. The behaviour is as on `main`; the promise is new. Either the two texts say "a call it makes itself", or `shEnv` passes the signal to the script's processes too | A hung board write through `must` and the real `tracker-gh.sh`, limit 10 s, SIGTERM to the process after 1.5 s: back only at 10.8 s, with the limit's reason. The same with a direct `gh` call: back at 1.5 s. SIGINT to the group during the script's call: back at once, one write, 6 of 6 | open. Not a safety finding: the call still ends at its limit, and nothing is lost |
| N2 | nice-to-have | other | **A signal the process was told to ignore isn't ignored, and it can resend a board write.** `Bounded`'s comment says such a signal stays ignored. `main` calls `signal.NotifyContext` for all three signals first, which ends the ignoring, so `signal.Ignored` is false in the real binary. With SIGHUP or SIGINT ignored (`nohup`, or a background job of a shell without job control), `set-stage` run on its own keeps going while `factory timeout` stops the call. Its line says "stopped: context canceled", which `set-stage`'s check for "no answer in" doesn't match, so it sends the write a second time. Scripts started by `factory run` aren't affected: they get default signal handling | `factory timeout sleep 6` started with SIGHUP ignored, then SIGHUP: exit 143 after 0.7 s. `set-stage` with SIGHUP ignored, SIGHUP to its group: two writes; with SIGINT ignored, two writes, 8 of 8. With default handling: one write, 4 of 4. The same stage is written twice, so nothing is lost | open |
| N3 | nice-to-have | docs-code-mismatch | **Two texts about exit codes.** (a) `adapters/github-issues.md` (**Limit** and the v0.7 changelog row) and `tracker-gh.sh`'s header say an operation at its limit exits 1; `queue-fields` and `sub-issues` exit 2. (b) `factory timeout --help` gives no exit code for a stop by a signal; it is 143 for SIGINT and SIGHUP too, not 130 or 129 | (a) each operation but `comment` and `edit-body` run with a hung stub `gh`; (b) each signal sent once | open |

Every instance found of each kind is listed. No critical finding. One important finding is open, N1, and it isn't a safety finding.

## Read scope

Only the handed set.

What I ran, on a copy of the head built as 0.29.0, with stub `gh` and local `git` only:
- `go test -race` on `internal/netcall`, `internal/preflight` and `cmd/factory`, and the hung-call, script-completeness and review-commit tests of `internal/run`: ok. `go vet` on `internal/netcall` and `internal/run`: clean.
- `scripts/tests/merge-checks.test.sh`: 116 passed. `scripts/tests/tracker-gh.test.sh`: 66 passed.
- `scripts/public-artifact-check.sh` on the PR body: clean with its built-in patterns (the private-name list wasn't available).
- The experiments named in the findings, and SIGINT to the group of `merge-checks.sh --wait` during a hung read: it ended at once, with one read.

Not run: the full suites (taken from the handed logs), a `git push` at its 30-minute limit, a complete `factory run`, and CI on GitHub, which was still running when the set was built.

## Raise the bar (not blocking)

- A signal that arrives between two calls is lost: `main` catches it and `runloop.Main` isn't given the context. Measured: SIGINT 0.2 s before a call, and the call ran to its limit. After a stopped call the loop also goes on, to the park and the next item. Both are as on `main`. Passing the context to the loop would let one signal stop the run, and would fix N1 as well.
- `set-stage` could treat any line from `factory timeout:` as "may have landed", not only the limit's. That closes N2's second write.
- A command that asks for input on the terminal still waits until its limit; `GIT_TERMINAL_PROMPT=0` would make git's own prompt fail at once (review 1).

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: N1 is open
- [ ] Every document in the definition of done updated and matching the code: `factory run --help` doesn't match (N1)
- [ ] Head still green after this commit

**Verdict: FAIL.** One important finding is open, N1. It isn't a safety finding. F1, F2 and F5 are fixed.

## Changelog

| Date | Change |
|---|---|
| 2026-12-22 | Review attempt 2 of PR #226 against #218, part (b). |
