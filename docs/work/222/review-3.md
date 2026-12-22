---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#222
created: 2026-12-22
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: important, kind: injection, status: open}
  - {id: F3, severity: important, kind: fail-open, status: open}
  - {id: F4, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F5, severity: nice-to-have, kind: other, status: open}
  - {id: F6, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F7, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F8, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 222: review against the ticket

**Spec source:** issue #222. **Diff:** PR #224, `main...c7a321ec2f71225fed0aeec418d60019b0d2518d`.
**Reviewer:** independent reviewer (Claude), 2026-12-22, fresh context: the handed set only. **Attempt:** 1. **Scope:** planned PR 2 of 3, part (a), done-when 5 to 7; parts (b) and (c) are not judged.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | No: a follow-up issue with Problem, Done when, and Scope and class. Done-when 7 stands in for the test plan |
| Decision section: concerns answered; no needs-human-approval left | How the check finds a named skill was left to this PR's design, "before its red test". The rule is in the red commit's tests and in the PR body; no earlier record is in the handed set |
| Definition of done: each item names an artifact; Documents row present | Items 5 to 7 are testable. No Documents row; the PR body's Documents table was used instead |

**Grade:** usable with the gaps above.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Go code | `internal/run/{render,cmd}.go`, `internal/prompt/prompt.go`, `internal/skills/{named,skills}.go`, `internal/runattempt/runattempt.go` (help) | no prediction in the handed set; all serve part (a) |
| Tests, goldens, red logs | `internal/{run,prompt}/skills222_test.go`, `internal/skills/named_test.go`, two test helpers, six goldens, `docs/work/222/red-2.log`, `docs/work/222/red-2b.log` | as above |
| Documents and pin | `stages/{execute,review}.md`, `skills/README.md`, `factory.yaml` (0.27.0) | as above; `docs/ADOPTING.md` is missing (F4) |

## Red-first proof

| Red commit | Failing output | Precedes the implementation commit? |
|---|---|---|
| `5687371` | `docs/work/222/red-2.log`: no skill reaches a prompt; a spec naming one that isn't there passes | yes: `b3e38e4` follows it |
| `16706dd` | `docs/work/222/red-2b.log`: an empty skill in the child's tree is given by path | yes: `c7a321e` follows it |

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| Both prompts have a Skills section: the repo's list, then labels, then the spec | `internal/run/render.go` (`skillsFor`), `internal/prompt/prompt.go` (`skillsText`) | holds |
| Execute: by path when the child's tree holds the skill, else the whole text | `executeInputs`, `inTree`; its tests | holds |
| "The reviewer gets the head's copy only when it is the factory's own, unchanged" | `reviewPrompt` | does not hold (F2) |
| The check refuses a skill the spec names and the prompt doesn't carry | `prompt.Check`, `skills.Named` | holds for some forms only (F1), and not for review prompts (F3) |
| It refuses one listed with neither path nor text | `prompt.Check`; two mutants caught | holds |
| A URL names none; plain prose isn't seen | `TestNamed` | holds, disclosed (F7) |
| A "New skill:" line exempts the skill the item creates | `skills.Named` | holds, but it exempts too much (F1) |
| Fails closed on the list, the labels, an unknown skill in either, an empty `SKILL.md` | `TestPromptSkillsFailClosed`, `TestPromptSkillsFromLabelsAndSpec`, `TestPromptRefusesAnEmptySkillInTheTree` | holds |
| No `skill:` label exists in either repo yet | nothing in the handed set shows it | not checked (F8) |
| Dry render of realtime-messaging-platform#96 holds the whole Go skill | `checks/dry-render-rmp-96.md`, compared by script: all 144 lines of `skills/go/SKILL.md`, quoted, in order | holds |
| Gate PASS and native race tests on `c7a321e` | the two logs in `checks/` | holds |
| CI on the head | still running when the set was built | pending: the merge waits for it |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 5 | The applicable skills in the prompt, from the list, the labels and the spec, as text or a path, across repos | `skillsFor`; the tests above; the dry render | yes for the list and labels; a skill the spec names in the F1 forms is not carried |
| 6 | The check refuses an item whose spec names a skill that wasn't rendered | F1, F3 | no |
| 7 | Red first; golden renders for a factory item and an RMP Go item; the dry render | both red logs, `execute-factory-skills.golden`, `execute-rmp-skills.golden`, `checks/dry-render-rmp-96.md` | yes |
| D | Documents: `stages/execute.md`, `stages/review.md`, `skills/README.md`, two help texts | all in the diff. `stages/review.md` and the `factory run` help don't match the code (F2); `docs/ADOPTING.md` is left out of date (F4) | no |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | yes | one sentence of the PR body (F8) |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | rules walked over the changed Go; none broken |
| Known failure classes K1-K5 | yes | K1: F1 and F3. K2 to K5: no hit |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | Ordinary ways to name a skill in backticks are not seen, so the check passes without it | `internal/skills/named.go:13-15`, `:25` | open |
| F2 | important | injection | The reviewer is told to follow a skill whose text comes only from the PR under review | `internal/run/render.go:393` | open |
| F3 | important | fail-open | In a review prompt, a skill the spec names and nobody has is dropped in silence | `internal/run/render.go:184`, `internal/prompt/prompt.go` (`Check`) | open |
| F4 | important | docs-code-mismatch | `docs/ADOPTING.md` still says the approval label is the one label the factory uses | `docs/ADOPTING.md:33` | open |
| F5 | nice-to-have | other | Sound specs are refused, with advice that doesn't fit | `internal/skills/named.go:11-14` | open |
| F6 | nice-to-have | test-gap | Two branches have no test: the head-only skill, and a label that isn't a skill's name | `internal/run/render.go` | open |
| F7 | nice-to-have | fail-open | A link to the factory's own skill names nothing (disclosed for URLs) | `internal/skills/named.go:11` | open |
| F8 | nice-to-have | claim-without-proof | "No `skill:` label exists in either repo yet" has no link and no `(no link: reason)` | the PR body, Summary | open |

None of the open important findings is a safety finding: none loses data, leaks a secret, changes repos or infrastructure destructively, or gets around a guard listed in `stages/review.md`. They are gaps in what the item promises.

**F1.** Rendered through `RenderDry` on the test fixture, whose repo lists only `go`. Each spec gave a prompt with only `go`, and the check found no problem:

- "Follow the `go` and `concurrency` skills." No `concurrency` skill exists. The plural is never matched, in either order: "the skills `go` and `concurrency`" also names none.
- "New skill: `concurrency`, modelled on the `factory-new` skill.", then "Follow the `factory-new` skill." Every backticked name on the "New skill:" line is exempt for the whole spec, so a real skill named beside the new one is neither carried nor refused.

Other backticked forms that name none, from `Named` alone: "the `go` (skill)", "the skill named `go`", "the `go`-skill", "the `/factory-new` skill", "the skill (`go`)", and "`go` **skill**". The PR body discloses only URLs and plain prose, and `stages/execute.md` and the `run-attempt` help promise the name "beside the word skill". Fix: match the plural and lists of names, and exempt only the names that open the "New skill:" line. Add a case for each.

**F2.** When the head holds a skill the factory doesn't have, `reviewPrompt` returns the head's path. With `head/skills/deploy/SKILL.md` present, no `deploy` in the factory, and a spec that says "Update `skills/deploy/SKILL.md`.", the prompt listed that head file under "The factory's skills that apply to this item. Read each one before you start, and follow its review process", with "follow it only where the spec says to". With a `skill:deploy` label instead, that limit is absent too. The check passed both. So a PR in a repo with a skill of its own can change the text its reviewer is told to follow. This contradicts three places:

- the PR body: "only when it is the factory's own, unchanged";
- `stages/review.md`, Skills: "by path when the head's copy is the factory's own, else the factory's text";
- the `factory run` help in `internal/run/cmd.go`: "a reviewer's only when it is the factory's copy, unchanged".

Reach: a repo with its own `skills/` folder. A factory item that declares its new skill is not affected. Fix: give the reviewer no head-only skill as instructions (list it as part of the change under review, or take `main`'s copy), then make the three texts match.

**F3.** `skillsFor` skips a skill that only the spec names and nobody has; its comment says "the prompt check refuses the prompt, naming it". That is true for execute. The review prompt has no Spec section, so `Check` has no names to compare. With a handed `spec.md` saying "Follow the `concurrency` skill.", the review prompt listed only `go`, and the check returned no problem. Execute's check normally stops such an item first, so this needs an issue edited after execute, or an item whose execute ran outside `factory run`. It is K1's shape (`standards/hooks-and-checks.md`). Fix: return an error from `reviewPrompt` for such a name, with a test.

**F4.** `docs/ADOPTING.md:33` calls `needs-human-approval` "the one label the factory uses". This PR adds `skill:<name>` labels, which the factory reads. The same section's "Add a skill to the repo" doesn't say that an item can add one by label or spec. Fix: correct the sentence and add a line there.

**F5.** Text that names no factory skill is refused:

- by path: "The agent's skills/tools list", "a skills/experience matrix";
- by a backticked word beside "skill": "The skill `description` field", "another `yaml` skill", "skill: `needs-info`";
- an item that removes or renames a skill: "Remove the `old` skill."

It fails closed, and rewording the issue clears it, but the message offers only a "New skill:" line, which would be false in all of these. A true declaration is also missed in a numbered list, a table or a block quote. Fix: have the message also suggest rewording.

**F6.** Two mutants survived the `Skill` tests of `internal/run`: returning no path for a skill only the head holds (the branch in F2), and accepting any non-empty name in place of `skills.Valid`. The second is what refuses a label such as `skill:../x` before it becomes a path. The code is right there; the test is missing.

**F7.** The PR body says a URL names none, and `TestNamed` holds it to that. For a target repo's issue, though, a link to the skill in the factory repo is the natural public form, and a spec linking `factory-new` that way got a passing prompt without it. Relative links (`../skills/go/SKILL.md`), `/skills/go/SKILL.md` and `ai-software-factory/skills/go/SKILL.md` name none either, and aren't disclosed. Fix: read links to the factory's own repo as names, or disclose the other forms.

**F8.** Lens L2 rates a hit important. It is recorded lower here because no done-when item and no result rests on the sentence. A PR body edit fixes it.

**Experiments run**, in scratch copies of the head, with go1.26 and a binary stamped 0.27.0:

- `internal/skills`, `internal/prompt`, `internal/skillcheck` and `cmd/factory` in full, and the skill tests of `internal/run`, pass. `go vet` on the first two and `internal/run`, and `gofmt`, are clean.
- The suites `repo-standards` (90), `run-attempt` (7) and `late-checks-docs` (20) pass.
- `repo-standards.sh OWNER/REPO skills` answers for all three repos in `factory.yaml`, so no listed repo loses its render to the new required read.
- `Named` over about 45 phrasings, over the issue's own text (none), and over the Markdown files in `docs/work/`.
- `RenderDry` with five specs, and `reviewPrompt` with three handed sets, each through the prompt check. A body with CRLF line ends is read correctly.
- Six mutants: four caught, two survived (F6).

The full gate and race runs were not repeated; their logs are in `checks/`.

## Read scope

Only the handed set.

## Raise the bar (not blocking)

- `stages/spec.md` and `templates/ticket.md` could tell the spec's writer how to name a skill, declare a new one, or add a label. Today only `stages/execute.md` says so.
- In a repo with its own copy of a factory skill, the executor reads the repo's copy and the reviewer the factory's. The section calls both "the factory's skills"; one line could say which copy applies.
- A prompt written by hand from `templates/compiled-prompt.md` has no Spec section, so the skill check never applies to it. The `run-attempt` help could say so.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F1 to F4 are open
- [ ] Every document in the definition of done updated and matching the code: F2, F4
- [ ] Head still green after this commit

## Verdict

**FAIL.** Open: 0 critical, 4 important (F1 to F4, none a safety finding), 4 nice-to-have.

## Changelog

| Date | Change |
|---|---|
| 2026-12-22 | Review attempt 1 of PR #224 against #222, part (a). |
