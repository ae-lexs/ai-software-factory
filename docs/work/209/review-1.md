---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#209
created: 2026-12-23
attempt: 1
verdict: pass
safety: []
findings: []
---

# Work item 209, PR 1 of 2: review against the ticket

**Spec source:** issue #209 and its split plan, as `spec.md` in the handed set. **Diff:** PR #235, `main...8077a0f`.
**Reviewer:** fresh-context Claude agent, 2026-12-23, given the handed set only (spec, PR body, diff, head tree, checks). **Attempt:** 1

Only PR 1 of the split plan is judged. The late fork and the day count are PR 2's scope, and their absence is not a finding.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, reproduction, done-when and decision are present for the item. PR 1's done-when is the split plan's three bullets. There is no separate test plan section. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Yes: the two-PR split is cited |
| Definition of done: each item names an artifact; Documents row present | PR 1's three items can be checked. No Documents row; PR 1 changes no behaviour |

**Grade:** usable as is for PR 1.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Test | `internal/procsweep/procsweep_test.go` | yes |
| Evidence | `docs/work/209/red-1.log` | yes |
| Pin | `factory.yaml` (0.32.0 to 0.32.1) | yes |

No file of the sweep itself changed.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `011543e` | `docs/work/209/red-1.log`: the unchanged test fails 1 of 40 with ids forced near 4242, and 1 of 40 near 4243; 0 of 80 away from them | Not checked from git (the handed set has no history). The failures were reproduced independently, below |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| The test, not the sweep, is nondeterministic | The old test names its bad record 4242 or 4243, and `orphan` returns a real process id. If they are equal, `os.Mkdir` fails before `Sweep` is called, or `record` overwrites the valid record with an old time, which `records` correctly refuses | holds; reproduced |
| The sweep gives the same result for the same input here | `records` in `procsweep.go`, `observe`, `update`, `inSpan` and `Sweep` in `tracker.go`: refusals depend only on the entry's name, type and time. The session's leader has already been reaped, and the start-time slack covers the whole-second ages of `ps` | holds, by reading |
| The two names can't be equal after the fix | `strconv.Itoa(sid + 1)` in both cases; the other entries (`abc`, `-5`, `012`, `1`, `0`) can't be an orphan's session id | holds |
| `sid + 1` can be the orphan's own sleep; this does no harm | The sleep's session is `sid`, and the sweep looks up sessions, not process ids. The forced run had orphan 4242 with sleep 4243 and passed | holds |
| The assertion is stricter | It wants `the record "<name>"`, where it wanted only the digits | holds |
| No timeout or wait changed; the sweep's code didn't change | `diff.patch` | holds |
| Same error as on CI | `red-1.log` quotes the CI line, and it matches the reproduced error. The job page was not opened | holds against the log |
| Whole suite passes on macOS with `-race` | `checks/`, the native macOS log for `8077a0f` | holds |
| 50 of 50 on macOS; 0 of 160 forced runs fail | Author's local runs, stated with "(no link: ...)" and their output. Not repeated on macOS; similar Linux runs are below | consistent |

### What the reviewer ran

All in the pinned `golang:1.26.11` image, on a copy of the head tree.

| Run | Result |
|---|---|
| Old test, process ids forced, 20 runs a case | 1 of 20 fails near 4242 (`mkdir …/4242: file exists`); 1 of 20 fails near 4243 ("a bad record stopped the sweep of the valid ones") |
| New test, the same forced ids, with the id logged | 0 of 40 fail; the orphan got 4242 and 4243, once each |
| New test, `-race`, 60 separate processes | 60 of 60 pass |
| Whole `internal/procsweep` package, `-race` | passes |
| Nine mutations of `procsweep.go`, against the old and the new test | both tests catch all nine |

The mutations: the "not a session id" refusal silenced; session 1 accepted; the name pattern dropped; the "not a regular file" refusal silenced; a folder accepted; the "older than the launch" refusal silenced; an old record accepted; the valid records dropped at the first bad one; the record's name left out of the "older" error.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Evidence whether the test or the sweep is nondeterministic, native and in the container | `red-1.log`, and the reproduction above | yes |
| 2 | The cause is fixed, not a timeout | `diff.patch` | yes |
| 3 | 50 of 50 native runs pass | PR body, author's local run; not repeated by the reviewer | yes, on the author's output |
| D | Documents: none | No behaviour changes | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types |
| L2 A PR claim without a link to its source | no | each checkable claim has a link, or "(no link: ...)" with its reason |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | the change removes a dependence on global state (G-TEST-4) |

Known failure classes K1 to K5: none repeated. K1's refusal cases are all still tested. K2 to K5 don't apply: the diff has no make, no step sequence and no artifact check.

**Never worse than `main`:** holds. No code outside the test changed, and no assertion is weaker.

## Findings

No findings.

## Read scope

Only the handed set.

## Raise the bar (not blocking)

- The two cases assert that the error names the record, not which refusal it was ("not a regular file", "older than the launch"). The old test had the same limit.
- `red-1.log` shortens the `docker run` line with `...`. The full line would let a reader repeat it by copying.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code (none named for PR 1)
- [ ] Head still green after this commit. When the handed set was built, `test-macos` was still queued on `8077a0f` and the other five checks had passed; the merge waits for it

## Changelog

| Date | Change |
|---|---|
| 2026-12-23 | Review attempt 1 of PR #235 against #209. |
