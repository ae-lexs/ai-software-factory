---
type: spec
schema_version: 1
work_item: ae-lexs/ai-software-factory#12
created: 2026-12-27
---

# Spec: the four DORA keys, rework, gate precision, and a retrospective (factory#12)

## Problem

The factory says it makes delivery faster and safer, and nothing measures it. The records exist: manifests, reviews, deploy events, merged pull requests. Nobody adds them up. The same mistakes also come back, and nothing turns a repeated correction into a check.

## Context

- `internal/appetite` (#11) reads a manifest's stages, claims and close; `internal/train` (#266) reads the deploy events and the declared paths; `internal/iteration` (#139) reads a review's findings list.
- 167 commits reached the factory's `main` with no pull request before 2026-12-06. Most reviews from before 2026-12-10 have no findings list. Both are counted as not measured.

## Proposed solution

1. `scripts/metrics.sh dora [--days N] [OWNER/REPO...]`: per repo, over the last 28 days, the four keys, rework and gate precision. It only reads.
2. `scripts/metrics.sh corrections`: why items were sent back, and the critical and important findings by kind.
3. `skills/retrospective`: from that list to at most five proposed checks, each with a case it would have refused. Alexis approves each. It changes nothing itself.
4. One optional manifest key, `repairs: OWNER/REPO#PR`.

## Decision

| # | Question | Decided | Why |
|---|---|---|---|
| D1 | What is a deployment? | For a repo in `deploys.yaml`, a deploy event. For any other, a merge to `main` | [DORA](https://dora.dev/guides/dora-metrics-four-keys/) counts deployments to production. The pilot's only environment is dev. The factory has no deploy: what is on `main` is what runs |
| D2 | Lead time | From a pull request's first commit to the first good deploy that holds it and takes code from the paths it touches, over the changes first deployed in the period, whenever they merged; without a train, to its merge | DORA: "committed to version control to deployed in production". A squash merge drops the first commit, so it is read from GitHub |
| D3 | Change failure rate | A train: failed or stopped deploys over all. Any other: merges that a later item says it repairs, `repairs:` | Nothing on record says it today, and a guess from titles would be wrong. A gap the review found and left open isn't a failure: it was known at the merge. So it is a lower bound, "at least", and "not known" when no item says so: never 0% |
| D4 | Time to restore | Failed deploy to the next good one; or the merge to the last repair's merge | DORA now calls it failed deployment recovery time; the name here is the ticket's |
| D5 | Rework | Finished items sent back, and the share of held time in a stage's later visits | The manifest has both. A split item's next planned pull request isn't sent back: its reopen reason starts "planned PR <k>". DORA's own "deployment rework rate" is about unplanned deploys and is a different number |
| D6 | Gate precision | Review stops whose next review says that a finding that stopped it was fixed, as "at least" | No status says "the reviewer was wrong", so it measures that a stop led to a change. Reviews use finding ids again, so one still open in the next review may be a new one: it isn't read as "not fixed" (review 1, F1) |
| D7 | What isn't known | Counted under the table. A record that can't be read is counted there too, and named on stderr, exit 1. GitHub, the config or the deploy records unreadable: that repo prints no number, exit 3 | K1 |
| D8 | Repos | Each on its own, never added up | DORA: best for "one application or service at a time" |
| D9 | Operator time at gates, in the issue's text | Left out | The brief and MVP §2 don't list it, and no record says when a wait for Alexis starts |
| D10 | Retrospective | A script lists, a session groups, Alexis approves | Listing is mechanical. Saying that two findings are one mistake is a judgement |

`threat_class`: `mistakes`. Appetite: 2 days (16 h). One pull request.

## Test plan

Red first: `internal/metrics` against a real git repo, work folders and a stand-in for GitHub: each number by hand, with a page boundary, a failed deploy, a split item, a stop with no later review. Each refusal and each bad record has its case. `scripts/tests/metrics.test.sh` for the wrapper. The schema takes `repairs` and refuses one that isn't `OWNER/REPO#N`.

## Measurement plan

The first real numbers for both repos, in the closing comment. No target is set: DORA warns against a metric as a goal.

## Definition of done

1. `dora` prints each number of D1 to D6 for both repos from real records.
2. What can't be measured is in the output.
3. `corrections` and `skills/retrospective`, run once on real records.
4. Documents: `--help`, ADOPTING §9, `standards/artifacts.md`, the manifest template, `stages/spec.md`, `skills/README.md`.

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | D2, D3, D5, D6 and D7 after review 1 (F1 to F4). |
| 2026-12-27 | Created. A draft of the code, run on the real records, came before this spec and shaped D5 and D7; nothing of it was committed before the failing tests. |
