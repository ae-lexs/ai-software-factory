---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#228
created: 2026-12-23
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: nice-to-have, kind: other, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: test-gap, status: fixed}
  - {id: N1, severity: important, kind: fail-open, status: open}
  - {id: N2, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: N3, severity: nice-to-have, kind: fail-open, status: open}
---

# Work item 228: review against the ticket

**Spec source:** issue #228. **Diff:** PR #229, `main...1b06dad4618764dedbf4df8b2d65127fc83adf7d`.
**Reviewer:** Claude, fresh context, 2026-12-23, given the handed set only (spec, PR body, diff, head tree, checks, review 1). **Attempt:** 2

In the examples, URL is another repo's address and `dir/` is a folder the tree holds, in backticks in the real text. "Before" is the code with this PR's diff reversed.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, done when, scope and class, decision. No test plan or measurement plan of its own; done-when 5 asks for the tests |
| Decision section | One decision, cited |
| Definition of done | Five items that can be tested. Documents are named in item 4 |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Prompt check | `internal/prompt/source.go`, `prompt.go` (comment), `source228_test.go`, `source228b_test.go` | yes |
| Skill names | `internal/skills/named.go`, `named_test.go` | yes |
| Help | `internal/runattempt/runattempt.go`, `help218_test.go` | yes |
| Documents, pin, records | `stages/execute.md`, `factory.yaml`, `docs/work/228/` (two red logs, review 1) | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `d268b7e` | `docs/work/228/red-1.log`: the cases of the four findings fail on the old code | yes, by the PR body; the handed set has no git history to confirm the order |
| `55ba164` | `docs/work/228/red-2.log`: review 1's cases fail on the code it reviewed | the same |

Every failing case of both logs (39 and 72 in `internal/prompt`) is still in the head's tests. The test files that existed before this PR only gain lines, so no earlier test was weakened.

## Review 1's findings, tested again

| Finding | Result |
|---|---|
| F1. A bold references label's exemption runs on | **fixed.** Every kind of text it listed is refused: a heading, a bold label, a `Source:` line, a table row, a fence, a numbered list. The label's own list still passes. Narrow leftovers are in N3 |
| F2. A copy still to be made counts as the copy | **fixed in part.** The examples it listed that I ran are refused. The same thing said after the path still passes |
| F3. Sentences that say where the copy is are refused | **fixed in part.** The forms it listed that I ran pass. Other ordinary ones are still refused |
| F4. The fixed list of labels; a noun read as a verb | **fixed in part**, as the PR body says. The fix for the labels brings N1 |
| F5. A guard no test covers | **fixed.** Removing `notCopyRE` from the path-first branch now fails a test |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. Only the names on the `New skill:` line are exempt | `internal/skills/named.go` (`newRE`, `Named`) | holds. 27 texts tried |
| 2. A path is the copy only when the sentence says so | `internal/prompt/source.go` (`hasCopy`) | holds for the issue's examples; **does not hold** for a copy that the words after the path say is not there (F2) |
| 3. A label or an instruction that opens a line is seen | `sentences`, `opensLine` | holds for labels, and for an instruction with a capital; not in lower case (N2) |
| 3. A label that opens a sentence is seen | `sources` | holds |
| 3. A bold references label exempts only its own list | `blocks` | holds, but for N3 |
| 3. A fence is closed only by a marker as long as its own | `blocks`, `fenceRE` | holds |
| 4. The three texts name the quoted skill text | `stages/execute.md` rule 6, the help, `Opts.Exists` | holds |
| 5. Tests for each, red first; what passes today still passes | the test files | tests are there. The references and citations of the earlier tests pass; some copies and nouns don't (F3, F4) |
| Scope: no check is weakened | `otherLabelRE` in `sources` | **does not hold** (N1) |
| PR body: the scan of 250 issues gives the same result | `checks/scan228.log` | holds; read, not repeated |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | `New skill:` line | above | yes |
| 2 | Only the copy counts | F2 | in part |
| 3 | Labels, bold list, fence | N1, N2, N3 | in part |
| 4 | Three texts | above | yes |
| 5 | Tests | above | yes, with F3 and F4 as known limits |
| D | Documents: `stages/execute.md`, the `run-attempt` help | Both updated, and rule 6 matches the code. The help does not where N1, F2 and N2 say | in part |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no keys in the diff |
| L2 A PR claim without a link to its source | no | the red runs and review 1 are linked; the local scan is marked as having no link |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | regular expressions and pure functions; `go vet` and `gofmt` are clean |
| Known failure classes K1 to K5 | no | no config, make, sequence or ordering code is touched |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| N1 | important | fail-open | `Source: the handbook` with `Link: URL` on the next line passes now, and was refused before. A regression of this PR | `internal/prompt/source.go`, `otherLabelRE`, used in `sources` | open |
| F2 | important | fail-open | A copy that the words after the path say is still to be made, or is missing, counts as the copy. Not a regression | `noCopyRE`, `storeRE`, `copyRE` | open |
| N2 | nice-to-have | docs-code-mismatch | An instruction in lower case on a later line is not seen. The PR body says so; the help does not | `opensLine`; the help's "opens the paragraph, a line of it or a sentence" | open |
| N3 | nice-to-have | fail-open | Leftovers in what ends a bold label's list, in fences, and in nouns after "Read" | `blocks`, `boldLabelRE`, `fenceRE`, `notReadRE` | open |
| F3 | nice-to-have | other | Ordinary sentences that say where the copy is are refused now | `copyRE`, `atRE`, `copyOfRE` | open |
| F4 | nice-to-have | other | A noun that looks like a verb is refused on a later line | `opensLine`, `notReadRE` | open |
| F1 | important | fail-open | Review 1's F1 | above | fixed |
| F5 | nice-to-have | test-gap | Review 1's F5 | above | fixed |

