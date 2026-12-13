#!/usr/bin/env bash
# needs: docker
# Tests for the 2026-12-11 rules in the manifest (#177, parent #176):
# - `threat_class` (mistakes | adversarial) is in the schema, optional, so a
#   manifest without it stays valid; `advance` refuses to close a spec stage
#   without it, and `advance` and `reopen` refuse to enter execute from any
#   stage without it (exit 2, nothing written, no tracker call).
# - execute attempts: `advance` (into execute) and `reopen` (to execute) refuse
#   to open execute attempt 3 or later unless the manifest holds Alexis's
#   override line for that attempt (exit 2, nothing written, no tracker call):
#     Override: execute attempt <n>, Alexis <YYYY-MM-DD>, <https link>
#   The number of attempts is factory.yaml's stages.execute.retry_budget (2).
# - a split item (a "Split plan:" body line; orchestrator 2026-12-13, #141)
#   has that budget per planned PR, opened by "split (pr)" log rows; a PR
#   beyond the plan, and every plan or marker the guard can't read, refuses.
# The tracker is stubbed through FACTORY_TRACKER; manifest.sh is not stubbed.
# Usage: scripts/tests/manifest-rules.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
MS="${HERE}/manifest.sh"
CHECK="${HERE}/artifact-check.sh"
pass=0; fail=0
result() { # ok name [detail]
  if [[ "$1" -eq 1 ]]; then pass=$((pass+1)); printf 'PASS %s\n' "$2"; else fail=$((fail+1)); printf 'FAIL %s %s\n' "$2" "${3:-}"; fi
}

mkdir -p "${T}/bin"
cat >"${T}/bin/tracker" <<'SH'
#!/usr/bin/env bash
echo "$*" >>"${STUB}/calls.log"
[[ "$1" == set-stage ]] && echo "$4"
exit 0
SH
chmod +x "${T}/bin/tracker"
export FACTORY_TRACKER="${T}/bin/tracker"
STUB="${T}/stub"; mkdir -p "${STUB}"; export STUB
calls() { grep -c . "${STUB}/calls.log" 2>/dev/null || true; }

# mk DIR STAGE N_EXECUTE [extra frontmatter line] [body line]
# The manifest's history: N_EXECUTE closed execute entries, each followed by a
# review entry sent back, then the open STAGE entry.
mk() {
  local d="$1" stage="$2" n="$3" extra="${4:-}" body="${5:-}" i entries=""
  mkdir -p "${d}"
  for ((i=1; i<=n; i++)); do
    entries+="  - name: execute
    entered: 2026-12-05T0${i}:00:00Z
    left: 2026-12-05T0${i}:10:00Z
    gate_evidence: ev
"
    if [[ ${i} -lt ${n} || "${stage}" != review ]]; then
      entries+="  - name: review
    entered: 2026-12-05T0${i}:10:00Z
    left: 2026-12-05T0${i}:20:00Z
    gate_evidence: null
    reopened: \"finding\"
"
    fi
  done
  [[ "${stage}" == review && ${n} -gt 0 ]] || entries+="  - name: ${stage}
    entered: 2026-12-05T09:00:00Z
    left: null
    gate_evidence: null
"
  if [[ "${stage}" == review && ${n} -gt 0 ]]; then
    entries+="  - name: review
    entered: 2026-12-05T09:00:00Z
    left: null
    gate_evidence: null
"
  fi
  {
    printf -- '---\ntype: manifest\nschema_version: 1\nid: 7\ntitle: "fixture"\nstage: %s\n' "${stage}"
    printf 'issue: https://github.com/acme/app/issues/7\npr: null\nbranch: null\nrepo: acme/app\nowner: null\nclaimed_at: null\n'
    [[ -n "${extra}" ]] && printf '%s\n' "${extra}"
    printf 'artifacts: []\nstages:\n%s' "${entries}"
    printf 'updated: 2026-12-05T00:00:00Z\nexternal_updated: 2026-12-05T00:00:00Z\n---\n\n# Work item 7\n\n'
    [[ -n "${body}" ]] && printf '%s\n\n' "${body}"
    printf '## Log\n\n| When (UTC) | Stage | Change |\n|---|---|---|\n| 2026-12-05T00:00:00Z | %s | created |\n' "${stage}"
  } >"${d}/manifest.md"
}
same() { cmp -s "$1" "$2"; }

