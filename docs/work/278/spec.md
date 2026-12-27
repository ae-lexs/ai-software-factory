---
type: spec
schema_version: 1
work_item: ae-lexs/ai-software-factory#278
created: 2026-12-27
---

# Spec: a finding is the same one only when its id, kind and severity match (factory#278)

The issue body, made exact.

## Problem

`scripts/metrics.sh` decides that a review finding was fixed when the next review has the same id with the status `fixed` or `deferred`. Reviews sometimes use an id again for another finding, so this can be wrong ([review 2 of #12](https://github.com/ae-lexs/ai-software-factory/blob/9171f88/docs/work/12/review.md), F1, important). One case is known, #215: its two reviews are about two pull requests, and F1 is a different finding in each. `dora` counts that stop as having led to a fix, and `corrections` leaves out two important findings.

**A correction to the issue:** the number that `dora` prints today doesn't change with this fix. It reads the configured work root, which holds no review of #215; only `docs/work/` does. Counted by hand on `docs/work/`, the stops that led to a fix go from 19 to 18 of 48.

## Outcome

1. A finding is the same one only when its id, kind and severity all match, in `dora` and in `corrections`. #215 is a test case.
2. A review's pull request is read from its **Diff:** line. A review of another pull request is never the next round; the next one of the same pull request is. Where one of the two doesn't name its pull request, they are still paired, and the number of such stops is printed (F5).
3. Exact copies of a review count once, also with no `attempt` (N1 a). Reviews of two pull requests are never copies (N1 b).
4. Under the table: the repairs ignored because their item was dropped (N2), and the finished repairs whose own pull request isn't a merged one (N3).
5. Reviews in a subfolder are counted as not read (F10). `corrections` prints how many records can't be read, and a review with an odd name counts only for the period, when its date can be read (N6).

## Test plan

Red first, in `internal/metrics`: one test for each outcome, and #215's two reviews as they are on record (ids, severities, kinds, statuses and pull requests).

## Measurement plan

After the merge, on the real records: `scripts/metrics.sh dora` and `corrections` exit 0, and an independent count (another program, over the same files) gives the same number of stops and fixes.

## Decision

| Concern | Decided in | Status |
|---|---|---|
| Match on id, kind and severity | the issue, from review 2 of #12 | decided |
| Pairs with an unnamed pull request are kept and counted, not dropped | this spec: older reviews say "the pull request for #N", and dropping them would hide most of the record | decided |

## Definition of done

| # | Item | When | Artifact |
|---|---|---|---|
| 1 | Outcome 1 to 5 | pre-merge | `internal/metrics` and its tests |
| 2 | The real records agree with an independent count | production | the verify report |
| D | Documents: `factory metrics --help` | pre-merge | the diff |

`threat_class`: `mistakes`. Appetite: half day.

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Created from the issue. |
