---
type: spec
schema_version: 1
work_item: ae-lexs/ai-software-factory#11
created: 2026-12-27
---

# Spec: appetite against actual (factory#11)

## Outcome

- `scripts/appetite.sh item OWNER/REPO#N` prints one item's appetite against its actual time, by stage.
- When an item goes to `done`, that text is posted as a comment on its issue and on its pull request.
- `scripts/appetite.sh report [OWNER/REPO...]` gives the forecast's accuracy over every closed item, and accounts for each one it can't score.

## What is measured

| Term | Definition | Source |
|---|---|---|
| Actual | The time a session held the item: from each claim to its release, or to a stale claim's clearing by a person. A claim still open when the item closes ends with its last stage | The manifest's log rows, which `claim.sh` writes |
| Actual by stage | That time, inside each stage's visits | The same rows, and `entered` and `left` |
| Elapsed | From the first claim to the close | The same |
| Appetite in hours | half day = 4 h, 1 day = 8 h, 2 days = 16 h | This spec (D2) |
| Hit | The appetite is the smallest size the actual fits in | — |
| Within | The actual is no more than the appetite | — |

## Decisions (delegated; each can be reversed)

| # | Decision | Why | Rejected |
|---|---|---|---|
| D1 | Actual is time held, and elapsed stands beside it | An appetite is a budget of work. Stage times are wall clock: one item's context holds a 13-day wait in the backlog | Elapsed: it measures the queue. Stage times alone: the same |
| D2 | A day is 8 hours | An appetite says "day" the way a person's working day is meant. The hours are printed with every result, so another reading is a division away | 24 hours: nothing would ever be over |
| D3 | Nothing new is stored in the manifest | The appetite, the stage times and the claims are all there. A stored result can disagree with them | An `actual` field: a second copy, and a migration of 190 closed manifests |
| D4 | Every closed item is in exactly one row: scored, or not scored with the reason | "Accuracy over every closed item" is only true if the ones left out are counted | A silent filter |
| D5 | Closed without being built (`wont-do`, `duplicate`, `merged` into another) isn't scored | There is no work to compare | Counting them as zero |
| D6 | A comment that can't be posted never holds the close: it is logged, with the command that posts it again. So is one that is owed because the mirror was deferred or failed | The measurement is worth less than the close | Failing the close |

## Known limits

- The median is the usual one. The 90th percentile is the nearest rank: an item's own value.
- `post` doesn't look for an earlier comment: run twice, it posts twice. It posts on one place at a time, so a comment that failed can be posted alone.
- A line of the manifest's body that begins like a log row and isn't one makes the item unreadable, as it does for `factory metrics`. It is named.
- Time held includes waits inside a claim: for a check, a review, or an answer. A claim left behind by a dead session counts until someone cleared it.
- Older items have no appetite or no claim. They are counted as not scored.
- The two hit rates say how well sizes are chosen. They don't say why.

## Refusals (K1)

A closed manifest that can't be read, a stage time or a claim that isn't a time, a release with no claim, or an appetite or a `closed_as` the schema lacks, times that overlap or go back, time held outside every stage, or a manifest in another item's folder: the item is named and the report exits 1, after printing what it could. `item` refuses.

## Test plan

| Test | Proves |
|---|---|
| Claims across stages, a stale claim, a claim still open at the close, a reopened stage | The arithmetic |
| Each row of "not scored", and the total | Every closed item is counted once |
| A cut manifest, a bad time, a release with no claim | Refused, named, the rest still shown |
| `advance … done` with a stub tracker: the comment, the PR's comment, a failed comment | Posted once; the close stands |
| The comment passes `public-artifact-check.sh` | Nothing private in it |
| Over the real manifests, read only | The numbers in the closing comment |

## Definition of done

- The script, its tests and the stage contract's line. Red, then green.
- The report over every closed item, posted as #11's closing evidence.
- #11's own closing comment shows its appetite against its actual.

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | After review 1: what is refused, the median, an owed comment, `post` on one place at a time. |
| 2026-12-27 | Created. |