# ---- the schema: threat_class optional, two values ---------------------------
mk "${T}/s0/7" spec 0
"${CHECK}" --require-type "${T}/s0/7/manifest.md" >/dev/null 2>&1; rc=$?
result $(( rc == 0 )) "a manifest without threat_class is valid (existing manifests stay valid)" "rc=${rc}"
for v in mistakes adversarial; do
  mk "${T}/s-${v}/7" spec 0 "threat_class: ${v}"
  "${CHECK}" --require-type "${T}/s-${v}/7/manifest.md" >/dev/null 2>&1; rc=$?
  result $(( rc == 0 )) "threat_class: ${v} is valid" "rc=${rc}"
done
mk "${T}/s-bad/7" spec 0 "threat_class: hostile"
"${CHECK}" --require-type "${T}/s-bad/7/manifest.md" >/dev/null 2>&1; rc=$?
result $(( rc == 1 )) "threat_class: hostile is refused by the schema" "rc=${rc}"
mk "${T}/s-set/7" spec 0
"${MS}" set "${T}/s-set/7/manifest.md" threat_class mistakes >/dev/null 2>&1; rc=$?
result $(( rc == 0 )) "manifest.sh set threat_class mistakes: accepted" "rc=${rc}"

# ---- closing spec needs threat_class ------------------------------------------
for next in split execute; do
  mk "${T}/a-${next}/7" spec 0 "appetite: 1 day"
  cp "${T}/a-${next}/7/manifest.md" "${T}/a-${next}.before"; : >"${STUB}/calls.log"
  out="$("${MS}" advance "${T}/a-${next}/7/manifest.md" ev "${next}" "gate" 2>&1)"; rc=$?
  result $(( rc == 2 )) "spec -> ${next} without threat_class: refused, exit 2" "rc=${rc} ${out}"
  same "${T}/a-${next}.before" "${T}/a-${next}/7/manifest.md"; result $(( $? == 0 )) "spec -> ${next} without threat_class: nothing written"
  result $(( $(calls) == 0 )) "spec -> ${next} without threat_class: no tracker call"
  grep -q 'threat_class' <<<"${out}"; result $(( $? == 0 )) "spec -> ${next}: the refusal names threat_class" "${out}"
  mk "${T}/b-${next}/7" spec 0 "threat_class: mistakes
appetite: 1 day"
  out="$("${MS}" advance "${T}/b-${next}/7/manifest.md" ev "${next}" "gate" 2>&1)"; rc=$?
  result $(( rc == 0 )) "spec -> ${next} with threat_class: advances" "rc=${rc} ${out}"
done
mk "${T}/c0/7" context 0
out="$("${MS}" advance "${T}/c0/7/manifest.md" ev spec "gate" 2>&1)"; rc=$?
result $(( rc == 0 )) "context -> spec without threat_class: not affected" "rc=${rc} ${out}"

# ---- execute attempt 3+ needs Alexis's override line ---------------------------
OV() { printf 'Override: execute attempt %s, Alexis 2026-12-11, https://github.com/acme/app/issues/7#issuecomment-1' "$1"; }
mk "${T}/r2/7" review 1 "threat_class: mistakes"
out="$("${MS}" reopen "${T}/r2/7/manifest.md" execute "finding" 2>&1)"; rc=$?
result $(( rc == 0 )) "reopen to execute attempt 2: allowed" "rc=${rc} ${out}"

mk "${T}/r3/7" review 2 "threat_class: mistakes"
cp "${T}/r3/7/manifest.md" "${T}/r3.before"; : >"${STUB}/calls.log"
out="$("${MS}" reopen "${T}/r3/7/manifest.md" execute "finding" 2>&1)"; rc=$?
result $(( rc == 2 )) "reopen to execute attempt 3, no override: refused, exit 2" "rc=${rc} ${out}"
same "${T}/r3.before" "${T}/r3/7/manifest.md"; result $(( $? == 0 )) "attempt 3, no override: nothing written"
result $(( $(calls) == 0 )) "attempt 3, no override: no tracker call"
grep -q 'attempt 3' <<<"${out}"; result $(( $? == 0 )) "attempt 3: the refusal names the attempt" "${out}"

mk "${T}/r3o/7" review 2 "threat_class: mistakes" "$(OV 3)"
out="$("${MS}" reopen "${T}/r3o/7/manifest.md" execute "finding" 2>&1)"; rc=$?
result $(( rc == 0 )) "reopen to execute attempt 3 with Alexis's override line: allowed" "rc=${rc} ${out}"

