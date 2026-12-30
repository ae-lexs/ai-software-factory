#!/usr/bin/env bash
# The commit `make install` stamps into bin/factory (factory#263, ADR-001 D5), on
# stdout: this clone's HEAD, with "-dirty" when a Go path (cmd/, internal/,
# go.mod, go.sum, in any case) has an uncommitted change or an untracked file,
# since that build is no commit's. "unknown", with the reason on stderr, when
# this folder is not the top of a git work tree or git can't read it. `factory
# preflight` and `factory run` refuse a binary stamped with anything but a clean
# commit, so the build itself goes on. A file git ignores is not seen.
#
# It runs on the host: a worktree's .git file points outside the folder the build
# container mounts. The caller's GIT_* variables are cleared first, as in
# pin-bump-check.sh, so they can't point git at another repo.
#
# Usage: scripts/build-commit.sh
set -uo pipefail
unknown() { echo "build-commit: $*; bin/factory is stamped 'unknown'" >&2; echo unknown; exit 0; }

names="$(compgen -e)" || unknown "can't list the environment"
while IFS= read -r v; do
  if [[ "${v}" == GIT_* ]]; then unset "${v}" || unknown "can't unset ${v}"; fi
done < <(printf '%s\n' "${names}")

clone="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)" || unknown "can't find the clone"
top="$(git -C "${clone}" rev-parse --show-toplevel 2>/dev/null)" || unknown "${clone} is not a git work tree"
top="$(cd "${top}" && pwd -P)" || unknown "can't resolve ${clone}'s top level"
[[ "${top}" == "${clone}" ]] || unknown "${clone} is inside another repo, ${top}"
sha="$(git -C "${clone}" rev-parse --verify --quiet 'HEAD^{commit}')" || unknown "${clone} has no commit"
changed="$(git -C "${clone}" status --porcelain -z --untracked-files=all --ignore-submodules=none -- ':(top,icase)cmd' ':(top,icase)internal' ':(top,icase)go.mod' ':(top,icase)go.sum' | tr '\0' '\n')" \
  || unknown "can't read the status of ${clone}"
echo "${sha}${changed:+-dirty}"
