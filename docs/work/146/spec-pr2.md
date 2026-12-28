# #146 planned PR 2: the spec


The agent session only writes and tests the install. A person runs it, from a plain terminal with no Claude Code process running.

**One design point is settled by the code.** The sandbox goes into the agent profile's own settings, not into the personal user settings. `run-attempt` refuses to launch a sandboxed reviewer when the personal settings hold a `sandbox` block, and its children always load the personal settings. So a user-level block would stop every reviewer child. Nothing in the personal config folder changes.

**Measured first** (2026-12-27, Claude Code 2.1.358, a headless child with the block that `claude-sandbox.sh` writes today, passed with `--settings`; no user settings touched). Alexis's condition of 2026-11-30 on #51 is that each widening is recorded with the command that failed:

| Command in the sandbox | With today's block | Widening | After |
|---|---|---|---|
| `gh api user` | `x509: OSStatus -26276` | `enableWeakerNetworkIsolation: true` (the macOS TLS trust service; the docs call it a possible exfiltration path) | works |
| `git commit` (the hook runs gitleaks in Docker through make), and `docker` from any script | `permission denied` on the Docker socket | `network.allowUnixSockets`: the Docker socket. Docker is already outside the guarantee (#51 D3); this also opens it to scripts | works |
| a write to the tracker's cache | `Operation not permitted` | `allowWrite`: that cache folder only | works |
| `git worktree add -b X origin/main` | `could not lock config file .git/config` | none: the documented command gets `--no-track` | see the pull request |

Still refused, as wanted: writes to the home folder, the personal config folder, LaunchAgents and `.git/config`. So `factory train` and `factory run` are started from a terminal.

**Done when**
1. `scripts/install-agent-profile.sh` refuses while any Claude Code process runs, and names each one. It backs up the personal config folder, its `.claude.json` and `.zshrc` to a dated folder, checks the copy and prints its path, before any change. It writes the profile (the factory's two hooks, its allow list, the sandbox, its two skills) and points `claude-agent` at it. `--dry-run` prints every change and makes none.
2. `scripts/rollback-agent-profile.sh BACKUP` undoes it. Nothing is deleted: what it replaces is moved into the backup folder.
3. A profile with `env.CLAUDE_CODE_TMPDIR` or a WebFetch allow rule is refused, by the install and by preflight, each by name. Preflight reports the config folder in use.
4. #56: `status` sees a dead `TMPDIR` hook and a broad write root; roots are compared as folders, not as text. #78: the deletion guard refuses a command that sets the install's test seams; its four minor findings.
5. The execute child's overlay also denies the work root, prompts and reports folders (the first row of the finding from #215's review 2). Its second row, an OS sandbox for the execute child, stays a decision.
6. `TestSandboxExitCodes` passes with `TMPDIR` under macOS's resolved temp folder.
7. #47, the main session, as listed here and in the standard:

| Overwrite in an agent session | Covered by |
|---|---|
| Redirection over a file, `mv`, `cp`, `sed -i`, in any spelling, outside the roots | the sandbox's write scope |
| The same, inside the roots | not covered: the roots are the work |
| The Write and Edit tools | not covered by the sandbox; permission rules only |
| `docker run -v`, and commands typed after `!` | not covered |

All of it is tested end to end on a temporary home folder. The live check in a real session stays with Alexis, after the install.

## Attempt 3 (approved by Alexis, 2026-12-27)

[The approval](https://github.com/ae-lexs/ai-software-factory/issues/146#issuecomment-8135406461) limits it to four points:

1. The install prints "Installed" only after an end-to-end check that a fresh login shell resolves `claude-agent` to the profile, with the sandbox on. Otherwise it fails and names what it found.
2. A relative path in the local config is refused by name, and the sandbox status check has a time limit.
3. The delete-guard test runs a real planted delete through the actual guard, so a broken guard fails on GitHub's runners too.
4. The profile holds the maintainer's auto mode rules for the `messaging` namespace and its cluster. It shares no memory notes.