mk "${T}/r4/7" review 3 "threat_class: mistakes" "$(OV 3)"
out="$("${MS}" reopen "${T}/r4/7/manifest.md" execute "finding" 2>&1)"; rc=$?
result $(( rc == 2 )) "attempt 4 with only attempt 3's override: refused" "rc=${rc} ${out}"

for bad in "Override: execute attempt 3, Alexis 2026-12-11" \
           "Override: execute attempt 3, Claude 2026-12-11, https://github.com/acme/app/issues/7#issuecomment-1" \
           "  Override: execute attempt 3, Alexis 2026-12-11, https://github.com/acme/app/issues/7#issuecomment-1" \
           "| 2026-12-11T00:00:00Z | review | Override: execute attempt 3, Alexis 2026-12-11, https://x.example |"; do
  mk "${T}/rbad/7" review 2 "threat_class: mistakes" "${bad}"
  out="$("${MS}" reopen "${T}/rbad/7/manifest.md" execute "finding" 2>&1)"; rc=$?
  result $(( rc == 2 )) "attempt 3 with a malformed override line refused: '${bad:0:40}…'" "rc=${rc} ${out}"
  rm -rf "${T}/rbad"
done

# The line inside the frontmatter does not count (only a body line).
mk "${T}/rfm/7" review 2 "threat_class: mistakes
# $(OV 3)"
out="$("${MS}" reopen "${T}/rfm/7/manifest.md" execute "finding" 2>&1)"; rc=$?
result $(( rc == 2 )) "attempt 3 with the override only as a frontmatter comment: refused" "rc=${rc} ${out}"

# ---- entering execute from any stage needs threat_class (attempt 2, I3) --------
# advance allows any forward jump, so context -> execute and split -> execute
# reach execute without passing spec; reopen review -> execute enters it too.
for from in context split; do
  mk "${T}/j-${from}/7" "${from}" 0
  cp "${T}/j-${from}/7/manifest.md" "${T}/j-${from}.before"; : >"${STUB}/calls.log"
  out="$("${MS}" advance "${T}/j-${from}/7/manifest.md" ev execute "gate" 2>&1)"; rc=$?
  result $(( rc == 2 )) "${from} -> execute without threat_class: refused, exit 2" "rc=${rc} ${out}"
  same "${T}/j-${from}.before" "${T}/j-${from}/7/manifest.md"; result $(( $? == 0 )) "${from} -> execute without threat_class: nothing written"
  result $(( $(calls) == 0 )) "${from} -> execute without threat_class: no tracker call"
  grep -q 'threat_class' <<<"${out}"; result $(( $? == 0 )) "${from} -> execute: the refusal names threat_class" "${out}"
  mk "${T}/k-${from}/7" "${from}" 0 "threat_class: adversarial"
  out="$("${MS}" advance "${T}/k-${from}/7/manifest.md" ev execute "gate" 2>&1)"; rc=$?
  result $(( rc == 0 )) "${from} -> execute with threat_class: advances" "rc=${rc} ${out}"
done
mk "${T}/jr/7" review 1
cp "${T}/jr/7/manifest.md" "${T}/jr.before"; : >"${STUB}/calls.log"
out="$("${MS}" reopen "${T}/jr/7/manifest.md" execute "finding" 2>&1)"; rc=$?
result $(( rc == 2 )) "reopen review -> execute without threat_class: refused, exit 2" "rc=${rc} ${out}"
same "${T}/jr.before" "${T}/jr/7/manifest.md"; result $(( $? == 0 )) "reopen -> execute without threat_class: nothing written"
result $(( $(calls) == 0 )) "reopen -> execute without threat_class: no tracker call"

# ---- advance into execute at attempt 3+ (attempt 2, I4) ------------------------
# Two closed execute entries, the item back in spec or split: advancing into
# execute opens attempt 3.
for from in spec split; do
  mk "${T}/v3-${from}/7" "${from}" 2 "threat_class: mistakes
