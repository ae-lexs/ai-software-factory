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
# $FIX/statuses.json ([] when absent), issues/N -> $FIX/issue-N.json or a 404,
# actions/jobs/N -> $FIX/job-N.json or a 404 (JOB_FAIL=1: a 502 for jobs only;
# each job read is logged to $FIX/.jobs, #200), actions/runs?check_suite_id=N ->
# $FIX/suite-N.json or a 404 (SUITE_FAIL=1: a 502; logged to $FIX/.suites, #301).
cat >"${T}/bin/gh" <<'SH'
#!/usr/bin/env bash
[[ "${GH_FAIL:-0}" == 1 ]] && { echo "gh: HTTP 502" >&2; exit 1; }
[[ "$1" == api ]] || { echo "stub: unexpected gh $*" >&2; exit 9; }
shift; path=""; pag=0; for a in "$@"; do case "$a" in --paginate) pag=1 ;; -*) ;; *) path="$a" ;; esac; done
# Strict, so a test can fail when the script drops a parameter (review F2):
# check runs need filter=all and --paginate; statuses need --paginate.
case "${path}" in
  */check-runs*) [[ "${path}" == *filter=all* && ${pag} -eq 1 ]] || { echo "stub: check-runs without filter=all or --paginate: $*" >&2; exit 9; } ;;
  */compare/*) [[ "${path}" == */compare/main...* && ${pag} -eq 1 ]] || { echo "stub: compare without main... or --paginate: $*" >&2; exit 9; } ;;
  */statuses*) [[ ${pag} -eq 1 ]] || { echo "stub: statuses without --paginate: $*" >&2; exit 9; } ;;
esac
case "${path}" in
  */check-runs*)
    n=$(( $(cat "${FIX}/.calls" 2>/dev/null || echo 0) + 1 )); echo "${n}" >"${FIX}/.calls"
    f="${FIX}/runs.json"; while [[ ${n} -gt 1 ]]; do [[ -f "${FIX}/runs-${n}.json" ]] && { f="${FIX}/runs-${n}.json"; break; }; n=$((n-1)); done
    cat "${f}" ;;
  */statuses*) if [[ -f "${FIX}/statuses.json" ]]; then cat "${FIX}/statuses.json"; else echo '[]'; fi ;;
  */compare/*) [[ "${COMPARE_FAIL:-0}" == 1 ]] && { echo "gh: HTTP 502" >&2; exit 1; }
    if [[ -f "${FIX}/compare.json" ]]; then cat "${FIX}/compare.json"; else echo '{"total_commits":0,"commits":[]}'; fi ;;
  */actions/jobs/*) n="${path##*/}"; echo "${n}" >>"${FIX}/.jobs"
    [[ "${JOB_FAIL:-0}" == 1 ]] && { echo "gh: HTTP 502" >&2; exit 1; }
    [[ -f "${FIX}/job-${n}.json" ]] || { echo "gh: Not Found (HTTP 404)" >&2; exit 1; }; cat "${FIX}/job-${n}.json" ;;
  */actions/runs\?check_suite_id=*) n="${path#*check_suite_id=}"; n="${n%%&*}"; echo "${n}" >>"${FIX}/.suites"
    [[ "${SUITE_FAIL:-0}" == 1 ]] && { echo "gh: HTTP 502" >&2; exit 1; }
    [[ -f "${FIX}/suite-${n}.json" ]] || { echo "gh: Not Found (HTTP 404)" >&2; exit 1; }; cat "${FIX}/suite-${n}.json" ;;
  */issues/*) n="${path##*/}"; [[ -f "${FIX}/issue-${n}.json" ]] || { echo "gh: Not Found (HTTP 404)" >&2; exit 1; }; cat "${FIX}/issue-${n}.json" ;;
  *) echo "stub: unexpected path ${path}" >&2; exit 9 ;;
esac
SH
chmod +x "${T}/bin/gh"
# The agent account the commit check reads (#222), in a fixture config.
printf 'FACTORY_REPOS=()\nFACTORY_AGENT_ACCOUNT=acme-bot\nFACTORY_COMMIT_IDENTITIES="12+acme-bot@users.noreply.github.com person@example.invalid"\n' >"${T}/config"
export FACTORY_CONFIG="${T}/config"
export PATH="${T}/bin:${PATH}" MERGE_CHECKS_POLL="0 0 0 0"

runs() { # out-file "id|name|status|conclusion[|suite[|app slug]]" ...  -> one check-runs page (suite defaults to 1; no app when unset)
  local out="$1" sep="" r id name st co su app; shift
  { printf '{"total_count":%s,"check_runs":[' "$#"
    for r in "$@"; do IFS='|' read -r id name st co su app <<<"${r}"
      [[ -n "${co}" ]] && co="\"${co}\"" || co=null
      [[ -n "${app}" ]] && app=",\"app\":{\"slug\":\"${app}\"}" || app=""
      printf '%s{"id":%s,"name":"%s","status":"%s","conclusion":%s,"completed_at":"2026-11-29T17:%02d:00Z","check_suite":{"id":%s}%s}' "${sep}" "${id}" "${name}" "${st}" "${co}" "$((id % 60))" "${su:-1}" "${app}"; sep=","
    done; printf ']}\n'; } >>"${out}"
}
fixture() { FIX="${T}/$1"; mkdir -p "${FIX}"; export FIX; }

