---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#276
created: 2026-12-27
attempt: 2
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: fixed}
  - {id: F2, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: F3, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: F4, severity: nice-to-have, kind: other, status: fixed}
  - {id: F5, severity: nice-to-have, kind: other, status: fixed}
  - {id: F6, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: N1, severity: important, kind: fail-open, status: open}
  - {id: N2, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N3, severity: nice-to-have, kind: other, status: open}
  - {id: N4, severity: nice-to-have, kind: other, status: open}
---

# Work item 276: review against the ticket

**Spec source:** `docs/work/276/spec.md` (the issue body plus outcome 5). **Diff:** the pull request for #276, `main...e2f28d168eda215aebf7fb4565d5a95b4f038e4a`.
**Reviewer:** a fresh Claude Code agent, 2026-12-27, given the handed set only. **Attempt:** 2

**In short:** the five findings of the review of #274 (its N1 to N5) are closed, and so are F1 to F5 of attempt 1. F6 is fixed in one of its two places. One new important problem is in the block of lists added for F1. Pasted into macOS's own bash, or fed to any shell on its standard input, only the first list runs: `docker compose run` reads the other twelve lines as its input. What is left on the screen is `default` and no `FAILED`, which is exactly what the note calls clean (N1). It is a cost gap, not a safety finding, and `</dev/null` in the `list` helper closes it.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Problem, outcome, test plan, measurement plan, decision and definition of done are there |
| Decision section | Two concerns, both decided and linked |
| Definition of done | Three items, each tagged and naming an artifact; the document row is there |

**Grade:** usable as is.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Documents | `docs/ADOPTING.md` | yes |
| The item's record | `docs/work/276/spec.md`, `tried.log`, `review-1.md` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| none | recorded exception in the pull request's body: a document only | not applicable; the diff has no code |

## Claims checked against the diff

"Run" was seen in this review: a throwaway test in a copy of the head with the package's own stand-in cloud, a shell with a stand-in `gcloud` in a container, or the real tools in a container with no network. "Log" is seen in `tried.log` only. "Read" is concluded from the text or the code.

