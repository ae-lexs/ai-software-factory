---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#192
created: 2026-12-14
findings:
  - {id: F1, severity: important, kind: other, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: important, kind: claim-without-proof, status: open}
  - {id: F4, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F5, severity: nice-to-have, kind: other, status: open}
  - {id: F6, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F7, severity: nice-to-have, kind: other, status: open}
---

# Work item 192: review against the ticket

**Spec source:** issue #192 (with #191 folded in) and its design comment of 2026-12-14. **Diff:** PR #206, `main...d190128`.
**Reviewer:** fresh-context reviewer child, 2026-12-14, context given: the handed set only (spec, PR body, diff, head tree, gate, `-count=200` and red logs, the review stage, lenses, hooks-and-checks standard, review template, #146's issue text). **Attempt:** 1

**Read scope:** only inside the handed set, plus one probe of my own run in the pinned Go container (`golang:1.26.11`, `--init`) against the head tree (F5). No tracker page, notes or other repo was read.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, reproduction, Done when, scope addition, design and tests are present. No decision table, no measurement plan (F7). |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | No decision section. The design comes from the Session A probe; threat class `mistakes` is stated; nothing needs human approval. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Items are not tagged pre- or post-merge (the live check can only run after the merge, since run-attempt needs `main`'s pin), and there is no Documents row (F7). |

**Grade:** usable with the gaps below (F7). The Done when and the design comment can each be checked against the diff.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| New package | `internal/procsweep/procsweep.go` (+256), `getsid_darwin.go`, `getsid_linux.go`, `procsweep_test.go` (+361) | yes (design 1, 3) |
| run-attempt | `internal/runattempt/runattempt.go` (+174 −20), `sweep_test.go` (+182), `clock_test.go`, `attempt3_test.go`, `sandbox_test.go`, `runattempt_test.go` | yes (design 2, 3, 4, 5) |
| CLI | `cmd/factory/main.go` | yes |
| Build, docs, pin | `Makefile` (`--init`), `docs/design/DESIGN.md`, `factory.yaml` (0.16.0) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `8d3fe94` (named in the PR body) | red-execute-1 log: `TestWatchdogKillsBashSession` and both `TestLeftoverBashSessionStopped` cases fail with "the backgrounded sleep … outlived" (the issue's bug, reproduced with a setsid stub); the procsweep tests fail on stubs ("not implemented"); `TestShellPrefixEnv`, `TestUserSettingsShellPrefixRefused`, `TestSweepFailureRefuses`, `TestSandboxWithClock` fail | The log matches the PR body's description. The handed set has no git history, so the commit order is taken from the PR body, not checked. |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| Design 1: `shell-prefix --record DIR COMMAND` records its session as `DIR/<sid>`, then execs `$SHELL -c COMMAND` (`/bin/sh` when unset) | `internal/procsweep/procsweep.go` (`Prefix`, `Record`); `getsid(0)`, `O_CREATE|O_NOFOLLOW`, `syscall.Exec` | holds. `Record` uses `getsid(0)`, so it records the right session whether or not the prefix is the leader. |
| Design 1: can't record means exit 2 and nothing run | `Prefix` returns 2 on usage, folder, session, write, SHELL and exec errors; `TestPrefixRefuses` (10 cases) asserts the command did not run | holds |
| Design 2: run-attempt sets the prefix to the snapshot's `bin/factory`, DIR `OUT/sessions` or `OUT/scratch/sessions` under `--sandbox` | `runattempt.go` `shellPrefix`; `TestShellPrefixEnv`, `TestSandboxWithClock` | holds |
| Design 2: user settings whose `env` sets the prefix are refused | `runattempt.go` `userPrefix`; `TestUserSettingsShellPrefixRefused` | holds for the file the child loads today (`--setting-sources user`, `$HOME/.claude/settings.json`, and the child's env has no `CLAUDE_CONFIG_DIR`). Project and local settings are not loaded (`--setting-sources user`), and the overlay may not hold `env` (`overlayTop`). Managed settings are listed as not covered. See the #146 notes. |
| Design 3: sweep with the group kill (TERM at hard, KILL after grace, KILL at every end, with or without the clock) | `launch` (no clock: `cmd.Run` then `sweep(SIGKILL)`), `runWatched` (TERM, KILL, end KILL); `context.WithoutCancel` so a cancel still sweeps | holds |
| Design 3: never its own pid or session, never sid ≤ 1, never a process older than the launch, never a session whose live leader started after its record | `Sweep` (`me`, `own`, `p.pid <= 1`, `p.start.Before(launched-slack)`), `records` (`sid <= 1`), `reused` | holds as worded. The worded guard covers only a **live** reused leader; a reused session whose leader has already exited is swept (F1). |
| Design 3: `ps -A -o pid= -o etime=`, same on macOS and Linux | `list`, `parseEtime` (`dd-hh:mm:ss` with the day and hour parts optional, `1-02:03:04` and `99-20:28:50` tested) | holds. Resolution is 1 s and the computed start is always at or after the true start; the 2 s `slack` absorbs that unless `ps` output is read more than about 1 s after it was computed (F4). |
| Design 4: a sweep that can't run refuses the attempt (exit 3, nothing recorded), the `run (attempt)` outcome unchanged | `sweepError`, `sweeper.wrap`, `attemptClock.run` reads `se.primary`; `TestSweepFailureRefuses` | holds |
| Design 5 / #191: `--init` in the go container; a zombie counts as gone | `Makefile` `go-test`; `clock_test.go` `alive`, `procState`, `gone` polls 2 s | holds; the gate log shows the `--init` command line |
| Done: `TestWatchdogKillsGroup` passes `-count=200` | count200 log: `ok … internal/runattempt 53.535s` | holds (the log shows the package result; the PR body gives the `-run` filter) |
| Done: CI's `go` job green on 3 runs of one head | not in the handed set; the PR body says the job was "re-run to show 3 green runs", with no run links | not shown (F3) |
| Done: the live check repeated | post-merge by necessity (run-attempt runs only `main`'s pin) | post-merge item, not checked here |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Every process the child started is stopped at hard and at the end, including Bash's new sessions | `TestWatchdogKillsBashSession`, `TestLeftoverBashSessionStopped` (clock and no clock), gate PASS d190128 | yes, for the case tested; F1 and F2 are the gaps |
| 2 | A test where the child's Bash backgrounds a process, gone after the kill | as above (stub child, Perl `POSIX::setsid`) | yes |
| 3 | #191: orphans reaped, zombie treated as gone, `-count=200` | `Makefile`, `clock_test.go`, count200 log | yes |
| 4 | CI `go` job green on 3 runs of one head | not shown (F3) | not shown |
| 5 | Live check repeated | post-merge | post-merge |
| D | Documents: `factory run-attempt --help`, `factory shell-prefix --help`, `factory --help`, `docs/design/DESIGN.md`, `Makefile` comment (the PR's table; the spec has no Documents row, F7) | all in the diff; each matches the code, except that the help's reused-pid wording reads as complete where the code covers only a live leader (F1) | yes, with F1 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | yes | PR body, Verification: the gate PASS line, the `-count=200` result, the 3 green `go` runs (F3) |
| L3 Reading outside the handed set | no | see Read scope |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | other | **A recorded session id can match an unrelated session after a PID wrap, and the sweep then SIGKILLs a process it never recorded.** A recorded sid N is a pid. Once the child's session N is empty, the kernel may hand pid N out again. If the new N becomes the leader of another session (any Claude Code Bash command in the operator's own session or in another lane's child, which is exactly the "new session, background something, exit" pattern this issue describes) and that leader exits before the sweep, its backgrounded process has sid N, started after the launch, and the leader is no longer in the `ps` list, so `reused` can't drop it: the end-of-attempt SIGKILL reaches it. The guard covers only a live reused leader. On macOS pids wrap at 99,999, so a wrap within a long attempt that runs shell test suites is plausible. Consequence: a SIGKILL to the operator's or another lane's process, which can lose data. The help text presents the reused-pid guard without saying the dead-leader case is open. | `internal/procsweep/procsweep.go` `Sweep` (the `recs[sid]` match), `reused` (live leaders only); `runattempt.go` help ("never a session whose live leader started after its record (a reused pid)"); no test of a dead-leader reuse | Open. Either narrow the window: poll during the attempt (for example every 5 s) and close a record whose session has no live process, so a closed sid is never swept, with `Record` refreshing the record's time when the child's own prefix reuses N (F4); or list the dead-leader reuse under "Not covered" in the help and the PR body, with Alexis's decision. |
| F2 | important | fail-open | **A prefix that isn't in effect is silent: the sweep finds no records and the attempt is accepted, so the item's guarantee is lost with no sign.** Zero records is read as "the child ran no Bash" (`TestSweepEmpty`). The prefix can be out of effect for reasons the refusals don't cover: managed settings (listed as not covered), a Claude Code version that stops applying `CLAUDE_CODE_SHELL_PREFIX` to hooks or to sandboxed Bash, or #146's `CLAUDE_CONFIG_DIR` (below). K1: input that is absent for an unknown reason is a refusal, not "nothing to check". A cheap canary closes it: run-attempt adds a `SessionStart` hook (for example `true`) to the attempt's own overlay, as it adds the clock hook; since every hook command runs through the prefix, every session leaves at least one record, and a sweep that finds none refuses (exit 3). Running the snapshot's `bin/factory shell-prefix --help` before the launch would also catch a snapshot binary without the subcommand. | `Sweep` (`len(recs) == 0` returns 0, nil); `launch`; no test of "Bash ran but nothing was recorded" | Open |
| F3 | important | claim-without-proof | **PR body claims without a source (lens L2).** Each instance: (1) "Gate: `gate-check: PASS d190128…`": no link and no `(no link: reason)`; (2) "`-count=200` … `ok` (53.5 s), 200/200": no link to the log; (3) "the `go` job re-run to show 3 green runs of one head", a Done-when item: no run links, and the handed set does not show three runs. | PR body, Verification | Open. Fixable in the PR body alone: link the three `go` runs, and add `(no link: local gate log)` or a link for (1) and (2). |
| F4 | nice-to-have | fail-open | **The reused-leader check can silently drop the child's own session.** (a) `Record` keeps an existing record's first time (`TestRecordKeepsFirstTime`). If the child's own later Bash command gets a pid equal to an earlier recorded sid, its record keeps the old time, and while that command is still running (a foreground command at the hard kill) `reused` drops it: it is in no group the watchdog signals, so it survives. Refreshing the time (`os.Chtimes`) loses nothing, since an unrelated session can't run the child's prefix. (b) A live leader whose `ps` line is read more than about 1 s after `ps` computed it (a loaded machine, which is when hard kills happen) looks newer than its record plus the 2 s slack and is dropped the same way. In both cases the drop is silent: no error and no stderr line. | `procsweep.go` `Record` (`O_CREATE` without a time update), `reused`, `slack`, `list` (`now` taken after `Output`) | Open. Refresh the record's time, and report each dropped session on stderr. |
| F5 | nice-to-have | other | **The prefix is not transparent for signal dispositions.** `main` installs `signal.NotifyContext` for SIGINT, SIGTERM and SIGHUP before it dispatches `shell-prefix`, and Go then replaces an inherited SIG_IGN with a handler, which `exec` resets to default. Probe in the pinned container: `trap '' INT HUP TERM; exec setsid sh -c 'grep SigIgn /proc/self/status'` gives `SigIgn: 0000000000004003`; the same through `factory shell-prefix --record` gives `0000000000000000`. A command Claude Code starts with SIGHUP or SIGINT ignored would lose that ignore. | `cmd/factory/main.go` `main` (NotifyContext before `run`); probe script kept in the review's scratch | Open. Dispatch `shell-prefix` before the signal context is installed. |
| F6 | nice-to-have | test-gap | **Refusals and paths without a test (K1 asks for a fixture for each).** (1) `ps` unreadable or failing: in the help's list of sweep failures, no test; (2) a signal to run-attempt (cancel) with a backgrounded Bash session: `TestCancelStopsGroup` covers only the group; (3) `userPrefix`'s HOME empty or relative refusal. | `procsweep_test.go`, `sweep_test.go` | Open |
| F7 | nice-to-have | other | **Spec gaps (step zero).** No decision table or measurement plan; Done-when items are not tagged pre- or post-merge (the live check can only run after the merge); no Documents row, so the documents checked here are the PR's own list. | spec | Open (spec template) |

No critical findings. F1 is a way to signal an unrelated process, which can lose data; it needs a PID wrap within one attempt, so its likelihood is low, but the code and the help text don't close it.

## Answers to the brief's three questions

**1. When the prefix is missing or fails.**
- Not set or overridden: project and local settings are not loaded (`--setting-sources user`), the overlay may not set `env`, user settings that set it are refused, and an unreadable or non-object user settings file is refused (K1). Managed settings are listed as not covered. In every case where the prefix is out of effect, the result is silent (F2).
- Snapshot binary missing or not executable: the shell gives 126/127, which is not exit 2. A PreToolUse hook then lets the call through, as DESIGN.md already says for a hook Claude Code can't run. Bash commands don't run either, since they go through the same prefix. This is no worse than `main`, whose clock hook is the same snapshot binary.
- SHELL unset: `/bin/sh`. SHELL relative: refused (tested). SHELL odd (for example fish): the command runs under it and fails visibly.
- Record folder missing, unwritable or full: exit 2, nothing run (tested for missing, file, symlink and relative). A record is an empty file whose name carries the data, created in one call, so a partial record can't happen.
- Effect on hooks of a prefix that exits 2 (per Claude Code's hooks reference, from the reviewer's knowledge; not verified in this review): PreToolUse blocks the call (fail closed, as claimed). PostToolUse feeds stderr back after the tool ran. SessionStart is non-blocking, so the TMPDIR hook would be skipped. A Stop hook would block stopping, so the child keeps going until the hard deadline, or with no clock until it gives up. The factory installs no Stop hook today.
- The sweep then behaves: a missing folder or a bad record refuses (exit 3), and the end row keeps the child's own outcome (`TestSweepFailureRefuses`).

**2. Never killing what it didn't record.**
- Own pid, own session, sid ≤ 1, older than launch and live reused leader are all in the code as described.
- `etime` parsing accepts `mm:ss`, `hh:mm:ss` and `d-hh:mm:ss`. The computed start is never earlier than the true start.
- A race between listing and signalling is closed by a fresh `getsid` per pid just before `kill`, leaving only a microsecond window.
- A recorded sid can't be the operator's terminal or Claude session without a PID reuse: the child's processes are either in run-attempt's own session (excluded) or in sessions they created. It can match an unrelated session after a PID wrap when that session's leader has exited (F1).

**3. Fit with #146's agent profile (things #146 must carry).** These are listed under Raise the bar, since they need #146's code.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Only the handed set | the review | yes |
| Probe in the pinned Go container against the handed head tree (no network source) | F5 | yes, F5 (a nice-to-have) |
| Claude Code hook exit-code semantics for non-PreToolUse events, from the reviewer's knowledge (not read here) | answer 1 | no finding rests on it |

## Raise the bar (not blocking)

- **#146 must carry:**
  - (a) The child's env drops `CLAUDE_CONFIG_DIR` (`passThrough`). A `claude-agent` coordinator's children would therefore still load `.claude` in the home folder, the personal config. Once #146 passes it through, `userPrefix` and `sandboxScope` must both read `$CLAUDE_CONFIG_DIR/settings.json`, through one shared helper. Otherwise the refusals check one file while the child loads another, and the prefix and sandbox-scope refusals fail open.
  - (b) The profile never sets `env.CLAUDE_CODE_SHELL_PREFIX`, and preflight checks it by name, like `CLAUDE_CODE_TMPDIR`.
  - (c) The profile's hooks (delete-guard, session check, the TMPDIR `SessionStart` hook) all run through the prefix inside a child. A prefix that exits 2 blocks a PreToolUse hook's call and skips the TMPDIR hook. The profile should carry no Stop hook, or #146 states what a failing prefix does to it.
  - (d) If the user-level sandbox applies to children run without `--sandbox`, `OUT/sessions` must be inside its write scope, or every Bash command exits 2. The record folder is chosen from the `--sandbox` flag, not from "a sandbox applies".
  - (e) If the coordinator runs run-attempt from a sandboxed Bash, `ps` is denied there (the spec's probe), so every sweep fails and every attempt is refused (exit 3). run-attempt has to run outside the sandbox, and preflight can check that.
  - (f) F2's `SessionStart` canary also catches a profile that drops the prefix.
- Read the records again on each SIGKILL pass, so a prefix that records during the final sweep is still caught.
- Run `ps` by absolute path (`/bin/ps`), not from PATH.
- Unverified: inside a Linux PID namespace (if Claude Code's Linux sandbox unshares PIDs), `getsid(0)` is a namespace-local number, not a host session id. `Record` could refuse when the number it gets is not a host session.
- Nested run-attempt: an outer end-of-attempt SIGKILL gives an inner run-attempt no chance to sweep its own child's sessions. No nesting exists today.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1, F2, F3 open)
- [x] Every document in the definition of done updated and matching the code (with F1's wording)
- [ ] Head still green after this commit: to be read after the commit

**Verdict:** back to execute. F1 and F2 need code or an explicit not-covered decision. F3 is a PR-body fix.

## Changelog

| Date | Change |
|---|---|
| 2026-12-14 | Review attempt 1 of PR #206 against #192. |
