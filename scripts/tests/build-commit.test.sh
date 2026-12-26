#!/usr/bin/env bash
# Tests for the commit in bin/factory (factory#263): scripts/build-commit.sh, the
# stamp make install writes, on fixture repos; and the stamp of this clone's own
# binary. The comparison with main is tested in Go (internal/stale).
# Usage: scripts/tests/build-commit.test.sh
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
names="$(compgen -e)" || exit 2
while IFS= read -r v; do
  if [[ "${v}" == GIT_* ]]; then unset "${v}" || exit 2; fi
done <<<"${names}"
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.invalid GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.invalid
pass=0; fail=0
is() { # name got want
  if [[ "$2" == "$3" ]]; then pass=$((pass+1)); else fail=$((fail+1)); printf 'FAIL %s (got %s, want %s)\n' "$1" "$2" "$3"; fi
}
die() { echo "FAIL: no fixture: $*" >&2; exit 1; }

# A fixture clone holding the script, as make install runs it.
R="${T}/r"
mkdir -p "${R}/scripts" "${R}/internal/x" "${R}/cmd/factory" || die mkdir
cp "${HERE}/scripts/build-commit.sh" "${R}/scripts/" || die copy
printf 'module m\n' >"${R}/go.mod"; printf 'package x\n' >"${R}/internal/x/x.go"; printf 'package main\n' >"${R}/cmd/factory/main.go"; printf 'x\n' >"${R}/README.md"
{ git init -q -b main "${R}" && git -C "${R}" add -A && git -C "${R}" commit -q -m one; } || die commit
sha="$(git -C "${R}" rev-parse HEAD)" || die sha
stamp() { "${R}/scripts/build-commit.sh"; }

is "a clean tree: the commit" "$(stamp)" "${sha}"
is "run from another folder: the script's own clone" "$(cd "${T}" && stamp)" "${sha}"
printf 'y\n' >>"${R}/README.md"
is "a change outside the Go paths: the commit" "$(stamp)" "${sha}"
printf '// y\n' >>"${R}/internal/x/x.go"
is "an uncommitted Go change: -dirty" "$(stamp)" "${sha}-dirty"
git -C "${R}" add internal/x/x.go
is "a staged Go change: -dirty" "$(stamp)" "${sha}-dirty"
git -C "${R}" reset -q --hard || die reset
printf 'package x\n' >"${R}/internal/x/new.go"
is "an untracked Go file: -dirty" "$(stamp)" "${sha}-dirty"
git -C "${R}" config status.showUntrackedFiles no
is "an untracked Go file, showUntrackedFiles=no: -dirty" "$(stamp)" "${sha}-dirty"
rm "${R}/internal/x/new.go"
printf '\n' >>"${R}/go.mod"
is "go.mod changed: -dirty" "$(stamp)" "${sha}-dirty"
git -C "${R}" checkout -q go.mod || die checkout
# #265: every Go path counts, not internal/ and go.mod alone.
printf '// y\n' >>"${R}/cmd/factory/main.go"
is "a change under cmd/: -dirty" "$(stamp)" "${sha}-dirty"
git -C "${R}" checkout -q cmd || die checkout
printf 'x\n' >"${R}/go.sum"
is "a new go.sum: -dirty" "$(stamp)" "${sha}-dirty"
rm "${R}/go.sum"
# In any case, as pin-bump-check.sh counts them. The fixture has no go.sum, so git
# lists this name as written on a file system that folds case too.
printf 'x\n' >"${R}/GO.SUM"
is "a new GO.SUM: -dirty" "$(stamp)" "${sha}-dirty"
rm "${R}/GO.SUM"
is "the tree clean again: the commit" "$(stamp)" "${sha}"

# The caller's git environment doesn't choose the repo (K1).
O="${T}/other"; { git init -q -b main "${O}" && git -C "${O}" commit -q --allow-empty -m other; } || die other
is "GIT_DIR at another repo: still this clone's commit" "$(GIT_DIR="${O}/.git" GIT_WORK_TREE="${O}" stamp)" "${sha}"
# A worktree has its own HEAD.
git -C "${R}" worktree add -q -b w "${T}/w" || die worktree
git -C "${T}/w" commit -q --allow-empty -m two || die two
is "a worktree: its own commit" "$("${T}/w/scripts/build-commit.sh")" "$(git -C "${T}/w" rev-parse HEAD)"
# No commit to name.
mkdir -p "${T}/plain/scripts" "${O}/copy/scripts" || die mkdir
cp "${HERE}/scripts/build-commit.sh" "${T}/plain/scripts/"; cp "${HERE}/scripts/build-commit.sh" "${O}/copy/scripts/"
is "outside git: unknown" "$("${T}/plain/scripts/build-commit.sh" 2>/dev/null)" unknown
is "a copy inside another repo: unknown, not that repo's commit" "$("${O}/copy/scripts/build-commit.sh" 2>/dev/null)" unknown
{ git init -q "${T}/empty" && mkdir "${T}/empty/scripts" && cp "${HERE}/scripts/build-commit.sh" "${T}/empty/scripts/"; } || die empty
is "a repo with no commit: unknown" "$("${T}/empty/scripts/build-commit.sh" 2>/dev/null)" unknown

# This clone's own binary carries a stamp.
own="$("${HERE}/bin/factory" commit 2>/dev/null)"
[[ "${own}" =~ ^[0-9a-f]{40}(-dirty)?$ ]]; is "bin/factory commit prints a commit (got '${own}')" "$?" 0

echo "build-commit: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
