---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#296
created: 2026-12-30
attempt: 2
verdict: pass
safety: []
findings:
  - {id: F1, severity: important, kind: other, status: fixed}
  - {id: F2, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F3, severity: nice-to-have, kind: test-gap, status: fixed}
  - {id: F4, severity: nice-to-have, kind: claim-without-proof, status: fixed}
  - {id: F5, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F6, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item #296: review against the ticket

**Spec source:** issue #296, and the orchestrator's brief for the item. **Diff:** PR #300, `main...ba2c5d6c126232e9ba9041fe3019ed60aabf6077`; the head, `881e95bd0890e2b18ebc0936bc6702bad9b9f369`, adds only the gate log.
**Reviewer:** Claude, fresh context, 2026-12-30, given the spec, the PR body, the diff, the change since review 1, the head's tree, the logs, review 1 and the brief. **Attempt:** 2

**In short:** F1 to F4 are fixed on this head. Since review 1 the non-test code has changed only in help text and a comment. The fresh pass found two nice-to-haves: one check whose removal no test catches, and one sentence of the PR body that says more than the document it links. Nothing blocks.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | A short bug issue: problem, done-when and scope only. The brief gives the solution. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | None in the issue. The brief settles how the check works. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Three checkable items; no Documents row. The PR body lists the documents. |

**Grade:** usable with the gaps above. Done-when 2, "a run whose `gh` account isn't `FACTORY_AGENT_ACCOUNT`", is judged for the child's account, as the brief defines the check.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Launch and pre-launch check | `internal/runattempt/runattempt.go`, `prelaunch.go` | yes |
| Config key, start of a run | `internal/config/config.go`, `internal/run/cmd.go` | yes |
| Tests | Go test files in the three packages, two shell suites | yes |
| Documents, pin, evidence | `docs/ADOPTING.md`, `factory.yaml`, `docs/work/296/` | yes |

No prediction was in the handed set; "yes" means the file belongs to the item.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `1961353` | `docs/work/296/red-1.log`: first the unknown key; then, with only the key's name known to the reader, the child's `gh` is "person", and the child runs under another account | yes (`bde6c43` is next) |

The tests added after review 1 hold behaviour the code already had, so they have no red commit. The changes they catch are the proof (F3).

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| The child gets the agent's `GH_CONFIG_DIR`, never the caller's | `runattempt.go` (`set`), `config.go` (`AgentGHConfigDir` reads `c.File` only) | holds; preferring the caller's value, or reading the environment, fails a test |
| No token of the caller reaches the child | `passThrough` | holds; adding `GH_TOKEN` fails a test |
| The check runs `gh api user --jq .login` as the child would | `prelaunch.go` (`checkAccount`, `run`): the launch's environment, its folder, its prefix | holds, with the limits now named (F2) |
| With the settings' env and without | `check` | holds; dropping either fails a test |
| Another account: exit 3 with both names, no child, no launch row, the prompt as it was | `check`, `prelaunchChecks` | holds |
| Fresh, resumed and sandboxed children alike | one code path in `run` | holds, and tested now |
| `factory run` refuses at its start without the key | `cmd.go` (`Main`) | holds; taking the check out fails a test |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The child's `gh` is the agent account; a test shows it | `TestChildGetsTheAgentsGHConfig` | yes |
| 2 | Another account is refused before the first child, naming both | `TestAnotherGHAccountRefuses`, `TestEveryKindOfChildIsChecked` | yes, as the brief defines it |
| 3 | A live fixture run opens a pull request by the agent account | not before the merge | no: a recorded exception, below |
| D | Documents: `docs/ADOPTING.md` §9 and three help texts | in the diff; they match the code | yes |

**The recorded exception still holds.** `live-1.log` shows the installed 0.43.0 deletion guard refusing the new key, so a real child can't be launched before the install. What is unproven fails closed: a wrong setup launches nothing. The live run has to be the first step of verify, with a revert if it fails, as the PR body says.

**Worse than `main`?** No case that `main` refuses is let through, and no check is weaker. A launch now also needs GitHub to answer, which is the cost of a check that fails closed.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link | no | claims are linked, or say why there is no link. F6 is a linked claim that its source only partly supports |
| L3 Reading outside the handed set | yes, listed | Read scope, below |
| L4 Go skill | no | `gofmt` and `go vet` are clean on the changed packages; the `gh` call is bounded and cancelled; errors are wrapped with new information |
| L5 Terraform skill | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | other | An evidence log published the private notes folder's path. | `docs/work/296/live-1.log` | fixed in `9ba028e` |
| F2 | nice-to-have | docs-code-mismatch | The check doesn't see a `gh` alias or function, and the texts didn't say so. | help, `ADOPTING.md` §9, `checkAccount`, PR body | fixed in `ba2c5d6` and the PR body |
| F3 | nice-to-have | test-gap | No test held the check for a resumed or a sandboxed child, nor its folder and time limit. | `ghaccount296_test.go` | fixed in `ba2c5d6` |
| F4 | nice-to-have | claim-without-proof | The PR body didn't say that the run's own account is unchecked. | PR body, "What it can't see" | fixed in the PR body |
| F5 | nice-to-have | test-gap | **No test catches the loss of the absolute-path check on the new key.** | `config.go` (`AgentGHConfigDir`), `TestNoAgentGHConfigRefuses/relative` | open |
| F6 | nice-to-have | claim-without-proof | **The PR body says `ADOPTING.md` §9 has the limits it lists; it lacks the last one.** | PR body, "What it can't see"; `ADOPTING.md` §9 | open |

**F1, fixed.** The line now has `<reports>` in place of the folder. `scripts/public-artifact-check.sh`, with the operator's deny file, passes on `live-1.log`, `accounts.log`, `red-1.log`, `review-1.md` and the PR body. The two gate logs match only three general path rules, in the same numbers as a gate log of #290 already on `main`; no private-name pattern matches. The earlier commit stays reachable through the pull request; the operator has been told and decides.

**F2, fixed.** All four places name the limit: `run-attempt --help`, `ADOPTING.md` §9 (with "don't wrap `gh` there"), the comment on `checkAccount`, and the PR body.

**F3, fixed.** I made each of review 1's five changes again, alone, in a copy of the head, and ran the item's tests:

| Change | Caught by |
|---|---|
| skip the account check with `--sandbox` | `TestEveryKindOfChildIsChecked/sandboxed` |
| skip the account check with `--resume` | `TestEveryKindOfChildIsChecked/resumed` |
| drop `GH_CONFIG_DIR` from a resumed child's launch only | `TestEveryKindOfChildIsChecked/resumed` |
| run the check in `/` | `TestChildGetsTheAgentsGHConfig` |
| a 24-hour limit in place of `netLimit` | `TestAGHThatHangsRefuses` |

Twelve more were caught: no `GH_CONFIG_DIR` at all, or none under `--sandbox`; the caller's folder preferred; the first call taken out; the second call run with the settings' env; "contains" in place of "equals"; the exit code ignored; the key read from the environment; `GH_TOKEN` passed through; the missing-folder refusal taken out; the not-a-folder refusal taken out; the check at `factory run`'s start taken out. One was not (F5).

**F4, fixed.** The PR body and `ADOPTING.md` §9 say that `factory run`'s own pushes, park comments and merge use the account of the shell that starts it. The code agrees (`shEnv` in `exec.go` passes the caller's environment). They also say that `preflight.sh` checks that account; `internal/preflight/preflight.go` (`checkAccount`) does.

