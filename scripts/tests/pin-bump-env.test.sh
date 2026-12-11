#!/usr/bin/env bash
# The pin-bump suites under a caller's git environment (#167 review attempt 3
# F1): a git hook in a worktree exports GIT_DIR, and git follows it whatever
# folder `git -C` names. Each suite runs with GIT_DIR (alone, then with
# GIT_WORK_TREE, GIT_INDEX_FILE and core.worktree through GIT_CONFIG_COUNT)
# pointed at a scratch victim repo. Each run must pass, and leave every file
# under the victim's .git and work tree byte for byte as it was.
# Usage: scripts/tests/pin-bump-env.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir W
trap 'rm -rf "${W}"' EXIT
# This suite's own git runs with the caller's git environment cleared, as the
# suites under test do.
names="$(compgen -e)" || { echo "pin-bump-env: can't list the environment" >&2; exit 2; }
while IFS= read -r v; do
  if [[ "${v}" == GIT_* ]]; then unset "${v}" || exit 2; fi
done <<<"${names}"
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
pass=0; fail=0
ok()  { pass=$((pass+1)); }
bad() { fail=$((fail+1)); echo "FAIL $*"; }

V="${W}/victim"
if ! { mkdir "${V}" && git -C "${V}" init -q -b main && printf 'x\n' >"${V}/f" && git -C "${V}" add f \
  && git -C "${V}" -c user.name=v -c user.email=v@example.invalid commit -q -m one; }; then
  echo "pin-bump-env: can't build the victim repo" >&2; exit 2
fi
# snap: a checksum of every file under the victim, .git included, sorted by name.
snap() { ( cd "${V}" && find . -type f -print0 | sort -z | xargs -0 cksum ) || echo "snap failed"; }
before="$(snap)"

for s in pin-bump-check pin-bump-fixture; do
  for set in gitdir all; do
    if [[ "${set}" == gitdir ]]; then
      GIT_DIR="${V}/.git" "${HERE}/${s}.test.sh" >"${W}/out" 2>&1
    else
      GIT_DIR="${V}/.git" GIT_WORK_TREE="${V}" GIT_INDEX_FILE="${V}/.git/index" \
        GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.worktree GIT_CONFIG_VALUE_0="${V}" \
        "${HERE}/${s}.test.sh" >"${W}/out" 2>&1
    fi
    rc=$?
    if [[ ${rc} -eq 0 && "$(snap)" == "${before}" ]]; then ok
    else bad "${s} with ${set}: rc=${rc}, victim changed: $([[ "$(snap)" == "${before}" ]] && echo no || echo yes); $(tail -5 "${W}/out")"; fi
  done
done

echo "pin-bump-env: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