Neither open important finding is a safety finding as `stages/review.md` defines it: a miss loses no data, leaks no secret, changes nothing destructively and gets around no protective guard. The cost is a child that starts without something it needs.

**N1.** Attempt 2 made the list of labels that end a `Source:` label longer, as review 1's F4 suggested. The list holds `Link:`, `Links:`, `Reference:`, `References:` and `See also:`. Under a source, those are where its address is written. All of these were refused before and pass now:

- `Source: the Go handbook`, then `Link: URL`; the same with `Links:`, `Link (pinned):`, `Reference:` or `See also:`
- `- **Source:** the Go handbook`, then `**Link:** URL` in the same item; the same in a paragraph and in a quote
- `Source:` with nothing after it, then `Link: URL`; `Sources:`, then `Links: URL`
- `Source: the Go handbook, v1.2`, `Owner: b`, `Link: URL`
- on one line: `Source: the Go handbook. Link: URL`, `. Reference: URL` or `. See also: URL`
- `Read the Go handbook:`, then `Link: URL`
- less clear, since the link may be a citation: `Source: the spike`, then `PR: URL` or `Issue: URL`; `Source: the design`, then `Decision: URL`; `Source: the thread`, then `Context: URL` or `Discussion: URL`; also `Epic:`, `Related:` and `Part of:`

`URL:`, `Repo:` and `Where:` on the next line are still refused, and so is `- Link: URL` as an item under `Sources:`. The scope says no check is weakened. The PR body does say that a label ends at `Links:`, but not that this lets a source through. The help says the reverse: any URL "in a paragraph, list item or table row after a label Source or Sources". `TestCheckEndsASourceLabelAtACitationsLabel` holds `Links` as a case that must pass. Fix: take `link`, `reference` and `see also` out of the labels that end a source, and say in the help that a citation's label ends it.

**F2.** `notCopyRE` reads the words between the link and the path, and `noCopyRE` only the words right after the path, with no comma or bracket before them. These pass, before and now, with `Source: URL,` in front:

- after a bracket, a comma or a dash: `copied to dir/ (to be made)`, `copied to dir/ (not yet there)`, `(not yet)`, `(to do)`, `(TODO)`, `a copy in dir/ (missing)`, `a copy in dir/, not yet made`, `, which is missing`, `, to be made in step 1`, `, once PR 1 lands`, `copied to dir/, still to do`, `copied to dir/ - not done yet`
- the work makes it: `copied to dir/ by this item`, `in this PR`, `in step 1`, `first`, `as the first step`; `vendored under dir/ by this item`, `vendored at dir/ in PR 1`, `mirrored in dir/ after the merge`
- other words after the path: `a copy in dir/ is needed`, `is wanted`, `can be made`, `has to be made`, `would help`; `(copy in dir/ needed)`, `copy in dir/ if you need it`
- an order to copy: `Read URL, copy in dir/ what applies`, `Read URL, copy at dir/ the rules`, `Download URL, copy in dir/`
- a verb that isn't in `storeRE`: `Source: port URL at dir/`, and the same with `import`, `place`, `check out`, `unpack` and `install`; `Source: clone it: URL at dir/`
- with the path first: `dir/, a copy of URL that is still to be made`, `into dir/ (a copy of URL)`, `dir/ is a copy of the template for URL`, `dir/, a copy of the old handbook that URL replaces`

Done-when 2 says a path counts only when the sentence says it is the copy. The PR body says "neither does a copy that is still to be made or is missing", and the help says "or where a copy is still to be made". The forms of the first two groups are the likely ones, in an item that vendors a source into a folder that exists. Fix: let `noCopyRE` start after a comma, a bracket or a dash, and add "by this item", "in this PR", "to do" and the like.

