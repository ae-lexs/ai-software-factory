# Every target runs in Docker. The host needs Docker, git and make, nothing else.
# The gitleaks image is pinned in scripts/gitleaks-scan.sh (hook and scan share it).

.PHONY: help hooks hook-check scan test install-skill install-notes-hook install-claude-hook install-claude-sandbox

help:
	@echo "make hooks   Enable the gitleaks pre-commit hook in this clone"
	@echo "make hook-check  Warn if this branch runs an older hook than main"
	@echo "make scan    Scan the full git history for secrets (gitleaks)"
	@echo "make test    Run every test in scripts/tests/"
	@echo "make install-skill  Link the /factory-run and /factory-new skills into ~/.claude/skills"
	@echo "make install-notes-hook  Link the artifact hook into the notes repo (FACTORY_NOTES_REPO)"
	@echo "make install-claude-hook  Add the deletion guard to the user's Claude Code settings"
	@echo "make install-claude-sandbox  Turn on Claude Code's sandbox with the factory's write scope (user settings)"

## Point git at the versioned hooks in .githooks/ (once per clone)
hooks:
	git config core.hooksPath .githooks
	@echo "pre-commit hook enabled: gitleaks runs on staged changes"
	@scripts/hook-check.sh

## Warn if the hook this branch runs is older than main's
hook-check:
	scripts/hook-check.sh

## Scan every commit for secrets, as CI does
scan:
	scripts/gitleaks-scan.sh history

## Run every test of the factory's deterministic checks (each file in scripts/tests/)
test:
	@rc=0; for t in scripts/tests/*.test.sh; do echo "== $$t"; "$$t" || rc=1; done; exit $$rc

## Install the entry command for Claude Code on this machine (a symlink, once)
install-skill:
	mkdir -p "$$HOME/.claude/skills"
	ln -sfn "$$(pwd -P)/skills/factory-run" "$$HOME/.claude/skills/factory-run"
	ln -sfn "$$(pwd -P)/skills/factory-new" "$$HOME/.claude/skills/factory-new"
	@echo "installed: /factory-run, /factory-new (see docs/ADOPTING.md §9)"

## Link the artifact pre-commit hook into the notes repo (local config: FACTORY_NOTES_REPO)
install-notes-hook:
	scripts/notes-hook.sh install

## Add the deletion guard (a PreToolUse hook) to the user's Claude Code settings (#46)
install-claude-hook:
	scripts/claude-hook.sh install

## Turn on Claude Code's sandbox, strict, with the factory's roots as its write scope (#51)
install-claude-sandbox:
	scripts/claude-sandbox.sh install
