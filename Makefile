# Every target runs in Docker. The host needs Docker, git and make, nothing else.
# The gitleaks image is pinned in scripts/gitleaks-scan.sh (hook and scan share it).

.PHONY: macos-native hook-diff manifest-diff install pin-bump pin-bump-report go go-test go-lint help hooks hook-check scan scan-staged test lint lint-baseline ci-local install-skill install-notes-hook install-claude-hook install-agent-profile

help:
	@echo "make hooks   Enable the hooks in this clone: gitleaks on commit; on push, a gate-check.sh log for main, make ci-local for other refs"
	@echo "make hook-check  Warn if this branch runs an older hook than main"
	@echo "make scan    Scan the full git history for secrets (gitleaks)"
	@echo "make scan-staged  Scan the staged changes for secrets (the pre-commit hook runs it)"
	@echo "make test    Run every test in scripts/tests/ (Docker suites need Docker)"
	@echo "make lint    ShellCheck v0.11.0 against .shellcheck-baseline, then mktemp-check (temp paths only via scripts/lib/tmp.sh), heredoc-check (no here-documents) and git-read-check (safe reads of git's output)"
	@echo "make lint-baseline  Rewrite .shellcheck-baseline from today's findings"
	@echo "make ci-local  make test, make lint and make go, as CI does (the pre-push hook runs it for refs other than main)"
	@echo "make pin-bump  A Go change bumps the factory pin: PIN_BUMP_BASE, PIN_BUMP_HEAD (and PIN_BUMP_REPO) from the environment (CI job pin-bump)"
	@echo "make pin-bump-report  The same check on a push to main, report-only (CI job pin-bump)"
	@echo "make install  Build bin/factory, stamped with factory.yaml's tooling.factory.version and the git commit (Docker; FACTORY_BUILD=host: the host Go, version-checked)"
	@echo "make go      The go job: go build, go test -race, golangci-lint (pinned containers)"
	@echo "make macos-native  go test -race on this Mac, with the pinned Go archive, checksum verified (the gate runs it; macOS only)"
	@echo "make manifest-diff  D3 for factory manifest get: the shell get at a fixed commit against Go, on every real manifest (local config; counts only)"
	@echo "make install-skill  Link the /factory-run and /factory-new skills into ~/.claude/skills"
	@echo "make install-notes-hook  Link the artifact hook into the notes repo (FACTORY_NOTES_REPO)"
	@echo "make install-claude-hook  Add the deletion guard to the user's Claude Code settings"
	@echo "make install-agent-profile  Give claude-agent its own Claude Code config: hooks, allow list, sandbox (run it in a plain terminal)"

## Point git at the versioned hooks in .githooks/ (once per clone)
hooks:
	git config core.hooksPath .githooks
	@echo "hooks enabled: pre-commit runs gitleaks on staged changes; pre-push needs a gate-check.sh PASS log for a push to main (ci-local skipped), and runs make ci-local for other refs"
	@scripts/hook-check.sh

## Warn if the hook this branch runs is older than main's
hook-check:
	scripts/hook-check.sh

## Scan every commit for secrets, as CI does
scan:
	scripts/gitleaks-scan.sh history

## Scan the staged changes for secrets, as the pre-commit hook does (#77: every check is a make target)
scan-staged:
	scripts/gitleaks-scan.sh staged

## Run every test of the factory's deterministic checks (each file in scripts/tests/).
## A suite marked `# needs: docker` is skipped without Docker, only where
## FACTORY_EXPECT_SKIPS names it (the macOS CI job); see scripts/run-tests.sh
test:
	scripts/run-tests.sh

## ShellCheck (pinned image) against the committed baseline; fails on a new finding.
## Then mktemp-check: temp paths only through scripts/lib/tmp.sh, no baseline (#68);
## heredoc-check: no here-document in a script, whose temp file ignores TMPDIR (#290);
## and git-read-check: no read of git's output that a name or a setting changes (#295)
lint:
	scripts/shellcheck-baseline.sh check
	scripts/mktemp-check.sh
	scripts/heredoc-check.sh
	scripts/git-read-check.sh
	scripts/assignee-check.sh

## Rewrite the baseline from today's findings (review the diff: it should only shrink)
lint-baseline:
	scripts/shellcheck-baseline.sh update

## A Go change bumps the pin (#167, ADR-001 D5): the CI job `pin-bump` runs this
## on every pull request. BASE, HEAD and the repo come from the environment and
## are read as shell variables, never $(VAR) (K5); make install first.
pin-bump:
	scripts/pin-bump-check.sh --repo "$${PIN_BUMP_REPO:-.}" "$$PIN_BUMP_BASE" "$$PIN_BUMP_HEAD"

## The same check on a push to main, report-only (#263): never fails, reports a
## collision as an error annotation and in the job's summary.
pin-bump-report:
	scripts/pin-bump-report.sh --repo "$${PIN_BUMP_REPO:-.}" "$$PIN_BUMP_BASE" "$$PIN_BUMP_HEAD"

## What CI runs, locally; the pre-push hook runs this for refs other than main (#72)
## make install first: the shell suites run against bin/factory (factory#134)
ci-local: test lint go

