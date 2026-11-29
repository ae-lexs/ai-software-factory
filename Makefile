# Every target runs in Docker. The host needs Docker, git and make, nothing else.
GITLEAKS_IMAGE := ghcr.io/gitleaks/gitleaks:v8.28.0

.PHONY: help hooks scan

help:
	@echo "make hooks   Enable the gitleaks pre-commit hook in this clone"
	@echo "make scan    Scan the full git history for secrets (gitleaks)"

## Point git at the versioned hooks in .githooks/ (once per clone)
hooks:
	git config core.hooksPath .githooks
	@echo "pre-commit hook enabled: gitleaks runs on staged changes"

## Scan every commit for secrets, as CI does
scan:
	docker run --rm -v "$(CURDIR):/repo" -w /repo $(GITLEAKS_IMAGE) \
	  git /repo --redact --no-banner --verbose --exit-code 1
