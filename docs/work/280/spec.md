---
type: spec
schema_version: 1
work_item: ae-lexs/ai-software-factory#280
created: 2026-12-27
---

# Spec: the check after a teardown by hand can't look clean when it isn't (factory#280)

From the issue, and from Alexis's brief of 2026-12-27: the checklist runs completely as one script file, and each of its 13 checks reports pass or fail by name.

## Problem

`docs/ADOPTING.md` §9 has a block of thirteen `gcloud` lists for a repo without list commands. `docker compose run -T` reads standard input. Pasted into macOS's bash, the first command took the other twelve lines as its input: the screen showed `default` and no `FAILED`, which the note called clean (#276 review 2, N1).

## Outcome

1. `scripts/teardown-check.sh SETTINGS CHECKOUT` runs the 13 lists. Each prints one line, `PASS` or `FAIL`, with the list's name. The checks change nothing in the project.
2. A check passes only when its list ran, exited 0, didn't warn that something may be left out, and showed no name. Compute networks may show `default`.
3. Clean is one last line, `teardown-check: CLEAN, 13 of 13 passed`, with exit 0. Anything else, a run that is cut included, exits non-zero and never prints it.
4. Run from a pasted block, all 13 checks run, and so does the line after it.
5. The lists get the settings, `HOME`, `PATH` and `USER` and nothing else of the shell's, and the project in the settings. Settings or a checkout it can't use: exit 2 before any list.
6. §9 of `docs/ADOPTING.md` uses the script in place of the block, and says: the event row may be there (F6); no deploy may still be running, what to do when the teardown fails or a name shows, and the default region (N3); no label to be had in the teardown either (N4). A warning from the cluster list is a failure (N2), in the script.

## Threat class

`mistakes`. The script reads, and never deletes.

## Out of scope

The lists themselves on the pilot (its #159), and `factory train`.
