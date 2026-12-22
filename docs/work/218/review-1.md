---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#218
created: 2026-12-22
findings:
  - {id: F1, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F2, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F3, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F4, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 218: review against the ticket

**Spec source:** issue #218. **Diff:** PR #219, `main...fa68d69cabaec0c5634c09f073314eaffd72d9c9`, base `16944ea`. Planned PR 1 of 2: part (a), done-when 1 and 2. Part (b) is out of scope and not graded.
**Reviewer:** independent Claude agent, 2026-12-22, fresh context: spec, diff, PR body and the head's tree with history. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, done-when, scope and class are present. No separate measurement plan; nothing in part (a) is measured |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | The follow-up and its split are attributed to Alexis, 2026-12-21; no open decision in the text |
| Definition of done: each item tagged and naming an artifact; Documents row present | Done-when 1 names the three documents; done-when 2 names the test. Items are not tagged and there is no separate Documents row |

**Grade:** usable as is for part (a).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Help texts and parsers | `internal/run/cmd.go`, `internal/runattempt/runattempt.go` | yes |
| Stage document | `stages/execute.md` | yes |
| Tests and red log | `cmd/factory/help218_test.go`, `internal/run/flags218_test.go`, `internal/runattempt/help218_test.go`, `docs/work/218/red-1.log` | yes |
| Comment and pin | `internal/prompt/prompt.go` (comment only), `factory.yaml` (0.24.1) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `b82ab6a` | `docs/work/218/red-1.log`: both help tests fail on missing help text. Re-run on that commit: same failures | yes, before `b81c9eb`. The commit also holds the parser tables, which the PR body discloses. Both `--help` outputs at `b82ab6a` are identical to those at `16944ea` |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| `run-attempt --help` gives the missing-path refusal, its two exempt files, the header exemption and the one-word link of a chain | `internal/runattempt/runattempt.go`; probed through `prompt.Check` | holds |
| `run-attempt --help` says every other rule covers the header, and lists what is not checked | `Check` skips every heading line | does not hold (F2) |
| `factory run --help` says what holds the execute child, and that its file tools and Bash can reach further | `executeOverlay`, `stages/overlays/execute.json` | holds |
| Rule 6 says which paths are held to the worktree | `Check` skips the quoted spec, which is in a section | does not hold (F1) |
| The help test reads the parser's own list | `run.Flags` reads `flagTable`; `runattempt.Flags` reads the map `parseFlags` uses. `--help` is added by the test, because `main` reads it, not the parsers | holds |
| What the parsers accept doesn't change | `run`: old and new `parse` gave the same result and error on 2,000,000 random argument lists, 349,964 of them accepted. `run-attempt`: the same map, moved to a method | holds |
| `--help` is also `-h` and `help`; first argument only for `run`, alone for `run-attempt` | `config.IsHelp`, `runattempt.IsHelp`; run by hand | holds |

**Mutations of the head, each caught by the tests:** a flag added to either parser; a flag removed from either parser; a help entry removed from either text; an unknown flag added to `run`'s entries, to its prose, and to `run-attempt`'s synopsis.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The three documents say what the check refuses, what it skips, and what is and isn't enforced | `factory run --help` does. `run-attempt --help` misses one skip and contradicts it (F2). Rule 6 misses the quoted spec (F1) | no |
| 2 | A test, red first, holds each help text to its parser's flags; other commands' flags are declared | `TestHelpNamesTheFlags`, `TestFlagProblems`, `TestParseReadsTheFlagTable`; mutations above | yes |
| D | Documents: `run-attempt --help`, `factory run --help`, `stages/execute.md`, `factory.yaml` | All in the diff; two don't fully match the code (F1, F2) | no |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | claims carry a link, a PR reference or a commit SHA; see Raise the bar for the gate results |
| L3 Reading outside the handed set | listed below; no verdict rests only on it | Read scope |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | docs-code-mismatch | Rule 6's new sentence is false for the quoted spec. It says "Every path its sections name in backticks, with a file extension or a trailing slash, is in the child's worktree: the prompt check refuses one that isn't", with only the two written files and the header as exceptions. The quoted spec is in a section (`## Spec`), and `Check` skips its quoted lines under every rule. An issue that names a file to create, or a pattern such as `docs/work/<n>/manifest.md`, breaks the sentence. This is the same fault as #215 review 2's N1 (3), with a different exemption missing. Fix: say that the quoted spec isn't checked. | `stages/execute.md` rule 6; `internal/prompt/prompt.go`, `Check` (`section == "Spec"`). Issue #215's body rendered with `RenderExecute` passes the check; the same text unquoted is refused for names including `docs/work/<n>/manifest.md`, `docs/work/<n>/context.md` and `session-check.sh` | open |
| F2 | important | docs-code-mismatch | `run-attempt --help` doesn't say that heading lines are skipped, and says the opposite for the header. `Check` moves past every Markdown heading outside a fence before any path, placeholder or command rule runs. The help says of the header that "every other rule covers it", which is false for its title line, and "Not checked: the frontmatter, and a quoted spec" reads as the full list. Done-when 1 asks for what the check skips. The rendered prompts' own headings are harmless; run-attempt also checks prompts written another way. Lines that open or close a code fence are skipped too. Fix: add both to the "Not checked" list, except the title from "every other rule", and add a heading row to `TestHelpSaysWhatThePromptCheckDoes`. | `internal/runattempt/runattempt.go`, `Help`; `internal/prompt/prompt.go`, `Check` (the `headingRE` and fence branches). An outside absolute path, a home path, `<foo>` and `rm -rf x` in backticks give no problem in a `#` title; the absolute path and the command also give none in a `##` or `###` heading. The same path and command in a header body line give two | open |
| F3 | nice-to-have | docs-code-mismatch | Smaller imprecisions of the same kind. (1) `run-attempt --help` says a span of two or more words that no rule gives is refused; only one whose first word looks like a command is (`Foo bar` passes), and the same holds for a later link of a chain (`SH` passes). (2) The help gives two home-path forms; another user's home and the braced form of the HOME variable are refused too. (3) The changed comment on `Opts.Exists` says every path-shaped name in the sections must exist, and omits the quoted spec, as in F1. | `prompt.go`: `cmdRE`, `link`, `homeRE`, `homeVarRE`, the `Exists` comment | open |
| F4 | nice-to-have | claim-without-proof | The PR body's red block is an excerpt that isn't marked as one: it shows two of the ten failing rows of the second test, and not the two exempt-file failures. The linked log is complete. | PR body, "Red first"; `docs/work/218/red-1.log` | open |

Every instance found of each kind is listed: docs-code-mismatch in F1, F2 and F3 (three places); claim-without-proof in F4. `factory run --help` has none.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| Git history of the head (`16944ea`, `b82ab6a`, `fa68d69`) | red first, old parser, old help texts | yes: red-first proof and the parser comparison |
| Issue #215's body (GitHub) | a real spec to render for F1 | supporting example only; the code alone shows F1 |
| PR #219's check runs (GitHub) | CI state | yes: gate row |

## Raise the bar (not blocking)

- The gate and native-run results in the PR body name commits but link no log. A reader can't check them from the SHA alone; the CI run link would help.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1, F2 open)
- [ ] Every document in the definition of done updated and matching the code (F1, F2)
- [ ] Head still green after this commit. Before it, all six checks passed on `fa68d69`: gitleaks, go, lint, pin-bump, test-linux, test-macos

**Verdict: FAIL** (attempt 1: two important findings open, F1 and F2; nothing critical, no safety finding). Both are text fixes, plus one test row.

## Changelog

| Date | Change |
|---|---|
| 2026-12-22 | Review attempt 1 of PR #219 against #218. |
