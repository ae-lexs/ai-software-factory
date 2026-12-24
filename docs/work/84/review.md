---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#84
created: 2026-12-24
attempt: 2
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: important, kind: other, status: fixed}
  - {id: F3, severity: important, kind: other, status: fixed}
  - {id: F4, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F5, severity: important, kind: other, status: fixed}
  - {id: F6, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F7, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F8, severity: nice-to-have, kind: other, status: open}
  - {id: F9, severity: nice-to-have, kind: other, status: open}
  - {id: F10, severity: nice-to-have, kind: other, status: open}
  - {id: F11, severity: nice-to-have, kind: other, status: fixed}
  - {id: F12, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: N1, severity: important, kind: other, status: open}
  - {id: N2, severity: important, kind: test-gap, status: open}
  - {id: N3, severity: nice-to-have, kind: other, status: open}
  - {id: N4, severity: nice-to-have, kind: other, status: open}
  - {id: N5, severity: nice-to-have, kind: other, status: open}
  - {id: N6, severity: nice-to-have, kind: other, status: open}
  - {id: N7, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 84: review against the ticket

**Spec source:** issue #84, the spec comment and the spec addition of 2026-12-24, as handed in `spec.md`. **Diff:** PR #240, `origin/main...0c58eebb27a34be97b43a7f051d376dba6a3b38e`.
**Reviewer:** fresh-context reviewer child, 2026-12-24. Context: the handed set only (`spec.md`, `pr-body.md`, `diff.patch`, `head/`, `earlier/review-1.md`, `checks/`). **Attempt:** 2

Threat class: `mistakes`.

**In short:** review 1's five important findings are fixed, and the case-naming rule is enforced in `run` and `check`. Two important findings are open, neither a safety finding: the `--without-skill` baseline measures nothing unless `task.txt` lists the IDs (N1), and no test covers the recall bar (N2).

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Yes, plus the dated addition on case names. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | As in review 1: three rows are marked "design choice, recorded for the orchestrator". The case-name rule is the orchestrator's, dated and linked. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Yes, items 1-4; item 4 is the Documents row. |

**Grade:** usable with one gap. Proposed solution 3 compares runs with and without the skill, but doesn't say how a model that never saw the skill can know its IDs (N1).

## Diff stat

15 files (`diff.patch`).

| Area | Files | Inside the predicted set? |
|---|---|---|
| Runner, check, tests | `internal/skilleval/skilleval.go`, `internal/skilleval/skilleval_test.go` | yes (DoD 1, 2) |
| CLI | `cmd/factory/main.go` | yes (DoD 1) |
| `NONE` files | `skills/{factory-new,factory-run,go,repo-standards}/evals/NONE` | yes (DoD 3) |
| Documents | `skills/README.md`, `docs/ADOPTING.md`, `stages/execute.md` | yes (DoD 4) |
| Pin | `factory.yaml` (0.33.2 to 0.34.0) | yes |
| Records | `docs/work/84/red-1.log`, `red-2.log`, `red-3.log`, `review.md` (review 1) | yes |

## Red-first proof

The handed set has no git history, so the order of the commits rests on the PR body and the log headers.

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `7dc9eb6` | `docs/work/84/red-1.log`: all 9 tests fail against stubs (F6 still applies) | yes, by the log header |
| `6260952` | `docs/work/84/red-2.log`: ten malformed answers misread, `NotEvaluated` not built, a nil clock panics | yes, by the log header |
| `1e22155` | `docs/work/84/red-3.log`: `run` and `check` accept seven names that aren't neutral | yes, by the log header |

## Review 1's findings on this head

| # | On this head | Evidence |
|---|---|---|
| F1 | **fixed** | All six forms probed again (`- FINDING: G-1`, bold, backticks, `Finding:`, no space, an error message with exit 0): each gives no verdict and fails the run. Also no verdict: `FINDING:` with the ID on the next line, two spaces or a tab, `[G-1]`, `<none>`, `FINDINGS: none`, a lone carriage return between two findings, `none` together with an ID. Left by design: prose that names a rule without the word FINDING, followed by `FINDING: none`, reads as none. |
| F2 | **fixed** | The three forms probed again (`G-1: reason`, `G-1 - reason`, `G-1, line 3`): no verdict. The prompt and `--help` now say one ID and nothing else on the line. A narrower rest of the same kind is N3. |
| F3 | **fixed** | `factory skill-eval check` prints `not evaluated (evals/NONE): factory-new, factory-run, go, repo-standards`; `TestNotEvaluatedIsNamed`. |
| F4 | **fixed** | `stages/execute.md` limits the rule to a skill with cases and says a `NONE` skill passes and `run` refuses it with exit 2. Probed: `run skills/go -- true` exits 2. |
| F5 | **fixed** | A nil `Now` is `time.Now` (`skilleval.go:365-368`); `TestRunWithoutAClock`. |
| F6 | open | `red-1.log` is unchanged, `TestCheckRefuses` still has no subtest lines, and the PR body doesn't note it. |
| F7 | open | Still no fixture for a missing `bar.txt` or `expect.txt`, an empty file, or an unreadable `NONE`, and no CLI test in `cmd/factory`. |
| F8 | open | Probed: a run with a cancelled context reports `past the 5m0s limit` for each file and replaces a passing `result.txt` with a failing one. |
| F9 | open, half fixed | An input file with a space is now refused. A case **folder** with a space still passes `run` and is refused by `check` (`can't read the line "case g 1/case-01.go ..."`). A `.DS_Store` still stops `run`, now with a clear message. |
| F10 | open | Probed: `--api-key sk-xyz` in the agent command is written to `result.txt`, and no document warns of it. |
| F11 | **fixed** | The case-naming rule, below. |
| F12 | **fixed** | The PR body lists four changes from the spec, the command form and `--limit` included. |

## The case-naming rule, and whether an eval in this format is valid

| Rule | Result |
|---|---|
| 1. Neutral names, refused in `run` and in `check` | holds: both go through `load` and `readCase` (`inputRE`, `skilleval.go:139,259`); `TestCaseNamesAreNeutral`. The extension is free text (N4). |
| 2. The label is only in `expect.txt`; it and the folder's name never go in the prompt | holds: the prompt is `SKILL.md`, `task.txt`, the file's base name and its text (`skilleval.go:352,377-384`), confirmed by capturing it; `TestThePromptHoldsNoLabel`. |
| 3. Shuffled order, stated for authors | holds: `--help` and `skills/README.md`. Each file is a separate agent call, so the model never sees the order. |
| 4. No hinting comment or name, stated for authors | holds: same two places. |

**Other ways an answer could reach the model.** The working folder is empty and its name is neutral. The agent isn't isolated from the rest of the machine (N5).

**Is an eval in this format a valid measurement?**

- **With the skill: yes**, for an agent with no file access, if the author follows rules 3 and 4. The prompt gives no answer away, and an unreadable answer never passes.
- **With against without the skill: no, not as documented.** The baseline prompt never names an ID, so its recall is about 0 whatever the model can see (N1). It becomes valid once `task.txt` lists the allowed IDs, and the baseline runs without the user's own skills and instructions (N5).

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| Judged only by exact `FINDING:` lines; any other line with the word, or none at all, is no verdict | `read`, `findingRE` | holds, but `None`, `NONE` and `none.` count as IDs (N3) |
| No shell, empty temporary folder, prompt on stdin, limit per file | `ask` | holds |
| Recall, false flags and a verdict against `bar.txt` | `score` | holds in the code; the recall bar is untested (N2) |
| `--without-skill` leaves the skill out and writes nothing | `Run`; `TestRunWithoutTheSkill` | holds |
| "that is the baseline #150 measures against" | `prompt` | **does not hold as documented** (N1) |
| `check` fails a changed skill, a missed bar, a result that doesn't match its cases, or neither evals nor `NONE` | `checkOne`; `TestCheckFailsAChangedSkill`, `TestCheckRefuses` | holds |
| Runs in the required `go` check, with no new job | `TestTheRepoSkills`; `Makefile` `go-test`; gate log `ok .../internal/skilleval` | holds |
| "ten malformed answers each read as a clean file" | `red-2.log` | **does not hold**: six did, four were read as IDs (N7) |
| `run` and `check` accepted `bad.go`, `case-02-bad.go` and five more | `red-3.log` | holds (seven names) |
| The gate and macOS pass on the head | gate log `gate-check: PASS`; native log `native-macos: PASS`, both on `0c58eeb` | holds |
| The CI checks | `merge-checks-0c58eeb.log`: 5 passed, `test-macos` still queued | the merge waits for `test-macos` |
| The live run in the PR body | `live-3.log` | the same text; the shown folder is shortened from the script's |
| `--help` against the code | `Help`; probed exit codes 0, 1 and 2 | matches, N1 and N3 aside |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Format, runner and check, with the test plan's tests red first | `internal/skilleval`, `cmd/factory/main.go`; focused tests pass here | partly: "a result below the bar" and "a missing ID lowers recall" aren't tested (N2) |
| 2 | A changed skill fails CI (fixture, in the `go` job) | `TestCheckFailsAChangedSkill` | yes |
| 3 | `evals/NONE` for each current skill | four files | yes |
| D | Documents: `skills/README.md`, `docs/ADOPTING.md` §9, `stages/execute.md` Skills, `factory skill-eval --help` | all in the diff and matching the code; what they leave out is N1, N5 and N6 | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | claims carry a link, a commit or a `(no link: ...)` reason. One linked claim is inaccurate (N7). `scripts/public-artifact-check.sh` with the deny file is clean on `pr-body.md`. |
| L3 Reading outside the handed set | no | Read scope |
| L4 Go that breaks a rule of the Go skill | no | G-PHIL-3 is fixed (F5). Also walked: G-CTX-2, G-ERR-3, G-ERR-4, G-TEST-2, G-TEST-3, G-TEST-4, G-CONC-1. |

ADR amendments: no file under `docs/adr/` is in the diff. `scripts/adr-amendment-check.sh` needs git history, so it was not run.

## Findings

F6 to F10 are in the table above. New on this head:

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| N1 | important | other | The `--without-skill` baseline can't score. The IDs are defined only in `SKILL.md`, which that run leaves out, so a model that sees the mistake can't name its ID: recall is about 0 by construction, and "with against without" measures who was given the ID list. The spec's own `task.txt` text also says "with the skill" in a run that has none. `--help` ("the comparison #150 measures") and the PR body ("the baseline #150 measures against") present it as ready, and no document tells the author to list the IDs. The code follows the spec, so this is a spec gap too. | `skilleval.go:377-384`; probe: a `G-TEST-3` case with the spec's task text, `--without-skill`, prompts captured: no `G-` ID in them. `TestThePromptHoldsNoLabel` itself asserts that `G-1` is absent. | Say in `--help` and `skills/README.md` that `task.txt` must list the allowed IDs, each with a neutral name, and must not mention the skill. Settle it before #150 writes its cases. |
| N2 | important | test-gap | No test covers the recall bar. With the recall comparison removed from `score`, the whole package still passes, so a skill that misses its mistakes could pass `run` and `check` unnoticed. Two tests meant to cover it stopped doing so in attempt 2, because their stub answers with no `FINDING` line, which is now no verdict: (1) `TestRunCountsMissesAndFalseFlags`, `never`, `echo "all fine"`; (2) `TestCheckRefuses`, `below the bar`, `echo ok`. The spec's test plan names both behaviours. | Mutation `verdicts && r.Recall >= b.recall` to `verdicts` in `skilleval.go:476`: `ok`. The same change to the false-flag bar, to the no-verdict rule and to the recall ratio each fails a test. | Make both stubs answer `FINDING: none`. |
| N3 | nice-to-have | other | Near-forms of a right answer still read as an ID: `FINDING: None`, `FINDING: NONE`, `FINDING: none.`, `FINDING: nothing` (each a false flag on a clean file), and `FINDING: G-1.`, `FINDING: g-1`, `FINDING: G-` (each a miss and a false flag). It never turns a fail into a pass, and the table shows it (`expected none got None fail`), but it distorts the false-flag count. `expect.txt` accepts `None` as an ID the same way. | `idRE`, `skilleval.go:135,436,315`; probe: `None` on the clean file gives `false-flags 1` | Refuse "none" in any other case or with punctuation, and an ID that ends in punctuation. |
| N4 | nice-to-have | other | The name pattern leaves the extension free, so it accepts `case-01.bad`, `case-01.good`, `case-01.violation` and `case-02.G1`; `run` and `check` both pass a skill with `case-02.bad`. It refuses some neutral names a skill may need: `case-01_test.go` (the Go skill has five testing rules), `case-01.d.ts`, `case-01.go.txt`. | `inputRE`, `skilleval.go:139`; probes on the pattern and end to end | Refuse a label as the extension, or require one extension across a skill's cases; decide on `_test.go` before #150. |
| N5 | nice-to-have | other | Nothing says the agent must be isolated. It inherits the whole environment (`HOME`, and `FACTORY_CLONE`, the path of a clone that holds `expect.txt`), so an agent with file tools could read the labels. A model CLI may also load the user's own skills and instructions, which would put the skill back into a `--without-skill` run. | `ask`, `skilleval.go:400-405` (`cmd.Env` not set); probe: the agent saw `HOME` and `FACTORY_CLONE` | State it in `--help`: an agent with no tools and no user configuration. |
| N6 | nice-to-have | other | Go cases named as documented break the repo's build. A folder with `case-01.go` and `case-02.go`, the bad and good version of one function, is a Go package under `skills/`, so `go build ./...` fails with `Expired redeclared in this block`. A folder whose name starts with `_` is skipped by the Go tool and accepted by `skill-eval`. | probe: `skills/go/evals/G-TEST-3/` fails `go build ./...`; `skills/go/evals/_G-TEST-3/` builds and runs | Document the `_` prefix for Go cases, before #150. It fails loudly, so nothing is lost. |
| N7 | nice-to-have | claim-without-proof | The PR body says attempt 2's red log shows "ten malformed answers each read as a clean file". Six did (`Got:[] Pass:true`); the other four were read as IDs and failed. | `docs/work/84/red-2.log` | Fix the PR body (no commit needed). |

No critical findings. Two important findings are open (N1, N2).

**Safety and landing.** None of the findings can lose data, leak a secret by itself, change repos or infrastructure, or get around a guard, so `safety` is `[]`. F10 stays as review 1 judged it: a secret gets there only if a person puts it in the agent command.

**Never worse than `main`:** holds. `main` has no skill evals; the command and the check are new, and no existing check is weakened.

## Read scope

Only the handed set. The probes ran on a copy of `head/` under `out/`, with a local Go toolchain and module cache the brief named, no network and stub agents only.

## Raise the bar (not blocking)

- The word "finding" anywhere else in an answer ("No findings.") voids it, and one voided file fails the run. The Go skill's text uses the word on seven lines, so a model may well repeat it. A rarer marker, or one retry for an answer with no verdict, would save paid runs.
- The fingerprint doesn't cover the prompt's wrapper or the judging rule, so a change to either leaves old results current.
- `NotEvaluated` also names a folder that has `evals/NONE` but no `SKILL.md`, which `check` skips.
- From review 1, still true: a timeout kills only the agent, not its children; the agent's stderr is dropped; `recall NaN` is accepted in `bar.txt` and then fails every run.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (N1 and N2 are open)
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit, `test-macos` included

## Changelog

| Date | Change |
|---|---|
| 2026-12-24 | Review attempt 2 of PR #240 against #84. |
