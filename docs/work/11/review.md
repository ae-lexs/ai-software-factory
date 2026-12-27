---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#11
created: 2026-12-27
attempt: 2
verdict: pass
safety: []
findings:
  - {id: F11, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F12, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F13, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F14, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F15, severity: nice-to-have, kind: other, status: open}
  - {id: F16, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 11: review against the ticket

**Spec source:** `docs/work/11/spec.md`. **Diff:** the pull request for #11, `main...203801cdac69c192a1a1eef34af369d139c6707a`.
**Reviewer:** a fresh-context review child, 2026-12-27, given only the handed set. **Attempt:** 2

"Run" below means that I saw it in a run, on a copy of the head with a binary built from it and a recording tracker stub. "Read" means that I concluded it from the code.

**Landing condition.** Nothing is critical. No finding is a safety finding. I found nothing that makes `main` worse on what the pull request touches. All of review 1's findings are fixed, except for one remainder of F7 (F12) and one of F8 (F13), both nice-to-have.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Outcome, definitions, decisions, known limits, refusals, test plan and definition of done are there. No measurement plan section; the report is itself the measurement |
| Decision section | D1 to D6, each with its reason and what was rejected; marked as delegated and reversible |
| Definition of done | Three items, each naming an artifact. No tagged Documents row |

**Grade:** usable as is. The gaps that review 1 named (an owed comment, times that overlap or go back) are now written down.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Go | `internal/appetite/` (3 files and a test), `cmd/factory/main.go` | yes |
| Shell | `scripts/appetite.sh`, `scripts/manifest.sh`, `scripts/tests/manifest-mirror.test.sh` | yes |
| Documents | `docs/ADOPTING.md`, `stages/verify.md`, `skills/factory-run/SKILL.md`, `docs/work/11/` | yes |
| Pin | `factory.yaml` 0.37.0 to 0.38.0 | yes |

No context packet was in the handed set, so "predicted" is judged against the spec.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `4f635bd` | `docs/work/11/red-1.log`: the package doesn't build, and 5 mirror checks fail | Not checked: the handed set has no git history |
| `6a51e64` | `docs/work/11/red-2.log`: attempt 2's tests on attempt 1's code; 4 Go tests and 10 mirror checks fail, on review 1's cases | Not checked, for the same reason |

## Review 1's findings on this head

| # | Result | How it was checked |
|---|---|---|
| F1 owed comment | fixed | Run: close deferred gives exit 4 and no comment, and both the log row and the message name `appetite.sh post`. The suite does the same for set-stage exit 4 and close exit 1. `stages/verify.md` and the skill say it |
| F2 times that overlap or go back | fixed | Run: a stage entered before the last one was left, a second claim while held, and one second held outside every stage are all refused and named. The suite covers a claim before the last release |
| F3 claims with no source | fixed | Both now link `green-2.log`. It has 37 "caught" rows, as the body says, and its report is identical to the one in `checks/` |
| F4 only the pull request's comment fails | fixed | Run: the log names `pr` alone. The suite posts it again without touching the issue |
| F5 the close exits 2 | fixed | The suite cuts the log table during the close: exit 0, and it says so (my run of the suite) |
| F6 `manifest.md` from its own folder | fixed | `TestItemInItsOwnFolder` (my run) |
| F7 ways to miscount | fixed for (b), (c), (d), and for a repo named twice on the command line | The tests, my run. A repo listed twice in the config still counts twice: F12 |
| F8 median, rounding | the median and the seconds are fixed | Recomputed by hand, below. One rounding case is left: F13 |
| F9 small mismatches | fixed | Read: the comment sits with its own function, the help states the tracker's exit. Run: the message says "below the frontmatter, line 4" |
| F10 test gaps | fixed | Read: each of (a) to (d) now has a test |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| `item` prints appetite against actual, by stage | `internal/appetite/report.go` (`comment`) | holds (run) |
| Numbers only, nothing private | `comment` prints fixed size and stage names, durations and counts, never a string from the manifest; errors go to stderr | holds (read; and a posted body passes `public-artifact-check.sh`, run) |
| At `done`, posted on the issue and the pull request, after the close | `scripts/manifest.sh` (`mirror`, `closing_comment`) | holds (run: set-stage, close, comment, comment) |
| A comment that can't be posted never holds the close, and is logged with the command | `closing_comment` | holds (run: one comment deferred, both failing, times that can't be measured, a `pr` that isn't a link, a binary with no `appetite` command: exit 0 each time, a log row each) |
| Each closed item is in one row | `result.add` | holds for the items it can measure; see F12 and F14 |
| A record of time that can't be trusted is named, exit 1 | `measure`, `held` | holds, but for one kind of hand-written row (F11) |
| Nothing new is stored in a manifest | the diff | holds: only a log row when a comment isn't posted |
| `wont-do`, `duplicate`, `merged`: no comment | `mirror` | holds (the suite) |

**A second run by hand.** `advance … done` on a done item is refused (exit 2) with no tracker call, so it can't post twice (run). `appetite.sh post` by hand does post again; the help and the spec say so.

**Callers.** `advance` prints the same one line on stdout and keeps its exit codes (run). `factory run` calls it only for review and verify, never for `done` (read).

**The report by hand.** I made 18 measurable closed items (13 scored), one open, and two that can't be measured. By hand: within 9 of 13, right size 7 of 13. Medians 239.5, 390 and 960 min; 90th percentiles 700, 481 and 1,000 min; median elapsed 299.5, 450 and 1,020 min. Execute: median 180, 90th 720, 75% of the time; review: 61, 240, 25%. The report prints the same, with half minutes cut. 13 + 3 + 1 + 1 = 18.

**The real report** (`checks/real-report.txt`) agrees with itself: 110 + 67 + 13 + 4 = 194; 59 + 37 + 10 = 106 within; 59 + 2 + 1 = 62 right size; each row's sizes add up to its items. I couldn't check it against the manifests.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The script, its tests, red then green | `go test ./internal/appetite` passes and `manifest-mirror.test.sh` gives 97 passed, 0 failed (both my runs); the gate log passes on this head; six checks passed | yes |
| 2 | The report as closing evidence | at the close | not due yet |
| 3 | #11's own closing comment | at the close | not due yet |
| D | Documents: `stages/verify.md`, `skills/factory-run/SKILL.md`, `docs/ADOPTING.md` §9 | All three are in the diff and match the code; small gaps in F16 | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types |
| L2 A PR claim without a link to its source | no | the two claims of F3 now link their source |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | no broken invariant found. The double `%w` in `Read` is the repo's own pattern (`internal/pin`, `internal/train`, `internal/skills`) |
| L5 Terraform | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F11 | nice-to-have | fail-open | **A hand-written row that begins "Stale claim by" ends the claim.** `held` matches that prefix only, while `claim.sh` always writes "… cleared by Alexis." A note that a claim looks stale, and wasn't cleared, is read as a release. If a release follows, the item is refused; if the claim is still open at the close, the time after the note is dropped with no word. **Reach:** a hand-written row; the factory's scripts don't write one, and I have no evidence of a real case | Run: claim 10:00, the note at 10:30, close at 12:00: actual 30 min, where 2 h was held | open. Match `claim.sh`'s whole sentence |
| F12 | nice-to-have | fail-open | **A repo listed twice in the local config is counted twice.** What is left of review 1's F7 (a): `configured` drops repeats only among the names on the command line, and returns the config's own list as it is | Run: `report` with no names, one repo on two config lines: 36 closed items instead of 18 | open. Drop repeats in both paths |
| F13 | nice-to-have | docs-code-mismatch | **"100% of it; it fits in 1 day".** What is left of review 1's F8: the percentage is rounded, so an item just over its appetite reads as exactly on it. The hours beside it are right. In the report, 199 of 200 would print as 100% (read), with the counts beside it | Run: 4 h 01 min against a half day prints "4 h 01 min, 100% of it; it fits in 1 day" | open |
| F14 | nice-to-have | docs-code-mismatch | **A closed item that can't be measured is in no row of the closed total.** The spec (D4) and the body say that every closed item is in one row, scored or not scored with the reason. These are left out of "over N closed items" and counted in a line below, mixed with open items. A `wont-do` item, which is never scored, also lands there when its times are odd, and makes the report exit 1. Nothing is hidden: each is named and the exit is 1 | Run: a closed item with a release and no claim: "over 18 closed items", "can't be measured, not counted: 2", one of the two being a folder with no manifest. A `wont-do` item with the same row is refused by `item` | open. Say it in D4, or give them a row |
| F15 | nice-to-have | other | **For an item that can't be measured, the logged command can't work.** The row says "run scripts/appetite.sh post MANIFEST issue", which fails the same way until the times are corrected. The reason is only on stderr, and no document says how to correct it. The same holds for a `pr` that isn't a link to the item's repo | Run: times that go back, and `pr` set to `#12`: the row has "exit 1" and no reason | open. Put the reason in the row |
| F16 | nice-to-have | docs-code-mismatch | **Small gaps in the recovery text.** (a) In `skills/factory-run/SKILL.md` step 8, "Don't run those steps by hand after it" now follows the sentence that says to post an owed comment by hand. (b) The comment above `mirror` in `scripts/manifest.sh` still gives the retry as set-stage and close only. (c) The usage text of `manifest.sh advance` doesn't say that a deferred or failed mirror leaves the comment owed | read | open |

No critical or important findings.

**Safety:** none. Nothing private reached a posted body, no case lost data, and no guard was got around.

**Compared with `main`:** `advance … done` calls the tracker in the same order and gives the same exits when set-stage or close is deferred or fails. The new step runs only after the close has succeeded, and every failure of it that I tried left exit 0. `advance` to other stages, `reopen` and `close-unfinished` post nothing. The one cost is time: up to two more tracker calls, each with the adapter's own limit and rate-limit wait, after the item is closed (read, not measured).

**Attacks that found nothing wrong** (run): a release and a claim in the same second; a claim and a stage of zero length; a stale claim cleared after the close; a claim that crosses the close; claims after the close; a release logged a second after the close. Refused and named, as they should be: a time with an offset or a fraction in a log row, a lost release, and a claim row quoted in the body. The spec's known limits name the ordinary table row that begins like a log row.

## Read scope

Only the handed set, and the prompt that gave it.

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| none | | |

## Raise the bar (not blocking)

- `post` could look for its own earlier comment, by a hidden marker, before posting. That would make a retry safe.
- One second held outside every stage refuses the item. That is strict and loud, but a clock set back by a second between two rows would leave an item out of the report until its manifest is edited by hand.
- "it fits in half day" reads better as "it fits in a half day".

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 2 of the pull request for #11. |
