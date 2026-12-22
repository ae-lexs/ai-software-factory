#!/usr/bin/env bash
# Tests for .githooks/pre-push (#57, spec B4): a real `git push` to a local bare
# remote, from a fixture repo that runs this hook and has a Makefile whose
# `ci-local` passes or fails on demand. The hook is the real one; only the
# fixture's ci-local is made up. Usage: scripts/tests/pre-push.test.sh
# #172: the hook refuses a push whose new commits have an author or committer
# email outside the local config's FACTORY_COMMIT_IDENTITIES. Each fixture's
# scripts/factory-config.sh is a symlink to this clone's real wrapper, so the
# real reader (bin/factory) reads the fixture config named by FACTORY_CONFIG;
# the fixtures commit as t@users.noreply.github.com, the agent account of that
# config, which gate-check.sh asks for too (#222).
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
HOOK="${HERE}/../.githooks/pre-push"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT

# A session may export git identity variables; they override -c user.email, so
# the fixtures' identities would not be the ones the cases name (#172).
unset GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_AUTHOR_DATE GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL GIT_COMMITTER_DATE
g() { git -c user.name=t -c user.email=t@users.noreply.github.com -c commit.gpgsign=false "$@"; }
cfg() { printf 'FACTORY_REPOS=()\n%s\n' "$1" >"${T}/config"; }
cfg $'FACTORY_AGENT_ACCOUNT=t\nFACTORY_COMMIT_IDENTITIES="t@users.noreply.github.com"'
export FACTORY_CONFIG="${T}/config"
fixture_config() { mkdir -p "$1/scripts"; ln -s "${HERE}/factory-config.sh" "$1/scripts/factory-config.sh"; }
git init -q --bare "${T}/remote.git"
git init -q "${T}/w"; W="${T}/w"
mkdir -p "${W}/.githooks"; cp "${HOOK}" "${W}/.githooks/pre-push" 2>/dev/null; chmod +x "${W}/.githooks/pre-push" 2>/dev/null
fixture_config "${W}"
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
fixture_config "${M}"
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

