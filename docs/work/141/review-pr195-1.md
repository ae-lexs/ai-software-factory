---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#141
created: 2026-12-12
findings:
  - {id: F1, severity: important, kind: test-gap, status: open}
  - {id: F2, severity: important, kind: other, status: open}
  - {id: F3, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F4, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 141: review against the ticket

**Spec source:** issue #141 (body, the [spec gate](https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7607214210), its [approval](https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7607309394), and the [leaf-only requirement](https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7642523882)); the approved spec, template v0.1. **Diff:** PR #195, `main...7dbc8d417b839549c501e57f4e9441b64a53bcb1` (base `4516959`, PR 1, #194).
**Reviewer:** fresh-context reviewer agent, 2026-12-12, full context (the issue and its comments, the approved spec, the PR body, the diff, and the repo at the head). **Attempt:** 1

Scope judged: PR 2 of #141's split. `factory queue --phase N OWNER/REPO` (spec D1, D2), the leaf-only rule and `factory queue --leaf`, the factory-run skill's step-1 leaf check, the STATE column of `tracker-gh.sh queue-fields`, and pin 0.12.0. The continuation check (D4, D5), rules 6-7, the run loop, the run report and the other documents are later PRs and are not flagged here. Threat class: `mistakes`.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Yes: all seven |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Yes: A1 and A2 answered by Alexis (2026-12-10); D1-D15 decided with evidence; the label was removed at the gate |
| Definition of done: each item tagged and naming an artifact; Documents row present | Yes: items 1-6 tagged pre-merge or test env, each with an artifact; row D present |

**Grade:** usable as is. The leaf-only requirement was added to the issue after the gate (2026-12-11); it is read from the issue body and comment, not from the spec.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Queue package (new) | `internal/queue/queue.go`, `internal/queue/cmd.go`, `internal/queue/queue_test.go`, `internal/queue/cmd_test.go` | yes (DoD 1 names `internal/queue/`) |
| CLI and wrapper | `cmd/factory/main.go`, `scripts/queue.sh` | yes |
| Tracker adapter (STATE column) | `scripts/tracker-gh.sh`, `scripts/tests/tracker-gh-queue.test.sh`, `adapters/tracker.md`, `adapters/github-issues.md` | yes (DoD 3) |
| Skill | `skills/factory-run/SKILL.md` | yes (DoD D; the leaf-only requirement) |
| Pin | `factory.yaml` | yes (Go change) |

12 files, +1033 / -18. Nothing outside the scope note.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `3f662dc` | Re-run here: `go test ./internal/queue/` fails `TestParseFields`, `TestReadManifests`, `TestReadManifestsUnreadable`, `TestBuild`, `TestLeaf` against the stub, as the PR body says; `tracker-gh-queue.test.sh` 61/61 (unchanged suite) | yes (before `f829c4b`) |
| `64f4fc8` | Re-run here: the queue package does not build (no `Fields.Open`); `tracker-gh-queue.test.sh` 60 passed, 4 failed (the TSV row without STATE, the MERGED refusal and its message, the no-state refusal), as the PR body says | yes (before `7dbc8d4`) |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| Queue: Phase = N, stage execute or review, no owner, every blocker CLOSED (D1, D2) | `internal/queue/queue.go` (`Build`, `blocked`) | holds |
| Order by `Order`, then number, unset last | `queue.go` (`Build`, the `sort.SliceStable`); `TestBuild` queue `[31 30 33 42 32]` | holds |
| A blocker that can't be read keeps the item out (D2) | `queue.go` (`blocked`): not `OWNER/REPO#N`, a read error, a state other than OPEN/CLOSED; `TestBuild` #43, #44, #54 | holds |
| A manifest that can't be read keeps the item out (K1) | `queue.go` (`ReadManifests`, `readOne`): not a regular file, id or repo not the folder's, no stage, owner or `blocked_by` of the wrong shape; duplicate keys refused by `internal/yamlio` (`Mapping`) | holds |
| Items at other stages listed as not run (D1) | `queue.go` (`Build`, `NotRun`); `TestBuild` #45 | holds |
| A closed issue is never queued (#141 body, "Stage ≠ done") | `queue.go` (`Build`, `case !f.Open`); `scripts/tracker-gh.sh` (jq: state must be OPEN or CLOSED); `TestBuild` #66-#69; shell rows 48-49 | holds |
| `queue-fields`: parsing only through `--jq`, malformed output exit 2, nothing printed (A2 a) | `scripts/tracker-gh.sh` (`Q_QUEUE`, the jq filter); `tracker-gh-queue.test.sh` 64/64 | holds |
| The queue never selects a parent: "an issue with sub-issues, or listed as a parent in the MVP requirements" ([requirement](https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7642523882)) | `queue.go` (`Build`): `SubIssues > 0` only | half holds (F2) |
| Test: a parent with Phase 2 and an Order in range is skipped | `TestBuild` #16 (execute) holds; `TestBuildNeverQueuesAParent` is vacuous | partly (F1) |
| `/factory-run` on a parent refuses, naming its children | `queue.go` (`Leaf`), `cmd.go` (`Run --leaf`), `skills/factory-run/SKILL.md` step 1; `TestLeaf`, `TestRunRefusals` | holds |
| A sub-issue read that fails refuses, so a parent never reads as a leaf | `queue.go` (`Leaf`); `cmd.go` (`Exec.SubIssues` refuses a line that isn't `OWNER/REPO#N`) | holds |
| Exit codes 0/2/3/4; 4 when `tracker-gh.sh` exits 4 | `cmd.go` (`Exec.run`, `codeOf`); `TestRunRefusals` (through the stub) | holds; the real mapping untested (F4) |
| Pin 0.11.0 → 0.12.0 | `factory.yaml` | holds |
| PR-body test counts: "17 manifests and 17 board rows", "18 refusals" | `internal/queue/queue_test.go` | does not hold (F3) |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The queue part of `factory run` (`internal/queue/`), unit tests green | `go test ./internal/queue/ ./cmd/factory/` ok at `7dbc8d4` (run here, the Makefile's `GO_IMAGE`); CI 6/6 on the head | yes for this PR's part; loop, claim, decision function, stop-the-line and report are later PRs |
| 3 | `queue-fields` with STATE, parsing through jq, exit 2 on malformed | `scripts/tracker-gh.sh`; `scripts/tests/tracker-gh-queue.test.sh` 64/64 | yes |
| 5 | Fail-closed rows for every new refusal (Go table, since #101's `fail-closed.tsv` has not landed) | `TestParseFieldsRefuses` (21 rows), `TestReadManifestsUnreadable`, `TestRunRefusals` (15) | yes |
| Leaf | The leaf-only requirement | see F1, F2 | partly |
| D | Documents: `skills/factory-run/SKILL.md`, `adapters/tracker.md`, `adapters/github-issues.md`, `scripts/tracker-gh.sh` header, `factory queue --help`, `cmd/factory` usage | each matches the code (checked line by line against `Build`, `ParseFields`, the jq filter) | yes for this PR's documents; the rest of row D is a later PR |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | claims link a commit, file, issue or CI run, or carry `(no link: reason)` (gate log, live run); the stale counts are F3, a wrong claim, not an unlinked one |
| L3 Reading outside the handed set | n/a | no handed set for this review; see Read scope |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | test-gap | `TestBuildNeverQueuesAParent`, "the test the requirement names", no longer tests the parent rule. Its `Fields` has no `Open: true`, so since `7dbc8d4` the parent reads as a closed issue and is skipped as stale before the parent check runs. With the parent case deleted from `Build`, the test still passes. No other test has a parent at stage `review` (`TestBuild` has #16 at execute and #82 at context), so the mutation `case f.SubIssues > 0 && m.Stage != "review":` passes the whole suite. The PR body says the test covers "execute and review". | `internal/queue/queue_test.go` (`TestBuildNeverQueuesAParent`); mutations run here with the Makefile's `GO_IMAGE`: parent case removed, `TestBuildNeverQueuesAParent` PASS; review-only exemption, `go test ./internal/queue/` ok | open. Fix: set `Open: true` in that test (and add an owned and an unowned variant), so it fails when the parent case is removed |
| F2 | important | other | The requirement defines a parent as "an issue with sub-issues, or listed as a parent in the MVP requirements". The code reads only the sub-issue count (`queue-fields` SUB_ISSUES, `tracker-gh.sh sub-issues`), so an issue that is listed as a parent but has no linked sub-issues would be queued and claimed by an unattended run. The PR body restates the rule as sub-issues only and says "Recorded exceptions: none", so the narrowing is neither implemented nor recorded. On today's board every parent the live run names (#16, #79, #82, #145, #158, #176) has sub-issues, so no real instance is known. | [requirement](https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7642523882); #141 body, Done; `internal/queue/queue.go` (`Build`, `Leaf`); PR #195 body, "Recorded exceptions" | open. Fix: either record on #141 that a linked sub-issue is the one definition of a parent (and that listing a parent means linking its children), or read the other source too |
| F3 | nice-to-have | docs-code-mismatch | The PR body's Verification counts are stale from before `7dbc8d4`: `TestBuild` has 19 manifests and 21 board rows, not 17 and 17 (it asserts 16 phase-2 items), and `TestParseFieldsRefuses` has 21 refusals, not 18. | `internal/queue/queue_test.go` (`TestBuild`, `TestParseFieldsRefuses`); PR #195 body, Verification | open |
| F4 | nice-to-have | test-gap | Two test seams read differently from the real input. (a) `node()` in the shell suite prints `"state"` twice in one object (`"state":"OPEN"`, then `"state":"%s"`); the CLOSED and MERGED rows pass only because jq keeps the last key. (b) `Exec`, the real tracker, has no test: the exit-4 to `Deferred` mapping, `IssueState`'s newline trim and `SubIssues`' line check are reached only through the stub. Each mutation tried there still fails closed (a refusal, never a queued item). | `scripts/tests/tracker-gh-queue.test.sh` (`node`); `internal/queue/cmd.go` (`Exec`) | open |

Safety (stages/review.md, threat class `mistakes`): none of the four is a safety finding. F1 and F4 are test gaps on code that is correct at this head. F2 could let a parent be claimed, which is a quality and cost gap; it loses no data, leaks nothing, changes no repo destructively and gets around no listed guard.

Mutations that were caught (each fails `go test ./internal/queue/`): the closed-issue case removed; the owner case disabled; the repo check removed; the regular-file check removed; the parent case for an issue with no manifest removed.

Real-input risk (an item that should be kept out getting queued): checked for closed, parent, owned, blocked, unreadable-blocker and unreadable-manifest items, including duplicate frontmatter keys (refused by `internal/yamlio`), null and non-scalar `blocked_by` items (refused by `refRE`), a blocker state other than OPEN or CLOSED, and a symlinked work folder (ignored). Apart from F2, none gets queued.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Issue #141, body and comments | the ticket, the requirement, the S5 notes | yes (F2, the scope) |
| The approved spec (D1, D2, test plan, DoD) | step zero, claims | yes |
| PR #195 body | the claims | yes (F1, F3) |
| The repo at `7dbc8d4`, `3f662dc`, `64f4fc8` | diff, tests, red runs, mutations | yes |
| `stages/review.md`, `standards/review-lenses.md`, `standards/hooks-and-checks.md`, `templates/review.md` | the rules | yes |
| The maintainer's requirements list, read only to see whether today's listed parents have sub-issues | F2's "no real instance" | yes (F2's severity only) |

## Raise the bar (not blocking)

- `factory queue --help`'s `skipped` line lists "a parent, held by a session, blocked, unreadable" but not the stale closed issue, which the help states two lines below.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code (this PR's part)
- [ ] Head still green after this commit: <check run link>

## Changelog

| Date | Change |
|---|---|
| 2026-12-12 | Review attempt 1 of PR #195 against #141. |
