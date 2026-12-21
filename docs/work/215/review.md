---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#215
created: 2026-12-21
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: claim-without-proof, status: open}
  - {id: F3, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F4, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F5, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F6, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F7, severity: nice-to-have, kind: other, status: open}
  - {id: F8, severity: nice-to-have, kind: other, status: open}
  - {id: F9, severity: nice-to-have, kind: other, status: open}
---

# Work item #215: review against the ticket

**Spec source:** issue #215 and its split-plan comment (https://github.com/ae-lexs/ai-software-factory/issues/215#issuecomment-7897810558); this PR covers done-when 4-10. **Diff:** PR #217, `main...81a8f59e10fbc4640fc8e28f2c6ec6fc1c488cf4`.
**Reviewer:** independent reviewer (Claude), 2026-12-21, spec, diff and PR body, plus the operator's live-check evidence (see Read scope). **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, Done when, Scope and class present; the design decision is the orchestrator's (2026-12-20), cited in the split-plan comment. No separate measurement plan; the live check (done-when 10) stands in for it. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | The split plan is cited; no open needs-human-approval. |
| Definition of done: each item tagged and naming an artifact; Documents row present | Items 4-10 name artifacts (the prompt check, `OUT/prelaunch.log`, golden files, the dry render, the live run). No Documents row in the issue; the PR body adds a Documents table. |

