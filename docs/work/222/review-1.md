---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#222
created: 2026-12-22
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F6, severity: nice-to-have, kind: fail-open, status: open}
---

# Work item 222: review against the ticket

**Spec source:** issue #222. **Diff:** PR #223, `main...cd4b8f6390a9aa442ee5969f27311434d0bf8aaf`.
**Reviewer:** independent reviewer (Claude), 2026-12-22, fresh context: the handed set only. **Attempt:** 1. **Scope:** planned PR 1 of 3, part (b), done-when 1 to 4; parts (a) and (c) are not judged.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | No: a follow-up issue with Problem, Done when, and Scope and class. No separate test plan or measurement plan; done-when 4 covers tests and the live check |
| Decision section: concerns answered; no needs-human-approval left | Order, split and attempts are Alexis's (2026-12-22). None open for part (b) |
| Definition of done: each item names an artifact; Documents row present | Items 1 to 4 are testable. No Documents row; the PR body's Documents table was used instead |

**Grade:** usable with the gaps above.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Go code | `internal/config/config.go`, `internal/run/{cmd,exec}.go`, `internal/runattempt/runattempt.go` | yes. `config.go` also restructures how `locate` parses its argument, with no change in behaviour found |
| Checks | `scripts/gate-check.sh`, `scripts/merge-checks.sh`, `scripts/lib/agent-commits.sh` (new) | yes |
| Tests and red log | three `identity222_test.go`, three Go test files, five shell suites, `docs/work/222/red-1.log` | yes |
| Documents and pin | `docs/ADOPTING.md`, `stages/{execute,review}.md`, `standards/hooks-and-checks.md`, `factory.yaml` (0.26.0) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `041c739` | `docs/work/222/red-1.log`: the child and the review commit take another identity; 8 gate-check cases and 17 merge-checks cases fail | yes: `678c91b` follows it in the handed commit list |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| `run-attempt` sets both identities in every child, from the config file only | `internal/runattempt/runattempt.go` (`fileOnly`, `set`) | holds |
| No git config file is written | `TestChildCommitsAsTheAgentAccount` compares the global, clone and worktree config | holds |
| No single identity refuses before any launch | `run-attempt`: holds. `factory run`: only when the environment doesn't supply it | **does not hold for `factory run`** (F1) |
| The review commit uses the same identity | `internal/run/exec.go` (`identityEnv`); its source is `internal/run/cmd.go` | holds when the config has both keys, else F1 |
| The gate and the merge checks refuse any other commit | `scripts/lib/agent-commits.sh` and both callers | holds with a complete config and a full clone; else F1, F2 |
| "A list that can't be read, or isn't whole, is exit 2" | `merge-checks.sh` compares the listed and counted commits. `gate-check.sh` has no such check | **does not hold for the gate** (F2) |
| `--accept-flaky` can't accept such a commit | `scripts/merge-checks.sh`; tested | holds |
| A refusal prints no other address from the list | `AgentIdentity` | holds |
| The pre-push hook is unchanged | no `.githooks/` file in the diff | holds; F5 for its effect on a push to `main` |
| Live check and the runs on #221's commits | not in the handed set | not checked |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The child's identity from the local config, no git config, refusal before launch | `internal/runattempt/runattempt.go` and its two #222 tests | yes |
| 2 | The review commit has the same identity | `internal/run/exec.go`; its source accepts the caller's environment | partly (F1) |
| 3 | Both checks refuse any other commit, name each, and refuse an unreadable list | both scripts and their `222:` cases | partly (F1, F2) |
| 4 | Tests red first; live check | red log; the live check is linked from the PR body and was not opened | tests yes; live check not checked |
| D | Documents: `docs/ADOPTING.md`, `standards/hooks-and-checks.md`, `stages/execute.md`, `stages/review.md`, four help texts | all in the diff; statements that don't match the code are in F1; omissions in F5 | partly |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | local runs carry a `(no link: reason)` note. The whole-list claim is linked to nothing and is wrong for the gate: F2 |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | rules walked over the changed Go; none broken |
| Known failure classes K1-K5 | yes, K1 | F1, F2. K2 to K5: no hit |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | The agent identity can come from the caller's environment in three of the four places that read it | below | open |
| F2 | important | fail-open | `gate-check.sh` passes a truncated commit list from a shallow clone | below | open |
| F3 | nice-to-have | test-gap | `factory run`'s own refusal has no test | below | open |
| F4 | nice-to-have | other | `gate-check.sh` leaves its temp folder behind on an identity refusal | below | open |
| F5 | nice-to-have | docs-code-mismatch | Two consequences are missing from the documents | below | open |
| F6 | nice-to-have | fail-open | Two crafted local states pass the gate | below | open |

