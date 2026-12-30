---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#294
created: 2026-12-29
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: important, kind: other, status: open}
  - {id: F4, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F5, severity: important, kind: other, status: open}
  - {id: F6, severity: nice-to-have, kind: other, status: open}
  - {id: F7, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F8, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F9, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F10, severity: nice-to-have, kind: other, status: open}
---

# Work item 294: review against the ticket

**Spec source:** issue #294. **Diff:** PR #298, `main...5c90a3888c7fdbadc58dd1f89f2fc3c86356dad0`.
**Reviewer:** a fresh-context agent, 2026-12-29, given the spec, the diff, the PR body, the CI summary, the stage's rules and lenses, and a disposable clone. **Attempt:** 1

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
| Checker and its wrapper | `internal/prbody/`, `cmd/factory/main.go`, `scripts/pr-body-check.sh`, their tests | yes |
| Review folder | `internal/reviewscope/` | yes |
| Prompt | `internal/prompt/prompt.go`, four golden files | yes |
| Run fixture | `scripts/tests/run-parked.test.sh` | yes |
| Documents | `stages/execute.md`, `stages/review.md`, `standards/review-lenses.md`, `templates/pr.md`, `CONTRIBUTING.md`; also `skills/repo-standards/SKILL.md`, not in the ticket's list and consistent with it | yes |
| Pin | `factory.yaml` to 0.44.0 | yes |

20 files, 692 insertions, 21 deletions, without `docs/work`.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `afdc2f0` | `docs/work/294/red-1.log`: `undefined: Check`; `review-folder` builds on a bare claim; the prompt goldens differ; the wrapper gives 127 | yes, `9124a0b` follows it |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. Exit 1 naming each unlinked list item, row or paragraph; 0; 2 | `internal/prbody/prbody.go` (`Check`, `Run`) | does not hold: F1, F2. The exit codes themselves hold when the binary is there (F10) |
| 2. What evidence is, as GitHub links it | `linked`, `apart` | does not hold in full: F5, F7 |
| 3. An empty reason doesn't count; the count is printed | `reasoned`, `Run` | holds |
| 4. A body with no claim is refused | `Check` | holds |
| 5. `review-folder` refuses before it writes; no reviewer | `internal/reviewscope/reviewscope.go` (`claims`, called in `check`) | holds. What `factory run` does next fails for some bodies: F3 |
| 6. The execute prompt states the rule | `internal/prompt/prompt.go` | holds, and agrees with the checker on the forms it names |
| 7. Documents | see row D | `templates/pr.md` does not match: F4 |

