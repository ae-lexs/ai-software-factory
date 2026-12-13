---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#141
created: 2026-12-13
findings:
  - {id: F1, severity: important, kind: other, status: open}
  - {id: F2, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F3, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F4, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F5, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F6, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F7, severity: nice-to-have, kind: other, status: open}
  - {id: F8, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 141: review against the ticket (PR #196, PR 3 of 4)

**Spec source:** the approved spec of #141 (`spec.md` in the handed set; D1-D15, gate https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7607309394), plus the orchestrator decisions of 2026-12-13 (`orchestrator-decisions.md`, decision 2: the per-planned-PR attempt cap and its two tests). **Diff:** PR #196, `origin/main (d8eb494)...4a9e88399b4f1f8f833baa9ee6e75d415ed4064e`.
**Reviewer:** fresh-context reviewer agent, 2026-12-13. It was given the handed set: the spec, the orchestrator decisions, the PR body, the diff, the commits, review 1, the gate log, the CI results, attempt 2's red log, and a read-only worktree at the head. **Attempt:** 2

**Scope.** This PR covers D4 (the continuation record in `factory session-check --attempt`), D5 (`continuation.Decide`), D12 (rules 6 and 7 in `stages/execute.md`), the `Continues` template field, and the per-PR attempt guard (orchestrator decision 2) in its three counters. Out of scope here: the `factory run` loop, the run report, `stages/review.md`, the skill, DESIGN and ADOPTING. Those are PR 4's.

**Threat class:** `mistakes`.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Present |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | A1 (a) and A2 (a) were answered by Alexis. D1-D15 are decided with evidence. The per-PR cap comes from the orchestrator decision of 2026-12-13, which was handed separately |
| Definition of done: each item tagged and naming an artifact; Documents row present | Yes: rows 1-6 and D |

**Grade:** usable as is. Three notes:
- The test-plan row "same session, no `Continues` → refused" predates #188. The PR body records that as a contract difference, and A1 (a) supports that reading.
- D4 bounds the record "between their `Stage entered` times", and it also needs "a reopen to execute after it" inside that window. Prompt *n+1*'s `Stage entered` is the reopen's own entry time, and `manifest.sh` writes the reopen's log row with a second clock read (F1). The spec's wording carries that edge, and the code follows the wording.
- Solution step 4 has D5 choose after an execute-stage `next=retry`, while D4 can only prove a continuation after a review (F2).

## Diff stat

`git diff --stat d8eb494...4a9e883`: 23 files, +1595 / -131. Of these, 4 are review files under `docs/work/141/`: review 1 of this PR as `review.md`, and PR 2's reviews kept as `review-pr195-*`.

| Area | Files | Inside the predicted set? |
|---|---|---|
| Continuation (D4, D5) | `internal/continuation/*`, `internal/sessioncheck/sessioncheck.go`, `internal/sessioncheck/continuation_test.go` | yes (DoD 2) |
| Per-PR cap | `internal/clock/{clock,split,split_test}.go`, `internal/manifest/{attempt,attempt_test,manifest}.go`, `internal/runattempt/*`, `internal/iteration/*`, `scripts/manifest.sh`, `scripts/tests/manifest-rules.test.sh` | yes (orchestrator decision 2) |
| Rules and templates | `stages/execute.md`, `templates/compiled-prompt.md`, `templates/manifest.md` | yes (DoD 4, D) |
| Pin | `factory.yaml` 0.12.0 → 0.13.0 (`factory.yaml:164`) | yes (#167) |
| Review records | `docs/work/141/review.md`, `review-pr195-1.md` (rename), `review-pr195-2.md` | yes (the stage's own output) |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `e8c6285` (attempt 1) | Checked in review 1. `git show --stat e8c6285`: the four test files only (+314) | yes, before `9b9ab71` |
| `f3b09bd` (attempt 2) | `checks/red-execute-2c.log`: `internal/clock` fails to build (`s.Attempts undefined`, F2); `TestFreshChildInsideRun` fails with the "no Continues field" refusal (F1); 2 shell rows fail at rc=1, the frontmatter override and plan (F3); `manifest-rules: 68 passed, 2 failed`. `git show --stat f3b09bd`: test files only. Its edit to `runattempt/clock_test.go` adds an end row to each fixture launch. That matches real launches and is needed under the open-at-marker rule; it does not weaken the test. The F4 test passes on attempt 1's code, as expected: the bound was already there and only its test was missing | yes, before `4a9e883` |

## Review 1's findings at this head

| Review 1 | Status at `4a9e883` | Evidence |
|---|---|---|
| F1 a fresh child refused | **fixed** | `sessioncheck.go:597-613`: with no `Continues`, a previous prompt from another session takes `checkPrevMode`. `TestFreshChildInsideRun` (`continuation_test.go:170-179`) has the child's own launch row |
| F2 counters disagree at a marker | **fixed** | `Split.Attempts` (`split.go:115-136`) adds the launch open at the marker. `TestSplitAttemptsOpenAtMarker` (`split_test.go:100-131`). Limit 3 (`stages/execute.md:36`) now states each counter's rule. Iteration's rule holds because a launch open at the marker writes its iteration after the marker. But see F3: the `run-attempt --help` text was not updated |
| F3 frontmatter lines read | **fixed** | `clock.Body` (`split.go:52-61`) is used by `ReadSplit` (`:67`), `Split.HasOverride` (`:145`) and `clock.HasOverride` (`clock.go:183`). `TestSplitReadsTheBodyOnly` (`split_test.go:80-96`) covers this. So do the shell rows `fmo` and `fmp` (`manifest-rules.test.sh`), now refused by the guard at exit 2 |
| F4 window lower bound untested | **fixed** | `TestProvenWindow` (`continuation/continuation_test.go:78-86`) has a full record that starts at 00:30, before `prevEntered` 01:00. It is refused with "trigger iv" and accepted once the window opens at 00:00. I reasoned through the mutant without running it (no Go toolchain here): drop `!r.When.Before(prevEntered)` (`continuation.go:152`) and the first call returns nil, so the test fails |
| F5 PR body links | **fixed** | The gate line carries `(no link: …)`. The CI runs are linked, and they match `checks/ci-4a9e883.txt`. The Tests bullet links each test file and states exactly what each counter tests. The exceptions list has two items |
| F6 hand-session contract difference | **fixed** | Rule 7 (a) (`stages/execute.md:40`) and the PR body's second recorded exception |
| F7 `CapFrom` file order vs time order | **open**, carried as F7 below | `iteration.go` `run` (`capFrom`, `i < sp.Marker`) and `Decide` (`i >= in.CapFrom` over `Before ++ ThisRun`) are unchanged |

## Claims checked against the diff

| Claim (PR body / spec) | Where it holds | Result |
|---|---|---|
| D5: fresh on (i) a non-empty `repeated`, or kind `other`; (ii) a row to spec since the attempt; (iii) `moved=no`; (iv) no execute launch by the executor in this run, or the last is another session's | `continuation.go:103-134`, `repeatTrigger` `:88-98`; `TestDecide` (one case per trigger) | holds as stated. But "continue" is returned with no review between the attempts (F2) |
| D4: a same-session attempt inside factory run passes only with `Continues` = previous prompt, which ran in this session, plus the full record in the window | `sessioncheck.go:611-643`; `continuation.Proven` `:149-219`; `TestContinuationRefused`, 14 rows, one per condition | holds. I found no same-session path that passes without the record. A session that was ever a coordinator child is caught by its own earlier launch row (`:605-610`), and one that never was a child is the hand case (A1 a). The accepted path can be refused at random on real `manifest.sh` output (F1) |
| "Inside factory run" = `Continues`, or this session has a `run (attempt)` execute row; every other same-session case refused; `Continues` on a first prompt refused | `sessioncheck.go:564-574, 605-622`; `TestContinuationEdges` | holds |
| Hand sessions keep #188 | `sessioncheck.go:611-612` → `checkPrevMode(prev, true)`; `TestHandContinuationUnchanged` | holds |
| Manifest guard: execute entries entered at or after the marker, plus the one open at it | `attempt.go:79-121` (`counts`); `TestAttempt`; shell `spo` | holds |
| run-attempt: launches after the marker plus one open then | `runattempt.go:1117-1124` → `Split.Attempts` | holds in code. The `--help` text and the PR body's Summary don't say so (F3) |
| iteration: failed iterations after the marker; `moved`/`repeated` see every row | `iteration.go` `run` (`capFrom`), `Decide` (`CapFrom`) | holds |
| Refusals: a marker beyond the plan, out of order, opened twice, unreadable, or with no plan; two plan lines | `split.go:68-96`; `TestReadSplit`; shell `spb-*`, `sp5` | holds |
| Per-PR override line; an item-level line doesn't count in a split item | `split.go:140-146`; `TestSplitScopeAndOverride`; shell `sp3o`, `sp3n`; run-attempt cases 3-4 | holds |
| Orchestrator test 1: PR 3 attempt 1 passes after PR 1 and PR 2 each used 2 | shell `sp3`; `TestSplitRetryBudget` case 1; `TestSplitCapPerPlannedPR` case 1 | holds |
| Orchestrator test 2: a 5th, unplanned PR is refused | shell `sp5` (exit 2, nothing written, no tracker call, "beyond the plan"); run-attempt case 2; iteration case 2 | holds |
| `manifest.sh` guard fails closed on a missing binary, a pin refusal or any non-zero exit | `scripts/manifest.sh:387-398`: `out=$(…) \|\| rc=$?`, then exit 2 for any rc ≠ 0 | holds (the 127 message is untested, F8) |
| Rule 7 split into (a) and (b) with (i)-(iv); rule 6 gains the continuation case | `stages/execute.md:39-41` | holds, but "(rule 6, which checks the same triggers …)" claims more than Proven checks (F4) |
| Template v0.11 `Continues` | `templates/compiled-prompt.md`, comment and field line | holds. A placeholder or `none` reads as empty (`Field`/`backticked`; `sessioncheck.go:564-567`) |
| Pin 0.13.0 | `factory.yaml:164` | holds |
| Gate PASS on `4a9e883`; CI 6/6 green | `checks/gate-4a9e883….log`, last line `gate-check: PASS 4a9e883…`, `manifest-rules: 70 passed, 0 failed`; `checks/ci-4a9e883.txt` (six SUCCESS rows, the run ids match the PR body's links) | holds |
| "Recorded exceptions: two contract differences" | PR body | holds for the two listed. Two more stricter readings are not listed (F6) |

## Definition of done (pre-merge items in this PR)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 2 | The continuation case in the Go session check, with a refusal test for each other case | `sessioncheck.go` `continuation`; `TestContinuationRefused` (14 rows), `TestContinuationEdges`, `TestFreshChildInsideRun`, `TestHandContinuationUnchanged` | yes for the refusals. The accepted case's fixture puts the reopen row at exactly the new entry's time, so real writer output is not covered (F1) |
| 4 | Rule 7 rewritten, rule 6 extended | `stages/execute.md:39-41` | yes, with the overstatement in F4 |
| 5 | Fail-closed rows for every new refusal | Go tables (`split_test.go`, `attempt_test.go`, both `continuation_test.go`), the shell suite. There is no `scripts/tests/fail-closed.tsv` at the head | yes. The missing-binary message branch is untested (F8), but its exit code is the same as every other refusal's |
| D | Documents (this PR's share): `stages/execute.md`, `templates/compiled-prompt.md`, `templates/manifest.md`, the four `--help` texts | in the diff | partly: `factory run-attempt --help` contradicts the code (F3). `stages/review.md`, `skills/factory-run/SKILL.md`, DESIGN §5.4-5.5 and ADOPTING §9 are PR 4's under the recorded split plan |

**Public-artifact check:** `deny.txt` is not in the handed set. `scripts/public-artifact-check.sh pr-body.md`, run with an empty deny file of my own (`out/empty-deny.txt`, built-in patterns only), printed `clean (1 input(s), 8 patterns)`. The private-name patterns were not checked. A manual grep of `pr-body.md` for wiki-link brackets, `/Users`, `/private`, `/tmp`, `/var/folders` and vault names found nothing.

**ADR amendment check:** `scripts/adr-amendment-check.sh d8eb494 4a9e883` printed `no ADR changed`, exit 0.

**Go tests:** there is no `go` binary on PATH, so nothing was run. Mutation checks are reasoned from the code. The package results come from the gate log: `internal/{clock,continuation,iteration,manifest,runattempt,sessioncheck}` all `ok`.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | every checkable claim in `pr-body.md` links a file at the head SHA, a commit, a CI run or an issue comment, or carries `(no link: …)` (the gate). F3 and F6 are claims that are incomplete, not unlinked |
| L3 Reading outside the handed set | no | only the handed set, `head/` included. I ran read-only `git show`/`git log`/`git diff` in `head/` against commits it already holds. See Read scope |
| K1 Fail closed on unexpected input | no | `Body` on an unclosed frontmatter returns no body (`split.go:57-60`). Unreadable rows, entries and markers are errors (`attempt.go:88-91`, `continuation.go:64-66`, `split.go:86-89`) |
| K3 A failed step stops what follows | no | `attempt_guard` checks the binary's status explicitly. The shell suite runs under `set -uo pipefail` (orchestrator decision 3) |
| K4 Check after the thing exists | yes | F1: D4's window ends at the entry time, but the reopen row it needs is written after it, by a second clock read in `manifest.sh` |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important. Not safety: it refuses and never lets an attempt through. It is reachable only once PR 4's loop runs, and then it costs one attempt and may park the item | other | **A real continuation can be refused at random because the reopen row's time falls after the window.** `manifest.sh reopen` reads the clock once for the new entry (`ts="$(now)"`, `scripts/manifest.sh:491` → `close_entry … "${ts}"`, `entered: ts`). It then rewrites the file twice (`close_entry`, `set_key`). Only after that does `append_log` read the clock again for the row (`:244`). When a second boundary falls in that gap, the `review ⟲ execute` row is one second later than the entry's `entered`. Prompt *n+1*'s `Stage entered` must equal that `entered` (`sessioncheck.go`, the own-prompt check), so `ownEntered` < the reopen row's time. `Proven` keeps only rows `!r.When.After(ownEntered)` (`continuation.go:152`) and then finds "no reopen to execute after the review" (`:194-201`). `TestProvenWindow` even asserts that a reopen after the entry time is refused (`continuation/continuation_test.go:95-97`). Every accepted-case fixture puts the reopen at exactly the entry time (`sessioncheck/continuation_test.go:61`, `continuation/continuation_test.go:34`), which is the one timing the real writer doesn't guarantee. I did not measure how often it happens: `manifest.sh`'s `commit_write` runs `artifact-check.sh`, which needs Docker. **Fix, either way:** (a) pass `ts` to `append_log` in `reopen` (and `advance`), so the row and the entry share one time; or (b) end the window at the current attempt's own `run (attempt)` start row, the first one after `ownEntered`, rather than at `ownEntered`. Then add a test with the reopen row 1 s after the entry, which must be accepted | `scripts/manifest.sh:244, 491-494`; `internal/continuation/continuation.go:149-155, 194-201`; tests cited | open |
| F2 | important. Not safety: `session-check` refuses the continuation, so it costs one attempt | docs-code-mismatch | **`Decide` returns "continue" when no review ran after the executor's attempt, a case `Proven` always refuses.** Spec solution step 4 has D5 choose on an execute-stage `next=retry` (the gate failed after the child, with no review in between). There, the last iteration row after the executor's launch is the execute iteration: `repeated=[]`, and `moved=yes` as the first of its stage in the run. So `Decide` (`continuation.go:118-133`) returns continue with the reason "a review in another session failed", which it never checks. The continued child's prompt *n+1* then has the same `Stage entered` as prompt *n* (no reopen, same entry). `Proven`'s window is that one second, so it refuses with "trigger iv". Rule 7 (b) (`stages/execute.md:41`) puts continuation "after a review FAIL", and D4 always needs a review in another session in between. `Decide` checks neither. `TestDecide` has no case without a review. **Fix:** in `Decide`, need the same review record `Proven` does: after `last`, a review launch from another session that ended `exit:0`, else fresh with its own reason. Add that case to `TestDecide` | `internal/continuation/continuation.go:103-134`; spec "Proposed solution" step 4; `stages/execute.md:41` | open |
| F3 | important (`stages/review.md` Outputs: a document that contradicts the code). Not safety: the code is stricter than the text | docs-code-mismatch | **The run-attempt counter's per-PR rule is stated without the launch open at the marker, in two places.** (1) `factory run-attempt --help` (`internal/runattempt/runattempt.go:111-114`, a contract the PR body's Documents table lists): "a third attempt of its current planned PR: the attempts after its "split (pr)" row". (2) The PR body's Summary: "`run-attempt`: the `run (attempt)` rows after the marker". The code counts those plus one launch still open when the marker was written (`split.go:111-136`), and limit 3 (`stages/execute.md:36`) and the PR body's Attempt 2 section say so. **Fix:** add "plus one still open when it was written" to the help text, and correct the Summary bullet. The PR body part needs no commit; the help text does | cited | open |
| F4 | nice-to-have | docs-code-mismatch | Rule 7 (b) says the continued attempt "passes `session-check --attempt` (rule 6, which checks the same triggers from the coordinator's rows)". Trigger (iv) includes "in this run", and `Proven` has no run start to check it against. A record from an earlier run inside the window passes, while `Decide` would choose fresh. D4's condition list in the spec doesn't include "in this run", so the code matches the spec, and only the rules-doc wording overstates. Reword it to "checks triggers (i)-(iii) and that this session ran the previous attempt" | `stages/execute.md:41`; `continuation.go:149-219` | open |
| F5 | nice-to-have. Not safety: it needs a coordinator mistake, and the guarantee itself (a review in another session, exit 0, then a reopen) is still proven | fail-open | `Proven` reads the last `run (iteration)` row anywhere in the window (`continuation.go:208`), not the last one after the review. If the coordinator fails to write the review's iteration row, the execute-stage iteration row before the review (`repeated=[]`, `moved=yes`) stands in, and triggers (i) and (iii) are judged on the wrong row. D4's text ("the last `run (iteration)` row") allows this, but its rationale ("a coordinator bug fails closed") does not. Use `lastIteration(win[rev+1:])` and need its `stage=review` | `internal/continuation/continuation.go:208-217` | open |
| F6 | nice-to-have | docs-code-mismatch | Two stricter readings than `main`'s are not among the PR body's recorded contract differences. (1) The manifest guard now reads the budget through `clock.ReadBudgets`, which refuses unless every clock budget (`clock_minutes`, `target_minutes`, `run.*`) is valid. `main`'s awk read only `retry_budget`. (2) For a non-split item, `run-attempt` and `factory iteration` now read the item's override line in the body only (`clock.go:183`), where they read the whole file before. Both fail closed. List them | `internal/manifest/attempt.go:53-56`; `internal/clock/clock.go:180-184`; `pr-body.md` Recorded exceptions | open |
| F7 | nice-to-have (review 1 F7, carried) | other | `CapFrom` counts iteration rows before the marker in file order, then skips that many in `Before ++ ThisRun`, which is split by `runStarted`. The two orders agree only while the log is in time order. Counting failed records over `sp.Scope(rows)` directly would not depend on that | `internal/iteration/iteration.go` (`run`: `capFrom`; `Decide`: `i >= in.CapFrom`) | open |
| F8 | nice-to-have | test-gap | `attempt_guard`'s missing-binary branch (`rc == 127`, its own message) has no shell row. The exit code (2) is the same as for every other refusal, and those are tested, so only the message is untested | `scripts/manifest.sh:392-393`; `scripts/tests/manifest-rules.test.sh` | open |

Every instance of each kind is listed in one pass. F3 has two instances (the `--help` text and the PR body). F4 is the one overstated sentence. F6 has two instances. I found no other place where the code and its contract texts disagree. I compared `session-check --help`, `factory iteration --help`, `factory manifest attempt --help`, limit 3 and rules 6 and 7 against the code.

No critical findings. No safety finding in the `mistakes` class. On the same-session guarantee: no same-session attempt passes without a `run (attempt)` review row from another session that ended `exit:0`, after this session's own execute launch and before a reopen, unless the session never ran as a coordinator child (the hand case, A1 a).

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Only the handed set: `spec.md`, `orchestrator-decisions.md`, `pr-body.md`, `diff.patch`, `commits.txt`, `earlier/review-1.md`, `checks/`, and `head/` (`stages/`, `standards/`, `templates/`, `internal/`, `scripts/`, `factory.yaml`, `docs/work/141/`). Inside `head/`, read-only `git show`/`git log`/`git diff` of commits it already holds (`d8eb494`, `e8c6285`, `f3b09bd`, `4a9e883`) | the red-first check and the diff stat | yes: F1 rests on `head/scripts/manifest.sh`, F2 on the spec's step 4 |

## Raise the bar (not blocking)

- **Tie the marker to a real PR boundary.** This is from review 1 and still applies. Any `split (pr)` row with a higher `k` within the plan resets the counters. Refusing a marker while the previous planned PR has no merged PR would make "a PR beyond the plan needs Alexis" structural.
- **`moved` and `repeated` cross planned-PR boundaries.** PR 3's first review FAIL with a kind that PR 1 reported counts as `repeated`, so D5 picks fresh. That errs toward fresh, but no rule states it. A line in limit 3 would settle it.
- **Wording:** limit 3 says the manifest guard counts entries "entered after the marker", while `factory manifest attempt --help` and the code say "at or after" (`attempt.go:110`). Use one phrase.
- **Make `Decide` and `Proven` one predicate.** `Decide` could call `Proven` on the window it is about to create, so that the coordinator's "continue" and the session check's "accepted" can't drift apart (F2, F5).

## Gate

- [ ] `review.md` committed on the PR head (the coordinator commits it)
- [ ] No open critical or important findings: **no** (F1, F2, F3 important)
- [ ] Every document in the definition of done updated and matching the code: not fully (F3, the `run-attempt --help` text)
- [ ] Head still green after this commit: to be read by the coordinator (`4a9e883`: gate PASS, CI 6/6 green, `checks/ci-4a9e883.txt`)

**Verdict: FAIL** by the review gate: three open important findings (F1-F3). None is critical, and none is a safety finding in the `mistakes` class. All three fail closed, or are text that is stricter than nothing. F1 and F2 cost attempts once PR 4's loop runs, and the fix for each is small. Under the landing condition for review attempt 2 and later (`stages/review.md`, Standing rules: nothing critical, no in-class safety finding), the item qualifies to land. Review 1's F1-F6 are fixed at this head.

## Changelog

| Date | Change |
|---|---|
| 2026-12-13 | Review attempt 2 of PR #196 (PR 3 of 4) against #141, head `4a9e883`. |
