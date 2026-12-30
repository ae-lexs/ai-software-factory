---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#294
created: 2026-12-29
attempt: 2
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: important, kind: fail-open, status: fixed}
  - {id: F3, severity: important, kind: other, status: fixed}
  - {id: F4, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F5, severity: important, kind: other, status: fixed}
  - {id: F6, severity: nice-to-have, kind: other, status: open}
  - {id: F7, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F8, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F9, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F10, severity: nice-to-have, kind: other, status: open}
  - {id: F11, severity: important, kind: fail-open, status: open}
  - {id: F12, severity: nice-to-have, kind: other, status: open}
---

# Work item 294: review against the ticket

**Spec source:** issue #294. **Diff:** PR #298, `main...65068c3b96c1b64650d883f8d6124fd5929c4d4d`.
**Reviewer:** a fresh-context agent, 2026-12-29, given the spec, the diff, the change since review 1, review 1, the PR body, the CI summary, the stage's rules and lenses, and a disposable clone. **Attempt:** 2

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem, decision and done-when are there. No test plan or measurement plan section. |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Yes: one orchestrator decision, two decided at spec |
| Definition of done: each item tagged and naming an artifact; Documents row present | Numbered 1 to 7, checkable; 7 is the documents row; no tags |

**Grade:** usable with the gaps above. None of them caused a finding.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Checker, command and wrapper | `internal/prbody/`, `cmd/factory/`, `scripts/pr-body-check.sh`, their tests | yes |
| Review folder | `internal/reviewscope/` | yes |
| Prompt | `internal/prompt/prompt.go`, four golden files | yes |
| Run fixture | `scripts/tests/run-parked.test.sh` | yes |
| Documents | `stages/execute.md`, `stages/review.md`, `standards/review-lenses.md`, `templates/pr.md`, `CONTRIBUTING.md`, `skills/repo-standards/SKILL.md` | yes |
| Pin | `factory.yaml` to 0.44.0 | yes |

21 files, 874 insertions, 26 deletions, without `docs/work`.

## Red-first proof

| Red commit | Failing output | Precedes the implementation commit? |
|---|---|---|
| `afdc2f0` | `docs/work/294/red-1.log`: no check, no refusal, the prompt without the rule | yes, `9124a0b` follows it |
| `a3851e0` | `docs/work/294/red-2.log`: review 1's cases fail on the code of `5c90a38`, and the double-bracket body ends the run with exit 1 | yes, `65068c3` follows it |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. Exit 1 naming each unlinked list item, row or paragraph; 0; 2 | `internal/prbody/prbody.go` (`Check`, `Run`) | does not hold in one ordinary shape: F11. The exit codes hold when the binary is there (F10) |
| 2. What evidence is, as GitHub links it | `linked`, `referenced`, `evidenceURL` | holds for the forms the ticket names; rarer ones in F6 and F7 |
| 3. An empty reason doesn't count; the count is printed | `reasoned`, `Run` | holds |
| 4. A body with no claim is refused | `Check` | holds |
| 5. `review-folder` refuses before it writes; no reviewer | `internal/reviewscope/reviewscope.go` (`claims`) | holds, and the item parks |
| 6. The execute prompt states the rule | `internal/prompt/prompt.go` | holds |
| 7. Documents | row D | holds |

