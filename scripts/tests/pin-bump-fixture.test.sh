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
untouched() {
  [[ "$(git -C "${D}/cwd" rev-list --count HEAD)" == 1 ]] && git -C "${D}/cwd" diff --cached --quiet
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
# commit refuses a folder under T that isn't its own repo's top level.
child not-toplevel 'git -C "${T}" init -q && mkdir "${T}/sub" && printf x >"${T}/sub/a"; commit "${T}/sub" add; echo AFTER'
expect "commit in a folder that isn't a repo top level"
# commit stops when the commit fails (nothing to commit).
child nothing 'repo a; commit "${r}" again; echo AFTER'
expect "commit with nothing to commit"
# The helpers' happy path: repo sets r under T, on branch work; commit commits.
child happy 'repo a; [[ "${r}" == "${T}"/r1-a ]] || exit 3; printf y >>"${r}/README.md"; commit "${r}" c; git -C "${r}" rev-parse --abbrev-ref HEAD; echo AFTER'
if [[ "$(cat "${D}/rc")" -eq 0 ]] && grep -q '^work$' "${D}/out" && grep -q AFTER "${D}/out" && untouched; then ok
else bad "happy path: rc=$(cat "${D}/rc") out=$(cat "${D}/out") err=$(cat "${D}/err")"; fi

echo "pin-bump-fixture: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
