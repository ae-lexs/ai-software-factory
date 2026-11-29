# Every target runs in Docker. The host needs Docker, git and make, nothing else.
# The gitleaks image is pinned in scripts/gitleaks-scan.sh (hook and scan share it).

.PHONY: help hooks scan test

help:
	@echo "make hooks   Enable the gitleaks pre-commit hook in this clone"
	@echo "make scan    Scan the full git history for secrets (gitleaks)"
	@echo "make test    Run the factory's check tests (ADR amendment, session)"

## Point git at the versioned hooks in .githooks/ (once per clone)
hooks:
	git config core.hooksPath .githooks
	@echo "pre-commit hook enabled: gitleaks runs on staged changes"

## Scan every commit for secrets, as CI does
scan:
	scripts/gitleaks-scan.sh history

## Run the tests of the factory's deterministic checks
test:
	scripts/tests/adr-amendment-check.test.sh
	scripts/tests/session-check.test.sh
