#!/usr/bin/env bash
# Tests for scripts/tracker-gh.sh lookups, on a fixture Project where two repos
# share issue numbers (phase 10 friction 1). Usage: scripts/tests/tracker-gh.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
T="$(mktemp -d)"; trap 'rm -rf "${T}"' EXIT

# factory#3, factory#5 and rmp#5 on one board, in item-list's JSON shape.
cat >"${T}/items.json" <<'JSON'
{"items":[
 {"id":"ITEM_F3","repository":"https://github.com/acme/factory","stage":"context","content":{"number":3,"type":"Issue"}},
 {"id":"ITEM_F5","repository":"https://github.com/acme/factory","stage":"spec","content":{"number":5,"type":"Issue"}},
 {"id":"ITEM_R5","repository":"https://github.com/acme/app","stage":"review","content":{"number":5,"type":"Issue"}}
]}
JSON
export TRACKER_ITEMS_JSON="${T}/items.json" TRACKER_PROJECT=9

pass=0; fail=0
check() { # name want-exit want-out cmd...
  local name="$1" want="$2" wout="$3"; shift 3
  out="$("$@" 2>&1)"; rc=$?
  if [[ ${rc} -eq ${want} && ( -z "${wout}" || "${out}" == "${wout}" ) ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-52s want=%s/%s got=%s/%s\n' "${s}" "${name}" "${want}" "${wout:-*}" "${rc}" "${out//$'\n'/ }"
}

# The failing case: the old number-only lookup (adapter v0.3) on this board.
old() { jq -r --argjson n "$1" '.items[] | select(.content.number==$n) | .id' "${T}/items.json" | paste -sd' ' -; }
check "old lookup, app#3: returns factory's item (wrong)" 0 "ITEM_F3" old 3
check "old lookup, #5: returns two items (ambiguous)"     0 "ITEM_F5 ITEM_R5" old 5

# The new lookup takes repo and number together.
check "app#5 -> its own item"              0 ITEM_R5 "${HERE}/tracker-gh.sh" item acme/app 5
check "factory#5 -> its own item"          0 ITEM_F5 "${HERE}/tracker-gh.sh" item acme/factory 5
check "app#3 (not on board) -> refused"    1 ""      "${HERE}/tracker-gh.sh" item acme/app 3
check "repo match ignores case"            0 ITEM_F3 "${HERE}/tracker-gh.sh" item ACME/Factory 3
check "get-stage app#5"                    0 review  "${HERE}/tracker-gh.sh" get-stage acme/app 5
check "get-stage factory#5"                0 spec    "${HERE}/tracker-gh.sh" get-stage acme/factory 5
check "number alone -> usage error"        2 ""      "${HERE}/tracker-gh.sh" item 5
check "bad repo -> usage error"            2 ""      "${HERE}/tracker-gh.sh" item app 5

# A failed or garbled Project read is an error, never "found 0" (phase 11:
# a rate-limited read let set-stage reach item-edit with an empty id).
printf 'GraphQL: API rate limit exceeded\n' >"${T}/ratelimited.json"
check "unreadable item list -> error, not 'found 0'" 1 "" env TRACKER_ITEMS_JSON="${T}/ratelimited.json" "${HERE}/tracker-gh.sh" item acme/app 5
out="$(TRACKER_ITEMS_JSON="${T}/ratelimited.json" "${HERE}/tracker-gh.sh" item acme/app 5 2>&1)"
if grep -q "not valid item-list JSON" <<<"${out}"; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-52s\n' "${s}" "says the read failed, nothing written"

echo "tracker-gh: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
