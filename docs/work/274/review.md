---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#274
created: 2026-12-27
attempt: 2
verdict: fail
safety: [F1]
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: important, kind: fail-open, status: fixed}
  - {id: F3, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F4, severity: important, kind: other, status: fixed}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F6, severity: nice-to-have, kind: other, status: fixed}
  - {id: F7, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F8, severity: nice-to-have, kind: docs-code-mismatch, status: deferred}
  - {id: F9, severity: nice-to-have, kind: claim-without-proof, status: fixed}
  - {id: F10, severity: nice-to-have, kind: other, status: fixed}
  - {id: N1, severity: important, kind: docs-code-mismatch, status: open}
  - {id: N2, severity: important, kind: fail-open, status: open}
  - {id: N3, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N4, severity: nice-to-have, kind: other, status: open}
  - {id: N5, severity: nice-to-have, kind: other, status: open}
---

# Work item 274: review against the ticket

**Spec source:** issue #274 (the issue body, as it is). **Diff:** the pull request for #274, `main...2128394c4d29c2f68f51de49d8f2382a01bb38f0`.
**Reviewer:** a fresh Claude Code agent, 2026-12-27, given the handed set only. **Attempt:** 2

**In short:** the repairs and the check after them now hold on `main`'s code, and the safety finding F1 is closed. Two important problems are in the new text for a teardown by hand. It misreads the lists' output, so followed as written it always stops, or takes a failed read for "nothing there" (N1). And it can call a window closed while something billable is left (N2). No open finding is a safety finding: nothing found makes a careful reader destroy what isn't the window's.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, done when, decision, scope and class are there. No test plan or measurement plan; acceptable for a half-day documents-only item |
| Decision section | One concern, decided by the orchestrator, linked |
| Definition of done | Four items, each checkable. Not tagged; the document is named |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Documents | `docs/ADOPTING.md` | yes |
| Documents | `standards/artifacts.md` (one sentence) | no, but it answers F8 and the pull request names it |
| The item's record | `docs/work/274/spec.md`, `tried.log`, `review-1.md` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| none | recorded exception in the pull request's body: a document only | not applicable; the exception holds, as the diff has no code |

## Claims checked against the diff

"Run" is a throwaway test in a copy of the head, with the package's own stand-in cloud. "Log" is seen in `tried.log`, not run again. "Read" is from the code only.

