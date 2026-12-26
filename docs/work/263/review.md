---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#263
created: 2026-12-26
attempt: 1
verdict: pass
safety: []
findings:
  - {id: F1, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F2, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F3, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: injection, status: open}
---

# Work item 263: review against the ticket

**Spec source:** issue #263. **Diff:** PR #264, `main...834b37ef8d4ce8c71ad58e70a79492e8a15240f4` (base `5098893`).
**Reviewer:** fresh-context agent, 2026-12-26, given the handed set, plus read-only GitHub calls that its brief allowed (Read scope). **Attempt:** 1

**Verdict: pass.** The stamp, the refusal and the report do what the ticket asks, in both build modes and with real binaries. No critical or important finding. Nothing here makes `main` worse: `main` has no commit check at all, and the pin check is unchanged. F1 is the one to fix first: two unusual states in which a stale binary still starts, each a short fix.

`test-macos` has not passed on this head. GitHub had no macOS runner for it, and it ended cancelled with no step run. The merge has to wait for a green re-run.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, Done when, Decision, Scope and class. No separate test plan: item 6 of Done when is one. Enough for this change. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Three rows, all decided, 2026-12-26. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Seven checkable items, not tagged. Item 7 names the documents. |

**Grade:** usable as is.

## Diff stat

27 files, 841 insertions, 36 deletions. The handed set has no context packet, so "predicted" means named or implied by the spec.

| Area | Files | Inside the predicted set? |
|---|---|---|
| The check: `internal/stale`, `internal/preflight`, `internal/run`, `cmd/factory` | 10 | yes |
| The stamp and the report: `Makefile`, `scripts/build-commit.sh`, `scripts/pin-bump-report.sh`, `ci.yaml` | 4 | yes |
| Shell tests | 3 | yes; `run-parked.test.sh` gets an origin for its fixture clone, because `factory run` now needs one |
| Documents, and the pin in `factory.yaml` | 6 | yes |
| `docs/work/263` | 4 | yes, the record |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `b238528` | `docs/work/263/red-1.log`: with inert stubs, the stale, unstamped and collision cases fail | yes; its parent is `5098893` and its child `6d14ef3` holds the change |

`e0151f5` edits two of the red tests after the red commit. I read that diff: it restructures them and drops no assertion.

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| Both build modes stamp the commit | `Makefile` (`install`). I built both: the clean commit; `-dirty` after an edit in `cmd/`; `unknown` in host mode with no `.git` | holds |
| `factory commit` prints the stamp, with no pin check | `cmd/factory/main.go`; `TestCommitStamp` | holds |
| `preflight` checks the commit after the pin, in its fourth check | `internal/preflight/preflight.go` (`Check`) | holds |
| `factory run` checks in every mode, after a fetch | `internal/run/cmd.go` (`Main`), `stale.FetchAndCheck`. With real binaries, a Go change pushed from another clone was refused | holds; the fetch isn't pinned by a test (F2) |
| The refusal names both commits and `make install` | `internal/stale/stale.go`; seen with real binaries | holds |
| It refuses when it can't be told | No stamp, `-dirty`, `unknown`, a commit the clone lacks, no `origin/main`, offline, a shallow clone, `GIT_DIR` at an unrelated repo: all refused | holds, except the states in F1 |
| The CI job reports on pushes and stays green | `ci.yaml`, `scripts/pin-bump-report.sh`. A collision, an all-zero base, an unknown base and an empty base each give one annotation and exit 0 | holds in the script; the job's first real run is this merge, as the PR says |
| On pull requests the check still fails | The step runs `make pin-bump`, unchanged, with the same parents. It passed on this head | holds |
| A dirty binary fails the `run-parked` suite | Built one and ran it: `FAIL`, with the reason | holds |
| Links and short SHAs in the PR body | Every linked path exists at the head; `b238528` and `e0151f5` are on the branch | holds |
| No existing test or check weakened | `deny215_test.go`, `identity222_test.go`: only the new `Fresh` argument. `preflight_test.go`: the same assertions, five cases added. `run-parked.test.sh`: stricter | holds |

