#!/usr/bin/env bash
# Tests for scripts/pin-bump-report.sh (factory#263): the pin-bump check on a push
# to main, report-only. It always exits 0; a collision, and a check that can't be
# made, is an error annotation and a line in the job's summary. Fixture repos and
# the real bin/factory, as in pin-bump-check.test.sh.
# Usage: scripts/tests/pin-bump-report.test.sh
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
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
ok()  { pass=$((pass+1)); }
bad() { fail=$((fail+1)); echo "FAIL $*"; }
# shellcheck source=scripts/tests/lib/pin-bump-fixture.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/pin-bump-fixture.sh" || exit 2

report() { # repo base head: ${T}/out, ${T}/sum
  : >"${T}/sum"
  GITHUB_STEP_SUMMARY="${T}/sum" "${HERE}/pin-bump-report.sh" --repo "$1" "$2" "$3" >"${T}/out" 2>&1
}
expect() { # name annotations summary-pattern
  local rc=$? n
  n="$(grep -c '^::error title=pin-bump::' "${T}/out")"
  if [[ ${rc} -eq 0 && "${n}" == "$2" ]] && grep -q -e "$3" "${T}/sum"; then ok; else bad "$1: rc=${rc}, annotations=${n} (want $2), summary: $(cat "${T}/sum"); out: $(cat "${T}/out")"; fi
}

# #257 after #258: both bumped 0.1.0 -> 0.2.0, the second merged by hand.
repo collision; run git -C "${r}" checkout -q main
printf '// first\n' >>"${r}/cmd/factory/main.go"; yaml 0.2.0 >"${r}/factory.yaml"; commit "${r}" first
printf '// second\n' >>"${r}/internal/x/x.go"; commit "${r}" second
report "${r}" 'main^' main; expect "a second merge with the same pin" 1 'base 0.2.0, head 0.2.0'
if grep -q '^::error title=pin-bump::.*base 0.2.0, head 0.2.0' "${T}/out"; then ok; else bad "the annotation names both pins: $(cat "${T}/out")"; fi
if grep -q 'internal/x/x.go' "${T}/sum"; then ok; else bad "the summary lists the changed Go file: $(cat "${T}/sum")"; fi
report "${r}" 'main~2' 'main^'; expect "the first merge, bumped" 0 'pin bumped 0.1.0 -> 0.2.0'
printf 'x\n' >>"${r}/README.md"; commit "${r}" docs
report "${r}" 'main^' main; expect "a merge with no Go change" 0 'no Go change'
# A check that can't be made is reported, never silent and never a pass.
report "${r}" 0000000000000000000000000000000000000000 main; expect "no old tip (a new branch)" 1 'could not check'
report "${r}" '' main; expect "an empty base" 1 'could not check'
: >"${T}/sum"; "${HERE}/pin-bump-report.sh" --repo "${r}" 'main^' main >"${T}/out" 2>&1; rc=$?
if [[ ${rc} -eq 0 ]] && grep -q 'no Go change' "${T}/out"; then ok; else bad "no GITHUB_STEP_SUMMARY: rc=${rc}: $(cat "${T}/out")"; fi

# CI runs it on a push to main, and the failing check on pull requests.
CI="${HERE}/../.github/workflows/ci.yaml"
job="$(awk '/^  pin-bump:/{on=1;print;next} on&&/^  [a-z]/{exit} on' "${CI}")"
if grep -q 'run: make pin-bump-report$' <<<"${job}"; then ok; else bad "ci.yaml: the pin-bump job runs make pin-bump-report"; fi
if grep -q 'run: make pin-bump$' <<<"${job}"; then ok; else bad "ci.yaml: the pin-bump job still runs make pin-bump"; fi
if grep -q '^    if:' <<<"${job}"; then bad "ci.yaml: the pin-bump job still skips pushes"; else ok; fi
if [[ "$(grep -A1 'run: make pin-bump$' <<<"${job}"; grep -B8 'run: make pin-bump$' <<<"${job}")" == *"if: github.event_name == 'pull_request'"* ]]; then ok; else bad "ci.yaml: make pin-bump is for pull requests"; fi
# #265: the commits the push job compares, and that a failed build on a push
# leaves the report to say it could not check. step NAME: that step of the job.
step() { awk -v n="      - name: $1" 'index($0,n)==1{on=1;print;next} on&&/^      - /{exit} on' <<<"${job}"; }
has() { if grep -qxF -e "$2" <<<"$1"; then ok; else bad "ci.yaml: $3; the step is: $1"; fi; }
report_step="$(step 'make pin-bump-report')"; install_step="$(step 'make install')"
# shellcheck disable=SC2016  # GitHub's expressions, matched as they are written
{
  has "${report_step}" '          PIN_BUMP_BASE: ${{ github.event.before }}' "the report's base is the push's old tip"
  has "${report_step}" '          PIN_BUMP_HEAD: ${{ github.sha }}' "the report's head is the push's new tip"
  has "${install_step}" "        continue-on-error: \${{ github.event_name == 'push' }}" "a failed make install stops a pull request, not the report on a push"
}

echo "pin-bump-report: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
