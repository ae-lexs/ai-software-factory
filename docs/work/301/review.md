---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#301
created: 2026-12-30
attempt: 2
verdict: pass
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F3, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F4, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item #301: review against the ticket

**Spec source:** issue #301, and the owner's brief for the item. **Diff:** PR #302, `main...c4173701158fab1b6f8e13b8bfa732f6f501e2c0`; the last code commit is `fe87730`.
**Reviewer:** Claude, fresh context, 2026-12-30, given the spec, the PR body, the diff, the diff since review 1, the head's tree (gate log and review 1 included) and the brief. **Attempt:** 2

**In short:** review 1's three findings are fixed, and I found no critical or important one. 600 generated combinations of runs and options gave the exit code the brief asks for every time. Two nice-to-haves are open, both about wording that promises slightly more, or says slightly less, than the code does.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | A short bug issue: problem, done-when and scope only |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | None in the issue. The brief settles both rules |
| Definition of done: each item tagged and naming an artifact; Documents row present | Five checkable items; no Documents row. The PR body lists the documents |

**Grade:** usable with the gaps above.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| The gate | `scripts/merge-checks.sh` and its suite | yes |
| The assignee | `internal/run/` (`owner.go`, `cmd.go`, `render.go`), `internal/prompt/prompt.go`, `internal/config/config.go`, tests, golden files, `factory.yaml` | yes |
| The lint check | `scripts/assignee-check.sh`, its suite, `Makefile`, `scripts/tests/tmp.test.sh` | yes |
| Documents, evidence | `stages/verify.md`, `stages/execute.md`, `CONTRIBUTING.md`, `docs/ADOPTING.md`, `docs/work/301/` | yes |

No prediction was in the handed set; "yes" means the file belongs to the item.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `0ed4008` | `docs/work/301/red-1.log`: the RMP#164 pattern exits 1, the prompt assigns the logged-in account, a run starts with no owner | yes (`4129281` is next) |
| `976afa8` | `docs/work/301/red-2.log`: both F1 cases exit 0 instead of 3; six F2 forms not flagged | yes (`fe87730` is next) |

## Claims checked against the diff

"Fuzz" is 600 generated cases on a stubbed `gh`: one to four suites and one to five attempts of a check, in two workflows, with five option sets (none, `--late`, `--required-only` with the check required or not, and both options together). Each compared the head's exit code with an independent model of the rule, and with `main`'s script (`6304c7e`). No mismatch with the model. The head was more lenient than `main` in 22 cases only: 17 superseded by a newer pass (exit 0), 5 waiting on a newer run (exit 3).

| Claim | Where it holds | Result |
|---|---|---|
| Cancelled before it started, then a newer pass: passed | `read_checks`, `capacity`, `superseded` | holds: suite, fuzz; two cancelled runs and then a pass too |
| Cancelled and never run again, or only an older pass: blocks | `.id > $l.id` in `read_checks` | holds: suite, fuzz, with every option set |
| Cancelled after a runner or a step: blocks | `never_started` | holds: suite; also when only an earlier attempt had steps |
| A newer run that failed or was skipped: blocks | `ok` in `read_checks`; the newer suite keeps its own verdict | holds: suite, fuzz |
| Another workflow's or app's check of the same name doesn't count | `workflow_of`, `actions` | holds: suite; another workflow's queued run leaves it `FAILED` under every option set |
| A newer run still waiting holds every read (exit 3), also late or not required | `unproven` in `capacity` and `evaluate` | holds: suite, fuzz, and with `--late` and `--required-only` together |
| What can't be read is exit 2 | `never_started`, `workflow_of` | holds: suite |
| #200, #207, #289 and #104 unchanged | the older cases of `merge-checks.test.sh` | holds: they pass, and the fuzz has no other difference from `main` |
| The execute prompt names the owner | `prompt.go`, `render.go`, `owner.go` | holds: `TestPromptAssignsTheOwner`, golden files |
| The prompt and `stages/execute.md` were the only two places that assign | a search of the head's tree for the word, and for `gh` create and edit calls | holds; the word is left only in the lint check's own pattern |
| A missing or malformed owner, or the agent account, is refused before a claim | `Main` in `cmd.go`, `checkOwner` | holds: `TestRunRefusesWithNoOwner` |
| `make lint` refuses "me" in an assign call | `assignee-check.sh`, `Makefile` | holds for the usual forms; F4 for some lists |

