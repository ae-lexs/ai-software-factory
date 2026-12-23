---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#228
created: 2026-12-23
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: nice-to-have, kind: other, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 228: review against the ticket

**Spec source:** issue #228. **Diff:** PR #229, `main...52660d06833abcc79cd1f329fe76677058b40fa5`.
**Reviewer:** Claude, fresh context, 2026-12-23, given the handed set only (spec, PR body, diff, head tree, checks). **Attempt:** 1

In the examples, URL is another repo's address and `dir/` is a folder the tree holds. "Before" is the code with this PR's diff reversed.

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
| Prompt check | `internal/prompt/source.go`, `prompt.go` (comment), `source228_test.go` | yes |
| Skill names | `internal/skills/named.go`, `named_test.go` | yes |
| Help | `internal/runattempt/runattempt.go`, `help218_test.go` | yes |
| Documents, pin, log | `stages/execute.md`, `factory.yaml`, `docs/work/228/red-1.log` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `d268b7e` | `docs/work/228/red-1.log`: the new tests fail on the old code. I ran the head's tests on the old code and got the same failing cases | yes, by the PR body and the two commits in the merge-check log; the handed set has no git history to confirm the order |

No earlier test was changed or removed: the test files only gain lines.

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. Only the names on the `New skill:` line are exempt | `internal/skills/named.go` (`newRE`, `Named`) | holds. 28 texts tried: next line, next item, next paragraph, a wrapped list, CRLF, a table, a quote, bold |
| 2. A path is the copy only when the sentence says so; the folder the work goes in doesn't count | `internal/prompt/source.go` (`copyRE`, `copyOfRE`, `notCopyRE`) | holds for every example of the issue; **does not hold** for a copy the work is to make (F2) |
| 3. A label or an instruction that opens a line is seen | `sentences`, `opensLine` | holds for paragraphs, list items and quotes |
| 3. A label that opens a sentence is seen | `sources` | holds |
| 3. A bold references label exempts only its own list | `blocks` | **does not hold** when a heading or a label follows the list with no blank line (F1) |
| 3. A fence is closed only by a marker as long as its own | `blocks`, `fenceRE` | holds |
| 4. The three texts name the quoted skill text | `stages/execute.md` rule 6, the help, `Opts.Exists` | holds |
| 5. Tests for each, red first; what passes today still passes | the test files | tests are there and came red first; some citations and copies that passed are now refused (F3, F4) |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | `New skill:` line | above | yes |
| 2 | Only the copy counts | F2 | in part |
| 3 | Labels, bold list, fence | F1 | in part |
| 4 | Three texts | above | yes |
| 5 | Tests | F3, F4, F5 | in part |
| D | Documents: `stages/execute.md`, the `run-attempt` help | Both updated. The help's "in the list right under a bold line" and "not a folder the work goes in" don't match the code where F1 and F2 say | in part |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no keys in the diff |
| L2 A PR claim without a link to its source | no | the red run is linked; the local scan is marked as having no link, and its log is in the handed set |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | regular expressions and pure functions; `go vet` and `gofmt` are clean |
| Known failure classes K1 to K5 | no | no config, make, sequence or ordering code is touched |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | The exemption of a bold references label runs on past its list when the next heading or label follows with no blank line. For a heading, this is new in this PR | `internal/prompt/source.go`, `blocks`: `inItem = item \|\| inItem && (blank \|\| !after \|\| ...)` | open |
| F2 | important | fail-open | A folder where a copy is still to be made counts as the copy | `internal/prompt/source.go`, `copyRE`, `copyOfRE`, `notCopyRE` | open |
| F3 | nice-to-have | other | Ordinary sentences that do say where the copy is are now refused | `copyRE`, `copyOfRE`, `opensLine` | open |
| F4 | nice-to-have | other | Which labels end a `Source:` label is a fixed list, so some citations that passed are refused and one kind of source now passes; a noun that looks like a verb is refused on a later line too | `otherLabelRE`, `opensLine` | open |
| F5 | nice-to-have | test-gap | No test covers F1 or F2, and one guard can be removed with every test green | `source228_test.go` | open |

Neither important finding is a safety finding as `stages/review.md` defines it: a miss loses no data, leaks no secret, changes nothing destructively and gets around no protective guard. The cost is a child that starts without something it needs.

**F1.** While the last line was an item, any line that follows with no blank line between is taken as part of that item. That includes headings and bold labels. All of these pass with nothing refused:

- **A heading. Refused before, passes now:**
  - `**Related:**`, `- #12`, `## Work`, `Source: URL`
  - the same with `- Source: URL` under the heading, with or without a blank line after the heading
  - `**Related:**`, blank, `- #12`, `### Work`, `- Read URL first.`
  - `**Changelog**`, `- x`, `# Work`, `- Read URL`
  - `**Links:**`, `- #12`, `## Solution`, `Read URL first.`, `Sources: URL`
  - `**Related:**` with two items, `## Solution`, `- **Source:** [the handbook](URL)`, `- Write it`, blank, `- Read URL first.`: before, both lines were refused; now, none.
- **A bold label or a `Source:` line. Passed before, still passes:**
  - `**Related:**`, `- #12`, then `**Work:**` and `- Source: URL`, with or without a blank line between those two
  - `**Related:**`, `- #12`, `**What to do**`, then `Read URL` or `1. Read URL`
  - `**Related:**`, blank, `- #12`, `**Solution**`, blank, `1. Read URL`
  - `**Related:**`, `- #12`, then `**Source:** URL` or `Source: URL`
