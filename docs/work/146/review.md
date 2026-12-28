---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#146
created: 2026-12-27
attempt: 2
verdict: fail
safety: [F1, F2, F3, F4, F5, N1]
findings:
  - {id: F1, severity: important, kind: other, status: fixed}
  - {id: F2, severity: important, kind: other, status: fixed}
  - {id: F3, severity: important, kind: fail-open, status: fixed}
  - {id: F4, severity: important, kind: fail-open, status: fixed}
  - {id: F5, severity: important, kind: fail-open, status: fixed}
  - {id: F6, severity: important, kind: claim-without-proof, status: fixed}
  - {id: F7, severity: nice-to-have, kind: other, status: fixed}
  - {id: F8, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: F9, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: F10, severity: nice-to-have, kind: other, status: fixed}
  - {id: F11, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F12, severity: nice-to-have, kind: test-gap, status: fixed}
  - {id: N1, severity: important, kind: fail-open, status: open}
  - {id: N2, severity: important, kind: other, status: open}
  - {id: N3, severity: nice-to-have, kind: other, status: open}
  - {id: N4, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N5, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N6, severity: nice-to-have, kind: other, status: open}
---

# Work item 146, planned PR 2: review against the ticket

**Spec source:** `docs/work/146/spec-pr2.md`, as `spec.md` in the handed set. **Diff:** the pull request for planned PR 2 of #146, head `756889dfee815db13c1bd3a8f1f6ba0864deb356`.
**Reviewer:** fresh-context Claude agent, 2026-12-27, given the spec, the PR body, the diff, the diff since review 1, review 1 and the head's tree. **Attempt:** 2

**In short:** all twelve findings of review 1 are fixed, and I found no way to lose data in the install or the rollback. Two new important findings are open. The install can still say "Installed" while `claude-agent` runs without the profile, because of another line in `.zshrc` (N1, safety). And the new folder comparison never ends on a relative root, so the install, `status` and `resume.sh` hang where `main` prints a warning (N2). Both fixes are small.

In this file, HOME is the home folder, "the personal folder" is its `.claude`, and "the profile" is its `.claude-agent`.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | A short spec for one planned PR: solution, measurements and "Done when" are there; no separate test plan |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | The one open choice (an OS sandbox for the execute child) is named as still a decision |
| Definition of done: each item tagged and naming an artifact; Documents row present | Seven items; no tags and no Documents row |

