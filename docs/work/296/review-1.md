---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#296
created: 2026-12-30
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: other, status: open}
  - {id: F2, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F3, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F4, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item #296: review against the ticket

**Spec source:** issue #296, and the orchestrator's brief for the item. **Diff:** PR #300, `main...bd728ce94e70d6571e29a1748af07b1e450c9696`; the evidence logs are in the next commit, `45709ea`.
**Reviewer:** Claude, fresh context, 2026-12-30, given the spec, the PR body, the diff, the head's tree, the logs and the brief. **Attempt:** 1

**In short:** the code does what the item asks. I found no way for the factory's own launch path to start a child as another account: fresh, resumed and sandboxed review children are all checked, and all refused. The one blocking finding is in an evidence log, not in the code: `live-1.log` publishes the path of the private notes folder. It is a one-line fix.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | A short bug issue: problem, done-when and scope only. The brief gives the solution. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | None in the issue. The brief settles how the check works. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Three checkable items; no Documents row. The PR body lists the documents. |

**Grade:** usable with the gaps below. "A run whose `gh` account isn't `FACTORY_AGENT_ACCOUNT`" (done-when 2) can mean the child's account or the run's own. The brief defines the check for the child, and I judged it so (F4).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Launch and pre-launch check | `internal/runattempt/runattempt.go`, `prelaunch.go` | yes |
| Config key, start of a run | `internal/config/config.go`, `internal/run/cmd.go` | yes |
| Tests | five Go test files, two shell suites | yes |
| Documents, pin, evidence | `docs/ADOPTING.md`, `factory.yaml`, `docs/work/296/` | yes |

No prediction was in the handed set; "yes" means the file belongs to the item.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `1961353` | `docs/work/296/red-1.log`: first the unknown key; then, with only the key's name known to the reader, the defect: the child's `gh` is "person", and the child runs under another account | yes (`bde6c43` is next) |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| The child gets the agent's `GH_CONFIG_DIR`, never the caller's | `runattempt.go` (`set`), `config.go` (`AgentGHConfigDir` reads `c.File` only) | holds; reading the environment instead fails `TestNoAgentGHConfigRefuses` |
| No token of the caller reaches the child | `passThrough` unchanged | holds; adding `GH_TOKEN` to it fails the tests |
| The check runs as the child would | `prelaunch.go` (`checkAccount`, `run`): same environment slice as the launch, same folder, the prefix, and the child's `$SHELL -c` | holds for environment, folder and shell. A token exported in `.zshenv` is caught (run). Not for a `gh` alias or function (F2) |
| With the settings' env and without | `check` | holds; removing either call fails a test |
| A wrong account: exit 3 with both names, no child, no launch row, the prompt as it was | `check`, `prelaunchChecks` | holds |
| Resumed child, and review child under `--sandbox` | one code path for all | holds; run with a person's login, both are exit 3 and no child ran. No test covers it (F3) |
| A `gh` that hangs | `netLimit` | holds; run with a 2 s limit, exit 3, "no answer in 2s" |
| `factory run` refuses at its start without the key | `cmd.go` (`Main`) | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The child's `gh` is the agent account; a test shows it | `TestChildGetsTheAgentsGHConfig`; it fails with the variable removed | yes |
| 2 | Another account is refused before the first child, naming both | `TestAnotherGHAccountRefuses` | yes, as the brief defines it (F4) |
| 3 | A live fixture run opens a pull request by the agent account | not before the merge | no: a recorded exception, below |
| D | Documents: `docs/ADOPTING.md` §9 and three help texts | in the diff; they match the code except F2 | yes |

**The recorded exception is truthful, and I accept it.** `live-1.log` shows the installed 0.43.0 deletion guard refusing the new key, and the red log shows the same refusal from the config reader. Getting past that before the merge would mean replacing or bypassing the operator's guard. What is left unproven fails closed: a wrong setup launches no child. `accounts.log` shows the agent's folder answering with the agent account. I repeated that call in an environment holding only the variables a child gets: `aelexs-aiagents` with the folder, `ae-lexs` without it. The live run has to be the first step of verify, as the PR body says.

**Worse than `main`?** No case that `main` refuses is let through. A GitHub outage now refuses a launch, a review child's included; that is what a check that fails closed costs. F1 is the one thing `main` doesn't have.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link | no | claims are linked, or say why there is no link. F4 is an omission, not a missing link |
| L3 Reading outside the handed set | yes, listed | Read scope, below |
| L4 Go skill | no | `go vet` and `gofmt` are clean; contexts are bounded and cancelled; errors are wrapped with new information |
| L5 Terraform skill | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | other | **An evidence log publishes the private notes folder's path.** | `docs/work/296/live-1.log` line 4, at `45709ea` | open |
| F2 | nice-to-have | docs-code-mismatch | **The check doesn't see a `gh` alias or function from the shell profile**, but the help and `ADOPTING.md` say it runs as the child would. | `prelaunch.go` (`checkAccount`) | open |
| F3 | nice-to-have | test-gap | **No test holds the check for a resumed or a sandboxed child**, nor its folder and time limit. | five mutants, below | open |
| F4 | nice-to-have | claim-without-proof | **The run's own GitHub account is still unchecked, and the PR body doesn't say so.** | `internal/run/cmd.go`, `internal/run/exec.go` | open |

**F1.** Line 4 shortens the home folder to `<home>` but keeps the rest of the report's path, which names the notes repo's folder and its reports folder. The repository is public. [`standards/public-artifacts.md`](https://github.com/ae-lexs/ai-software-factory/blob/bd728ce94e70d6571e29a1748af07b1e450c9696/standards/public-artifacts.md) rule 2 says a public artifact never holds a vault path, and the PR body links this log.
- Reproduction: `scripts/public-artifact-check.sh docs/work/296/live-1.log` with the operator's deny file fails. Two private-name patterns match line 4. A third match, line 2, is only the home-relative path of the config folder, a kind merged logs also hold.
- Every instance: only this line. The PR body, the spec, `accounts.log` and `red-1.log` pass. I ran the private-name patterns over every tracked file on the reviewed head: no file holds this path. One word of the folder's name is already there, in a test (`internal/prompt/prompt_test.go` line 107), so what is new is the full path.
- Severity: the stage contract names the PR body and tracker comments, not logs, so this is a judgement. I call it important because the merge would put the path on `main` for good.
- Fix: write `<reports>/2026-12-30-run-phase-Fixture.md` in that line. No code change, and the gate log stays valid. The old commit stays reachable through the pull request; whether that matters is the operator's call.

**F2.** Claude Code's Bash tool sources the profile's aliases and functions before each command. The check runs the bare command through the prefix, so it doesn't see them. A profile that wraps `gh` to add a person's token, as some password managers' shell plugins do, passes the check.
- Reproduction: in the fixture, a fake child ran `source snap.sh && eval 'gh api user --jq .login'`, where `snap.sh` defines `gh() { GH_TOKEN=person command gh "$@"; }`. `run-attempt` exited 0 and the child's `gh` was "person", in zsh and in bash.
- Places: `run-attempt --help` ("run the same way"), `docs/ADOPTING.md` §9 ("as the child would"), the comment on `checkAccount` ("exactly as the child would"), and the PR body's "What it can't see".
- Not a safety finding: it needs a `gh` wrapper in the profile. The operator's Mac has none (`type gh` in a Claude Code Bash call gives the binary), and `main` has the same gap.
- Fix: name the limit next to the one about git pushes.

**F3.** Each change below was made alone, and the whole `internal/runattempt` package still passed:

| Change | Result |
|---|---|
| skip the account check with `--sandbox` | survives |
| skip the account check with `--resume` | survives |
| drop `GH_CONFIG_DIR` from a resumed child's launch only | survives |
| run the check in `/`, not the child's folder. The comment in `TestChildGetsTheAgentsGHConfig` says the working directory is checked; the assertion isn't there | survives |
| a 24-hour limit in place of `netLimit` | survives |

These changes were caught: no `GH_CONFIG_DIR` at all, or none under `--sandbox`; no check; either of its two calls removed; "contains" in place of "equals"; the exit code ignored; the key read from the environment; `GH_TOKEN` passed through. The code has no such branches today, so this is about later changes. Fix: run the "a person's folder" case with `--resume` and with `--sandbox reviewer` too, and assert `pwd=`.

**F4.** `factory run` checks that the agent's folder exists, not whose account the run itself has. Its own GitHub actions (the review commit's push, the park comments, the merge) use the caller's environment (`shEnv` in `exec.go`). So a run started from a person's shell has agent children and still comments and pushes as the person. `scripts/preflight.sh` checks this account, but only as a step of the skill; `factory run` doesn't call it. `main` is the same.
- Also: a wrong login is found per item, not at the start. Each queued item is claimed, refused and parked with a public comment, and the run still ends with exit 0, as `live-1.log` shows for another refusal.
- Reproduction: read `Main` in `cmd.go`; no call reads the account.
- Fix: say it in "What it can't see". A check at the run's start would close both.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Two `gh api user` calls on the operator's Mac, with a child's variables | to test the real folder | no: confirms `accounts.log` |
| `type gh`, and git's credential helper setting, on the same Mac | whether F2 applies there; the PR's claim on pushes | F2's severity only |
| The operator's deny file, through `public-artifact-check.sh` | the stage's own check | F1. The handed log and the public standard are enough to see it |
| The repository's visibility | F1's severity | F1's severity |

## Raise the bar (not blocking)

- Check the push account too: ask `git credential fill` for github.com and keep only the username line. The gap is disclosed, and it is older than this item.
- Name `FACTORY_NET_TIMEOUT` in the help's account paragraph: it is this call's limit, 120 s when unset.
- `preflight` could report a missing `FACTORY_AGENT_GH_CONFIG_DIR`, so a session learns of it before a run starts.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F1 is open
- [x] Every document in the definition of done updated and matching the code (F2 is a limit to name)
- [ ] Head still green after this commit. At `45709ea`: six checks passed, `test-macos` pending (late)

## Changelog

| Date | Change |
|---|---|
| 2026-12-30 | Review attempt 1 of PR #300 against #296. |