- **Other lines right after the list. Passed before, still passes:** a table row `| Source | URL |`; a code fence and then `Source: URL`; and, after a blank line, a numbered list `1. Read URL` under a bulleted one.

A heading with no blank line above it is common in issues, and Markdown ends the list there. The scope says no check is weakened; for the heading case this one is. It also contradicts done-when 3, the PR body ("exempts only the list right under it") and the help. Fix: a heading always ends the exemption, and so does a line that is a bold label, or that opens with a label (`opensLine`), and isn't indented.

**F2.** `copyRE` takes "a copy in", "the copy in", "copied to" and "at" right after the link, whatever the verb before them; `notCopyRE` stops only a few words. These pass, with URL as a source or a reading:

- a copy to be made: `Read URL to make a copy in dir/`, `Source: URL, make a copy in dir/`, `(make a local copy at dir/)`, `create a copy under dir/`, `put a copy in dir/`, `add the copy at dir/`, `the item adds a copy at dir/`, `Download URL, keep a copy in dir/`
- a copy that is missing or not yet there: `needs a copy in dir/`, `still to get a copy in dir/`, `without a copy in dir/`, `cannot find a copy in dir/`, `once copied to dir/`, `when copied to dir/`, `want it copied to dir/`; with the path first, `dir/: a copy of URL is missing`
- a place to put it: `Clone URL at dir/`, `Download URL at dir/`, `Copy URL at dir/`

(`dir/` is in backticks in each.) All passed before too, so this is no regression. But done-when 2 says the folder the work goes in doesn't count, and the PR body says "neither does a copy still to be made". An item whose work is to vendor a source is the case where the child most needs the URL. Fix: refuse when a verb of making or a missing word (make, create, add, put, keep, get, need, want, once, when, without, cannot) stands in the gap, and take "at" right after the link only when the verb is read, or there is none.

**F3.** These passed before and are refused now. The sentence says where the copy is:

- `Source: URL, copied into the repo at dir/`, `vendored in the repo at dir/`, `a copy is in the repo at dir/`, `a copy in the repo, dir/`, `copied in this repo under dir/`, `(copy in the tree: dir/)`, `(in the tree at dir/)`
- `a full copy is at dir/`, `a pinned copy is in dir/`, `whose copy is dir/`, `our copy is dir/`
- `copied verbatim to dir/`, `copied (v1.2) to dir/`, `copied to the folder dir/`, `copied as dir/`, `mirrored in dir/`, `checked in at dir/`, `now at dir/`, `vendored with its license at dir/`
- path first: `dir/, a verbatim copy of URL`, `dir/, the repo's copy of URL`, `dir/ - a copy of URL` (a dash of either kind), `copied verbatim from URL`, `copied on 2026-12-01 from URL`
- `Source: URL` with `Copy at dir/` or `Copy in the repo: dir/` on the next line: "Copy" is read as an instruction and splits the sentence

It fails closed, the reason gives a form that passes, and the scan of 250 real issues found none, so it doesn't block. "In the repo" is the most likely one: rule 6 itself says "Put a copy in the repo".

**F4.**

- **Refused now, passed before.** `Owner: a`, `Source: Alexis's brief`, then a line `Issue:`, `PR:`, `Epic:`, `Context:`, `Discussion:`, `Tracked in:`, `Depends on:`, `Blocks:` or `Links:` with URL. The PR body says a `Source:` label ends "at a line with another label, such as `Parent:` or `Owner:`"; it ends only at the labels in `otherLabelRE`.
- **Refused now, passed before, as the spec asks:** a citation after a claim, `Runs are cancelled after 24 h. Source: URL`. The same in a table, `| Claim | Source: URL |` and `| Risk | Source: the plan | [#79](URL) |`.
- **Passes now, refused before:** `Source: the handbook`, then `Reference implementation: URL` or `Related work: port URL`.
- **A noun read as an instruction, now on a later line too:** `Read access for the bot: URL`, `Open design question: URL`, `Copy errors: URL`, `Fetch timeout: URL`, `Clone detection (URL)`; and a sentence that wraps before a capital, `The menu has`, `Open in browser, URL`. At the start of a paragraph this was finding N2 of #218's last review.

**F5.** Four mutants, three valid and one that didn't compile. Without `otherLabelRE` in `opensLine`, and without the removal of the declarations in `Named`, a test fails. Without `notCopyRE` in the path-first branch of `hasCopy`, every test passes. No test puts a heading or a label right after a bold label's list (F1), or has a sentence with "make a copy in" (F2).

**What I ran**, on scratch copies in the pinned Go container:

- `go vet` and `gofmt`: clean. Tests of `internal/prompt` and `internal/skills`, and the help tests of `internal/runattempt`: pass.
- About 170 specs through `Check`, and 28 texts through `Named`, on the old code and the new.
- Four specs of 16 to 64 KB for the rule's cost: the same as before.

The full suites, the CI results and the scan over real issues were read from `checks/`, not repeated. `test-macos` was still queued there.

## Read scope

Only the handed set.

## Raise the bar (not blocking)

- A list of words can't settle what a sentence means. One fixed form for a copy in `templates/ticket.md`, read strictly, would replace most of `copyRE` and `notCopyRE`.
- The reason for a refusal could say how to mark a link as a citation, not only how to name a copy.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F1 and F2 are open
- [ ] Every document in the definition of done updated and matching the code: the help, where F1 and F2 say
- [ ] Head still green after this commit

**Verdict: FAIL.** Open: 0 critical, 2 important (F1 and F2, neither a safety finding), 3 nice-to-have (F3 to F5).

## Changelog

| Date | Change |
|---|---|
| 2026-12-23 | Review attempt 1 of PR #229 against #228. |
