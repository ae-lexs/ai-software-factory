# Standard: hooks and checks are never disabled

**Rule.** No agent disables a git hook or a factory check, in any copy of a repo: the working clone, a worktree, or a throwaway repo made only to test something. That covers `git config core.hooksPath /dev/null` (or any path other than `.githooks`), `git commit --no-verify`, skip variables, and replacing a check script with a stub. Disabling a check in a copy teaches the agent's run that the check is optional, and a copy can be pushed by mistake.

**To test a hook or a check, use a fixture.** Build the case the check should catch, run the real check on it, and assert the result. `scripts/tests/` does this for the ADR amendment check and the session check: each case is a throwaway repo or file with the hooks left on. A test may stand in for the *tool* a check calls (the gitleaks scan tests put a stub `docker` on `PATH` to replay a log line), because the check itself still runs unchanged. Replacing the check, or the hook that calls it, is what the rule forbids.

**When a hook blocks a legitimate test,** stop and report it with `needs-human-approval`. Alexis decides whether the hook or the test changes.

**Where it came from.** A correction (pilot phase 9, 2026-11-29): an agent set `core.hooksPath=/dev/null` in a throwaway worktree to test the gitleaks fix. The permission classifier denied it, and the rerun kept the hooks on.

**Why it's a rule, not a check.** Disabling happens in the agent's own local git config, often in a throwaway copy that no factory check runs on, so a check can't see it. The rule sits in the execute contract ([`stages/execute.md`](../stages/execute.md), limit 5) and the review rubric.

