#!/usr/bin/env bash
# Tests for scripts/mktemp-check.sh (#68): the temp command only inside the
# helper scripts/lib/tmp.sh, and the helper never inside $( ), backticks or a
# pipeline (Alexis, 2026-11-29, D2). Fixture repos only: each must-fail case
# alone in a repo with a valid helper, then all must-pass cases together, then
# this repo. The temp command's name is built, never written whole, so this
# file passes the check it tests. Usage: scripts/tests/mktemp-check.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
ROOT="$(cd "${HERE}/.." && pwd -P)"
# shellcheck source=/dev/null  # scripts/lib/tmp.sh, a dynamic path (as in factory-config.sh)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T; trap 'rm -rf "${T}"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
MK="mk""temp" TD="tmp_""dir" TF="tmp_""file"
pass=0; fail=0
ok()  { pass=$((pass+1)); }
bad() { fail=$((fail+1)); echo "FAIL $*"; }

n=0
repo() { # name: a fixture repo with the helper; prints its path
  n=$((n+1)); local r="${T}/r${n}-$1"
  mkdir -p "${r}/scripts/lib"; git -C "${r}" init -q
# shellcheck disable=SC2016  # shell text written literally into the fixture
  printf '# shellcheck shell=bash\nx="$(%s -d)"\n' "${MK}" >"${r}/scripts/lib/tmp.sh"
  printf '%s' "${r}"
}
add() { # repo file content
  mkdir -p "$(dirname "$1/$2")"; printf '%s\n' "$3" >"$1/$2"; git -C "$1" add -A
}
check() { "${HERE}/mktemp-check.sh" --root "$1" >"${T}/out" 2>&1; }

# Must fail: one case per repo.
must_fail() { # name content
  local r; r="$(repo "$1")"; add "${r}" scripts/x.sh "$(printf '#!/usr/bin/env bash\n%s' "$2")"
  check "${r}"; rc=$?
  if [[ ${rc} -eq 1 ]] && grep -q 'scripts/x.sh:2' "${T}/out"; then ok; else bad "must fail: $1 (rc=${rc}): $(cat "${T}/out")"; fi
}
must_fail nested    "T=\"\$(cd \"\$(${MK} -d)\" && pwd -P)\""
must_fail bare      "T=\"\$(${MK} -d)\""
must_fail file      "f=\"\$(${MK})\" || exit 2"
must_fail helper-cs "T=\"\$(${TD} T)\""
must_fail helper-bt "T=\`${TF} T\`"
must_fail helper-pipe-in  "echo x | ${TD} T"
must_fail helper-pipe-out "${TF} F | cat"

# A sh script is a shell file too.
r="$(repo sh)"; add "${r}" bin/y "$(printf '#!/bin/sh\n%s -d' "${MK}")"
if check "${r}"; [[ $? -eq 1 ]]; then ok; else bad "must fail: a #!/bin/sh file: $(cat "${T}/out")"; fi

# Must pass, all in one repo: comments, the helper itself, plain helper calls,
# a non-shell file, and the word inside another word.
r="$(repo pass)"
# shellcheck disable=SC2016  # shell text written literally into the fixture
add "${r}" scripts/a.sh "$(printf '#!/usr/bin/env bash\n# %s is only in the helper\n. "${BASH_SOURCE%%/*}/lib/tmp.sh" || exit 2\ntmp_dir T; trap '"'"'rm -rf "${T}"'"'"' EXIT\ntmp_file F "${T}"   # a %s file\necho done || true' "${MK}" "${MK}")"
add "${r}" docs/notes.md "Call ${MK} -d."
add "${r}" scripts/b.sh "$(printf '#!/usr/bin/env bash\necho "my%sfile"' "${MK}")"
if check "${r}"; rc=$?; [[ ${rc} -eq 0 ]]; then ok; else bad "must pass (rc=${rc}): $(cat "${T}/out")"; fi

# Usage, and a root that isn't a repo.
if "${HERE}/mktemp-check.sh" --bogus >/dev/null 2>&1; [[ $? -eq 2 ]]; then ok; else bad "usage error is not exit 2"; fi
if mkdir -p "${T}/norepo"; "${HERE}/mktemp-check.sh" --root "${T}/norepo" >/dev/null 2>&1; [[ $? -eq 2 ]]; then ok; else bad "a root that isn't a repo is not exit 2"; fi

# This repo passes.
"${HERE}/mktemp-check.sh" --root "${ROOT}" >"${T}/out" 2>&1; rc=$?
if [[ ${rc} -eq 0 ]]; then ok; else bad "this repo (rc=${rc}): $(head -n 5 "${T}/out")"; fi

echo "mktemp-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
