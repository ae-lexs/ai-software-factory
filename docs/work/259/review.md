---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#259
created: 2026-12-26
attempt: 1
verdict: pass
safety: []
findings:
  - {id: F1, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F2, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F3, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 259: review against the ticket

**Spec source:** issue #259. **Diff:** PR #261, `main...94b375b4de1131217ebeeed2b851a3fa466ed57a`.
**Reviewer:** fresh-context agent, 2026-12-26, given the handed set, plus read-only GitHub calls that its brief allowed (Read scope). **Attempt:** 1

**Verdict: pass.** The pin is right, it is unused on `main`, and nothing else changes. The three findings are about wording, all nice-to-have. No finding makes `main` worse.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, Done when, Decision, Scope and class. No separate test plan: item 2 of Done when is one. Enough for a one-line change. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | One row, decided. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Three checkable items, not tagged. "Documents: none" is under Scope and class. |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| `factory.yaml` | 1, one line | yes |
| `docs/work/259` | 3 new: `spec.md`, `red-1.log`, `green-1.log` | yes, the record |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `11a9774` | `docs/work/259/red-1.log`: the stale binary is accepted, `merge-eligible: yes`, exit 0 | yes; its child `94b375b` changes the pin. `11a9774` also holds a one-line placeholder of `green-1.log`, with no result in it |

## Claims checked against the diff

| Claim | How checked | Result |
|---|---|---|
| `main` has two builds with pin 0.35.7, `0127bd2` (#258) and `f8c0067` (#257) | `f8c0067` is the child of `0127bd2`; the comparison doesn't touch `factory.yaml` | holds |
| `f8c0067` changes Go code | It changes `internal/iteration` and `internal/mergeeligible` | holds |
| A clone at `f8c0067` with the older binary isn't refused | `internal/pin/pin.go`, `Check`: refuses only when the two version strings differ | holds |
| That binary says yes to a pull request with four review rounds and no override line | `red-1.log`; `docs/work/256/live-2.log` has the same call refused with #256's code, "4 review rounds" | holds, but the four are the item's rounds: F2 |
| No earlier commit on `main` has used 0.35.8 | Read the pin at each of the 61 commits on `main` that changed `factory.yaml` | holds: none has it, the highest is 0.35.7 |
| `pin-bump` passed on #257 before #258 merged | The check finished at 07:05:56Z on `ae6dda0`; #258 merged at 08:11:31Z | holds |
| `pin-bump` doesn't run on `main` | `.github/workflows/ci.yaml`: `if: github.event_name == 'pull_request'`; skipped on `f8c0067` | holds |
| Until `make install`, every command refuses | `cmd/factory/main.go` | almost: F1 |
| The same call is refused with exit 3, naming `make install` | `green-1.log`. In `cmd/factory/main.go`, `merge-eligible` calls `pin.Check` before anything else and returns 3 on a mismatch; the log's message is that function's text | holds |
| Both logs are real runs against ae-lexs/factory-fixture#17 | The pull request is there, with the head SHA in the logs. The refused run stops at the pin, so it never reaches GitHub | consistent; the runs themselves can't be replayed from the handed set (F3) |
| The gate passed on `94b375b` | The gate log: five targets, exit 0, `PASS` | holds |
| CI | Five checks passed; `test-macos` was still queued | holds; the merge waits for `test-macos` |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The pin is 0.35.8, used by no earlier commit on `main`, higher than 0.35.7 | `factory.yaml:179`; the history above | yes |
| 2 | Red, then green, with real binaries | `red-1.log`, `green-1.log`, and the code path above | yes; which commit the binary was built from is stated, not shown (F3) |
| 3 | Nothing else changes | Four files: the pin line and this item's record | yes |
| D | Documents: none | None in the diff. No other file outside `docs/work` names 0.35.7 | yes |

No ADR changes. The PR body passes `scripts/public-artifact-check.sh` with the handed deny list.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no code |
| L2 A PR claim without a link to its source | no | The result claims link commits, logs or pull requests, or say why there is no link. The rest name a file or check in this repo |
| L3 Reading outside the handed set | read, listed | Done when 1 can't be checked from the handed set (no git history). The brief allowed the GitHub reads, and anyone can repeat them, so this isn't a finding |
| L4 Go that breaks a rule of the Go skill | no | no Go in the diff |
| L5 Terraform that breaks a rule of the Terraform skill | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | claim-without-proof | The PR body says that until `make install` "every command refuses". `version`, `pin`, `shell-prefix`, `timeout` and each command's `--help` don't check the pin. | `cmd/factory/main.go`, the usage text and `run` | open; a PR body edit, no commit. `main` has this behaviour already; not worse |
| F2 | nice-to-have | claim-without-proof | factory-fixture#17 is said to have four review rounds. It has one; the other three are on #16, and the four belong to the item, #15. Two places: the PR body (Summary, second bullet) and the first line of `red-1.log`. This matters because counting across pull requests is exactly what #256 added. | `docs/work/256/live-2.log`: "3 rounds on 1 other pull requests linked to the item" | open; wording only. Not worse than `main` |
| F3 | nice-to-have | claim-without-proof | The logs don't show where the binary came from. Both builds print 0.35.7, and the build at `0127bd2` is only stated in a comment. The red output does show a 0.35.7 binary without #256's count, and on `main` only `0127bd2` fits that. The same comment says a binary built at `f8c0067` refuses the call; that run isn't in the log, but #256's record has it for #257's branch. | `red-1.log`, line 1; `docs/work/256/live-2.log` | open; the refusal follows from the code either way. Not worse than `main` |

No critical or important findings, and no safety finding.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| `factory.yaml` at each commit on `main` that changed it | Done when 1 | yes, verdict |
| PR #261: files, commits, checks, body | that the handed set matches GitHub, and the red commit's content | yes, red-first proof |
| PRs #257 and #258, their commits and checks | the PR body's account of the collision | yes, claims |
| Issue #259 | that `spec.md` is the issue body | no |
| ae-lexs/factory-fixture#15, #16, #17 | the review rounds | supports F2; the handed `live-2.log` shows it too |

## Raise the bar (not blocking)

- Print the commit and the build step in a log that depends on which binary ran.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code (none)
- [ ] Head still green after this commit, `test-macos` included

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Review attempt 1 of PR #261 against #259. |
