---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#12
created: 2026-12-27
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: other, status: open}
  - {id: F2, severity: important, kind: other, status: open}
  - {id: F3, severity: important, kind: fail-open, status: open}
  - {id: F4, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F5, severity: nice-to-have, kind: other, status: open}
  - {id: F6, severity: nice-to-have, kind: other, status: open}
  - {id: F7, severity: nice-to-have, kind: other, status: open}
  - {id: F8, severity: nice-to-have, kind: other, status: open}
  - {id: F9, severity: nice-to-have, kind: other, status: open}
  - {id: F10, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F11, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 12: review against the ticket

**Spec source:** issue #12, as `spec.md` in the handed set. **Diff:** the pull request for #12, `main...d837ca7713b0808f5c494d3146e2d53b13e10ef1`.
**Reviewer:** fresh-context Claude agent, 2026-12-27, given the handed set only (spec, PR body, diff, head tree, checks). **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Yes |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | D1 to D10 each have a reason; none is marked open. The spec doesn't say which ones Alexis answered |
| Definition of done: each item tagged and naming an artifact; Documents row present | Artifacts named, documents in item 4. The items carry no pre-merge or production tag |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Metrics | `internal/metrics` (new), `cmd/factory/main.go`, `scripts/metrics.sh` and its test | yes |
| Shared readers | `internal/appetite/appetite.go`, `internal/train/records.go` | yes |
| Schema, skill, documents | `schemas/manifest.schema.yaml`, `skills/retrospective`, `stages/`, `standards/artifacts.md`, `templates/manifest.md`, `docs/` | yes |
| Pin and evidence | `factory.yaml` 0.39.0, `docs/work/12/` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| not named in the handed set | `docs/work/12/red-1.log`: every metrics test fails against a stub, `metrics.sh` is missing, the `repairs` schema case fails | Can't be told from the handed set, which has no git history. The checks log counts 2 commits |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| D1: a deploy event for a repo with a train, a merge for any other | `dora`, `byDeploy`, `byMerge` | holds (run) |
| D2: lead time to the first good deploy that holds the change | `byDeploy` | does not hold for a change merged before the period (F2), nor after a rollback of the first deploy on record (F6) |
| D3: failure rate; "never 0%" while no item says so | `repaired`, `dora` | holds with no `repairs` at all; not when the only one is a bad record (F3) |
| D4: time to restore | `byDeploy`, `repaired` | holds: two failures in a row each run to the next good deploy; two repairs of one change take the last; a repair of a repair counts both (run) |
| D5: rework | `appetite.measure`, `work.print` | holds, but a split item depends on an unwritten phrase (F4) |
| D6: a stop whose next review says that a finding was fixed | `stops` | **does not hold on the factory's own reviews** (F1) |
| D7: what isn't known is counted and named under the table | `work.print`, `Run` | does not hold for F2 and F3 |
| D7: GitHub, the config or the deploy records unreadable: no number, exit 3 | `changes`, `TestRefusals` | holds (tests run) |
| D8: repos are never added up | `Run` | holds |
| `dora` prints no private text on stdout | `keys.print`, `work.print` | holds by reading: numbers, repo and environment names. A record's error goes to stderr, with paths |
| Page boundary; both ends of the period included | `changes`, `period.has` | holds (run) |
| `internal/appetite` and `internal/train` unharmed | `NextPR`, `Between`, `MainSince` | holds: appetite's tests pass in my run, train's in the gate log. `Reopened` no longer counts "planned PR N", which also corrects `appetite item` |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | `dora` prints D1 to D6 from real records | `docs/work/12/live.log` | printed; the gate precision printed is not reliable (F1) |
| 2 | What can't be measured is in the output | F2, F3 | no |
| 3 | `corrections` and the skill, run once on real records | The PR body says `corrections` ran. Nothing in the handed set shows a run of the skill | not shown |
| D | Documents: `--help`, ADOPTING §9, `standards/artifacts.md`, the manifest template, `stages/spec.md`, `skills/README.md` | all in the diff; mismatches in F4, F10 and F11 | mostly |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no keys |
| L2 A PR claim without a link to its source | no | claims link a file, or say why there is none |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | time and GitHub are injected; no goroutine added |
| L5 Terraform | no | none in the diff |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | other | **Findings of two reviews are matched by id alone, and the factory's reviews use the ids again for new findings.** Gate precision then says that a stop led to no fix when it did, and `corrections` loses findings. Details below. | Run on the reviews in `docs/work/`; `stops` and `corrections` in `internal/metrics/work.go` | open |
| F2 | important | other | **A change merged before the period and deployed inside it is left out of the lead time, and nothing says so.** `byDeploy` looks only at changes merged in the period. The ones that waited longest for a deploy are the ones dropped, so the lead time of a repo that deploys rarely reads too short. Run: one deploy ships a change 37 days after its first commit and another 2 hours after; the output is "median 2 h 00 min, over 1" and "1 of the 1 merged changes have one". | Probe `TestRevMergedBefore`; `dora` passes `in` to `byDeploy` | open |
| F3 | important | fail-open | **A record that can't be read leaves no trace in the table that is posted.** Its name goes to stderr only. `--help` says what can't be measured "is counted and named under each table", and D7 says the same. (a) Two finished items, one sent back and repairing a change: "1 of 2 (50%)" sent back, failure rate "1 of 2 (50%)". Spoil that item's manifest: "0 of 1 (0%)" and "not known: no item says what it repairs", with nothing under the table. (b) When the only `repairs:` names a pull request that never merged, the table says "Change failure rate: 0 of 1 (0%)" and "Items that do, over all time: 1". D3 says never 0%. A count of the records left out, with no names, would do for (a). | Probes `TestRevUnread`, `TestRevRepairs`; `Run`, and `unsaid` in `dora` | open |
| F4 | nice-to-have | docs-code-mismatch | **Whether a split item was sent back rests on a phrase that no document gives.** `NextPR` wants a reopen reason that starts "planned PR N". No stage, template or help text says to write it. The reason "PR 2 of the split plan" gives "1 of 1 (100%)" sent back. The `split (pr)` log row is the documented record. | Probe `TestRevUnread`; a search of the head tree | open |
| F5 | nice-to-have | other | **Review rounds are grouped by file name, which doesn't always match the pull request.** (a) #141: the last pull request's round 1 is `review-pr199-1.md` and its round 2 is `review.md`, so that stop is "not known" though its next review is there. (b) #209: `review-1.md` is PR 1's and `review.md` is PR 3's, taken as two rounds of one. (c) `review.md` and `review-pr2-2.md` with the same text count as two stops. (d) So does a last review kept twice with one line changed, and the first copy is then judged by the second: "1 of 2 (50%)" where 1 of 1 is right. (c) and (d) are made inputs. | Probe `TestRevReviews`; `docs/work/141`, `docs/work/209` | open |
| F6 | nice-to-have | other | **Two edges of a train's first deploy on record.** (a) It is followed by a deploy of an older commit, then the newer one again: a change live after 2 hours gets a lead time of 10.1 days, because what the first deploy held is never marked as seen. (b) A change merged before that deploy but not in its commit, and never deployed, is counted as "when they were first deployed isn't known". | Probes `TestRevRollbackBeforeFirst`, `TestRevEvents` | open |
| F7 | nice-to-have | other | **One `repairs:` anywhere, at any time, turns "not known" into a rate for every period.** A repair of a change from before the period gives "0 of 1 (0%)" for this one. The note under the table gives the all-time count, so it can be seen, but merges from before the key existed read as good. | Probe `TestRevRepairs`; `unsaid` in `dora` | open |
| F8 | nice-to-have | other | **"on 2 of 1 days".** The period is N times 24 hours and the days are calendar days, so N+1 dates can be counted. | Probe `TestRevDays` | open |
| F9 | nice-to-have | other | **An item closed as `wont-do` still counts as a repair that hasn't merged.** The change reads "not restored" for good, even when another item repaired it. | Probe `TestRevRepairs` | open |
| F10 | nice-to-have | docs-code-mismatch | **Things left out, or wrongly named, without a word.** (a) A review file whose name doesn't fit the pattern is skipped (`review-attempt-3.md`, `review-pr2-1-old.md`), and so is one in a subfolder (`docs/work/149/prep/`). (b) "Finished items" leaves out items closed any other way than `completed`, and those with no execute stage; `--help` doesn't say so. (c) An item with one bad review is reported as "not counted", yet it is in the rework numbers. | Probes `TestRevReviews`, `TestRevUnread`; `readReviews`, `work.item` | open |
| F11 | nice-to-have | docs-code-mismatch | **Pointers that don't lead there.** (a) The skill's step 4 sends the reader to "the review lens in `stages/review.md`"; the lenses are in `standards/review-lenses.md`. (b) The same step asks for "proposals made before" and names no place that keeps them. (c) `scripts/tests/metrics.test.sh` gives its usage as `scripts/tests/train.test.sh`. | `skills/retrospective/SKILL.md`; the test's header | open |

**F1 in detail.** I ran the command on the 76 review files committed under `docs/work/`, each item with a bare manifest. It says 18 of 29 stops (62%) led to a fix. In all 11 of the others, the "same" finding in the next review is a new one with the old number. For 10 of the 11, the next review's own text says that one or more of the earlier findings was fixed:

- #141 (`review-pr194-1`, `review-pr195-1`, `review-pr196-1`), #146, #192 (review 1), #197 (reviews 1 and 2), #201, #207, #212.
- Example, #201: review 2 says "F1 important fail-open: fixed for rebase and bisect" and "F2 important: fixed", then lists its own new F1 and F2 as open. The command counts a stop that led to no fix.
- The eleventh is #192 review 2; the last review there also uses F1 for another finding, and I found no line in it that settles the old one.

It errs the other way too: a new finding marked `fixed` under an old number would confirm a stop. I saw no case.

`corrections` has the same fault. A later finding with the same id and kind is dropped: #192 review 3 F1, #197 review 2 F1, #201 review 2 F1 and F2, #141 `pr194-2` F1. An earlier one that was fixed is listed as open with the later one's status. The retrospective counts from this list.

The published 16 of 21 (76%) and 52 of 67 (78%) in `docs/work/12/live.log` come from the work folders, which I didn't see, so I can't say how far off they are. The tests don't catch this, because every fixture keeps one id for one finding. A same id with another kind or severity is a cheap sign but not enough: #197 and #201 reuse the kind as well.

No critical findings. No safety finding: nothing here loses data, leaks a secret, destroys anything or gets around a guard.

## Read scope

Only the handed set.

## What I ran, and what I read

- **Run**, in the pinned Go container on a copy of `head/`: the tests of `internal/metrics`, `internal/appetite`, `internal/skilleval` and `internal/skillcheck` (pass); my probe tests named above; `scripts/tests/metrics.test.sh` (2 passed). `scripts/tests/artifact-check.test.sh` can't run in a copy with no built binary, so I rely on the gate log for it.
- **Read:** the gate log (PASS on the head) and the CI results (6 passed); F11, and the claims marked "by reading". I didn't run `gh`, so the GraphQL query itself is checked only by `live.log`.

## Raise the bar (not blocking)

- `--help` says both commands only read. `dora` also fetches, which moves the clone's `origin/main`.
- Have reviews keep a finding's id for good, or record in the frontmatter which earlier findings are fixed. Then F1 has a record to read.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings
- [ ] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 1 of the pull request for #12. |