**N2.** These pass: `Parent: #12`, then `read URL first`; `Write the Go skill`, then `read URL first.`; the same inside a list item; `The skill is new`, then `Before coding, read URL.` The choice is sound, since a wrapped sentence ("The server should", then "open URL in the test") would be refused otherwise, and done-when 5 asks for that to pass. But the help should say that a later line counts only when it opens with the instruction itself, in a capital.

**N3.**

- **Passed before, still passes.** After `**Related:**` and `- #12`, with no blank line, then `- Read URL`: a heading indented by one to three spaces, `__Work:__`, `_Work_`, `**Work** (first):`, `**Work.** Do it.`, a plain `Steps:` or `What to do:`, and the break `- - -`. The PR body says "a label" ends the list; a label with no bold does not.
- **Passed before, still passes.** A fence line with a language closes a fence: three backticks, then three backticks and `go`, `x`, three backticks, and `Source: URL` after it. Markdown doesn't close a fence there.
- **Refused before, passes now:** `Read design questions in URL first.` and `Read design question 3 in URL.`, from the new words in `notReadRE`.

**F3.** Passed before, refused now, with `Source: URL` in front unless shown:

- `, it is copied to dir/`, `, it's copied to dir/`, `, which has been copied to dir/`, `has been copied to dir/`, `was copied to dir/`, `, which we copied to dir/`, `, it is vendored in dir/`, `(vendored: dir/)`, `, local copy dir/`
- `, there is a copy in dir/`, `, we have a copy in dir/`, `, the repo has a copy in dir/`, `, the repo holds a copy at dir/`, `, a copy of which is in dir/`, `, of which a copy is in dir/`, `, you find a copy in dir/`
- `, read the copy in dir/`, `, see the copy in dir/`, `(use the copy in dir/)`, `Read URL from its copy in dir/`, `Read URL in its copy at dir/`, `Read the copy of URL in dir/`, `Source: the copy of URL at dir/`
- `, committed at dir/`, `, saved in dir/`, `, stored in dir/`, `, included in dir/`, `, available at dir/`, `, on disk at dir/`, `, a snapshot is in dir/`, `, already in dir/`, `, already in the repo at dir/`, `(in dir/)`
- path first: `dir/ was copied from URL`, `dir/, which is a copy of URL`, `dir/, a local, pinned copy of URL`, `dir/, a copy (v1.2) of URL`, `dir/, a copy of the handbook, URL`, `the handbook (dir/), copied from URL`

It fails closed, rule 6 gives a form that passes, and the scan of real issues found none.

**F4.** Passed before, refused now, on a line after another: `Copy errors: URL`, `Fetch timeout: URL`, `Clone detection (URL)`, `Open source: URL`, `Open telemetry docs: URL`, `Read replicas: URL`, `Read model: URL`, `Read path latency, URL`, `Download size: URL`, `Follow the pattern of URL`, and `The menu has`, then `Open in browser, URL`. The PR body says that this stays. A citation after a claim, `Runs are cancelled after 24 h. Source: URL`, is refused too, as done-when 3 asks.

**What I ran**, on scratch copies in the pinned Go container:

- `go vet` and `gofmt`: clean. The tests of `internal/prompt` and `internal/skills`, and the help tests of `internal/runattempt`: pass.
- About 400 specs through `Check` and 27 texts through `Named`, on the old code and the new.
- 19 mutants of `source.go`. 16 fail a test, two didn't compile. One passes every test: `opensLine` without `notReadRE`. It changes almost nothing, since `verbs` applies the same guard, so it is no finding.

The full suites, the CI results and the scan over real issues were read from `checks/`, not repeated. `test-macos` was still running there; the merge waits for it.

## Read scope

Only the handed set.

## Raise the bar (not blocking)

- Each round of words in `copyRE`, `notCopyRE` and `noCopyRE` leaves others out, on both sides. One fixed form for a copy, "URL, copied to `path/`", read strictly with nothing but a full stop, a comma or a bracket after it, would end that.
- `## Source` as a heading and `**Source**` with no colon aren't read as a label. Both were so before, and the spec doesn't ask for them.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: N1 and F2 are open
- [ ] Every document in the definition of done updated and matching the code: the help, where N1, F2 and N2 say
- [ ] Head still green after this commit

**Verdict: FAIL.** Open: 0 critical, 2 important (N1 and F2, neither a safety finding), 4 nice-to-have (N2, N3, F3, F4). Fixed: F1 and F5.

## Changelog

| Date | Change |
|---|---|
| 2026-12-23 | Review attempt 2 of PR #229 against #228. |
