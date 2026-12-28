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
  */issues/7/timeline\?*) f=timeline ;; */pulls/8/commits\?*) f=commits8 ;; */pulls/9/commits\?*) f=commits9 ;;
  */commits/c*) f=commit8 ;; */commits/[12]*) s="${path#*/commits/}"; echo '{"sha":"'"${s%%\?*}"'","parents":[],"files":[]}'; exit 0 ;;
  */contents/docs/work/7/review.md\?ref=c*) f=review8 ;;
  */pulls/9) f=pr ;; */rules/branches/main*) f=rules ;; */branches/main) f=branch ;;
  */check-runs*) f=runs ;; */statuses*) f=statuses ;; */compare/main...*) f=compare ;;
  */commits\?sha=*) [[ "${path}" == *"&path=docs/work/7/review.md&"* ]] || { echo "stub: history of another path" >&2; exit 9; }; f=history ;;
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
by() { echo '{"sha":"'"$1"'","commit":{"author":{"email":"12+acme-bot@users.noreply.github.com"},"committer":{"email":"12+acme-bot@users.noreply.github.com"},"message":"m"}}'; }
link() { echo '{"event":"cross-referenced","source":{"type":"issue","issue":{"number":'"$1"',"closed_at":'"$2"',"pull_request":{},"repository":{"full_name":"o/r"}}}}'; }
fixtures() {
  echo '{"state":"open","draft":false,"base":{"ref":"main"},"head":{"sha":"'"${SHA}"'","repo":{"full_name":"o/r"}}}' >"${FIX}/pr"
  echo '{"protected":true,"protection":{"required_status_checks":{"contexts":["test"]}}}' >"${FIX}/branch"
  echo '[]' >"${FIX}/rules"; echo '[]' >"${FIX}/statuses"
  echo '{"total_count":1,"check_runs":[{"id":1,"name":"test","status":"completed","conclusion":"success","completed_at":"2026-12-22T00:00:00Z","check_suite":{"id":1}}]}' >"${FIX}/runs"
  echo '{"status":"ahead","ahead_by":1,"behind_by":0,"total_commits":1,"commits":['"$(by "${SHA}")"'],"files":[{"filename":"docs/work/7/review.md","status":"added"}]}' >"${FIX}/compare"
  echo '[{"sha":"'"${SHA}"'"}]' >"${FIX}/history"
  printf -- '---\nid: 7\nrepo: o/r\n---\n\n# Work item 7\n' >"${T}/manifest.md"
  echo '{"sha":"'"${SHA}"'","parents":[{"sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}],"files":[{"filename":"docs/work/7/review.md","status":"added","sha":"1"}]}' >"${FIX}/commit"
  echo "[$(by "${SHA}")]" >"${FIX}/commits9"
  printf -- '---\ntype: review\nwork_item: o/r#7\nfindings: []\nattempt: 1\nverdict: pass\nsafety: []\n---\n' >"${FIX}/review"
  echo '[{"name":"review-1.md","type":"file"},{"name":"review.md","type":"file"}]' >"${FIX}/dir"
  echo "[$(link 9 null)]" >"${FIX}/timeline"
}
pass=0; fail=0
check() { # NAME WANT_EXIT WANT_TEXT [ARG...]
  local name="$1" want="$2" text="$3" out rc=0; shift 3
  out="$("${HERE}/merge-eligible.sh" "$@" 2>&1)" || rc=$?
  if [[ ${rc} -eq ${want} && "${out}" == *"${text}"* ]]; then pass=$((pass+1)); else fail=$((fail+1)); echo "FAIL ${name}: exit ${rc}, want ${want} with '${text}': ${out}"; fi
}
change() { local s; s="$(sed "$2" "${FIX}/$1")"; printf '%s\n' "${s}" >"${FIX}/$1"; }
ask=(--manifest "${T}/manifest.md" "o/r#7" 9 "${SHA}")
fixtures; check "eligible" 0 "merge-eligible: yes" "${ask[@]}"
change runs 's/"success"/"failure"/'; check "a red check" 1 "ci:test" "${ask[@]}"
fixtures; echo '{"total_count":0,"check_runs":[]}' >"${FIX}/runs"; check "no check ran" 1 "no-check-runs" "${ask[@]}"
fixtures; change branch 's/"test"/"test","go"/'; check "a required check never ran" 1 "ci-pending:go" "${ask[@]}"
fixtures; change compare 's/"ahead","ahead_by":1,"behind_by":0/"diverged","ahead_by":1,"behind_by":2/'; check "behind main" 1 "2 commits behind main" "${ask[@]}"
fixtures; change commit 's/review.md/review-1.md/'; check "no review.md on the head" 1 "doesn't write docs/work/7/review.md" "${ask[@]}"
fixtures
for f in pr branch rules runs statuses compare commit review history; do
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
# #289: a check main doesn't require may still be pending, never failed.
two() { fixtures; echo '{"total_count":2,"check_runs":[{"id":1,"name":"test","status":"completed","conclusion":"success","check_suite":{"id":1}},{"id":2,"name":"slow",'"$1"',"check_suite":{"id":1}}]}' >"${FIX}/runs"; }
queued='"status":"queued","conclusion":null'
two "${queued}"; check "a pending check that main doesn't require" 0 "merge-eligible: yes" "${ask[@]}"
check "the same, with --wait" 0 "merge-eligible: yes" --wait "${ask[@]}"
change branch 's/"test"/"test","slow"/'; check "a pending check that main requires" 1 "ci-pending:slow" "${ask[@]}"
MERGE_CHECKS_POLL="0 1 1 1" check "the same at the end of --wait" 1 "ci-pending:slow" --wait "${ask[@]}"
two '"status":"completed","conclusion":"failure"'; check "a failed check that main doesn't require" 1 "ci:slow" "${ask[@]}"
# #231: what the review on the head found.
important='findings: [{id: F1, severity: important, kind: fail-open, status: open}]'
fixtures; change review "s/^findings.*/${important}/; s/pass/fail/"; check "a review that failed at attempt 1" 1 "F1" "${ask[@]}"
change review 's/attempt: 1/attempt: 2/'; check "at attempt 2, no safety finding" 0 "merge-eligible: yes" "${ask[@]}"
change review 's/safety: .*/safety: [F1]/'; check "at attempt 2, a safety finding" 1 "safety" "${ask[@]}"
change review 's/safety: .*/safety: []/'; GONE=dir; check "the earlier reviews can't be read" 2 "merge-eligible: no" "${ask[@]}"; GONE=""
fixtures; change review '/^verdict/d'; check "a review with no verdict" 2 "verdict" "${ask[@]}"
# #253: a review round past retry_budget (2) needs Alexis's override line.
C1=1111111111111111111111111111111111111111; C2=2222222222222222222222222222222222222222
three() { # the PR's three review rounds, each read three ways
  fixtures
  echo '{"status":"ahead","ahead_by":3,"behind_by":0,"total_commits":3,"commits":['"$(by "${C1}"),$(by "${C2}"),$(by "${SHA}")"'],"files":[{"filename":"docs/work/7/review-1.md","status":"added"},{"filename":"docs/work/7/review-2.md","status":"added"},{"filename":"docs/work/7/review.md","status":"added"}]}' >"${FIX}/compare"
  echo '[{"sha":"'"${SHA}"'"},{"sha":"'"${C2}"'"},{"sha":"'"${C1}"'"}]' >"${FIX}/history"
  change review 's/attempt: 1/attempt: 3/'
}
override='Override: execute attempt 3, Alexis 2026-12-26, https://example.com/o/r/issues/7#c1'
three; check "three rounds, no override" 1 "rounds" "${ask[@]}"
printf '\n%s\n' "${override}" >>"${T}/manifest.md"; check "three rounds, the override line" 0 "merge-eligible: yes" "${ask[@]}"
three; printf '\n%s\n' "${override/https/http}" >>"${T}/manifest.md"; check "an override with no https link" 1 "rounds" "${ask[@]}"
three; printf '\n%s\n' "${override/attempt 3/attempt 4}" >>"${T}/manifest.md"; check "an override for another attempt" 1 "rounds" "${ask[@]}"
three; printf -- '---\nid: 8\nrepo: o/r\n---\n\n%s\n' "${override}" >"${T}/manifest.md"; check "another item's manifest" 2 "merge-eligible: no" "${ask[@]}"
fixtures; change review "s/attempt: 1/attempt: 2/"; check "two rounds, no override" 0 "merge-eligible: yes" "${ask[@]}"
# Each count alone finds the third round (a hand session commits review-<k>.md beside its work).
three; echo '[{"sha":"'"${SHA}"'"}]' >"${FIX}/history"; change review 's/attempt: 3/attempt: 1/'; check "three review files, nothing else" 1 "rounds" "${ask[@]}"
three; change compare 's#/review-[12][.]md"#/x.md"#g'; change review 's/attempt: 3/attempt: 1/'; check "three review.md commits, nothing else" 1 "rounds" "${ask[@]}"
three; echo '[{"sha":"'"${SHA}"'"}]' >"${FIX}/history"; change compare 's#/review-[12][.]md"#/x.md"#g'; check "attempt 3, nothing else" 1 "rounds" "${ask[@]}"
three; change compare 's/"total_commits":3/"total_commits":300/'; check "more commits than GitHub lists" 2 "merge-eligible: no" "${ask[@]}"
# #256: an earlier pull request's rounds count, though a revert took its review files off main.
CC=cccccccccccccccccccccccccccccccccccccccc
reverted() { # 8 added two review files and was closed; 9 shows one round
  fixtures; echo '[{"name":"review.md","type":"file"}]' >"${FIX}/dir"
  echo "[$(link 8 '"2026-12-22T00:00:00Z"'),$(link 9 null)]" >"${FIX}/timeline"
  echo "[$(by "${CC}")]" >"${FIX}/commits8"; cp "${FIX}/review" "${FIX}/review8"
  echo '{"sha":"'"${CC}"'","parents":[],"files":[{"filename":"docs/work/7/review-1.md","status":"added","sha":"2"},{"filename":"docs/work/7/review.md","status":"added","sha":"3"}]}' >"${FIX}/commit8"
}
reverted; check "an earlier PR's rounds, reverted" 1 "2 rounds on 1 other pull requests" "${ask[@]}"
printf '\n%s\n' "${override}" >>"${T}/manifest.md"; check "the same, the override line" 0 "merge-eligible: yes" "${ask[@]}"
reverted
for f in timeline commits8 commits9 commit8 review8; do GONE="${f}"; check "${f} can't be read" 2 "merge-eligible: no" "${ask[@]}"; done
GONE=""; fixtures; echo '[]' >"${FIX}/timeline"; check "a PR not linked to its item" 1 "isn't linked" "${ask[@]}"
fixtures; rm -f "${T}/manifest.md"; check "no manifest" 2 "merge-eligible: no" "${ask[@]}"
fixtures
check "usage" 2 "usage:" "o/r#7" 9; check "no --manifest" 2 "usage:" "o/r#7" 9 "${SHA}"; check "help" 0 "Six conditions" --help
echo "merge-eligible: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
