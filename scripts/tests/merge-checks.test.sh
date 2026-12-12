#!/usr/bin/env bash
# Tests for scripts/merge-checks.sh (#34): verify passes only once every check
# on the merge commit has finished green. `gh` is stubbed on PATH and serves
# fixture JSON by API path (standards/hooks-and-checks.md: stub the tool, never
# the check). Fixtures follow the #19 case on RMP 170f249 (context E2-E5).
# Usage: scripts/tests/merge-checks.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
mkdir -p "${T}/bin"
# The stub: `gh api [--paginate] PATH`. check-runs -> $FIX/runs[-<call>].json
# (a later call reads runs-2.json, runs-3.json ... when present), statuses ->
# $FIX/statuses.json ([] when absent), issues/N -> $FIX/issue-N.json or a 404.
cat >"${T}/bin/gh" <<'SH'
#!/usr/bin/env bash
[[ "${GH_FAIL:-0}" == 1 ]] && { echo "gh: HTTP 502" >&2; exit 1; }
[[ "$1" == api ]] || { echo "stub: unexpected gh $*" >&2; exit 9; }
shift; path=""; pag=0; for a in "$@"; do case "$a" in --paginate) pag=1 ;; -*) ;; *) path="$a" ;; esac; done
# Strict, so a test can fail when the script drops a parameter (review F2):
# check runs need filter=all and --paginate; statuses need --paginate.
case "${path}" in
  */check-runs*) [[ "${path}" == *filter=all* && ${pag} -eq 1 ]] || { echo "stub: check-runs without filter=all or --paginate: $*" >&2; exit 9; } ;;
  */statuses*) [[ ${pag} -eq 1 ]] || { echo "stub: statuses without --paginate: $*" >&2; exit 9; } ;;
esac
case "${path}" in
  */check-runs*)
    n=$(( $(cat "${FIX}/.calls" 2>/dev/null || echo 0) + 1 )); echo "${n}" >"${FIX}/.calls"
    f="${FIX}/runs.json"; while [[ ${n} -gt 1 ]]; do [[ -f "${FIX}/runs-${n}.json" ]] && { f="${FIX}/runs-${n}.json"; break; }; n=$((n-1)); done
    cat "${f}" ;;
  */statuses*) if [[ -f "${FIX}/statuses.json" ]]; then cat "${FIX}/statuses.json"; else echo '[]'; fi ;;
  */issues/*) n="${path##*/}"; [[ -f "${FIX}/issue-${n}.json" ]] || { echo "gh: Not Found (HTTP 404)" >&2; exit 1; }; cat "${FIX}/issue-${n}.json" ;;
  *) echo "stub: unexpected path ${path}" >&2; exit 9 ;;
esac
SH
chmod +x "${T}/bin/gh"
export PATH="${T}/bin:${PATH}" MERGE_CHECKS_POLL="0 0 0 0"

runs() { # out-file "id|name|status|conclusion[|suite]" ...  -> one check-runs page (suite defaults to 1)
  local out="$1" sep="" r id name st co su; shift
  { printf '{"total_count":%s,"check_runs":[' "$#"
    for r in "$@"; do IFS='|' read -r id name st co su <<<"${r}"
      [[ -n "${co}" ]] && co="\"${co}\"" || co=null
      printf '%s{"id":%s,"name":"%s","status":"%s","conclusion":%s,"completed_at":"2026-11-29T17:%02d:00Z","check_suite":{"id":%s}}' "${sep}" "${id}" "${name}" "${st}" "${co}" "$((id % 60))" "${su:-1}"; sep=","
    done; printf ']}\n'; } >>"${out}"
}
fixture() { FIX="${T}/$1"; mkdir -p "${FIX}"; export FIX; }

pass=0; fail=0
check() { # name want-exit [grep-pattern] -- cmd...
  local name="$1" want="$2" pat="" out rc ok=1; shift 2
  if [[ "$1" != "--" ]]; then pat="$1"; shift; fi; shift
  rm -f "${FIX}/.calls"
  out="$("$@" 2>&1)"; rc=$?
  [[ ${rc} -eq ${want} ]] || ok=0
  [[ -z "${pat}" ]] || grep -q -E -- "${pat}" <<<"${out}" || ok=0
  if [[ ${ok} -eq 1 ]]; then pass=$((pass+1)); printf 'PASS %s (want=%s got=%s)\n' "${name}" "${want}" "${rc}"
  else fail=$((fail+1)); printf 'FAIL %s (want=%s got=%s)\n' "${name}" "${want}" "${rc}"; sed 's/^/       /' <<<"${out}"; fi
}
MC="${HERE}/merge-checks.sh"; R=acme/app; SHA=170f249

