---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#276
created: 2026-12-27
attempt: 1
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F3, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: other, status: open}
  - {id: F6, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 276: review against the ticket

**Spec source:** `docs/work/276/spec.md` (the issue body plus outcome 5). **Diff:** the pull request for #276, `main...b634dde5458ebcce8a83c5b6fd796783bf80683e`.
**Reviewer:** a fresh Claude Code agent, 2026-12-27, given the handed set only. **Attempt:** 1

**In short:** N1 to N4 of the earlier review are closed, and N5 is closed except for a container left running (F2) and a changed checkout (F3). One important problem is in the new part, for a repo with no list commands. Its last check, the only proof there that nothing billable is left, doesn't say which project to list. `gcloud` then lists its own configured project, so every list can be empty with exit 0 while the window's project still costs (F1). No finding is a safety finding.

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
| The item's record | `docs/work/276/spec.md`, `tried.log` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| none | recorded exception in the pull request's body: a document only | not applicable; the diff has no code |

## Claims checked against the diff

"Run" was seen in this review: a throwaway test in a copy of the head with the package's own stand-in cloud, a shell, or a container with no network. "Log" is seen in `tried.log` only. "Read" is concluded from the text or the code.

| Claim | Where it holds | Result |
|---|---|---|
| N1: one `project` line; none or a second one stops; an empty output is a failed read | §9, by hand, 4; `inventory` | closed (run: the lists as printed; read: the refusals; log: both refusals) |
| N2: records closed only when both lists show nothing, in both places | §9, step 2 and by hand, 4 and 5; `teardown`, `idle` | closed (run: with one thing in `remaining`, `close` exits 3 without running `down`, and a tick refuses after a too early closing) |
| N3: the event row is checked after `close` | §9, step 4; `settle`, `event` | closed (run: a mistyped outcome gives exit 0 and an unreadable events file; a wrong id gives exit 0 and the file stays) |
| N4: the label left out where unknown; the helper stops on a wrong path | §9, step 2 and `run` | closed (run in bash and zsh: a missing file, no project and an empty project all run nothing and exit non-zero) |
| N5: the checkout at the window's commit; nothing still running | §9, by hand, 1 and 3 | in part: F2, F3 |
| Steps 1 to 6 end cleanly, and the timer removes itself | `idle` | holds (run: the tick exits 0 and disarms, and the next `open` passes) |
| `lsof`, `ps` and `kill` find and stop the process group | `System.Run`, `System.Stop` | holds for host processes (run); not for a container (F2) |
| `factory train open` refuses on a repo without the list commands | `open`, `live` | holds (read) |
| The pilot's teardown deletes the namespace in the current cluster and goes on when it can't | the pilot's `teardown.sh`, step 1 (`\|\| true`) | holds (read) |
| Its last line asks for a check and does none | the pilot's `teardown.sh` | holds (read) |
| Without `CLOUDSDK_COMPUTE_ALLOW_PARTIAL_ERROR=false` a zone that didn't answer is only a warning | `gcloud` 595.0.0 | holds (run: the default is true; read: its lister warns or raises by it). How to pass it isn't said: F1 |
| The live reads of the dev project | `tried.log` | log only; not repeated, as this review touches no cloud |
| `make deploy` and `make teardown` were not run | the pull request's body, `tried.log` | said openly |
| No code, message, check or ADR changed | `diff.patch` | holds |
| The gate and the checks passed on this head | `checks/` | holds (read: the gate log ends in PASS; six checks passed) |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Outcome 1 to 5 in the text | `docs/ADOPTING.md` §9 | 1 to 4 yes, with the gaps in F2 and F3; 5 in part (F1) |
| 2 | Each step tried | `docs/work/276/tried.log` | yes, except what it says wasn't run |
| D | `docs/ADOPTING.md` | updated; matches the code except F6 | yes |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no code |
| L2 A PR claim without a link to its source | no | claims are linked; the gate says it has no link; CI is the pull request's own checks |
| L3 Reading outside the handed set | no finding rests on it alone | see Read scope |
| L4 Go skill | no | no Go in the diff |
| L5 Terraform skill | no | no Terraform in the diff |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | fail-open | **On a repo without the lists, the last check can pass on the wrong project.** Step 3 says to list each kind "as the pilot's record does", and that every command has to exit 0 and list nothing. The record's commands carry no `--project`, and the note doesn't ask for one. `gcloud` takes the project from its own active configuration, not from `PROJECT_ID`, so with another one active every list can be empty with exit 0 while the window's project still costs. This check is the only proof there: the teardown's exit code isn't one, and there is no timer. The same step has two more gaps of the kind. (a) `CLOUDSDK_COMPUTE_ALLOW_PARTIAL_ERROR`, when exported in the shell, is lost: `run` clears the environment, and the pilot's toolbox passes on only the variables its compose file names. The warning case it is meant to stop then comes back, unnoticed. (b) The record's `--location` and `--region` are fixed to one region, while the scripts take `REGION` from the settings. | Run, no network: with another project configured and `PROJECT_ID` set, `gcloud` reports the configured one; the variable exported in the shell reaches neither a command under `run` nor a compose container that doesn't name it. Read: the record has no `--project`; the pilot's `docker-compose.yaml`, `schema.sh`, `teardown.sh`. Not run: a list against a real project | open. Give the form of the command: `run docker compose run --rm -T -e CLOUDSDK_CORE_PROJECT=<PROJECT_ID of the settings> -e CLOUDSDK_COMPUTE_ALLOW_PARTIAL_ERROR=false toolbox gcloud ...`, with the settings' region |
| F2 | nice-to-have | fail-open | **`lsof` doesn't see a container.** By hand, 1 takes "names no process" as "nothing is running". Every cloud step of the pilot's deploy runs in `docker compose run`. After the `kill` the note gives, `lsof` names nothing while the container works on until it ends by itself, so the lists can be read too early. It is a short window: the container does get the signal, the shell steps after it don't run, and step 4 reads the lists again after a `down`. `factory train`'s own stop has the same gap. | Run: a script of the pilot's shape, holding the file as `System.Run` does. 2 and 8 seconds after the `kill`, `lsof` exits 1 and the container is up and working; it ended when its work did | open. Add: `docker ps` shows no toolbox container of the checkout |
| F3 | nice-to-have | fail-open | **Two refusals of `factory train` have no counterpart by hand.** (a) A checkout with changes: `git rev-parse HEAD` is right and the files aren't, so a changed teardown runs. (b) Settings changed since `open`: the block's `settings` value is the start of the file's SHA-256, and the note asks only whether it is the project you mean. | Run: `close` exits 3 in both cases. Read: `atCommit`, `mine`, `settings` | open. Add `git status --porcelain` prints nothing, and the hash comparison where a block is left |
| F4 | nice-to-have | other | **What to do when a first step can't be done isn't said.** (a) `cd <state>/checkout` can fail, and `run` then works in whatever folder the shell is in; step 3 would catch most of it. (b) With no block text left, as after a normal closing, step 3 has no commit to compare. (c) On the pilot, when the current context names another cluster, or none, the note doesn't say how to go on: get the right credentials, or unset the context when the cluster was never made. The environment costs meanwhile. | Run: (a), in bash and zsh. Read: (b), (c) | open. Put `cd ... &&` or "stop if it fails"; one sentence each for the others |
| F5 | nice-to-have | other | **The part for a repo without the lists leaves out the start and the end.** (a) It doesn't ask whether the settings file holds what the person's `make deploy` was given (project, region, state bucket); the teardown acts on the file. (b) It doesn't say to record the closing in the manifest and the events file, or that this comes only after step 3. (c) The warning on the current cluster stands only here, but `run <the down command>` in the main part has the same effect once the pilot has its lists, if its teardown stays as it is. Not a safety finding: no repo in `deploys.yaml` can reach that step today, and `main` has no warning at all. | Read: the pilot's `deploy.sh` and `teardown.sh`, `deploys.yaml` | open |
| F6 | nice-to-have | docs-code-mismatch | **"The deploy has no row" isn't always so.** By hand, 6 says that if `deploying.json` was there, the deploy has no row in the events file. The row is written before the live list is read, so when that read fails the row is there and the file stays. A reader who adds a row by hand would make a second one. The sentence was on `main` already. | Run: a deploy whose next `live` fails leaves the file and one row for the window. Read: `finish` | open. "may have no row: look" |

One important finding is open, F1. It is a cost gap, so not a safety finding, and it doesn't make `main` worse: `main` says nothing about such a repo.

**Tried with no harm found:** something live without the label (`close` refuses, and the list by hand shows `-`); an early closing with something remaining (the timer stays and refuses); a mistyped path to `running` (`lsof` prints an error). In no case tried did the note lead to destroying what isn't the window's.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| `pilot/`: the pilot's scripts at 7da4eba, handed with the set | Step 5 of the spec | F1, F2, F5 |
| `gcloud` 595.0.0 in a toolbox image already on the machine, no network and no credentials | What the project and partial-error settings do | supports F1 |

## Raise the bar (not blocking)

- A read-only `factory train` command that prints both lists with its own checks would replace most of the reading by hand. It is code, so not for this item.
- `close`'s refusal on something unlabelled ends in "or tear down by hand", which the note now advises against until it is known whose it is. A message change, so not for this item.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F1 is open
- [ ] Every document in the definition of done updated and matching the code: F1, F6
- [ ] Head still green after this commit. At review: the gate passed on the reviewed head, and all six checks passed, `test-macos` included

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 1 of the pull request for #276. |
