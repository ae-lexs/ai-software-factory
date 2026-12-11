#!/usr/bin/env bash
# shellcheck disable=SC2016  # file-wide: each case's script reaches the child bash literally
# Tests for the pin-bump suite's fixture helpers, scripts/tests/lib/pin-bump-fixture.sh
# (#167 review attempt 2 F1): a helper stops the suite on any failed step, and
# never writes or commits outside the suite's temp folder T. Each case runs the
# helpers in a child bash with its own T, and asserts what ran after them and
# what changed outside T. Usage: scripts/tests/pin-bump-fixture.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
LIB="${HERE}/lib/pin-bump-fixture.sh"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir W
trap 'rm -rf "${W}"' EXIT
# Clear the caller's git environment before any git runs (#167 review attempt 3
# F1): GIT_DIR, GIT_WORK_TREE, GIT_INDEX_FILE and every other GIT_* variable
# (GIT_CONFIG_COUNT and GIT_CONFIG_PARAMETERS included), so a hook's GIT_DIR
# can't point the fixtures' git at another repo. The suite then sets its own.
names="$(compgen -e)" || { echo "pin-bump-fixture: can't list the environment" >&2; exit 2; }
while IFS= read -r v; do
  if [[ "${v}" == GIT_* ]]; then unset "${v}" || exit 2; fi
done <<<"${names}"
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.invalid GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.invalid
pass=0; fail=0
ok()  { pass=$((pass+1)); }
bad() { fail=$((fail+1)); echo "FAIL $*"; }

c=0
# child NAME SCRIPT: run SCRIPT in a bash that has sourced the helpers, with
# T=${W}/cNAME/t and its working folder ${W}/cNAME/cwd, a git repo with one
# commit (the "real checkout" a stray write would land in). Sets D to ${W}/cNAME;
# rc in ${D}/rc, stdout in ${D}/out, stderr in ${D}/err.
child() {
  c=$((c+1)); D="${W}/c${c}-$1"
  mkdir "${D}" "${D}/t" "${D}/cwd" || { bad "$1: setup"; return 1; }
  if ! { git -C "${D}/cwd" init -q -b main && printf 'x\n' >"${D}/cwd/f" && git -C "${D}/cwd" add f && git -C "${D}/cwd" commit -q -m one; }; then
    bad "$1: setup"; return 1
  fi
  ( cd "${D}/cwd" && T="${D}/t" LIB="${LIB}" bash -c 'set -uo pipefail; . "${LIB}" || exit 9; '"$2" ) >"${D}/out" 2>"${D}/err"
  echo $? >"${D}/rc"
}
# untouched: the child's cwd repo still has its one commit and nothing staged
# (a case may write a file there as its setup; a stray add or commit is the harm).
# Its refs are still main alone, and HEAD is still on it (#167 review attempt 3
# F1: a redirected git checked out a branch work there).
untouched() {
  [[ "$(git -C "${D}/cwd" rev-list --count HEAD)" == 1 ]] && git -C "${D}/cwd" diff --cached --quiet \
    && [[ "$(git -C "${D}/cwd" for-each-ref --format='%(refname)')" == refs/heads/main ]] \
    && [[ "$(git -C "${D}/cwd" symbolic-ref HEAD)" == refs/heads/main ]]
}
expect() { # name: the child stopped (rc != 0), printed no AFTER, left cwd untouched
  local rc; rc="$(cat "${D}/rc")"
  if [[ ${rc} -ne 0 ]] && ! grep -q AFTER "${D}/out" && untouched; then ok
  else bad "$1: rc=${rc} out=$(cat "${D}/out") err=$(cat "${D}/err") cwd=$(git -C "${D}/cwd" status --porcelain | head -3)"; fi
}

