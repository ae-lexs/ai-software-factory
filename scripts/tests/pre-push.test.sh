#!/usr/bin/env bash
# Tests for .githooks/pre-push (#57, spec B4): a real `git push` to a local bare
# remote, from a fixture repo that runs this hook and has a Makefile whose
# `ci-local` passes or fails on demand. The hook is the real one; only the
# fixture's ci-local is made up. Usage: scripts/tests/pre-push.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
HOOK="${HERE}/../.githooks/pre-push"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT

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
# #72 D2: a push to a branch other than main keeps ci-local (main needs a gate log, below).
CI_RC=1 g -C "${W}" push -q origin HEAD:refs/heads/dev >"${T}/out" 2>&1; is "ci-local fails: the push is refused" "$?" 1
git -C "${T}/remote.git" rev-parse -q --verify refs/heads/dev >/dev/null; is "ci-local fails: the remote didn't get the branch" "$?" 1
grep -q 'ci-local ran' "${T}/out"; is "the hook ran ci-local" "$?" 0
grep -q 'make ci-local' "${T}/out"; is "a refusal says what failed (make ci-local)" "$?" 0
CI_RC=0 g -C "${W}" push -q origin HEAD:refs/heads/dev >"${T}/out" 2>&1; is "ci-local passes: the push goes through" "$?" 0
is "the remote has the commit" "$(git -C "${T}/remote.git" rev-parse refs/heads/dev)" "$(git -C "${W}" rev-parse HEAD)"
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

# #72 (D1-D4; Alexis, 2026-12-05): a push to main goes through only when the
# shared check (scripts/lib/gate-log.sh) accepts a gate-check.sh PASS log for
# the exact pushed SHA, in factory/gate/ under `git rev-parse --git-common-dir`;
# then ci-local doesn't run. Other refs keep ci-local; a branch removal passes.
# The fixture's fetch URL names a GitHub repo, so the slug is acme/app; it
# pushes to a local bare remote. gate-check.sh is the real one.
GC="${HERE}/gate-check.sh"
M="${T}/m"; git init -q "${M}"
mkdir -p "${M}/.githooks" "${M}/scripts/lib"
cp "${HOOK}" "${M}/.githooks/pre-push"; chmod +x "${M}/.githooks/pre-push"
cp "${HERE}/lib/tmp.sh" "${M}/scripts/lib/"; cp "${HERE}/lib/gate-log.sh" "${M}/scripts/lib/" 2>/dev/null
# shellcheck disable=SC2016  # make syntax, written literally into the fixture Makefile
printf 'ci-local:\n\t@echo ci-local ran; test "$${CI_RC:-0}" = 0\ntest:\n\t@echo test ok\n' >"${M}/Makefile"
printf 'repos:\n  acme/app:\n    merge: direct-push\n    gate: [test]\n' >"${M}/factory.yaml"
g -C "${M}" add -A; g -C "${M}" commit -q -m one
git -C "${M}" config core.hooksPath .githooks
git init -q --bare "${T}/mremote.git"
git -C "${M}" remote add origin https://github.com/acme/app.git
git -C "${M}" config remote.origin.pushurl "${T}/mremote.git"
GD="$(cd "${M}" && cd "$(git rev-parse --git-common-dir)" && pwd -P)/factory/gate"
LOGS="${T}/mlogs"; mkdir -p "${LOGS}"
rmain() { git -C "${T}/mremote.git" rev-parse -q --verify refs/heads/main || echo none; }
pushm() { g -C "$1" push -q origin HEAD:refs/heads/main >"${T}/out" 2>&1; }
ONE="$(git -C "${M}" rev-parse HEAD)"

pushm "${M}"; is "72 P1: no log: a push to main is refused" "$?" 1
is "72 P1: the remote didn't get main" "$(rmain)" none
grep -q 'gate-check.sh' "${T}/out"; is "72: the refusal names gate-check.sh" "$?" 0
"${GC}" --repo "${M}" --out "${LOGS}" "${ONE}" >/dev/null 2>&1; is "72 D1: gate-check passes on the fixture" "$?" 0
cmp -s "${LOGS}/gate-${ONE}.log" "${GD}/gate-${ONE}.log"; is "72 D1: gate-check wrote the same log to the common dir" "$?" 0
pushm "${M}"; is "72: a PASS log for the pushed SHA: the push goes through" "$?" 0
is "72: the remote has the commit" "$(rmain)" "${ONE}"
grep -q 'ci-local ran' "${T}/out"; is "72 D3: with an accepted log, ci-local didn't run" "$?" 1

g -C "${M}" commit -q --allow-empty -m two; TWO="$(git -C "${M}" rev-parse HEAD)"
pushm "${M}"; is "72 P2: a log for another SHA only: refused" "$?" 1
is "72 P2: the remote is still at one" "$(rmain)" "${ONE}"
# P3: logs for TWO that the shared check must refuse.
mklog() { # first-line-sha targets last-line
  printf 'gate-check: %s\nrepo: acme/app\ntime: 2026-12-05T00:00:00Z\ntargets: %s\nstatus before: clean\n%s\n' "$1" "$2" "$3" >"${GD}/gate-${TWO}.log"
}
mklog "${TWO}" test "gate-check: FAIL ${TWO} test"; pushm "${M}"; is "72 P3: a FAIL log: refused" "$?" 1
mklog "${ONE}" test "gate-check: PASS ${TWO}";      pushm "${M}"; is "72 P3: a log whose first line names another SHA: refused" "$?" 1
mklog "${TWO}" lint "gate-check: PASS ${TWO}";      pushm "${M}"; is "72 P3: a log whose targets differ from factory.yaml: refused" "$?" 1
grep -q "ran targets 'lint'" "${T}/out"; is "72 P3: the refusal says which targets differ" "$?" 0
is "72 P3: the remote is still at one" "$(rmain)" "${ONE}"

# D2: another ref keeps ci-local; a branch removal needs no log (P4, P5).
CI_RC=1 g -C "${M}" push -q origin HEAD:refs/heads/dev >"${T}/out" 2>&1; is "72 P4: another ref, ci-local fails: refused" "$?" 1
CI_RC=0 g -C "${M}" push -q origin HEAD:refs/heads/dev >"${T}/out" 2>&1; is "72 P4: another ref, ci-local passes: goes through" "$?" 0
grep -q 'ci-local ran' "${T}/out"; is "72 P4: another ref ran ci-local" "$?" 0
g -C "${M}" push -q origin :refs/heads/dev >"${T}/out" 2>&1; is "72 P5: removing a remote branch needs no log" "$?" 0

# D1 across worktrees: a log written from a worktree is found from any other.
g -C "${M}" worktree add -q -b wt72 "${T}/mwt" "${TWO}"
"${GC}" --repo "${T}/mwt" --out "${LOGS}" "${TWO}" >/dev/null 2>&1; is "72 D1: gate-check from a worktree passes" "$?" 0
pushm "${M}"; is "72 D1: the main checkout finds the worktree's log" "$?" 0
is "72 D1: the remote has two" "$(rmain)" "${TWO}"

echo "pre-push: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
