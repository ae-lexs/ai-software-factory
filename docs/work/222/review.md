---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#222
created: 2026-12-22
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: important, kind: fail-open, status: fixed}
  - {id: F3, severity: nice-to-have, kind: test-gap, status: fixed}
  - {id: F4, severity: nice-to-have, kind: other, status: fixed}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F6, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: N1, severity: nice-to-have, kind: test-gap, status: open}
  - {id: N2, severity: nice-to-have, kind: other, status: open}
  - {id: N3, severity: nice-to-have, kind: fail-open, status: open}
---

# Work item 222: review against the ticket

**Spec source:** issue #222. **Diff:** PR #223, `main...816b402f445f15449d1a1b034b0dda33296ed636`.
**Reviewer:** independent reviewer (Claude), 2026-12-22, fresh context: the handed set only. **Attempt:** 2. **Scope:** planned PR 1 of 3, part (b), done-when 1 to 4; parts (a) and (c) are not judged.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | No: a follow-up issue with Problem, Done when, and Scope and class. Done-when 4 stands in for the test plan |
| Decision section: concerns answered; no needs-human-approval left | None open for part (b) |
| Definition of done: each item names an artifact; Documents row present | Items 1 to 4 are testable. No Documents row; the PR body's Documents table was used instead |

**Grade:** usable with the gaps above.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Go code | `internal/config/config.go`, `internal/run/{cmd,exec}.go`, `internal/runattempt/runattempt.go` | yes |
| Checks | `scripts/gate-check.sh`, `scripts/merge-checks.sh`, `scripts/lib/agent-commits.sh` (new) | yes |
| Tests, red logs, review 1 | three `identity222_test.go`, three other Go test files, six shell suites, `docs/work/222/` | yes |
| Documents and pin | `CONTRIBUTING.md`, `docs/ADOPTING.md`, `stages/{execute,review}.md`, `standards/hooks-and-checks.md`, `factory.yaml` (0.26.0) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the implementation commit? |
|---|---|---|
| `041c739` | `docs/work/222/red-1.log`: the child and the review commit take another identity; both checks pass a person's commit | yes: `678c91b` follows it |
| `1db3bc2` | `docs/work/222/red-1b.log`: F1 (config, run, gate, merge checks), F2, F4 and F6 fail; F3's new test fails on F1's defect | yes: `7b44bb6` follows it |

## Review 1's findings

| # | Fixed? | How it was checked |
|---|---|---|
| F1 | yes | `AgentIdentity` reads `Config.File`, which holds only what the file sets, and all four readers go through it. With the account, or both keys, only in the environment and naming a person: `gate-check.sh` and `merge-checks.sh` exit 2. With a complete file and a person in the environment, a person's commit is still refused, exit 1. Pointing `AgentIdentity` back at `Values` fails its test |
| F2 | yes | `--depth 1 --branch` and `--depth 1 --no-single-branch` clones: exit 2, naming the shallow clone. After `git fetch --unshallow` the same clones are judged on their commits. Removing the check fails the suite |
| F3 | yes | with the refusal in `internal/run/cmd.go` made to go on, `TestRunRefusesWithNoAgentIdentity` fails |
| F4 | yes | identity and shallow checks now run before `tmp_dir`, with nothing that can fail between it and the trap. Temp entries after a refusal: 0 before, 0 after |
| F5 | yes | `factory run --help` names both keys; `CONTRIBUTING.md` §3, `standards/hooks-and-checks.md` and the PR body say what a person's push to `main` meets |
| F6 | yes | a replace ref and a unit separator in an email are both refused by the suite; removing `--no-replace-objects` fails it. N3 is a neighbouring state |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| `run-attempt` sets author and committer, name and email, in every child, from the config file only | `internal/runattempt/runattempt.go` (`set`), `internal/config/config.go` (`AgentIdentity`) | holds |
| No git config file is written | `TestChildCommitsAsTheAgentAccount` compares the global, clone and worktree config | holds |
| None, or more than one, is a refusal before any launch, printing no other address from the list | `run-attempt` before the clone is read, `factory run` before the loop starts; `TestAgentIdentity` | holds |
| The review commit uses the same identity | `internal/run/exec.go` (`identityEnv`); the only commit the coordinator makes there | holds |
| The gate checks every commit `origin/main` doesn't have, before a target runs | `scripts/gate-check.sh`; also run on a person's commit below the head and one merged in from a side branch | holds |
| The merge checks use GitHub's list, and a list that isn't whole is exit 2 | `scripts/merge-checks.sh` (`branch_commits`); 1 commit listed and 251 counted: exit 2 | holds |
| `--accept-flaky` can't accept such a commit | tested in `merge-checks.test.sh` | holds |
| The pre-push hook and its list are unchanged | no `.githooks/` file in the diff | holds |
| Gate PASS and native race tests on `816b402` | the two logs in `checks/` | holds |
| CI on the head | `checks/`: five checks passed, `test-macos` still queued when read | pending: the merge waits for it |
| Live check PASS on `678c91b`; the runs on #221's commits | linked, or noted as local; not opened or repeated here | not checked. The PR body says the live check predates attempt 2; that change only narrows where the identity is read from |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The child's identity from the local config, never the caller's environment; no git config; refusal before launch | `internal/runattempt/runattempt.go`, `internal/config/config.go` and their #222 tests | yes |
| 2 | The review commit has the same identity | `internal/run/exec.go`, `TestReviewCommitIsTheAgentAccounts` | yes |
| 3 | Both checks refuse any other commit, name each, and refuse an unreadable list | both scripts; the gate's unreadable list has no test (N1) | yes |
| 4 | Tests red first; live check | both red logs; the live check is claimed in the PR body | tests yes; live check not checked here |
| D | Documents: the five in the PR body's table, and five help texts | all in the diff, and each matches the code | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | links, or a `(no link: reason)` note, on the results claimed |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | rules walked over the changed Go; none broken |
| Known failure classes K1-K5 | no | K1: missing, partial and unreadable inputs refuse. K2: `MAKEFLAGS` still cleared. K3, K4, K5: no hit |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1-F6 | as in review 1 | as in review 1 | Review 1's findings | the table above | fixed |
| N1 | nice-to-have | test-gap | The gate's refusal of a commit list it can't read has no test | below | open |
| N2 | nice-to-have | other | With `log.showSignature=true`, the gate refuses the agent's own signed commits, with a garbled message | below | open |
| N3 | nice-to-have | fail-open | A crafted `info/grafts` file hides a commit from the gate | below | open |