# repo on a name already used under T stops, before writing anything.
child collision 'mkdir -p "${T}/r1-a"; repo a; echo AFTER'
expect "repo on an existing path"
# repo stops on a failed git step (a git shim that fails commit), and prints no path.
mkdir -p "${W}/shim" && printf '#!/bin/sh\nfor a; do [ "$a" = commit ] && exit 1; done\nexec %s "$@"\n' "$(command -v git)" >"${W}/shim/git" && chmod +x "${W}/shim/git"
child failed-step 'PATH="'"${W}"'/shim:${PATH}"; repo a; echo AFTER'
expect "repo after a failed git step"
# A repo name holding a / is refused (it could leave T).
child slash-name 'repo ../../cwd; echo AFTER'
expect "repo with a / in the name"
# commit refuses a relative path: the attempt-2 junk was git output read as one.
child relative 'mkdir -p "On branch work" && printf x >"On branch work/a.go"; commit "On branch work" add; echo AFTER'
expect "commit on a relative path"
# commit refuses a repo outside T, even an absolute one.
child outside 'printf y >>f; commit "${PWD}" add; echo AFTER'
expect "commit outside T"
# commit refuses a symlink under T to a repo outside it (#167 attempt 4, path resolution).
child symlink-out 'ln -s "${PWD}" "${T}/link" && printf y >>f; commit "${T}/link" add; echo AFTER'
expect "commit through a symlink out of T"
# commit refuses a .. path that leaves T.
child dotdot 'printf y >>f; commit "${T}/../cwd" add; echo AFTER'
expect "commit on a .. path out of T"
# commit refuses a folder under T that isn't its own repo's top level.
child not-toplevel 'git -C "${T}" init -q && mkdir "${T}/sub" && printf x >"${T}/sub/a"; commit "${T}/sub" add; echo AFTER'
expect "commit in a folder that isn't a repo top level"
# commit stops when the commit fails (nothing to commit).
child nothing 'repo a; commit "${r}" again; echo AFTER'
expect "commit with nothing to commit"
# envstop VAR: the last child stopped on the environment check, naming VAR.
envstop() {
  if grep -q "STOPPED. $1 is set" "${D}/err"; then ok; else bad "$1: not stopped by the environment check: $(cat "${D}/err")"; fi
}
# A caller's git environment never reaches git (#167 review attempt 3 F1). Each
# variable points git at the child's cwd repo (the victim): its .git, its work
# tree, its index, its objects, or core.worktree through GIT_CONFIG_COUNT. The
# helpers stop before git runs, and the victim is untouched.
for e in 'GIT_DIR="${PWD}/.git"' 'GIT_WORK_TREE="${PWD}"' 'GIT_INDEX_FILE="${PWD}/.git/index"' \
  'GIT_OBJECT_DIRECTORY="${PWD}/.git/objects"' 'GIT_COMMON_DIR="${PWD}/.git"' \
  'GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.worktree GIT_CONFIG_VALUE_0="${PWD}"'; do
  child "env-${e%%=*}" "export ${e}; repo a; printf y >>\"\${r}/README.md\"; commit \"\${r}\" c; echo AFTER"
  expect "repo and commit with ${e%%=*} set"
  envstop "${e%%=*}"
done
# The variable set after the fixture repo exists (the review's reproduction): commit stops.
child env-after-repo 'repo a; export GIT_DIR="${PWD}/.git"; printf y >>"${r}/README.md"; commit "${r}" c; echo AFTER'
expect "commit with GIT_DIR set after repo"
envstop GIT_DIR
child env-stage-blob 'repo a; export GIT_INDEX_FILE="${PWD}/.git/index"; stage_blob "${r}" internal/x/e.go; echo AFTER'
expect "stage_blob with GIT_INDEX_FILE set"
envstop GIT_INDEX_FILE
# An unknown GIT_* variable stops too (an allow-list, K1), and so does
# GIT_CONFIG_GLOBAL other than /dev/null.
child env-unknown 'export GIT_NOT_A_REAL_VAR=1; repo a; echo AFTER'
expect "repo with an unknown GIT_* variable set"
envstop GIT_NOT_A_REAL_VAR
child env-global 'export GIT_CONFIG_GLOBAL="${PWD}/f"; repo a; echo AFTER'
expect "repo with GIT_CONFIG_GLOBAL not /dev/null"
if grep -q 'GIT_CONFIG_GLOBAL is not /dev/null' "${D}/err"; then ok; else bad "GIT_CONFIG_GLOBAL message: $(cat "${D}/err")"; fi

# The helpers' happy path: repo sets r under T, on branch work; commit commits.
child happy 'repo a; [[ "${r}" == "${T}"/r1-a ]] || exit 3; printf y >>"${r}/README.md"; commit "${r}" c; git -C "${r}" rev-parse --abbrev-ref HEAD; echo AFTER'
if [[ "$(cat "${D}/rc")" -eq 0 ]] && grep -q '^work$' "${D}/out" && grep -q AFTER "${D}/out" && untouched; then ok
else bad "happy path: rc=$(cat "${D}/rc") out=$(cat "${D}/out") err=$(cat "${D}/err")"; fi

echo "pin-bump-fixture: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