**Mutations.** 27 mutants of the key lines: 18 killed, 9 survived. Of the nine, one changes nothing (without the `$` in the stamp's pattern, `<sha>-dirty` is still refused, as a commit the clone lacks). One, no stamp in host mode, can only fail where `make install` runs in host mode, which is `test-macos`. The other seven are F2.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The stamp, both modes; dirty or outside git is never a clean commit | `scripts/build-commit.sh`, `build-commit.test.sh` (14 passed), my own builds | yes |
| 2 | `preflight` and `factory run` refuse a stale binary, naming both commits | `internal/stale`, `live-1.log`, my own run | yes |
| 3 | They refuse when the check can't be made | `TestUnknownIsRefused`, `TestPreflight`, my own run | yes; F1 for two states outside the list |
| 4 | A merge with no Go path doesn't make it stale | `TestFreshBinaryPasses`, `live-1.log` | yes |
| 5 | `pin-bump` on pushes, report-only; still fails on pull requests | `ci.yaml`, `pin-bump-report.test.sh` (12 passed) | yes |
| 6 | Red, then green, for each part, and a live check | `red-1.log`, `green-1.log`, `live-1.log` | yes |
| D | Documents: ADR-001 D5, `standards/hooks-and-checks.md`, the `--help` texts | All three in the diff and matching the code, as are `ADOPTING.md`, `CONTRIBUTING.md` and the `/factory-run` skill. `adr-amendment-check.sh` passes: v1.6, dated, with reason, evidence and security flag | yes |

The gate log handed over ends in `gate-check: PASS` for this head. On the head, `go`, `lint`, `pin-bump`, `test-linux` and `gitleaks` passed.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | the gate run is marked "a local run, no link" |
| L3 Reading outside the handed set | listed, not relied on for a finding | Read scope |
| L4 Go that breaks a rule of the Go skill | no | sentinel errors wrapped with context; the interface is one method, defined by its consumer; the context is passed, not stored |
| L5 Terraform that breaks a rule of the Terraform skill | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | fail-open | **Two unusual states let a stale binary start.** (a) The Go check passes the caller's `GIT_*` variables to git. With `GIT_LITERAL_PATHSPECS=1`, `:(top,icase)cmd` is read as a literal file name, `rev-list` finds nothing, and the binary counts as fresh. `build-commit.sh` and `pin-bump-check.sh` clear `GIT_*`, and so does `run-attempt`'s own git; this check doesn't. (b) `git fetch origin main` doesn't always move `origin/main`: not when origin has a tag named `main` (git takes the tag), nor when the clone's fetch refspec leaves `main` out. The check then compares with the old `origin/main` | `internal/stale/stale.go` (`Check`, `FetchAndCheck`), `internal/preflight/preflight.go` (`checkMain`, the same fetch). Reproduced with a real stale binary. (a): `GIT_LITERAL_PATHSPECS=1 scripts/preflight.sh` prints `preflight: ready`; without it, "older than main's last Go change". `run.sh --dry-run` also gets past the check. (b): with the tag, `preflight: ready` on a clone behind origin; `run.sh` gets past with the tag and with the narrowed refspec | Open. Not graded higher: no factory step or documented setup produces these states, and origin has no tags today. `main` has no commit check, so this isn't worse; the fetch in `checkMain` is already on `main`, the rest is new here. Fix: clear `GIT_*` for these git calls, and fetch `+refs/heads/main:refs/remotes/origin/main` |
| F2 | nice-to-have | test-gap | **Seven behaviours can be removed with the affected suites green.** (1) `factory run`'s fetch: `stale.Check` in place of `stale.FetchAndCheck`. (2) `preflight` getting the commit: without `Commit: commit` it refuses every binary. In `build-commit.sh`: (3) `cmd`, (4) `go.sum`, (5) `icase`. In `ci.yaml`: (6) `github.event.before` replaced by `github.sha`, so the push job always says "no Go change"; (7) `continue-on-error` removed | (1), (2): `cmd/factory/main.go`; the Go tests of the four affected packages (for `internal/run`, its stale, deny and identity tests) and the suites `build-commit`, `pin-bump-report`, `preflight` and `run-parked` pass. (3)-(5): `build-commit.test.sh` passes. (6), (7): `pin-bump-report.test.sh` passes | Open. The code is right in all seven. (1) and (6) matter most, since they would fail silently; `live-1.log` shows (1) once, by hand. New in this pull request |
| F3 | nice-to-have | fail-open | **A build changed by a file outside the Go paths gets a clean stamp.** An untracked `go.work` at the clone's top changes what `go build` compiles, and the stamp is still the plain commit; the same goes for an untracked `vendor/` | `scripts/build-commit.sh`: with each in place it printed the bare commit. I checked the stamp, not a changed build | Open. It matches the spec, which names the four Go paths, and the repo has neither file. `preflight` refuses while the file is there (the tree isn't clean); `factory run` doesn't. New in this pull request. A file hidden by `.gitignore` or `assume-unchanged` isn't seen either; the script's header says the first |
| F4 | nice-to-have | other | **A fresh start can be refused when several begin at once, just after `main` moved.** The parallel fetches race for the ref lock and the loser is refused with "can't fetch origin main" | 12 parallel `run.sh --dry-run` in one clone with `origin/main` behind, five rounds: 10 of 60 hit `cannot lock ref`. A later start works | Open. It fails closed, clears by itself, and the loop is serial. `preflight` has the same fetch on `main`; `factory run`'s is new here |
| F5 | nice-to-have | injection | **A file name with a newline can write its own workflow command.** The report prints the check's output as it is, so a Go path holding a newline and then `::error::` starts a line of its own in the job's log | `scripts/pin-bump-report.sh` (`printf '%s\n' "${out}"`): a fixture name gave a second `::error` line. The summary is safe: every line is indented | Open. Outside the threat class (such a name isn't an honest mistake), and the pull-request job on `main` already prints the same list |

No critical or important findings. No safety finding in the item's threat class (`mistakes`).

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Issue #263, body and comments | Compare with `spec.md`: the same text, no comments | no |
| PR #264: head, base, commits, check runs, the `test-macos` annotation | Confirm the head, the red commit's order and the checks | only for the note that `test-macos` hasn't passed |
| Commits `b238528`, `e0151f5`, `8518487` and a fresh clone of the repo | Red-first order; build and run real binaries | no: the code is the handed head |
| `docs/work/259/red-1.log` at `8518487` | The spec's link resolves | no |
| Tags, rules and branch protection of the repo | Whether a tag named `main` exists: no tags. The protection read returned 404 for this account | only for F1's grade |

## Raise the bar (not blocking)

- On a push that rewinds `main`, the report says "no Go change", because the check compares from the merge base. Comparing the two tips directly would report it.
- When git refuses to read the clone (another owner, for example), `build-commit.sh` says "is not a git work tree". Printing git's own message would save a search.
- The commit is read before the build starts, so an edit made during the build is stamped clean. Reading it again afterwards would close that.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit: to check once it is committed; `test-macos` needs a re-run first

## Changelog

| Date | Change |
|---|---|
| 2026-12-26 | Review attempt 1 of PR #264 against #263. |