**Grade:** usable as is (done-when 6's "a path outside the child's worktree" is read here to include a path the worktree doesn't hold, since that is #215 (a)'s own defect; see F1).

## Diff stat

`git diff --stat origin/main...81a8f59`: 26 files, +2586 / -141.

| Area | Files | Inside the predicted set? |
|---|---|---|
| New package `internal/prompt` (renderer, check, golden files, tests) | 5 | yes (done-when 4, 6, 8) |
| `internal/run` (render step, record, `--render`, review root) | `cmd.go`, `exec.go`, `render.go`, 4 test files | yes for the prompt step; the review-path changes are a recorded exception (PR body) |
| `internal/runattempt` (prompt check, session check, `prelaunch.log`) | `promptcheck.go`, `prelaunch.go`, `runattempt.go`, 4 test files | yes (done-when 4, 6, 7) |
| Docs | `stages/execute.md`, `templates/compiled-prompt.md` | yes |
| Pin, red logs | `factory.yaml`, `docs/work/215/red-2..5.log` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `a71b47f` | quoted in the PR body (26 failing tests); re-run here on an export of `a71b47f`: `internal/prompt` FAILs `TestRenderExecuteGolden`, `TestRenderReviewGolden`, every `TestCheckRefuses*`, `TestCommands` | yes (before `a64568c`) |
| `4661b4f` | `docs/work/215/red-2.log`: golden and `TestPromptIsSelfContained` lack `--body-file pr-body.md` | yes (before `3eec8df`) |
| `6507944` | `docs/work/215/red-3.log`: review folder root in the run scratch | yes (before `dd93929`) |
| `851d651` | `docs/work/215/red-4.log`: no run folder on a review-start run | yes (before `9d8f7f8`) |
| `6e07651` | `docs/work/215/red-5.log`: review root / reviewer OUT location | yes (before `81a8f59`) |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| The parent renders a self-contained prompt: spec, branch, commands, rules, filled Steps | `internal/run/render.go` (`executeInputs`, `Prompt`), `internal/prompt/prompt.go` (`RenderExecute`), goldens | holds |
| Branch named under the repo standard when null; untyped title refused | `render.go` (`branch`, `typeRE`), `TestPromptNamesANullBranchFromTheStandard` | holds |
| run-attempt runs the prompt check and the session check before every launch, whoever calls it | `runattempt.go` (`prelaunchChecks`), `promptcheck.go` | holds |
| A refused launch writes no launch row; the prompt is put back after a session-check refusal | `prelaunchChecks` runs before the launch row; `restorePrompt`; `TestRefusedLaunchIsNotAnAttempt`, `TestSessionCheckRefusalRestoresThePrompt` | holds, with one unrestored path (F6) |
| `OUT/prelaunch.log` has one line per check and the outcome | `prelaunch.go` (`notef` calls), `promptcheck.go`, `TestPrelaunchLogOnPass` | holds |
| The prompt check refuses an empty section, a placeholder, a path outside the tree, a command outside the allow list | `prompt.Check` | holds for the shapes tested; a relative path the tree lacks passes (F1); other shapes pass (F3) |
| The child never reads or writes the manifest / the vault | prompt text only; `stages/overlays/execute.json` allows `Read`, `Edit`, `Write` on any path and the execute child is unsandboxed | not enforced (F2) |
| The parent records the manifest after the child | `Exec.Head` → `record` (`gh pr list --head`, `git log origin/main..head`, `run (record)` row); `TestHeadRecordsThePullRequestAndCommits`; factory-fixture#5's manifest has the rows | holds |
| Review root outside every sandbox-denied root; reviewer OUT in it | `cmd.go` (`newReviewRoot`), `exec.go` (`reviewOut`, `Review`); review-folder and the sandbox block still refuse overlaps | holds; sandbox guarantees kept (deny-list model unchanged); see F8 |
| Dry render of #149 passes the prompt check, "launches, claims and stores nothing" | evidence on `a838e76`, before `3eec8df` changed `prompt.go`; `RenderDry` can set the manifest's branch | partly (F4) |
| Live check PASS on `81a8f59` | PR body table; [factory-fixture#6](https://github.com/ae-lexs/factory-fixture/pull/6); review PASS committed `f9a95be` | holds for factory-fixture#5, not #1 as specified (F5) |
| CI | `gh pr checks 217`: gitleaks, go, lint, pin-bump, test-linux, test-macos all pass on `81a8f59` (the body still says pending) | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 4 | Parent reads manifest and rules, runs the session check, names the branch, renders everything inline | `render.go`, `promptcheck.go` (`sessionCheck`), goldens | yes |
| 5 | Child reads only worktree and prompt, never the vault; parent records the manifest | record: yes (`Exec.Head`); "never reads or writes": prompt wording only | partly (F2) |
| 6 | Pre-launch prompt check refuses empty section, placeholder, path outside the tree, command outside the allow list (exit 3) | `prompt.Check`, `checkPromptText` (NotReady = 3), `TestPromptCheckRefusalsAtLaunch` | partly (F1, F3) |
| 7 | Attempt log keeps prefix, hooks, deletion guard, prompt check | `OUT/prelaunch.log`; live pre-launch logs show every line in order | yes |
| 8 | Golden files for a fixture and a factory item; one test per refusal | `internal/prompt/testdata/*.golden`, `TestCheckRefuses*` | yes |
| 9 | Dry render of #149 passes the prompt check | passed on `a838e76`; not re-run after the renderer changed in `3eec8df` | yes, on an older renderer (F4) |
| 10 | Live run on factory-fixture#1 reaches the configured stop, review passed, every gate cited | factory-fixture#5 instead; run on `81a8f59` starts at review; execute half on `3eec8df` (later commits touch only the review path: `git diff --stat 3eec8df 81a8f59`) | yes in substance (F5) |
| D | Documents: `run-attempt --help`, `factory run --help`, `stages/execute.md`, `templates/compiled-prompt.md`, `factory.yaml` | all in the diff; `--help` texts match the code (the check's "backticked command of two or more words" is stated); `stages/execute.md` rule 6 states the child "never reads or writes the manifest" and that the prompt "names no path outside the child's worktree", which the quoted spec can (F2) | yes, with F2 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | claims link commits, red logs and factory-fixture PRs; the live evidence is summarised with `(no link)`-style operator records, judged acceptable for an operator check |
| L3 Reading outside the handed set | n/a for this review's verdict; see Read scope | the review-root layout lets a reviewer child read sibling folders (F8) |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | The prompt check passes a prompt that names, by relative path, a file the worktree doesn't hold: exactly #215 (a)'s defect (the B21 prompt named `stages/execute.md`, `standards/hooks-and-checks.md`, `docs/work/<n>/manifest.md`). Only `..` paths are checked; a relative path is assumed inside the tree. A probe prompt whose Standing rules say "Read `stages/execute.md` and `standards/hooks-and-checks.md`" and "Record the result in `docs/work/1/manifest.md`", checked against an empty root, returns no problems. The renderer's `inTree` filter guards its own rule list, but the check, which runs on every launch "whoever calls it", does not. | `internal/prompt/prompt.go` (`Check`, the `..` loop, `absRE`); `TestCheckRefusesARelativePathThatLeavesTheTree` covers only `..` | open: check that each backticked relative path exists in the first root, with the two named exceptions (`pr-body.md` to be written, the conditional `docs/work/<id>/review.md`), and add a refusal test |
| F2 | important | claim-without-proof | Done-when 5 ("the child reads only its worktree and its prompt, and never reads or writes the vault"), the PR body ("The child never reads or writes the manifest") and `stages/execute.md` rule 6 state a property nothing enforces. The execute overlay allows `Read`, `Edit` and `Write` on any path, the execute child runs without `--sandbox`, and no deny rule covers the notes repo or the manifest. The quoted spec is exempt from the check, so an issue that names a vault path reaches the child unchecked (the fixture golden's spec line naming an absolute home path is rendered and passes). | `stages/overlays/execute.json`; `internal/run/exec.go` (`Execute`: no `--sandbox`); `internal/prompt/prompt.go` (spec skip); `internal/prompt/testdata/execute-fixture.golden` | open: give the execute child's overlay copy Read/Edit/Write deny rules for the notes repo and the coordinator scratch (as review-folder does for the reviewer), or narrow the claim in the body and rule 6 to "the prompt needs nothing outside the worktree" |
| F3 | nice-to-have | fail-open | Other shapes the check passes (probe on `prompt.Check`): `$HOME/x` in backticks; `"../x"` and `'../x'` in quotes and `--opt=../x`; `file:/etc/x` and `@/etc/x`; an absolute path whose first segment is not ASCII; commands in a fenced code block, in prose, or chained after an allowed one (`git status && rm -rf x`); `{{TODO}}`. The renderer writes none of these today; the check is the net for when it does. | `internal/prompt/prompt.go` (`absRE`, `homeRE`, `spanRE`, `command`, the `FieldsFunc` split) | open |
| F4 | nice-to-have | claim-without-proof | Done-when 9's evidence is a dry render on `a838e76`; `3eec8df` then changed `internal/prompt/prompt.go` (the `--body-file` text) and `render.go`, so the render that passed is not the head's. The body also says the dry render "stores nothing", while `RenderDry` (through `executeInputs` → `branch`) sets the branch in the named manifest when it is null (`factory run --help` says so). | `git diff --stat a838e76 3eec8df`; `internal/run/render.go` (`RenderDry`, `branch`) | open: re-run `--render 149` on the head, and align the body with `--help` |
| F5 | nice-to-have | claim-without-proof | Done-when 10 names factory-fixture#1; the live check used factory-fixture#5 (and #2), and the body does not say why (#1 is at its retry cap: the `81a8f59` run report parks it at "execute attempt 3"). The `81a8f59` run starts at review; the execute half ran on `3eec8df`. The later commits touch only the review path, so the evidence holds in substance, but "PASS on `81a8f59`" reads as one run on one head. | PR body, live-check table; `git diff --stat 3eec8df 81a8f59` | open: one sentence in the body |
| F6 | nice-to-have | fail-open | When `prelaunch.log` can't be written after the fill (the final "passed" line), `prelaunchChecks` returns exit 3 but leaves the session id in the stored prompt. No launch row is written, but `unlaunched` no longer sees the prompt, so its number is spent: the PR's "prompt numbers count launches" fails on that path. Only the session-check refusal restores. | `internal/runattempt/runattempt.go` (`prelaunchChecks`: `n.err` branch after `fillPrompt`) | open: restore on every refusal after the fill |
| F7 | nice-to-have | other | `reviewOut` loops forever when `os.Lstat` returns an error other than not-exist (for example a permission error on the item's folder in the review root): the loop only stops on `ErrNotExist`. K1 asks for a refusal with its own message. | `internal/run/exec.go` (`reviewOut`) | open |
| F8 | nice-to-have | other | The review root under the account's home is never removed: each run leaves its handed sets (with a `deny.txt` copy of the deny list) and every reviewer OUT (snapshot, overlay, `prelaunch.log`), and an empty root on runs that never review. A reviewer child can also read sibling folders there (other items' handed sets, every OUT's factory snapshot), since the sandbox and overlay deny only named roots. No guard is weakened; the handed set is just wider than `stages/review.md` describes. | `internal/run/cmd.go` (`newReviewRoot`); `internal/sandbox/sandbox.go` (deny-list block); `internal/reviewscope/reviewscope.go` (overlay deny rules) | open |
| F9 | nice-to-have | other | `store` deletes a stored prompt that was never launched, and `restorePrompt` rewrites one; the standing rule "Stored prompts and reports are never edited" (`stages/review.md`) has no recorded exception for an unlaunched prompt. The reason (B22) is sound; it should be written down beside the rule. | `internal/run/render.go` (`store`, `unlaunched`); `internal/runattempt/runattempt.go` (`restorePrompt`) | open |

Every fail-open instance of the prompt check found in this pass is listed in F1 (relative paths the tree lacks) and F3 (the rest).

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Issue #215 and its split-plan comment (GitHub) | the spec | yes, the verdict |
| PR #217 body (GitHub) | claims to check | yes (F2, F4, F5) |
| The PR's tree at `81a8f59` and `git diff origin/main...81a8f59`; an export of `a71b47f` | the change, red-first re-run | yes |
| `go test -count=1` and `go vet` on `internal/prompt`, `internal/run`, `internal/runattempt` at the head (all ok, go1.26.11 darwin/arm64); a local probe test calling `prompt.Check` | test status; F1, F3 probes | yes (F1, F3) |
| `gh pr checks 217` | CI on the head | yes |
| Operator evidence (not public): the live-check run logs and pre-launch logs, the dry-render log and prompt, the gate and native-test logs for `81a8f59`, the `81a8f59` run report, factory-fixture#5's manifest log | the PR body's live-check and dry-render claims | yes (F4, F5; DoD 7, 10) |

## Raise the bar (not blocking)

- `Check` counts an empty fenced block and a lone `---` as section content; an empty section that holds only those passes.
- `record` reads the first open PR whose head branch matches by name only; `--author` or a head-repo filter would rule out a fork's same-named branch.
- `newReviewRoot` could be made lazily on the first review, so runs that never review leave nothing.
- The PR body's "CI: pending" is stale: every check passes on `81a8f59`.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1, F2 open)
- [x] Every document in the definition of done updated and matching the code (rule 6's wording: F2)
- [x] Head green before this commit: `gh pr checks 217` all pass on `81a8f59`

**Verdict: FAIL** (F1, F2 important, open).

## Changelog

| Date | Change |
|---|---|
| 2026-12-21 | Review attempt 1 of PR #217 against #215 (planned PR 2 of 2). |