## Build `factory` into bin/factory, next to the wrapper scripts that call it
## (factory#134 Q2: found relative to the clone, never by PATH), stamped with
## the pin `factory pin` reads from factory.yaml (tooling.factory.version,
## ADR-001 D5), and with the git commit (scripts/build-commit.sh, read on the
## host; #263). In the pinned golang container, cross-built for this host;
## FACTORY_BUILD=host builds with the host's Go and refuses any version but
## $(GO_VERSION) (Q1: CI's macOS runner has no Docker).
GO_VERSION := go1.26.11
GO_IMAGE := golang:1.26.11@sha256:dd1390438221f8eeb6ac8d2c298a22a55a7212a09d2e66bee100f6103e036d62
GOLANGCI_IMAGE := golangci/golangci-lint:v2.16.0@sha256:8e228091f8898f4c47250baee41ec2a45efe3a4e8d34872a3d041b05ce86ff93
install:
	@commit="$$(scripts/build-commit.sh)" || exit 2; \
	if [ "$$FACTORY_BUILD" = host ]; then \
	  v="$$(go version 2>/dev/null | awk '{print $$3}')"; \
	  [ "$$v" = "$(GO_VERSION)" ] || { echo "make install: host Go is '$$v', want $(GO_VERSION); refused" >&2; exit 2; }; \
	  pin="$$(go run ./cmd/factory pin factory.yaml)" || { echo "make install: can't read the pin in factory.yaml; refused" >&2; exit 2; }; \
	  CGO_ENABLED=0 go build -trimpath -ldflags "-X main.version=$$pin -X main.commit=$$commit" -o bin/factory ./cmd/factory || exit 2; \
	else \
	  docker run --rm -v "$$PWD":/src -w /src -e CGO_ENABLED=0 -e BUILD_COMMIT="$$commit" \
	    -e TARGET_GOOS="$$(uname -s | tr '[:upper:]' '[:lower:]')" \
	    -e TARGET_GOARCH="$$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')" \
	    $(GO_IMAGE) sh -c 'pin="$$(go run -buildvcs=false ./cmd/factory pin factory.yaml)" || { echo "make install: cannot read the pin in factory.yaml; refused" >&2; exit 2; }; GOOS="$$TARGET_GOOS" GOARCH="$$TARGET_GOARCH" go build -trimpath -buildvcs=false -ldflags "-X main.version=$$pin -X main.commit=$$BUILD_COMMIT" -o bin/factory ./cmd/factory' || exit 2; \
	fi
	@echo "built bin/factory $$(bin/factory version) from $$(bin/factory commit)"

## The go job (factory#134, ADR-001 D6): go build, go test -race and
## golangci-lint, each in a pinned container. CI runs it as the check `go`.
go: go-test go-lint

## --init: the container's PID 1 reaps orphans, so a grandchild a test kills
## doesn't stay a zombie that kill(pid, 0) reads as alive (factory#191, #192).
go-test:
	docker run --rm --init -v "$$PWD":/src -w /src $(GO_IMAGE) sh -c 'go build -buildvcs=false ./... && go test -race -buildvcs=false ./...'

go-lint:
	docker run --rm -v "$$PWD":/src -w /src $(GOLANGCI_IMAGE) golangci-lint run ./...

## The Go tests on this Mac, natively (#289): the gate runs it, and the commit
## status macos-native reports it with the suites of `make test`
## (scripts/macos-native-status.sh). The official archives of GO_VERSION; their
## SHA-256 are go.dev's (https://go.dev/dl/?mode=json&include=all). A new
## GO_VERSION needs both.
GO_DARWIN_ARM64_SHA256 := e3a42e67a7a8acf450ebada2b074c7ca863000ca514907b7185b45e8f5cdff57
GO_DARWIN_AMD64_SHA256 := 394baae971332f2bc783d6e2004ae57101479bd3b06ed8209a3fe3570d4ce498
macos-native:
	scripts/macos-native.sh $(GO_VERSION) $(GO_DARWIN_ARM64_SHA256) $(GO_DARWIN_AMD64_SHA256)

## The hook differential (factory#163, ADR-001 D3): main's shell hooks (git show
## at the commit in internal/hookreplay) against the Go hooks on the fuzz seeds;
## fails when the shell refuses what Go accepts. Needs bash, jq and git, so it
## installs jq in the pinned golang container (the image has no jq). For
## generated inputs: the -fuzz commands in internal/hookreplay/doc.go.
hook-diff:
	docker run --rm -v "$$PWD":/src -w /src $(GO_IMAGE) sh -c 'apt-get -qq update >/dev/null && apt-get -qq install -y jq >/dev/null && git config --global --add safe.directory /src && go test -tags hookdiff -buildvcs=false -run "Fuzz|TestFixture" ./internal/hookreplay'

## The D3 comparison for `factory manifest get` (factory#168, ADR-001 D3): the
## shell get (git show at internal/manifest's RefCommit) against Go on every
## real manifest under the local config's work roots. Mounts $$HOME read-only
## at its own path, for the config and the roots; prints counts only.
manifest-diff:
	docker run --rm -v "$$HOME":"$$HOME":ro -v "$$PWD":"$$PWD":ro -w "$$PWD" -e HOME="$$HOME" -e GOCACHE=/tmp/gocache -e GOFLAGS=-buildvcs=false -e GIT_CONFIG_GLOBAL=/tmp/gitconfig $(GO_IMAGE) sh -c 'git config --global --add safe.directory "*" && go test -tags manifestdiff -count=1 -v -run TestD3Get ./internal/manifest'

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

## The agent profile (#146): a person runs it, from a plain terminal, with no Claude Code session open
install-agent-profile:
	scripts/install-agent-profile.sh