| Claim | Where it holds | Result |
|---|---|---|
| The three files, `<state>`, lower case, the timer's file name | `newDesk`, `jobLabel`, `lastWindow`, `notePath`, `Plist` | holds (state path, label and the argument order run; the rest read) |
| `window.yaml` is the manifest's block and nothing else | `save`, `render` | holds (run: the two texts are equal) |
| Each block repaired from the other | `current` | holds (run, with a tick before and after) |
| Another window's block is caught by `record` | `record`, `live` | holds (run: `status` 0, `record`, the timer and `close` 3, nothing destroyed) |
| Past the deadline, `close`; "no window is open" when the timer was first | `teardown`, `locked` | holds (run) |
| NOT armed: `close` | `status` | holds (run) |
| The `deploying.json` line gives a valid row and the file goes | `settle`, `finish`, `event` | holds (run) |
| The helper passes only the settings, the label, `HOME`, `PATH`, `USER` | the note's `run` | holds (run in bash and zsh) |
| By hand: `live` and `remaining` print nothing when nothing is there | `inventory` | **does not hold** (N1, run) |
| By hand: every line of `live` ends in the label | `inventory` | **does not hold** (N1, run) |
| By hand: nothing live, go to 4 | `teardown`, `idle` | **does not hold** (N2, run) |
| After step 4 the timer removes itself | `idle` | holds (run), when `remaining` is empty too |
| The commands of a teardown by hand were not run against a cloud | the pull request's body | true, and said openly; it is why N1 was missed |
| No code, message, check or ADR changed | `diff.patch` | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | A short note: where, which window, how to repair each, how to check | `docs/ADOPTING.md` §9 | yes |
| 2 | Each step tried against `main`'s code | `tried.log` | in part: the teardown by hand's reading of the lists was not tried, and is wrong (N1) |
| 3 | When not to repair and to tear down by hand | *Tearing down by hand* | in part: when is right, how is not (N1, N2) |
| 4 | Documents only | `diff.patch` | yes |
| D | `docs/ADOPTING.md`; `standards/artifacts.md` | both updated; the first doesn't match the code in N1 and N2 | in part |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no code |
| L2 A PR claim without a link to its source | no | claims are linked; the gate says it has no link; CI is the pull request's own checks |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go skill | no | no Go in the diff |
| L5 Terraform skill | no | no Terraform in the diff |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important, **safety** | fail-open | The teardown by hand skipped every guard and didn't say so. | Read: it now says that no check stands in front of it, passes the settings and the label, looks at `live` first and stops on anything unlabelled. Run: what the helper passes on. How the output is read is a new finding, N1; it errs towards stopping | fixed |
| F2 | important | fail-open | The check could pass on a wrong repair. | Run: with another window's id in both files, `record` exits 3; a wrong id or outcome in `deploying.json` is caught by the file and row check. Past the deadline that check isn't asked for (N3) | fixed |
| F3 | important | docs-code-mismatch | Past the deadline, step 4 misread a good repair and a lost timer. | Run: `status` 3 with the old refusal, then `close` 0; a second `close` says "no window is open" and `status` "none open"; the timer gone, then `close` 0. Log: the timer gone past the deadline | fixed |
| F4 | important | other | A half-cut `window.yaml` could overwrite the last good text. | Read: all three files are copied first, and a good block needs every field "even when a message says which file to use". Log: `TestManualCutCopy` shows that message | fixed |
| F5 | nice-to-have | docs-code-mismatch | No repair for a manifest damaged outside its block. | Read: a row for it. Log: `TestManualWholeManifest` | fixed |
| F6 | nice-to-have | other | A closed window could be reopened. | Read: "Nothing live: don't restore the window" | fixed |
| F7 | nice-to-have | docs-code-mismatch | "Exits 3" was said of cases that exit 0. | Read: now "the timer usually refuses" | fixed |
| F8 | nice-to-have | docs-code-mismatch | Two documents said otherwise. | Read: `standards/artifacts.md` now has the exception. ADR-002 still says that a cut `deploying.json` stops every command "until a person removes it" | deferred: the spec allows no ADR change, and the pull request says so |
| F9 | nice-to-have | claim-without-proof | `tried.log` showed less than it was cited for. | Log: the timer's refusal on `deploying.json` and "NOT armed" are there now. Its header still says that every command refuses, while `status` exits 0 below it; the pull request's body has it right | fixed |
| F10 | nice-to-have | other | Lost riders and the lost event row weren't mentioned. | Read: both are | fixed |
| N1 | important | docs-code-mismatch | **The teardown by hand misreads what the lists print, so it can't be followed to its end.** `live` and `remaining` always print a first line, `project<TAB><the project's id>`, also when nothing is there: `factory train` refuses a list without it, "so that an empty list is an answer and not a failure". The note says the opposite in three places. (a) Item 2, "Every line has to end in the window's label. If one doesn't ... stop": the project line never does, so a correct environment always stops the teardown, and goes on costing. (b) Item 3, "print nothing": a complete teardown never passes, and an output that is truly empty, which the code treats as a failed read, does. (c) Step 2, "the end of each line is the id": not the project line's. The line is also the one proof of which project the command reached, and a second one means that another project is involved, where the code refuses; the note mentions neither. Not safety: read as written, it stops before anything is destroyed. | Run: with nothing there, both lists are `project\tPROJECT_ID\n`; with an empty output, `close` exits 3, "can't read what is live"; with a second project, `close` exits 3, "another project is involved". Read: `inventory`. The repo's real script isn't in the handed set, but `factory train` refuses any other output | open. Say: exactly one `project` line, naming the project of `<settings>`; none, or a second one: stop. Every `resource` line ends in the label. Nothing there means the `project` line alone |
| N2 | important | fail-open | **"Nothing live" is taken for "nothing left".** Step 2 (no timer file) and item 2 both go from "nothing live" straight to item 4, which closes the records. `remaining` is only read after a `down`. `factory train` reads it every time, and keeps the window open when it lists anything: a teardown cut halfway can leave something billable that `live` doesn't show. In step 2's case there is no timer to notice, so it costs with no record that it exists. | Run: nothing live and one thing remaining: `close` and the timer both exit 3, "the window stays open: still there after the teardown". Read: `teardown`, `idle` | open. Go to 4 only when `live` and `remaining` both list nothing, in both places |
| N3 | nice-to-have | fail-open | Past the deadline the note asks for `close` "instead", so the check of `deploying.json` and the events row is skipped. With a mistyped outcome `close` exits 0 and the bad row stops the next `open`; with a wrong id it exits 0, there is no row, and the file stays. The teardown itself is right in both. | Run, both | open. Ask for the third check after `close` too |
| N4 | nice-to-have | other | The helper has two gaps. In step 2 with no timer file it needs an id that the reader doesn't have yet (`live` runs without `DEPLOY_WINDOW` when `open` calls it, so it can be left out there). And with a wrong path to `<settings>`, `grep` prints an error but the command still runs, with no project set. | Run: the second, in bash and zsh. Read: the first (`open`, `env`) | open |
| N5 | nice-to-have | other | Two things to look at before a teardown by hand aren't named. (a) `<state>/checkout` may not be at the window's commit: `record` or `close`, tried with an older window's block, moves it. (b) A deploy whose session died can still be running (`<state>/running`): a damaged block makes the commands refuse before they would stop it, and it could create resources after the teardown. | Read: `mine`, `atCommit`; `locked` calls `current` before `settle` | open |

Two important findings are open, N1 and N2. Neither is critical or a safety finding, and both are a few words in the note's text. Neither makes `main` worse, which has no text on this at all.

**Tried with no harm found:** a tick between damage and repair, and between repair and `record`; both blocks taken from another window; a repair past the deadline; another project in the list. Nothing that wasn't the window's was destroyed.

## Read scope

Only the handed set.

## Raise the bar (not blocking)

- A read-only `factory train` command that lists what is live and remaining, with its own checks, would replace most of the teardown by hand. It is code, so not for this item.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: N1 and N2 are open
- [ ] Every document in the definition of done updated and matching the code: N1, N2
- [ ] Head still green after this commit. At review: the gate passed on the reviewed head, and all six checks passed, `test-macos` included

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 2 of the pull request for #274. |