**Suites run:** `merge-checks` (179 passed), `merge-eligible` (56), `assignee-check` (48); `go vet`, `gofmt` and the tests of `internal/run`, `prompt`, `config`, `iteration` and `mergeeligible` in the pinned Go image. All pass. `tmp` gave 111 passed and 1 failed in my copy: `adr-amendment-check.sh` needs a parent commit, and the copy had a single one. The gate log of `fe87730` has it at 112 passed.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Cancelled before it started, a newer run passed: not a failure | the `301 RMP#164` cases | yes |
| 2 | Otherwise it stays a failure; a newer unfinished run holds the gate as pending | the other `301` cases, the `301 F1` ones included | yes |
| 3 | Every assign names the owner; a bad owner is refused first | `owner301_test.go`, golden files | yes |
| 4 | `make lint` fails on "me" in an assign call | `assignee-check.test.sh` | yes for the usual forms (F4) |
| 5 | Live, read-only: RMP#164's head passes | I repeated the read with this head's script: 25 passed, 0 failed, both cancelled runs named | yes |
| D | Documents: `stages/verify.md`, `stages/execute.md`, `CONTRIBUTING.md`, `docs/ADOPTING.md` | in the diff; `stages/verify.md` states the whole rule | yes; F5 for summaries elsewhere |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link | no | `scripts/pr-body-check.sh` is clean: 25 claims, 3 with a reason |
| L3 Reading outside the handed set | yes, listed | Read scope, below |
| L4 Go skill | no | errors carry the file and the reason, wrapped as the package already does; no contexts or goroutines added |
| L5 Terraform skill | no | no Terraform |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | With `--required-only` or `--late`, a cancelled check whose newer run is still queued didn't hold the gate. | `capacity` marks it `unproven`; `evaluate` keeps it plain `pending`; exit 3 in the suite and the fuzz | fixed |
| F2 | nice-to-have | docs-code-mismatch | The lint check missed more forms than it said, and flagged reads. | the six forms are caught, with tests; the header lists the filters it flags and the forms it can't see | fixed |
| F3 | nice-to-have | docs-code-mismatch | "Every attempt was cancelled" wasn't the rule the code applies. | the script's header, the comment on `capacity`, `stages/verify.md` and the PR body now say the latest attempt and every earlier one that failed | fixed |
| F4 | nice-to-have | docs-code-mismatch | **The lint check misses the word after some first entries of a list, and in joined Go strings.** | `judge` in `scripts/assignee-check.sh` | open |
| F5 | nice-to-have | docs-code-mismatch | **Five summaries of `--late` and `--required-only` leave out the new case that holds.** | below | open |

**F4.** The header says the word is flagged "anywhere in a comma-separated list". The pattern accepts only letters, digits and hyphens as an earlier entry. Not flagged, and not under "Not seen":
- `gh pr edit 7 --add-assignee "${OWNER},@me"` (`"$OWNER,@me"` is flagged);
- `gh pr create --assignee "$(owner),@me"`;
- `gh pr create --assignee <owner>,@me`;
- `gh pr create --assignee octo_acme,@me` (a login with an underscore);
- `"gh pr create --assignee " + "@me"` in Go.

Reproduction: one tracked file for each in a new repo, then `scripts/assignee-check.sh --root <repo>`. The head's tree holds none of them. Fix: let an earlier entry be any run of characters but a blank or a comma, and add joined strings to "Not seen".

**F5.** `stages/verify.md` and the script's header say that a check cancelled before it started, with its newer run unfinished, holds even when late or not required. These still give the older rule with no exception:
- `stages/execute.md`, Gate: a late check still pending "doesn't hold the gate";
- `stages/review.md`, Agent merge: a check `main` doesn't require may be pending "unless an earlier attempt of it failed";
- `docs/ADOPTING.md`, the `scripts/merge-checks.sh` row;
- the `required-checks` help in `internal/mergeeligible/mergeeligible.go`;
- the `ci-green` help in `internal/iteration/iteration.go`: late checks "may finish later".

Nice-to-have, because the gap is on the strict side: the gate waits where a reader may not expect it, and its own line says why. Fix: a short clause in each, or a pointer to `stages/verify.md`.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| The checks of RMP#164's head, through this head's script (read-only `gh`) | done-when 5 | done-when 5 only; `live-164.log` shows the same |
| `scripts/merge-checks.sh` at `6304c7e` | to compare with `main` | yes, for "never worse than `main`" |
| The branch's commits and their file lists, from git | red-first order; the head adds only logs to `fe87730`; every commit is the agent account's | yes, for those three |
| PR #302's head, assignee and checks | its state | no |

**Not checked:**
- CI on `c417370`: GitHub still had `0728ddc` as the PR's head when I last read it, with every check green there. For the same reason I couldn't open the PR body's links to the new commits, or confirm that the live body is the one I was handed.
- ShellCheck and the public-artifact check: I didn't run either. The first isn't on this machine; the second needs the operator's private deny file. A search of the PR body, review 1 and the item's live and red logs for home folders and wiki links found nothing.

## Raise the bar (not blocking)

- `stages/verify.md` has the verify report record each capacity check and its job ids. Say the same for a superseded one (also in review 1).
- The test "301: the newer run is queued: pending, 3" ends its pattern in `|0 failed`, so it doesn't check suite 21's own line. The `301 F1` cases now cover that.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code (F5 is a nice-to-have)
- [ ] Head still green after this commit: to check once it is pushed

## Changelog

| Date | Change |
|---|---|
| 2026-12-30 | Review attempt 2 of PR #302 against #301. |
