---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#83
created: 2026-12-23
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: important, kind: claim-without-proof, status: open}
  - {id: F4, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F5, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F6, severity: nice-to-have, kind: other, status: open}
  - {id: F7, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F8, severity: nice-to-have, kind: other, status: open}
---

# Work item 83: review against the ticket

**Spec source:** issue #83, as `spec.md` in the handed set. **Diff:** PR #237, `main...19241b3e5fc1e7c80ac5a1100002d529f987634f`.
**Reviewer:** Claude Opus 5.6, 2026-12-23, fresh context, the handed set only. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Yes; the context is in Problem and Scope |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | The handed spec still says `needs-human-approval` for the tool. The PR body links Alexis's answer; the decision was given to this review as settled |
| Definition of done: each item tagged and naming an artifact; Documents row present | Yes |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| `internal/mutationreport` | 3 Go files, 1 test file, 2 recorded outputs | yes |
| `scripts/mutation-report.sh` and its suite | 2 | yes |
| `cmd/factory/main.go`, `factory.yaml` (pin 0.33.0) | 2 | yes, the subcommand and its pin |
| `ci.yaml`, `run-tests.test.sh` | 2 | declared exception in the PR body |
| `stages/verify.md`, `templates/verify-report.md`, `docs/ADOPTING.md` | 3 | yes, row D |
| `docs/work/83/red-1.log` | 1 | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `95ddab3` | `docs/work/83/red-1.log`: the unit tests don't build; 12 of the 14 end-to-end checks fail | Not checkable here: the handed set has no git history |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| Mutates only the changed lines, against the first parent | `mutationreport.go` (`script`, `--diff "$2^1"`) | holds |
| No Go change says so, never otherwise | `mutationreport.go` (`report`) | does not hold from a subfolder: F1 |
| Tests in other packages count | `script`; the end-to-end case `Far` | holds |
| Never reads as clean when it didn't finish: limit, crash, early kill, red suite, wrong shape, no verdict | `report`, `parseJSON`, `parseText`; `TestNotRun`, `TestStoppedSaysSoAndListsWhatItHad` | holds for these cases |
| A finished report names the changed files it didn't mutate | `parse.go` (`notWalked`) | does not hold: F2 |
| The release is pinned by SHA-256 for both architectures and checked on every use | `tool.go` (`fetch`) | holds; both sums match the release's archives and `checksums.txt`, downloaded for this review |
| A truncated download or a changed cache is never used | `tool.go`; `TestFetchUsesOnlyThePinnedArchive` | holds |
| Mutants run in a container with no network; only the build cache and the run's own folder are writable | `mutationreport.go` (`report`, `container`); `TestContainers` | holds |
| A repo's own `.gremlins.yaml` is ignored | the empty `--config`; the end-to-end fixture | holds |
| A root commit, or a shallow clone without the parent, is refused, exit 2 | `Run`; the rev-parse tried on a depth-1 clone | holds |
| Live numbers for #232 and #226, and the stopped run | `checks/live-1-232.log`, `checks/live-1-226.log`, `checks/live-draft-226-stopped.log` | match the PR body |
| The suite passes on macOS | `checks/native-macos-19241b3e5fc1e7c80ac5a1100002d529f987634f.log` | holds |
| The macOS skip list and its guard name the same suites | `ci.yaml`, `run-tests.test.sh`, the suite's `# needs: docker` | holds; the exception is declared, and the Go unit tests still run on macOS |

**The writable build cache:** Go keys its entries by content, and gremlins runs tests with `-count=1`, so a cached test result is never reused as a verdict. Spoiling it takes code that writes into that cache on purpose, outside the `mistakes` class. No finding.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Prints the section for a merge within 10 minutes | the two live logs, 37 s and 202 s | yes |
| 2 | An unfinished or failed run never reads as clean | F1, F2 | no |
| 3 | Version and both SHA-256 in the code, checked before unpacking | `tool.go` and its test | yes |
| D | Documents: `stages/verify.md`, `templates/verify-report.md`, `docs/ADOPTING.md` | in the diff; they match the code. The help text doesn't: F2 | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | |
| L2 A PR claim without a link to its source | yes | F3 |
| L3 Reading outside the handed set | listed below | Read scope |
| L4 Go that breaks a rule of the Go skill | no | contexts are cancelled by their creator, the clock is injected, fakes are used; `%w` follows the repo's own use |

## Findings

