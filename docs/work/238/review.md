---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#238
created: 2026-12-24
attempt: 1
verdict: pass
safety: []
findings:
  - {id: F1, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F2, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 238: review against the ticket

**Spec source:** issue #238, as `spec.md` in the handed set. **Diff:** PR #241, `main...ade6df070d76dd689be49481d7436a73bb6c7e63`.
**Reviewer:** fresh-context Claude agent, 2026-12-24, given the handed set only (spec, PR body, diff, head tree, checks; no earlier review). **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | A short follow-up issue, not the full ticket: problem with a real reproduction, "Done when", scope. No separate solution, decision or measurement section |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | No decision section; the scope section closes the open choices (no threshold, review 2's nice-to-haves stay out). Labels aren't in the handed set |
| Definition of done: each item tagged and naming an artifact; Documents row present | Five items, each checkable; documents are item 4 (the comment and the help). Not tagged |

**Grade:** usable as is for a half-day follow-up.

## Diff stat

No context packet was handed, so the files are compared with the spec.

| Area | Files | Inside the predicted set? |
|---|---|---|
| Code | `internal/mutationreport/parse.go`, `internal/mutationreport/mutationreport.go` (help text only) | yes |
| Tests | `internal/mutationreport/mutationreport_test.go`, `scripts/tests/mutation-report.test.sh` | yes |
| Pin | `factory.yaml`, 0.33.1 to 0.33.2 | yes, a Go file changed |
| Evidence | `docs/work/238/red-1.log` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `beac3b2` | `docs/work/238/red-1.log`: `TestFinished` and `TestAFileWithNothingToMutateIsNamed` fail for the missing lines; the end-to-end suite has 17 passed, 1 failed (`other/other.go` not named) | yes by the PR body and the log. The handed set has no git history; `checks/merge-checks-ade6df0.log` counts 2 commits on the branch |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| A built and read file with no mutant on a changed line is named (PR body) | `parse.go` (`gaps`, third loop; `mutated`) | holds |
| A file whose only mutants are outside the diff counts too | `parseJSON` drops `not_in_diff`, so `mutated` is false; `b.go` in the new test | holds |
| A stopped report doesn't name it | `gaps` returns before the last two loops when `stopped`. Removing that return fails the new test | holds |
| Not-built files are still named, however the run ended | the first loop comes before the return, as on `main`; `TestStoppedSaysSoAndListsWhatItHad` | holds |
| No threshold, exit codes unchanged, never holds verify | the diff doesn't touch `Run`, `report` or the exit codes | holds |
| Red: 1 of 18 end-to-end checks fails; the log was made on `c7290ec` | `red-1.log`. Its test line numbers (166, 216) match the head | holds. That `63224b5` doesn't touch these files can't be checked without history |
| The gate passes on `ade6df0` | `checks/gate-ade6df0….log`: targets `install test lint go scan`, PASS, `mutation-report: 18 passed, 0 failed` | holds |
| The whole suite passes on macOS | `checks/native-macos-ade6df0….log`: PASS, every package `ok` | holds |
| Live on #232's merge: finished in 39 s, 31/29/2, names `internal/prompt/prompt.go` | `checks/live-2.log`, same text. The new reason exists only in this branch's code, so its binary made it | holds |
| Pin 0.33.2 | `factory.yaml`; the gate log's `built bin/factory 0.33.2`; the `pin-bump` check passed | holds |

An earlier live run, `checks/live-1-docker-permission.log`, ended as "Not run" because the container couldn't read some git pack files. It said so and gave no verdict, so it doesn't bear on this change.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | A complete report names each such file; the wording doesn't suggest weak or good tests | `gaps`; "nothing on its changed lines that gremlins changes; this says nothing about its tests". Also right when no file has a mutant (own probe) | yes |
| 2 | A stopped report doesn't claim it | the early return, and the stopped half of the new test | yes |
| 3 | Tests, red first: beside a mutated file, in the unit tests and with the real gremlins; `TestFinished` has the third file | the new test, the new end-to-end check, `TestFinished` with `internal/prompt/prompt.go` | yes |
| 4 | The comment on `gap` and the help say what is named | the comment on `gaps` lists the three groups and the stopped case; `--help` has the same. The one-line comment on the type `gap` is unchanged and is now true | yes, with F2 |
| 5 | A live run on #232's merge names `internal/prompt/prompt.go` | `checks/live-2.log` | yes |
| D | Documents: the comment and the help. `stages/verify.md` and `docs/ADOPTING.md` describe the command without listing the gaps, so they stay right | `parse.go`, `mutationreport.go` | yes, with F2 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | links, commits, or a stated "(no link: …)" reason |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | no goroutine, context, exported API or new error path. `gofmt` and `go vet` clean; the `go` and `lint` checks passed |

**Failure classes K1-K5:** K1 holds: unknown statuses and shapes are still refused, and a stopped run claims nothing new. K2-K5: no make call, multi-step script or new artifact check in the diff.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | test-gap | **No test fails when either of two conditions of the new loop in `gaps` is dropped.** The code is right; only its tests are thin. (a) Without `slices.Contains(r.read, f)`, a file gremlins didn't read is named twice, the second time with the false reason "nothing on its changed lines that gremlins changes". (b) Without `slices.Contains(built, …)`, a file not built for linux but marked `walked` can be named twice the same way. `TestEveryGapIsNamed` has both kinds of file, but it only checks that the right list is present, not that nothing follows it | each condition removed in a copy: the package's tests still pass. For (a), a probe on the changed copy printed `b.go` under both reasons | open. One line in `TestEveryGapIsNamed` covers both: the reason `nothing on its changed lines` must be absent |
| F2 | nice-to-have | docs-code-mismatch | **The new comment on `gaps` promises more than the code does:** "so that no changed Go file goes unnamed". Test files, and files whose lines were only removed, are left out by `changed` before `gaps` runs, and no report names them. The help has the right scope: it leaves out test files and speaks of lines "added or changed" | `parse.go` (comment on `gaps`); `mutationreport.go` (`changed`: `f[0] != "0"`, no `_test.go`); `TestWhatCountsAsChanged` ("lines only removed") | open. For example "no file in `changed`" |

No critical or important findings. No safety finding: the change only adds lines to a report.

**Never worse than `main`:** nothing gets worse. No refusal, status or exit code changes. The two groups `main` names keep their conditions, reasons and order. `TestFinished` no longer refuses the text "not mutated", because the section is now expected there; it refuses the two mutated files' names in that list instead.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| None beyond the handed set. The Go toolchain and module cache named in the brief were used to run tests | to run the package's tests | no source was read there |

**Run for this review,** on a copy of the head: `go test -race ./internal/mutationreport` (pass), `go vet` and `gofmt` (clean); six hand-made changes to `parse.go`, one at a time (four caught, two not: F1); probes for a run with no mutant, a suppressed mutant, a mutant that doesn't compile beside a file not built, and an unread file; the public-artifact check on the PR body and `red-1.log` (clean). Not run: the end-to-end suite, which needs Docker; its result is in the gate log.

## Raise the bar (not blocking)

- When no file has a mutant, the report now says so twice: once for the run and once per file. Harmless.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code (F2 is a nice-to-have)
- [ ] Head still green after this commit. On `ade6df0`, `test-macos` was still queued when the checks were read; the merge waits for it

## Changelog

| Date | Change |
|---|---|
| 2026-12-24 | Review attempt 1 of PR #241 against #238. |
