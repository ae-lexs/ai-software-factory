---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#192
created: 2026-12-14
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F3, severity: nice-to-have, kind: other, status: open}
  - {id: F4, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F6, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F7, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F8, severity: nice-to-have, kind: other, status: open}
  - {id: F9, severity: nice-to-have, kind: other, status: open}
---

# Work item 192: review against the ticket

**Spec source:** issue #192 (with #191 folded in) and its design comment of 2026-12-14 (no ticket template version). **Diff:** PR #206, `main...cad1f13`.
**Reviewer:** fresh-context reviewer child, 2026-12-14, context given: the handed set only (spec, PR body, diff, head tree, review 1, gate log, `-count=200`/`-count=50` log, red logs of attempts 1 and 2, the review stage, lenses, hooks-and-checks standard, review template, #146's issue text). **Attempt:** 2

**Read scope:** only inside the handed set, plus probe tests of my own, run in the pinned Go container (`golang:1.26.11`, `--init`) against a copy of the head's `internal/procsweep` (F1, F3, F5). Some answers below also use the reviewer's own knowledge of Claude Code hook semantics and of kernel pid allocation; each such place says so, and no finding rests on it alone.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, reproduction, Done when, scope addition, design and tests are present. No decision table, no measurement plan (F9, unchanged since review 1 F7). |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | No decision section. The design comes from the Session A probe; threat class `mistakes` is stated; nothing needs human approval. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Items are not tagged pre- or post-merge (the live check can only run after the merge), and there is no Documents row (F9). |

**Grade:** usable with the gaps below (F9). Every Done-when item and design point can be checked against the diff.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| New package | `internal/procsweep/procsweep.go`, `tracker.go` (attempt 2), `getsid_darwin.go`, `getsid_linux.go`, `procsweep_test.go`, `tracker_test.go` (attempt 2) | yes (design 1, 3; review 1 F1) |
| run-attempt | `internal/runattempt/runattempt.go` (+262 −33), `sweep_test.go`, `clock_test.go`, `attempt3_test.go`, `sandbox_test.go`, `runattempt_test.go` | yes (design 2-5; review 1 F2) |
| CLI | `cmd/factory/main.go`, `main_test.go` (attempt 2: dispatch before the signal context) | yes (review 1 F5) |
| Build, docs, pin, review | `Makefile` (`--init`), `docs/design/DESIGN.md`, `factory.yaml` (0.16.0), `docs/work/192/review.md` (review 1) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `8d3fe94` (attempt 1) | red-execute-1 log: `TestWatchdogKillsBashSession` and both `TestLeftoverBashSessionStopped` cases fail with "the backgrounded sleep … outlived" (the issue's bug, with a setsid stub); procsweep stubs fail | Taken from the PR body; the handed set has no git history. |
| `fd9a708` (attempt 2) | red-execute-2 log: `TestRecordRefreshesTime` (the 2020 time kept), `TestSweepSkips/reused_leader`, `TestTrackerReusedAfterLeaderGone` and `TestTrackerReusedLeaderThenGone` ("killed [5000 6000]"), `TestTrackerRecordedAgain`, `TestCanaryHook` (`--settings is not OUT/overlay.json`), `TestNoRecordRefused` (exit 0), `TestShellPrefixKeepsIgnoredSignals` ("signal: interrupt") | The log matches the PR body's list; order taken from the PR body. Each fails on behaviour, not on a missing symbol. |

## Review 1's findings on this head

| Review 1 | Fixed on `cad1f13`? | Where, and what is left |
|---|---|---|
| F1 (a reused session id swept) | **Fixed in substance.** `procsweep.Tracker` follows each record from the launch, one read a second (`runattempt.go` `watchEvery`, `newSweeper`), and `Sweep` signals only a process inside a span (`tracker.go` `update`, `inSpan`). The whole-attempt window is gone. | Two things are new. The span closes when the **leader** is gone, so the child's own later processes are missed (**F1**, important, a fail-open attempt 1 did not have). And a small arithmetic window is left in which a reused id's members are still signalled (**F3**). |
| F2 (a prefix not in effect is silent) | **Fixed for an accepted child.** Every `OUT/overlay.json` gets the SessionStart canary (`withCanaryHook`), and `sweeper.wrap` refuses a child that exited 0 with no record (`TestNoRecordRefused`). | Not applied when the child is killed at hard or exits non-zero, which is the issue's main case (**F2**). |
| F3 (PR claims without a source) | **Fixed.** The three `go` runs and the CI run are linked; the gate line, the `-count` results and the canary probe carry `(no link: …)` with a reason. | The review 1 link points at a branch path that this review will replace and that the merge deletes (**F8**). |
| F4 (silent drop of the child's own session) | **(a) fixed:** `Record` refreshes the time (`syscall.Futimes`, `TestRecordRefreshesTime`). **(b) partly:** `leaderSlack` is 5 s. | A `ps` read can still end more than about 4 s late (the timeout is 10 s), and a drop still prints nothing (**F4**). |
| F5 (ignored signals reset) | **Fixed for SIGINT and SIGHUP.** `main` dispatches `shell-prefix` before `signal.NotifyContext` (`TestShellPrefixKeepsIgnoredSignals`). | The Go runtime still resets the other signals that were ignored when the process started (**F5**). |
| F6 (test gaps) | Partly. A failed `ps` read while the child runs is covered (`TestTrackerWatchErr`, with a fake). | A cancel with a backgrounded Bash session and `userPrefix`'s HOME refusal are still untested (**F7**). |
| F7 (spec gaps) | Not in execute's reach; unchanged. | **F9**. |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| Design 1: `shell-prefix --record DIR COMMAND` records `DIR/<sid>`, then execs `$SHELL -c COMMAND` (`/bin/sh` when unset); can't record means exit 2, nothing run | `procsweep.go` `Prefix`, `Record` (`getsid(0)`, `O_NOFOLLOW`, `Futimes`, `syscall.Exec`); `TestPrefixRefuses`, `TestPrefixRecordsAndExecs` | holds |
| Design 2: the prefix is set to the snapshot's `bin/factory shell-prefix --record DIR`, with DIR `OUT/sessions`, or `OUT/scratch/sessions` under `--sandbox` | `runattempt.go` `shellPrefix` (made after `makeScratch`, quoted with `shellWord`); `TestShellPrefixEnv`, `TestSandboxWithClock` | holds |
| Design 2: user settings whose `env` sets the prefix are refused | `userPrefix` (`$HOME/.claude/settings.json`; unreadable, a non-object or an `env` that is not an object are refused too); `TestUserSettingsShellPrefixRefused` | holds for the file the child loads today. `passThrough` drops `CLAUDE_CONFIG_DIR`, so the child loads `$HOME/.claude`. Project and local settings are not loaded (`--setting-sources user`), and the overlay may not hold `env` (`checkOverlay`). Managed settings are listed as not covered. See the #146 notes. |
| Design 3: the sweep runs with the group kill: TERM at hard, KILL after the grace, KILL at every end, with or without the clock | `launch` (no clock: `cmd.Run`, then `sweep(SIGKILL)`), `runWatched` (TERM, KILL, end KILL); `context.WithoutCancel`, so a cancel still sweeps | holds for when it runs. **Does not hold** for what it reaches: the issue's "every process the child started" (F1). |
| Design 3: never its own pid or session, never sid ≤ 1, never a process older than the launch, never a session whose live leader started after its record | `Tracker.Sweep` (`me`, `own`, `p.pid <= 1`, `launched-slack`), `records` (`sid <= 1`), `update` (`leaderSlack`) | holds, except a reused leader's own early members (F3) |
| Design 3: start times come from `ps -A -o pid= -o etime=`, the same on macOS and Linux | `list`, `parseEtime` (`mm:ss`, `hh:mm:ss`, `d-hh:mm:ss`; `1-02:03:04` and `99-20:28:50` tested; days without hours refused) | holds. The resolution is 1 s; the computed start is at or after the true start, later by up to 1 s plus however late the read ended (`now` is taken after `Output`). |
| Design 4: a sweep that can't run refuses (exit 3, nothing recorded), the `run (attempt)` outcome unchanged | `sweepError`, `sweeper.wrap`, `attemptClock.run` (`own = se.primary`); `TestSweepFailureRefuses` | holds |
| Design 5 / #191: `--init`; a zombie counts as gone | `Makefile` `go-test`; `clock_test.go` `alive`, `procState`; the gate log shows the `--init` command line | holds |
| Attempt 2 (PR body): spans per recorded session, closed when the leader is seen gone or reused, one read a second | `tracker.go` `Watch`, `update`, `inSpan` | holds as described. The design itself is the defect in F1. |
| Attempt 2 (PR body): a child that exits 0 with no record is refused, exit 3 | `sweeper.wrap` (`primary == nil && Seen() == 0`) | holds for exit 0; see F2 for the other outcomes |
| Attempt 2 (PR body): "a signal the command inherited as ignored stays ignored after the exec" | `cmd/factory/main.go` | holds for SIGINT and SIGHUP only (F5) |
| Done: `TestWatchdogKillsGroup` `-count=200` | count200 log: `ok … internal/runattempt 51.789s`; `ok … internal/procsweep 55.746s` (`-count=50`) | holds |
| Done: CI `go` green on 3 runs of one head | PR body links attempts 1-3 of run 49388445000 | linked (CI not re-read here, as the brief says) |
| Done: the live check repeated | post-merge by necessity | post-merge |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Every process the child started is stopped at hard and at the end, including Bash's new sessions | `TestWatchdogKillsBashSession`, `TestLeftoverBashSessionStopped`; gate PASS `cad1f13` | **no**: a process the child's session forks more than about 3 s after the Bash command returned survives (F1, probe) |
| 2 | A test where the child's Bash backgrounds a process, gone after the kill | as above (stub child, Perl `POSIX::setsid`) | yes, for a process started at once |
| 3 | #191: orphans reaped, zombie treated as gone, `-count=200` | `Makefile`, `clock_test.go`, count200 log | yes |
| 4 | CI `go` green on 3 runs of one head | PR body links | linked |
| 5 | Live check repeated | post-merge | post-merge |
| D | Documents: `factory run-attempt --help`, `factory shell-prefix --help`, `factory --help`, `docs/design/DESIGN.md`, `Makefile` comment (the PR's table; the spec has no Documents row, F9) | all in the diff. The span wording matches the code. The run-attempt help's "as does every process in a session the child's Bash started" and DESIGN.md's "signals the processes of a recorded session with the group" overstate it (F1). The PR body's ignored-signal sentence overstates it too (F5). | yes, with F1 and F5 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no (review 1's hits fixed) | the review 1 link resolves now but will not after the merge (F8) |
| L3 Reading outside the handed set | no | see Read scope |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | **A process the child's session starts after the session's leader has exited is never signalled.** Attempt 2 closes a span when the tracker sees the leader gone (`until = now + slack`). The session lives on in every process it backgrounded, though, and those keep forking. For a typical `cmd &`, the Bash command (the leader) returns at once, so the span closes within about 3 s. After that, anything the background job starts is outside every span: the end-of-attempt SIGKILL and the hard-limit sweep skip it. Its parent, which did start in the span, is killed, so the child is reparented to PID 1 and runs on: the issue's bug, delayed by a few seconds. Realistic cases: `nohup go test ./... &` (the test binaries start over minutes), a dev server that starts workers later, `(sleep 10; long-job) &`. Attempt 1 swept every process of a recorded session, so this is a fail-open attempt 2 added. It also contradicts the help ("as does every process in a session the child's Bash started") and DESIGN.md. **Not a safety finding** under the definition: a process outlives the attempt, as all of them do on `main`. It loses no data, leaks nothing and gets around no listed guard. It is a ticket promise not kept (Done when 1). | `internal/procsweep/tracker.go` `update` (`case !alive: s.until = now.Add(slack)`), `inSpan`. Probe in the pinned container (real `Tracker`, real prefix, `Watch` every 1 s): a session runs `(sleep 4; sleep 1234; true) & echo started`; after 8 s, `Sweep(SIGKILL)` signals 1 process, no error, `WatchErr` nil, `Seen` 1, and `sleep 1234` survives in the recorded session (`state/sid: S 1776`). No test covers a background job that forks after its leader exits. | Open. Close a span only when no listed process has that session id (one `getsid` per listed pid per read, as `Sweep` already does), or when a live process with the id's pid started after the record. A pid is not handed out again while a process group with that id exists (POSIX), and on Linux while any process has it as its session id (reviewer's knowledge of the kernels, not verified here). So "the session has a member" is the condition that keeps the id the child's. Add a test where the background job forks after the leader exits. |
| F2 | nice-to-have | fail-open | **The canary refusal covers only a child that exited 0.** `sweeper.wrap` adds the no-record error only when `primary == nil`. When the child is killed at hard (the issue's headline case) or exits non-zero, an attempt that left no record (the prefix not in effect) is still silent: the sweep followed nothing, its processes may run on, and nothing says so. A cause like managed settings or a Claude Code change is systemic, so the first accepted attempt would catch it. But a lane whose attempts are all killed never gets there. | `runattempt.go` `sweeper.wrap`; `TestNoRecordRefused` covers only no clock, exit 0 | Open. Apply the no-record check to every outcome where the child started (only a start failure is exempt), keeping the outcome in the end row as `sweepError` already does, or at least print it on stderr. |
| F3 | nice-to-have | other | **The span arithmetic can still signal a few members of a session that reused the id.** Two instances. (a) For a live reused leader, `until = st`, the leader's own computed start, with no slack. `ps` dates a start up to about 1 s late, plus the read's lateness, so a member the unrelated leader starts within about 1 s of itself can be dated before `until` and is killed. (b) For a leader seen gone, `until = now + slack`, so an unrelated session that takes the id within about 2 s after the read and starts a member then is in the span. Both need pid N handed out again within about one read interval of the child's session ending entirely, so the likelihood is very low. The consequence is a SIGKILL to an unrelated process, so the help's "only if it started while that session was the child's" is not strictly kept. | `tracker.go` `update` (`s.until = st`, `s.until = now.Add(slack)`), `inSpan`. Two fake-sys probes against the head's code (`update`/`Sweep` unchanged) fail: `TestProbeReusedAliveCutoff` (leader dated t0+100.9, member dated t0+100.3: killed) and `TestProbeGoneSlack` (member started 1 s after the read that saw the leader gone: killed) | Open. Use `until = st - slack` for a reused leader, and close a gone session at the last read that saw a member. For an exact fix, read start times at full resolution (`/proc/<pid>/stat` starttime on Linux; `kinfo_proc` `p_starttime` via sysctl on macOS) instead of `etime`. |
| F4 | nice-to-have | fail-open | **The child's own leader can still be dropped silently.** Two instances. (a) A `ps` read that ends more than about 4 s late (`list` allows 10 s, and `now` is taken after `Output`) dates a live leader past `from + leaderSlack`. The span then closes at its start, and that leader (a long foreground command, outside the child's group) and its later members are not signalled at hard. (b) The lower bound `start ≥ from − 2 s` misses a leader whose prefix took more than about 1 s to write its record after the fork, on a loaded machine. Either drop prints nothing, which review 1 F4 asked for. | `tracker.go` `update`, `inSpan`; `procsweep.go` `list` | Open. Refuse, or skip without closing on, a read whose `ps` call took longer than a set bound (measure before and after `Output`), and print each span closed as "reused" on stderr. |
| F5 | nice-to-have | docs-code-mismatch | **Only SIGINT and SIGHUP stay ignored.** The Go runtime keeps an inherited SIG_IGN only for SIGHUP and SIGINT, and installs its own handler for the others at start-up, so exec resets them to default. Probe in the pinned container: `trap '' INT HUP TERM QUIT USR1`, then `setsid sh -c 'grep SigIgn /proc/self/status'` gives `0000000000004207`, and the same through the prefix gives `0000000000000003`. TERM, QUIT and USR1 are lost. The PR body ("a signal the command inherited as ignored stays ignored after the exec") and the `main.go` comment say all of them stay ignored. | `cmd/factory/main.go` `main`; `TestShellPrefixKeepsIgnoredSignals` checks SIGINT only | Open. Say "SIGINT and SIGHUP" in the comment and the PR body. Or restore the dispositions before the exec: read them at start-up (`signal.Ignored`) and `signal.Ignore` them again, which sets SIG_IGN, and exec keeps that. |
| F6 | nice-to-have | fail-open | **Writing `OUT/overlay.json` for every attempt left two input checks behind.** (a) `checkDirs` still refuses an existing `overlay.json` only with the clock or `--sandbox`. Without either, the refusal comes late, at `writeOverlay`, as exit 1 (`Refused`) after the snapshot and `sessions/` were made, and the help's `--out` line does not list `overlay.json`. (b) `withCanaryHook` reads `hooks` and `hooks.SessionStart` with `, _ :=`. A `hooks` that is not an object (without the clock; `clockHooks` checks it only with the clock), or a `SessionStart` that is not a list, is silently replaced, which drops the stage overlay's own entries instead of refusing (K1). Both `factory run` launches use the clock, so neither is reached by the coordinator today. | `runattempt.go` `checkDirs` (`names`), `writeOverlay`, `withCanaryHook`, `clockHooks` | Open. Add `overlay.json` to `checkDirs` unconditionally and to the help, and refuse a hooks block of the wrong shape in `withCanaryHook`. |
| F7 | nice-to-have | test-gap | **Paths without a test.** (1) The no-record refusal with the clock, and its absence when the child is killed or exits non-zero (F2). (2) A background job that forks after its leader exits (F1). (3) A signal to run-attempt (cancel) with a backgrounded Bash session: `TestCancelStopsGroup` covers only the group (review 1 F6). (4) `userPrefix`'s HOME empty or relative refusal (review 1 F6). | `sweep_test.go`, `clock_test.go`, `tracker_test.go` | Open |
| F8 | nice-to-have | other | **The review 1 link in the PR body points at a branch path.** `blob/fix/192-sweep-child-sessions/docs/work/192/review.md` will hold this review once it is committed (review 1 moves to `review-1.md`), and the merge deletes the branch, so the link goes to the wrong document and then to nothing. | PR body, Summary and Red first | Open. Pin it to the commit that added review 1 (`3b777ab`, named in the PR body). |
| F9 | nice-to-have | other | **Spec gaps (step zero, review 1 F7).** No decision table or measurement plan; Done-when items not tagged pre- or post-merge; no Documents row. | spec | Open (spec template) |

No critical findings. F1 is the only important finding, and it is not a safety finding: a missed process keeps running, which is the cost and quality class, and `main` misses all of them. F3 is the one place where an unrelated process could be signalled, and it needs a pid wrap landing within about one read interval of a session's end.

F1's kind, `fail-open`, matches review 1 F2's. `factory iteration` compares kinds by value, so it will read this attempt as not having moved on that kind, although F2's own defect is fixed and F1 is a different defect.

## Answers to the brief's three questions

**1. When the prefix is missing or fails.**
- **Not set or overridden.** Project and local settings are not loaded (`--setting-sources user`). The overlay may not set `env`. User settings that set the prefix, or can't be read, are refused before anything is written. Managed settings are listed as not covered. Each case where the prefix is out of effect is now visible when the child exits 0 (the canary), but not when it is killed or exits non-zero (F2). The canary shows that hooks go through the prefix, not that Bash does: a Claude Code version that applied it to hooks only would pass (Raise the bar).
- **Snapshot binary missing or not executable.** The shell exits 126/127, not 2. A PreToolUse hook (the clock hook) then lets the call through, as DESIGN.md says for a hook Claude Code can't run. Every Bash command fails visibly. The canary leaves no record, so an exit-0 child is refused. This is no worse than `main`, whose clock hook is the same binary.
- **SHELL** unset: `/bin/sh`. Relative: refused (tested). Odd (fish): commands run under it and fail visibly. Hooks now run under `$SHELL -c`, where Claude Code would otherwise run them with its own shell; that is harmless for the factory's hook commands (reviewer's knowledge, not verified).
- **Record folder missing, unwritable, full.** Exit 2, nothing run (tested for missing, a file, a symlink, a relative path). A record is an empty file whose name is the data, so a partial record can't happen; a failed `Futimes` is exit 2 too.
- **A failing prefix on each hook event** (Claude Code hook semantics from the reviewer's knowledge, not read here). PreToolUse: exit 2 blocks the call, as claimed. Since the clock hook runs through the prefix, a broken record folder blocks every tool call, including the claim release and the checkpoint the clock allows after SOFT. That fails closed, and the hard kill is the backstop. PostToolUse: stderr goes back to the model after the tool ran. SessionStart (the canary, and the TMPDIR hook if #146 installs it): skipped, and no record means an exit-0 child is refused. Stop or UserPromptSubmit: exit 2 blocks stopping or the prompt. The factory installs neither, but the operator's own user settings could.
- **The sweep afterwards.** A missing folder, a bad record or a failed `ps` read refuses (exit 3), and the end row keeps the child's own outcome (`TestSweepFailureRefuses`, `TestTrackerWatchErr`).

**2. Never killing a process it didn't record.**
- Own pid, own session, sid ≤ 1, a process older than the launch, and a live reused leader are all in `Tracker.Sweep`/`update` as described. The own-session guard also covers a Claude Code command that is *not* a new session's leader: its prefix records run-attempt's own session, which is skipped, so the operator's terminal or Claude session is never swept.
- `etime`: `mm:ss`, `hh:mm:ss` or `dd-hh:mm:ss` (days require hours), ranges checked. The 1 s truncation dates a start late, never early. On Linux `etime` comes from boot-time ticks while records carry wall-clock times, so a wall-clock step during an attempt shifts one against the other. macOS computes both from wall time (Raise the bar).
- The race between listing and signalling is closed by a fresh `getsid` per pid just before `kill`. What is left is a microsecond window that would also need a pid wrap.
- A recorded sid can match an unrelated session only after the child's whole session has ended and the id has been handed out again. The tracker shrinks that from review 1's whole-attempt window to about one read interval plus slack (F3, probes).
- The tracker can now also **miss** the child's own processes (F1, F4).

**3. Fit with #146's agent profile.** See Raise the bar: these need #146's code, and none is reachable on this head.

**Does always writing `OUT/overlay.json` change anything else?** Both `factory run` launches already used the clock (`internal/run/exec.go`: execute with `--stage execute`, review with `--sandbox reviewer` and the clock), so they already got `OUT/overlay.json`. Only a direct launch without the clock or the sandbox changes: the F6 checks, and the stage overlay is re-encoded (key order, number format). Claude Code resolves a `/path` permission rule against the settings file's folder (reviewer's knowledge). Moving the file would change such a rule, but the factory's overlays use `//absolute` rules (`internal/reviewscope` `Overlay`) or none (`stages/overlays/execute.json`), so nothing changes today.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Only the handed set | the review | yes |
| Probe tests of my own in the pinned Go container against a copy of the head's `internal/procsweep` (no network source) | F1, F3, F5 | yes, F1 (important), F3 and F5 (nice-to-have) |
| Claude Code hook exit-code semantics, `/path` rule resolution, and kernel pid-reuse rules, from the reviewer's knowledge (not read here) | answers 1-3; F1's suggested fix | no finding rests on them alone: F1 stands on the probe |

## Raise the bar (not blocking)

- **#146 must carry:**
  - (a) `passThrough` drops `CLAUDE_CONFIG_DIR`, so today a child loads `$HOME/.claude` even when the coordinator runs under the agent profile, which inherits the personal approvals #146 removes. Once #146 passes the profile to children, `userPrefix` and `sandboxScope` must both read `$CLAUDE_CONFIG_DIR/settings.json` through one shared helper. Otherwise the refusal checks one file while the child loads another, and the prefix and sandbox-scope refusals fail open.
  - (b) The profile never sets `env.CLAUDE_CODE_SHELL_PREFIX`, and preflight refuses it by name, as #146 already plans for `CLAUDE_CODE_TMPDIR`.
  - (c) Every profile hook runs through the prefix inside a child: the delete-guard (PreToolUse, blocked on a prefix failure, so it fails closed) and the TMPDIR SessionStart hook (skipped on a failure). The profile should carry no Stop or UserPromptSubmit hook, or #146 states what a failing prefix does to it. An exit 2 there blocks stopping or the prompt.
  - (d) If the user-level sandbox applies to children run without `--sandbox`, `OUT/sessions` must be inside its write scope, or every Bash command exits 2. The record folder is chosen from the `--sandbox` flag, not from "a sandbox applies".
  - (e) run-attempt must run outside the sandbox: `ps` is denied there (the spec's probe), so every read would fail and every attempt would be refused (exit 3, visible). Signalling processes outside the sandbox may be denied too. Preflight can check this.
  - (f) The canary also catches a profile that drops the prefix, on an exit-0 child (and on every outcome once F2 is fixed).
- A Bash-level check: the canary proves hooks go through the prefix. Comparing the count of Bash tool calls in the child's JSON with the records, or adding a PostToolUse hook, would show Bash does too.
- Run `ps` by absolute path (`/bin/ps`), not from PATH.
- Linux: `etime` is boot-time based while records are wall-clock; full-resolution start times (F3) would remove both this and the 1 s slack.
- `TestTrackerReusedAfterLeaderGone` models pid 4242 reused while process 5000 still has session 4242, which the kernels don't allow. A test of the state that can happen (the session empty, then the id reused) would pin the real contract.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1 open)
- [ ] Every document in the definition of done updated and matching the code (F1's wording in the help and DESIGN.md, F5's in the PR body)
- [ ] Head still green after this commit: to be read after the commit

**Verdict:** FAIL at the review gate: F1 is open and important. Under the landing condition from review attempt 2 on, there is nothing critical and no in-class safety finding. F1 is a missed process, which is cost and quality, not safety. F3, the only place an unrelated process could be signalled, is nice-to-have on its likelihood. Whether to merge under the landing condition, or spend no further attempt (the retry budget is 2), is the coordinator's call under the standing rules.

## Changelog

| Date | Change |
|---|---|
| 2026-12-14 | Review attempt 2 of PR #206 against #192. |