PR body claims checked: the counts for #282, #284, #286, #288 and #291 are 8, 7, 20, 8 and 13, so "7 to 20" is right; realtime-messaging-platform#163 and #297 are clean; the PR's own body is clean (22 claims, 4 reasons); the gate log ends in PASS for the reviewed commit.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The script | F1, F2 | no |
| 2 | Evidence | F5 | no |
| 3 | Reasons | `TestReasonsAreCounted`, and run by hand | yes |
| 4 | No claim | `TestABodyWithNoClaimIsRefused` | yes |
| 5 | `review-folder` | `TestABodyWithABareClaimIsRefusedBeforeAnythingIsMade`; removing the call fails it | yes |
| 6 | Prompt | removing the sentence fails the goldens | yes |
| D | Documents: `stages/execute.md`, `stages/review.md`, `standards/review-lenses.md`, `templates/pr.md`, `CONTRIBUTING.md` | all in the diff; `templates/pr.md` contradicts the check (F4); `stages/review.md`: F3, F9 | no |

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
| F1 | important | fail-open | **A claim whose words are all in backticks or in `<...>` is skipped.** `Check` looks for a letter or digit after code spans and tags are taken out, and treats a block with none as no claim. A results table of commands and check marks, the most checkable claims a body has, passes with no link. It isn't counted either, and `--help` doesn't list it under "Not read". | `prbody.go:101-103`. Each exits 0 beside one linked line: the rows `\| \`make test\` \| ✅ \|` and `\| \`make lint\` \| ✅ \|`; the item `` - `make test: PASS` ``; the paragraph `` `all 42 tests pass` ``; `` - ✅ `make test` ``; `- <what failed>`; and the template's own unfilled Red first line. The row `\| lint \| ✅ \|` is refused, so only the backticks make the difference. | open |
| F2 | important | fail-open | **One construct left open hides every claim after it, and the check says clean.** (a) `<!--` with no `-->` in the middle of a line: by the GFM spec an inline comment that never closes is literal text, so GitHub shows the rest, while the check reads none of it. (b) A code fence left open inside a list item: by the spec it ends with the item, while the check reads to the end of the body. | `prbody.go` (`uncomment`; the `fence` branch of `blocks`). `See #1. <!-- note to self`, then the items `- The tests pass.` and `- The gate is green.`: "clean, 1 claims". `- It fails (#1):` with an unclosed indented fence, then `- The tests pass.` and a paragraph: "clean, 1 claims". An open comment or fence at the end of the body could be refused. | open |
| F3 | important | other | **For some bodies `factory run` stops the whole run instead of parking the item.** The refusal quotes the claim, and the park comment carries it. `tracker-gh.sh comment` runs the public-artifact check on that comment; `publicWhy` replaces local paths only. An unlinked claim with two opening square brackets together (a wiki-link, or bash's test syntax, also in backticks, since the line is quoted as written) or with a name from the deny file makes the check refuse the comment. The park then fails, which is stop-the-line: later items don't run, the issue is told nothing, and the item stays queued for the next run to stop on. On `main` such a body goes on to the reviewer. | `reviewscope.go` (`claims`), `internal/run/exec.go` (`Park`, `publicWhy`), `internal/run/run.go` (`park`). Run in `run-parked.test.sh`'s fixture with its tracker stub changed to run the real public-artifact check, as `tracker-gh.sh` does. Body `Adds b.txt, and the X test passes.`, where X is bash's double-bracket test of `-f x`: exit 1, `stop-the-line: #7 can't be parked (tracker-gh.sh comment: exit 1: ...`, and no reviewer. The same body without the brackets parks, exit 0. The same body with `#1` added reaches the reviewer. The new test misses it because its stub posts without the check. The deny-file case is read from the code, not run. Contradicts `stages/review.md`, Inputs ("parks the item with the lines named"). | open |
| F4 | important | docs-code-mismatch | **`templates/pr.md`, filled in honestly in its own shape, is refused.** Three lines still lead the author to a form the check refuses: Red first, `` - `<sha>`, `docs/work/<id>/red-1.log`: ... `` (SHA and log in backticks); `` **CI:** ... green on `<sha>` `` (backticks); `**Tests:** <the named tests ...>` (no place for a link). The PR fixed two lines of this kind and left these. | Filled with this item's real values: exit 1, "3 of 8 claims", on exactly these three lines. The header comment states the rule, but the lines below it contradict it. | open |
| F5 | important | other | **Two forms of real evidence are refused,** against done-when 2 ("a markdown link or bare URL ... as GitHub links them"). (a) A reference link with its definition: `([log][1])` and `[1]: https://...`, and the short form `[log]`. (b) A bare URL right before a tag, as in a table cell: `https://github.com/o/r/blob/main/a.md<br>more`. The `<` rule meant for `https://github.com/<owner>/r` catches it. | `linked` (`!strings.HasPrefix(text[m[1]:], "<")`); all three run, exit 1. The suite has a reference link only without its definition. The author can work around it, and the refusal names the line, but not why the link didn't count. | open |
| F6 | nice-to-have | other | Honest prose GitHub shows as a label or heading is refused as a claim: a bold or italic introduction (`**What changed:**`, `*Results:*`: the text ends in `**`, not `:`), a bold label before a list (`**Tests**`), a heading underlined with `===` or `---`, `<summary>Full log</summary>`, a trailer such as `Co-authored-by:`, an introduction ending in a full-width colon. Real references refused: a SHA of digits only (documented in `--help`, not in the refusal), `_#12_`, `__#12__`, `_abc1234_`, `GH-12`, `HTTPS://`, a URL with `$`, a footnote. A reason all in backticks is refused too. | Each run, exit 1. The bold introduction is the likeliest one in real bodies. | open |
| F7 | nice-to-have | fail-open | Rarer text that counts as evidence and isn't: a target with three ASCII dots (`https://github.com/.../pull/12`; only `…` is known as a placeholder); a code span over two lines; an indented code block inside an item; backticks after a comment's `-->`; `\#12`; `#0`; a colour such as `#112233`; `#12` in an HTML attribute; an image or badge alone; `(no link: TODO)`. A comment line between an unlinked item and a linked paragraph joins the two. An introduction that is itself a claim ("The tests pass on Linux and macOS, and the gate is green:") is skipped, as `--help` says. | Each run, exit 0. | open |
| F8 | nice-to-have | test-gap | Behaviour no test holds. Of 20 mutants, 15 pass `internal/prbody`, `internal/reviewscope`, `internal/prompt` and `cmd/factory`. The main one: **removing the pin check from the `pr-body` command**; `cmd/factory/main_test.go` has pin rows for `review-folder` and none for `pr-body`. The others: the characters refused before `#N` and before a SHA; the trailing dash; a refused URL's text not counting again; the host's dot; a heading ending the item; the 4-space rule for items; the nested introduction's indent; backticks in a fence's info; the table header's `\|`; the change of quote level; a comment-only line; the `===` rule; the 80-character clip. | Mutation run in the pinned Go container. Some may be equivalent; I didn't check each. The refusal, UTF-8, prompt, tag and `<` mutants are killed. | open |
| F9 | nice-to-have | docs-code-mismatch | `stages/review.md`, Agent merge, now names `scripts/pr-body-check.sh` in a condition that must hold at the merge. `factory run --agent-merge` fetches the body again there and runs only the public-artifact check, so a body edited after the review isn't checked for links. | `internal/run/exec.go` (`Merge`), read, not run. | open |
| F10 | nice-to-have | other | With no `bin/factory`, the wrapper exits 127 and not 2 ("can't tell"). It still fails closed, and `scripts/review-folder.sh` and `scripts/train.sh` have the same last line. | Run with the binary moved away: 127. With a different pin: 3, naming both versions, as documented. | open |

None is a safety finding: none loses data, leaks a secret, changes infrastructure or gets round one of the guards the rule names. The public-artifact check in F3 does its job.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| The bodies of #282, #284, #286, #288, #291, #297, #298 and realtime-messaging-platform#163 on GitHub | The PR body cites them, or is one of them | The PR body's counts; no finding |
| The disposable clone, beyond the diff: `internal/run/`, `scripts/tracker-gh.sh`, `scripts/public-artifact-check.sh`, `skills/go/SKILL.md` | What follows the refusal; lens L4 | F3, F9 |

Not checked: GitHub's own renderer. F2, F5 and F6 rest on the GFM spec as I know it. `test-macos` was still queued. The public-artifact check passes on the PR body with an empty deny file; no real one was handed over, so private names weren't checked.

## Raise the bar (not blocking)

- Run the check in `factory run` right after execute: today a bad body is found only after the gate and the wait for CI.
- Let the refusal say why a link that is there didn't count (in backticks, relative, a placeholder, digits only).
- Print the number of blocks skipped as no claim, so a skip like F1's shows.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F1 to F5 are open
- [ ] Every document in the definition of done updated and matching the code: F4
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-29 | Review attempt 1 of PR #298 against #294. |