# ---- #172: only allowed identities may be pushed ------------------------------
A="${T}/a"; git init -q "${A}"; git init -q --bare "${T}/aremote.git"
mkdir -p "${A}/.githooks"; cp "${HOOK}" "${A}/.githooks/pre-push"; chmod +x "${A}/.githooks/pre-push"
fixture_config "${A}"
printf 'ci-local:\n\t@true\n' >"${A}/Makefile"
git -C "${A}" config core.hooksPath .githooks
git -C "${A}" remote add origin "${T}/aremote.git"
gi() { # name email committer-email -- git args (an identity for one commit)
  local n="$1" e="$2" c="$3"; shift 4
  GIT_COMMITTER_NAME=c GIT_COMMITTER_EMAIL="${c}" git -c user.name="${n}" -c user.email="${e}" -c commit.gpgsign=false "$@"
}
pa() { git -C "${A}" push -q origin "HEAD:refs/heads/$1" >"${T}/out" 2>&1; }
ra() { git -C "${T}/aremote.git" rev-parse -q --verify "refs/heads/$1" || echo none; }
cfg 'FACTORY_COMMIT_IDENTITIES="bot@example.invalid Alexis@Example.Invalid"'
gi bot bot@example.invalid bot@example.invalid -- -C "${A}" add -A
gi bot bot@example.invalid bot@example.invalid -- -C "${A}" commit -q -m base
pa base; is "172: allowed author and committer: the push goes through" "$?" 0
is "172: the remote has base" "$(ra base)" "$(git -C "${A}" rev-parse HEAD)"
gi a alexis@example.invalid alexis@example.invalid -- -C "${A}" commit -q --allow-empty -m by-alexis
pa base; is "172: an allowed identity in another case: goes through" "$?" 0
gi t t@example.invalid t@example.invalid -- -C "${A}" commit -q --allow-empty -m "fixture leak"
BAD="$(git -C "${A}" rev-parse --short HEAD)"
pa base; is "172: a t@example.invalid commit: refused" "$?" 1
is "172: the remote didn't get it" "$(ra base)" "$(git -C "${A}" rev-parse HEAD~1)"
grep -q "${BAD}.*t@example.invalid.*fixture leak" "${T}/out"; is "172: the refusal names the commit, its author and subject" "$?" 0
pa other; is "172: the same commit on a new branch: refused" "$?" 1
is "172: the remote has no new branch" "$(ra other)" none
git -C "${A}" reset -q --hard HEAD~1
gi bot bot@example.invalid t@example.invalid -- -C "${A}" commit -q --allow-empty -m "bad committer"
pa base; is "172: an allowed author with a committer outside the list: refused" "$?" 1
grep -q 'committer t@example.invalid' "${T}/out"; is "172: the refusal names the committer" "$?" 0
git -C "${A}" reset -q --hard HEAD~1
# Review attempt 1, F1: an empty email is never allowed, and each field is read
# from its own column, even when one is empty. Each case pushes a new branch,
# so a wrongly accepted push can't move base under the cases after it.
GIT_AUTHOR_NAME=e GIT_AUTHOR_EMAIL='' GIT_COMMITTER_NAME=c GIT_COMMITTER_EMAIL='' git -C "${A}" -c commit.gpgsign=false commit -q --allow-empty --allow-empty-message -m ''
pa f1a; is "172 F1: empty author and committer, empty subject: refused" "$?" 1
git -C "${A}" reset -q --hard HEAD~1
GIT_AUTHOR_NAME=e GIT_AUTHOR_EMAIL='' GIT_COMMITTER_NAME=c GIT_COMMITTER_EMAIL='' git -C "${A}" -c commit.gpgsign=false commit -q --allow-empty -m 'bot@example.invalid'
pa f1b; is "172 F1: empty emails, subject an allowed address: refused" "$?" 1
git -C "${A}" reset -q --hard HEAD~1
GIT_AUTHOR_NAME=e GIT_AUTHOR_EMAIL='' GIT_COMMITTER_NAME=c GIT_COMMITTER_EMAIL=bot@example.invalid git -C "${A}" -c commit.gpgsign=false commit -q --allow-empty -m 'empty author'
pa f1c; is "172 F1: empty author, allowed committer: refused" "$?" 1
grep -q "author <none> committer bot@example.invalid 'empty author'" "${T}/out"; is "172 F1: the refusal reads each field from its own column" "$?" 0
git -C "${A}" reset -q --hard HEAD~1
cfg ''
gi bot bot@example.invalid bot@example.invalid -- -C "${A}" commit -q --allow-empty -m "no key"
pa base; is "172: no FACTORY_COMMIT_IDENTITIES in the config: refused" "$?" 1
grep -q 'FACTORY_COMMIT_IDENTITIES' "${T}/out"; is "172: the refusal names the key" "$?" 0
cfg 'FACTORY_COMMIT_IDENTITIES=""'
pa base; is "172: an empty FACTORY_COMMIT_IDENTITIES: refused" "$?" 1
FACTORY_CONFIG="${T}/none" git -C "${A}" push -q origin HEAD:refs/heads/base >"${T}/out" 2>&1
is "172: no config at all: refused" "$?" 1
# Commits the remote already has are not checked again: put a foreign commit on
# the remote with a permissive config, then push a good commit on top of it.
cfg 'FACTORY_COMMIT_IDENTITIES="bot@example.invalid t@example.invalid"'
git -C "${A}" reset -q --hard HEAD~1
gi t t@example.invalid t@example.invalid -- -C "${A}" commit -q --allow-empty -m "old foreign"
pa base; is "172: (setup) the foreign commit reaches the remote while allowed" "$?" 0
cfg 'FACTORY_COMMIT_IDENTITIES="bot@example.invalid"'
gi bot bot@example.invalid bot@example.invalid -- -C "${A}" commit -q --allow-empty -m "new good"
pa base; is "172: a commit already on the remote is not checked again" "$?" 0
pa fresh; is "172: a new branch whose foreign commits the remote already has: goes through" "$?" 0
cfg 'FACTORY_COMMIT_IDENTITIES="t@example.invalid"'

echo "pre-push: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
