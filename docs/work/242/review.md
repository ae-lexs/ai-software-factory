---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#242
created: 2026-12-24
attempt: 1
verdict: pass
safety: []
findings:
  - {id: F1, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F2, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F3, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F4, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F5, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 242: review against the ticket

**Spec source:** issue #242 (its body, no ticket template). **Diff:** PR for #242, `main...26a303293e3ee042a0fea24ca08080eea0c9bf68`.
**Reviewer:** fresh-context Claude agent, 2026-12-24, given the handed set only (spec, PR body, diff, head tree, check logs). **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, Done when, Decision, Scope and class are there. No separate test plan or measurement plan; Done when 3, 4 and 5 do that job |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Yes, two rows, both decided |
| Definition of done: each item tagged and naming an artifact; Documents row present | Items aren't tagged; item 5 names the four documents |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Code | `internal/skilleval/skilleval.go`, `internal/skilleval/wall.go` (new), `cmd/factory/main.go` | yes |
| Tests | `internal/skilleval/{skilleval,recall,wall}_test.go`, `scripts/tests/skill-eval-wall.test.sh` | yes |
| Documents | `docs/ADOPTING.md`, `skills/README.md`, `stages/execute.md`, `--help` | yes |
| Pin and evidence | `factory.yaml` (0.35.0), `docs/work/242/{red,green}-1.log` | yes |

No context packet was handed over, so "predicted" means the spec's scope.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `55cb958` | `docs/work/242/red-1.log`: 15 top-level Go tests fail, 5 of 9 live checks fail | Not checked: the handed set has no git history. `checks/merge-checks-26a3032.log` counts 2 commits, which fits |

Rebuilt `main` by reversing `diff.patch` on a copy, and reproduced both halves of the claim:

- The hole: 0.34.0 with an agent that reads `expect.txt` gives `recall 1.0000`, `verdict pass`, exit 0.
- The mutants: `hit * want`, `want =`, `want >= 0` and `recall >` all survive `main`'s tests, and all fail a test on this head.

## Claims checked against the diff

| Ticket or PR claim | Where it holds | Result |
|---|---|---|
| 1. Labels outside the skill; labels beside the cases refused | `skilleval.go` `labelsDir`, `readCase`, `load`; the old layout run on the head binary exits 2 and names the new place | holds |
| 2. `run` refuses when the child can read the label file, found by trying, launched as the agent is; refuses when it can't tell | `wall.go` `wallOff`, `try`, `child` (one launcher for the probe and the agent) | holds |
| 3. Live check with real processes in the gate | `checks/gate-*.log` line 1701: all 9 checks, run on macOS. The "child can read" refusal is `TestRunRefusesToStart`, with a real `cat` | holds |
| 4. Recall pinned | `recall_test.go`; 9 of 9 mutations of `score` fail a test (sum, ratio, edge of the bar, nothing expected, false flags) | holds |
| 5. Documents | Row D below | holds |
| The fingerprint covers `labels.txt` | `Fingerprint`; test "changed labels" | holds |
| Every process the agent starts is held; the git data and every worktree are denied | Live probes below | holds, except F1 |
| Two older stubs fixed | `echo "all fine"` and `echo ok` are now `FINDING: none`, so they mean a miss again | holds; the tests are stronger |
| Linux: `run` exits 3, `check` works | `systemWall`; the package vets for linux; CI `go` and `test-linux` passed | holds by reading and by CI; no Linux run here |
| No skill has cases yet | `factory skill-eval check` on the head names all four as `NONE` | holds |
| A real model behind the wall | none | not checked (no model calls allowed); the PR body says it is a local run |

### Live probes (this Mac, real `sandbox-exec`, stub agents)

| Case | Result |
|---|---|
| Skill path in another letter case; through a symlink; relative `.`; trailing slash; `skill-labels` itself a link; spaces, quotes and `é` in the path | runs, the agent reads nothing |
| Run from a second worktree; a worktree registered in another letter case; a separate git dir; worktrees of a bare repo; a submodule; no repo | runs, the agent reads nothing |
| `/System/Volumes/Data/...` alias of the labels | not readable |
| `GIT_DIR` naming another repo | ignored; the right repo is hidden |
| `GIT_CEILING_DIRECTORIES` hiding the repo; no `git` on `PATH`; temp folder inside the repo | exit 3, agent not started |
| Labels empty, unreadable, or a link | exit 2, agent not started |
| Agent program inside the repo | each file has no verdict, exit 1, as documented |
| Worktree folder moved by hand | **readable** (F1) |
| Agent command that starts with `-D HIDE0=...` | **readable** (F2) |
| The run's own output, redirected outside the repo | **readable** (F4) |
| Hard link outside the repo; the source of a `git clone --shared` | readable; a copy somewhere else, which the PR body and `--help` exclude |

A probe that fails for a reason other than the wall: the control file must be read first by the same launch, and only exit 1 with no output counts as "can't read". A missing file would also give exit 1, but the code has just read `labels.txt`, checked that `result.txt` exists, and had git answer from the git data. No honest way to a false "can't read" was found.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Label file outside; labels beside the cases refused | above | yes |
| 2 | Refuses to start | above | yes |
| 3 | Live check in the gate | gate log | yes |
| 4 | Recall pinned | mutations above | yes |
| D | Documents: `--help`, `skills/README.md`, `docs/ADOPTING.md` §9, `stages/execute.md` | all four in the diff, each says where the labels live and what is refused, and matches the code; no old `expect.txt` or `evals/result.txt` instruction is left in the tree | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | |
| L2 A PR claim without a link | no | local runs carry their `(no link: ...)` reason |
| L3 Reading outside the handed set | no | |
| L4 Go skill | no | contexts are cancelled by their creator, errors are returned once, the clock is injected; no broken invariant found |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | fail-open | A worktree git lists but whose folder is missing is skipped in silence. If it was moved by hand (`mv`, no `git worktree repair`), its labels stay readable, while `--help` says every worktree is denied | `wall.go` `repoFolders`, the `continue`. Reproduced: `mv` the worktree, run exits 0, the agent reads `labels.txt` there | open. It is a copy elsewhere, close to the stated limit. Refuse and name the stale entry, or state it in `--help` |
| F2 | nice-to-have | fail-open | An agent command whose first word starts with `-` is read by `sandbox-exec` as its own options, after the probe passed without them. `-- -D HIDE0=/nowhere -D HIDE1=/nowhere <agent>` lifts the wall | `wall.go` `child`. Reproduced: exit 0, the agent reads `labels.txt` | open. Needs a deliberate command, so out of class. Refuse an agent that starts with `-` |
| F3 | nice-to-have | test-gap | Some behaviour can be removed with every Go test green: the probe of the git data (a stated promise); looking up the labels' own repo; dropping `GIT_DIR` from git's environment; refusing a worktree path that errs for another reason; refusing a linked `labels.txt`; refusing two lines for one file; comparing the control file's content (its exit code is pinned) | Each mutated in `wall.go` or `skilleval.go`; `go test ./internal/skilleval` passes. The labels and result probes, a failed control read, the exit code and the hidden folders are all pinned | open. The code is right today, by the live probes |
| F4 | nice-to-have | docs-code-mismatch | `run` prints each file's expected IDs as it goes. Redirected to a file outside the repo, that is a copy of the labels the next child can read, and a later run can read all of them. `--help` lists only "another clone" as an example | `skilleval.go` `Run`, `caseLine`. Reproduced: with `> run.log`, the second file's agent read the first file's label | open. Worth a line in `--help` before #150, which will keep logs of its runs |
| F5 | nice-to-have | claim-without-proof | The red log's proof that the recall mutants survive `main` points to a file in the vault, which a public reader can't open | `docs/work/242/red-1.log`, last line. The claim is true: reproduced above | open |

No critical or important findings.

- **Critical:** none.
- **Safety findings in class (`mistakes`):** none. F1, F2 and F4 affect how far a measured number can be trusted. They lose no data, leak no secret, and get around none of the guards that `stages/review.md` names.
- **Worse than `main`:** nothing. On `main` the child can always read the labels, so F1, F2 and F4 are narrower than what they replace. No test is weakened and no input `main` refuses was found to pass now. `run` no longer works on Linux: that is a loss of function, it follows from Done when 2, and the PR body and the documents say so. `check` behaves as before, plus new refusals.

## Read scope

Only the handed set. The Go toolchain and module cache the coordinator named were used to build and test. Everything ran on copies under `out/`.

**Could not check:** the order of the red and green commits; the real-model run; `run` on Linux, live; `test-macos`, still queued in `checks/merge-checks-26a3032.log` (the merge waits for it; the native macOS log passes on this head).

## Raise the bar (not blocking)

- Print where the labels were probed on a successful start, so a run's log shows that the wall was tried.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit: the coordinator checks, `test-macos` included

## Changelog

| Date | Change |
|---|---|
| 2026-12-24 | Review attempt 1 of the PR for #242. |
