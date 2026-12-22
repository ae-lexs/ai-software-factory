---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#222
created: 2026-12-22
findings:
  - {id: F1, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 222: review against the ticket

**Spec source:** issue #222. **Diff:** PR #225, `main...a21f26995a70ce56dae3c0a41f83c29065ba0b87`.
**Reviewer:** independent reviewer (Claude), 2026-12-22, fresh context: the handed set only. **Attempt:** 1. **Scope:** planned PR 3 of 3, part (c), done-when 8 and 9; parts (a) and (b) are merged and not judged.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | No: a follow-up issue with Problem, Done when, and Scope and class |
| Decision section: concerns answered; no needs-human-approval left | No such section. Item 8 leaves the choice open (match the handbook, or record a departure); the PR makes it in the rule's own row |
| Definition of done: each item names an artifact; Documents row present | Items 8 and 9 are testable. No Documents row; the PR body's Documents table was used instead |

**Grade:** usable with the gaps above.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Skill | `skills/go/SKILL.md` (row G-ERR-4, changelog) | no prediction in the handed set; serves item 8 |
| Test and record | `internal/skillcheck/gerr4_test.go`, `docs/work/222/red-3.log` | as above |
| Pin | `factory.yaml` (0.27.0 to 0.28.0) | as above; a file under `internal/` changed, so `make pin-bump` needs it |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `6064da1` | `docs/work/222/red-3.log`: the rule gives no form for hiding the cause, and `errorlint` refuses the `%v` it gave | yes: `a21f269` follows it (`checks/commits.txt`) |

Reproduced: with the old row put back, the test fails with the same message at the same line, and the linter gives the same message on the old form.

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| The old rule and the lint contradict each other; the quoted message | linter run on `%v` with `err` | holds, word for word |
| The bold text is the handbook's and is unchanged | `03_ERROR_PHILOSOPHY.md:22` | holds |
| "The handbook writes `%v` on the error" | `03_ERROR_PHILOSOPHY.md:135`, `:168`, `:369`; `09_QUICK_REFERENCE.md:167-173` | holds: each line says what the PR body says it does |
| Probe table | linter run, below | holds for all eight forms |
| The rule's form must be the test file's code, word for word, and `make go-lint` lints it | `internal/skillcheck/gerr4_test.go`; mutants M1 to M3 | holds |
| The form keeps the text and hides the identity | `TestTheErrorHidingFormHidesTheIdentity` | holds |
| Only a test file changed under `internal/`; the vendored copy is not touched | `diff.patch` | holds |
| Gate PASS and native race tests on `a21f269` | the two logs in `checks/`; the gate log's lint says 0 issues | holds |
| CI on the head | still running when the set was built | pending: the merge waits for it |

**Probes**, golangci-lint v2.16.0 at the `Makefile`'s digest with this repo's config, `--max-same-issues 0` (at the default of 3 the fourth refusal is not shown):

| Form | Lint |
|---|---|
| `%v` on `err`; `%s` on `err` | refused, both |
| own sentinel with `%w`, then `%v` or `%s` on `err` | refused, both |
| `%v` or `%s` on `err.Error()` | accepted, both |
| own sentinel with `%w`, then `%v` or `%s` on `err.Error()` | accepted, both |

**Mutants**, each in a scratch copy of the head:

| # | Change | `internal/skillcheck` tests | Lint |
|---|---|---|---|
| M1 | the rule's form back to `%v` on `err` | fail | not run |
| M2 | `hide` back to `%v` on `err` | fail | not run |
| M3 | both together | pass | refused: `make go` still fails |
| M4 | `errorlint` removed from `.golangci.yml` | fail | not run |
| M5 | `errorlint` also under `linters.disable` | pass | 0 issues |
| M6 | `errorlint` setting `errorf: false` | pass | 0 issues |
| M7 | the row's prose says "Otherwise `%v` on the error", the form kept | pass | not run |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 8 | Following G-ERR-4 as written passes the lint; the rule matches the handbook or records its departure and why | The form is linted with 0 issues. The invariant is kept, and the row says what the handbook writes and why the form differs | yes |
| 9 | The PR body says whether the handbook needs the same change | The body's "Does the handbook need the same change?": not to be right; a one-line note would help | yes |
| D | Documents: `skills/go/SKILL.md` | Row and changelog changed, and they match the lint. A search for `G-ERR-4`, `errorlint` and the old advice found no other current document that repeats it; `docs/work/` holds it only as past records | yes |

**The handbook's meaning.** The handbook wants the cause's message kept and its identity hidden from `errors.Is` and `errors.As`. `err.Error()` does both, so only the spelling departs.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | claims have a link, an issue or PR reference, a named test, or a `(no link: reason)`; see Raise the bar for one that could be closer |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | rules walked over `gerr4_test.go`; none broken |
| Known failure classes K1-K5 | no | the test fails on a missing row, form or file (K1); no make, shell or step sequence in the diff (K2 to K5) |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | test-gap | Three ways the row and the lint can drift apart pass both the tests and the lint | mutants M5, M6, M7 | open |

**F1, every instance:**

- **M5:** the test looks only at `linters.enable`. With `errorlint` also under `linters.disable` it is off, and the test still passes. `enabled` in `internal/skillcheck/skillcheck_test.go` already checks both lists and could be used here.
- **M6:** with `errorf: false`, `errorlint` stays on but no longer refuses `%v`, so the row's "refuses that" would be false.
- **M7:** only the form is compared. Prose that gives the old advice again beside it passes.

It doesn't block: in M5 and M6 the form the rule gives still passes the lint, and M7 needs an edit to the row that a reviewer sees. The drift that item 8 is about, a form the lint refuses, is caught (M1 to M3).

No critical or important findings.

## Read scope

Only the handed set. The linter's container image and the native Go toolchain were run, on scratch copies of `head/`.

Not checked, because the handed set has no git history: that the commit `18ba141` in the PR body's handbook links resolves. The line numbers were checked against the vendored copy in `head/`.

## Raise the bar (not blocking)

- **A nil error.** `err.Error()` panics on a nil `err`, where `%v` prints `<nil>`. The form belongs after `if err != nil`, and the row could say so.
- **A repo without `errorlint`.** The row implies that `%v` on the error is right there, but doesn't say so outright.
- **The own-sentinel form.** The PR body's table shows that `%w` on an own sentinel with `err.Error()` is accepted. That is the usual way to translate an error at a boundary (G-ERR-2), and the row doesn't mention it.
- **PR body.** "The review of #221 suspected it" could link `docs/work/149/review.md`, where the note is. The red excerpt cuts the test's message after "hiding the cause" without marking the cut.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit: CI was pending when this was written

**Verdict: PASS.** No critical or important finding is open.

## Changelog

| Date | Change |
|---|---|
| 2026-12-22 | Review attempt 1 of PR #225 against #222, part (c). |
