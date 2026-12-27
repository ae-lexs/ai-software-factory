---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#12
created: 2026-12-27
attempt: 2
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: other, status: open}
  - {id: F2, severity: important, kind: other, status: fixed}
  - {id: F3, severity: important, kind: fail-open, status: fixed}
  - {id: F4, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F5, severity: nice-to-have, kind: other, status: open}
  - {id: F6, severity: nice-to-have, kind: other, status: fixed}
  - {id: F7, severity: nice-to-have, kind: other, status: fixed}
  - {id: F8, severity: nice-to-have, kind: other, status: fixed}
  - {id: F9, severity: nice-to-have, kind: other, status: fixed}
  - {id: F10, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F11, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: N1, severity: nice-to-have, kind: other, status: open}
  - {id: N2, severity: nice-to-have, kind: other, status: open}
  - {id: N3, severity: nice-to-have, kind: other, status: open}
  - {id: N4, severity: nice-to-have, kind: other, status: open}
  - {id: N5, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: N6, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 12: review against the ticket

**Spec source:** issue #12, as `spec.md` in the handed set. **Diff:** the pull request for #12, `main...f53e14fb8d8277daf9dc5f23bb50530a82bf669f`.
**Reviewer:** fresh-context Claude agent, 2026-12-27, given the handed set only (spec, PR body, diff, head tree, checks, review 1, the diff since review 1). **Attempt:** 2

**In short:** nothing critical, no safety finding, and `main` is not worse for any open finding. The verdict is `fail` because the important F1 is only partly fixed: the large error is gone, a smaller one the other way is left, and it shows on a real record.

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
| not named in the handed set | `docs/work/12/red-1.log` (attempt 1); `docs/work/12/red-2.log` (attempt 2): eight tests fail against attempt 1's code | Can't be told from the handed set, which has no git history. Two expected values differ between `red-2.log` and the head's tests (18.7 against 18.8 days; 1 and 3 against 2 and 2 stops). By hand, the head's values are the right ones |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| D1: a deploy event for a repo with a train, a merge for any other | `dora`, `byDeploy`, `byMerge` | holds (run) |
| D2: lead time to the first good deploy that holds the change, whenever it merged | `byDeploy` | holds (run), but not for a pull request merged with a merge commit (N4) |
| D3: failure rate "at least", "not known" when no item says so, never 0% | `dora`, `repaired` | holds (run); a dropped repair is read as nobody having said (N2) |
| D4: time to restore | `byDeploy`, `repaired` | holds (run): two failures in a row, a repair of a repair, two repairs of one change. See N3 |
| D5: rework; a split item's next planned pull request isn't sent back | `appetite.measure`, `NextPR`, `work.print` | holds (run); the phrase is documented now |
| D6: stops whose next review says that a finding was fixed, "at least" | `stops`, `settled` | the label is not always true (F1) |
| D7: what isn't known is counted under the table; a record that can't be read too | `dora`, `work.print`, `unread` | holds for `dora`; gaps in F10 and N6 |
| D7: GitHub, the config or the deploy records unreadable: no number, exit 3 | `changes`, `TestRefusals` | holds (tests run) |
| D8: repos are never added up | `Run` | holds |
| `dora` prints no private text on stdout | `keys.print`, `work.print` | holds by reading: numbers, repo and environment names |
| Both ends of the period, equal times, a commit deployed twice, a deploy of an older commit | `period.has`, `byDeploy` | holds (run, against numbers worked out by hand) |
| `internal/appetite`, `internal/train` and `cmd/factory` unharmed | `NextPR`, `Between`, `MainSince` | holds: their tests pass in my run |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | `dora` prints D1 to D6 from real records | `docs/work/12/live.log`, both repos | yes, with F1 on gate precision |
| 2 | What can't be measured is in the output | runs below | mostly (F10, N2, N4) |
| 3 | `corrections` and the skill, run once on real records | The PR body says `corrections` ran. Nothing says that the skill did | half shown (N5) |
| D | Documents: `--help`, ADOPTING §9, `standards/artifacts.md`, the manifest template, `stages/spec.md`, `skills/README.md` | all in the diff; they match the code but for F1, F10 and N6 | mostly |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no keys |
| L2 A PR claim without a link to its source | no | claims link a file, or say why there is none. N5 is about something the body leaves out |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | time and GitHub are injected; no goroutine added |
| L5 Terraform | no | none in the diff |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | other | **Partly fixed. An id open in the next review is no longer read as "not fixed", which was the large error. Findings are still matched by id alone when the next review says `fixed` or `deferred`.** So a stop can count as having led to a fix because of another finding, and "at least" isn't always a floor. `corrections` then also drops the later finding without a word. It happens on a real record, #215. Details below. | Run on the reviews in `docs/work/`; `settled`, `stops` and the skip in `corrections` | open |
| F2 | important | other | A change merged before the period and deployed in it was left out of the lead time. | Now counted: `TestLeadTimeEdges` passes, and the note under the table splits the period's merges | fixed |
| F3 | important | fail-open | A record that can't be read left no trace in the table. | Run: the count is under `dora`'s table, and a lone bad `repairs:` gives "not known", not 0% | fixed |
| F4 | nice-to-have | docs-code-mismatch | The phrase that marks a split item's next pull request was in no document. | Now in `templates/manifest.md` and `--help`. Another wording still counts as sent back, as documented | fixed |
| F5 | nice-to-have | other | **Partly fixed. Review rounds are grouped by file name.** (d) is fixed when the reviews state their attempt (else N1). Still so: (a) #141's round 1 is `review-pr199-1.md` and its round 2 is `review.md`, so the stop has no next review; `--help` says this. (b) Two pull requests of one item under plain names are paired as rounds of one: #209 (PRs #235 and #239), #215 (#216 and #217), #218 (#219, #226, #227), #222 (#223, #224, #225). `--help` doesn't say this, and it causes F1's real case. (c) `review-pr1-1.md` and `review.md` with the same findings count as two stops. | Run on `docs/work/`, and on made files for (c) | open |
| F6 | nice-to-have | other | Two edges of a train's first deploy on record. | Run: a rollback of the first deploy starts nothing again; a change never deployed is counted as not deployed | fixed |
| F7 | nice-to-have | other | One `repairs:` turned "not known" into a rate for every period. | `TestSaidUnderTheTable`: a repair of an older change leaves this period "not known" | fixed |
| F8 | nice-to-have | other | "on 2 of 1 days". | Run with `--days 1`: "on 1 days"; the "of N" is gone | fixed |
| F9 | nice-to-have | other | An item closed as `wont-do` kept a change "not restored". | Run: it no longer does. The way it was fixed brings N2 | fixed |
| F10 | nice-to-have | docs-code-mismatch | **Partly fixed.** Review files with an odd name are counted, `--help` defines "finished", and a bad review is named as the record left out. Still so: a review in a subfolder is skipped and nothing says so (`docs/work/149/prep/` holds two review files). The PR body calls F10 fixed. | Run: a stop in `prep/review-1.md` appears in no number and no count | open |
| F11 | nice-to-have | docs-code-mismatch | Pointers that didn't lead there. | Read: the skill's step 4 and the test's header | fixed |
| N1 | nice-to-have | other | **The new test for "the same review kept twice" errs both ways.** (a) It compares the attempt number. Reviews with a findings list but no `attempt:` (those of 2026-12-12 to 2026-12-22) get different numbers from `review-1.md` and `review.md`, so an exact copy counts as a second stop, and the first then has "a later review". Attempt 1's code took exact copies as one. (b) Two different reviews that both say attempt 1, as two pull requests of a split item do when reviewed by hand, become one when their ids, severities and kinds are equal: the second is dropped without a word. `docs/work/` holds no instance of either; the code's own comment says that copies are common in the work folders. | Run: (a) "over 2" where 1 is right; (b) "over 1" where 2 is right; `same`, `readReviews` | open |
| N2 | nice-to-have | other | **A repair that was dropped takes the failure with it, and the output says nobody spoke.** An item that says `repairs: o/app#8` and is closed as `wont-do`, `merged` or `duplicate` is ignored. The table then says "not known: no item says that it repairs one of these" and "Items that do, over all time: 0". One does. The change was still broken, and D3 counts what an item says it repairs. For `merged` the work went on in another item, which may not carry the key. | Run with `wont-do` and `merged`; `work.item` | open |
| N3 | nice-to-have | other | **A finished repair whose pull request can't be read from its manifest reads as "not restored: 1" for good.** So do `pr: null`, another letter case in the owner's name, and a slash at the end; the schema takes any text in `pr`. Nothing under the table or on stderr says that the time is missing. | Run, three forms; `work.item`, `repaired` | open |
| N4 | nice-to-have | other | **With a deploy train, a pull request merged with a merge commit has no lead time, and the note gives a wrong reason.** `git rev-list` with paths leaves such commits out. The change is counted as "touch nothing a deploy takes, or aren't deployed" though it was deployed. The factory allows squash merges only, so this is for a repo that adopts it. | Run: 3 changes deployed, "over 2 changes"; `Between` | open |
| N5 | nice-to-have | claim-without-proof | **Nothing shows that the skill was run on real records**, which item 3 of the definition of done asks for. The PR body speaks of `corrections` only. Review 1 noted it in its table. | PR body, `live.log` | open |
| N6 | nice-to-have | docs-code-mismatch | **"What can't be read" isn't counted everywhere `--help` says.** (a) "Counted under each table, and what can't be read too": `corrections` counts it nowhere on stdout; only stderr and exit 1 tell. (b) "Review files with another name" are counted from all time, beside a count of the period only. | Run: a review with a bad date, and an odd name dated 2025 | open |

**F1 in detail.** I ran the code on the 77 review files committed under `docs/work/`, each item with a bare manifest: 47 stops, 18 known to have led to a fix, 14 with no later review.

- **What is fixed.** The stops that review 1 listed no longer count as "led to no fix". They are "one that doesn't say".
- **What is left.** For #215, `review-1.md` is about PR #216 and `review.md` about PR #217. Review 1's F1 is an unsourced claim in the PR body. The other review's F1 is a path check that let paths through, and is `fixed`. The stop counts as having led to a fix, so 18 should be 17.
- **`corrections` loses two findings there.** The second review's F1 (`fail-open`) and F2 (`claim-without-proof`), both important, aren't listed. The first is skipped because review 1 has an F1. The second is skipped though review 1's F2 was nice-to-have and so isn't listed either. #216's F1 is listed as "fixed" on the word of #217's.
- **How often.** #215 is the only item where a settled id has another kind or severity than in the review before. The other 17 I didn't check one by one. Asking for the same kind and severity as well would close this case; reading the pull request's number from the review would close F5 (b) too.

No critical findings. No safety finding: nothing here loses data, leaks a secret, destroys anything or gets around a guard.

**Is `main` worse for an open finding?** No, for each of them:

| Finding | Is `main` worse? |
|---|---|
| F1, F5, F10, N1, N2, N3, N4, N6 | No. `main` has no such command and no such number, and nothing decides on these |
| N5 | No. It is about evidence |

The one change to what `main` prints is `appetite`'s "Sent back" count, which no longer counts a reason that starts "planned PR N". That is a correction, and no check reads it.

## Read scope

Only the handed set.

## What I ran, and what I read

- **Run**, in the pinned Go container on a copy of `head/`: the tests of `internal/metrics`, `internal/appetite`, `internal/train`, `internal/skillcheck`, `internal/skilleval` and `cmd/factory` (pass); my own probe tests for copies of reviews, repairs, deploys and the period's edges, with a set of eight deploys worked out by hand; the reviews in `docs/work/`; `scripts/tests/metrics.test.sh` (2 passed); the public-artifact check on the PR body with an empty deny list (clean).
- **Read:** the gate log (PASS on the head); the CI results (5 passed, `test-macos` not finished); the skill, which can be followed as written and stays a proposal; F11 and the claims marked "by reading". I didn't run `gh`, so the GraphQL query is checked only by `live.log`. The numbers of `live.log` come from work folders I didn't see.

## Raise the bar (not blocking)

- `--help` says that both commands only read. `dora` also fetches, which moves the clone's `origin/main`.
- Record the pull request's number in a review's frontmatter. Then rounds and ids have a key.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1 is open; the landing condition of attempt 2 allows it)
- [ ] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 2 of the pull request for #12. |
