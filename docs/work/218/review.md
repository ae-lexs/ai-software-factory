---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#218
created: 2026-12-22
findings:
  - {id: F1, severity: important, kind: other, status: fixed}
  - {id: F2, severity: important, kind: fail-open, status: fixed}
  - {id: F3, severity: important, kind: fail-open, status: open}
  - {id: F4, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F5, severity: nice-to-have, kind: other, status: fixed}
  - {id: F6, severity: nice-to-have, kind: test-gap, status: fixed}
  - {id: N1, severity: important, kind: fail-open, status: open}
  - {id: N2, severity: nice-to-have, kind: other, status: open}
  - {id: N3, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N4, severity: nice-to-have, kind: other, status: open}
  - {id: N5, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 218: review against the ticket

**Spec source:** issue #218. **Diff:** PR #227, `main...6796f4d6d0c045e00af880271d8aba15b468b594`. Planned PR 3 of 3: part (c), done-when 6 to 8, and the texts that PR #226's last review left open (its N1 and N3). Parts (a) and (b) are not graded.
**Reviewer:** independent Claude agent, 2026-12-22, fresh context: the handed set only. **Attempt:** 2

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem with evidence, done-when, scope and class are present; the test plan is done-when 8. No measurement plan |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Done-when 7 leaves the reference/source distinction to this PR's design. The PR body states it |
| Definition of done: each item tagged and naming an artifact; Documents row present | Done-when 6 to 8 are testable. Not tagged, and no Documents row; the PR body's Documents table is used below |

**Grade:** usable as is for part (c).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| The rule | `internal/prompt/source.go` (rewritten in `0aeeb48`), `internal/prompt/prompt.go` | yes |
| Tests and evidence | `internal/prompt/source218_test.go`, `internal/runattempt/prompt215_test.go`, `docs/work/218/red-4.log`, `red-4b.log`, `red-4c.log`, the review files | yes |
| Documents | `stages/execute.md`, `internal/runattempt/runattempt.go` (help), `internal/run/cmd.go` (help), `internal/netcall/netcall.go` (help), `scripts/tracker-gh.sh` (header), `adapters/github-issues.md` | yes |
| Pin | `factory.yaml` 0.30.0 | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `ba169bd` | `docs/work/218/red-4.log`: seven specs pass that should be refused, #149's line among them | yes, before `1b3716e` |
| `7b17123` | `docs/work/218/red-4b.log`: a list under a bare `Sources:` line passes | yes, before `7523d38` |
| `8363d13` | `docs/work/218/red-4c.log`: review 1's cases, both ways | yes, before `0aeeb48` |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| A source is refused before any launch; the reason names the URL and the line | `Check`, `sources`, `checkPromptText` | holds for what is seen. In about 440 specs, every refusal's line held its URL |
| "a URL in a paragraph, list item or table row labelled `Source` or `Sources`" | `sourceLabelRE`, matched only at the start of a block | **does not hold when the label isn't on the block's first line (N1)** |
| "a URL that is the object of an instruction to the reader" | `readRE`, `objects` | holds for review 1's cases; more misses in N1 and N3 |
| "What passes as a reference: every other link" | `objects`, `bareRead` | not for some citations (N2) |
| "a link whose copy in the tree the same sentence names" | `hasCopy` | **does not hold: a path that isn't the copy also counts (F3)** |
| What it doesn't see | as listed, all pass | true, but the PR body's list is short (N3); the help text says "among others" |
| #149's stored prompt is refused at line 39; none of 759 issue lines is refused | the prompt and the issues aren't in the handed set | not verified. #149's line itself is a test case and is refused. My scan of the head's 91 Markdown files (134 lines with a URL) gives one refusal, the real clone instruction in `docs/ADOPTING.md` line 22 |
| The three corrected texts (signals, exit codes) | `internal/run/cmd.go`, `internal/netcall/netcall.go`, `scripts/tracker-gh.sh`, `adapters/github-issues.md` | holds: unchanged since review 1 measured them, plus the changelog row |
| Gate and native race run pass on `6796f4d` | both logs in the handed set | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 6 | Refuses a prompt that tells the child to read a URL it can't open; names the URL and the line | #149's shape and review 1's cases are refused. A `Source:` line under another line passes (N1), and so does a source whose sentence names the folder the work goes in (F3) | **no** |
| 7 | A link that is only a reference still passes | Parent links, decision links and review 1's citations pass. A decision link in brackets after a reading verb is refused (N2) | yes, with N2 |
| 8 | Tests, red first, for #149's shape and for reference-only links | the three red logs, `source218_test.go` | yes |
| D | Documents | All updated. The source rule's own descriptions are wrong where F3 and N1 say | yes, but for F3 and N1 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | claims link commits or logs; the local scan and logs carry a reason |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | no goroutine, context, error or interface change; the `//nolint` moved with its reason |

Failure classes K1 to K5 (`standards/hooks-and-checks.md`): K1 is N1 and F3, an unexpected shape read as "nothing to refuse". K2 to K5: not touched.

## Findings

In the examples, URL is another repo's address, and `skills/` stands for any folder the tree holds.

### Earlier findings

| # | Severity | Kind | Status | Evidence |
|---|---|---|---|---|
| F1 | important | other | **fixed** | Every case it listed in (a) to (d) now passes. (e), provenance on a `Source:` line, is still refused, as the PR body's design says. Citations it didn't list are N2 |
| F2 | important | fail-open | **fixed** | Every case it listed in (a) to (c) is refused, but for `[x][1]`. That form and the other verbs of (d) are now declared as not seen. New misses are N1 and N3 |
| F3 | important | fail-open | **open, in part** | (b), (d) and the headings of (c) are fixed. **(a) is only narrowed.** `hasCopy` accepts a path when the words between hold "at", "in", "under" or "copy" and none of "and", "then", "goes". So the folder the work goes in still counts as the copy. Passed, against the head's real tree: ``Read URL before you change anything in `skills/`.``; ``Read URL to write the skill in `skills/`.``; ``Source: URL, for the skill in `skills/`.``; ``Source: URL (the skill lives in `skills/`).``; and a shortened form of #149's own line ending ``pinned at `010b9b9`), for a new skill under `skills/`.`` Also ``Source: URL, to put at `dir/` ``, ``whose port lives in `dir/` `` and ``used in `dir/` ``; and, with the path first, ``In `dir/`, copy what URL says``, ``Read `dir/`, then copy URL``. The help text and the PR body say only the copy counts. Not a safety finding |
| F4 | nice-to-have | docs-code-mismatch | **fixed** | Rule 6's sentences are in the right order, the v0.7 changelog row has exit 2, and the help text lists sources not seen |
| F5 | nice-to-have | other | **fixed** | All pass now, but for an indented code block (N2) |
| F6 | nice-to-have | test-gap | **fixed** | Each named case has a test, and `TestPromptCheckRefusalsAtLaunch` drives one refusal through `run-attempt`. What is still untested is N5 |

