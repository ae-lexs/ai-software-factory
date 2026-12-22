---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#218
created: 2026-12-22
findings:
  - {id: F1, severity: important, kind: claim-without-proof, status: open}
  - {id: F2, severity: important, kind: other, status: open}
  - {id: F3, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F6, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 218: review against the ticket

**Spec source:** issue #218. **Diff:** PR #226, `main...7298fc83b98410646ff7806d64e87595f6162406`. Planned PR 2 of 3: part (b), done-when 3 to 5. Parts (a) and (c) are out of scope and not graded.
**Reviewer:** independent Claude agent, 2026-12-22, fresh context: spec, diff, PR body, the head's tree and the check logs. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem with evidence, done-when, scope and class are present; the test plan is done-when 5. No measurement plan |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | The split in three PRs is attributed to Alexis, 2026-12-21. No open decision for part (b) |
| Definition of done: each item tagged and naming an artifact; Documents row present | Done-when 3 to 5 are testable. Not tagged, and no Documents row for part (b) |

**Grade:** usable as is for part (b).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| The limit | `internal/netcall/`, `scripts/lib/net.sh`, `cmd/factory/main.go` | yes |
| Callers | `internal/run/exec.go`, `internal/runattempt/runattempt.go`, `internal/preflight/preflight.go`, `scripts/tracker-gh.sh`, `scripts/merge-checks.sh` | yes |
| Tests and evidence | `internal/run/timeout218_test.go`, `internal/netcall/netcall_test.go`, two shell suites, `docs/work/218/red-3.log`, `red-3b.log` | yes |
| Documents and pin | `adapters/github-issues.md`, `internal/run/cmd.go` (help), `factory.yaml` (0.29.0) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `b38657e` | `docs/work/218/red-3.log`: the hung fetch, `gh` call and board write, and the bare script calls | yes, before `a083236` |
| `a82d8df` | `docs/work/218/red-3b.log`: a hung branch fetch gave a worktree from `main` | yes, before its fix `8619556` |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| Every `gh` call and remote `git` call of the two commands has a limit | `shEnv` (`internal/run/exec.go`), `git` (`internal/runattempt/runattempt.go`), `Exec.Output` (`internal/preflight/preflight.go`), `call` (`scripts/tracker-gh.sh`), five calls in `scripts/merge-checks.sh`. I listed every `exec.Command` site and every script call; none is bare | holds |
| An override can't turn the limit off | `For` (`internal/netcall/netcall.go`), `TestFor`: 0, 601, `off` and others refused | holds |
| At the limit the call's process group is killed | `bounded`; the stub's two pids are gone in the Go and `tracker-gh` tests | holds for the group; a nested group survives (F4) |
| The error names the call and its limit, and the run parks or stops with it | Direct calls and `tracker-gh.sh`: yes. `merge-checks.sh`'s check reads: the reason is lost | **does not hold (F1)** |
| A hung board write is never sent again | `set-stage` (`scripts/tracker-gh.sh`); the test counts one write | holds |
| Only `git ls-remote`'s "not found" starts from `main` | `worktree` (`internal/run/exec.go`), `TestAHungBranchFetchGivesNoWorktree` (hung, missing and present branch) | holds |
| `git push` has 30 minutes | `PushLimit`, `TestFor` | holds; see F2 for what a stop does to it |
| `factory timeout` passes stdin, stdout, stderr and the exit code | `TestMainPassesTheCommandThrough`; SIGTERM to it ended its child, exit 143 | holds |
| Gate and native race run pass on `7298fc8` | both logs in the handed set | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 3 | Every board, git and GitHub call has a timeout | the call sites above | yes |
| 4 | A clear stop reason naming the call and its limit; parks or stops; no process left | F1: four callers get an empty reason | **no** |
| 5 | Tests, red first, for a hung board write and a hung `git fetch` | `red-3.log`; `TestAHungFetchEndsAtItsLimit`; the hung cases of `tracker-gh.test.sh`, all green when I ran them | yes |
| D | Documents: `adapters/github-issues.md`, help texts | `factory run --help` promises the reason F1 shows missing; F5 | partly |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | claims link commits, logs or #218; the local logs carry a reason |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | yes | G-CONC-3 and G-SHUT-1: `Bounded` in `internal/netcall/netcall.go`, used by `shEnv` in `internal/run/exec.go` (F2) |

Failure classes K1 to K5 (`standards/hooks-and-checks.md`): no fail-open found. A missing binary, a refused override and a call at its limit all fail the caller.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | claim-without-proof | **A check read that hangs in `merge-checks.sh` parks or stops the run with an empty reason.** The script captures `evaluate 2>&1` (lines 256, 258) and prints it on stdout (line 259), so the line naming the call and its limit goes to stdout. All four callers report stderr only: `MainGreen`, `waitChecks` and `Merge` (`internal/run/exec.go`), and `CI` (`internal/iteration/iteration.go`). This covers the `check-runs`, `statuses` and `actions/jobs` reads, the ones `--wait` polls. Done-when 4, the PR body and `factory run --help` all promise the named reason. The empty reason predates this PR for other failed reads, but the promise is this PR's. The suite misses it: its stub hangs every call, so the script stops at the earlier `compare` read, which does write to stderr, and `check` doesn't tell the streams apart | Stub `gh` that answers `compare` and hangs on `check-runs`, limit 2 s, the real script: exit 2, reason on stdout, stderr empty, with and without `--wait`. Through the Go callers: `merge-checks.sh o/r: exit 2: ` (`MainGreen`), `merge-checks exit 2: ` (`waitChecks`), `merge-checks.sh exit 2: ` (`CI`), nothing after the colon. `Merge` by reading: same `must` path as `MainGreen` | open. Not a safety finding: the run still stops |
| F2 | important | other | **Stopping `factory run` no longer stops the network call it is in.** Each direct call now has its own process group, so a Ctrl-C or a signal to the run's group doesn't reach it. `main` catches SIGINT, SIGTERM and SIGHUP into a context, but `runloop.Main` isn't given it, and `Bounded` waits on the limit alone. So an operator can't end a hung fetch before 120 s. A `git push` in `commitReview` can go on for up to 30 minutes, and can still land after the run was killed. On `main` the call shared the run's group and a Ctrl-C ended it. This breaks invariants G-CONC-3 and G-SHUT-1. `run-attempt` and `preflight` pass their context and aren't affected | `factory run` with a stub `git` that takes 10 s, the signal sent to the run's process group after 2 s. Head: SIGINT ignored, `git` finished its work, the run ended 8.6 s later; after SIGKILL, `git` was still running and finished. The same tree with only `shEnv`'s limit switched off: SIGINT ended `git` and the run at once; after SIGKILL nothing was left. The push case is by reading: it uses the same `shEnv` | open. Not a safety finding: the push is never forced and nothing is lost |
| F3 | nice-to-have | test-gap | **What decides "a network call" misses some spellings, and nothing would say so.** (a) `netcall.Is` returns false for `git -c k=v fetch`, `git --git-dir=D fetch`, `git --no-pager fetch`, `git remote update` and `git submodule update`, so such a call would run with no limit. (b) `TestEveryScriptNetworkCallHasALimit` doesn't catch `echo "$(gh ...)"`, `{ gh ...; }`, `VAR= gh ...`, `command gh ...`, `git -c k=v fetch` or `git remote update`. (c) No test covers the Go side: a new bare `exec.Command("gh", ...)` would pass. No call at this head uses any of these | a throwaway test over `Is` and the test's own pattern | open |
| F4 | nice-to-have | other | **SIGKILL at the limit leaves a nested call running.** A `factory timeout` inside a killed group dies without ending its own child, which is in another group and then has no limit. A SIGKILL to `factory timeout` does the same, though its help says a signal that stops it stops the group. In a run this needs a push at its 30 minutes, inside the hook's suites. SIGTERM first, then SIGKILL after a grace, as `run-attempt` does for its child, would close it | An outer limit of 2 s around an inner `factory timeout`: exit 124, the inner child still running with parent 1 | open |
| F5 | nice-to-have | docs-code-mismatch | **Texts that don't say what happens at the limit.** (a) `adapters/github-issues.md` has it only in the changelog: the **set stage** row still gives exit 1 only for a read-back that differs, and the cost and back-off section has no limit. (b) `scripts/sync-check.sh` line 33 follows a hung board read with "is not on its Project", which is false; the true reason is on the line before it, and the item is then skipped as "the claim was refused". (c) The PR body's **Not limited** list omits the container image pulls that `gate-check.sh`'s targets and the pre-commit hook inside `commitReview`'s `git commit` can make (`scripts/gitleaks-scan.sh`, an image on `ghcr.io`) | (a) and (c) by reading; (b) run with a hung stub `gh`: both lines printed, exit 1 | open |
| F6 | nice-to-have | claim-without-proof | The PR body says each hung case in Go also checks that no process is left. `TestMainAtTheLimit` (`internal/netcall/netcall_test.go`) starts a background `sleep` and doesn't check it; the three in `internal/run` do | by reading | open |

## Read scope

Only the handed set.

What I ran, on a copy of the head built as 0.29.0, with stub `gh` and `git` only:
- `go test -race` on `internal/netcall` and `internal/preflight`, and the hung-call and worktree tests of `internal/run`: ok.
- `scripts/tests/tracker-gh.test.sh`: 66 passed. `scripts/tests/merge-checks.test.sh`: 114 passed.
- The experiments named in the findings, and a real `git fetch` killed mid-pack: no lock or partial pack was left.

Not run: the full suites (taken from the handed logs), a `git push` at its limit, and CI on GitHub, which was still running when the set was built.

## Raise the bar (not blocking)

- A command that asks for input on the terminal (an SSH passphrase, a git password) now stops until its limit, since its group is in the background: tested with a read from `/dev/tty`. Setting `GIT_TERMINAL_PROMPT=0` would make git's own prompt fail at once.
- For F1, one fix serves every caller: `merge-checks.sh` prints its output on stderr too when it exits 2.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F1 and F2 are open
- [ ] Every document in the definition of done updated and matching the code: `factory run --help` doesn't match until F1 is fixed
- [ ] Head still green after this commit

**Verdict: FAIL.** Two important findings are open, F1 and F2. Neither is a safety finding.

## Changelog

| Date | Change |
|---|---|
| 2026-12-22 | Review attempt 1 of PR #226 against #218, part (b). |
