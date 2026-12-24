---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#84
created: 2026-12-23
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: other, status: open}
  - {id: F3, severity: important, kind: other, status: open}
  - {id: F4, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F5, severity: important, kind: other, status: open}
  - {id: F6, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F7, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F8, severity: nice-to-have, kind: other, status: open}
  - {id: F9, severity: nice-to-have, kind: other, status: open}
  - {id: F10, severity: nice-to-have, kind: other, status: open}
  - {id: F11, severity: nice-to-have, kind: other, status: open}
  - {id: F12, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 84: review against the ticket

**Spec source:** issue #84, the spec comment as handed in `spec.md`. **Diff:** PR #240, `origin/main...ef8e0dd5e6a7c96d1c1fc51555f80c02c8b83b96`.
**Reviewer:** fresh-context reviewer child, 2026-12-23. Context: the handed set only (`spec.md`, `pr-body.md`, `diff.patch`, `head/`, `checks/`; `earlier/` is empty). **Attempt:** 1

Threat class: `mistakes`.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Yes. Problem, the constraint that shapes the design (the context), Proposed solution 1-6, Decision, Test plan, Measurement plan, Definition of done. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Scope and lane are cited. Three rows are marked **design choice, recorded for the orchestrator** (exact-match judging; the model run off CI with the check in the `go` job; `evals/NONE` for skills with no cases). Nothing is left as needs-human-approval, but those three are not yet confirmed by anyone. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Yes. Items 1-4 each name an artifact; item 4 is the Documents row (`skills/README.md`, `docs/ADOPTING.md` §9, `stages/execute.md` Skills, `factory skill-eval --help`). |

**Grade:** usable with the gaps below. (a) The spec was edited after execute, and the edit is marked inline: Proposed solution 1 says "Execute dropped a bare one-line form". (b) The prompt the spec asks for includes "the file's name", and #79's case names are `bad.go` and `good.go`, so the name gives the model the label (F11). (c) The answer format sets no rule for anything after the ID on a `FINDING:` line, and no rule for a line that looks like a finding but isn't in the exact form (F1, F2).

## Diff stat

12 files (`diff.patch`).

| Area | Files | Inside the predicted set? |
|---|---|---|
| Runner and check | `internal/skilleval/skilleval.go`, `internal/skilleval/skilleval_test.go` | yes (DoD 1) |
| CLI | `cmd/factory/main.go` | yes (DoD 1) |
| Pin | `factory.yaml` (0.33.0 to 0.34.0) | yes (CONTRIBUTING: a Go change bumps the pin) |
| `NONE` files | `skills/{factory-new,factory-run,go,repo-standards}/evals/NONE` | yes (DoD 3) |
| Documents | `skills/README.md`, `docs/ADOPTING.md`, `stages/execute.md` | yes (DoD 4) |
| Red proof | `docs/work/84/red-1.log` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `9a214ce` | `docs/work/84/red-1.log`: all 9 top-level tests fail against stubs that return "skilleval: not built", on `main` c7290ec with the pinned golang:1.26.11 | yes, by the PR body and the log header. The handed set has no git history, so the order is not checked here. See F6: the log leaves out the subtest lines, and the test file grew by 25 lines after the red run. |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| Format: `task.txt`, `bar.txt`, `<case>/` with `expect.txt` and input files, `result.txt`, or `NONE` alone; plain text, no YAML | `skilleval.go` `load`, `readBar`, `readCase`, `checkOne` | holds |
| `expect.txt`: one line per input file, `<file>: <ID>...` or `<file>: none`, no other line | `readCase` (each line, each file has a line, no duplicates, no unknown file) | holds |
| Judged only by lines that start `FINDING: `, exactly the expected set | `ask` lines 393-406, `Run` line 336 | holds as written, but plausible honest answers are misread (F1, F2) |
| Recall is the share of expected IDs; a false flag is any unexpected reported ID, `none` cases included | `Result.score` | holds |
| A CMD that fails, times out or prints nothing gives no verdict and fails the run, never skipped (K1) | `ask` lines 385-392; `score` (`verdicts`) | holds (`TestRunNoVerdictFails`; probe: an agent past a 300 ms limit with a grandchild holding stdout returns after limit + `WaitDelay`, 2.6 s for two files) |
| No shell, prompt on stdin, empty temporary folder, default 300 s per file | `ask` (`exec.CommandContext`, `cmd.Dir = tmp`, `cmd.Stdin`); `main.go` `--limit` default 300 | holds |
| `--without-skill` leaves the skill out and writes no `result.txt`, prints the table | `Run` lines 320-345 | holds (`TestRunWithoutTheSkill`) |
| `result.txt`: fingerprint, agent command, time, one line per file, totals, verdict | `Run` lines 346-352 | holds |
| Fingerprint: SHA-256 over `SKILL.md` and every file under `evals/` but `result.txt`, path order, each after its path and length; a link is an error | `Fingerprint` | holds (`TestFingerprint`; the path/length framing makes it unambiguous) |
| `check` requires `NONE` or a current, passing `result.txt`; anything missing, unreadable or another shape refuses and names the skill and the file | `Check`, `checkOne`, `readResult` | holds. Probed: missing `bar.txt`, missing `expect.txt` and an empty `result.txt` each refuse with their own message. A hand-edited `got` that contradicts `pass` refuses. The verdict is recomputed against the current bar. |
| `NONE`: "the check accepts it, and names the skill as not evaluated" | `checkOne` returns nil; `main.go:381` prints `skill-eval: every skill passes` | **does not hold** (F3) |
| The check runs in the required `go` check and in `gate-check.sh`, with no new job | `TestTheRepoSkills` (`Check("../../skills")`); `Makefile` `go-test` runs `go test -race ./...`; `.github/workflows/ci.yaml` job `go` runs `make go`; gate log `targets: install test lint go scan`, `ok .../internal/skilleval` | holds |
| `factory skill-eval run SKILL --agent CMD [--without-skill]` | `main.go` `skillEval`: `run SKILL_DIR [--without-skill] [--limit SECONDS] -- AGENT...` | changed while building; the PR body lists it in Summary but not among the "two details changed" (F12). The parsing is right. Probed with the built binary: no `--`, a bare `--`, `--limit 0`, a non-flag before `--`, `check --root` with no value, and `check extra` each exit 2 with the usage; `-- sh -c ...` runs. |
| `evals/NONE` for the four skills; `go` names #150 | `skills/*/evals/NONE` | holds |
| A changed skill fails CI (DoD 2) | `TestCheckFailsAChangedSkill` (fixture: pass, edit `SKILL.md`, fail, run, pass, edit a case, fail) | holds for a fixture. With all four real skills on `NONE`, no real skill change fails CI today: this is the spec's recorded design choice, not a defect, but see F4. |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Format, runner and check, with the tests above red first | `internal/skilleval`, `cmd/factory/main.go`; `red-1.log` | partly. The code is there; F6 and F7 cover the red proof and the test plan. |
| 2 | A changed skill fails CI (fixture, in the `go` job) | `TestCheckFailsAChangedSkill`; gate log line `ok .../internal/skilleval` | yes |
| 3 | `evals/NONE` for each current skill | four `NONE` files | yes |
| D | Documents: `skills/README.md`, `docs/ADOPTING.md` §9, `stages/execute.md` Skills, `factory skill-eval --help` | All four are in the diff. README, ADOPTING and `--help` match the code. `stages/execute.md` contradicts it for skills with `NONE` (F4). | no (F4) |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | The gate, macOS and live-run claims carry `(no link: ...)` reasons a reader can judge; the red commit, red log, green commit and spec are linked. One claim is inaccurate rather than unlinked (F12). `scripts/public-artifact-check.sh` with `deny.txt` on `pr-body.md`: clean. |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | yes | `internal/skilleval/skilleval.go:82-87,347`: G-PHIL-3 (F5). Checked with no hit: G-CTX-2 (`defer cancel()` right after `WithTimeout`, line 371-372); G-TEST-3 (the clock is injected as `Opts.Now`); G-ERR-4 (`%w` in `Check` follows the repo's own use, 167 non-test sites); G-TEST-2 (the timeout test bounds a wait, no `time.Sleep`). |

ADR amendments: the diff touches no file under `docs/adr/`. `scripts/adr-amendment-check.sh` needs git history, which the handed set doesn't have, so it was not run.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | `run` records a pass for a `none` file the agent flagged, whenever the flag isn't in the exact form `FINDING: <ID>` at the start of the trimmed line. Six instances, each probed with a stub that says `FINDING: G-1` on `bad.go` and the line shown on `good.go`; every one recorded `good.go ... got none pass`, `false-flags 0`, `verdict pass`: (1) `- FINDING: G-1` (a list item); (2) `**FINDING:** G-1`; (3) `` `FINDING: G-1` ``; (4) `Finding: G-1`; (5) `FINDING:G-1`; (6) an error printed on stdout with exit 0 (`Error: rate limited`), which counts as an answer of "none". So a false flag, the measure #150 needs, is lost, and a broken agent passes every `none` case. | `skilleval.go:390-404` (`CutPrefix(TrimSpace(l), "FINDING: ")`; only an all-blank stdout is no verdict); probe `out/head/internal/skilleval/probe_test.go` `TestProbeDecoratedFalseFlag` | Back to execute. A line that holds `FINDING` (any case) but isn't in the exact form should be a no-verdict (K1: an unexpected shape refuses), not ignored. |
| F2 | important | other | Text after the ID on a `FINDING:` line is read as more IDs, and an ID with punctuation attached is dropped. The prompt (`skilleval.go:360`) doesn't say the line holds nothing else, so a correct answer with a reason misjudges. Three instances, probed: (1) `FINDING: G-1: the function is named Bad` gives `got Bad,function,is,named,the`, recall 0, 5 false flags (`G-1:` fails `idRE`); (2) `FINDING: G-1 - the function is named Bad` gives `G-1` plus 5 false flags; (3) `FINDING: G-1, line 3` gives `got 3,line`, recall 0, 2 false flags. | `skilleval.go:398-402` (`strings.Fields(rest)`, each token that matches `idRE` is an ID); probe `TestProbeReasonAfterID` | Back to execute. Read one ID per line (the first token, trailing `:`/`,`/`.` trimmed), or refuse the line as above, and say the rule in the prompt and in `--help`. |
| F3 | important | other | The spec's `NONE` rule is not kept: "The check accepts it, and names the skill as not evaluated" (Proposed solution 1). `check` returns nil for a `NONE` skill and the command prints `skill-eval: every skill passes`, so today all four skills, none with cases, read as passing. The PR body doesn't list this as a change. | `skilleval.go:500-509`; `main.go:377-382`; `checks/live-1.log` last block (`check` on the repo's skills: "every skill passes") | Back to execute: print each `NONE` skill and its line, for example `go: not evaluated (#150: ...)`. |
| F4 | important | docs-code-mismatch | `stages/execute.md` Skills says "a diff that changes `skills/<name>/SKILL.md` or its `evals/` fails the `go` check until `factory skill-eval run skills/<name> -- AGENT...` records a passing `evals/result.txt`". All four skills have `evals/NONE`, so a change to any of their `SKILL.md` files does not fail the check, and following the line fails: `factory skill-eval run skills/go -- true` exits 2 with `evals/task.txt: no such file or directory`, `evals/bar.txt: ...`, `evals/NONE: not a file of the format`. The next sentence ("A skill with `evals/NONE` has no cases yet") doesn't say that such a skill passes unchanged or that `run` refuses it. | `head/stages/execute.md` Skills, third bullet; probe with the built binary | Back to execute: say that the rule applies to a skill with cases, and that a skill with `NONE` passes the check whatever its `SKILL.md` says. |
| F5 | important | other | L4, **G-PHIL-3** (invariant: make the zero value useful, or at least safe). `Opts` has no constructor, and its doc doesn't say `Now` is required. `Limit` falls back to 300 s when zero, but a nil `Now` panics at `o.Now()` after every agent has run, so the run's work is lost and no `result.txt` is written. Probe: `Run(ctx, dir, Opts{Agent: agent}, ...)` panics with a nil pointer dereference. There is no `// go-skill:` departure line. `internal/mutationreport` documents its `Opts` and gives a constructor (`New`). | `skilleval.go:80-87,347`; probe `TestProbeNilNow` | Back to execute: default `Now` to `time.Now` as `Limit` defaults, or document it and add a constructor (G-PHIL-4). |
| F6 | nice-to-have | claim-without-proof | The red log doesn't show the tests as they merge. (a) `TestCheckRefuses` has no subtest lines; `go test` prints each failed subtest, so the log was trimmed. (b) Its line numbers for the later tests are 25 lower than the head's (`TestCheckReadsNONE` 237/243 against 262/268, `TestFingerprint` 254 against 280, `TestTheRepoSkills` 269 against 294), while the earlier ones match (62, 83, 109, 135, 159). So about 25 lines were added between line 159 and `TestCheckReadsNONE` after the red run, and those cases were never shown red. | `head/docs/work/84/red-1.log`; `head/internal/skilleval/skilleval_test.go` | Note the trim and the added lines in the PR body, or re-run red on the final tests. |
| F7 | nice-to-have | test-gap | Fixtures that the spec's test plan and K1's test column name are missing: a missing `bar.txt`, a missing `expect.txt`, an empty `task.txt`, `expect.txt` or `result.txt`, an unparseable `case` line, an unreadable file, and an unreadable `NONE`. There is also no CLI test of `factory skill-eval`'s argument parsing or exit codes (`cmd/factory` has none). Probed here: the missing and empty cases refuse correctly, so this is a gap in the tests, not in the behaviour. | `skilleval_test.go` `TestCheckRefuses`; probe `TestProbeMissingBarExpect`; `cmd/factory/*_test.go` | Add the fixtures. |
| F8 | nice-to-have | other | An interrupted run (Ctrl-C or SIGTERM cancels the context from `signal.NotifyContext`) goes on through every remaining file. Each one is reported as `past the 300s limit`, which is wrong, and the run then overwrites a passing `result.txt` with `verdict fail`. Probe: a passing result, then `Run` with a cancelled context, rewrote `result.txt` with two `no verdict: past the 20s limit` lines. Git keeps the old file, so nothing is lost for good. | `skilleval.go:329-352,386-387`; `main.go:110`; probe `TestProbeCancelOverwrites` | Stop on the parent context's cancellation and write nothing. |
| F9 | nice-to-have | other | `run` accepts names that `check` can never read, and refuses an ordinary stray file. (1) A case folder or input file whose name has a space: `run` passes and writes the result, but `check` refuses `can't read the line "case my case/bad.go ..."` because `caseRE` is `\S+`. (2) A `.DS_Store` (macOS Finder) in a case folder is taken as an input file, so `run` refuses `no line for .DS_Store`. | `skilleval.go:241-242,551`; probes `TestProbeSpaceName`, `TestProbeDSStore` | Refuse names with whitespace in `load`, with their own message; decide on dotfiles. |
| F10 | nice-to-have | other | `result.txt` records the agent's whole argv (`agent <args...>`), and that file is committed to a public repo. A key passed as an argument (`--api-key ...`) ends up in it, and neither `--help` nor `skills/README.md` warns about this. Not counted as a safety finding: the secret gets there only if the person puts it in argv, and the gate's `scan` target (gitleaks) runs over the tree. A newline in an argument also adds lines to `result.txt`, and these fail closed. | `skilleval.go:347` | Say so in `--help`, or record only `argv[0]`. |
| F11 | nice-to-have | other | The prompt gives the input file's name, and #79's cases are named `bad.go` and `good.go`. That tells the model which file is expected to break a rule, with or without the skill, and so biases #150's with/without comparison. The code follows the spec's text, so this is for the orchestrator before #150 adds cases. | `skilleval.go:334,360`; spec Proposed solution 1 and 3 | For the orchestrator: a neutral name in the prompt (for example `input.go`), or rename the cases. |
| F12 | nice-to-have | docs-code-mismatch | The PR body says "Two details changed while building; both are listed under Summary". At least four things differ from the spec: (1) the bare one-line `expect.txt` form; (2) the empty folder; (3) the command form, `-- AGENT...` in place of `--agent CMD`, and the new `--limit` flag; (4) `NONE` skills not named by `check` (F3). | `pr-body.md` first line and "Changed from the spec"; `spec.md` Proposed solution 3; `main.go` `skillEval` | Fix the PR body (no new commit needed). |

No critical findings. Five important findings are open (F1 to F5). None is a safety finding: none can lose data, leak a secret (F10 is explained above), change repos or infrastructure, or get around a guard. **Never worse than `main`:** the command and the check are new, `main` has no skill evals, and no existing check is weakened.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Only the handed set (`spec.md`, `pr-body.md`, `diff.patch`, `head/`, `checks/`, `deny.txt`) | the review | yes; every finding rests on it and on probes run on a copy of `head/` in `out/head/` |
| Module downloads by `go build ./cmd/factory` (`mvdan.cc/sh/v3`, `go.yaml.in/yaml/v4`, pinned by `head/go.sum`) | building the binary for the CLI probes. This was network access the brief didn't intend; it read no content beyond the pinned modules. | no; only the CLI probes in the Claims table and F4 used the binary, and their results come from `head/cmd/factory/main.go` |

## Raise the bar (not blocking)

- On a timeout, kill the agent's process group, not just its direct child. Today a grandchild that a real model CLI spawns outlives the run; `WaitDelay` only stops the run from hanging (`skilleval.go:378-383`).
- Keep a short tail of the agent's stderr in the no-verdict reason. `cmd.Stderr` is nil, so "the agent failed: exit status 1" says nothing about why.
- `check` could require the `agent` and `time` lines. Today a hand-written `result.txt` with only a fingerprint, case lines and `verdict pass` passes (probe `TestProbeMinimalResult`). A deterministic check can't prove a model ran, but it can refuse a file `run` would never write.
- `Check` skips a skill folder that is a symlink (`d.IsDir()` is false for it), so a linked skill with no evals passes (probe `TestProbeSymlinkSkill`). This is out of the `mistakes` class (it needs a deliberate symlink) and goes to the follow-up if anywhere.
- `--limit 9999999999` overflows `time.Duration` and silently falls back to 300 s. `recall NaN` in `bar.txt` is accepted, and every run then fails. Both fail closed, but both should be refused.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1 to F5 are open)
- [ ] Every document in the definition of done updated and matching the code (F4)
- [ ] Head still green after this commit: <check run link>

## Changelog

| Date | Change |
|---|---|
| 2026-12-23 | Review attempt 1 of PR #240 against #84. |
