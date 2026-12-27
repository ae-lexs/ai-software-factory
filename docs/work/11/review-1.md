---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#11
created: 2026-12-27
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: other, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: important, kind: claim-without-proof, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: other, status: open}
  - {id: F6, severity: nice-to-have, kind: other, status: open}
  - {id: F7, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F8, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F9, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F10, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 11: review against the ticket

**Spec source:** `docs/work/11/spec.md`. **Diff:** the pull request for #11, `main...31ba196dfc6de96defc2f34a3ce303b9f55be74c`.
**Reviewer:** a fresh-context review child, 2026-12-27, given only the handed set. **Attempt:** 1

"Run" below means that I saw it in a run, on a copy of the head with its own binary and a recording tracker stub. "Read" means that I concluded it from the code.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Outcome, definitions, decisions, known limits, refusals, test plan and definition of done are there. There is no measurement plan section; the report is itself the measurement |
| Decision section | D1 to D6, each with its reason and what was rejected; marked as delegated and reversible |
| Definition of done | Three items, each naming an artifact. No tagged Documents row; "the stage contract's line" is the only document named |

**Grade:** usable with the gaps above. The spec doesn't say what happens to the comment when the tracker mirror is deferred or fails (F1), or when times overlap or go backwards (F2).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Go | `internal/appetite/` (3 files and a test), `cmd/factory/main.go` | yes |
| Shell | `scripts/appetite.sh`, `scripts/manifest.sh`, `scripts/tests/manifest-mirror.test.sh` | yes |
| Documents | `docs/ADOPTING.md`, `stages/verify.md`, `docs/work/11/` | yes |
| Pin | `factory.yaml` 0.37.0 to 0.38.0 | yes |

No context packet was in the handed set, so "predicted" is judged against the spec.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `4f635bd` | `docs/work/11/red-1.log`: the package doesn't build (`undefined: Run`), and 5 mirror checks fail | The log says "the tests alone, on main's code". The handed set has no git history, so the order wasn't checked |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| `item` prints appetite against actual, by stage | `internal/appetite/report.go` (`comment`) | holds (run) |
| Numbers only, nothing private | `comment` prints only the fixed size and stage names, durations and counts, never a string from the manifest | holds (read; and a run of `public-artifact-check.sh` on a body: clean) |
| At `done`, the text is posted on the issue and the pull request | `scripts/manifest.sh` (`mirror`, `closing_comment`) | holds only when the mirror succeeds the first time (F1) |
| Posted after the close | `mirror` | holds (run: set-stage, close, comment 7, comment 12) |
| A comment that can't be posted never holds the close: logged, with the command that posts it again | `closing_comment` | holds for a failed comment, a missing binary and an unmeasurable manifest (run: exit 0, logged). Gaps: F1, F4, F5 |
| Each closed item is in one row | `result.add` | holds for a set of ten, one repo named once (run). Gaps: F7 |
| A record of time that can't be trusted is named, exit 1 | `measure`, `held` | does not hold for overlapping or backward times (F2) |
| Nothing new is stored in a manifest | the diff | holds: only a log row when the comment fails |
| `wont-do`, `duplicate`, `merged`: no comment | `mirror`, `"${2:-}" == completed` | holds (the suite) |

**The report by hand.** I made ten closed items: six scored, with actuals of 60 and 300 min (half day), 120, 360 and 600 min (1 day) and 30 min (2 days). By hand: within 4 of 6, right size 2 of 6, execute 1,290 of 1,470 min (88%), review 8%, verify 4%. The report prints the same. Medians and 90th percentiles match the nearest rank (F8).

**The real report** (`checks/real-report.txt`) agrees with itself: 110 + 67 + 13 + 4 = 194; 49 + 2 + 16 = 67; 13 and 4 names listed; 59 + 37 + 10 = 106 within; 59 + 2 + 1 = 62 right size; each row's buckets add up to its items. I couldn't check it against the manifests.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The script, its tests, red then green | `go test ./internal/appetite` passes and `manifest-mirror.test.sh` gives 84 passed, 0 failed (both my runs); the gate log passes; six checks passed on the head | yes, but one planned test is missing (F10) |
| 2 | The report as closing evidence | at the close | not due yet |
| 3 | #11's own closing comment | at the close | not due yet |
| D | Documents: `stages/verify.md`, `docs/ADOPTING.md` §9 | Both match the successful path. `stages/verify.md` says that a deferred step is retried, but not that the comment is then lost. `skills/factory-run/SKILL.md` step 8 and `adapters/github-issues.md` don't mention the comment (F1) | partly |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types |
| L2 A PR claim without a link to its source | yes | F3 |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | no broken invariant found |
| L5 Terraform | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | other | **A deferred or failed mirror loses the closing comment, and nothing says so.** The comment runs only inside the first `mirror` call, after set-stage and close both succeed. When either is deferred or fails, the documented recovery is to run that step with `tracker-gh.sh`, which never posts the comment. The log row names only the tracker step. So the issue closes with no comment and no record that one is owed, against the spec's Outcome ("When an item goes to `done`, that text is posted") and D6 ("it is logged, with the command that posts it again") | Run, three cases: set-stage exit 4, close exit 4, close exit 1. `advance` exits 4, 4 and 3; no comment call; the log has only "mirror deferred … retry at the next stop" or "mirror failed … nothing after close ran". Same gap in the recovery text: `skills/factory-run/SKILL.md` step 8 (exits 3 and 4), `stages/verify.md` *Next stage*, the header of `scripts/manifest.sh` | open. Name `appetite.sh post` in both log rows and messages at `done`, and in those documents |
| F2 | important | fail-open | **Times that overlap or go backwards are measured, not refused.** `held` checks a release against its own claim, but never a claim against the release before it. `measure` never checks a stage's `entered` against the previous `left`. The same minutes are then counted twice, and the item is scored. The pull request says that a manifest whose record of time can't be trusted is named. **Reach:** `claim.sh` and `manifest.sh` write rows in order, so this needs a hand-edited row or a clock that went back. I have no evidence that a real manifest has it | Run: (a) claims 10:00-11:00 and 10:30-11:30 give 2 h 00 min, where 1 h 30 min was held; (b) claims in reverse order are accepted, and "from the first claim" is 1 h where it was 2 h; (c) stages 10:00-12:00 and 11:00-12:00 under one two-hour claim give an actual of 3 h 00 min beside an elapsed of 2 h 00 min; (d) in the report, a 3 h item with overlapping stages is scored as 6 h and counted as over its half day. Related: two held hours before the first stage are left out of the actual with no word, though the spec counts "from each claim to its release" | open. Refuse a claim before the last release and a stage entered before the last one was left; an actual above the elapsed is a cheap last check |
| F3 | important | claim-without-proof | **Two claims in the pull request body have no source a reader can open** (lens L2, whose severity is important). (a) "Each of 24 behaviours was taken out in turn and a test noticed": no list, log or link, and nothing in the handed set shows it. (b) "194 closed, 110 scored, none unreadable": the numbers match `checks/real-report.txt`, but the body links nothing | `pr-body.md`, *Verification* | open. Fixable in the body with no new commit |
| F4 | nice-to-have | other | **When only the pull request's comment fails, no command posts just that one.** The log says to run `post` "if the issue doesn't have it yet". The issue has it, so a reader who follows this leaves the pull request without its comment. Running `post` anyway puts a second copy on the issue. `post` never checks for an earlier comment | Run: pull request comment exit 1, then `post`: two comments on the issue. After a clean close, `post` by hand also posts both again | open |
| F5 | nice-to-have | other | **The close can still exit 2 because of the new step.** `append_log` ends with `exit 2`, not `return`, so the `\|\| echo "… could not be logged"` after it never runs and `advance` exits 2, its code for a refusal, on an item that is closed. The header says "never failing the close". It needs the manifest to become unwritable, or lose its log table, in the seconds after `advance` wrote to it | Run: the comment fails and the log table is gone: set-stage and close were called, `advance` exits 2, and neither message is printed | open. Run `append_log` in a subshell |
| F6 | nice-to-have | other | **`advance manifest.md …` from the item's own folder closes the item, but posts nothing.** `item` accepts a path only when it ends in `/manifest.md`. The failure prints the whole help text, and the suggested command fails the same way from that folder | Run: advance exit 0, "closing comment failed (exit 2)" | open |
| F7 | nice-to-have | fail-open | **Ways to miscount without a word.** (a) The same repo named twice counts every item twice, in any letter case. (b) Two folders that hold the same item's manifest are both scored: the `id` is never compared with the folder. (c) `item OWNER/REPO#N` prints another item's numbers when folder N holds another manifest. (d) A `closed_as` outside the schema's list is added to "closed without being built", but to none of the three counts beside it | Run: (a) 10 items became 20; (b) and (c) folder 12 held item 1's manifest; (d) "3 … (wont-do 1, duplicate 0, merged into another 1)" | open |
| F8 | nice-to-have | docs-code-mismatch | **"Median" is the nearest rank, the lower of the two middle values,** and neither the report, the help nor the spec says so. With few items it is far from the usual median. Rounding also gives "4 h 00 min, 100% of it; it fits in 1 day" for 4 h 00 min 20 s | Run: actuals of 1 h and 5 h print a median of 1 h 00 min; the usual median is 3 h | open |
| F9 | nice-to-have | docs-code-mismatch | **Small mismatches.** (a) In `scripts/manifest.sh`, `closing_comment` was put between `mirror` and `mirror`'s own comment, so that comment now reads as `closing_comment`'s. (b) The help lists exits 0 to 3, but `post` passes on the tracker's own exit, 4 included. (c) "line 16 looks like a log row" counts from the end of the frontmatter, not from the top of the file. An ordinary table row that starts with `\| 2 \|` triggers it, and the item is then not counted | (a) read; (b), (c) run | open |
| F10 | nice-to-have | test-gap | **Not tested:** (a) the spec's planned row "The comment passes `public-artifact-check.sh`": the suite stubs the tracker, so no test runs the check on a comment. The real path does run it, and my run was clean. (b) `done` with a deferred or failed close, and what is said about the comment. (c) A pull request comment that fails after the issue's was posted. (d) Claims or stages out of order | read: `scripts/tests/manifest-mirror.test.sh`, `internal/appetite/appetite_test.go` | open |

**Safety:** none. Nothing private reached a posted body, no case lost data, and no guard was got around.

**Compared with `main`:** `advance … done` calls the tracker in the same order and gives the same exits for a deferred or failed mirror. F5 is the one case where it now exits differently (2 where `main` exits 0). `advance` to other stages, `reopen` and `close-unfinished` post no comment.

## Read scope

Only the handed set, and the prompt that gave it.

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| none | | |

## Raise the bar (not blocking)

- `post` could look for its own earlier comment, by a hidden marker, before posting. That would settle F4 and make a retry safe.
- Each comment is a network call with the adapter's own time limit and rate-limit wait, so `advance … done` can now stay in the foreground longer after the item is closed (read, not measured).

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F1, F2 and F3 are open
- [ ] Every document in the definition of done updated and matching the code: see row D
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 1 of the pull request for #11. |