# The #19 state at 17:45Z: one check green, the others still running. Must block.
fixture s19; runs "${FIX}/runs.json" "1|shared-scripts|completed|success" "2|gitleaks|completed|success" \
  "3|Unit Tests|in_progress|" "4|Build|in_progress|" "5|Go Lint|in_progress|" "6|CI Passed|queued|"
check "the #19 state (one green, others running): pending, 3"   3 'Unit Tests' -- "${MC}" "${R}" "${SHA}"
check "the #19 state with --wait: still pending at the cap, 3"  3 'pending: .*CI Passed' -- env MERGE_CHECKS_POLL="1 0 1 2" "${MC}" "${R}" "${SHA}" --wait

# --wait returns as soon as everything is green.
fixture later; cp "${T}/s19/runs.json" "${FIX}/runs.json"
runs "${FIX}/runs-2.json" "1|shared-scripts|completed|success" "2|gitleaks|completed|success" \
  "3|Unit Tests|completed|success" "4|Build|completed|success" "5|Go Lint|completed|success" "6|CI Passed|completed|success"
check "--wait: pending, then all green: 0"                       0 -- env MERGE_CHECKS_POLL="1 0 1 30" "${MC}" "${R}" "${SHA}" --wait

# The full history of 170f249 (E3): two failures, then passing re-runs.
fixture e3; runs "${FIX}/runs.json" "1|shared-scripts|completed|success" "2|gitleaks|completed|success" \
  "3|Unit Tests|completed|failure" "4|Build|completed|success" "6|CI Passed|completed|failure" \
  "20|Unit Tests|completed|success" "21|CI Passed|completed|success"
echo '{"number":50,"html_url":"https://github.com/acme/app/issues/50"}' >"${FIX}/issue-50.json"
echo '{"number":51,"html_url":"https://github.com/acme/app/pull/51","pull_request":{"url":"x"}}' >"${FIX}/issue-51.json"
check "failure then a passing re-run: 1, FAILED-THEN-PASSED"     1 'Unit Tests.*FAILED-THEN-PASSED' -- "${MC}" "${R}" "${SHA}"
check "both flakes accepted, citing a tracking issue: 0"         0 'ACCEPTED.*acme/app/issues/50' -- "${MC}" "${R}" "${SHA}" \
  --accept-flaky "Unit Tests=acme/app#50" --accept-flaky "CI Passed=acme/app#50"
check "only one of the two accepted: 1"                          1 'CI Passed.*FAILED-THEN-PASSED' -- "${MC}" "${R}" "${SHA}" --accept-flaky "Unit Tests=acme/app#50"
check "accept citing a pull request: 2"                          2 'pull request' -- "${MC}" "${R}" "${SHA}" --accept-flaky "Unit Tests=acme/app#51" --accept-flaky "CI Passed=acme/app#50"
check "accept citing a missing issue: 2"                         2 -- "${MC}" "${R}" "${SHA}" --accept-flaky "Unit Tests=acme/app#99" --accept-flaky "CI Passed=acme/app#50"
check "accept with a malformed reference: 2"                     2 -- "${MC}" "${R}" "${SHA}" --accept-flaky "Unit Tests=#50"
check "accept a check that never failed: 2"                      2 'Build' -- "${MC}" "${R}" "${SHA}" --accept-flaky "Build=acme/app#50"
# With --wait, a cited check that doesn't exist yet is waited for, not refused.
fixture accwait; runs "${FIX}/runs.json" "1|gitleaks|completed|success"
runs "${FIX}/runs-2.json" "1|gitleaks|completed|success" "3|Unit Tests|completed|failure" "20|Unit Tests|completed|success"
cp "${T}/e3/issue-50.json" "${FIX}/"
check "--wait: a cited check not created yet is waited for: 0"  0 'ACCEPTED' -- env MERGE_CHECKS_POLL="1 0 1 30" "${MC}" "${R}" "${SHA}" --wait --accept-flaky "Unit Tests=acme/app#50"
fixture live; runs "${FIX}/runs.json" "1|Unit Tests|completed|success" "2|Unit Tests|completed|failure"
cp "${T}/e3/issue-50.json" "${FIX}/"
check "accept a check whose latest attempt failed: 2"            2 'Unit Tests' -- "${MC}" "${R}" "${SHA}" --accept-flaky "Unit Tests=acme/app#50"