appetite: 1 day"
  cp "${T}/v3-${from}/7/manifest.md" "${T}/v3-${from}.before"; : >"${STUB}/calls.log"
  out="$("${MS}" advance "${T}/v3-${from}/7/manifest.md" ev execute "gate" 2>&1)"; rc=$?
  result $(( rc == 2 )) "advance ${from} -> execute attempt 3, no override: refused, exit 2" "rc=${rc} ${out}"
  same "${T}/v3-${from}.before" "${T}/v3-${from}/7/manifest.md"; result $(( $? == 0 )) "advance ${from} -> execute attempt 3, no override: nothing written"
  result $(( $(calls) == 0 )) "advance ${from} -> execute attempt 3, no override: no tracker call"
  grep -q 'attempt 3' <<<"${out}"; result $(( $? == 0 )) "advance ${from} -> execute attempt 3: the refusal names the attempt" "${out}"
  mk "${T}/v3o-${from}/7" "${from}" 2 "threat_class: mistakes
appetite: 1 day" "$(OV 3)"
  out="$("${MS}" advance "${T}/v3o-${from}/7/manifest.md" ev execute "gate" 2>&1)"; rc=$?
  result $(( rc == 0 )) "advance ${from} -> execute attempt 3 with Alexis's override line: advances" "rc=${rc} ${out}"
done
mk "${T}/v4/7" spec 3 "threat_class: mistakes
appetite: 1 day" "$(OV 3)"
out="$("${MS}" advance "${T}/v4/7/manifest.md" ev execute "gate" 2>&1)"; rc=$?
result $(( rc == 2 )) "advance spec -> execute attempt 4 with only attempt 3's override: refused" "rc=${rc} ${out}"

# ---- a split item: the budget per planned PR (orchestrator 2026-12-13, #141) ---
# Four closed execute entries (01:00-04:10): PR 1 used two, PR 2 used two.
PLAN='Split plan: 4 PRs, 2026-12-13, https://github.com/acme/app/issues/7#issuecomment-2'
mark() { printf '| %s | split (pr) | pr=%s: part |\n' "$2" "$3" >>"$1"; }
mk "${T}/sp3/7" review 4 "threat_class: mistakes" "${PLAN}"
mark "${T}/sp3/7/manifest.md" 2026-12-05T00:30:00Z 1
mark "${T}/sp3/7/manifest.md" 2026-12-05T02:30:00Z 2
mark "${T}/sp3/7/manifest.md" 2026-12-05T04:30:00Z 3
out="$("${MS}" reopen "${T}/sp3/7/manifest.md" execute "finding" 2>&1)"; rc=$?
result $(( rc == 0 )) "split: PR 3 attempt 1 after PR 1 and PR 2 each used 2: allowed" "rc=${rc} ${out}"

mk "${T}/sp5/7" review 4 "threat_class: mistakes" "${PLAN}"
mark "${T}/sp5/7/manifest.md" 2026-12-05T00:30:00Z 1
mark "${T}/sp5/7/manifest.md" 2026-12-05T02:30:00Z 2
mark "${T}/sp5/7/manifest.md" 2026-12-05T04:30:00Z 5
cp "${T}/sp5/7/manifest.md" "${T}/sp5.before"; : >"${STUB}/calls.log"
out="$("${MS}" reopen "${T}/sp5/7/manifest.md" execute "finding" 2>&1)"; rc=$?
result $(( rc == 2 )) "split: a 5th, unplanned PR: refused, exit 2" "rc=${rc} ${out}"
same "${T}/sp5.before" "${T}/sp5/7/manifest.md"; result $(( $? == 0 )) "split: unplanned PR: nothing written"
result $(( $(calls) == 0 )) "split: unplanned PR: no tracker call"
grep -q 'beyond the plan' <<<"${out}"; result $(( $? == 0 )) "split: the refusal says the PR is beyond the plan" "${out}"

# PR 2's marker was written while entry 2 was open (02:00-02:10): entries 2, 3
# and 4 are PR 2's, so the reopen would be PR 2's attempt 4.
mk "${T}/spo/7" review 4 "threat_class: mistakes" "${PLAN}"
mark "${T}/spo/7/manifest.md" 2026-12-05T00:30:00Z 1
mark "${T}/spo/7/manifest.md" 2026-12-05T02:05:00Z 2
out="$("${MS}" reopen "${T}/spo/7/manifest.md" execute "finding" 2>&1)"; rc=$?
result $(( rc == 2 )) "split: the entry open when a PR's marker is written counts for that PR (PR 2 attempt 4 refused)" "rc=${rc} ${out}"
grep -q 'attempt 4 of planned PR 2 of 4' <<<"${out}"; result $(( $? == 0 )) "split: the refusal names the attempt and the planned PR" "${out}"