PR body: it passes the check (24 claims, 4 reasons) and the public-artifact check with an empty deny file. Its "7 to 19" is right: 8, 7, 19, 8 and 13 for #282, #284, #286, #288 and #291. #297 and realtime-messaging-platform#163 are clean. The gate log ends in PASS for `65068c3`.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The script | F11 | no |
| 2 | Evidence | review 1's F5 cases run, exit 0 | yes |
| 3 | Reasons | `TestReasonsAreCounted` | yes |
| 4 | No claim | `TestABodyWithNoClaimIsRefused` | yes |
| 5 | `review-folder` | `TestABodyWithABareClaimIsRefusedBeforeAnythingIsMade`; `run-parked.test.sh`, 40 of 40 | yes |
| 6 | Prompt | the golden files pass | yes |
| D | Documents: `stages/execute.md`, `stages/review.md`, `standards/review-lenses.md`, `templates/pr.md`, `CONTRIBUTING.md` | all in the diff, and they match the code | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types |
| L2 A PR claim without a link to its source | no | the body's reasons hold |
| L3 Reading outside the handed set | listed, not a finding | Read scope |
| L4 Go that breaks a rule of the Go skill | no | |
| L5 Terraform | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | A claim all in backticks or in `<...>` was skipped. | Review 1's cases (rows, items, a paragraph, a placeholder) each exit 1 now, naming the line. | fixed |
| F2 | important | fail-open | A comment or fence left open hid every claim after it. | Both bodies of review 1 exit 1, naming each later claim. GitHub's renderer agrees on an open comment inside a line and on a fence its item ends. A comment or fence that runs to the end of the body is refused. | fixed |
| F3 | important | other | For some bodies `factory run` stopped the run instead of parking the item. | The refusal carries fixed words and line numbers, none of the body's text (`Problem.Where`), so nothing in the body can make the public-artifact check refuse the comment. `run-parked.test.sh`, whose tracker stub now runs that check for real, parks the double-bracket body and starts no reviewer: 40 of 40, run here. | fixed |
| F4 | important | docs-code-mismatch | `templates/pr.md`, filled in its own shape, was refused. | `TestTheFilledTemplatePasses` fills every placeholder and passes; on the old template it named five lines (`red-2.log`). | fixed |
| F5 | important | other | Reference links, and a URL right before a tag, were refused. | `[log][1]`, `[log]` and `[log][]` with a definition, and a URL before `<br>`: exit 0. GitHub's renderer links the reference forms. A relative target, or a definition inside a code block, doesn't count. | fixed |
| F6 | nice-to-have | other | Honest text still refused: `<summary>Full log</summary>` (8 of the 120 recent bodies read have one, 7 of them refused for that label), `**Tests**` before a list, a `Co-authored-by:` trailer, a full-width colon, `_#12_`, `GH-12`, `HTTPS://`, a URL with `$`, a SHA of digits only, a reason all in backticks, a reason split between "no" and "link" by a line end, a footnote whose text is more than the URL. Bold introductions and underlined headings are fixed. | Each run, exit 1. The line is named, and the author can add a reason. | open |
| F7 | nice-to-have | fail-open | Rarer text that still counts as evidence: `\#12`, `#0`, `#112233`, `#12` in an HTML attribute, a badge alone, a code span over two lines, an indented code block in an item, backticks after a comment's `-->`. A comment line between an unlinked item and a linked paragraph joins the two, and one between a paragraph and a `---` turns the paragraph into a heading, which isn't read. An introduction that is itself a claim is skipped, as `--help` says. The three-dot URL and `(no link: TODO)` are fixed. | Each run, exit 0. | open |
| F8 | nice-to-have | test-gap | The pin check on `pr-body` is now held by a test. Not held by any: what ends the paragraph in `closes` (item, heading, fence, quote), that `[a](x)` isn't a reference, that a definition can't interrupt a paragraph, the setext guard, the space before the mark (F11), and still the trailing dash after a reference. | 12 mutants of `prbody.go` compiled; 9 pass `internal/prbody` and `internal/reviewscope`. Some may be equivalent, the setext one probably. Review 1's other mutants weren't run again. | open |
| F9 | nice-to-have | docs-code-mismatch | `stages/review.md` implied that the check runs at the merge. | It now says `factory run` doesn't repeat it there. | fixed |
| F10 | nice-to-have | other | With no `bin/factory`, the wrapper exits 127, not 2. It fails closed. | Run with the binary moved away. | open |
| F11 | important | fail-open | **A paragraph that starts with a code span, after a list and a blank line, is read as part of the last list item.** `uncode` puts a space before its mark, so the line looks indented by one, and `blocks` takes any indent greater than the item's marker as a continuation. An unlinked paragraph hides behind the item's link and isn't counted. The reverse happens too: an unlinked item passes on the paragraph's link. | `- One #1`, a blank line, then `` `make test` passes on both. ``: "clean, 1 claims", exit 0. GitHub's renderer shows a separate paragraph. The same line starting with "The" is refused. The same happens after a numbered list, inside a quote, and between two lists. `- The tests pass.`, a blank line, then `` `make test`: see #1. ``: exit 0. The code review 1 read does the same, and review 1 missed it. With no space before the mark, both bodies are refused and the package's tests still pass. How often: no body among the 120 read has this shape, though realtime-messaging-platform#163 has a paragraph that starts with a code span, with no list above it. | open |
| F12 | nice-to-have | other | Other places where an item's extent differs from GitHub's. (a) The same space moves the text column of an item that starts with a code span, so a fence left open in it isn't ended by the next item. (b) A paragraph back at the outer item's level after a nested list is a claim of its own, though GitHub gives it to the outer item. (c) A line indented by one tab in an item's code block, whose fence has two spaces, ends the block, and the closing fence then opens another. (d) A paragraph indented past the item's marker but not to its text joins the item: `  - One #1`, a blank line, then three spaces and text. | Each run. (a) and (c) can be refused as "never closes"; (b) is refused in two real bodies, #217 and realtime-messaging-platform#41. (d) exits 0 and hides a claim, in a shape no real body had. | open |

None is a safety finding: none loses data, leaks a secret, changes infrastructure or gets round one of the guards the rule names. `main` has no such check, so F11 lets through nothing that `main` refuses.

**How the block reading was checked.** The claim lines that `blocks` finds were compared with those of a CommonMark parser (markdown-it-py, with tables), run locally. On 120 real bodies (2,529 claims): no claim missed, and 10 bodies with an extra one, from F6 and F12 (b). On 4,000 generated bodies: 168 with a claim missed, 114 of them F11's shape. I opened nine of the other 54: seven are F12 (d) or a comment line between two blocks (F7), and two are a comment with a blank line in it right after a line of tags, where the two parsers differ and I didn't ask GitHub's.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| The bodies of #282, #284, #286, #288, #291, #297, #298 and realtime-messaging-platform#163 | The PR body cites them, or is one of them | The PR body's counts |
| The last 60 pull request bodies of each of the two repos | How often each form occurs. This goes past the pages the PR body cites | The frequencies in F6, F11 and F12; not the verdict |
| GitHub's markdown API, made-up text only | What GitHub shows | F2, F5, F11 |
| The disposable clone, beyond the diff: `internal/run/exec.go`, `scripts/public-artifact-check.sh` | What follows the refusal | F3 |

Not checked: private names in the PR body, since no deny file was handed over; `test-macos`, which was cancelled in GitHub's queue with no step run (`main` doesn't require it); `make ci-local`, which the gate ran.

## Raise the bar (not blocking)

- Compare a later paragraph's indent with the item's text column, not its marker. With no space before the mark, that covers F11 and F12 (a) and (d).
- Keep a small generated comparison with a CommonMark parser as a test: it finds this kind in seconds.
- Let the refusal say why a link that is there didn't count.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F11 is open
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-29 | Review attempt 2 of PR #298 against #294. |
