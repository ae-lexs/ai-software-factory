---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#218
created: 2026-12-22
findings:
  - {id: F1, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F2, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F3, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F4, severity: nice-to-have, kind: claim-without-proof, status: fixed}
  - {id: N1, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: N2, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 218: review against the ticket

**Spec source:** issue #218. **Diff:** PR #219, `main...3c93b8a538cc46fb803ed5052aee394e20758809`, base `16944ea`. Planned PR 1 of 2: part (a), done-when 1 and 2. Part (b) is out of scope and not graded.
**Reviewer:** independent Claude agent, 2026-12-22, fresh context: spec, diff, PR body, review 1 and the head's tree with history. **Attempt:** 2

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, done-when, scope and class are present. There is no measurement plan; part (a) measures nothing |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | The follow-up and its split are attributed to Alexis, 2026-12-21; no open decision in the text |
| Definition of done: each item tagged and naming an artifact; Documents row present | Done-when 1 names the three documents, done-when 2 the test. Items are not tagged and there is no separate Documents row |

**Grade:** usable as is for part (a).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Help texts and parsers | `internal/run/cmd.go`, `internal/runattempt/runattempt.go` | yes |
| Stage document | `stages/execute.md` | yes |
| Tests and evidence | `cmd/factory/help218_test.go`, `internal/run/flags218_test.go`, `internal/runattempt/help218_test.go`, `docs/work/218/red-1.log`, `red-2.log`, `review.md` | yes |
| Comment and pin | `internal/prompt/prompt.go` (comment only), `factory.yaml` (0.24.1) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `b82ab6a` (attempt 1) | `docs/work/218/red-1.log`: missing help text, in both help tests. Re-run on that commit: the same failures | yes, it is the parent of `b81c9eb`. It also holds the parser tables, which the PR body discloses; both `--help` outputs are byte-identical to those at `16944ea` |
| `3e6b893` (attempt 2) | `docs/work/218/red-2.log`: seven rows fail, each only because the help lacks the words. Re-run on that commit: the same seven | yes, it is the parent of `3c93b8a`, and changes only the test and the log |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| `run-attempt --help`: what the prompt check refuses | `internal/prompt/prompt.go`, `Check`, `missing`, `command`, `link`. About 50 inputs probed, as an execute child and as a sandboxed reviewer | holds, but for the shapes in N1 |
| `run-attempt --help`: what it skips (frontmatter, headings outside a fence, fence lines, the quoted spec; the header for missing paths only) | Same probes: each skipped part gives no problem, and a header body line still gives placeholder, path, command and empty-item problems | holds |
| `factory run --help`: the overlay copy denies Read and Edit on the notes repo and the factory clone, and nothing else holds the execute child | `internal/run/exec.go`, `executeOverlay`; `stages/overlays/execute.json` allows the file tools with no path limit, and Bash for `git`, `make` and `gh`; the execute launch passes no `--sandbox` | holds |
| Rule 6: which paths are held to the worktree, and the three parts that aren't | `Check`, `missing` | holds, but for the shapes in N1 |
| `--help` is also `-h` and `help`; the first argument only for `run`, alone for `run-attempt` | `config.IsHelp`, `runattempt.IsHelp`; run by hand | holds |
| What the parsers accept doesn't change | `run`: the old and new `parse` gave the same result and error on 2,000,000 generated argument lists, 10,240 of them accepted. `run-attempt`: the only change in `parseFlags` is that the same map comes from a method | holds |
| The flag test reads the parser's own list | `run.Flags` reads `flagTable`, `runattempt.Flags` reads the map `parseFlags` uses; both parsers refuse a flag outside it. `--help` is added by the test, because `main` reads it | holds |

**Mutations of the head, each caught:** a flag added to either parser; a flag removed from either parser; `--out`'s entry removed from `run-attempt`'s help; an unknown flag added to `run`'s entries and to `run-attempt`'s synopsis; `Check` no longer skipping headings.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The three documents say what the check refuses, what it skips, and what is and isn't enforced on the child | Claims above. The remaining gaps are shapes no rendered execute prompt's fixed text holds (N1) and one loose sentence (N2) | yes |
| 2 | A test, red first, holds each help text to its parser's flags; other commands' flags are declared | `TestHelpNamesTheFlags`, `TestFlagProblems`, `TestParseReadsTheFlagTable`; mutations above | yes |
| D | Documents: `run-attempt --help`, `factory run --help`, `stages/execute.md`, `factory.yaml` | All in the diff, and they match the code but for N1 and N2 | yes |

The ADR amendment check passes (no ADR changed). The public-artifact check passes on the PR body, `red-2.log` and review 1 with its built-in patterns; the private-name list was not available here.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | claims carry a link, a PR reference or a commit SHA |
| L3 Reading outside the handed set | listed below; nothing rests on a source a reader can't check | Read scope |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | docs-code-mismatch | Review 1: rule 6 was false for the quoted spec. It now names three parts that aren't held to the worktree: the quoted spec, the header and heading lines. Not safety. | `stages/execute.md` rule 6; probed | fixed |
| F2 | important | docs-code-mismatch | Review 1: the help didn't say heading lines are skipped, and said the opposite for the header's title. It now lists heading lines outside a fence and a fence's opening and closing lines as not checked, and excepts the title. The new rows run the check. Not safety. | `internal/runattempt/runattempt.go`, `Help`; `TestHelpSaysWhatThePromptCheckDoes` | fixed |
| F3 | nice-to-have | docs-code-mismatch | Review 1's three imprecisions: what counts as a command, the home-path forms, and the `Opts.Exists` comment. All three now match. | `Help`; `internal/prompt/prompt.go`, `Opts` | fixed |
| F4 | nice-to-have | claim-without-proof | Review 1: the red block was an unmarked excerpt. The PR body now says it is one and that the log has every failing row. | PR body, "Red first" | fixed |
| N1 | nice-to-have | docs-code-mismatch | The path shape is stated a little wider than the code's. (1) `run-attempt --help` defines a path as "a name with no space that ends in a file extension or a slash". Not refused, though they fit: a glob (`a/*.md`), a URL that ends in `.md`, and an extension that starts with a digit or is longer than eight characters (`a.7z`, `a.markdownish`). Its "Not seen, among others" leaves room for these. (2) Rule 6 says "every path" of that shape is in the worktree and the check refuses one that isn't; the same shapes pass, and so does a path inside a longer backticked command. Rule 6 points to the help for what isn't seen. (3) For a sandboxed reviewer, `../spec.md` in the handed set passes, though the help's fourth item says DIR must hold it. The fixed text of the rendered execute prompt has no glob or URL in backticks. | `prompt.go`: `pathSpanRE`, `missing`; probed | open |
| N2 | nice-to-have | docs-code-mismatch | `factory run --help` says of each child's prompt that "the child needs nothing outside its worktree and its prompt". That is true of the execute child. The review child needs the handed set, the folder above its workdir, as the same help says further down. The sentence around it already described only the execute prompt on `main`. | `internal/run/cmd.go`, `Help`; `prompt.go`, `RenderReview` | open |

Every instance found of each kind is listed: docs-code-mismatch still open in N1 (three places) and N2 (one). No critical or important finding is open, and none is a safety finding: the change is text, tests and how two parsers hold their flag lists, and no check is weaker.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Git history of the head (`16944ea`, `b82ab6a`, `3e6b893`) | red first, the old parser, the old help texts | yes: red-first proof and the parser comparison |
| PR #219 on GitHub (head, body, check runs) | the handed body and head are the current ones; CI state | yes: gate row |

## Raise the bar (not blocking)

- The PR body gives gate and native-run results up to `fa68d69` only. A line for `3c93b8a`, with the CI run's link, would let a reader check the final head.
- A row for a glob in `TestHelpSaysWhatThePromptCheckDoes`, with a few words in the help, would close most of N1.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code (N1 and N2 are nice-to-have)
- [ ] Head still green after this commit. Before it, all six checks passed on `3c93b8a`: gitleaks, go, lint, pin-bump, test-linux, test-macos ([run](https://github.com/ae-lexs/ai-software-factory/actions/runs/50945230283))

**Verdict: PASS** (attempt 2: nothing critical or important open, no safety finding; two nice-to-haves open).

## Changelog

| Date | Change |
|---|---|
| 2026-12-22 | Review attempt 2 of PR #219 against #218. |