### New findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| N1 | important | fail-open | **A `Source:` line, or an instruction, passes because of what stands above it.** `blocks` joins a plain line to the one before it, and the label is looked for only at the start of the joined block. An instruction needs the start of a sentence, and a line break isn't one. This is a regression: review 1 records the first rule as one that looked at each *line* labelled `Source:`. Lines of labels with no blank line between them are common in issues, and `stages/execute.md` says a link labelled `Source:` is refused | **(a) A line above.** ``Parent: #12`` then ``Source: URL``: `Check` finds nothing, and through `run-attempt` in its test fixture the child was launched (exit 0). Also passed: both labels in bold, with or without two trailing spaces; `Part of #12.` then `Source: URL`; `Owner:`, `Source:`, `Appetite:` lines; a list item `Write the skill` whose next line is `Source: URL`; `Write the Go skill` then `Read URL first.`, as a paragraph and as an item; `Intro text` then `Read these first:` and a list; `Write the skill` then `Sources:` and a list; an HTML comment line, a `<details>` line or a `===` underline above `Source: URL`. **(b) In the same paragraph.** `Build it. Source: URL`; `**Goal.** Build it. **Source:** URL`; `Build the skill (source: URL).` **(c) A bold references label.** `**Related:**` with its list, then `**Work:**` and `Source: URL`: everything up to the next `#` heading is skipped, so an issue that uses bold labels as headings isn't checked after it. Same for `**Links**` then `**What to do**` and `Read URL`. This came with F5's fix. **(d)** A four-backtick fence that holds one three-backtick line: the marker is cut to three characters, so the rest of the spec is skipped | open. Not a safety finding: a child that can't do its work costs an attempt; no data, secret or guard is involved |
| N2 | nice-to-have | other | **Some citations are still refused**, though the help says any other link passes. Nice-to-have because it fails closed, the reason names a way out, and neither the author's scan nor mine found one in real text | **(a) In brackets or after a comma:** `Read the config ([decision](URL)).`, `Open the file once ([#79](URL))`, `Follow the naming of [#79](URL)`, `Copy the block from ... ([#12](URL))`, `Read the config, agreed at URL`. Attempt 1's rule stopped at a bracket, by review 1's description. **(b) Not an instruction:** `Fetch timeout: URL`, `Fetch of URL failed`, `Open bugs: URL`, `Open design question: URL`, `Open source license: URL`, `Read access for the bot: URL`, `Download limit: URL`, `Clone detection (URL)`, `Copy errors: URL`, `Copy of URL`, a table cell `fetch URL`. **(c) What the code or a user does:** `On success, open URL in the browser`, `When it is set, fetch URL`, `Parse the flag, then fetch URL with a limit`, `Done when: fetch URL ends at its limit`, `Steps to reproduce:` with `1. Open URL`. **(d) A list under an instruction:** `Follow these rules:` with `- no retries ([#79](URL))`; `Sources:` with a list, a blank line, then `- Parent: URL`. **(e) Provenance and code:** `**Source:** #82 D7 ([decision](URL))`, a stated cost; an indented code block | open |
| N3 | nice-to-have | fail-open | **More instructions that pass, which the PR body's "What it doesn't see" doesn't name.** Its list reads as complete; the help text's says "among others" | `Make sure to read URL`, `Be sure to read`, `Remember to read`, `Don't forget to read`, `You'll need to read`, `Note that you must read`; `Before starting read URL` with no comma; `(Read URL first.)` and the same in quotes; a warning sign before `Read URL`; `*Read* URL`; `Required reading: URL`. **A citing word cuts the object off:** `Read the handbook, which is at URL`, `Read the docs that describe the format: URL`, `Read the parent issue URL first`, `Read the handbook by J. Doe: URL`. **A stop inside the sentence:** `Read the handbook (v1.2; MIT) at URL`, `Read e.g. URL`. **Lists:** `Read the following before you start:`, `Read the links below, then build:`, `Sources to read:`, and `Read these first:` followed by a blank line and a plain URL. **Labels:** `*Source:* URL`, `Source - URL`, `Source of truth: URL`, `Source repo: URL`, `### Source` over a paragraph, a table with a `Source` column. **Links with no scheme:** `Source: github.com/a/b` | open |
| N4 | nice-to-have | other | **The rule's cost is quadratic on a hostile spec.** `objects` runs two regular expressions over everything between each verb and the URL. Attempt 1's rule took 0.38 s on 2.1 MB (review 1). The threat class is `mistakes`, and ordinary text is fast | On 64 KB: `read a, ` repeated 8,000 times before one URL takes 35.7 s; 4,000 verbs followed by 3,000 URLs, 9.2 s. Others of that size: 0.4 s or less. An `objects` that stops at the first citing word, or scans the sentence once, removes it | open |
| N5 | nice-to-have | test-gap | No test has a `Source:` line or an instruction under another line of the same paragraph or item (N1 a), text after a bold references label (N1 c), a folder that isn't the copy joined by "in", "at" or "under" (F3), or a bracketed decision link after a verb (N2 a) | `source218_test.go`: `Source: U. The new skill goes in ...` and `Read U, then change ...` cover only the words that `notCopyRE` lists | open |

