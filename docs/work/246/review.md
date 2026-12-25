---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#246
created: 2026-12-25
attempt: 1
verdict: pass
safety: [F1]
findings:
  - {id: F1, severity: important, kind: fail-open, status: deferred}
  - {id: F2, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 246: review against the ticket

**Spec source:** issue #246. **Diff:** PR #247, `main...e25133b868f6feed89517f521f9c71aeae446742`.
**Reviewer:** a fresh-context Claude subagent, 2026-12-25, given the spec, the PR body, the diff, the head's tree and the check logs. **Attempt:** 1

**Verdict in short:** the fix is right, and all four Done when items hold. F1 is a gap `main` already has in the same check, outside the four items. By the rule "a gap already on `main` doesn't block" it doesn't fail this pull request. It is a safety finding by the spec's own words, so `scripts/merge-eligible.sh` refuses the merge while F1 isn't fixed. Fixing it here, or landing without it, is a decision for the coordinator and Alexis.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Short form: problem, done when, decision, scope and class. The live check and red-then-green stand in for a test plan. No measurement plan; none is needed for a fix this size |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Yes, two rows, both decided |
| Definition of done: each item tagged and naming an artifact; Documents row present | Four testable items, not tagged. The one document is named in item 4 (`factory run --help`) |

**Grade:** usable as is.

## Diff stat

No context packet was handed over, so the comparison is with the spec's scope.

| Area | Files | Inside the predicted set? |
|---|---|---|
| The fix and the help | `internal/run/run.go`, `internal/run/cmd.go` | yes |
| Tests | `internal/run/parked246_test.go`, `scripts/tests/run-parked.test.sh` | yes |
| Pin | `factory.yaml` (0.35.1 to 0.35.2) | yes, a Go change needs it |
| Evidence | `docs/work/246/red-1.log`, `docs/work/246/green-1.log` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `ee36fe8` | `docs/work/246/red-1.log`: both cases of `TestUnreadableDiffNeverMerges` fail; the live suite passes 10 of 21 | yes: its parent is `e9f5af0`, it holds only the tests and the log, and `e25133b` is its child |

I ran the new Go tests on `e9f5af0`'s code: the same two cases fail, and all 15 cases of `TestParkIsTheItemsLastStep` pass, as the PR body says. I did not re-run the live suite on the old code.

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| On `main`, `d9` returned `park`'s nil, and both callers went on | `internal/run/run.go` at `e9f5af0` (`d9`) | holds |
| `d9` now returns `errParked`, and the item ends | `internal/run/run.go` (`d9`, and its two callers in `item`, which return any error) | holds |
| The run goes on to the next item | `run` stops only on a `stopError`; `errParked` is not one | holds |
| A park that itself fails still stops the line | `d9` returns `park`'s `stopError` | holds in the code; no test (F2) |
| `d9` was the only park the item survived | Every other `l.park` call in `item` is a `return`, except the one after a successful merge, which ends as `merged` | holds |
| The third live case: parked twice on the old code, and a later step stopped the merge | `docs/work/246/red-1.log` (2 comments, no merge) | holds |
| The live suite runs in the gate | the gate-check log for `e25133b`: `run-parked: 21 of 21 checks passed`, and PASS for the whole gate | holds |
| CI and native macOS are green on the head | check results for `e25133b`: `go`, `lint`, `pin-bump`, `test-linux`, `test-macos` and `gitleaks` passed; native `go test -race` PASS | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | An unreadable diff parks the item and ends it, after execute and at review; the next item runs | `TestUnreadableDiffNeverMerges`, both cases. Making either caller ignore `errParked`, returning nil again, stopping the whole run instead, or not posting the park each made it fail | yes |
| 2 | No item is both parked at a gate and merged, tested for each way to park before a merge | `TestParkIsTheItemsLastStep` (15 ways) and the test above (`d9`, 2 places). See the mutation note below | yes |
| 3 | A live check in the gate, with real git, and the readable fixture merges | `scripts/tests/run-parked.test.sh`: 21 of 21 when I ran it with a `bin/factory` built from the head. Two cases make a named git read fail through a wrapper; the third (no common history) fails in real git with no help | yes |
| 4 | Red, then green; the help says what an unreadable diff does | The two commits; `internal/run/cmd.go`, the Stop-the-line paragraph | yes |
| D | Documents: `factory run --help` | `internal/run/cmd.go`; it matches the code | yes |

**Mutation note for item 2.** `item` has 17 `return out, l.park(…)` sites. I made each one, alone, carry on after its park:

- 14 made the new tests fail.
- "Another session id" passed the new tests, because the next check stops the line, so nothing followed the park. `TestLoopResumeFallback` fails on it.
- The other two are not parks before a merge: the park of a run with no `--agent-merge`, and the park after a merge whose manifest can't be advanced.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | No key values in the diff |
| L2 A PR claim without a link to its source | no | Each claim has a link, or, for the gate and native macOS runs, a stated "no link" with its reason. The linked commits and files exist |
| L3 Reading outside the handed set | listed, no hit | See Read scope; F1 and the verdict rest on the handed set |
| L4 Go that breaks a rule of the Go skill | no | `errParked` is unexported and compared nowhere, which is fine: any error that isn't a `stopError` ends only the item. The new tests check what may follow a park, not a fixed call order (G-TEST-1), and use a fake (G-TEST-5) |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important, safety | fail-open | **The D9 check misreads a path that git quotes, and calls the diff clean.** Git prints a path with a non-ASCII character as `"t/\303\251_test.go"`, in quotes. `touched` then misses a deleted or renamed-away test whose name ends in `_test.go` (the closing quote hides the ending) and a change under `.github/workflows/` (the opening quote hides the start). The item goes on to the merge. The new comment on `d9`, "Nil means only that the diff was read and is clean", isn't true there | `internal/run/exec.go` (`ChecksTouched`, `touched`). Run live on a copy of the new suite: the branch deletes `t/é_test.go`, and the item is reviewed and reported `merged`; the same branch with `t/a_test.go` stops the line. The workflow and rename cases: `touched` called directly, no hit | Deferred: `internal/run/exec.go` is the same on `main`, so nothing gets worse (`stages/review.md`, **Never worse than `main`**). Fix: read the names with `-z`, as `reviewCommitOnly` in the same file does, and refuse a shape it doesn't know (class K1) |
| F2 | nice-to-have | test-gap | No test holds "a park that itself fails still stops the line" for the new branch in `d9`. With that error dropped, the item isn't recorded as parked, and the run goes on. Nothing merges | `internal/run/run.go` (`d9`, `perr`). With the error swallowed, all of `./internal/run` still passes | Open, not blocking |

**Why F1 is in the safety list.** The spec says a finding that lets an unchecked diff merge is a safety finding, and the standing rules name input that is read wrongly. An honest mistake is enough to reach it, so it is in the class `mistakes`. Against that: the check is documented as a heuristic, no path in the head's tree has a non-ASCII name, and my reproduction is a fixture, not a real factory item.

No critical findings, and no important finding that this pull request causes.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Issue #244, linked from the PR body | To see whether F1 was already filed; it isn't | no |
| Commits `ee36fe8` and `e25133b`, and PR #247's head and base, on GitHub | To resolve the PR body's links and the commit order | the red-first row only |
| The repo at `e9f5af0` on GitHub | To run the new Go tests on the old code, and to compare `internal/run/exec.go` with `main` | the red-first row, and F1's "the same on `main`" (the diff, which doesn't touch the file, shows it too) |

## Raise the bar (not blocking)

- `touched` looks for `/tests/`, so a file deleted from a `tests/` folder at the repo's root isn't counted. `main` does the same.
- After a merge that worked, a manifest that can't be advanced leaves the item reported as `parked`, not `merged`. The reason does say "merged, but". `main` does the same, and the spec covers only parks before a merge.
- `TestParkIsTheItemsLastStep` doesn't check why the item was parked, so a case could drift to another park unseen. Today each case reaches its own.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings (F1 is deferred, and is in the safety list)
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-25 | Review attempt 1 of PR #247 against #246. |