**Grade:** usable. It doesn't say what "points `claude-agent` at it" means when `.zshrc` changes `claude` itself (N1).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Install, rollback | `scripts/install-agent-profile.sh`, `scripts/rollback-agent-profile.sh`, `scripts/lib/agent-profile.sh`, `profile/settings.json`, `Makefile` | yes |
| Sandbox, hooks | `scripts/claude-sandbox.sh`, `scripts/claude-hook.sh`, `scripts/resume.sh`, `hooks/lib/delete-guard-analysis.sh` | yes |
| Go | `internal/preflight`, `internal/run`, `internal/runattempt` (test only), pin 0.40.0 | yes |
| Documents | `docs/ADOPTING.md`, `standards/hooks-and-checks.md`, `CONTRIBUTING.md`, `skills/factory-run/SKILL.md` | yes |
| Tests, evidence | the suites in `scripts/tests/`, `docs/work/146/` | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `3b0c291` (attempt 1) | `docs/work/146/red-3.log` | yes, per review 1 |
| `8842472` (attempt 2) | `docs/work/146/red-4.log`: 50 and 17 cases for review 1's findings fail on the code of `b89232d` | by the log; the handed set has no git history, so I couldn't check the order |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. Refuses while any Claude Code process runs, and names each | `ap_procs`, `ap_none_running` | holds (run); small gaps in N4 |
| 1. Backs up, checks the copy, prints its path, before any change | `copy_dir`, `ap_listing`, `ap_no_links` | holds (run) |
| 1. Writes the profile and points `claude-agent` at it | the changes section, `ap_new_alias` | writes it: holds (run). Points at it: not when `.zshrc` changes `claude`, or defines the alias again in another form (N1) |
| 1. `--dry-run` prints every change and makes none | the plan section | holds (run), the scratch root included; it hangs in N2's case |
| 2. The rollback undoes it and deletes nothing | `put_back`, `ap_set_alias` | holds (run) |
| 3. Loosened profile refused by the install and by preflight, by name | `why` in the install, `checkProfile` | install run by the suite; Go read only |
| 4. `status` sees a dead `TMPDIR` hook and a broad write root; roots compared as folders | `broad`, `within`, `physical` | holds (run), except N2 and one spelling in N5 |
| 4. The guard refuses a command that sets a test seam | `seam` | holds (run); its limits are written down |
| 5. The execute overlay denies work root, prompts and reports | `executeOverlay`, `DenyRoots` | holds (read) |
| 6. `TestSandboxExitCodes` with `TMPDIR` in the resolved temp folder | `plain` in the test | holds (read) |
| 7. #47's table | `standards/hooks-and-checks.md` | holds |
| Nothing in the personal config folder changes | the install | holds (run), also when the profile's `settings.json` is a link into it |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Install | runs below | no: N1, N2 |
| 2 | Rollback | runs below | yes |
| 3 | Loosened profile refused | suite, code | yes |
| 4 | #56 and #78 | runs below | no: N2 |
| 5 | Execute overlay | code | yes |
| 6 | `TestSandboxExitCodes` | code | yes |
| 7 | #47 | the standard | yes |
| D | Documents: `docs/ADOPTING.md`, `standards/hooks-and-checks.md`, `CONTRIBUTING.md`, the skill | in the diff | yes, apart from the promises N1 breaks |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no keys |
| L2 A PR claim without a link to its source | no | F6's five claims are linked now; I didn't open the links (no network) |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | the Go code hasn't changed since review 1 |
| L5 Terraform | no | none in the diff |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | other | The backup of a linked folder is a link | run: each linked folder is refused by name, nothing changed, also from inside a relative link | fixed |
| F2 | important | other | The install writes through links into the personal folder | run: a linked profile and a linked `skills` are refused, nothing changed | fixed |
| F3 | important | fail-open | An alias with more than one command | run: the three aliases of review 1 and seven more shapes are refused; each accepted form, run in zsh with a `claude` shim, gets the profile. N1 is a different cause | fixed |
| F4 | important | fail-open | Broad write roots pass | run: `//`, `///`, `HOME/missing/..`, `HOME/./`, another letter case, a parent and `/` are refused; `status` warns on every form review 1 listed | fixed |
| F5 | important | fail-open | A space in the clone's path | run: refused, nothing changed; the guard's own install refuses it too, and the guard is run once before any change | fixed |
| F6 | important | claim-without-proof | PR body claims with no link | read: each has its link | fixed |
| F7 | nice-to-have | other | The guard's seam rule | run: the message says to leave out the `=`; the misses are listed in the code | fixed |
| F8 | nice-to-have | fail-open | `status` and other loosened settings | run: each one listed warns, and a wrong shape gives a WARN line | fixed |
| F9 | nice-to-have | fail-open | Two ways a process is listed | run: `node BIN/claude` and a program named `claude.exe` are found | fixed |
| F10 | nice-to-have | other | An earlier real skill folder stays in use | run: refused by name | fixed |
| F11 | nice-to-have | docs-code-mismatch | Seams from the environment | run: both set to a wrong path, the install is right; the sentence is corrected | fixed |
| F12 | nice-to-have | test-gap | No test for F1 to F5 | suite: a case for each | fixed |
| N1 | important | fail-open | **Another line in `.zshrc` can keep `claude-agent` off the profile, and the install still says "Installed".** The session then has no sandbox. | run, six lines below | open |
| N2 | important | other | **On a relative root, the folder comparison never ends.** The install, its dry run, `status` and `resume.sh` hang with no message; `main` prints a warning. | run on both versions, below | open |
| N3 | nice-to-have | other | A `.zshrc` that can't be edited is found only after the profile is written, and the dry run doesn't say so. | run, below | open |
| N4 | nice-to-have | fail-open | The process check misses `node` with an option before the script, and a script named `claude.exe`. | run on a made process list, below | open |
| N5 | nice-to-have | fail-open | Two cases where a check still says `ok`: a root spelled `HOME/**/`, and a `TMPDIR` hook under a path with a space. | run, below | open |
| N6 | nice-to-have | other | Two unclear messages. | run, below | open |

### N1. `claude-agent` doesn't reach the profile

Reproduction: a home made by the suite's `home` function, one line added to the end of its `.zshrc`, then the install. Each time: exit 0, both checks `ok`, "Installed". Then zsh reads that `.zshrc` and runs `claude-agent` with a `claude` shim that prints the folder it got:

| Line added | `CLAUDE_CONFIG_DIR` that `claude` gets |
|---|---|
| `alias claude='cd / && claude'` | unset |
| `alias claude='CLAUDE_CONFIG_DIR=/other claude'` | `/other` |
| `claude() { CLAUDE_CONFIG_DIR=/other command claude "$@"; }` | `/other` |
| `alias ll='ls' claude-agent='claude'` | unset |
| `alias -- claude-agent='claude'` | unset |
| `builtin alias claude-agent='claude'` | unset |

There are two causes. The shell expands `claude` again after the settings in front of it, so an alias or function named `claude` applies to `claude-agent` too. And `ap_alias` counts only lines that start with `alias claude-agent=`, so a second definition in another form isn't seen, though the header says that two are refused.

It is the same outcome as F3, by another line: review 1 rated a `cd` in the `claude-agent` alias as important, and a `cd` in a `claude` alias is as ordinary. What limits it: `preflight` prints "(personal)", and `resume.sh` checks the folder in use, so a factory run would show it. A plain session wouldn't. It isn't worse than `main`, which has no profile.

**Fix:** refuse, by name, any other uncommented line of `.zshrc` that holds `claude-agent=`, and an alias or function named `claude` that isn't one command with no `CLAUDE_CONFIG_DIR`. A plain `alias claude='claude --some-flag'` keeps the variable and should pass. Files that `.zshrc` reads stay out of reach, so say so in the header.

