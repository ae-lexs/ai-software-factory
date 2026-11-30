#!/usr/bin/env bash
# Tests for .githooks/pre-push (#57, spec B4): a real `git push` to a local bare
# remote, from a fixture repo that runs this hook and has a Makefile whose
# `ci-local` passes or fails on demand. The hook is the real one; only the
# fixture's ci-local is made up. Usage: scripts/tests/pre-push.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
HOOK="${HERE}/../.githooks/pre-push"
# shellcheck source=/dev/null  # scripts/lib/tmp.sh, a dynamic path (as in factory-config.sh)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2   # tmp_dir / tmp_file (#68)
tmp_dir T; trap 'rm -rf "${T}"' EXIT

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

# Review attempt 1, F1: from a worktree, git exports GIT_DIR to the hook. The
# hook must not pass it on: a ci-local that runs git (as the factory's suites
# do) would otherwise act on the repo being pushed. This fixture ci-local runs
# `git init` and `git config` in a scratch folder, and records any GIT_ variable
# it inherited.
g -C "${W}" worktree add -q -b wt2 "${T}/wt2" HEAD
# shellcheck disable=SC2016  # make syntax, written literally into the fixture Makefile
printf 'ci-local:\n\t@env | grep -E "^GIT_(DIR|WORK_TREE|INDEX_FILE|COMMON_DIR|OBJECT_DIRECTORY|PREFIX)=" >"%s/leaked" || true\n\t@git init -q "%s/inner" && git -C "%s/inner" config core.bare true && git -C "%s/inner" config user.name leaked\n' "${T}" "${T}" "${T}" "${T}" >"${T}/wt2/Makefile"
head_before="$(git -C "${W}" rev-parse HEAD)"
g -C "${T}/wt2" push -q origin HEAD:refs/heads/wt2 >"${T}/out" 2>&1; is "F1: a worktree push whose ci-local runs git goes through" "$?" 0
is "F1: ci-local inherited no GIT_ variable" "$(wc -c <"${T}/leaked" | tr -d ' ')" 0
is "F1: the pushed repo is not made bare" "$(git -C "${W}" config --get core.bare)" false
is "F1: the pushed repo got no user.name" "$(git -C "${W}" config --local --get user.name || echo none)" none
is "F1: the main checkout's HEAD is unchanged" "$(git -C "${W}" rev-parse HEAD)" "${head_before}"
is "F1: the fixture's own repo got the config" "$(git -C "${T}/inner" config --get user.name)" leaked

echo "pre-push: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