mk "${T}/sp3o/7" review 2 "threat_class: mistakes" "${PLAN}
Override: PR 3 execute attempt 3, Alexis 2026-12-13, https://github.com/acme/app/issues/7#issuecomment-3"
mark "${T}/sp3o/7/manifest.md" 2026-12-05T00:30:00Z 3
out="$("${MS}" reopen "${T}/sp3o/7/manifest.md" execute "finding" 2>&1)"; rc=$?
result $(( rc == 0 )) "split: PR 3 attempt 3 with Alexis's PR 3 override line: allowed" "rc=${rc} ${out}"
mk "${T}/sp3n/7" review 2 "threat_class: mistakes" "${PLAN}
$(OV 3)"
mark "${T}/sp3n/7/manifest.md" 2026-12-05T00:30:00Z 3
out="$("${MS}" reopen "${T}/sp3n/7/manifest.md" execute "finding" 2>&1)"; rc=$?
result $(( rc == 2 )) "split: PR 3 attempt 3 with only an item-level override line: refused" "rc=${rc} ${out}"

# Review 1 F3: an override line in the frontmatter (not a comment) does not count.
mk "${T}/fmo/7" review 2 "threat_class: mistakes
Override: execute attempt 3, Alexis 2026-12-11, https://github.com/acme/app/issues/7#issuecomment-1"
out="$("${MS}" reopen "${T}/fmo/7/manifest.md" execute "finding" 2>&1)"; rc=$?
result $(( rc == 2 )) "attempt 3 with the override as a frontmatter line: refused" "rc=${rc} ${out}"
mk "${T}/fmp/7" review 4 "threat_class: mistakes
${PLAN}"
mark "${T}/fmp/7/manifest.md" 2026-12-05T04:30:00Z 3
out="$("${MS}" reopen "${T}/fmp/7/manifest.md" execute "finding" 2>&1)"; rc=$?
result $(( rc == 2 )) "split: a plan line in the frontmatter is not a plan (the marker is refused)" "rc=${rc} ${out}"

for bad in "split-out-of-order" "no-plan" "two-plans" "bad-marker"; do
  case "${bad}" in
    no-plan)   mk "${T}/spb-${bad}/7" review 1 "threat_class: mistakes"
               mark "${T}/spb-${bad}/7/manifest.md" 2026-12-05T00:30:00Z 1 ;;
    two-plans) mk "${T}/spb-${bad}/7" review 1 "threat_class: mistakes" "${PLAN}
${PLAN}" ;;
    bad-marker) mk "${T}/spb-${bad}/7" review 1 "threat_class: mistakes" "${PLAN}"
               printf '| 2026-12-05T00:30:00Z | split (pr) | PR 2 |\n' >>"${T}/spb-${bad}/7/manifest.md" ;;
    *)         mk "${T}/spb-${bad}/7" review 1 "threat_class: mistakes" "${PLAN}"
               mark "${T}/spb-${bad}/7/manifest.md" 2026-12-05T00:30:00Z 3
               mark "${T}/spb-${bad}/7/manifest.md" 2026-12-05T00:40:00Z 2 ;;
  esac
  out="$("${MS}" reopen "${T}/spb-${bad}/7/manifest.md" execute "finding" 2>&1)"; rc=$?
  result $(( rc == 2 )) "split: ${bad}: refused, exit 2 (fails closed)" "rc=${rc} ${out}"
done

# ---- the budget is factory.yaml's execute.retry_budget, 2 (attempt 2, I2) ------
budget="$(awk '/^stages:/ {s=1; next} s && /^[^ #]/ {s=0} s && /^  execute:/ {e=1; next} e && /^  [^ ]/ {e=0} e && /^    retry_budget:/ {print $2}' "${HERE}/../factory.yaml")"
result $(( budget == 2 )) "factory.yaml stages.execute.retry_budget is 2 (two execute attempts per item)" "got '${budget}'"
grep -q 'retry_budget' "${HERE}/../skills/factory-run/SKILL.md"; result $(( $? == 0 )) "/factory-run names execute's retry_budget from factory.yaml"

# reopen to an earlier stage than execute is not an attempt.
mk "${T}/rs/7" review 2
out="$("${MS}" reopen "${T}/rs/7/manifest.md" spec "gap" 2>&1)"; rc=$?
result $(( rc == 0 )) "reopen to spec after two attempts: not an execute attempt, allowed" "rc=${rc} ${out}"

echo "manifest-rules: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