**F5.** The "relative" case uses `gh-agent`, a folder that doesn't exist from the test's working folder. So the next check (the folder can't be read) refuses it, and names the key too.
- Reproduction: in `AgentGHConfigDir`, replace `if !filepath.IsAbs(d)` with `if false`, then `go test ./internal/runattempt ./internal/run -run 'TestNoAgentGHConfigRefuses|TestRunRefusesWithNoAgentIdentity'`: both packages pass.
- Every instance: only this check. The missing-folder and not-a-folder refusals are each held; without the empty-value one, this check would refuse the empty value.
- Effect: small. The code is right today, and without the check a relative folder would still have to pass the account check from the child's own folder.
- Fix: expect "not an absolute path" in that case.

**F6.** "What it can't see" ends by saying that `ADOPTING.md` §9 has these limits. §9 has the ones about pushes, the alias or function, and the run's own account. It doesn't say that a wrong login is found at each launch, so that each queued item is parked with a comment.
- Reproduction: read the paragraph "Whose GitHub account agents use" in `docs/ADOPTING.md`; its only use of "park" is about whose account posts the comments.
- Every instance: only this sentence.
- Fix: in the PR body, say that §9 has the first three. No new commit is needed.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| The operator's deny file, through `public-artifact-check.sh` | the stage's own check | F1's status. The handed log shows the changed line |

## Raise the bar (not blocking)

- `preflight` could report a missing `FACTORY_AGENT_GH_CONFIG_DIR`, and `factory run` could ask for the agent folder's login once at its start. A wrong login would then stop the run instead of parking the queue item by item.
- Name `FACTORY_NET_TIMEOUT` in the help's account paragraph: it is this call's limit.
- The PR body's list of tests lacks a comma between `TestTheSettingsEnvDoesNotHideAnotherAccount` and `TestEveryKindOfChildIsChecked`.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit. At `881e95b`: six checks passed, `test-macos` pending (late). The gate log of `ba2c5d6` is a pass on all six targets.

## Changelog

| Date | Change |
|---|---|
| 2026-12-30 | Review attempt 2 of PR #300 against #296. |