### N2. The folder comparison never ends on a relative root

In `within`, the loop does `p="${p%/*}"` until `p` is empty. A relative path whose first part has no slash stays as it is, forever, unless the folder exists from where the script runs (then it is made absolute first).

Reproduction, with a good profile installed and then one line of the local config changed:

| `FACTORY_PROMPTS` | `main`'s `status` | this head |
|---|---|---|
| `notes/prompts` in the home folder, written with a tilde and in quotes, so the tilde stays as text (the config reader accepts it) | `WARN allowWrite lacks ...` | no output, one core busy; stopped after 8 s |
| `"prompts"` | not run | the same |

With the tilde value, `install-agent-profile.sh --dry-run` also hung (stopped after 15 s), and so did `resume.sh` at its last status line (stopped after 25 s; the control config finished). `XDG_CACHE_HOME=rel` in the shell does it too. "`main`" here is this head with the changes to `claude-sandbox.sh` and `claude-hook.sh` taken out.

Nothing is written, so it is not a safety finding. It is a step back from `main`: `status` promises one line and "always exit 0", and a person gets no hint of what is wrong.

**Fix:** in `wanted`, refuse a root that isn't an absolute path, by name, before it is compared. Also make the loop stop when `p` has no slash.

### N3. A `.zshrc` that can't be edited

- **A byte that isn't UTF-8** (`# caf\xe9`, a comment in Latin-1). macOS's `awk` stops on it. The dry run exits 0. The real run writes the profile, then fails at the alias and says how to undo it; the rollback works.
- **The same byte added after a good install.** The rollback stops at the alias, before it puts the profile back.
- **`.zshrc` is a link into a folder that can't be written** (some dotfiles managers). The same as the first.

Nothing is lost in any of them. **Fix:** run that `awk` and `grep` with `LC_ALL=C`, and build the new file in the plan step, so the dry run and the real run refuse before the backup.

### N4. Processes still missed

With only one of these in the list, the dry run prints "none": `node --max-old-space-size=8192 BIN/claude`; `node BIN/claude.exe`; `npm exec @anthropic-ai/claude-code`. As in F9, Claude Code normally renames its process to `claude`, which is found, so this may matter only while it starts.

**Fix:** skip words that start with `-` after `node` or `bun`, and accept `claude.exe` there.

### N5. Checks that still say `ok`

- `HOME/**/`, also with a tilde: `status` says `ok`, and as `FACTORY_PROMPTS` the dry run accepts it. `HOME/**` is caught. `broad` drops a glob only when nothing follows it. I didn't check how Claude Code reads this form. **Fix:** drop trailing slashes in that loop too.
- `claude-sandbox.sh render` from a clone at `my clone`, written to a config folder: `status` says `ok`, though the shell can't run that `TMPDIR` hook. Only a run by hand gets there, since both installs refuse such a clone, and the temp folder stays denied. **Fix:** the same path test `claude-hook.sh` has.

### N6. Messages

- With a space in HOME, the line "Undo it with: ..." isn't quoted, so the command as printed ends in the usage text. The earlier "To undo:" line is right. **Fix:** `%q` there too.
- `'GH_CONFIG_DIR="$HOME/x" claude'` and an alias that already sets `CLAUDE_CONFIG_DIR` to the profile, written with a tilde, are refused, with nothing changed. The message doesn't say that quotes inside the value are the reason, or that the profile's own folder must be written `$HOME/.claude-agent` and come first. **Fix:** say both.

**Safety.** N1 leaves an agent session without the sandbox while the install says that it is in place, from an ordinary line in `.zshrc`, so it is in the class `mistakes`, as F3 was. F1 to F5 were in it too, and are fixed. N2 to N6 are not safety findings.

**Is `main` worse?** N2 is the one case where this head does worse than `main` on something `main` has: a warning becomes a hang. It lets nothing through.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| This machine's process list | to see how a running session is named, and to stop my own test processes | no |

## What I ran, and what I read

- **Run**, always with a made home folder and a `ps` shim, on macOS with bash 3.2: the suites agent-profile (194 passed) and claude-sandbox (193 passed), one at a time; every case above; also homes with a space, an apostrophe and an accent in the path, a read-only folder in the personal folder, a `.zshrc` with no last newline and one with a NUL byte (refused), `ZDOTDIR`, and rollbacks with and without `--personal-too`; the public-artifact check on the PR body (clean, with a stand-in deny list).
- **`resume.sh` was run in a copy** with a stand-in `preflight.sh` and stand-ins for `gh` and `docker`. It made one read-only `git ls-remote` for the fixture's repo name.
- **Read only:** the Go changes and their tests (no Go on this machine, and I started no container); the logs; the headless child's results. The suite claude-delete-guard wasn't run whole. The schema check of this file wasn't run, since it needs a container. No real Claude Code session was started.

## Raise the bar (not blocking)

- A `--check` mode for the install that a person can run any time.
- The rollback could compare what it restored with the backup, as the install does.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings
- [ ] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 2 of planned PR 2 of #146. |
