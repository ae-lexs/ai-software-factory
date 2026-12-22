---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#222
created: 2026-12-22
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: important, kind: injection, status: fixed}
  - {id: F3, severity: important, kind: fail-open, status: fixed}
  - {id: F4, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F5, severity: nice-to-have, kind: other, status: fixed}
  - {id: F6, severity: nice-to-have, kind: test-gap, status: fixed}
  - {id: F7, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: F8, severity: nice-to-have, kind: claim-without-proof, status: fixed}
  - {id: N1, severity: important, kind: fail-open, status: open}
  - {id: N2, severity: important, kind: docs-code-mismatch, status: open}
  - {id: N3, severity: nice-to-have, kind: other, status: open}
  - {id: N4, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N5, severity: nice-to-have, kind: other, status: open}
  - {id: N6, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 222: review against the ticket

**Spec source:** issue #222. **Diff:** PR #224, `main...36ced39f065f1f29301f12c2762d2dd3eb3b1b88`.
**Reviewer:** independent reviewer (Claude), 2026-12-22, fresh context: the handed set only. **Attempt:** 2. **Scope:** planned PR 2 of 3, part (a), done-when 5 to 7; parts (b) and (c) are not judged.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | No: a follow-up issue with Problem, Done when, and Scope and class |
| Decision section: concerns answered; no needs-human-approval left | How the check finds a named skill was left to this PR's design; the rule is in the red commits' tests, the PR body and `stages/execute.md` |
| Definition of done: each item names an artifact; Documents row present | Items 5 to 7 are testable. No Documents row; the PR body's Documents table was used instead |

**Grade:** usable with the gaps above.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Go code | `internal/run/{render,cmd}.go`, `internal/prompt/prompt.go`, `internal/skills/{named,skills}.go`, `internal/runattempt/runattempt.go` (help) | no prediction in the handed set; all serve part (a) |
| Tests, goldens, records | `internal/{run,prompt}/skills222_test.go`, `internal/skills/named_test.go`, two test helpers, six goldens, `docs/work/222/` | as above |
| Documents and pin | `stages/{execute,review}.md`, `docs/ADOPTING.md`, `skills/README.md`, `factory.yaml` (0.27.0) | as above |

## Red-first proof

| Red commit | Failing output | Precedes the implementation commit? |
|---|---|---|
| `5687371` | `docs/work/222/red-2.log`: no skill reaches a prompt; a spec naming one that isn't there passes | yes: `b3e38e4` follows it |
| `16706dd` | `docs/work/222/red-2b.log`: an empty skill in the child's tree is given by path | yes: `c7a321e` follows it |
| `6445c31` | `docs/work/222/red-2c.log`: 19 naming cases, and the head's own skill given to the reviewer | yes: `36ced39` follows it |

## Review attempt 1's findings

| # | Fixed? | How it was checked |
|---|---|---|
| F1 | yes, for every form it listed | `TestNamed` has a case for each, and all pass. The rewrite brought in a new way past the check: N1 |
| F2 | yes | `reviewPrompt` never reads a head-only skill; it takes the text from `origin/main`. A mutant that gives the head's copy again fails `TestReviewPromptCarriesTheSkills`. The three texts agree with the code |
| F3 | yes | `reviewPrompt` returns an error naming the skill. A mutant without it fails the same test |
| F4 | yes | `docs/ADOPTING.md` §3 corrected, and it says how one item adds a skill |
| F5 | yes | both messages now also suggest rewording; a declaration in a numbered list, a quote or a table is read |
| F6 | yes | both mutants that survived at attempt 1 are now caught |
| F7 | yes, for the forms it listed | cases in `TestNamed`; other URL forms remain: N4 |
| F8 | yes | the sentence has its `(no link: reason)` |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| Both prompts have a Skills section: the repo's list, then labels, then the spec | `skillsFor`, `skillsText` | holds |
| Execute: by path when the child's files hold the skill, else the whole text | `executeInputs` | holds |
| The reviewer gets the factory's skill, or the repo's from `main`, never the head's version | `reviewPrompt`, `mainSkill` | holds |
| The check refuses a skill the spec names and the prompt doesn't carry | `prompt.Check`, `skills.Named` | does not hold after a "New skill:" line (N1) |
| "Only the names that open the line are exempt" | `newRE` in `internal/skills/named.go` | does not hold: names on later lines are exempt too (N1) |
| A skill is named by path "in the factory's own URLs too" | `urlRE` | holds for `blob` and `tree` with a one-part ref; not for others (N4) |
| Fails closed on the list, the labels, an unknown skill in either, an empty `SKILL.md` | the tests of `internal/run` | holds |
| Over the 256 issues, every name found is a real skill | a local scan, disclosed | not checked: the issues are not in the handed set |
| Dry render of realtime-messaging-platform#96 holds the whole Go skill | `checks/dry-render-rmp-96.md`, compared by script: all 144 lines, quoted, in one block | holds |
| Gate PASS and native race tests on `36ced39` | the two logs in `checks/` | holds |
| "All eight findings are fixed in attempt 2" | the table above | holds for what they listed |
| CI on the head | still running when the set was built | pending: the merge waits for it |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 5 | The applicable skills in the prompt, from the list, the labels and the spec, as text or a path, across repos | `skillsFor`; its tests; the dry render | yes, but for a spec-named skill lost through N1 |
| 6 | The check refuses an item whose spec names a skill that wasn't rendered | N1 | no |
| 7 | Red first; golden renders for a factory item and an RMP Go item; the dry render | three red logs, `execute-factory-skills.golden`, `execute-rmp-skills.golden`, `checks/dry-render-rmp-96.md` | yes |
| D | Documents: `stages/execute.md`, `stages/review.md`, `docs/ADOPTING.md`, `skills/README.md`, two help texts | all in the diff; `stages/execute.md` rule 6 and the `run-attempt` help are left out of date (N2) | no |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | claims have a link, a named test, or a `(no link: reason)` |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | rules walked over the changed Go; none broken |
| Known failure classes K1-K5 | yes | K1: N1, N4. K2 to K5: no hit |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 to F8 | as at attempt 1 | as at attempt 1 | see the table above | `docs/work/222/review-3.md` | fixed |
| N1 | important | fail-open | After a "New skill:" line, the skill named next, on a later line or in the next paragraph, is taken as new too: it is neither carried nor refused | `internal/skills/named.go:13`, `:29` | open |
| N2 | important | docs-code-mismatch | Two texts that list what the prompt check skips leave out the quoted skill text this PR adds | `stages/execute.md:42`, `internal/runattempt/runattempt.go:228-230` | open |
| N3 | nice-to-have | other | With CRLF line ends, the render and the check read different names from one spec | `internal/skills/named.go:16`, `internal/run/render.go` (`skillsFor`) | open |
| N4 | nice-to-have | fail-open | Other factory URLs, and other backticked forms beside the word, still name nothing | `internal/skills/named.go:22-27` | open |
| N5 | nice-to-have | other | A list of names runs over blank lines, so an unrelated word is refused as a skill | `internal/skills/named.go:13` | open |
| N6 | nice-to-have | test-gap | No test covers N1, N3 or N5, nor "or", "then" and "plus" in a list | `internal/skills/named_test.go` | open |

Neither open important finding is a safety finding of this item's class (`mistakes`): neither loses data, leaks a secret, changes repos or infrastructure destructively, or gets around a guard listed in `stages/review.md`. Both are gaps in what the item promises.

**N1.** `nameList` joins names over any white space, blank lines included, with an optional "the". `newRE` uses it to read the names that open a "New skill:" line, so it goes on past that line. Rendered through `RenderDry` and `reviewPrompt` on the test fixture, each of these passed both, with no refusal and the second skill not listed:

- "New skill: `concurrency`", a blank line, "The `factory-new` skill is the model: follow it." `factory-new` exists and is not carried.
- The same with `nosuch`, which nobody has: not refused.
- A list, "- New skill: `concurrency`" then "- `nosuch` skill: follow it.": not refused.

`Named` alone also loses a name given by path when the next list item opens with it. A declaration followed by the skill it is modelled on is ordinary text for an item that creates a skill, the case the line exists for. It is also a regression: `Named` at `c7a321e` returned `factory-new` for these texts. It contradicts the PR body ("Only the names that open the line are exempt"), the `run-attempt` help and the comment on `Named`. Fix: in `newRE`, let names be separated by spaces, tabs and marks only, never a line end, with a case for the next paragraph and the next list item.

**N2.** `prompt.Check` now skips the `> ` lines of the Skills section for every rule (placeholder, path, command). A skill text naming a missing path and a command outside the allow list gave no problem. The skip is right, and the package comment states it. These don't:

- `stages/execute.md` rule 6: "Three parts aren't held to that", listing the quoted spec, the header and heading lines. There are now four.
- `factory run-attempt --help`, "Not checked:", which names only the quoted spec as quoted text.
- The comment on `Opts.Exists` in `internal/prompt/prompt.go:361-364`, the same list (minor).

Fix: add the quoted skill text to each.

**N3.** `skillsFor` reads the issue body as GitHub gives it; the check reads the quoted copy, whose CRLF is made LF. `gap` accepts no carriage return. So "Load the `factory-new`", CRLF, "skill first." isn't carried by the render, and the check then refuses it, saying the factory has no such skill, which is false. In a review prompt it is dropped with no error. `Named` at `c7a321e` read this text. It needs a name and the word split over a line end, and execute fails closed, so it doesn't block. Fix: normalise line ends at the top of `Named`.

**N4.** These name nothing, so the check passes:

- Factory URLs: a branch with a slash (`blob/feat/1-x/skills/go/SKILL.md`), `refs/heads/main` in a raw URL, `raw/` or `blame/` in place of `blob/`, and an autolink that ends at the skill's folder (`<https://.../tree/main/skills/go>`: the `>` is read as part of the name).
- Paths: `skills/{go,concurrency}/SKILL.md`.
- Backticks: a name that is a link's text ("the [`go`](URL) skill"), "`go`'s skill", "the skill is `go`", "_`go`_ skill", and the names before "as well as" in a list.

The PR body and the documents say "in the factory's own URLs too" with no limit. Fix: widen `urlRE` and drop `<>` from the name when it only closes an autolink, or state the forms read.

**N5.** "Run `make`", a blank line, "`go` skill applies." gives `go` and `make`; "- `README`" then "- `go` skill" gives `go` and `readme`. The item is refused for a skill `make`. It fails closed, and the message says to reword. The cause is N1's.

**N6.** Of six mutants, the four in `internal/run` were caught. Two survived: "and" as the only joining word in `nameList`, and `prompt.Check` accepting a skill whose quoted text is blank (the render refuses that case first).

**Experiments run**, in scratch copies of the head, with the native Go toolchain and a binary stamped 0.27.0:

- `internal/skills`, `internal/prompt`, `internal/skillcheck` and `cmd/factory` in full, and the skill and label tests of `internal/run`, pass. `go vet` on the first two and `internal/run`, and `gofmt`, are clean.
- The suites `repo-standards` (90), `run-attempt` (7), `late-checks-docs` (20) and `artifact-check` (162) pass.
- `Named` over about 50 phrasings, a dozen of them compared with the version at `c7a321e`; over the issue's own text it finds none.
- `RenderDry` and `reviewPrompt` with seven specs each, the first through the prompt check.
- Six mutants (N6).

The full gate and race runs were not repeated; their logs are in `checks/`.

## Read scope

Only the handed set.

## Raise the bar (not blocking)

- `stages/spec.md` and `templates/ticket.md` could tell the spec's writer how to name a skill, declare a new one, or add a label.
- In a repo with its own copy of a factory skill, the executor reads the repo's copy and the reviewer the factory's, and the section calls both "the factory's skills". One line could say which copy applies.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: N1 and N2 are open
- [ ] Every document in the definition of done updated and matching the code: N2
- [ ] Head still green after this commit

## Verdict

**FAIL.** Open: 0 critical, 2 important (N1 and N2, neither a safety finding), 4 nice-to-have (N3 to N6). F1 to F8 are fixed.

## Changelog

| Date | Change |
|---|---|
| 2026-12-22 | Review attempt 2 of PR #224 against #222, part (a). |