pass=0; fail=0
check() { # name want-exit [grep-pattern] -- cmd...
  local name="$1" want="$2" pat="" out rc ok=1; shift 2
  if [[ "$1" != "--" ]]; then pat="$1"; shift; fi; shift
  rm -f "${FIX}/.calls" "${FIX}/.jobs" "${FIX}/.suites"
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

# #200: a GitHub Actions job cancelled in the runner queue (no runner, 0 steps)
# is capacity, not a failure. A check whose every earlier failed attempt is
# capacity, and whose latest attempt passed, reads passed with a note. The four
# recorded cases use their real job ids (gap candidate 5).
job() { # dir id conclusion runner steps -> $dir/job-<id>.json ("null" runner: JSON null)
  local r st="" i
  [[ "$4" == null ]] && r=null || r="\"$4\""
  for ((i = 1; i <= $5; i++)); do st="${st:+${st},}{\"name\":\"step ${i}\",\"number\":${i}}"; done
  printf '{"id":%s,"run_attempt":1,"conclusion":"%s","runner_name":%s,"steps":[%s]}\n' "$2" "$3" "${r}" "${st}" >"$1/job-$2.json"
}
GA=github-actions
OTHERS=("1|gitleaks|completed|success|9|${GA}" "2|go|completed|success|9|${GA}" "3|lint|completed|success|9|${GA}"
  "4|pin-bump|completed|skipped|9|${GA}" "5|test-linux|completed|success|9|${GA}")
# b0faa7d (#102): two queue cancels, then a pass.
fixture c200-b0faa7d
runs "${FIX}/runs.json" "${OTHERS[@]}" "150061036257|test-macos|completed|cancelled|9|${GA}" \
  "150087135943|test-macos|completed|cancelled|9|${GA}" "150953376024|test-macos|completed|success|9|${GA}"
job "${FIX}" 150061036257 cancelled "" 0; job "${FIX}" 150087135943 cancelled "" 0
check "200 b0faa7d: two queue cancels, then a pass: 0"            0 'test-macos[[:space:]]passed.*150061036257.*150087135943' -- "${MC}" "${R}" "${SHA}"
check "200 b0faa7d: the summary names the capacity check"        0 '6 passed.*capacity: test-macos' -- "${MC}" "${R}" "${SHA}"
# 02da221 (#167): one queue cancel (runner_name null), then a pass.
fixture c200-02da221
runs "${FIX}/runs.json" "${OTHERS[@]}" "150087890423|test-macos|completed|cancelled|9|${GA}" "150953379469|test-macos|completed|success|9|${GA}"
job "${FIX}" 150087890423 cancelled null 0
check "200 02da221: one queue cancel (runner null), then a pass: 0" 0 'test-macos[[:space:]]passed.*150087890423' -- "${MC}" "${R}" "${SHA}"
# eb01656 (#177).
fixture c200-eb01656
runs "${FIX}/runs.json" "${OTHERS[@]}" "150182566705|test-macos|completed|cancelled|9|${GA}" "150202438638|test-macos|completed|success|9|${GA}"
job "${FIX}" 150182566705 cancelled "" 0
check "200 eb01656: one queue cancel, then a pass: 0"             0 'test-macos[[:space:]]passed.*150182566705' -- "${MC}" "${R}" "${SHA}"
check "200 eb01656: under --wait too: 0"                          0 'test-macos[[:space:]]passed' -- env MERGE_CHECKS_POLL="1 0 1 30" "${MC}" "${R}" "${SHA}" --wait
# 3851928 (#197).
fixture c200-3851928
runs "${FIX}/runs.json" "${OTHERS[@]}" "151227350567|test-macos|completed|cancelled|9|${GA}" "151245482678|test-macos|completed|success|9|${GA}"
job "${FIX}" 151227350567 cancelled "" 0
check "200 3851928: one queue cancel, then a pass: 0"             0 'test-macos[[:space:]]passed.*151227350567' -- "${MC}" "${R}" "${SHA}"
reads_only_cancelled() { "${MC}" "${R}" "${SHA}" >/dev/null && [[ "$(cat "${FIX}/.jobs")" == 151227350567 ]]; }
check "200 3851928: only the cancelled job is read"               0 -- reads_only_cancelled
cp "${T}/e3/issue-50.json" "${FIX}/"
check "200 3851928: accepting a capacity check: nothing to accept, 2" 2 'nothing to accept' -- "${MC}" "${R}" "${SHA}" --accept-flaky "test-macos=acme/app#50"
# Every other case keeps today's verdict.
fixture c200-fail; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|failure|9|${GA}" "11|test-macos|completed|success|9|${GA}"
job "${FIX}" 10 failure "GitHub Actions 7" 4
check "200: a real failure, then a pass: FAILED-THEN-PASSED, 1"   1 'test-macos[[:space:]]FAILED-THEN-PASSED' -- "${MC}" "${R}" "${SHA}"
fixture c200-runner; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|cancelled|9|${GA}" "11|test-macos|completed|success|9|${GA}"
job "${FIX}" 10 cancelled "GitHub Actions 7" 0
check "200: a cancel with a runner, 0 steps, then a pass: 1"      1 'test-macos[[:space:]]FAILED-THEN-PASSED' -- "${MC}" "${R}" "${SHA}"
fixture c200-steps; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|cancelled|9|${GA}" "11|test-macos|completed|success|9|${GA}"
job "${FIX}" 10 cancelled "GitHub Actions 7" 3
check "200: a cancel after 3 steps ran, then a pass: 1"           1 'test-macos[[:space:]]FAILED-THEN-PASSED' -- "${MC}" "${R}" "${SHA}"
fixture c200-steps-norunner; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|cancelled|9|${GA}" "11|test-macos|completed|success|9|${GA}"
job "${FIX}" 10 cancelled "" 2
check "200: a cancel with no runner but 2 steps, then a pass: 1"  1 'test-macos[[:space:]]FAILED-THEN-PASSED' -- "${MC}" "${R}" "${SHA}"
fixture c200-mixed; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|cancelled|9|${GA}" \
  "11|test-macos|completed|failure|9|${GA}" "12|test-macos|completed|success|9|${GA}"
job "${FIX}" 10 cancelled "" 0; job "${FIX}" 11 failure "GitHub Actions 7" 4
check "200: a queue cancel and a real failure, then a pass: 1"    1 'test-macos[[:space:]]FAILED-THEN-PASSED' -- "${MC}" "${R}" "${SHA}"
fixture c200-notactions; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|cancelled|9|other-ci" "11|test-macos|completed|success|9|other-ci"
check "200: not a GitHub Actions run: FAILED-THEN-PASSED, 1"      1 'test-macos[[:space:]]FAILED-THEN-PASSED' -- "${MC}" "${R}" "${SHA}"
reads_no_job() { local rc=0; "${MC}" "${R}" "${SHA}" >/dev/null || rc=$?; [[ ! -e "${FIX}/.jobs" ]] || return 9; return "${rc}"; }
check "200: not a GitHub Actions run: no job is read"             1 -- reads_no_job
fixture c200-noapp; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|cancelled|9" "11|test-macos|completed|success|9"
check "200: a run with no app: FAILED-THEN-PASSED, 1"             1 'test-macos[[:space:]]FAILED-THEN-PASSED' -- "${MC}" "${R}" "${SHA}"
fixture c200-latest; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|cancelled|9|${GA}"
job "${FIX}" 10 cancelled "" 0
check "200: the latest attempt a queue cancel, no re-run: FAILED, 1" 1 'test-macos[[:space:]]FAILED[[:space:]]' -- "${MC}" "${R}" "${SHA}"
fixture c200-latest2; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|success|9|${GA}" "11|test-macos|completed|cancelled|9|${GA}"
job "${FIX}" 11 cancelled "" 0
check "200: a pass, then a queue-cancelled re-run: FAILED, 1"     1 'test-macos[[:space:]]FAILED[[:space:]]' -- "${MC}" "${R}" "${SHA}"
fixture c200-redo-pend; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|cancelled|9|${GA}" "11|test-macos|queued||9|${GA}"
job "${FIX}" 10 cancelled "" 0
check "200: a queue cancel, its re-run still queued: pending, 3"  3 'pending: test-macos' -- "${MC}" "${R}" "${SHA}"
# Fails closed (K1): a job that can't be read, or isn't in the expected shape, is exit 2, never capacity.
fixture c200-err; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|cancelled|9|${GA}" "11|test-macos|completed|success|9|${GA}"
job "${FIX}" 10 cancelled "" 0
check "200: a job read fails: 2"                                  2 'job 10' -- env JOB_FAIL=1 "${MC}" "${R}" "${SHA}"
rm -f "${FIX}/job-10.json"
check "200: a job not found: 2"                                   2 'job 10' -- "${MC}" "${R}" "${SHA}"
echo '{"id":10,"conclusion":"cancelled","runner_name":""}' >"${FIX}/job-10.json"
check "200: a job with no steps field: 2"                         2 'job 10' -- "${MC}" "${R}" "${SHA}"
echo '{"id":10,"conclusion":"cancelled","runner_name":"","steps":"none"}' >"${FIX}/job-10.json"
check "200: a job whose steps is not a list: 2"                   2 'job 10' -- "${MC}" "${R}" "${SHA}"
echo '{"id":10,"conclusion":"cancelled","steps":[]}' >"${FIX}/job-10.json"
check "200: a job with no runner_name field: 2"                   2 'job 10' -- "${MC}" "${R}" "${SHA}"
echo '{"id":99,"conclusion":"cancelled","runner_name":"","steps":[]}' >"${FIX}/job-10.json"
check "200: a job whose id is another: 2"                         2 'job 10' -- "${MC}" "${R}" "${SHA}"
echo '{"id":10,"conclusion":"success","runner_name":"","steps":[]}' >"${FIX}/job-10.json"
check "200: a job whose conclusion is not cancelled: 2"           2 'job 10' -- "${MC}" "${R}" "${SHA}"
echo 'not json' >"${FIX}/job-10.json"
check "200: a job that is not JSON: 2"                            2 'job 10' -- "${MC}" "${R}" "${SHA}"

# #200 review 1, F1: an empty field must not shift the columns (bash's read
# collapses consecutive tabs), so a real failure, or a failed commit status,
# with an empty completed_at / updated_at never reads as capacity.
fixture c200-f1-run
printf '%s\n' '{"total_count":2,"check_runs":[{"id":10,"name":"t","status":"completed","conclusion":"failure","completed_at":"","check_suite":{"id":1},"app":{"slug":"github-actions"}},{"id":11,"name":"t","status":"completed","conclusion":"success","completed_at":"","check_suite":{"id":1},"app":{"slug":"github-actions"}}]}' >"${FIX}/runs.json"
check "200 F1: a real failure, empty completed_at, then a pass: FAILED-THEN-PASSED, 1" 1 't[[:space:]]FAILED-THEN-PASSED' -- "${MC}" "${R}" "${SHA}"
fixture c200-f1-status; runs "${FIX}/runs.json" "1|a|completed|success"
echo '[{"id":9,"context":"ci/legacy","state":"success","updated_at":""},{"id":7,"context":"ci/legacy","state":"error","updated_at":""}]' >"${FIX}/statuses.json"
check "200 F1: a status error, then success, empty updated_at: 1"   1 'ci/legacy[[:space:]]FAILED-THEN-PASSED' -- "${MC}" "${R}" "${SHA}"
# Review 1, F2: an app that is not an object never drops a check run.
fixture c200-f2-only
printf '%s\n' '{"total_count":2,"check_runs":[{"id":1,"name":"a","status":"completed","conclusion":"success","completed_at":"x","check_suite":{"id":1}},{"id":10,"name":"t","status":"completed","conclusion":"cancelled","completed_at":"x","check_suite":{"id":1},"app":"github-actions"}]}' >"${FIX}/runs.json"
check "200 F2: the only attempt cancelled, app a string: FAILED, 1" 1 't[[:space:]]FAILED[[:space:]]' -- "${MC}" "${R}" "${SHA}"
fixture c200-f2-latest
printf '%s\n' '{"total_count":2,"check_runs":[{"id":10,"name":"t","status":"completed","conclusion":"success","completed_at":"x","check_suite":{"id":1},"app":["github-actions"]},{"id":11,"name":"t","status":"completed","conclusion":"cancelled","completed_at":"x","check_suite":{"id":1},"app":["github-actions"]}]}' >"${FIX}/runs.json"
check "200 F2: a pass, then a cancelled latest attempt, app a list: FAILED, 1" 1 't[[:space:]]FAILED[[:space:]]' -- "${MC}" "${R}" "${SHA}"

# #301: a run cancelled before it started, in a suite of its own, doesn't count
# when a newer run of the same check (workflow and job name) passed.
suite() { # suite-id workflow-id -> $FIX/suite-<id>.json, the workflow run of that suite
  printf '{"total_count":1,"workflow_runs":[{"id":%s0,"workflow_id":%s,"check_suite_id":%s}]}\n' "$1" "$2" "$1" >"${FIX}/suite-$1.json"
}
AC=assignee-check; W=442151277
# RMP#164 at 2fa4931: cancelled, passed, cancelled, passed; four suites.
fixture c301-rmp164
runs "${FIX}/runs.json" "${OTHERS[@]}" "163364468455|${AC}|completed|cancelled|142745772408|${GA}" "163364480521|${AC}|completed|success|142745776137|${GA}" \
  "163364941969|${AC}|completed|cancelled|142746161453|${GA}" "163364953714|${AC}|completed|success|142746166254|${GA}"
job "${FIX}" 163364468455 cancelled "" 0; job "${FIX}" 163364941969 cancelled "" 0
for s in 142745772408 142745776137 142746161453 142746166254; do suite "${s}" "${W}"; done
check "301 RMP#164: cancelled then passed, twice: 0"               0 '9 passed.*0 failed.*superseded: assignee-check' -- "${MC}" "${R}" "${SHA}"
check "301 RMP#164: the first line names its job and the newer suite" 0 'suite 142745772408\)[[:space:]]passed.*163364468455.*newer run' -- "${MC}" "${R}" "${SHA}"
check "301 RMP#164: the second line too"                           0 'suite 142746161453\)[[:space:]]passed.*163364941969.*142746166254' -- "${MC}" "${R}" "${SHA}"
check "301 RMP#164: as a required check, for the merge: 0"         0 -- "${MC}" "${R}" "${SHA}" --require "${AC}" --required-only
two() { # name first-conclusion second-status second-conclusion [second app]: suite 21, then suite 22
  fixture "$1"; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|${AC}|completed|$2|21|${GA}" "11|${AC}|$3|$4|22|${5:-${GA}}"
  job "${FIX}" 10 cancelled "" 0; suite 21 "${W}"; suite 22 "${W}"
}
fixture c301-alone; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|${AC}|completed|cancelled|21|${GA}"; job "${FIX}" 10 cancelled "" 0; suite 21 "${W}"
check "301: cancelled, never run again: FAILED, 1"                 1 "${AC}[[:space:]]FAILED[[:space:]]" -- "${MC}" "${R}" "${SHA}"
fixture c301-older; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|${AC}|completed|success|21|${GA}" "11|${AC}|completed|cancelled|22|${GA}"
job "${FIX}" 11 cancelled "" 0; suite 21 "${W}"; suite 22 "${W}"
check "301: only an older run passed: FAILED, 1"                   1 'suite 22\)[[:space:]]FAILED' -- "${MC}" "${R}" "${SHA}"
two c301-steps cancelled completed success; job "${FIX}" 10 cancelled "GitHub Actions 7" 3
check "301: cancelled after steps ran, a newer run passed: 1"      1 'suite 21\)[[:space:]]FAILED' -- "${MC}" "${R}" "${SHA}"
job "${FIX}" 10 cancelled "" 2
check "301: cancelled with steps and no runner: 1"                 1 'suite 21\)[[:space:]]FAILED' -- "${MC}" "${R}" "${SHA}"
job "${FIX}" 10 cancelled "GitHub Actions 7" 0
check "301: cancelled with a runner and 0 steps: 1"                1 'suite 21\)[[:space:]]FAILED' -- "${MC}" "${R}" "${SHA}"
two c301-fail failure completed success
check "301: a real failure, a newer run passed: 1"                 1 'suite 21\)[[:space:]]FAILED' -- "${MC}" "${R}" "${SHA}"
two c301-newfail cancelled completed failure
check "301: the newer run failed: both FAILED, 1"                  1 '2 failed' -- "${MC}" "${R}" "${SHA}"
two c301-skip cancelled completed skipped
check "301: the newer run was skipped, not passed: 1"              1 'suite 21\)[[:space:]]FAILED' -- "${MC}" "${R}" "${SHA}"
two c301-wf cancelled completed success; suite 22 999
check "301: another workflow's job of that name passed: 1"         1 'suite 21\)[[:space:]]FAILED' -- "${MC}" "${R}" "${SHA}"
two c301-app cancelled completed success other-ci
check "301: another app's check of that name passed: 1"            1 'suite 21\)[[:space:]]FAILED' -- "${MC}" "${R}" "${SHA}"
fixture c301-earlier; runs "${FIX}/runs.json" "${OTHERS[@]}" "9|${AC}|completed|failure|21|${GA}" "10|${AC}|completed|cancelled|21|${GA}" "11|${AC}|completed|success|22|${GA}"
job "${FIX}" 10 cancelled "" 0; suite 21 "${W}"; suite 22 "${W}"
check "301: its earlier attempt really failed: 1"                  1 'suite 21\)[[:space:]]FAILED' -- "${MC}" "${R}" "${SHA}"
# A newer run that hasn't finished holds the gate; --wait doesn't stop on it.
two c301-pend cancelled queued ""
check "301: the newer run is queued: pending, 3"                   3 'suite 21\)[[:space:]]pending.*0 failed|0 failed' -- "${MC}" "${R}" "${SHA}"
runs "${FIX}/runs-2.json" "${OTHERS[@]}" "10|${AC}|completed|cancelled|21|${GA}" "11|${AC}|completed|success|22|${GA}"
check "301: --wait: queued, then passed: 0"                        0 'superseded' -- env MERGE_CHECKS_POLL="1 0 1 30" "${MC}" "${R}" "${SHA}" --wait
check "301: the newer run queued, the check required: 3"           3 -- "${MC}" "${R}" "${SHA}" --require "${AC}" --required-only
# Review 1 F1: it has never passed, so no option lets the gate go on without it.
two c301-hold cancelled queued ""
check "301 F1: the newer run queued, the check not required: 3"    3 'pending: assignee-check \(suite 21\)' -- "${MC}" "${R}" "${SHA}" --require gitleaks --required-only
check "301 F1: the newer run queued, the check late: 3"            3 'pending: assignee-check \(suite 21\)' -- "${MC}" "${R}" "${SHA}" --late "${AC}"
runs "${FIX}/runs-2.json" "${OTHERS[@]}" "10|${AC}|completed|cancelled|21|${GA}" "11|${AC}|completed|failure|22|${GA}"
check "301 F1: --wait: queued, then failed, not required: 1"       1 '2 failed' -- env MERGE_CHECKS_POLL="1 0 1 30" "${MC}" "${R}" "${SHA}" --wait --require gitleaks --required-only
# Fails closed (K1): what can't be read is exit 2, never a pass.
two c301-err cancelled completed success
check "301: a job read fails: 2"                                   2 'job 10' -- env JOB_FAIL=1 "${MC}" "${R}" "${SHA}"
check "301: a suite read fails: 2"                                 2 'suite 2[12]' -- env SUITE_FAIL=1 "${MC}" "${R}" "${SHA}"
for b in 'not json' '{"total_count":0,"workflow_runs":[]}' '{"total_count":1,"workflow_runs":[{"check_suite_id":22}]}' \
  '{"total_count":1,"workflow_runs":[{"workflow_id":442151277,"check_suite_id":99}]}' '{"total_count":2,"workflow_runs":[{"workflow_id":442151277,"check_suite_id":22}]}'; do
  echo "${b}" >"${FIX}/suite-22.json"; check "301: suite 22 reads ${b}: 2" 2 'suite 22' -- "${MC}" "${R}" "${SHA}"
done

# Review F2: the tests can fail. A copy of the script without filter=all, or
# without --paginate, is refused by the stub.
fixture f2; cp "${T}/e3/runs.json" "${FIX}/runs.json"
# Each mutant sits beside links to the library and the config reader the script sources.
ln -s "${HERE}/lib" "${T}/lib"; ln -s "${HERE}/factory-config.sh" "${T}/factory-config.sh"
sed 's/filter=all&//' "${MC}" >"${T}/mc-nofilter.sh"; sed '/compare/!s/--paginate //g' "${MC}" >"${T}/mc-nopage.sh"
sed '/compare/s/--paginate //' "${MC}" >"${T}/mc-nocomparepage.sh"; cp "${MC}" "${T}/mc-same.sh"; chmod +x "${T}"/mc-*.sh
check "an unchanged copy there passes the read: 1, as e3 does"   1 'FAILED-THEN-PASSED' -- "${T}/mc-same.sh" "${R}" "${SHA}"
check "222: mutant without the compare's --paginate: fails (2)"  2 'compare without' -- "${T}/mc-nocomparepage.sh" "${R}" "${SHA}"
check "mutant without filter=all: fails (2)"                     2 'without filter=all' -- "${T}/mc-nofilter.sh" "${R}" "${SHA}"
check "mutant without --paginate: fails (2)"                     2 'without filter=all or --paginate' -- "${T}/mc-nopage.sh" "${R}" "${SHA}"

# #207: --late NAME. A late check still pending doesn't hold the exit code
# (execute's wait: the Linux checks finish, macOS may finish later); a late
# check that failed still fails; without --late nothing changes (the merge's
# wait). The #206 state on d190128: five green, test-macos queued.
fixture l207; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|queued||9|${GA}"
check "207: test-macos queued, no --late: pending, 3"            3 'pending: test-macos' -- "${MC}" "${R}" "${SHA}"
check "207: test-macos queued, --late test-macos: 0"             0 'test-macos[[:space:]]pending \(late\)' -- "${MC}" "${R}" "${SHA}" --late test-macos
check "207: the summary names the late check"                    0 'late: test-macos' -- "${MC}" "${R}" "${SHA}" --late test-macos
check "207: --late another name: test-macos still holds, 3"      3 'pending: test-macos' -- "${MC}" "${R}" "${SHA}" --late test-windows
check "207: --wait --late returns on the first read: 0"          0 'pending \(late\)' -- env MERGE_CHECKS_POLL="1 0 1 2" "${MC}" "${R}" "${SHA}" --wait --late test-macos
check "207: --wait without --late: still pending at the cap, 3"  3 'still pending' -- env MERGE_CHECKS_POLL="1 0 1 2" "${MC}" "${R}" "${SHA}" --wait
fixture l207-run; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|in_progress||9|${GA}"
check "207: test-macos running, --late: 0"                       0 'pending \(late\)' -- "${MC}" "${R}" "${SHA}" --late test-macos
fixture l207-other; runs "${FIX}/runs.json" "1|gitleaks|completed|success|9|${GA}" "5|test-linux|in_progress||9|${GA}" "10|test-macos|queued||9|${GA}"
check "207: a Linux check pending too: 3, only it held"          3 'pending: test-linux;' -- "${MC}" "${R}" "${SHA}" --late test-macos
runs "${FIX}/runs-2.json" "1|gitleaks|completed|success|9|${GA}" "5|test-linux|completed|success|9|${GA}" "10|test-macos|queued||9|${GA}"
check "207: --wait --late: Linux finishes, macOS still queued: 0" 0 'test-macos[[:space:]]pending \(late\)' -- env MERGE_CHECKS_POLL="1 0 1 30" "${MC}" "${R}" "${SHA}" --wait --late test-macos
fixture l207-fail; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|failure|9|${GA}"
check "207: a late check that failed: FAILED, 1"                 1 'test-macos[[:space:]]FAILED' -- "${MC}" "${R}" "${SHA}" --late test-macos
fixture l207-qc; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|cancelled|9|${GA}"
job "${FIX}" 10 cancelled "" 0
check "207: a late check cancelled in the queue, no re-run: FAILED, 1" 1 'test-macos[[:space:]]FAILED' -- "${MC}" "${R}" "${SHA}" --late test-macos
fixture l207-ftp; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|failure|9|${GA}" "11|test-macos|completed|success|9|${GA}"
check "207: a late check failed then passed: FAILED-THEN-PASSED, 1" 1 'FAILED-THEN-PASSED' -- "${MC}" "${R}" "${SHA}" --late test-macos
fixture l207-green; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|success|9|${GA}"
check "207: a late check green: passed, 0"                       0 'test-macos[[:space:]]passed' -- "${MC}" "${R}" "${SHA}" --late test-macos
fixture l207-only; runs "${FIX}/runs.json" "10|test-macos|queued||9|${GA}"
check "207: only a late check, still queued: nothing passed, 3"  3 -- "${MC}" "${R}" "${SHA}" --late test-macos
fixture l207-none; runs "${FIX}/runs.json"
check "207: no check runs yet, --late: pending, 3"               3 'no check runs yet' -- "${MC}" "${R}" "${SHA}" --late test-macos
check "207: --late with no name: usage, 2"                       2 -- "${MC}" "${R}" "${SHA}" --late
check "207: --late with an empty name: usage, 2"                 2 -- "${MC}" "${R}" "${SHA}" --late ""
check "207: --late followed by an option: usage, 2"              2 -- "${MC}" "${R}" "${SHA}" --late --wait

# #222: a branch with any commit, of those main doesn't have, whose author or
# committer isn't the agent account is refused; the checks green or not.
AE="12+acme-bot@users.noreply.github.com"
commits() { # total "sha|author|committer|subject" ... -> one compare page appended to compare.json
  local n="$1"; shift
  printf '%s\n' "$@" | jq -Rnc --argjson n "${n}" '{total_commits: $n, commits: [inputs | split("|") | {sha: .[0], commit: {author: {email: .[1]}, committer: {email: .[2]}, message: (.[3] + "\n\nbody")}}]}' >>"${FIX}/compare.json"
}
fixture id-ok; runs "${FIX}/runs.json" "1|a|completed|success"; commits 2 "aaaaaaaaaa|${AE}|${AE}|one" "bbbbbbbbbb|12+Acme-Bot@users.noreply.github.com|${AE}|two"
check "222: every commit the agent account's: 0"                 0 'commits: 2, all by the agent account' -- "${MC}" "${R}" "${SHA}"
fixture id-main; runs "${FIX}/runs.json" "1|a|completed|success"
check "222: a commit on main (none ahead): 0"                    0 '1 passed' -- "${MC}" "${R}" "${SHA}"
fixture id-author; runs "${FIX}/runs.json" "1|a|completed|success"; commits 2 "aaaaaaaaaa|person@example.invalid|${AE}|bad author" "bbbbbbbbbb|${AE}|${AE}|good on top"
check "222: a person's author under a good head: FAILED, 1"      1 "^commit identity[[:space:]]FAILED[[:space:]].*aaaaaaa author person@example.invalid committer 12\\+acme-bot@users.noreply.github.com 'bad author'" -- "${MC}" "${R}" "${SHA}"
check "222: the summary counts it"                               1 '1 passed .*1 failed' -- "${MC}" "${R}" "${SHA}"
check "222: --wait stops on it: 1"                               1 'commit identity[[:space:]]FAILED' -- env MERGE_CHECKS_POLL="1 0 1 2" "${MC}" "${R}" "${SHA}" --wait
echo '{"number":50}' >"${FIX}/issue-50.json"
check "222: --accept-flaky can't accept it: 2"                   2 'no such check' -- "${MC}" "${R}" "${SHA}" --accept-flaky "commit identity=acme/app#50"
fixture id-committer; runs "${FIX}/runs.json" "1|a|completed|success"; commits 1 "aaaaaaaaaa|${AE}|noreply@github.com|bad committer"
check "222: another committer: FAILED, 1"                        1 'committer noreply@github.com' -- "${MC}" "${R}" "${SHA}"
fixture id-empty; runs "${FIX}/runs.json" "1|a|completed|success"; commits 1 "aaaaaaaaaa||${AE}|${AE}"
check "222: an empty author email: FAILED, 1"                    1 'author <none>' -- "${MC}" "${R}" "${SHA}"
fixture id-pages; runs "${FIX}/runs.json" "1|a|completed|success"; commits 2 "aaaaaaaaaa|${AE}|${AE}|one"; commits 2 "bbbbbbbbbb|person@example.invalid|${AE}|page two"
check "222: a bad commit on page two: FAILED, 1"                 1 'page two' -- "${MC}" "${R}" "${SHA}"
fixture id-tab; runs "${FIX}/runs.json" "1|a|completed|success"; commits 1 "aaaaaaaaaa|person@example.invalid|${AE}|$(printf 'a\tb')"
check "222: a tab in a subject keeps the line's four columns: 1" 1 "^commit identity[[:space:]]FAILED[[:space:]]-[[:space:]][^[:cntrl:]]*'a b'" -- "${MC}" "${R}" "${SHA}"
fixture id-pend; runs "${FIX}/runs.json" "1|a|in_progress|"; commits 1 "aaaaaaaaaa|person@example.invalid|${AE}|x"
check "222: refused while a check is pending: 1"                 1 'commit identity' -- "${MC}" "${R}" "${SHA}"
# K1: a list that can't be read or isn't whole, or no identity: 2.
fixture id-err; runs "${FIX}/runs.json" "1|a|completed|success"
check "222: the compare read fails: 2"                           2 'commits' -- env COMPARE_FAIL=1 "${MC}" "${R}" "${SHA}"
commits 3 "aaaaaaaaaa|${AE}|${AE}|one"
check "222: fewer commits listed than counted: 2"                2 'commits' -- "${MC}" "${R}" "${SHA}"
for bad in 'not json' '{}' '{"total_commits":1,"commits":[{"sha":"a"}]}' '{"total_commits":1,"commits":"x"}' ''; do
  printf '%s\n' "${bad}" >"${FIX}/compare.json"
  check "222: a compare answer that is '${bad}': 2"              2 'commits' -- "${MC}" "${R}" "${SHA}"
done
fixture id-nocfg; runs "${FIX}/runs.json" "1|a|completed|success"
check "222: no config, so no agent account: 2"                   2 'agent account' -- env FACTORY_CONFIG="${T}/no-such-config" "${MC}" "${R}" "${SHA}"

printf 'FACTORY_REPOS=()\nFACTORY_COMMIT_IDENTITIES="%s 9+person@users.noreply.github.com"\n' "${AE}" >"${T}/cfg-envaccount"
commits 1 "aaaaaaaaaa|9+person@users.noreply.github.com|9+person@users.noreply.github.com|x"
check "222 F1: an account from the environment: 2"               2 'agent account' -- env FACTORY_AGENT_ACCOUNT=person FACTORY_CONFIG="${T}/cfg-envaccount" "${MC}" "${R}" "${SHA}"

# Fails closed.
fixture err; runs "${FIX}/runs.json" "1|a|completed|success"
check "gh fails: 2"                                              2 -- env GH_FAIL=1 "${MC}" "${R}" "${SHA}"
mkdir -p "${T}/hang"; printf '#!/usr/bin/env bash\nsleep 30\necho dead >&2; exit 1\n' >"${T}/hang/gh"; chmod +x "${T}/hang/gh"
t0="$(date +%s)"
check "218: gh hangs: 2, naming the call and its limit"          2 'gh api: no answer in 4s' -- env PATH="${T}/hang:${PATH}" FACTORY_NET_TIMEOUT=4 "${MC}" "${R}" "${SHA}"
check "218: and it ends at its limit"                            0 -- test "$(( $(date +%s) - t0 ))" -lt 25
# Only the check reads hang (review 1 F1). The callers in Go report stderr, so
# the reason has to be there, not only on stdout.
mkdir -p "${T}/hang2"; printf '#!/usr/bin/env bash\ncase "$*" in *check-runs*) sleep 30; exit 1;; esac\nexec "%s" "$@"\n' "$(command -v gh)" >"${T}/hang2/gh"; chmod +x "${T}/hang2/gh"
for w in "" --wait; do
  # shellcheck disable=SC2016 # the inner shell expands them
  check "218 F1: a check read hangs${w:+ with ${w}}: 2, the reason on stderr" 2 'gh api: no answer in 4s' -- env PATH="${T}/hang2:${PATH}" FACTORY_NET_TIMEOUT=4 bash -c '"$@" 2>&1 >/dev/null' _ "${MC}" "${R}" "${SHA}" ${w}
done
check "no SHA: usage, 2"                                         2 -- "${MC}" "${R}"
# #104, review 1 of PR 230: --require NAME, and a list that isn't whole.
fixture rq; runs "${FIX}/runs.json" "1|test (suite integration)|completed|success" "2|go|completed|success"
check "104: a required name that ran: 0"                          0 -- "${MC}" "${R}" "${SHA}" --require go --require "test (suite integration)"
check "104: a required name that never ran: pending, 3"           3 'test[[:space:]]pending.*never ran' -- "${MC}" "${R}" "${SHA}" --require go --require test
check "104: a required name is no pattern: 3"                     3 'g\.[[:space:]]pending' -- "${MC}" "${R}" "${SHA}" --require "g."
check "104: --require with no name: usage, 2"                     2 'needs a check name' -- "${MC}" "${R}" "${SHA}" --require
check "104: --require with an empty name: 2"                      2 'needs a check name' -- "${MC}" "${R}" "${SHA}" --require ""
check "104: --require with an option: 2"                          2 'needs a check name' -- "${MC}" "${R}" "${SHA}" --require --wait
check "104: --require with two lines: 2"                          2 'needs a check name' -- "${MC}" "${R}" "${SHA}" --require $'go\nx'
fixture rq2; runs "${FIX}/runs.json" "1|go|completed|success|1" "2|go|completed|success|2"
check "104: a required name in two suites: 0"                     0 'go \(suite 2\)' -- "${MC}" "${R}" "${SHA}" --require go
fixture rqwait; runs "${FIX}/runs.json" "1|a|completed|success"; runs "${FIX}/runs-2.json" "1|a|completed|success" "2|go|completed|success"
check "104: --wait waits for a required name: 0"                  0 -- env MERGE_CHECKS_POLL="1 0 1 30" "${MC}" "${R}" "${SHA}" --wait --require go
# #289: --required-only, the agent merge's read. A check not named with --require
# may stay pending; one that failed still fails, and a required one still holds.
RO=(--require gitleaks --required-only)
fixture ro; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|queued||9|${GA}"
check "289: test-macos queued and not required: 0"                0 'test-macos[[:space:]]pending \(not required\)' -- "${MC}" "${R}" "${SHA}" "${RO[@]}"
check "289: the summary names it"                                 0 'not required: test-macos' -- "${MC}" "${R}" "${SHA}" "${RO[@]}"
check "289: test-macos queued and required: pending, 3"           3 'pending: test-macos' -- "${MC}" "${R}" "${SHA}" "${RO[@]}" --require test-macos
check "289: --wait returns on the first read: 0"                  0 'not required' -- env MERGE_CHECKS_POLL="1 0 1 2" "${MC}" "${R}" "${SHA}" "${RO[@]}" --wait
check "289: a required name that never ran: pending, 3"           3 'macos-native[[:space:]]pending.*never ran' -- "${MC}" "${R}" "${SHA}" "${RO[@]}" --require macos-native
echo '[{"id":1,"context":"macos-native","state":"success","updated_at":"2026-12-28T00:00:00Z"}]' >"${FIX}/statuses.json"
check "289: a required status that passed: 0"                     0 'macos-native[[:space:]]passed' -- "${MC}" "${R}" "${SHA}" "${RO[@]}" --require macos-native
echo '[{"id":1,"context":"macos-native","state":"failure","updated_at":"2026-12-28T00:00:00Z"}]' >"${FIX}/statuses.json"
check "289: a required status that failed: 1"                     1 'macos-native[[:space:]]FAILED' -- "${MC}" "${R}" "${SHA}" "${RO[@]}" --require macos-native
fixture ro-fail; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|failure|9|${GA}"
check "289: a check that isn't required and failed: 1"            1 'test-macos[[:space:]]FAILED' -- "${MC}" "${R}" "${SHA}" "${RO[@]}"
# Review 1 F1: a failure doesn't stop counting because its re-run is queued.
fixture ro-again; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|failure|9|${GA}" "11|test-macos|queued||9|${GA}"
check "289 F1: failed, its re-run queued: pending, 3"             3 'pending: test-macos' -- "${MC}" "${R}" "${SHA}" "${RO[@]}"
runs "${FIX}/runs-2.json" "${OTHERS[@]}" "10|test-macos|completed|failure|9|${GA}" "11|test-macos|completed|success|9|${GA}"
check "289 F1: the re-run passes under --wait: FAILED-THEN-PASSED, 1" 1 'FAILED-THEN-PASSED' -- env MERGE_CHECKS_POLL="1 0 1 30" "${MC}" "${R}" "${SHA}" "${RO[@]}" --wait
fixture ro-status; runs "${FIX}/runs.json" "${OTHERS[@]}"
echo '[{"id":1,"context":"x","state":"failure","updated_at":"2026-12-28T00:00:00Z"},{"id":2,"context":"x","state":"pending","updated_at":"2026-12-28T00:01:00Z"}]' >"${FIX}/statuses.json"
check "289 F1: a status that failed, then pending: 3"             3 'pending: x' -- "${MC}" "${R}" "${SHA}" "${RO[@]}"
fixture ro-cap; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|cancelled|9|${GA}" "11|test-macos|queued||9|${GA}"
job "${FIX}" 10 cancelled "" 0
check "289 F1: cancelled in the runner queue, its re-run queued: 0" 0 'not required: test-macos' -- "${MC}" "${R}" "${SHA}" "${RO[@]}"
job "${FIX}" 10 cancelled "mac-1" 3
check "289 F1: cancelled while it ran, its re-run queued: 3"      3 'pending: test-macos' -- "${MC}" "${R}" "${SHA}" "${RO[@]}"
fixture ro-nojob; runs "${FIX}/runs.json" "${OTHERS[@]}" "10|test-macos|completed|cancelled|9|${GA}" "11|test-macos|queued||9|${GA}"
check "289 F1: the cancelled job can't be read: 2"                2 'reading job 10' -- "${MC}" "${R}" "${SHA}" "${RO[@]}"
check "289 F1: the same without --required-only, no job read: 3"  3 'pending: test-macos' -- "${MC}" "${R}" "${SHA}"
check "289: --required-only with no --require: usage, 2"          2 'needs a --require' -- "${MC}" "${R}" "${SHA}" --required-only
fixture part; runs "${FIX}/runs.json" "1|a|completed|success"; : >"${FIX}/statuses.json"
check "104: an empty statuses answer: 2"                          2 'statuses' -- "${MC}" "${R}" "${SHA}"
for b in 'null' '{"message":"x"}' '["x"]'; do echo "${b}" >"${FIX}/statuses.json"; check "104: statuses ${b}: 2" 2 'statuses' -- "${MC}" "${R}" "${SHA}"; done
fixture short; runs "${FIX}/runs.json" "1|a|completed|success"; sed 's/"total_count":1/"total_count":2/' "${FIX}/runs.json" >"${FIX}/r"; cp "${FIX}/r" "${FIX}/runs.json"
check "104: fewer check runs than counted: 2"                     2 '1 check runs listed, 2 counted' -- "${MC}" "${R}" "${SHA}"
for b in '' 'null' '{"message":"x"}' '{"check_runs":[]}' '{"total_count":1,"check_runs":[null]}'; do echo "${b}" >"${FIX}/runs.json"; check "104: check runs '${b}': 2" 2 'check-runs' -- "${MC}" "${R}" "${SHA}"; done
check "bad repo: usage, 2"                                       2 -- "${MC}" app "${SHA}"
check "unknown option: usage, 2"                                 2 -- "${MC}" "${R}" "${SHA}" --nope

echo "merge-checks: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