# Conclusions.
fixture green; runs "${FIX}/runs.json" "1|a|completed|success" "2|b|completed|skipped" "3|c|completed|neutral"
check "success, skipped, neutral: 0"                             0 -- "${MC}" "${R}" "${SHA}"
for co in cancelled timed_out failure action_required stale; do
  fixture "c-${co}"; runs "${FIX}/runs.json" "1|a|completed|success" "2|b|completed|${co}"
  check "one ${co}: 1"                                           1 -- "${MC}" "${R}" "${SHA}"
done
fixture none; runs "${FIX}/runs.json"
check "no check runs yet: pending, 3"                            3 -- "${MC}" "${R}" "${SHA}"
# #44 N3: zero check runs is pending even when commit statuses exist (#34's
# spec: "a commit with no check runs yet is pending, not a pass"); a failed
# status is still a failure.
fixture n3-green; runs "${FIX}/runs.json"; echo '[{"id":7,"context":"ci/legacy","state":"success"}]' >"${FIX}/statuses.json"
check "44 N3: no check runs, one green status: pending, 3"        3 'no check runs yet' -- "${MC}" "${R}" "${SHA}"
fixture n3-fail; runs "${FIX}/runs.json"; echo '[{"id":7,"context":"ci/legacy","state":"failure"}]' >"${FIX}/statuses.json"
check "44 N3: no check runs, one failed status: 1"                1 'ci/legacy' -- "${MC}" "${R}" "${SHA}"

# Commit statuses (D3 a): counted when they exist; none is not "pending".
fixture st-none; runs "${FIX}/runs.json" "1|a|completed|success"; echo '[]' >"${FIX}/statuses.json"
check "no statuses next to green runs: 0"                        0 -- "${MC}" "${R}" "${SHA}"
fixture st-fail; runs "${FIX}/runs.json" "1|a|completed|success"; echo '[{"id":7,"context":"ci/legacy","state":"failure"}]' >"${FIX}/statuses.json"
check "one commit status failure: 1"                             1 'ci/legacy' -- "${MC}" "${R}" "${SHA}"
fixture st-pend; runs "${FIX}/runs.json" "1|a|completed|success"; echo '[{"id":7,"context":"ci/legacy","state":"pending"}]' >"${FIX}/statuses.json"
check "one commit status pending: 3"                             3 -- "${MC}" "${R}" "${SHA}"
fixture st-redo; runs "${FIX}/runs.json" "1|a|completed|success"; echo '[{"id":9,"context":"ci/legacy","state":"success"},{"id":7,"context":"ci/legacy","state":"error"}]' >"${FIX}/statuses.json"
check "a status error, then success: 1, FAILED-THEN-PASSED"      1 'ci/legacy.*FAILED-THEN-PASSED' -- "${MC}" "${R}" "${SHA}"

# Pagination: a failing run on the second page is read.
fixture pages; runs "${FIX}/runs.json" "1|a|completed|success"; runs "${FIX}/runs.json" "2|b|completed|failure"
check "a failure on page two: 1"                                 1 '^b' -- "${MC}" "${R}" "${SHA}"