**The server-side backstop.** The local hook is a convenience. CI's gitleaks job ([`.github/workflows/gitleaks.yaml`](../.github/workflows/gitleaks.yaml)) runs `scripts/gitleaks-scan.sh history`, the same script as `make scan`, on every pull request and every push to `main`. It scans the full history, merge commits included (`-m`), and fails closed: on a gitleaks error, on fewer commits scanned than history holds, and on a shallow clone (where git and gitleaks agree on a truncated history, so the count can't show the gap). Tests: `scripts/tests/gitleaks-scan.test.sh`. Whatever a disabled local hook let through is caught there before or right after it reaches `main`. In a repo where `main` takes direct pushes, the scan runs after the push, so a leak found there means rotating the secret, not just fixing the commit. This repo now takes changes through pull requests (#105), so the scan runs before the merge, except on an admin push, which bypasses branch protection.

**Stale hooks.** The hook runs from the checked-out tree, so a branch cut from an old `main` runs that `main`'s hook. `scripts/hook-check.sh` warns when `main` changed `.githooks/` or `scripts/gitleaks-scan.sh` after the branch forked, or when the hooks are not enabled. The pre-commit hook calls it first and `make hooks` runs it; it warns and never blocks (`--strict` exits 1, for tests). Branches older than the check itself can't warn; CI is their backstop. Tests: `scripts/tests/hook-check.test.sh`.

## CI, lint and the pre-push hook

**CI** ([`.github/workflows/ci.yaml`](../.github/workflows/ci.yaml), #57) runs on every PR and every push to `main`, next to the gitleaks job. Its jobs are required checks on `main`:
- `test-linux` (`ubuntu-24.04`): `make test`, every suite.
- `test-macos` (`macos-15`, bash 3.2 and the BSD tools): `make test`. GitHub's macOS runners have no Docker, so a suite marked `# needs: docker` is skipped there with a `SKIP` line. The job fails unless the skipped set is exactly `FACTORY_EXPECT_SKIPS` in the workflow, and a test keeps the markers and that list in step. Without `FACTORY_EXPECT_SKIPS`, a skip fails `make test`, so a machine without Docker never passes on less (`scripts/run-tests.sh`).
- `lint` (`ubuntu-24.04`): `make lint`.

**Lint.** `make lint` runs ShellCheck from the pinned image `koalaman/shellcheck:v0.11.0` over every tracked file with a sh or bash shebang, and compares its findings, counted per (file, code), with the committed `.shellcheck-baseline` (`scripts/shellcheck-baseline.sh`). A count above the baseline, or a new (file, code), fails and names each finding with its line; a lower count passes and says the baseline can shrink. ShellCheck has no baseline of its own. `make lint-baseline` rewrites the file. Its diff is reviewed like code, and it should only shrink: a new finding is fixed, or disabled inline with the reason, never added to the baseline. ShellCheck that can't check (its exit 2-4, or a report that isn't JSON), no shell files found while the baseline lists some, and a baseline that lists a (file, code) twice fail the lint (exit 2). Tests stub ShellCheck through `FACTORY_SHELLCHECK`; a generic `SHELLCHECK` in the operator's shell is ignored. Tests: `scripts/tests/shellcheck-baseline.test.sh`.

**Pre-push.** `.githooks/pre-push` reads the refs git passes it and decides per ref (#72; Alexis, 2026-12-05).
- **A push to `main`** goes through only when the shared check `scripts/lib/gate-log.sh` (the same one `manifest.sh advance` uses) accepts a `scripts/gate-check.sh` PASS log for the exact SHA being pushed. The hook looks in `factory/gate/` under `git rev-parse --git-common-dir`, so every worktree of a clone resolves the same folder; `gate-check.sh` writes a copy of each log there. The check requires the log's first line to name that SHA, its last line to be `gate-check: PASS <sha>`, and its `targets:` line to be the repo's `gate` list in `factory.yaml` at that commit. With an accepted log, `make ci-local` doesn't run: the log is a stronger check on the commit itself. Why: admin enforcement is off, so an admin push to `main` skips the branch rule, and its required checks run only after the push (#69 cause 6). Since #105 a write collaborator can't push to `main` at all (the rule requires a pull request), so the hook matters for the admin push. There is no bypass.
- **Any other ref** runs `make ci-local` (`make test` and `make lint`, the CI jobs' targets) in the checkout being pushed, a worktree included, and stops the push on a failure. It takes about 80 s. It checks the working tree as it is, not the pushed commit: uncommitted changes count. Removing a remote branch needs nothing.
- It first unsets the variables git exports to a hook (`GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE`, …): the suites run git on fixture repos, and from a worktree an inherited `GIT_DIR` would point those commands at the repo being pushed. Secret scanning stays in pre-commit. `make hooks` enables both. Tests: `scripts/tests/pre-push.test.sh`, `scripts/tests/run-tests.test.sh`, `scripts/tests/gate-check.test.sh`.

**What client hooks can't stop.** A person can still bypass a client hook (`--no-verify`, another `core.hooksPath`, a push from a clone without `make hooks`). Server-side, `main` requires a pull request and the four CI checks since #105 (Alexis, 2026-12-05); admin enforcement stays off by design, so for an admin push CI on `main` runs after the push and is the backstop. Agents are held to the rule above by the Claude Code guard, which denies `git push --no-verify` and `git commit --no-verify` (below).

## Claude Code hooks: the deletion guard

A Claude Code hook is a check too, and the same rule holds: never disabled, tested against fixtures.

**`--no-verify` is denied** (#72 D6; Alexis, 2026-12-05). The same hook, `hooks/claude-delete-guard`, denies an agent's `git push --no-verify` and `git commit --no-verify`, the long option's unique prefixes (`--no-veri`), and commit's `-n` alone or in a bundle (`-anm`). It finds git as the command word or after a wrapper (`env`, `nice`, `timeout`, …), skips git's global options, and never reads the value of commit's `-m`/`-F`/`-c`/`-C`/`-t` as a flag, so `git commit -m 'about -n'` and `git push -n` (a dry run) are allowed. Same threat model as the deletes: it catches mistakes. Tests: `scripts/tests/claude-delete-guard.test.sh` (the `72` cases).

**What it promises** (Alexis, 2026-11-29). The guard **catches mistakes**: an agent deleting outside its folders by an honest error (a variable pointing at the wrong folder, a `cd` that failed, a subshell, a wrapper, a `case` arm). It reads the command as text, before the shell expands it, so it does **not** stop deliberate obfuscation. Known limits: a delete word built by expansion (`r$'\x6d'`, `r{m,}`, `$a$b`, a line continuation, `RM` on a case-insensitive file system); arithmetic that puts its parser out of step with the shell; a zsh glob qualifier that runs code. Enforcement against those is the sandbox's job (next section, #51).

**The guard** (`hooks/claude-delete-guard`, #46). A PreToolUse hook on `Bash`, installed in the user's Claude Code settings with `make install-claude-hook` (`scripts/claude-hook.sh`), so it covers every project and every subagent. `resume.sh` warns (`check.delete_guard=WARN`) while it's missing.

- **What it blocks.** A delete (`rm`, `rmdir`, `unlink`, `shred`, `truncate`, `find -delete`/`-exec rm`, `git clean`, `git worktree remove`, also inside `bash -c` and `eval`) is denied unless every target resolves strictly inside an allowed root.
- **The trigger: what makes a command strict** (#52). The guard looks, per simple command, for a delete in its text with quotes and backslashes stripped (so `r''m` is `rm`): `rm`, `rmdir`, `unlink`, `shred`, `truncate`; `xargs` followed by a delete or a shell; and, as before #52, `find` anywhere in the call with `-delete`/`-exec`/`-ok` anywhere, and `git` anywhere with `clean` or `worktree remove` anywhere. (Judging those within one command was tried in #52 and dropped: a variable or a `$( )` between the words split the command, F12 and F15.) **Quoted text counts too.** Treating the quoted data of commands that never run their arguments as data (a heredoc written to a file, a commit message, an `echo` of a note) needs a real parser: three reviews of a text-level rule each found a way such data could still run (#52). It is #61.
- **Fail closed: a strict command must be plain.** In a strict command the guard denies the constructs it knows it can't check: no command substitution, no variable or ANSI-C word as a command, no brace expansion in a target, no shell running code it can't see (`-c`, a pipe or a redirect into a shell), no `eval`, `source` or `trap`, no wrapper (`sudo`, `env`, `nice`, `timeout`, `xargs`, …) and no unknown command (`noglob`, `busybox`, a function name, …) in front of a delete word, a shell, `find` or `git clean`; `ssh`, `su`, `runuser`, `chroot` and `watch` given a quoted string holding a delete (other wrappers' quoted arguments belong to the command they wrap). A package manager's own remove subcommand (`npm rm`, `npm uninstall`, `pnpm rm`, `yarn remove`, `uv remove`) and `pytest` arguments are data. These are denied with "run the delete as a plain command with literal paths". Paths are resolved physically, one component at a time, so a symlink is followed before a later `..`. A target that is, or holds, a configured root is denied, and so is a glob that could match one.
- **The working folder.** It is followed through literal `cd`/`pushd`. It becomes unknown after a `cd` that fails, a `cd` in a pipe or background job, or a `cd` in a loop. A subshell's `cd` doesn't leak out of it. A `cd` after `||` makes the folder unknown at once. A `cd` after `&&` from a command that isn't itself a `cd` may not run, so it holds only along its `&&` chain: `[ -d x ] && cd x && rm -rf y` is judged in `x`, and a delete after the next `;` or newline sees an unknown folder. After an `if`, `case` or loop that holds a `cd`, the folder is unknown (#52).
- **Heredocs.** A heredoc printed by `cat` inside `$( )` is data when its delimiter is quoted (`$(cat <<'EOF' … EOF)`, the usual commit-message form; also `$( cat` and `<<-'EOF'` with a tab-indented terminator), but only when nothing but blanks follows the delimiter on its line. Used as a delete target or a command word, it is denied: the guard can't see what it names. Given to a command that runs strings (a shell, `eval`, `ssh`, a wrapper, `docker`), it makes the call strict; to anything else (`gh --body`, `python3 -c`, an assignment) it is data. A `<<\EOF` heredoc is parsed correctly (its body is skipped and a delete after its terminator is checked), but only a `'` or `"` delimiter makes the `$(cat <<…)` placeholder. With an unquoted delimiter it is still checked.
- **Docker** (#52; with #51's sandbox this is the only protection there). For `run` and `exec` (`docker`, `docker container`, `docker compose`), a delete, or a shell whose script can't be read, in the container command is denied when a mount source is outside the allowed roots or can't be resolved. Sources come from every `-v`/`--volume`/`--mount` among the arguments (a short-option cluster such as `-itv` included); for `docker compose run` from the service's binds in `docker compose config`, which the guard runs only then. A named volume isn't a host path. `$PWD`, a variable or `--volumes-from` can't be resolved. `exec` is always denied with a delete, since a running container's mounts aren't on the command line. `docker rm` and the other object removals are allowed. Podman and `docker-compose` (with a hyphen) are unknown commands, as before #52: a delete or a shell after them, in a command that holds a delete, is denied. RMP's `toolbox` service mounts gcloud and kube config folders from the home folder, so a delete run in the toolbox is denied; toolbox commands without a delete pass.
- **Unresolvable targets.** A target the guard can't resolve (a variable, `$(…)`, `~user`, a relative path after a `cd` to a variable) is denied, with "use a literal path".
- **Allowed roots, from the local config.**
  - the work roots and clones, prompts and reports;
  - `FACTORY_DELETE_ROOTS`;
  - the session's own scratch under `FACTORY_SCRATCH_ROOT`;
  - `FACTORY_PROJECTS_ROOT`. Inside the notes repo, only its work roots, prompts and reports count. A configured root itself is never a target. A projects root that is home or above it, `/`, the system temp folder or above it, or anything under `/var/folders` is refused, so the rest of home and the temp folders stay denied. With no config, every delete is denied.
- **Not covered here.** Overwrites (redirection over a file, `mv`, the Write tool) are #47. Commands inside a script the agent runs are not seen: the guard reads the command Claude types.

**Where it came from.** A correction (2026-11-29, #26's review): a review subagent ran `rm -f "$D"/tmp.*(N)` with `$D` set to the system temp folder and deleted files other processes may have been using. Claude Code's built-in delete check let it through. A memory note was not enough under the corrections rule; this is the check, and that command is its first failing case.

## Claude Code's sandbox: the OS-level write scope

**What it promises** (Alexis, 2026-11-29, #51). **A guarantee, within a stated scope.** A shell command that runs inside Claude Code's sandbox can't write or delete outside the allowed roots, however it is spelled (a delete word built by expansion, a parser trick, a zsh glob qualifier: #46's known limits). The operating system enforces it on the command and its children (Seatbelt on macOS, bubblewrap on Linux), in every permission mode and in subagents. **Outside the scope**, and so still only caught by the text-level guard above: commands excluded from the sandbox (`docker *`, which can't run sandboxed; a `docker run -v` mount reaches the host), the built-in file tools (Write, Edit: they run outside the sandbox and get only the deny rules below), hooks and MCP servers.

**The install** (`scripts/claude-sandbox.sh`, `make install-claude-sandbox`), in the user's Claude Code settings, merged into what is there:
- `sandbox.enabled` and `failIfUnavailable`: `true`; `allowUnsandboxedCommands`: `false`, so Claude can't retry a failed command outside the sandbox. Without that, there is no guarantee.
- `sandbox.filesystem.allowWrite`: the work roots and clones, prompts, reports, the scratch root and `FACTORY_DELETE_ROOTS`, from the local config. The session's working directory is writable too (the harness grants it).
- `sandbox.filesystem.denyWrite`: the per-user temp folder (`getconf DARWIN_USER_TEMP_DIR` on macOS), the folder of #46's incident, which the sandbox would otherwise leave writable.
- **`TMPDIR` in the session's scratch.** A `SessionStart` hook (`hooks/claude-session-tmpdir`) writes `export TMPDIR=<scratch>/scratchpad/tmp` to `CLAUDE_ENV_FILE`, so tools that write temp files keep working. With no config it writes nothing and the deny still holds.
- `sandbox.excludedCommands`: `docker *`. `sandbox.network.allowedDomains`: GitHub and the Docker registries; add a host when a measured run needs one.
- `permissions.deny`: two `Edit` deny rules on the system temp folders (`var/folders/**` and `private/var/folders/**`, each written from the filesystem root with Claude Code's `//` absolute-path prefix). A deny rule can't carry exceptions, so the file tools can't be confined to the roots this way.

**The install applies at once to every running session** (#69 cause 2): a session started before the `TMPDIR` hook still has the per-user temp folder, which the sandbox denies, so its temp-folder calls fail. On 2026-11-30 this deleted two working folders. So install also refuses (#70; Alexis, 2026-12-05), writing nothing:
- **while another Claude Code session runs.** Any process whose `comm` is `claude` counts, other than the session running the install (the nearest `claude` above it in the parent chain; `pgrep` can't be used, because it hides its own ancestors). If `ps` fails, its listing can't be parsed, or the walk up from the install doesn't reach a `claude` or a root process (a pid missing from the listing), install refuses. The message lists each session, with its cwd and start time when Claude Code's per-session file has them. That file only labels the message; it is never the signal. There is no override.
- **inside a session whose `TMPDIR` is not under the scratch root.** A plain terminal is exempt. So the first install runs from a plain terminal with every Claude Code session closed.

Install refuses a root the temp deny would cover (compared in one spelling, since macOS's `/var` is `/private/var`; anything under `/var/folders`, which the Edit deny covers too) and a root that holds the temp folder. `resume.sh` warns (`check.sandbox=WARN`) while the sandbox is off, filesystem isolation is disabled, a command other than `docker *` is excluded, the retry is back on, a root, the temp deny or an Edit deny is missing, or the `TMPDIR` hook is gone. Git over SSH can fail inside the macOS sandbox, so the factory's remotes use HTTPS.

## Shared scripts

**One source, this repo** (Alexis, 2026-11-29; factory#19). A repo that runs the factory's hooks and checks keeps **copies** of these files, never edited versions:

| File | Used by |
|---|---|
| `.githooks/pre-commit` | the local hook |
| `scripts/gitleaks-scan.sh`, `scripts/hook-check.sh` | the hook, `make` targets, CI |
| `scripts/adr-amendment-check.sh`, `scripts/adr_amendment_check.py` | CI on every pull request |
| `scripts/tests/gitleaks-scan.test.sh`, `scripts/tests/hook-check.test.sh` | the repo's script tests |
| `scripts/shared-drift-check.sh` | CI: the check below |
| `scripts/lib/tmp.sh` | the shared scripts and suites above that source it (factory#68, factory#108) |
| `scripts/mktemp-check.sh` | the repo's temp-path lint rule, after ShellCheck (factory#68, factory#118) |

**The header.** Each copy carries one line naming its source: `# shared-from: ae-lexs/ai-software-factory@<40-hex commit> <path>`, on line 2 after a shebang, otherwise on line 1. With that line removed, the copy is byte-identical to the source at that commit. Sources are written to read correctly in any repo: absolute URLs, no repo-relative paths or targets. An issue reference names its repo (`factory#68`, never `#68`). `scripts/tests/shared-sources.test.sh` checks, for every file in the table above: (a) it exists and can be read, and (b) it carries no bare issue reference (factory#108). It reads the table as every line of this section starting with `|`; a row whose File cell is not backticked repo-relative paths (comma-separated) or whose Used by cell is empty **fails, naming the line**. It checks nothing else.

**The check.** `scripts/shared-drift-check.sh` compares every file that carries a header with its source at the pinned commit (fetched from `raw.githubusercontent.com`), and fails on any difference. It fails closed on a header that is malformed, misplaced (above a shebang, or on line 2 without one) or names any repo but this one; on a source it can't fetch; and on a run that finds no header at all. A header quoted further down a document is not a copy. Run it in the consuming repo's CI on every pull request and push to `main`. Tests: `scripts/tests/shared-drift-check.test.sh`.

**To change a shared file,** change it here first, then copy it into the consuming repo with a new header pinning the new commit. Editing a copy in place is what the check catches.

## Gate evidence is bound to a commit

In a direct-push repo, or one that lists `gate` targets in `factory.yaml`, execute's evidence is `scripts/gate-check.sh <sha>`'s log (#71, #69 cause 5). The factory is a pull-request repo since #105 (`factory.yaml` says so since #123); it lists `gate` targets, so `gate-check.sh` stays its local check and execute's evidence. The checks run in a clean detached worktree of that SHA, so an untracked file or an edit in the working folder can't make a red commit look green. `manifest.sh advance` accepts only that log's PASS line, through `scripts/lib/gate-log.sh`, which the pre-push hook also uses before a push to `main` (#72).

## Temp paths: clean up only what the helper created

A cleanup trap removes only a path that `scripts/lib/tmp.sh` created and checked (#68). On 2026-11-30, a failed `mktemp` nested in `cd`'s arguments was thrown away. `cd ""` succeeded, the path became the current folder, and the trap deleted the factory clone and a worktree. No shell option catches a failure inside an argument: not `set -e`, not `pipefail`, not `inherit_errexit`.

- **Every temp path comes from the helper.**
  - `tmp_dir VAR [PARENT]` gives a new empty folder under the temp root (`${TMPDIR:-/tmp}` or `/tmp`).
  - `tmp_file VAR [PARENT]` gives a new empty file, in the temp root or in an existing folder the caller names. `manifest.sh` writes beside the manifest, so its `mv` is a rename.
  - **New by construction.** The system temp command only proposes a name. The helper creates the path itself, with `mkdir` or under `set -C`, so a path that already exists is refused. `set -C` refuses only an existing regular file, so the file mode first refuses any existing name (a symlink, FIFO or device). After creating the file, it accepts it only if it is a regular, non-symlink, empty file (#68 I1). A regular file it just created is removed on failure; anything else was not created by it and is left alone.
  - **Threat model: our own bugs, not an attacker** (Alexis, 2026-11-29). The checks catch a wrong path from a failed or misused call, as on 2026-11-30. They are not hardened against a local attacker racing the temp folder: the existence check and the creation are separate steps.
  - It sets `VAR` and reads it back, and its own names start with `__tmp_`.
  - On any failure it removes what it created, prints `tmp: FAILED CLOSED.` and runs `exit 2`.
- **Source it from the file's own location and stop if sourcing fails:** `. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2`, or `../lib/tmp.sh` from `scripts/tests/`. Each call stands alone on its own line as a plain command, and the trap goes on the next line.
- **The guarantee is `scripts/tests/tmp.test.sh`.** It runs every file that sources the helper with a temp command that always fails, from a sentinel folder. Each must exit non-zero and leave the sentinel as it was, and the suite checks that it ran exactly one target per such file.
- **`scripts/mktemp-check.sh` is a heuristic, kept coarse on purpose** (Alexis, 2026-11-29). In `make lint`, so in CI, it fails on:
  - the temp command's name anywhere outside the helper: code, strings, comments, defaults (reword a comment instead);
  - any line naming the helper that isn't one plain call alone on that line.

  It doesn't parse shell, so a construct it misses is caught by the test, not by it. Known limits (#68 I2, Alexis, 2026-11-29): it doesn't follow a multi-line `$( … )` or `( … )`, or a call after a line ending in `|`, `&&` or `||`. A call alone on its line in either place passes the check. `tmp.test.sh` is the guarantee.

## Known failure classes

Every execute run reads this section **before it writes code** (`stages/execute.md` limit 8; the compiled prompt's standing rules). Each class is a defect the factory has already shipped to a review, or that Alexis named. A diff that repeats one is an important review finding. Write the code the way the row says, and add the test the row names (Alexis, 2026-12-05, #96).

| # | Class | Write it so | Test it with | Case |
|---|---|---|---|---|
| K1 | **Fail closed on missing, unreadable or unexpected input.** A config, file, field or value that is absent, unreadable or not in the expected shape is a refusal, never "nothing to check" | Tell "not configured" (a decided, known state) apart from "could not read" (an error); treat the error as a refusal with its own message. Accept only the shapes you know, and refuse the rest | A fixture for each: the file missing, unreadable, empty, and holding an unexpected value. Each must refuse | #55 review F3: the owner check let a write through when the factory config was missing. #41 review F1: a numbering the check didn't expect left items stuck. #71 I1: an unreadable merge mode failed closed only after review |
| K2 | **`make` inherits `MAKEFLAGS`.** A caller's `MAKEFLAGS`, `MFLAGS` or `GNUMAKEFLAGS` reach every make you run: `n` prints the recipe without running it (a check "passes" without checking), `i` turns a failed recipe into exit 0 | Clear them before make: `unset MAKEFLAGS MFLAGS GNUMAKEFLAGS` (as `scripts/gate-check.sh` does), or `env -u MAKEFLAGS -u MFLAGS -u GNUMAKEFLAGS make …` | Run the caller with `MAKEFLAGS=n` and with `MAKEFLAGS=i` against a target that fails; both must still fail | #77 review F1 (the pre-commit hook through make). #71 I2 (`gate-check.sh`, fixed in `3bb4953`) |
| K3 | **A failed step stops what follows.** In a sequence (write, then mirror; check, then post; advance, then close) a later step runs only if the earlier one succeeded | Test each step's status explicitly (`step \|\| { report; exit N; }`), including `mv`, `cp` and writes. Don't rely on `set -e`, which is off inside conditions, `&&`/`\|\|` lists and functions called from them | A copy of the script with errexit removed, and a shim that makes one step fail. Assert that nothing after it ran | #55 review F2: an unchecked `mv` let the tracker get ahead of the manifest. RMP#48: a close ran after a refused check |
| K4 | **Check after the thing exists, not before.** A check on an artifact (a prompt, a log, a commit) runs at the point where the artifact has been written | Place the check right after the step that produces what it reads. In a contract, name that step, not an earlier one | A walk of the documented order on a fixture. The check must pass on the happy path in that order | #41 review F2: the attempt check ran at step 2, before the compiled prompt it reads is written in step 7 |
| K5 | **`$()` in values passed to make.** make expands `$` itself before any shell sees it: `$(…)` in a recipe or a `VAR=value` on the command line is a make function or variable, so it becomes empty or something else | In a recipe, write `$$(…)` for shell substitution (as `Makefile` install-skill does). Pass data to make through the environment (`VAR=<value> make target`), never as `make VAR=<value holding $>`, **and read it in the recipe as the shell variable `"$$VAR"`, quoted, never `$(VAR)`**: make imports every environment variable as a make variable, so `$(VAR)` is still expanded by make, while `"$$VAR"` reaches the shell as `"$VAR"`; make does not rescan the value, and the quotes stop the shell splitting or globbing it | A fixture value holding `$(echo x)` and `$$`, passed the way the code passes it. Assert the recipe sees it unchanged, and that the same value read as `$(VAR)` does not (`scripts/tests/failure-classes.test.sh` runs make on such a fixture) | Alexis, 2026-12-05 (#96). #96 review F1: the first version said only "through the environment", and `$(VAR)` still lost the value. GNU make manual, "Basics of Variable References" and "Variables from the Environment" |

## References

- GNU make, variable references and `$$`: https://www.gnu.org/software/make/manual/html_node/Reference.html
- GNU make, variables from the environment: https://www.gnu.org/software/make/manual/html_node/Environment.html
- GNU make, `MAKEFLAGS`: https://www.gnu.org/software/make/manual/html_node/Options_002fRecursion.html

- Git. *githooks*, `core.hooksPath`. https://git-scm.com/docs/githooks
- Git. *git-commit*, `--no-verify`. https://git-scm.com/docs/git-commit
- gitleaks. https://github.com/gitleaks/gitleaks
- GitHub Docs. *About secret scanning*. https://docs.github.com/en/code-security/secret-scanning/introduction/about-secret-scanning

## Changelog

| Date | Change |
|---|---|
| 2026-12-06 | v0.12.4. Gate evidence: a repo that lists `gate` targets closes execute only on a gate-check log whatever its merge mode; `factory.yaml` says `pull-request` for the factory (#123). |
| 2026-12-06 | v0.12.3. Shared scripts: `scripts/lib/tmp.sh` in the table; issue references in a source are absolute; `shared-sources.test.sh` checks that each listed file exists and carries no bare issue reference, and fails on a table row it can't read (factory#108). |
| 2026-12-05 | v0.12.2. K5: the shell variable is written quoted, `"$$VAR"`; the test also checks the "never `$(VAR)`" half (#96 review attempt 2 N1, N2; Alexis). |
| 2026-12-05 | v0.12.1. K5: an environment value is read in the recipe as `$$VAR`, never `$(VAR)`; the test runs make on a fixture (#96 review F1). |
| 2026-12-05 | v0.12. Known failure classes K1-K5, read by every execute before it writes code (#96). |
| 2026-12-05 | v0.11. The sandbox install refuses while another Claude Code session runs, or inside a session whose `TMPDIR` is outside the scratch root; no override (#70). |
| 2026-12-05 | v0.11. The factory is no longer direct-push (#105): `main` requires a pull request and the four CI checks, admins keep bypass; `gate-check.sh` stays a local check and execute's evidence. |
| 2026-12-05 | v0.10. Pre-push: a push to `main` needs a `gate-check.sh` PASS log for the pushed SHA, checked by `scripts/lib/gate-log.sh`; what client hooks can't stop; the guard denies `--no-verify` (#72). |
| 2026-12-05 | v0.9. Gate evidence is bound to a commit: `gate-check.sh` (#71). |
| 2026-11-30 | v0.8.2. The file mode refuses an existing non-regular name and checks the file after creating it (I1); the threat model; the lint check's known limits (I2) (#68). |
| 2026-11-30 | v0.8.1. Temp paths after review attempt 1: new by construction, read-back, removal on failure; the test is the guarantee, the lint check a coarse heuristic (#68). |
| 2026-11-30 | v0.8. Temp paths: only through `scripts/lib/tmp.sh`, enforced by `mktemp-check.sh` in `make lint`, and a failing-`mktemp` test for every caller (#68). |
| 2026-11-30 | v0.7. The deletion guard (#52): the trigger per simple command, quoted data of commands that never run their arguments, the conditional `cd`, heredoc header lines and targets, Docker by mounts. |
| 2026-11-29 | v0.6. CI, lint and the pre-push hook: `make test` on Linux and macOS, ShellCheck with a baseline, `make ci-local` before a push (#57). |
| 2026-11-29 | v0.5. Claude Code's sandbox: the OS-level write scope, its guarantee and what stays outside it; `TMPDIR` in the session's scratch (#51). |
| 2026-11-29 | v0.4. Claude Code hooks: the deletion guard (#46): fail closed; the threat model (catch mistakes) and its known limits; quoted-heredoc data. |
| 2026-11-29 | v0.3. Shared scripts: one source here, a header on each copy pinning the source commit, and `shared-drift-check.sh` (factory#19). |
| 2026-11-29 | v0.2. CI runs `gitleaks-scan.sh history`, so the backstop has the count guard, plus a shallow-clone guard; stale-hook check; a test may stub the tool a check calls, never the check. |
| 2026-11-29 | v0.1. Created from the phase 9 correction: the rule, fixture testing, and CI as the server-side backstop. |
