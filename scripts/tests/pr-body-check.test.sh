#!/usr/bin/env bash
# scripts/pr-body-check.sh (#294): the wrapper reaches `factory pr-body` and
# keeps its exit codes. The rules themselves are tested in internal/prbody.
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
S="${HERE}/.."
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
pass=0; fail=0
is() { if [[ "$2" == "$3" ]]; then pass=$((pass+1)); else echo "FAIL $1 (got '$2', want '$3')"; fail=$((fail+1)); fi; }
has() { if grep -qF -- "$2" "$3"; then pass=$((pass+1)); else echo "FAIL $1 (no '$2')"; fail=$((fail+1)); fi; }

printf -- '- One #1\n' >"${T}/good"
printf -- '- One #1\n- Two\n' >"${T}/bad"
"${S}/pr-body-check.sh" "${T}/good" >"${T}/out" 2>&1; is "a linked body" "$?" 0
"${S}/pr-body-check.sh" "${T}/bad" >"${T}/out" 2>&1; is "an unlinked claim" "$?" 1
has "an unlinked claim: its line" "line 2: " "${T}/out"
"${S}/pr-body-check.sh" - <"${T}/bad" >"${T}/out" 2>&1; is "from stdin" "$?" 1
"${S}/pr-body-check.sh" "${T}/none" >"${T}/out" 2>&1; is "no such file" "$?" 2
"${S}/pr-body-check.sh" >"${T}/out" 2>&1; is "no argument" "$?" 2
ln -s "$(cd "${S}" && pwd -P)/pr-body-check.sh" "${T}/link"
"${T}/link" "${T}/bad" >"${T}/out" 2>&1; is "through a link" "$?" 1

echo "pr-body-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