| Claim | Where it holds | Result |
|---|---|---|
| #274's N1: one `project` line; none or a second one stops; an empty output is a failed read | §9, by hand, 4; `inventory` | closed (read; log: both refusals) |
| #274's N2: the records closed only when both lists show nothing, in both places | §9, step 2 and by hand, 4 and 5; `teardown` | closed (run: with one thing remaining, `close` exits 3 and doesn't run `down`) |
| #274's N3: the event row is checked after `close` | §9, step 4 | closed; one sentence there isn't always right (F6) |
| #274's N4: the label left out where unknown; the helper stops on a wrong path | §9, step 2 and `run` | closed (run in bash and zsh: a missing file runs nothing, exit 2; read: the other cases). One case has no label later either (N4) |
| #274's N5: the checkout at the window's commit; nothing still running | §9, by hand, 1 and 3 | closed (run: F2, F3 below) |
| Step 6 ends cleanly and the timer removes itself | `idle` | holds (run: the tick exits 0 and disarms, and the next `open` passes) |
| With no timer, `close` works once the block is good | §9, step 2; `teardown` | holds (run: exit 0) |
| The `settings` value is what the `shasum` line prints | `settings` | holds (run: the same command with `sha256sum`) |
| The lists on a repo without list commands name the project | §9, the `list` helper | holds (run: F1) |
| "The note's list block as written, in bash and zsh" lists only `default` | the pull request's body, `tried.log` | log; as a script file all 13 run (run). The log doesn't say how it was run, and pasted into macOS's bash one runs (N1) |
| With the context unset, the pilot's teardown touches no cluster | the pilot's `teardown.sh`, step 1 | holds (run: `kubectl delete namespace` with no context fails on `localhost`; read: the script goes on) |
| `factory train open` refuses on a repo without the list commands | `open`, `live` | holds (read) |
| `make deploy` and `make teardown` weren't run | the pull request's body, `tried.log` | said openly |
| No code, message, check or ADR changed | `diff.patch` | holds |
| The gate and the checks passed on this head | `checks/` | holds (read: the gate log ends in PASS; six checks passed) |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Outcome 1 to 5 in the text | `docs/ADOPTING.md` §9 | 1 to 4 yes; 5 in part (N1) |
| 2 | Each step tried | `docs/work/276/tried.log` | yes, except what it says wasn't run |
| D | `docs/ADOPTING.md` | updated; matches the code except F6 | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no code |
| L2 A PR claim without a link to its source | no | claims are linked; the gate says it has no link; CI is the pull request's own checks |
| L3 Reading outside the handed set | nice-to-have N2 only; not the verdict | see Read scope |
| L4 Go skill | no | no Go in the diff |
| L5 Terraform skill | no | no Terraform in the diff |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | On a repo without the lists, the last check could pass on the wrong project. | Run: the project and the partial-error setting of the `list` helper reach the command in the container, through `run`; the real `gcloud`, with another project configured, takes the one passed. The region is the reader's to fill in | fixed |
| F2 | nice-to-have | fail-open | `lsof` doesn't see a container. | Run: after the note's `kill`, `lsof` exits 1 and `docker ps` still shows the container, which is what the note now asks to look at | fixed |
| F3 | nice-to-have | fail-open | A changed checkout and changed settings had no counterpart by hand. | Run: `close` refuses a changed checkout, exit 3, and the hash compares equal. Read: both are asked for | fixed |
| F4 | nice-to-have | other | What to do when a first step can't be done wasn't said. | Run: a missing checkout prints STOP in bash and zsh; it only prints it, so the reader has to stop. Run: the unset context. Read: no block text left, another cluster | fixed |
| F5 | nice-to-have | other | The part for a repo without the lists left out the start and the end. | Read: the settings against what `make deploy` was given, the closing record, and the cluster warning in the main part are there | fixed |
| F6 | nice-to-have | docs-code-mismatch | **"The deploy has no row" isn't always so, in a second place.** By hand, 6 is fixed. Step 4, after the deadline, now says of a `deploying.json` that is still there: "its id was wrong and the deploy has no row: move it away". The row can be there: it is written before the live list is read, so when that read fails, the row is written and the file stays. A file then repaired with a wrong id stays after `close`. The harm is small, as the note asks to move the file and not to add a row. | Run: a deploy whose next `live` fails, a wrong id written, `record`, `close`: exit 0, the file is there and so is the window's row | open. "may have no row: look" |
| N1 | important | fail-open | **The block of lists can stop after its first line and look clean.** `docker compose run -T` passes on its standard input. When the 13 lines are pasted into macOS's own bash (3.2), or a shell reads them from its standard input (a here-document, a pipe), the first `list` takes the other 12 as input and they never run. The screen shows the pasted lines, then `default`, and no `FAILED`: by the note, "No other name, and no `FAILED`" is a clean project. The reader then writes the closing while a cluster still costs. This check is the only proof there, as F1 said, and there is no timer. It doesn't happen when the lines are a script file, or when zsh gets a paste the terminal marks as one, as most terminals do. | Run, with the note's block, `docker compose` and a stand-in `gcloud` that reports a cluster still there. Calls made of 13: script file 13; paste in zsh with paste marks 13; without them 1; paste in bash 3.2 1; `bash -s` 1; `zsh -s` 1. Where 1 ran, the cluster isn't shown and nothing says `FAILED`. With `</dev/null` added, 13 in bash 3.2 and `bash -s` | open. Put `</dev/null` before the `\|\|` in `list`. Print each list's name too, so that a missing one is seen |
| N2 | nice-to-have | fail-open | **A cluster list with a zone missing passes.** `CLOUDSDK_COMPUTE_ALLOW_PARTIAL_ERROR=false` covers the `compute` lists only. `container clusters list` prints a warning, "The following zones did not respond ... List results may be incomplete", and ends well: no name, no `FAILED`. The warning is on the screen, but the note doesn't say to look for one. | Read: the list command in `gcloud` 595.0.0. Not run: it needs a zone that is down | open. "No other name, no `FAILED` and no warning that a list may be incomplete" |
| N3 | nice-to-have | other | **The part for a repo without the lists has three gaps left.** (a) It doesn't ask that no `make deploy`, or container of one, is still running; by hand, 1 does, for the main part. (b) It doesn't say what to do when `make teardown` doesn't exit 0, or when a list shows another name: only that it must not. (c) The default region isn't given, and the lists need one when the settings name none. | Read: the note; the pilot's `deploy.sh` and `teardown.sh` (`us-central1`) | open. One sentence each |
| N4 | nice-to-have | other | **With no timer file and something in `remaining` only, the label is never known.** Step 2 leaves out `DEPLOY_WINDOW` "which you don't know yet" and sends the reader to the teardown by hand, where `run` needs it, and `remaining` has no labels. When no block text is left either, the note doesn't say to leave it out there too. The pilot's teardown doesn't read it. | Read: the note; `inventory`; the pilot's `teardown.sh` | open |

One important finding is open, N1. It is a cost gap, so not a safety finding. It doesn't make `main` worse: `main` says nothing about such a repo.

**Tried with no harm found:** the steps in order to their end, a tick after step 6 and the next `open`; `close` with no timer; something remaining only. In no case tried did the note lead to destroying what isn't the window's.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| `pilot/`: the pilot's scripts at 7da4eba, handed with the set | Step 5 of the spec | N3, N4 |
| `gcloud` 595.0.0 and `kubectl` in a toolbox image already on the machine, no network and no credentials | What the project setting, an unset context and a missing zone do | N2; supports F1 and F4 as fixed |

## Raise the bar (not blocking)

- A script in the pilot that runs these lists and exits non-zero on anything left would replace the block. It is code in another repo, so not for this item.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: N1 is open
- [ ] Every document in the definition of done updated and matching the code: F6
- [ ] Head still green after this commit. At review: the gate passed on the reviewed head, and all six checks passed, `test-macos` included

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 2 of the pull request for #276. |
