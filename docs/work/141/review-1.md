---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#141
created: 2026-12-13
findings:
  - {id: F1, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: important, kind: fail-open, status: open}
  - {id: F4, severity: important, kind: test-gap, status: open}
  - {id: F5, severity: important, kind: claim-without-proof, status: open}
  - {id: F6, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F7, severity: nice-to-have, kind: other, status: open}
---

# Work item 141: review against the ticket (PR #196, PR 3 of 4)

**Spec source:** the approved spec of #141 (`spec.md` in the handed set; D1-D15, gate https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7607309394), plus the orchestrator decisions of 2026-12-13 (`orchestrator-decisions.md`, decision 2: the per-planned-PR attempt cap and its two tests). **Diff:** PR #196, `origin/main (d8eb494)...ce866eccd682a6bbc54ee2cfdd5bedf91ab6aaa9`.
**Reviewer:** fresh-context reviewer agent, 2026-12-13, given the spec, the orchestrator decisions, the PR body, the diff, the gate log, the CI result and a read-only worktree at the head. **Attempt:** 1

**Scope.** This PR covers D4 (the continuation record in `factory session-check --attempt`), D5 (`continuation.Decide`), D12 (rules 6 and 7 in `stages/execute.md`), the `Continues` template field, and the per-PR attempt guard (orchestrator decision 2) in its three counters. Out of scope: the `factory run` loop, the run report, `stages/review.md`, the skill, DESIGN and ADOPTING (PR 4).

**Threat class:** `mistakes`.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Present |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | A1 (a) and A2 (a) answered by Alexis; D1-D15 decided with evidence. The per-PR cap comes from the orchestrator decision of 2026-12-13, handed separately |
| Definition of done: each item tagged and naming an artifact; Documents row present | Yes; rows 1-6 and D. Row 5 allows a Go table because `scripts/tests/fail-closed.tsv` does not exist on the head |

**Grade:** usable as is. One test-plan row ("same session, no `Continues` → refused") predates #188. The PR body records that as a contract difference, and that reading is right under A1 (a).

## Diff stat

`git diff --stat origin/main...HEAD`: 19 files, +1233 / -53.

