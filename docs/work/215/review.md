---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#215
created: 2026-12-21
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: important, kind: claim-without-proof, status: fixed}
  - {id: F3, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F4, severity: nice-to-have, kind: claim-without-proof, status: fixed}
  - {id: F5, severity: nice-to-have, kind: claim-without-proof, status: fixed}
  - {id: F6, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: F7, severity: nice-to-have, kind: other, status: fixed}
  - {id: F8, severity: nice-to-have, kind: other, status: open}
  - {id: F9, severity: nice-to-have, kind: other, status: fixed}
  - {id: N1, severity: important, kind: docs-code-mismatch, status: open}
  - {id: N2, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N3, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N4, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: N5, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item #215: review against the ticket

**Spec source:** issue #215 and its split-plan comment (https://github.com/ae-lexs/ai-software-factory/issues/215#issuecomment-7897810558); this PR covers done-when 4-10. **Diff:** PR #217, `main...7a61e7267f39f741d7ad93e32c58de7e2043678e`.
**Reviewer:** independent reviewer (Claude), 2026-12-21, new context: spec, diff, PR body (with its Attempt 2 section), review 1 at `a65c4c8`, plus the operator's live-check evidence (see Read scope). **Attempt:** 2

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, Done when, Scope and class present; the design is the orchestrator's (2026-12-20), cited in the split-plan comment. The live check (done-when 10) stands in for a measurement plan. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | The split plan is cited; no open needs-human-approval. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Items 4-10 name artifacts. No Documents row in the issue; the PR body's Documents table is used as row D. |

**Grade:** usable as is (done-when 6's "a path outside the child's worktree" read, as in review 1, to include a path the worktree doesn't hold).

## Diff stat

`git diff --stat origin/main...7a61e72`: 31 files, +3033 / -212. Attempt 2 (`a65c4c8..7a61e72`): 15 files, +398 / -32.

| Area | Files | Inside the predicted set? |
|---|---|---|
| `internal/prompt` (renderer, check, goldens, tests) | `prompt.go`, `prompt_test.go`, 3 goldens | yes (done-when 4, 6, 8) |
| `internal/run` (render step, record, `--render`, review root; attempt 2: `executeOverlay`, `NotesRepo`, Lstat errors) | `cmd.go`, `exec.go`, `render.go`, 6 test files | yes; the review-path changes are the recorded exception |
| `internal/runattempt` (prompt check, session check, `prelaunch.log`; attempt 2: the F6 restore) | `promptcheck.go`, `prelaunch.go`, `runattempt.go`, 4 test files | yes |
| Docs | `stages/execute.md`, `stages/review.md`, `templates/compiled-prompt.md` | yes (`stages/review.md` is F9's fix) |
| Pin, red logs, review 1 | `factory.yaml`, `docs/work/215/red-2..6.log`, `docs/work/215/review.md` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `a71b47f` | PR body (26 failing tests); checked in review 1 | yes (before `a64568c`) |
| `4661b4f`, `6507944`, `851d651`, `6e07651` | `docs/work/215/red-2..5.log`; checked in review 1 | yes |
| `46f4a27` | `docs/work/215/red-6.log`: `TestEarlierReviewIsNamedOnlyWhenThere`, `TestCheckRefusesARelativePathNotInTheTree` (the B21 shapes `stages/execute.md`, `standards/hooks-and-checks.md`, `docs/work/1/manifest.md` got `[]`), `TestCheckAllowsAFileTheChildWrites`, `TestCheckRefusesTheReviewsOtherShapes`, `TestExecuteOverlayDeniesTheNotesAndTheClone`, `TestReviewOutRefusesAnUnreadableFolder` (5 s timeout) | yes (before `59d7ba6`) |

## Claims checked against the diff

| Ticket or body claim | Where it holds | Result |
|---|---|---|
| F1: every backticked path must exist in the child's tree, but for `prompt.Writes` | `prompt.Check` (`missing`, `pathSpanRE`, `section != ""`), `TestCheckRefusesARelativePathNotInTheTree`; probe on a copy of `prompt.go` | holds for the B21 shapes (a backticked, extension-bearing path inside a section); header lines, prose, extensionless names and multi-word spans are not checked (N2) |
| F1: the earlier-review line only when the tree has it; D9 paths as plain text | `render.go` (`EarlierReview` via `inTree`), `prompt.go` (`earlier`, `stopPaths`); the review is committed into the same worktree (`commitReview`), so a retry sees it | holds |
| F2: the execute launch's overlay copy denies Read and Edit on the notes repo and the clone, as given and resolved; `FACTORY_NOTES_REPO` required | `exec.go` (`executeOverlay`, `Execute`), `cmd.go` (`Main` loop); the live run's copy holds four `Read(//…/**)`/`Edit(//…/**)` rules, same format as `reviewscope.go`, and they survive into run-attempt's `OUT/overlay.json` | holds; work roots outside the notes repo are not denied (N3); the wiring has no test (N5) |
| F2: rule 6 and the body claim only what is enforced | `stages/execute.md` rule 6 names the overlay deny and the unenforced scratch and Bash | holds for rule 6's enforcement sentence; `factory run --help` keeps the old claim (N1) |
| F3: `$HOME`, `${HOME}`, quoted and `--opt=` `..`, each chain link | `homeVarRE`, the `FieldsFunc` split, `chainRE`/`link`; `TestCheckRefusesTheReviewsOtherShapes` | holds; fenced/prose commands, `file:`/`@` paths, non-ASCII names still pass, as the body says (F3 open) |
| F4: #149 dry render re-run on the head | operator log: `--render 149` on `7a61e72`, `render: prompt check: passed`, exit 0; body now says a null branch is set in the given manifest | holds |
| F5: why not factory-fixture#1 | body: #1 used both attempts; the run reports show its launch refused at "execute attempt 3" | holds |
| F6: restore on a pre-launch-log failure after the fill | `runattempt.go` (`prelaunchChecks`: `n.err != nil && err == nil` → `restorePrompt`) | holds; no test, said so |
| F7: Lstat errors returned | `exec.go` (`outDir`, `reviewOut`), `TestReviewOutRefusesAnUnreadableFolder` | holds |
| F9: the unlaunched-prompt exception written down | `stages/review.md`, Standing rules | holds |
| Live check on `7a61e72`: PASS | operator logs of three runs on `7a61e72`; [factory-fixture#8](https://github.com/ae-lexs/factory-fixture/pull/8); run reports: #7 parked on a github.com connect timeout, then on a failed tracker set-stage, then "review PASS: Alexis merges (the run has no --agent-merge)"; every pre-launch log has the prompt check and session check passed | holds |
| CI on the head | `gh pr checks 217` on `7a61e72`: gitleaks, go, lint, pin-bump, test-macos pass; test-linux pending at review time | pending (one check) |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 4 | Parent reads manifest and rules, runs the session check, names the branch, renders everything inline | `render.go`, `promptcheck.go`, goldens; unchanged since review 1 | yes |
| 5 | Child reads only worktree and prompt, never the vault; parent records the manifest | record: `Exec.Head`; vault: `executeOverlay` denies the notes repo for file tools (Bash unsandboxed, stated in rule 6) | yes, within what rule 6 states |
| 6 | Prompt check refuses empty section, placeholder, path outside the tree, command outside the allow list (exit 3) | `prompt.Check`, `checkPromptText`; the B21 prompt shape is now refused | yes (residual shapes: N2, F3) |
| 7 | Attempt log keeps prefix, hooks, deletion guard, prompt check | live pre-launch logs of the `7a61e72` runs (two execute, one review) | yes |
| 8 | Golden files and one test per refusal | goldens re-recorded; new refusal tests above | yes |
| 9 | Dry render of #149 passes the prompt check | on `7a61e72` | yes |
| 10 | Live run reaches the configured stop, review passed, every gate cited | factory-fixture#7 on `7a61e72` (#1 is at its cap, F5) | yes |
| D | Documents: `run-attempt --help`, `factory run --help`, `stages/execute.md`, `templates/compiled-prompt.md`, `factory.yaml` | `run-attempt --help` not updated for attempt 2's check; `factory run --help` and rule 6 overstate (N1); the rest match | no (N1) |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | the attempt-2 claims link commits, the red log and factory-fixture#8; the live runs are operator records |
| L3 Reading outside the handed set | n/a for the verdict; see Read scope | F8 (sibling folders in the review root) still stands |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | Review 1: a relative path the tree lacks passed the check. | `prompt.Check` now calls `missing` on each backticked span in a section; red `46f4a27`, green `59d7ba6` | fixed (what is still not checked: N2) |
| F2 | important | claim-without-proof | Review 1: "never reads or writes the vault" was unenforced. | `executeOverlay` deny rules, `FACTORY_NOTES_REPO` required, rule 6's "Not enforced" sentence | fixed (`factory run --help`'s leftover claim: N1) |
| F3 | nice-to-have | fail-open | Review 1's other shapes. `$HOME`, quotes, `--opt=` and chains fixed; fenced and prose commands, `file:` and `@` paths, non-ASCII names still pass, as the body says. | `TestCheckRefusesTheReviewsOtherShapes` | open (partly fixed; not blocking) |
| F4 | nice-to-have | claim-without-proof | Dry render on an older renderer. | re-run on `7a61e72`, passed; body aligned with `--help` | fixed |
| F5 | nice-to-have | claim-without-proof | Live check item not #1, unexplained. | body explains the cap | fixed |
| F6 | nice-to-have | fail-open | No restore on a log-write failure after the fill. | `prelaunchChecks` | fixed (untested, stated) |
| F7 | nice-to-have | other | `reviewOut` looped on an Lstat error. | `outDir`, `reviewOut`, new test | fixed |
| F8 | nice-to-have | other | Review roots never removed; siblings readable. | body: left for Alexis | open (not blocking) |
| F9 | nice-to-have | other | The never-edited rule had no unlaunched-prompt exception. | `stages/review.md` | fixed |
| N1 | important | docs-code-mismatch | Three Documents-row documents no longer match the code after attempt 2. (1) `run-attempt --help` (`internal/runattempt/runattempt.go`, the "prompt check and the session check" paragraph) still lists the refusals as of attempt 1: it has no "a backticked path the tree doesn't hold, but the files the child writes (`pr-body.md`, `review.md`)", and it says a command is refused only as "a backticked command of two or more words", while `command`/`link` now refuse a one-word link after `&&`, `\|\|`, `;` or `\|` (`gh pr list \| sh` refuses `sh`). (2) `factory run --help` (`internal/run/cmd.go`) still says the rendering is "so the child reads only its worktree and its prompt", the claim F2 narrowed elsewhere (the scratch isn't denied, Bash is unsandboxed). (3) `stages/execute.md` rule 6 says "Every path it names in backticks is in the child's worktree", but the check exempts every line before the first `##` heading, and the renderer's own header names `prompt-execute-1.md` in `**Previous:**` on every second attempt, which the tree doesn't hold (`execute-factory.golden`; the live factory-fixture#7 `prompt-execute-2.md`); extensionless names and paths inside multi-word spans are not checked either (N2). stages/review.md: a Documents-row document that contradicts the code is an important finding. | `runattempt.go` help; `cmd.go` help; `stages/execute.md` rule 6; `prompt.go` (`Check`, `pathSpanRE`, `chainRE`); `internal/prompt/testdata/execute-factory.golden` | open: update the run-attempt help with the in-tree rule, its `Writes` exception and the header exemption, and the chain-link rule; narrow the run help's sentence; word rule 6 as "every path the prompt's sections name in backticks, with a file extension or a trailing slash" (or check the header's fields too and drop `Previous` from it) |
| N2 | nice-to-have | fail-open | Shapes the in-tree check still passes (probe on a copy of `prompt.go`, checked against a temp tree holding only `docs/x.md`): any line before the first `##` (`Read \`stages/execute.md\` first.` passes, not only the `Previous` field); unbackticked paths in prose and Markdown link targets (`[the rules](stages/execute.md)`); names with no extension and no trailing slash (`docs/work/1/manifest`, `scripts/session-check`, `docs/work/1`); paths inside a multi-word span (`make -f stages/x.mk test`, `git diff -- docs/work/1/manifest.md`); a symlink in the tree to a file or folder outside it (`os.Stat` follows it); and `review.md` and `pr-body.md` pass in every prompt, whatever its stage. The other way (fails closed): a dotted identifier or a host in backticks (`prompt.Check`, `github.com`, `stages.review.scope`) is refused as a missing path. The renderer writes none of these today, and the live prompts and the #149 render pass. The rendered Goal tells the child "Every file this prompt names is in it", and prompt rule 7 makes a missing named file a stop, so the `Previous` field could stop a careful child. | `prompt.go` (`Check`: `section != ""`; `pathSpanRE`; `missing`: `os.Stat`, `slices.Contains(o.Writes, s)`) | open |
| N3 | nice-to-have | fail-open | `executeOverlay` denies `FACTORY_NOTES_REPO` and the clone, not the item's work root (`FACTORY_REPOS`), `FACTORY_PROMPTS` or `FACTORY_REPORTS`. `docs/ADOPTING.md` §6 allows work roots outside a notes repo ("When the work roots live in a notes repo, …"); there the manifest and the stored prompts stay readable and editable by the execute child's file tools. Here they are inside the notes repo, so the live run was covered. | `internal/run/exec.go` (`executeOverlay`); `docs/ADOPTING.md` §6 | open: add `filepath.Dir(filepath.Dir(it.Path))` (the work root), and the prompts and reports folders when set, to the denied roots |
| N4 | nice-to-have | docs-code-mismatch | `factory run` (and so `--render`) now refuses without `FACTORY_NOTES_REPO`, while the config help (`internal/config/config.go`, "optional: the notes repo that holds the work roots") and `docs/ADOPTING.md` §6 (`# optional: make install-notes-hook`) still call it optional. Neither file is in the Documents row; an adopter with no notes repo learns it from the refusal. | `cmd.go` (`Main` loop); `config.go` help; `docs/ADOPTING.md` §6 | open |
| N5 | nice-to-have | test-gap | No test drives `Exec.Execute`, so going back to the stage overlay (`--overlay` the clone's `stages/overlays/execute.json` in place of `ov`) leaves every test green; `TestExecuteOverlayDeniesTheNotesAndTheClone` covers only `executeOverlay`. The wiring's evidence is the live run's overlay copy. Same for the F6 restore (stated in the body). | `internal/run/exec.go` (`Execute`); `internal/run/attempt2_215_test.go` | open |

Every instance found of each kind: docs-code-mismatch in N1 (the three Documents-row files) and N4 (two files outside the row); the check's fail-open shapes in F3 and N2; the overlay's coverage in N3.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Issue #215 and its split-plan comment (GitHub) | the spec | yes, the verdict |
| PR #217 body (GitHub), with its Attempt 2 section | claims to check | yes (N1, F4, F5) |
| Review 1 (`docs/work/215/review.md` at `a65c4c8`) | the findings to re-check | yes |
| The tree at `7a61e72`, `git diff origin/main...7a61e72` and `a65c4c8..7a61e72`; `docs/ADOPTING.md`, `internal/config/config.go`, `internal/reviewscope/reviewscope.go`, `schemas/review.schema.yaml` | the change and the docs it touches | yes (N1-N5) |
| `go vet` and `go test -count=1` on `internal/prompt`, `internal/run`, `internal/runattempt` at `7a61e72` (all ok, go1.26.11 darwin/arm64); a probe test calling `prompt.Check` on a copy of `prompt.go` | test status; N2 | yes (N2) |
| `gh pr checks 217` | CI on the head | yes |
| Operator evidence (not public): the three run logs and the run reports on `7a61e72`, the pre-launch logs of those launches, the execute overlay copy and run-attempt's `OUT/overlay.json` from the first run, factory-fixture#7's `prompt-execute-2.md`, the #149 dry-render log and prompt, the gate log for `7a61e72` (PASS) | the live-check, dry-render and overlay claims | yes (F2, F4, F5, N1; DoD 7, 9, 10) |

## Raise the bar (not blocking)

- `stages/review.md`'s new changelog row (2026-12-21) sits between two 2026-12-12 rows; the table reads newest first.
- `prompt_test.go`'s `tree()` still adds `.github/workflows/` to the golden trees, which the prompt no longer names in backticks.
- The overlay copy and run-attempt's OUT sit beside the worktree in the run scratch, which the file tools may edit (rule 6 says the scratch is not denied); a copy outside the scratch, or a `Read`/`Edit` deny on the item's run folder minus `wt/`, would close that.
- `executeOverlay` could refuse when a denied root holds the worktree (a scratch root inside the notes repo would deny the child its own tree).

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (N1 open)
- [ ] Every document in the definition of done updated and matching the code (N1)
- [ ] Head green: `gh pr checks 217` on `7a61e72`, five pass, test-linux pending at review time

**Verdict: FAIL** (N1 important, open). F1 and F2 are fixed.

## Changelog

| Date | Change |
|---|---|
| 2026-12-21 | Review attempt 2 of PR #217 against #215 (planned PR 2 of 2). |