# Review F1: a check is its suite plus its name. Two workflows can each have a
# job with the same name; one must not mask the other.
fixture f1pend; runs "${FIX}/runs.json" "2|test|completed|success|1" "1|test|in_progress||2"
check "same name, other suite still running: pending, 3"         3 -- "${MC}" "${R}" "${SHA}"
fixture f1fail; runs "${FIX}/runs.json" "1|test|completed|failure|1" "5|test|completed|success|1" "3|test|completed|failure|2"
cp "${T}/e3/issue-50.json" "${FIX}/"
check "same name: a re-run pass in one suite, a failure in another: 1" 1 'FAILED[[:space:]]' -- "${MC}" "${R}" "${SHA}"
check "accepting that name accepts only the re-run, not the failure: 1" 1 'FAILED[[:space:]]' -- "${MC}" "${R}" "${SHA}" --accept-flaky "test=acme/app#50"
# The every-attempt rule spans attempts in one suite (a re-run shares the suite).
fixture f1rerun; runs "${FIX}/runs.json" "1|test|completed|failure|7" "9|test|completed|success|7"
check "failure and re-run in one suite: FAILED-THEN-PASSED, 1"   1 'FAILED-THEN-PASSED' -- "${MC}" "${R}" "${SHA}"

# Review N4: the output shows each check's completed_at.
fixture n4; runs "${FIX}/runs.json" "1|a|completed|success"
check "the output carries completed_at"                          0 '2026-11-29T17:01:00Z' -- "${MC}" "${R}" "${SHA}"

# Review N1: an accepted check still pending when --wait stops is pending (3), not an error.
fixture n1; runs "${FIX}/runs.json" "1|gitleaks|completed|success" "2|Unit Tests|in_progress|"
cp "${T}/e3/issue-50.json" "${FIX}/"
check "--wait, an accepted check still pending at the cap: 3"    3 -- env MERGE_CHECKS_POLL="1 0 1 2" "${MC}" "${R}" "${SHA}" --wait --accept-flaky "Unit Tests=acme/app#50"

# Review attempt 2, I1: a cited check that never appears is never a pass.
fixture i1; runs "${FIX}/runs.json" "1|gitleaks|completed|success"
cp "${T}/e3/issue-50.json" "${FIX}/"
check "--wait, a cited check that never appears: pending, 3"     3 'pending: Unit Testz' -- env MERGE_CHECKS_POLL="1 0 1 2" "${MC}" "${R}" "${SHA}" --wait --accept-flaky "Unit Testz=acme/app#50"
# ... and --wait keeps waiting for it while everything else is green.
fixture i1late; runs "${FIX}/runs.json" "1|gitleaks|completed|success"
runs "${FIX}/runs-3.json" "1|gitleaks|completed|success" "3|Unit Testz|completed|failure" "20|Unit Testz|completed|success"
cp "${T}/e3/issue-50.json" "${FIX}/"
check "--wait, a cited check created on a later poll: 0, ACCEPTED" 0 'ACCEPTED' -- env MERGE_CHECKS_POLL="1 0 1 30" "${MC}" "${R}" "${SHA}" --wait --accept-flaky "Unit Testz=acme/app#50"
fixture i1; runs "${FIX}/runs.json" "1|gitleaks|completed|success"
cp "${T}/e3/issue-50.json" "${FIX}/"
check "one read, a cited check that never appears: 2"            2 'Unit Testz' -- "${MC}" "${R}" "${SHA}" --accept-flaky "Unit Testz=acme/app#50"

# Review F2: the tests can fail. A copy of the script without filter=all, or
# without --paginate, is refused by the stub.
fixture f2; cp "${T}/e3/runs.json" "${FIX}/runs.json"
sed 's/filter=all&//' "${MC}" >"${T}/mc-nofilter.sh"; sed 's/--paginate //g' "${MC}" >"${T}/mc-nopage.sh"; chmod +x "${T}/mc-nofilter.sh" "${T}/mc-nopage.sh"
check "mutant without filter=all: fails (2)"                     2 -- "${T}/mc-nofilter.sh" "${R}" "${SHA}"
check "mutant without --paginate: fails (2)"                     2 -- "${T}/mc-nopage.sh" "${R}" "${SHA}"

# Fails closed.
fixture err; runs "${FIX}/runs.json" "1|a|completed|success"
check "gh fails: 2"                                              2 -- env GH_FAIL=1 "${MC}" "${R}" "${SHA}"
check "no SHA: usage, 2"                                         2 -- "${MC}" "${R}"
check "bad repo: usage, 2"                                       2 -- "${MC}" app "${SHA}"
check "unknown option: usage, 2"                                 2 -- "${MC}" "${R}" "${SHA}" --nope

echo "merge-checks: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
