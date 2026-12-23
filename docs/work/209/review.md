---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#209
created: 2026-12-23
attempt: 1
verdict: pass
safety: []
findings:
  - {id: F1, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F2, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 209, PR 3 of 3: review against the ticket

**Spec source:** issue #209, its split plans and the day-count comment, as `spec.md` in the handed set. **Diff:** PR #239, `main...e5e84ec6be41756c0871a8e893d3d45f50e77985`.
**Reviewer:** fresh-context Claude agent, 2026-12-23, given the handed set only (spec, PR body, diff, head tree, earlier review, checks). **Attempt:** 1

Only PR 3 is judged: "The new split plan (comment, 2026-12-23): PR 3, the day count", read with "The day count (comment, 2026-12-19)". The late fork (the issue body's scope, PR 2) is not in this PR and its absence is not a finding.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | For PR 3: the problem and proposed fix are the 2026-12-19 comment (the finding linked at `43d7a27`); the done-when is PR 3's three bullets; the measurement plan says none in production. No separate test plan, but the done-when names the rows (`106752-00:00:00`, `999999-23:59:59`) and "red-then-green" |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | The 3-PR split is Alexis's, linked inline (issuecomment-8005130877); the Decision table still lists only the 2-PR split. Nothing left for a human |
| Definition of done: each item tagged and naming an artifact; Documents row present | Each bullet can be checked against `parseEtime`, `etimeRE` and the tests. No Documents row. The PR body states no document describes the age bounds; checked: `head/docs/design/DESIGN.md` and `head/cmd/` don't mention `etime` or the elapsed-time format |

**Grade:** usable as is for PR 3 (the missing Documents row is covered by the check above; it raises no decision).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Code | `internal/procsweep/procsweep.go` (`etimeRE` comment, `maxAge`, `parseEtime`) | yes |
| Test | `internal/procsweep/procsweep_test.go` (four `TestParseEtime` rows, one `TestParsePS` row) | yes |
| Evidence | `docs/work/209/red-3.log` | yes |
| Pin | `factory.yaml` (0.33.0 to 0.33.1; no other file in `head/` carries the pin except old review records) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `60c24bd` | `docs/work/209/red-3.log` (identical to `checks/red-3.log`): three `TestParseEtime` refusal rows read as negative ages with no error, and `parsePS("  712 200000-00:00:00")` returns no error | Not checked from git (the handed set has no history). Reproduced independently: `head/` with only `procsweep.go` reverted to `main` (`git apply -R --include=internal/procsweep/procsweep.go diff.patch`) gives the same four failures, same values, same line numbers 425 and 461; the head passes |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| `parseEtime` refuses `106752-00:00:00` and `999999-23:59:59` | `procsweep.go` `parseEtime`: `age > maxAge` returns an error; test rows in `TestParseEtime`'s refusal list | holds; reproduced |
| The error names the raw value | `fmt.Errorf("elapsed time %q is longer than ...", s, maxAge)`; the refusal loop checks the error contains the input; the `parsePS` row checks `"200000-00:00:00"` and `can't read the ps line` | holds |
| An age the old code read correctly reads the same | Probe (below): for every day count 0 to 999,999 with the tails `00:00:00`, `23:47:16`, `23:47:17` and `23:59:59` (4,000,000 inputs), every value the head accepts equals `main`'s reading, and no value `main` refused is accepted. The boundary `106751-23:47:16` is a test row that reads `2562047h47m16s` on both | holds |
| The boundary is exact | `maxAge = MaxInt64 / time.Second = 9223372036` s; `9223372036 * 1e9 <= MaxInt64` and the next whole second is not; non-day forms top out at `999999:59:59` (3.6e9 s), below it; the `int64` sum of six-digit parts is at most about 8.7e10 | holds |
| The `etimeRE` comment is corrected | `procsweep.go`: "so its seconds can't overflow an int64. Six digits of days can still be more than a time.Duration holds" | holds |
| Never worse than `main` | The diff only adds a refusal after the existing checks; the probe shows no accepted input reads differently | holds |
| Red-then-green, normal gate | `checks/gate-e5e84ec...log`: `gate-check: PASS e5e84ec...` (test, lint 0 issues, go, scan); `checks/native-macos-e5e84ec...log`: `go test -race -count=1 ./...`, `internal/procsweep` ok | holds |

### What the reviewer ran

In `out/src` (a copy of `head/`), native Go 1.26 toolchain, `GOTOOLCHAIN=local`:

- `go test -count=1 ./internal/procsweep/`: ok on the head.
- The red reproduction above, in `out/red`.
- A probe test (kept as `out/probe_test.go.txt`) with `main`'s `parseEtime` copied from the diff's minus side, comparing the two on the boundary and the 4,000,000 inputs above. Output excerpt:
  - `106751-23:47:16  main=2562047h47m16s  head=2562047h47m16s`
  - `106751-23:47:17  main=-2562047h47m16.709551616s  head=error naming the value`
  - `213504-00:00:00  main=25m26.290448384s  head=error naming the value`
  - `999999-23:59:59  main=-1620477h52m49.54775808s  head=error`
  - `diffs 0`

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | `106752-00:00:00` and `999999-23:59:59` refused with an error naming the raw value; an age the old code read correctly reads the same | test rows; probe | yes |
| 2 | The `etimeRE` comment is corrected | diff of `procsweep.go` | yes |
| 3 | Red-then-green, the normal gate, one fresh review, the landing and no-regression rules | `red-3.log`, gate log, this review | yes |
| D | Documents: none named. `parseEtime`'s doc comment is updated in the diff; one clause of it is inaccurate (F1) | `procsweep.go` | yes, with F1 |

Public artifacts: `scripts/public-artifact-check.sh pr-body.md` with `deny.txt`: clean (17 patterns). ADR amendments: the diff touches no ADR (by reading the diff; the script needs git history the handed set doesn't have).

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | each claim links #192 review F1, the split-plan comment, or the red commit and log; the local runs carry `(no link: ...)`, and their logs are in `checks/`. One claim is inaccurate rather than unlinked (F1) |
| L3 Reading outside the handed set | no | Only the handed set |
| L4 Go skill | no | `parseEtime` stays one function with one added check (G-PHIL-1); the errors are new values, not wrapped (G-ERR-4); the tests assert behaviour (G-TEST-1); gofmt and lint pass in the gate |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | docs-code-mismatch | The overflow is described as always wrapping to a large negative age, but some day counts wrap to a small positive one that looks plausible. On `main`, `213503-23:47:16` read as `12m42s` and `213504-00:00:00` as `25m26s`; `999999-23:59:59` reads about 185 years back, not 290. Every instance: (a) `parseEtime`'s doc comment, "an age past maxAge, which would wrap to a negative one" (`internal/procsweep/procsweep.go`, line 263); (b) the PR body's first Summary bullet, "wrapped to a large negative age and dated the process about 290 years in the future"; (c) the same bullet gives the range as "106,752 to 999,999", but it starts at `106751-23:47:17` (its own red table lists that value). The code refuses all of them, so this is wording only. (The spec's "reads as a large negative age" is the source's wording, not this PR's.) | probe output above | open; (b) and (c) can be fixed in the PR body with no commit |
| F2 | nice-to-have | test-gap | No test row has a value that `main` read as a positive, plausible age, which is the worst form of the bug (it would date a process minutes old rather than in the future). All four new rows wrap to negative on `main`. A row such as `213504-00:00:00` would pin it. The fix covers it today because the check is on the exact `int64` sum | probe output above; `procsweep_test.go` refusal list | open |

No critical or important findings. No safety finding: the threat class is `mistakes`, and the diff only adds a refusal on input no `ps` the factory has seen produces.

## Read scope

Only the handed set.

## Raise the bar (not blocking)

- The new error, "elapsed time %q is longer than any age that can be read (9223372036 seconds)", could name the form the other errors use ("elapsed time %q: ...") and give the limit as `106751-23:47:16`, the form the reader just saw.
- The Decision table in the spec could gain a row for the 2026-12-23 split into 3 PRs, which is cited only in the section heading's text.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code (none named; the doc comment's one clause is F1, nice-to-have)
- [ ] Head still green after this commit: <check run link>

## Changelog

| Date | Change |
|---|---|
| 2026-12-23 | Review attempt 1 of PR #239 (PR 3 of 3) against #209. |