None of these is on `main`: the command is new. None is a safety finding.

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | **From a subfolder, a merge that changes Go code reads as "Nothing to mutate", exit 0.** `git -C DIR diff ... -- "*.go"` matches the pathspec from DIR, so changes outside DIR are not seen. The default for `--repo` is the current folder, and the code means to accept a subfolder: it resolves `--show-toplevel`, but only later, for the clone. The section says "the commit changes no Go code outside test files", which is false | `mutationreport.go:174` against `:209`. Reproduced with the real git on a repo whose commit changes `a.go`: `--repo <root>` goes on to the tool; `--repo <root>/docs` prints "Nothing to mutate", exit 0 | open. Resolve the top folder first and use it for every git call; test it with the real git |
| F2 | important | fail-open | **Changed Go files that weren't mutated are left out of a finished report without a word.** The code takes `walked: false` to mean "not built for linux". gremlins v0.10.1 sets `walked: true` for every file it visits, before it checks whether the file is built. Instances: (a) a `_darwin.go` file; (b) a file behind a build tag; (c) a file with `-diff` in `.gitattributes`, which isn't in the report's file list at all. The files it does list, in a nested module (from the source, `testdata` and `vendor` too), get the wrong reason, "not built for linux"; so does the message for exit 20 when only such files changed. This contradicts the help text ("the section names those files") and the PR body ("A finished report names the files of the second kind"). `internal/procsweep/getsid_darwin.go` is such a file in this repo | gremlins v0.10.1 `internal/engine/engine.go` (`walk`: `walked[path] = true` comes before `mu.builds(path)`). The pinned binary, on a commit with a linux, a darwin, a tagged and a nested-module file: `walked` is true for the first three. That file list, given to `Run`: "Finished", 1 mutant, 1 caught, and only the nested file named. A commit that changes only the darwin file ends with exit 0. `TestEveryGapIsNamed` passes because its JSON, written by hand, says `walked: false` for `a_darwin.go`, which the tool doesn't | open. Compare the changed files from git with what was really mutated or built, and test with output recorded from the tool |
| F3 | important | claim-without-proof | **PR body claims with neither a link nor a "(no link: reason)"** (lens L2): (a) "When it is stopped, it writes no JSON", about gremlins; (b) "CI: the checks on this PR's head. `test-linux` runs ... with the real gremlins". (a) is true by the tool's source; (b)'s CI result isn't in the handed set | `pr-body.md`, "Two things about gremlins that shaped this" and "Verification" | open; fixable in the PR body, with no commit |
| F4 | nice-to-have | test-gap | **Guards that can be removed with the unit tests still green:** the refusal when `docker kill` can't run; a report with no `diff`, no `mutants_total` or no `walked`; the statuses `RUN TIMED OUT`, `ERRORED` and `FLAKY`; the fetch of a commit no branch holds; `--no-renames` and `--diff-filter=d`; `timeout -k 20`; `--init`; `GOTOOLCHAIN=local`. By reading, the end-to-end suite doesn't cover these either. `--diff` and the pinned sums also survive the unit tests, but the end-to-end suite covers them (the sum only for the architecture it runs on) | each guard removed by hand in a copy, then the package's tests run | open |
| F5 | nice-to-have | fail-open | **"The container was killed" is said even when the kill failed.** `docker kill`'s exit code is dropped; only a docker that can't start counts. The run still reads "Not run", and the container with the mutants ends by its own `timeout`; the download container has no limit of its own | `mutationreport.go:302`. With a fake `docker kill` that exits 1, the section says "interrupted; the container was killed" | open |
| F6 | nice-to-have | other | **The containers have no memory, CPU or process limit.** `GOMAXPROCS=3` "leaves the machine some room", but it is per process, and three workers run at once. A mutant that allocates or forks without end can starve the other containers on the machine. gremlins reports an out-of-memory kill as no verdict, so the report stays honest | `mutationreport.go:242-248` | open |
| F7 | nice-to-have | docs-code-mismatch | **A merge that only deletes Go files reads "the commit changes no Go code outside test files".** There is nothing to mutate, but the sentence is false | `mutationreport.go:174` (`--diff-filter=d`), `parse.go:217` | open |
| F8 | nice-to-have | other | **Two rough edges.** (a) The end-to-end check "no container is left" looks at every `factory-mutation-` container on the machine, so it fails while another report runs. (b) A "Not run" reason can hold a local path (a missing `report.json`, a failed clone), and `stages/verify.md` says to paste the section as it is into a public file | `scripts/tests/mutation-report.test.sh`, last check; `mutationreport.go:213`, `:260` | open |

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| gremlins v0.10.1: its release archives, `checksums.txt` and source, at https://github.com/go-gremlins/gremlins/tree/v0.10.1 | to check the pins, and what its report and exit codes mean; allowed by this review's brief | yes: F2, F3 (a), F6 |

**Run for this review,** in the pinned Go image: the package's tests with `-race` (pass); three tests of this review's own, for F1, F2 and F5; 19 hand-made changes to the code, two of which did not compile (F4); the pinned arm64 binary on two small modules. Not run: `scripts/mutation-report.sh` and its end-to-end suite, which need Docker from the host; the gate log shows that suite at 14 passed, 0 failed.

## Raise the bar (not blocking)

- A flaky test that fails by chance counts as "caught". gremlins has `--confirm-kills` for this; it costs time.
- Two of gremlins' mutators, `invert-bitwise` and `invert-loopctrl`, are off by default. The section could say that it uses the default set.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F1, F2 and F3 are open
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-23 | Review attempt 1 of PR #237 against #83. |
