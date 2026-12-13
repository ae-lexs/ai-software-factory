---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#141
created: 2026-12-12
findings:
  - {id: F1, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F2, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 141: review against the ticket

**Spec source:** issue #141 (body, the [spec gate](https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7607214210), its [approval](https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7607309394), the [leaf-only requirement](https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7642523882), and the [recorded exception](https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7664480743)); the approved spec, template v0.1. **Diff:** PR #195, `main...e202dab0abbf0b1a86d836d607f39138b0262ccf` (base `4516959`, PR 1, #194).
**Reviewer:** fresh-context reviewer agent, 2026-12-12, full context (the issue and its comments, the approved spec, the PR body, the diff, review 1 on the branch, and the repo at the head). **Attempt:** 2

Scope judged: PR 2 of #141's split. `factory queue --phase N OWNER/REPO` (spec D1, D2), the leaf-only rule and `factory queue --leaf`, the factory-run skill's step-1 leaf check, the STATE column of `tracker-gh.sh queue-fields`, and pin 0.12.0. The continuation check (D4, D5), rules 6-7, the run loop, the run report and the other documents are later PRs and are not flagged here. Threat class: `mistakes`.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Yes: all seven |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Yes: A1 and A2 answered by Alexis (2026-12-10); D1-D15 decided with evidence; the label was removed at the gate |
| Definition of done: each item tagged and naming an artifact; Documents row present | Yes: items 1-6 tagged pre-merge or test env, each with an artifact; row D present |

**Grade:** usable as is. The leaf-only requirement was added to the issue after the gate (2026-12-11) and is read from the issue body and comment; its parent definition is narrowed by the recorded exception (see "Review 1's findings", F2).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Queue package (new) | `internal/queue/queue.go`, `internal/queue/cmd.go`, `internal/queue/queue_test.go`, `internal/queue/cmd_test.go`, `internal/queue/exec_test.go` | yes (DoD 1 names `internal/queue/`) |
| CLI and wrapper | `cmd/factory/main.go`, `scripts/queue.sh` | yes |
| Tracker adapter (STATE column) | `scripts/tracker-gh.sh`, `scripts/tests/tracker-gh-queue.test.sh`, `adapters/tracker.md`, `adapters/github-issues.md` | yes (DoD 3) |
| Skill | `skills/factory-run/SKILL.md` | yes (DoD D; the leaf-only requirement) |
| Pin | `factory.yaml` | yes (Go change) |
| Review records | `docs/work/141/review.md` (review 1), `docs/work/141/review-pr194-1.md` (renamed from `review-1.md`), `docs/work/141/review-pr194-2.md` (the same blob, `673b64f`, as `main`'s `review.md`) | yes (the review artifacts; PR 1's two reviews are kept unchanged under new names) |

16 files, +1295 / -80. Since review 1 (`7dbc8d4`), only tests and review records changed: `git diff 7dbc8d4 e202dab` touches no non-test Go, shell or document file.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `3f662dc` | Checked in review 1: `go test ./internal/queue/` fails `TestParseFields`, `TestReadManifests`, `TestReadManifestsUnreadable`, `TestBuild`, `TestLeaf` against the stub, as the PR body says | yes (before `f829c4b`) |
| `64f4fc8` | Checked in review 1: the package does not build (no `Fields.Open`); `tracker-gh-queue.test.sh` 60 passed, 4 failed (the STATE rows) | yes (before `7dbc8d4`) |
| Attempt 2 (`e202dab`, tests only) | Review 1's two mutants (the parent case deleted; `case f.SubIssues > 0 && m.Stage != "review":`) passed the attempt-1 suite (review 1, F1). Re-run here at `e202dab` with the Makefile's `GO_IMAGE`: both now fail `go test ./internal/queue/` | yes (the code under test is unchanged since `7dbc8d4`, so the new tests are red against the mutants and green on the code) |

## Review 1's findings on this head

| Review 1 | Status at `e202dab` | Evidence |
|---|---|---|
| F1 (important, test-gap): `TestBuildNeverQueuesAParent` vacuous | **fixed** | The parent is `Open: true`, at `execute` and at `review`, and the test asserts it is skipped *as a parent* (`internal/queue/queue_test.go`, `TestBuildNeverQueuesAParent`). Both mutants are killed (run here). Review 1's optional owned and unowned variants were not added; the owner case runs after the parent case, so they would add little |
| F2 (important, other): the parent definition narrowed without a record | **answered, adequately recorded** | See below |
| F3 (nice-to-have, docs-code-mismatch): stale counts | **mostly fixed** | `TestBuild` 19 manifests and 21 board rows, 21 refusals in `TestParseFieldsRefuses`, 7 unreadable shapes: all match. A new count is off by one (this review's F1) |
| F4 (nice-to-have, test-gap): (a) the shell fixture's duplicate `state` key; (b) `Exec` untested | **fixed**, with a residue | (a) `node()` in `scripts/tests/tracker-gh-queue.test.sh` prints one `state` key, and the hand-written rows 7-10 and 36 carry `"state":"OPEN"`. (b) `TestExec` (`internal/queue/exec_test.go`) covers exit 4 to `ErrDeferred`, exit 2 refused, the newline trim, sub-issue lines and their refusal, and a missing script. The fixture ignores its arguments, so argument order is still untested (this review's F2) |

**F2 judged.** The requirement defines a parent as "an issue with sub-issues, or listed as a parent in the MVP requirements". The PR body's "Recorded exceptions" now states the narrowing (sub-issues on GitHub only), why (the second source is a private document the public code can't read), and that no case falls in the gap today; the [comment on #141](https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7664480743) says the same, gives the working rule (link a parent's children as sub-issues), names an alternative (a `parents:` list in `factory.yaml`) and leaves it to Alexis to overrule. I re-checked its facts: the five parents named in the requirements list are #16, #79, #82, #145 and #158, and GitHub reports 3, 3, 5, 3 and 2 sub-issues for them (read-only GraphQL, 2026-12-12), as the comment says; #176 (2) is the sixth parent of the live run. The repo's own documents define a parent the same way (`skills/factory-run/SKILL.md` step 1: "a parent (an issue with sub-issues)"; `factory queue --help`). The record is adequate: the gap is named where the decider reads it, it has no known instance, and an issue linked as a parent is kept out, so the residual risk is an unlinked parent in future. The working rule lives only on the issue comment (see Raise the bar). Both the PR body and the comment pass `scripts/public-artifact-check.sh`.

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| Queue: Phase = N, stage execute or review, no owner, every blocker CLOSED (D1, D2) | `internal/queue/queue.go` (`Build`, `blocked`) | holds |
| Order by `Order`, then number, unset last | `queue.go` (`Build`, `sort.SliceStable`); `TestBuild` queue `[31 30 33 42 32]`; mutants for unset-first, descending order and descending ties each killed | holds |
| A blocker that can't be read keeps the item out (D2) | `queue.go` (`blocked`); `TestBuild` #43, #44, #54 | holds (one unasserted reason, F2) |
| A manifest that can't be read keeps the item out (K1) | `queue.go` (`ReadManifests`, `readOne`); `TestReadManifestsUnreadable` | holds |
| A closed issue is never queued; a stale manifest is listed | `queue.go` (`Build`, `case !f.Open`); `scripts/tracker-gh.sh` (jq: STATE must be OPEN or CLOSED); `TestBuild` #66-#69; shell rows 48-49 | holds |
| The queue never selects a parent; a parent with Phase 2 and an Order in range is skipped | `queue.go` (`Build`, both loops); `TestBuild` #16, #82, #69; `TestBuildNeverQueuesAParent` at execute and review | holds (parent = linked sub-issues, as recorded) |
| `/factory-run` on a parent refuses, naming its children; a failed read refuses | `queue.go` (`Leaf`), `cmd.go` (`Run --leaf`, `Exec.SubIssues`), `skills/factory-run/SKILL.md` step 1; `TestLeaf`, `TestRunRefusals`, `TestExec` | holds |
| `queue-fields`: parsing only through `--jq`, malformed output exit 2, nothing printed (A2 a) | `scripts/tracker-gh.sh` (`Q_QUEUE`, the jq filter); `tracker-gh-queue.test.sh` 64/64, run here | holds |
| Exit codes 0/2/3/4; 4 when `tracker-gh.sh` exits 4 | `cmd.go` (`Exec.run`, `codeOf`); `TestRunRefusals`; `TestExec` "exit 4 is Deferred" | holds |
| Attempt 2: "both of review 1's mutants … now fail" | re-run here | holds |
| Verification: "`TestRunPhase`, and 16 CLI refusals" | `internal/queue/cmd_test.go` (`TestRunRefusals`): 14 table rows plus "work root missing" = 15; "a leaf" is not a refusal | does not hold (F1) |
| Pin 0.11.0 → 0.12.0 | `factory.yaml` | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The queue part of `factory run` (`internal/queue/`), unit tests green | `go test -buildvcs=false ./internal/queue/ ./cmd/factory/` ok at `e202dab` (run here, the Makefile's `GO_IMAGE`); CI 6/6 on the head | yes for this PR's part; the loop, claim, decision function, stop-the-line and report are later PRs |
| 3 | `queue-fields` with STATE, parsing through jq, exit 2 on malformed | `scripts/tracker-gh.sh`; `scripts/tests/tracker-gh-queue.test.sh` 64/64 (run here) | yes |
| 5 | Fail-closed rows for every new refusal (Go table, since #101's `fail-closed.tsv` has not landed) | `TestParseFieldsRefuses` (21), `TestReadManifestsUnreadable` (7), `TestRunRefusals` (15), `TestExec` | yes |
| Leaf | The leaf-only requirement | `Build`, `Leaf`, the skill's step 1; the parent definition as recorded | yes |
| D | Documents: `skills/factory-run/SKILL.md`, `adapters/tracker.md`, `adapters/github-issues.md`, `scripts/tracker-gh.sh` header, `factory queue --help`, `cmd/factory` usage | unchanged since review 1, which checked each against the code; re-read here against `Build`, `ParseFields` and the jq filter | yes for this PR's documents; the rest of row D is a later PR |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | claims link a commit, file, issue comment or CI run, or carry `(no link: reason)` (the mutant runs, the gate log, the live run); the wrong count is F1, a wrong claim, not an unlinked one |
| L3 Reading outside the handed set | n/a | no handed set for this review; see Read scope |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | docs-code-mismatch | The PR body's Verification says "`TestRunPhase`, and 16 CLI refusals". `TestRunRefusals` holds 15: 14 table rows and the "work root missing" subtest; the "a leaf" subtest is a success case. Every other count in the body matches. | `internal/queue/cmd_test.go` (`TestRunRefusals`); PR #195 body, Verification | open. Fix: 15 (the PR body only; no commit needed) |
| F2 | nice-to-have | test-gap | Two seams where a mutation survives the whole suite, each failing closed on real input. (a) `TestExec`'s `fakeClone` script ignores its arguments, so swapping the arguments of `Exec.IssueState` (`issue-state N OWNER/REPO`) or of `Exec.SubIssues` passes; the real `tracker-gh.sh` would refuse the swapped words (exit 2), so every blocker reads as unreadable and every `--leaf` refuses: nothing extra is queued. (b) In `blocked`, deleting the `refRE` check passes, because the stub tracker returns an error for any unknown ref and `TestBuild` #44 asserts only "can't be read"; on real input the ref goes to `tracker-gh.sh`, whose argument checks refuse it. | Mutants run here with the Makefile's `GO_IMAGE` against `go test ./internal/queue/`; `internal/queue/exec_test.go` (`fakeClone`), `internal/queue/cmd.go` (`Exec`), `internal/queue/queue.go` (`blocked`), `internal/queue/queue_test.go` (`stubTracker`, `TestBuild`) | open. Fix: have the fixture script print its arguments to a file and assert them; assert #44's reason says "not OWNER/REPO#N" |

No critical or important findings.

Safety (stages/review.md, threat class `mistakes`): neither finding is a safety finding. F1 is a wrong number in the PR body. F2's mutants are untested branches whose failure on real input is a refusal (an item kept out, or a `--leaf` refused), never a queued item; neither can lose data, leak a secret, change a repo destructively or get around a guard.

Mutations that were caught here (each fails `go test ./internal/queue/` at `e202dab`): the parent case removed; the parent case exempting `review`; the parent case of the board-only loop removed; the closed-issue case removed; the board-only loop listing closed issues; the unreadable-manifest case removed; the owner case removed; an OPEN blocker read as unreadable; a blocker state other than OPEN or CLOSED accepted; `blocked_by` items dropped; the id, repo and regular-file checks removed; a non-scalar owner and a non-list `blocked_by` accepted; `Open` always true; NaN and Inf orders, duplicate numbers and a backslash in Phase accepted; the leaf check passing an issue with one child; the sub-issue line check removed; exit 4 not mapped to Deferred; unset Order first; descending Order; descending ties. Two more survived without being findings: an empty `stage` accepted (it lands in "not run", never the queue) and the final-newline check removed (the next slice still drops the last byte, so the cut line is refused by another check).

Real-input risk (an item that should be kept out getting queued): checked for closed, parent (at execute, review and other stages; with and without a manifest), owned, blocked, unreadable-blocker and unreadable-manifest items, a closed parent, a blocker in a short form (real manifests use `OWNER/REPO#N`, the shape `refRE` requires), and a manifest whose issue is not on the board (left out). None gets queued.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Issue #141, body and comments | the ticket, the requirement, the recorded exception | yes (F2 of review 1 judged, the scope) |
| The approved spec (D1, D2, test plan, DoD) | step zero, claims | yes |
| PR #195 body | the claims | yes (F1) |
| Review 1 (`docs/work/141/review.md` at `e202dab`) | each of its findings re-checked | yes |
| The repo at `e202dab`, `7dbc8d4` | diff, tests, mutations | yes |
| `stages/review.md`, `stages/execute.md`, `standards/review-lenses.md`, `standards/hooks-and-checks.md`, `templates/review.md`, `schemas/review.schema.yaml` | the rules | yes |
| The maintainer's requirements list and work-item manifests, read only for its listed parents and the `blocked_by` shape in use | the exception's facts; the short-form blocker check | yes (the F2 judgment and the real-input check only) |
| GitHub GraphQL (read only): `subIssuesSummary` of #16, #79, #82, #145, #158, #176 | the exception's counts | yes |

## Raise the bar (not blocking)

- The working rule of the exception ("link a parent's children as sub-issues on GitHub") is only on #141's comment. A line where parents are filed (the factory-new skill or the issue template) would keep the one definition visible to whoever files the next parent.
- `factory queue --help`'s `skipped` line still lists "a parent, held by a session, blocked, unreadable" but not the stale closed issue, which the help states two lines below (carried from review 1).

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code (this PR's part)
- [ ] Head still green after this commit: <check run link>

## Changelog

| Date | Change |
|---|---|
| 2026-12-12 | Review attempt 2 of PR #195 against #141. |