No critical finding. Two important findings are open, F3 and N1; neither is a safety finding.

A small fix for both: start a new block, or at least a new sentence, at a line that opens with a label or a reading verb; end a bold references list at the next bold label or plain paragraph; compare a fence with its whole marker; and accept a path as the copy only after "copied to", "a copy of" or "vendored", or when "at" stands directly between the link and the path.

## Read scope

Only the handed set. The Go toolchain and the standard tools came from the machine.

What I ran, on a copy of the head built as 0.30.0:
- `go test` on `internal/prompt`, `internal/netcall` and `cmd/factory`, and the prompt-check and help tests of `internal/runattempt`: ok. `go vet` on `internal/prompt`, and `gofmt` on `internal` and `cmd`: clean.
- About 440 specs through `Check`, in the execute prompt the PR's own tests render; six through `sources` on the head's real tree; three through `run-attempt` in its test fixture.
- The rule over the head's 91 Markdown files, and nine specs of about 64 KB for its cost.
- `scripts/tests/tracker-gh.test.sh`: 66 passed.
- `scripts/public-artifact-check.sh` on the PR body: it refused to run without a private-name list, which the handed set doesn't have, so that check isn't confirmed here.

Not run: the full suites (taken from the handed logs), a complete `factory run`, the scan of the 256 issues, and CI on GitHub, which was still running when the set was built. The signal behaviour was not measured again: the only change there since review 1 is a changelog row.

## Raise the bar (not blocking)

- A link to a file of the item's own repo at a pinned commit passes when the tree holds that path, whatever its version there. The reason or the help could say the child reads the tree's version.
- `templates/ticket.md` could tell authors how to name a source. A fixed form that the check reads strictly would need less grammar than free text.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F3 and N1 are open
- [ ] Every document in the definition of done updated and matching the code: all updated; the source rule's descriptions don't match it where F3 and N1 say
- [ ] Head still green after this commit

**Verdict: FAIL.** Two important findings are open: F3 (in part) and N1. Neither is a safety finding.

## Changelog

| Date | Change |
|---|---|
| 2026-12-22 | Review attempt 2 of PR #227 against #218, part (c). |