No critical or important findings are open.

**N1.** The code is right: with a mid-branch commit object missing, `gate-check.sh` ends `FAIL <sha> commit-identity`, exit 2. But with that refusal replaced by a no-op in a copy, `gate-check.test.sh` still gives 32 passed, 0 failed. Done-when 3 names this refusal, and the merge checks' half is tested. Fix: a case that moves one commit object of the fixture away.

**N2.** git prints a signature line before each signed commit, even with `--format`, so the four-line records shift. A signed agent commit was refused with exit 1 and a line that puts a sha in the author's place. It fails closed: a person's signed commit was refused too. Unsigned commits are not affected. Only `gate-check.sh` is concerned. Fix: `-c log.showSignature=false` on that `git log`.

**N3.** An `info/grafts` line in the git folder that skips a person's commit gave `gate-check: PASS`. With the file emptied, the same head was refused. `--no-replace-objects` doesn't cover grafts. It is F6's kind: it needs deliberate local crafting, outside the item's `mistakes` class, git itself warns that grafts are deprecated, and `merge-checks.sh` reads GitHub's list. Fix, if wanted: refuse when that file has content.

**Experiments run**, in a scratch copy of the head with a binary stamped 0.26.0:
- The suites `gate-check` (32), `merge-checks` (112), `pre-push` (58), `factory-config` (132), `gate-check-advance` (42), `run-attempt` (7), `public-artifact-check` (19) and `late-checks-docs` (20) pass.
- `tmp.test.sh` gave 89 of 90. The one failure is `adr-amendment-check.sh`, which needs the parent commit that the handed tree, with no history, lacks. The gate log on the head has 90 of 90.
- `internal/config` in full, and the identity, review-commit and #201 tests of `internal/run` and `internal/runattempt`, pass. `go vet` on the three packages and `gofmt` are clean.
- Five mutants: four caught, one survived (N1).
- On fixture repos with the real `gate-check.sh`: an empty subject, a Latin-1 subject under a UTF-8 locale, a carriage return in a subject, a commit already on `main`, a call from a worktree, and `format.pretty`, `color.ui` and `log.mailmap` set all behave as they should.
- `merge-checks.sh` was run with a stub `gh`.

The full gate, the race tests and CI were read from `checks/`, not run again.

## Read scope

Only the handed set. The links in the PR body were not opened.

## Raise the bar (not blocking)

- Say in `stages/execute.md` that a commit GitHub makes itself (the *Update branch* or *Revert* button) has GitHub as committer and is refused, so agents update and revert with local git (repeated from review 1).

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit (`test-macos` was still queued on `816b402`)

**Verdict: PASS.** No critical or important finding is open. The three new findings are nice-to-have.

## Changelog

| Date | Change |
|---|---|
| 2026-12-22 | Review attempt 2 of PR #223 against #222. |