| Area | Files | Inside the predicted set? |
|---|---|---|
| Continuation (D4, D5) | `internal/continuation/*`, `internal/sessioncheck/sessioncheck.go`, `internal/sessioncheck/continuation_test.go` | yes (DoD 2) |
| Per-PR cap | `internal/clock/split*.go`, `internal/manifest/attempt*.go`, `internal/manifest/manifest.go`, `internal/runattempt/*`, `internal/iteration/*`, `scripts/manifest.sh`, `scripts/tests/manifest-rules.test.sh` | yes (orchestrator decision 2) |
| Rules and templates | `stages/execute.md`, `templates/compiled-prompt.md`, `templates/manifest.md` | yes (DoD 4, D) |
| Pin | `factory.yaml` 0.12.0 → 0.13.0 | yes (#167) |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `e8c6285` | PR body: 26 Go tests and subtests fail, plus 9 rows of `manifest-rules.test.sh` (59 passed, 9 failed). The commit touches only the four test files (`git show --stat e8c6285`). The gate log at the head shows `manifest-rules: 68 passed, 0 failed` (= 59 + 9) | yes (`e8c6285` comes before `9b9ab71`) |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| D5: fresh on (i) a non-empty `repeated`, or kind `other`; (ii) a spec row since the attempt; (iii) `moved=no`; (iv) no execute launch by the executor in this run, or the last one is another session's | `internal/continuation/continuation.go` `Decide`, `repeatTrigger` | holds. A missing iteration row also gives fresh, which leans fresh |
| D4: a same-session attempt inside factory run passes only with `Continues` = the previous prompt, which ran in this session, and the full record in the window | `sessioncheck.go` `continuation` (586-), `continuation.Proven` | holds for same-session cases. I found no same-session path that passes without the full record. **But** a *different*-session (fresh) child is also refused (F1) |
| "Inside factory run" means `Continues` is set, or this session has a `run (attempt)` execute row | `sessioncheck.go:597-603` | holds as written. That rule is what causes F1: a fresh child's own launch row makes it a "child" |
| Hand session keeps #188 | `sessioncheck.go:603` → `checkPrevMode(prev, true)`; `TestHandContinuationUnchanged` | holds, except that an unreadable log row now refuses (F6) |
| `Continues` on a first prompt refuses | `sessioncheck.go` `attempt`; `TestContinuationEdges` | holds |
| Per-PR cap: `manifest attempt` counts execute entries entered at or after the marker, plus the entry open at the marker | `internal/manifest/attempt.go` `Attempt`, `counts` | holds |
| run-attempt: `run (attempt)` rows after the marker; iteration: failed iterations after the marker | `runattempt.go:1118-1122`; `iteration.go` `run` (`capFrom`), `Decide` (`CapFrom`) | holds as the PR body states it. But the stage doc says "the three counters read it the same way", and they don't: the open-entry rule exists only in the manifest guard (F2) |
| Refusals: a marker beyond the plan, out of order, opened twice, unreadable, or with no plan; two plan lines | `clock.ReadSplit`; `split_test.go` (each case); shell suite (four cases) | holds |
| Override `Override: PR <k> execute attempt <n>, …` per PR; an item-level line does not count in a split item | `Split.HasOverride`; `TestSplitScopeAndOverride`; shell `sp3n`; run-attempt case 3 | holds |
| `manifest.sh` guard calls the binary; fails closed on a missing binary, a pin refusal or any non-zero exit | `scripts/manifest.sh` `attempt_guard`: `out=$(…) \|\| rc=$?` is safe under `set -e`; 127 gets its own message; any other non-zero prints the binary's stderr and exits 2 | holds |
| Orchestrator test 1: PR 3 attempt 1 passes after PR 1 and PR 2 each used 2 | shell `sp3`; `TestSplitRetryBudget` case 1; `TestSplitCapPerPlannedPR` case 1 | holds. Mutant check: drop the scope and the count is 5, so the test fails |
| Orchestrator test 2: a 5th, unplanned PR is refused | shell `sp5` (exit 2, nothing written, no tracker call, "beyond the plan"); run-attempt case 2; iteration case 2 | holds. Mutant check: drop `k > s.Planned` and the marker is accepted, so the test fails |
| Rule 7 split into (a) unchanged and (b) with triggers (i)-(iv); rule 6 gains the continuation case | `stages/execute.md` diff | holds; see F1 for rule 6's "every other same-session case" |
| Template v0.11 `Continues`; manifest template documents split items | `templates/compiled-prompt.md`, `templates/manifest.md` (example lines indented, so they are not read as a plan) | holds |
| Pin 0.13.0 | `factory.yaml` | holds |
| Gate PASS on `ce866ec`; CI 6/6 green | `gate-ce866e….log` (last line `gate-check: PASS ce866ec…`); `merge-checks-ce866ec.log` | holds; but the PR body links neither (F5) |

## Definition of done (pre-merge items in this PR)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 2 | The continuation case in the Go session check, with a refusal test for each other case | `sessioncheck.go` `continuation`; `continuation_test.go` (14 refusal rows) | partly: the same-session refusals are tested, but the fresh-child case is wrongly refused and untested (F1), and the window's lower bound is untested (F4) |
| 4 | Rule 7 rewritten, rule 6 extended | `stages/execute.md` | yes; one mismatch (F1, F2) |
| 5 | Fail-closed rows for every new refusal | Go tables (`split_test.go`, `attempt_test.go`, `continuation_test.go`) and the shell suite; there is no `fail-closed.tsv` | yes for the refusals as written |
| D | Documents (this PR's share: `stages/execute.md`, `templates/compiled-prompt.md`; plus `templates/manifest.md` and the `--help` texts) | updated in the diff | yes, with the mismatches in F1, F2 and F3 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | yes | PR body, Verification (F5) |
| L3 Reading outside the handed set | no | only the handed set and the read-only worktree, which the brief names |
| K1 Fail closed on unexpected input | yes | F3: an override or plan line in the frontmatter is accepted, though `main` refused it |
| K3 A failed step stops what follows | no | `attempt_guard` checks the binary's status explicitly; `manifest-rules.test.sh` runs with `pipefail` (orchestrator decision 3) |
| K4 Check after the thing exists | yes | F1: the check counts the current attempt's own launch row as the previous attempt's record |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important (not safety: it refuses, never lets through) | docs-code-mismatch | **A fresh child inside `factory run` is refused at attempt 2 and later.** `run-attempt` writes the launch row `attempt_started=… stage=execute session=<id>` *before* it starts the child (`runattempt.go` `run`). The compiled prompt tells the child to run `session-check --attempt` before step 1 (`templates/compiled-prompt.md:73`). So a fresh child `U'` always finds its own launch row, and `child` is true (`sessioncheck.go:597-601`). With no `Continues` it is refused ("ran an execute attempt of this item as a factory run child, and … has no Continues field"), **even though the previous prompt ran in another session**. This hits every D5 fresh retry, and also D5 (iv)'s first attempt in a run whenever the item already has an earlier prompt (for example, attempt 1 by hand or in an earlier run). Rule 6, the `--help` and the PR body all say only "every other *same-session* case" is refused. No test has a different-session previous prompt plus a launch row for the current session. Fix: decide "factory run child" only from rows before the current entry, or send a previous prompt from another session to the fresh path (`checkPrevMode`) first. Add a test for each: a fresh `U'` with its own launch row passes, and a continued `U` still needs the record | `internal/sessioncheck/sessioncheck.go:586-607`; `internal/runattempt/runattempt.go` (`log` of `attempt_started` before `attempt()`); `internal/sessioncheck/continuation_test.go` (no such case) | open |
| F2 | important (not safety: the binding cap, the manifest guard's entry count, still refuses the PR's third execute entry; the gap is at most one extra launch, which is cost) | fail-open | **Two of the three counters count one low when a PR's marker is written while an attempt is open.** `manifest attempt` counts the entry open at the marker (`counts`, and shell test `spo`: "the entry open when a PR's marker is written counts for that PR"). The other two count only rows after the marker. (1) `run-attempt` uses `Attempts(sp.Scope(rows))`, so a launch before the marker in the same open entry is not counted. Example: launch L1, then the marker, then a relaunch L2 in entry 1, a reopen, and L3: L3 is n=2 and is allowed, where under the manifest's reading it would be n=3 and refused. (2) `factory iteration` sets `capFrom` from the row index, so a failed iteration of that open attempt written before the marker is not counted toward the PR's cap. `stages/execute.md` limit 3 says "its attempts are the ones after that row … The three counters read it the same way", which matches neither the manifest guard nor this gap. No test writes a marker mid-attempt for run-attempt or iteration. Fix: give the other two the same open-entry rule (for example, scope from the start row of the attempt that was open at the marker), or make the doc state each counter's rule and why the difference is safe | `internal/runattempt/runattempt.go:1118-1122`; `internal/iteration/iteration.go` (`capFrom`, `i < sp.Marker`); `internal/manifest/attempt.go` `counts`; `stages/execute.md` limit 3 | open |
| F3 | important (not safety: the line still has to be Alexis's override line, and only where it sits is looser) | fail-open | **The override line and the plan line are now read anywhere in the manifest, the frontmatter included. `main`'s guard read only the body.** The new guard calls `Split.HasOverride(b, n)`, which calls `clock.HasOverride(b, n)` with `(?m)^Override: …$` over the whole file, and `ReadSplit` matches `(?m)^Split plan:` over the whole file. A column-0 `Override: execute attempt 3, Alexis …, https://…` line in the frontmatter is valid YAML. `yamlio.Decode` is not strict, and `manifest get threat_class` checks only its own key, so the line now opens attempt 3, which `main`'s awk refused. `scripts/manifest.sh:376-377` still says "Anything else (… in the frontmatter) refuses". The suite's frontmatter row (`manifest-rules.test.sh`, "The line inside the frontmatter does not count") uses `# Override…`, which fails the regex for its `#` and not because it sits in the frontmatter, so the test passes for the wrong reason. This is a check weaker than `main`'s, and the PR body does not list it as a contract difference. Fix: match both lines only in the body (after the frontmatter's closing `---`), and add a test with a column-0 frontmatter line | `internal/manifest/attempt.go:91`; `internal/clock/split.go:35-36,97-103`; `internal/clock/clock.go:180-183`; `scripts/manifest.sh:376-377`; `scripts/tests/manifest-rules.test.sh:155-159` | open |
| F4 | important (not safety: the code is right today) | test-gap | **The lower bound of D4's window is untested.** If `Proven`'s `!r.When.Before(prevEntered)` is removed, every test still passes. In `TestProvenWindow`'s first case every row is inside 01:00-02:00, so it is refused for the order (review before execute), not for the window, although its comment says "a review before the previous entry doesn't count". Without the bound, attempt 3's continuation could pass on attempt 1→2's execute, review and reopen rows. Fix: a case with a full record before `prevEntered` and none inside the window, which must be refused | `internal/continuation/continuation.go:149-155`; `internal/continuation/continuation_test.go:73-87` | open |
| F5 | important (not safety) | claim-without-proof | **Lens L2, PR body Verification.** (1) "Gate: `gate-check.sh` PASS on `ce866ec`" has no link and no `(no link: reason)`; the CI run, 6/6 green, is not linked either. (2) "Tests: … Each counter is tested, plus every refusal of a plan or marker that can't be read" has no links. It is also broader than the tests: run-attempt tests only the no-plan refusal and iteration only the beyond-the-plan one. The other refusals are tested once, in `split_test.go` and the shell suite, through the shared `ReadSplit`. (3) "Recorded exceptions: one contract difference" leaves out F3 and F6 | `pr-body.md`, Verification and Recorded exceptions | open: PR-body fix (no new commit needed, `stages/review.md` On fail), together with the fixes above |
| F6 | nice-to-have | docs-code-mismatch | Rule 7 (a) says "unchanged", but a hand session's attempt 2 now reads the whole log first. A row `clock.Rows` can't read, or a malformed `run (attempt)` row, now refuses with exit 2 where `main` passed. It fails closed, but it is a contract difference to list | `sessioncheck.go:587-596` | open |
| F7 | nice-to-have | other | `CapFrom` counts iteration rows before the marker in file order, then skips that many in `Before ++ ThisRun`, which is split by `runStarted`. The two orders agree only while the log is time-ordered. A row written out of time order would shift which rows are skipped, and the count could come out low. Counting failed records over `sp.Scope(rows)` directly would not depend on that | `internal/iteration/iteration.go` (`run`: `capFrom`; `Decide`: `i >= in.CapFrom`) | open |

Every instance of each kind is listed above. F2 has two instances, run-attempt and iteration. F3 has two lines, the override and the plan, plus the stale `manifest.sh` comment and the test row that passes for the wrong reason. F5 has three instances.

**Public-artifact check:** `deny.txt` is not in the handed set (`/private/tmp/claude-501/s/500474615381/scratchpad/rv141c-1/deny.txt` is missing), so I could not run `scripts/public-artifact-check.sh` with the deny file. The coordinator ran it: clean, 17 patterns. A manual grep of `pr-body.md` for `[[`, local paths and vault names found nothing.

**Go tests:** there is no `go` binary on PATH, so nothing was run. The results above are reasoned from the code and the gate log (`internal/clock`, `internal/continuation`, `internal/manifest` ok; `manifest-rules: 68 passed, 0 failed`).

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Read-only worktree at the head (`stages/`, `templates/`, `standards/`, `internal/`, `scripts/`, `skills/factory-run/SKILL.md`, `docs/work/141/review*.md`) and `git show`/`git log` of `origin/main` and the PR commits | named in the brief as the head's tree | yes: F1 rests on `runattempt.go` and `templates/compiled-prompt.md:73`; F3 on `clock.go` and `manifest.go` |

## Raise the bar (not blocking)

- **The marker is not tied to a real PR boundary.** Any `split (pr)` row with a higher `k` within the plan resets the counters. Refusing a marker while the previous planned PR has no merged PR, or putting the PR number in the marker and checking it, would make "a PR beyond the plan needs Alexis" structural, where today it rests on trust.
- **`moved` and `repeated` cross planned-PR boundaries.** PR 3's first review FAIL with a kind that PR 1 reported counts as `repeated`. D5 then picks fresh, and `moved=no` can add to the streak. That errs toward fresh or stop, and the PR body says so, but the orchestrator decision does not cover it. A line in limit 3, or a scope on the kinds, would settle it.
- `stages/execute.md` rule 7 (a) now reads "**Same-session threshold.** *(a) …: unchanged.* **Same-session threshold** (Alexis, …)", with the title twice. Drop the second bold title.
- `factory manifest attempt --help` exits 2, while `factory manifest --help` exits 0. That is the safe choice, since exit 0 means "may open", but `AttemptHelp` doesn't say so.

## Gate

- [ ] `review.md` committed on the PR head (the coordinator commits it)
- [ ] No open critical or important findings: **no** (F1-F5)
- [x] Every document in the definition of done for this PR is updated (mismatches in F1-F3)
- [ ] Head still green after this commit: to be read by the coordinator

**Verdict: FAIL.** There are five open important findings (F1-F5), none critical and none a safety finding in the `mistakes` class. F1 is the one that matters for PR 4: as written, the loop's fresh-executor path cannot pass its own session check.

## Changelog

| Date | Change |
|---|---|
| 2026-12-13 | Review attempt 1 of PR #196 (PR 3 of 4) against #141, head `ce866ec`. |
