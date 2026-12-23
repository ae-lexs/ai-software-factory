#!/usr/bin/env bash
# Tests for scripts/merge-eligible.sh (#104) end to end: the wrapper, the
# binary and the real merge-checks.sh, with `gh` stubbed on PATH. The rules
# themselves are tested in internal/mergeeligible.
# Usage: scripts/tests/merge-eligible.test.sh
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
mkdir -p "${T}/bin" "${T}/fix"
SHA=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
cat >"${T}/bin/gh" <<'SH'
#!/usr/bin/env bash
[[ "$1" == api ]] || { echo "stub: unexpected gh $*" >&2; exit 9; }
shift; raw=0; path=""
for a in "$@"; do case "${a}" in *raw+json) raw=1 ;; -*) ;; *) path="${a}" ;; esac; done
case "${path}" in
  */pulls/9) f=pr ;; */rules/branches/main*) f=rules ;; */branches/main) f=branch ;;
  */check-runs*) f=runs ;; */statuses*) f=statuses ;; */compare/main...*) f=compare ;;
  */contents/docs/work/7/review.md\?ref=*) [[ ${raw} -eq 1 ]] || { echo "stub: contents not asked raw" >&2; exit 9; }; f=review ;;
  */contents/docs/work/7\?ref=*) [[ ${raw} -eq 0 ]] || { echo "stub: a folder asked raw" >&2; exit 9; }; f=dir ;;
  */commits/*) f=commit ;;
  *) echo "stub: unexpected path ${path}" >&2; exit 9 ;;
esac
[[ "${f}" != "${GONE:-}" ]] || { echo "gh: Not Found (HTTP 404)" >&2; exit 1; }
cat "${FIX}/${f}"
SH
chmod +x "${T}/bin/gh"
printf 'FACTORY_REPOS=()\nFACTORY_AGENT_ACCOUNT=acme-bot\nFACTORY_COMMIT_IDENTITIES="12+acme-bot@users.noreply.github.com"\n' >"${T}/config"
export FACTORY_CONFIG="${T}/config" PATH="${T}/bin:${PATH}" FIX="${T}/fix" GONE=""
fixtures() {
  echo '{"state":"open","draft":false,"base":{"ref":"main"},"head":{"sha":"'"${SHA}"'","repo":{"full_name":"o/r"}}}' >"${FIX}/pr"
  echo '{"protected":true,"protection":{"required_status_checks":{"contexts":["test"]}}}' >"${FIX}/branch"
  echo '[]' >"${FIX}/rules"; echo '[]' >"${FIX}/statuses"
  echo '{"total_count":1,"check_runs":[{"id":1,"name":"test","status":"completed","conclusion":"success","completed_at":"2026-12-22T00:00:00Z","check_suite":{"id":1}}]}' >"${FIX}/runs"
  echo '{"status":"ahead","ahead_by":1,"behind_by":0,"total_commits":0,"commits":[]}' >"${FIX}/compare"
  echo '{"sha":"'"${SHA}"'","parents":[{"sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}],"files":[{"filename":"docs/work/7/review.md","status":"added"}]}' >"${FIX}/commit"
  printf -- '---\ntype: review\nwork_item: o/r#7\nfindings: []\nattempt: 1\nverdict: pass\nsafety: []\n---\n' >"${FIX}/review"
  echo '[{"name":"review-1.md","type":"file"},{"name":"review.md","type":"file"}]' >"${FIX}/dir"
}
pass=0; fail=0
check() { # NAME WANT_EXIT WANT_TEXT [ARG...]
  local name="$1" want="$2" text="$3" out rc=0; shift 3
  out="$("${HERE}/merge-eligible.sh" "$@" 2>&1)" || rc=$?
  if [[ ${rc} -eq ${want} && "${out}" == *"${text}"* ]]; then pass=$((pass+1)); else fail=$((fail+1)); echo "FAIL ${name}: exit ${rc}, want ${want} with '${text}': ${out}"; fi
}
change() { local s; s="$(sed "$2" "${FIX}/$1")"; printf '%s\n' "${s}" >"${FIX}/$1"; }
ask=("o/r#7" 9 "${SHA}")
fixtures; check "eligible" 0 "merge-eligible: yes" "${ask[@]}"
change runs 's/"success"/"failure"/'; check "a red check" 1 "ci:test" "${ask[@]}"
fixtures; echo '{"total_count":0,"check_runs":[]}' >"${FIX}/runs"; check "no check ran" 1 "no-check-runs" "${ask[@]}"
fixtures; change branch 's/"test"/"test","go"/'; check "a required check never ran" 1 "ci-pending:go" "${ask[@]}"
fixtures; change compare 's/"ahead","ahead_by":1,"behind_by":0/"diverged","ahead_by":1,"behind_by":2/'; check "behind main" 1 "2 commits behind main" "${ask[@]}"
fixtures; change commit 's/review.md/review-1.md/'; check "no review.md on the head" 1 "doesn't write docs/work/7/review.md" "${ask[@]}"
fixtures
for f in pr branch rules runs statuses compare commit review; do
  GONE="${f}"; check "${f} can't be read" 2 "merge-eligible: no" "${ask[@]}"
done
GONE=""
# Review 1 of PR 230, F1: an answer that is there in part.
fixtures; : >"${FIX}/statuses"; check "an empty statuses answer" 2 "merge-eligible: no" "${ask[@]}"
fixtures; change runs 's/"total_count":1/"total_count":2/'; check "fewer check runs than counted" 2 "merge-eligible: no" "${ask[@]}"
fixtures; echo '{"message":"x"}' >"${FIX}/runs"; check "check runs of another shape" 2 "merge-eligible: no" "${ask[@]}"
fixtures; echo '[{"parameters":{"required_status_checks":[{"context":"go"}]}}]' >"${FIX}/rules"; check "a rule with no type" 2 "merge-eligible: no" "${ask[@]}"
fixtures; change commit 's/{"sha":"b*"}/null/'; check "a null parent" 2 "merge-eligible: no" "${ask[@]}"
# F2: a check's name is compared whole.
fixtures; change runs 's/"name":"test"/"name":"test (suite integration)"/'; check "test required, only test (suite integration) ran" 1 "test" "${ask[@]}"
fixtures; change runs 's/"name":"test"/"name":"test (suite 5)"/'; check "test required, only test (suite 5) ran" 1 "test" "${ask[@]}"
fixtures; change runs 's/"name":"test"/"name":"test (suite integration)"/'; change branch 's/"test"/"test (suite integration)"/'; check "a name that holds (suite ...)" 0 "merge-eligible: yes" "${ask[@]}"
fixtures; echo '{"total_count":2,"check_runs":[{"id":1,"name":"test","status":"completed","conclusion":"success","check_suite":{"id":1}},{"id":2,"name":"test","status":"completed","conclusion":"success","check_suite":{"id":2}}]}' >"${FIX}/runs"
check "a required check in two suites" 0 "merge-eligible: yes" "${ask[@]}"
# #231: what the review on the head found.
important='findings: [{id: F1, severity: important, kind: fail-open, status: open}]'
fixtures; change review "s/^findings.*/${important}/; s/pass/fail/"; check "a review that failed at attempt 1" 1 "F1" "${ask[@]}"
change review 's/attempt: 1/attempt: 2/'; check "at attempt 2, no safety finding" 0 "merge-eligible: yes" "${ask[@]}"
change review 's/safety: .*/safety: [F1]/'; check "at attempt 2, a safety finding" 1 "safety" "${ask[@]}"
change review 's/safety: .*/safety: []/'; GONE=dir; check "the earlier reviews can't be read" 2 "merge-eligible: no" "${ask[@]}"; GONE=""
fixtures; change review '/^verdict/d'; check "a review with no verdict" 2 "verdict" "${ask[@]}"
fixtures
check "usage" 2 "usage:" "o/r#7" 9; check "help" 0 "Four conditions" --help
echo "merge-eligible: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
