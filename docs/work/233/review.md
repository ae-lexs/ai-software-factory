---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#233
created: 2026-12-23
attempt: 1
verdict: pass
safety: []
findings:
  - {id: F1, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F2, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F3, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F4, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 233: review against the ticket

**Spec source:** issue #233. **Diff:** PR #234, `main...d7ddc52a43b0f4e2e5de60940a3c518087fd1271`.
**Reviewer:** Claude, fresh context, 2026-12-23, given the spec, the approval comment, the PR body, the diff, both trees, the check results and review 2 of #229 (the cited case). **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, done when, scope and class, decision, measurement plan. No test plan; none is needed for one document |
| Decision section | One row, cited to the owner's comment, which was in the handed set |
| Definition of done | Two items, both checkable by reading; the document is named |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Review contract | `stages/review.md` (one new rule, three sentences changed, one changelog row) | yes |

A comparison of the two trees shows no other changed file.

## Red-first proof

None, and none is due: no code changes.

## The rule against the approval

| Approval | `stages/review.md` | Result |
|---|---|---|
| A PR never lands if it makes main worse on what it touches | "A pull request never lands if it makes `main` worse on what it touches" | same |
| (a case main refuses that it lets through, or a weakened check) | "a case `main` refuses that it lets through, or a weakened check" | same |
| even when the landing condition allows it | "This holds even when the landing condition allows the merge" | same |
| a gap already on main goes to the item's one follow-up and does not block | "A gap already on `main` goes to the item's one follow-up and doesn't block" | same |
| Alexis, 2026-12-22 | the same name and date, with the link | same |

Nothing is dropped or softened in the rule itself. Added: the case, and in the landing condition "The rule below comes first", which is wider than the approval (F2).

**The case** matches review 2 of #229. N1 there is a source that was refused before and passes now, "a regression of this PR", important, and not a safety finding.

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| PR body: the file gets the approved rule | Standing rules, **Never worse than `main`** | holds |
| PR body: the landing condition, the rule on two attempts and the agent-merge conditions point to it | the three changed sentences | holds |
| PR body: nothing else in the file reads as enough on its own | the whole file, read | holds for every sentence that allows a merge; a few that sort findings don't mention the rule (F1) |
| PR body: no program checks the rule | `internal/mergeeligible/mergeeligible.go` (`verdict`), `internal/iteration/iteration.go` (`ReviewVerdict`), `internal/run/exec.go` (`Merge`) | holds. No field of a review says whether a finding is on `main` too. A failed review at attempt 2 with only an important finding open and an empty safety list gets a yes, as #229 would |
| PR body: the file says so | Agent merge, the review condition: "no program checks this one" | holds |
| Spec: no check changes | the two trees | holds |

`factory run --agent-merge` is stricter than `merge-eligible`: it merges only after a review with no critical or important finding open. So the case the rule was written for, a regression rated important, can reach a merge only in a session that merges by hand, where the new text applies.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The rule, the gap already on `main`, the citation | the table above | yes |
| 2 | The landing condition and the agent-merge conditions point to it, so that no other sentence reads as enough on its own | both point to it, and so does the rule on two attempts | yes; F1 lists sentences that could be clearer |
| D | Documents: `stages/review.md` | changed, with a changelog row; it matches the code | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no code |
| L2 A PR claim without a link to its source | small | F4 |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | no Go in the diff |

## Findings

| # | Severity | Kind | Finding | New or on `main` | Makes `main` worse? | Safety? | Disposition |
|---|---|---|---|---|---|---|---|
| F1 | nice-to-have | docs-code-mismatch | Sentences of `stages/review.md` that sort findings say nothing of a regression | the sentences are on `main`; the disagreement comes with the new rule | no | no | open |
| F2 | nice-to-have | docs-code-mismatch | "The rule below comes first" can be read as letting a critical gap already on `main` through | new | no: the programs still refuse | no | open |
| F3 | nice-to-have | docs-code-mismatch | Other files give the merge or park rule without the new one | the sentences are on `main`; the new rule leaves them incomplete | no | no | open; outside the spec's scope |
| F4 | nice-to-have | claim-without-proof | The PR body's sentence on what `merge-eligible` reads has no link and is incomplete | new, PR body only | no | no | open |

**F1.** None of these allows a merge, and the new rule says "never", so it wins. But read alone, each sends a regression somewhere else than "blocks":

- **What a safety finding is:** "A safety finding blocks a merge only if it is also in the item's threat class." An out-of-class one that is a regression now blocks too.
- **Within that definition:** input that `main` refused only because of shell argument parsing "is a contract difference to list". Read literally, it is also "a case `main` refuses that it lets through". The file doesn't say which holds.
- **Threat model:** findings on states that need crafted local access "go to the follow-up", with no exception for a regression.
- **On fail, a limited verification:** nice-to-haves go to the work item's list, also when one is a regression.
- **Outputs and Gate:** a review passes with only nice-to-have findings open, so a regression rated nice-to-have gets a `pass`. The agent-merge condition covers it with "at any attempt"; the Gate list doesn't.

The rule on a fallback landing agrees with the new one. The one on security bumps defers to the merge rules. Both are fine as they are.

A fix would be one sentence in the new rule: it applies whatever the finding's severity or threat class. Whether a shell-parsing difference counts is the owner's call.

**F2.** The approval puts the "never lands" half above the landing condition. "The rule below comes first" puts the whole paragraph above it, "a gap already on `main` ... doesn't block" included. The sentence just before it says that a critical or safety finding stops the item for Alexis. The two then disagree on a critical or in-class safety gap that `main` already has. The approval's own words don't settle this case. The code does, on the strict side: `merge-eligible` refuses an open critical finding and any listed safety finding that isn't fixed, and a critical finding can't be deferred. Clearer: "The rule below also has to hold."

**F3.** Outside `stages/review.md`, so not a miss of this spec:

| File | What it says | How it reads |
|---|---|---|
| `skills/factory-run/SKILL.md`, gates table, execute row | stops when "attempt 2's review found an in-class safety finding (park the item ...)" | as the whole condition; the one most worth changing. It does point to Standing rules |
| `internal/mergeeligible/mergeeligible.go`, help, `verdict` and "Not judged here" | the verdict "lets the merge happen" on a pass or the landing condition; not judged: whether the review is right, and the pull request's text | the list of what isn't judged leaves this rule out |
| `docs/ADOPTING.md` §9, `scripts/merge-eligible.sh` row | "The one check an agent merge needs"; the review "passes or meets the landing condition" | as enough on its own |
| `cmd/factory/main.go`, help; `internal/run/cmd.go`, help; the comment in `scripts/merge-eligible.sh` | "may the agent merge this pull request"; "the one required check"; "the one check" | as enough on its own, in short form |
| `stages/execute.md`, limit 3 and On fail | after attempt 2, "merges under the landing condition or is parked"; "merge or park" | points to Standing rules, so a reader reaches the rule |
| `templates/compiled-prompt.md`, limits | "two execute attempts, then merge or park" | short form, no pointer |
| `stages/README.md`, Standing rules line | lists the standing rules by name | the new rule isn't in the list; the landing condition wasn't either |

Nothing in `standards/`, `schemas/`, `docs/design/`, `docs/adr/`, `CONTRIBUTING.md` or the prompts in `internal/prompt` contradicts the rule. The reviewer prompt rates a weakened check important, which agrees with it.

**F4.** "`merge-eligible` reads a review's verdict and safety findings" has no link. It also reads the attempt and each finding's severity and status. The conclusion drawn from it is right. Lens L2 rates a hit important. It is recorded lower here because the sentence names the program, whose code and help are in the repo, and no done-when item rests on it. An edit of the PR body fixes it, with no commit.

**No critical or important findings.**

**Checks, read and not repeated:** the gate log says PASS for the reviewed head. CI on it: `go`, `lint`, `pin-bump`, `test-linux` and `gitleaks` passed; `test-macos` was still queued, and the merge waits for it.

## Read scope

Only the handed set. It held two sources beyond the usual parts: the approval comment and review 2 of #229. The comparison with the approval and the check of the case rest on them; both are public.

## Raise the bar (not blocking)

- The rule depends on knowing which findings are new, but neither the Outputs list nor the review template asks a reviewer to say so. One column, "new in this PR or already on `main`", would give whoever merges the answer. A frontmatter field could later let `merge-eligible` check it.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit, `test-macos` included

## Changelog

| Date | Change |
|---|---|
| 2026-12-23 | Review attempt 1 of PR #234 against #233. |

**Verdict: PASS.** No critical or important finding is open. The rule says what the owner approved, the case is described correctly, the sentences that allow a merge point to the rule, and no check is changed. Four nice-to-have findings are open, none a safety finding.
