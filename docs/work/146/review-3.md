---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#146
created: 2026-12-27
attempt: 1
verdict: fail
safety: [F1, F2, F3, F4, F5]
findings:
  - {id: F1, severity: important, kind: other, status: open}
  - {id: F2, severity: important, kind: other, status: open}
  - {id: F3, severity: important, kind: fail-open, status: open}
  - {id: F4, severity: important, kind: fail-open, status: open}
  - {id: F5, severity: important, kind: fail-open, status: open}
  - {id: F6, severity: important, kind: claim-without-proof, status: open}
  - {id: F7, severity: nice-to-have, kind: other, status: open}
  - {id: F8, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F9, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F10, severity: nice-to-have, kind: other, status: open}
  - {id: F11, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F12, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 146, planned PR 2: review against the ticket

**Spec source:** `docs/work/146/spec-pr2.md`, as `spec.md` in the handed set. **Diff:** the pull request for planned PR 2 of #146, `02cfc8e...b89232dbd11c7cd903ba76ad315965812af51090`.
**Reviewer:** fresh-context Claude agent, 2026-12-27, given the spec, the PR body, the diff and the head's tree. **Attempt:** 1

**In short:** on a plain home folder the install and the rollback work, and a failed step leaves something to go back to. They are not safe yet on a home where a config folder is a link (F1, F2), and the install says "Installed" with both checks `ok` in three cases where the agent session is not protected (F3, F4, F5). Fix these before a person runs it on a real home.

In this file, HOME is the home folder, "the personal folder" is its `.claude`, and "the profile" is its `.claude-agent`.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | A short spec for one planned PR: solution, measurements and "Done when" are there; no separate test plan |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | The one open choice (an OS sandbox for the execute child) is named as still a decision |
| Definition of done: each item tagged and naming an artifact; Documents row present | Seven items; no tags and no Documents row |

**Grade:** usable with one gap: it doesn't say what the install does when a folder it backs up or writes is a link (F1, F2).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Install, rollback | `scripts/install-agent-profile.sh`, `scripts/rollback-agent-profile.sh`, `scripts/lib/agent-profile.sh`, `profile/settings.json`, `Makefile` | yes |
| Sandbox, hooks | `scripts/claude-sandbox.sh`, `scripts/claude-hook.sh`, `scripts/resume.sh`, `hooks/lib/delete-guard-analysis.sh` | yes |
| Go | `internal/preflight`, `internal/run`, `internal/runattempt` (test only), pin 0.40.0 | yes |
| Documents | `docs/ADOPTING.md`, `standards/hooks-and-checks.md`, `CONTRIBUTING.md`, `skills/factory-run/SKILL.md` | yes |
| Tests, evidence | three suites in `scripts/tests/`, `docs/work/146/` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `3b0c291` | `docs/work/146/red-3.log`: the new cases fail on the old code | yes, it is the parent of `b89232d` |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. Refuses while any Claude Code process runs, and names each | `ap_procs`, `ap_none_running` | holds (run) for the names it knows; F9 |
| 1. Backs up, checks the copy, prints its path, before any change | `copy_dir`, `ap_listing` | does not hold when a folder is a link (F1). Holds (run) for spaces, a pipe, and a file that can't be read, which is refused |
| 1. Writes the profile and points `claude-agent` at it | the changes section | does not hold for some aliases (F3), nor for a clone path with a space (F5) |
| 1. `--dry-run` prints every change and makes none | the plan section | holds (run); it doesn't warn of F1 or F2 |
| 2. The rollback undoes it and deletes nothing | `put_back`, `ap_set_alias` | does not hold for a linked profile (F1). Holds (run) otherwise, also when its own copy step fails and it is run again |
| 3. Loosened profile refused by the install and by preflight, by name | `why` in the install, `checkProfile` | holds: install run, Go read only |
| 4. `status` sees a dead `TMPDIR` hook and a broad write root; roots compared as folders | `broad`, `within`, `physical` | dead hook holds (run); broad root does not (F4) |
| 4. The guard refuses a command that sets a test seam | `seam` | holds (run) for `NAME=`; F7 |
| 5. The execute overlay denies work root, prompts and reports | `executeOverlay`, `DenyRoots` | holds (read) |
| 6. `TestSandboxExitCodes` with `TMPDIR` in the resolved temp folder | `plain` in the test | holds (read); the new comparison is stricter than the old one |
| 7. #47's table | `standards/hooks-and-checks.md` | holds |
| Nothing in the personal config folder changes | the install | does not hold through a link (F2) |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Install | runs below | no: F1, F2, F3, F5 |
| 2 | Rollback | runs below | no: F1 |
| 3 | Loosened profile refused | suite, code | yes |
| 4 | #56 and #78 | runs below | no: F4 |
| 5 | Execute overlay | code | yes |
| 6 | `TestSandboxExitCodes` | code | yes |
| 7 | #47 | the standard | yes |
| D | Documents: `docs/ADOPTING.md`, `standards/hooks-and-checks.md`, `CONTRIBUTING.md`, the skill | in the diff | no: two sentences don't match the code (F2, F4), and a smaller one (F11) |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no keys |
| L2 A PR claim without a link to its source | yes | F6 |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | errors returned once, no goroutine, no new interface |
| L5 Terraform | no | none in the diff |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | other | **When a folder is a link, the "checked" backup is only a link to the original.** `cp -RPp` copies the link, and `ap_listing` follows both links to the same folder, so the comparison passes. The profile's earlier settings are then overwritten and lost. | run, three cases below | open |
| F2 | important | other | **The install can write into the personal folder, through a link in the profile.** The script, ADOPTING and the PR say it never changes. | run, two cases below | open |
| F3 | important | fail-open | **An alias with more than one command is edited wrongly, and the install still says "Installed".** The agent session then runs on the personal config: no sandbox. | run, three aliases below | open |
| F4 | important | fail-open | **Broad write roots still pass, in `install` and in `status`:** `//`, `HOME/missing/..`, and, in `status`, `/**` and `HOME/**`. The standard says that `..` and `//` don't hide a root. | run, below | open |
| F5 | important | fail-open | **With a space in the clone's path, neither hook runs, and both checks say `ok`.** The hook command is written without quotes. | run, below | open |
| F6 | important | claim-without-proof | **Claims in the PR body have no link** (lens L2). | list below | open |
| F7 | nice-to-have | other | The guard's seam rule denies harmless commands and misses other ways to set the variable. | run, below | open |
| F8 | nice-to-have | fail-open | `status` says `ok` for other loosened settings, and can end with no status line. | run, below | open |
| F9 | nice-to-have | fail-open | The process check misses two ways Claude Code can be listed. | run on a made process list, below | open |
| F10 | nice-to-have | other | An earlier profile's real skill folder stays in use. | run, below | open |
| F11 | nice-to-have | docs-code-mismatch | "`install-agent-profile.sh` has no seam", but it takes two from the environment. | run, below | open |
| F12 | nice-to-have | test-gap | No test covers F1 to F5. | read | open |

### F1. The backup of a linked folder is a link

Reproduction, on a home made by the suite's `home` function:
- **The profile is an absolute link** to a folder with `settings.json` holding `{"mine":"earlier"}`. Install: exit 0, "Backup complete and checked". The backup's `claude-agent` is a link. Its `settings.json` is already the new one. The rollback says "Rolled back", and the earlier settings are nowhere.
- **The personal folder is an absolute link** (common with dotfiles). Install: exit 0. The backup's `claude` is a link. Damage `settings.json`, then roll back with `--personal-too`: exit 0, "Rolled back", and the file is still the damaged one.
- **The personal folder is a relative link.** From another folder the install refuses, correctly but with an unclear message. Run from inside the personal folder it passes, with a dangling link as the backup. The cause is in `ap_listing`: its `set -e` has no effect under `||`, so after a failed `cd` it lists the current folder.

**Fix:** copy what the link points to (`cp -RPp "$1/." "$2"` into a new folder), or refuse a linked folder by name before anything is written. Write `cd "$1" || exit 1`. Check that the copy is a real folder and not the same one (`-ef`). If links are followed, the rollback has to put the content back behind the link.

### F2. The install writes through links into the personal folder

- **The profile's `skills` is a link to the personal `skills`.** After the install, the personal folder holds a new link `factory-new`, and a new link inside its real `factory-run` folder.
- **The profile is a link to the personal folder.** The install replaces the personal `settings.json` with the profile's: the person's `env`, permissions and `Stop` hook are gone from it, and it holds a `sandbox` block, which stops every sandboxed reviewer. The backup does hold the old file here, but the rollback restores it only with `--personal-too`.

**Fix:** before the backup, resolve the profile and its `skills`, and refuse when either is a link, or is the personal folder or inside it.

### F3. An alias with more than one command

The variable is put before the first word, so it reaches only the first command. Each of these ends with exit 0, both checks `ok` and "Installed"; a `claude` shim then shows the folder it got:

| Alias before | `CLAUDE_CONFIG_DIR` that `claude` gets |
|---|---|
| `'cd WORK && claude'` | unset |
| `'export GH_CONFIG_DIR=X; claude'` | unset |
| `'CLAUDE_CONFIG_DIR=$HOME/.claude-agent CLAUDE_CONFIG_DIR=/other claude'` | `/other` |

ADOPTING invites this: "with whatever else your agents' environment needs". The script's header says that it refuses an alias "it can't edit".

**Fix:** accept only assignments followed by `claude` and its arguments, with one `CLAUDE_CONFIG_DIR` at most, and refuse the rest. Better still, also test the result: expand the new alias with a `claude` shim and compare the folder.

### F4. Broad roots that pass

- `FACTORY_PROMPTS="//"` or `FACTORY_PROMPTS="HOME/missing/.."` in the local config: the install exits 0 with `check.sandbox=ok`, and `allowWrite` holds that root. `/` and HOME itself are refused.
- `status`, with one entry added to `allowWrite`: `ok` for `//`, `/**`, `HOME/**`, `HOME/missing/..`, and the last two written with a tilde. I didn't check how Claude Code reads a trailing `/**`; if it means the whole folder, those are as broad as the folder.

Causes: bash keeps `//` in `pwd -P`; `within` never compares with `/` itself; `physical` leaves a `..` after a folder that doesn't exist. `main` also accepts `//`, so this is not worse than `main`, but it is what item 4 promises.

**Fix:** in `physical`, squeeze slashes, drop a trailing `/**` or `/*`, and resolve `.` and `..` in the part that doesn't exist. Refuse a root that still holds a glob.

### F5. A space in the clone's path

Clone at `my clone`, with the config's `FACTORY_HOME` set to it. Install: exit 0, both checks `ok`. The hook's command is `.../my clone/hooks/claude-delete-guard`. Run as a shell command (`sh -c`), with a payload the guard must deny: "No such file or directory", exit 127. Only exit 2 blocks a call, so every delete goes ahead unchecked, and `TMPDIR` isn't moved. The unquoted form was already in `claude-hook.sh`; what is new is an installer that ends by saying the guard is fine.

**Fix:** refuse a clone path with characters outside a safe set, or quote the command and let the status checks read the quoted form. End the install by running the guard once, through a shell, on a delete it must deny.

### F6. PR body claims with no link

- "`run-attempt` launches no sandboxed reviewer while they hold a `sandbox` block";
- "Two widenings, each for a command that failed without it";
- "without it, git writes `.git/config`, which the sandbox refuses";
- "Green, on macOS and Linux" and the red output: paths, not links;
- "The final sandbox block, passed with `--settings` to a real headless child": no source named. The record is the end of `docs/work/146/green-3.log`.

**Fix:** link each one, or write `(no link: reason)`. Also correct "compares the copy" if F1 is solved by refusing links.

### F7. The guard's seam rule

- **Denied, though nothing is set:** `grep -rn 'CLAUDE_SANDBOX_PS=' scripts`; `git commit -m "fix: the guard denies CLAUDE_SANDBOX_PS=x"`; writing a file that mentions it from a heredoc.
- **Allowed, though it sets it:** `printf -v CLAUDE_SANDBOX_PS ...; export CLAUDE_SANDBOX_PS`; `read CLAUDE_SANDBOX_PS <<<x`; `: ${CLAUDE_SANDBOX_PS:=x}` after an export; the name split over two lines by a backslash. For the threat class `mistakes` these are unlikely.

**Fix:** none needed for the misses beyond a line in the known limits. For the false denials, say in the message that a mention with `=` is denied too.

### F8. `status` and other loosened settings

`check.sandbox=ok` with any one of: `permissions.additionalDirectories: ["/"]`; an allow rule `Edit(//**)` (the standard says that both widen the write scope); `allowedDomains` with `*`; `allowAllUnixSockets: true`; `disableAllHooks: true`. `check.delete_guard=ok` when the guard's file is gone, the same defect #56 names for the `TMPDIR` hook. With `allowWrite` a string, `status` prints a jq error and exits 5, though its header says "always exit 0"; `main` does the same.

**Fix:** warn on each, and end `status` with a WARN when jq fails.

### F9. The process check

With the list holding only `node BIN/claude` (an npm install started through its link), or a program named `claude.exe`, the dry run prints "none". Claude Code normally renames its process to `claude`, which is found, so this may matter only while it starts.

**Fix:** also match a command line whose first or second word ends in `/claude`, and `claude.exe`.

### F10. An earlier real skill folder

With a real folder at the profile's `skills/factory-run`, `ln -sfn` puts the link inside it. The old `SKILL.md` stays in use, and the install says "Installed".

**Fix:** move an existing entry that isn't a link into the backup folder first, and check each link with `readlink` at the end.

### F11. Seams of the install

`CLAUDE_SANDBOX_USER_TEMP=/nowhere` in the shell: the install passes, and the profile's `denyWrite` holds only `/nowhere`. `CLAUDE_SETTINGS_FILE` in the shell: the last checks read that file, not the profile, so a good install fails with "Undo it".

**Fix:** unset or refuse both at the start.

### F12. Tests

The suite has a linked `.zshrc`, but no linked personal folder, profile or `skills`; no alias with two commands; no clone path with a space; no `//` or `HOME/missing/..` as a root. **Fix:** one case each, red first.

**Safety.** F1 can lose a person's settings. F2 changes the config that must not change. F3, F4 and F5 leave a session without the sandbox or the guard while the checks say `ok`. All five come from ordinary setups or mistakes, so they are in the class `mistakes`.

**Is `main` worse?** `main` has no install for the profile, so F1, F2 and F3 are new. F4 and the unquoted command in F5 exist on `main`.

## Read scope

Only the handed set. The process list of this machine was looked at once, to see how a running session is named; no finding rests on it.

## What I ran, and what I read

- **Run**, always with a made home folder and the suite's `ps` shim: the three shell suites on macOS, bash 3.2 (agent-profile 129, claude-sandbox 175, claude-delete-guard 338, all passed); the cases above; also a home path with a space, a pipe and an unreadable file in the personal folder, a linked `settings.json`, a rollback whose copy fails and is run again, a dangling profile link; the public-artifact check on the PR body (clean, with a stand-in deny list); the ADR amendment check (no ADR changed).
- **Read only:** the Go changes and their tests (no Go on this machine, and I didn't start a container); the red and green logs; the headless child's results. No real Claude Code session was started.

## Raise the bar (not blocking)

- A `--check` mode for the install that a person can run any time, with the end-to-end checks of F3 and F5.
- The rollback could compare what it restored with the backup, as the install does.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings
- [ ] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 1 of planned PR 2 of #146. |