**F1.** `config.Load` fills a key the file leaves out from the environment. `run-attempt` hides the two keys (`fileOnly`), but the other readers don't. Every instance:
- `internal/run/cmd.go`: with neither key in the file and both in the environment, `Main` started the loop with the environment's identity for the review commit. `run-attempt` would then refuse the child, but only after the item is claimed, against the comment "checked before anything is claimed".
- `scripts/gate-check.sh`, through `factory-config.sh agent-identity`: with `FACTORY_AGENT_ACCOUNT` missing from the file and set to a person's login in the environment, and that person's noreply address in the list, a person's commit gave `gate-check: PASS`, exit 0. With no environment value: exit 2, as intended.
- `scripts/merge-checks.sh`, same path: a person's commit gave exit 0 and "commits: 1, all by the agent account".
- Statements this contradicts: `docs/ADOPTING.md` §9 ("Without the noreply address in the config, the run, the gate and the merge checks all refuse"), the headers of both scripts ("no agent identity in the local config" is exit 2), and the `AgentName` comment in `internal/run/exec.go` ("from the local config").

A complete config is not affected: the file's value wins, which was also run. Fix: read the two keys from the file only in `agent-identity` and in `factory run`, as `run-attempt` does, with a test for each reader. The existing K1 cases run with the environment unset.

**F2.** `git log` in a shallow clone stops at the shallow boundary without an error. On a fixture branch with a person's commit under an agent's head:
- a full clone: `FAIL <sha> commit-identity`;
- `git clone --branch feat --depth 1`, with no `origin/main`: PASS, "commits since main: 1, all by the agent account";
- the same with `--no-single-branch`, so `origin/main` is there: PASS.

This contradicts the PR body ("isn't whole, is exit 2") and the script header ("every commit of SHA when there is no origin/main"). Two things limit it: `merge-checks.sh` reads GitHub's list, and this repo's `scan` target fails on a shallow clone (`scripts/gitleaks-scan.sh`). The identity check itself still fails open for any other target list. Fix: refuse when `git rev-parse --is-shallow-repository` isn't `false`, with a test.

**F3.** In a copy, `internal/run/cmd.go` was changed to go on with an empty identity instead of refusing. The `internal/run` tests selected by `Run|Main|Identity|Deny|Cmd|Review` still passed. `commitReview` would refuse later, so the mutant fails closed, but after the claim and the launches. `TestRunRefusesAMissingDenyFile` is the pattern to copy.

**F4.** `agent_email ... || die` sits between `tmp_dir T` and the cleanup trap. Each refusal left one more folder in the temp root (11 entries before, 12 after). `standards/hooks-and-checks.md` (Temp paths) puts the trap on the line after `tmp_dir`. Fix: read the identity before `tmp_dir`.

**F5.** Both instances are omissions:
- `factory run --help` ("Needs FACTORY_SCRATCH_ROOT and FACTORY_REPORTS in the local config ...") doesn't name the two keys the run now requires.
- A push to `main` needs a gate-check PASS log, and the gate now refuses a person's commits. So a person's direct admin push of their own commits can't pass the hook. `standards/hooks-and-checks.md` (Pre-push, "the hook matters for the admin push") and `CONTRIBUTING.md` §3 don't say so. The PR body names only the merge checks for a person's branch. `docs/ADOPTING.md` does give the way out: merge on GitHub.

**F6.** Both need deliberate local crafting, outside the item's `mistakes` class, and `merge-checks.sh` covers them:
- a `git replace` ref standing in for a person's commit: PASS (`git --no-replace-objects log` closes it);
- an author email holding the unit separator, `<agent>0x1f<agent>`, with a person as committer: PASS. The columns shift. `merge-checks.sh` cleans control characters first; the gate doesn't.

**Experiments run**, in a scratch copy of the head with a binary stamped 0.26.0: the cases above on fixture repos with the real `gate-check.sh`, and `merge-checks.sh` with a stub `gh`; a temporary Go test of `Main` for F1. The suites `gate-check` (27), `gate-check-advance` (42), `merge-checks` (111) and `pre-push` (58) all pass. `log.showSignature=true` in the clone doesn't open the gate. The full gate, race tests and CI were read from `checks/`, not run again.

## Read scope

Only the handed set. The links in the PR body were not opened.

## Raise the bar (not blocking)

- Say in `stages/execute.md` that a commit GitHub makes itself (the *Update branch* or *Revert* button) has GitHub as committer and is refused, so agents update and revert with local git.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1, F2 open)
- [ ] Every document in the definition of done updated and matching the code (F1)
- [ ] Head still green after this commit

**Verdict: FAIL.** Two important findings are open (F1, F2); none is critical.

## Changelog

| Date | Change |
|---|---|
| 2026-12-22 | Review attempt 1 of PR #223 against #222. |
