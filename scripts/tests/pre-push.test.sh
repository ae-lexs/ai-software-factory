#!/usr/bin/env bash
# Tests for .githooks/pre-push (#57, spec B4): a real `git push` to a local bare
# remote, from a fixture repo that runs this hook and has a Makefile whose
# `ci-local` passes or fails on demand. The hook is the real one; only the
# fixture's ci-local is made up. Usage: scripts/tests/pre-push.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
HOOK="${HERE}/../.githooks/pre-push"
T="$(cd "$(mktemp -d "${TMPDIR:-/tmp}/pp-test.XXXXXX")" && pwd -P)"; trap 'rm -rf "${T}"' EXIT

g() { git -c user.name=t -c user.email=t@example.invalid -c commit.gpgsign=false "$@"; }
git init -q --bare "${T}/remote.git"
git init -q "${T}/w"; W="${T}/w"
mkdir -p "${W}/.githooks"; cp "${HOOK}" "${W}/.githooks/pre-push" 2>/dev/null; chmod +x "${W}/.githooks/pre-push" 2>/dev/null
# shellcheck disable=SC2016  # make syntax, written literally into the fixture Makefile
printf 'ci-local:\n\t@echo ci-local ran; test "$${CI_RC:-0}" = 0\n' >"${W}/Makefile"
g -C "${W}" add -A; g -C "${W}" commit -q -m one
git -C "${W}" config core.hooksPath .githooks
git -C "${W}" remote add origin "${T}/remote.git"

pass=0; fail=0
rc() { "$@"; local r=$?; echo "${r}"; }   # the exit code of a command, for is()
is() { if [[ "$2" == "$3" ]]; then pass=$((pass+1)); echo "PASS $1"; else fail=$((fail+1)); echo "FAIL $1 (got '$2', want '$3')"; fi; }

is "the hook exists and is executable" "$(rc test -x "${W}/.githooks/pre-push")" 0
CI_RC=1 g -C "${W}" push -q origin HEAD:refs/heads/main >"${T}/out" 2>&1; is "ci-local fails: the push is refused" "$?" 1
git -C "${T}/remote.git" rev-parse -q --verify refs/heads/main >/dev/null; is "ci-local fails: the remote didn't get the branch" "$?" 1
grep -q 'ci-local ran' "${T}/out"; is "the hook ran ci-local" "$?" 0
grep -q 'make ci-local' "${T}/out"; is "a refusal says what failed (make ci-local)" "$?" 0
CI_RC=0 g -C "${W}" push -q origin HEAD:refs/heads/main >"${T}/out" 2>&1; is "ci-local passes: the push goes through" "$?" 0
is "the remote has the commit" "$(git -C "${T}/remote.git" rev-parse refs/heads/main)" "$(git -C "${W}" rev-parse HEAD)"
# From a worktree: the hook runs ci-local in the worktree, not the main checkout.
g -C "${W}" worktree add -q -b wt "${T}/wt" HEAD
printf 'ci-local:\n\t@echo from-worktree; false\n' >"${T}/wt/Makefile"
g -C "${T}/wt" push -q origin HEAD:refs/heads/wt >"${T}/out" 2>&1; is "from a worktree: its own ci-local decides (refused)" "$?" 1
grep -q 'from-worktree' "${T}/out"; is "from a worktree: the worktree's Makefile ran" "$?" 0

echo "pre-push: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
