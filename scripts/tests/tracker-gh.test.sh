#!/usr/bin/env bash
# Tests for scripts/tracker-gh.sh lookups, on a fixture Project where two repos
# share issue numbers (phase 10 friction 1). Usage: scripts/tests/tracker-gh.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT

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

# ---- #26: narrow reads, a cache of fixed ids, a cost ledger and its budget,
# bounded back-off, and closing as its own operation. `gh` is stubbed on PATH
# (counting every call); the adapter itself is never stubbed.
unset TRACKER_ITEMS_JSON TRACKER_PROJECT
B="${T}/b"; mkdir -p "${B}/bin"
cat >"${B}/bin/gh" <<'SH'
#!/usr/bin/env bash
echo "$*" >>"${STUB}/calls.log"
q=""; after=""; for a in "$@"; do case "$a" in query=*) q="${a#query=}" ;; after=*) after="${a#after=}" ;; esac; done
rl='"rateLimit":{"cost":1,"resetAt":"2026-11-29T21:00:00Z"}'
inc=0; for a in "$@"; do [[ "$a" == -i || "$a" == --include ]] && inc=1; done
hdr() { [[ ${inc} -eq 1 ]] && printf 'HTTP/2.0 %s\r\nX-Ratelimit-Remaining: 0\r\nX-Ratelimit-Reset: %s\r\n\r\n' "$1" "$(cat "${STUB}/hreset" 2>/dev/null || echo 4102444800)"; return 0; }
if [[ "$1" == api && "$2" == graphql ]]; then
  # A refusal: rl.n counts how many; rl.on (when present) limits it to queries holding that text.
  n=$(( $(cat "${STUB}/rl.n" 2>/dev/null || echo 0) )); on="$(cat "${STUB}/rl.on" 2>/dev/null || true)"
  if [[ ${n} -gt 0 && ( -z "${on}" || "${q}" == *"${on}"* ) ]]; then echo $((n-1)) >"${STUB}/rl.n"; hdr "403 Forbidden"; echo "GraphQL: API rate limit exceeded for user ID 1." >&2; exit 1; fi
  hdr "200 OK"
  case "${q}" in
    *updateProjectV2ItemFieldValue*)
      for a in "$@"; do case "$a" in f=*) f="${a#f=}" ;; o=*) o="${a#o=}" ;; esac; done
      [[ "${f}" == FIELD_STAGE ]] || { echo "GraphQL: Could not resolve to a node with the global id of '${f}'" >&2; exit 1; }
      case "${o}" in OPT_review) echo review >"${STUB}/stage" ;; OPT_done) echo done >"${STUB}/stage" ;; OPT_spec) echo spec >"${STUB}/stage" ;; esac
      echo '{"data":{"updateProjectV2ItemFieldValue":{"projectV2Item":{"id":"ITEM_A5"}}}}' ;;
    *projectsV2*) printf '{"data":{"repository":{"projectsV2":{"nodes":[{"number":9,"id":"PROJ_9","closed":false,"field":{"id":"FIELD_STAGE","options":[{"id":"OPT_spec","name":"spec"},{"id":"OPT_review","name":"review"},{"id":"OPT_done","name":"done"}]}}]}},%s}}\n' "${rl}" ;;
    *'$iid'*) printf '{"data":{"node":{"fieldValueByName":{"name":"%s"}},%s}}\n' "$(cat "${STUB}/stage")" "${rl}" ;;
    *items\(first*)
      if [[ -z "${after}" ]]; then
        printf '{"data":{"node":{"items":{"pageInfo":{"hasNextPage":true,"endCursor":"C1"},"nodes":[{"id":"ITEM_F5","content":{"number":5,"repository":{"nameWithOwner":"acme/factory"}},"fieldValueByName":{"name":"spec"}},{"id":"ITEM_A3","content":{"number":3,"repository":{"nameWithOwner":"acme/app"}},"fieldValueByName":null}]}},%s}}\n' "${rl}"
      else
        printf '{"data":{"node":{"items":{"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":[{"id":"ITEM_A5","content":{"number":5,"repository":{"nameWithOwner":"Acme/App"}},"fieldValueByName":{"name":"%s"}}]}},%s}}\n' "$(cat "${STUB}/stage")" "${rl}"
      fi ;;
    *) echo "stub: unexpected query" >&2; exit 9 ;;
  esac
elif [[ "$1" == api && "$2" == rate_limit ]]; then printf '{"resources":{"graphql":{"reset":%s}}}\n' "$(cat "${STUB}/reset")"
elif [[ "$1" == issue && "$2" == close ]]; then echo closed >"${STUB}/issue"
elif [[ "$1" == issue && "$2" == view ]]; then [[ -f "${STUB}/issue" ]] && echo CLOSED || echo OPEN
elif [[ "$1" == project ]]; then echo "stub: gh project $2 is the old full read" >&2; exit 9
else echo "stub: unexpected gh $*" >&2; exit 9; fi
SH
chmod +x "${B}/bin/gh"
OLDPATH="${PATH}"; export PATH="${B}/bin:${PATH}" FACTORY_SESSION_ID=sess-T TRACKER_CACHE_DIR="${B}/cache"
printf 'FACTORY_REPOS=()\n' >"${B}/config"; export FACTORY_CONFIG="${B}/config"
fresh() { STUB="${B}/s$1"; rm -rf "${STUB}"; mkdir -p "${STUB}"; echo review >"${STUB}/stage"; : >"${STUB}/calls.log"; export STUB; }
calls() { grep -c -- "$1" "${STUB}/calls.log" || true; }
is() { # name got want
  if [[ "$2" == "$3" ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-52s want=%s got=%s\n' "${s}" "$1" "$3" "$2"
}
G="${HERE}/tracker-gh.sh"

fresh 1; rm -rf "${TRACKER_CACHE_DIR}"
check "get-stage acme/app#5 (cold cache)"        0 review "${G}" get-stage acme/app 5
is    "get-stage: no full list read"             "$(calls 'project item-list')" 0
fresh 2
check "get-stage again (warm cache)"             0 review "${G}" get-stage acme/app 5
is    "warm get-stage: GraphQL calls (2 item pages)" "$(calls 'api graphql')" 2
check "repo match ignores case; number alone never matches" 0 ITEM_A5 "${G}" item acme/app 5
check "acme/app#9 not on the board -> 1"         1 "" "${G}" item acme/app 9
fresh 3
check "set-stage acme/app#5 spec (warm)"         0 spec "${G}" set-stage acme/app 5 spec
is    "set-stage: no full list read"             "$(calls 'project item-list')" 0
is    "set-stage: GraphQL calls (2 pages + write + read-back)" "$(calls 'api graphql')" 4
fresh 4
check "set-stage ... done"                       0 done "${G}" set-stage acme/app 5 done
is    "set-stage done never closes the issue"    "$(calls 'issue close')" 0
check "close acme/app 5"                          0 CLOSED "${G}" close acme/app 5
is    "close: one gh issue close"                "$(calls 'issue close')" 1
check "close without a number -> usage"          2 "" "${G}" close acme/app
# #64: close takes a reason (completed by default, not planned, duplicate).
is    "close with no reason: --reason completed" "$(calls '--reason completed')" 1
fresh 4b
check "close acme/app 5 'not planned'"           0 CLOSED "${G}" close acme/app 5 "not planned"
is    "close: --reason not planned reaches gh"   "$(calls '--reason not planned')" 1
fresh 4c
check "close acme/app 5 duplicate"               0 CLOSED "${G}" close acme/app 5 duplicate
is    "close: --reason duplicate reaches gh"     "$(calls '--reason duplicate')" 1
fresh 4d
check "close with an unknown reason -> 2"        2 "" "${G}" close acme/app 5 merged
is    "unknown reason: no gh issue close"        "$(calls 'issue close')" 0

# A stale cached field id: the write fails, the cache is dropped, re-read once.
fresh 5; f="$(ls "${TRACKER_CACHE_DIR}"/*.ids 2>/dev/null | head -1)"
if [[ -n "${f}" ]]; then sed -i.b 's/FIELD_STAGE/FIELD_OLD/' "${f}"; rm -f "${f}.b"; fi
o="$("${G}" set-stage acme/app 5 spec 2>"${STUB}/err")"; rc=$?
is    "stale cached field id: re-read once, then the write lands" "${rc}/${o}" "0/spec"
is    "the stale-id retry is reported on stderr" "$(grep -c 're-read them and it landed' "${STUB}/err")" 1
is    "stale cache: ids re-read once"            "$(calls 'projectsV2')" 1

# Back-off: a refusal with the reset 2 s away waits once and retries.
fresh 6; echo 1 >"${STUB}/rl.n"; echo $(( $(date +%s) + 2 )) >"${STUB}/hreset"
o="$("${G}" get-stage acme/app 5 2>"${STUB}/err")"; rc=$?
is    "rate-limited, reset 2 s away: waits, then passes" "${rc}/${o}" "0/review"
is    "the wait is announced on stderr"          "$(grep -c 'waiting' "${STUB}/err")" 1
fresh 7; echo 1 >"${STUB}/rl.n"; echo $(( $(date +%s) + 1800 )) >"${STUB}/hreset"
check "rate-limited, reset 30 min away: deferred, 4" 4 "" "${G}" get-stage acme/app 5
is    "deferred: no wait, one GraphQL call"      "$(calls 'api graphql')" 1
fresh 8; echo 5 >"${STUB}/rl.n"; echo $(( $(date +%s) + 1 )) >"${STUB}/hreset"
check "refused again on the retry: 4"            4 "" "${G}" get-stage acme/app 5
is    "never loops: exactly 2 GraphQL calls"     "$(calls 'api graphql')" 2

# The budget: a ledger per session, the limit from local config (default 1000).
fresh 9; mkdir -p "${TRACKER_CACHE_DIR}"; printf '%s\t1000\ttest\n' "$(date +%s)" >"${TRACKER_CACHE_DIR}/ledger-sess-T.tsv"
check "1000 points spent this hour (default budget): 4" 4 "" "${G}" get-stage acme/app 5
is    "budget spent: no gh call at all"          "$(grep -c . "${STUB}/calls.log" || true)" 0
fresh 10; printf '%s\t990\ttest\n' "$(date +%s)" >"${TRACKER_CACHE_DIR}/ledger-sess-T.tsv"
check "990 spent, default budget: passes"        0 review "${G}" get-stage acme/app 5
fresh 11; printf '%s\t50\ttest\n' "$(date +%s)" >"${TRACKER_CACHE_DIR}/ledger-sess-T.tsv"
printf 'FACTORY_REPOS=()\nFACTORY_TRACKER_BUDGET=50\n' >"${B}/config"
check "FACTORY_TRACKER_BUDGET=50 in config, 50 spent: 4" 4 "" "${G}" get-stage acme/app 5
# factory#134 Q4: a refused config (exit 3) is not read as "no budget set": the
# default budget would spend points the config may have limited. Refused, no gh call.
fresh 11r; printf 'FACTORY_REPOS=()\nFACTORY_TRACKER_BUDGET=50\nFACTORY_TRACKER_BUDGET=60\n' >"${B}/config"
check "#134 a refused config: refused (1), names it" 1 "" "${G}" get-stage acme/app 5
is    "#134 a refused config: no gh call at all" "$(grep -c . "${STUB}/calls.log" || true)" 0
fresh 11n; FACTORY_CONFIG="${B}/none" "${G}" get-stage acme/app 5 >/dev/null 2>&1
is    "#134 no config (exit 2): the default budget, the read goes" "$(calls 'api graphql' | awk '{print ($1>0)}')" 1
printf 'FACTORY_REPOS=()\n' >"${B}/config"
fresh 12; printf '%s\t5000\told\n' "$(( $(date +%s) - 4000 ))" >"${TRACKER_CACHE_DIR}/ledger-sess-T.tsv"
check "spend older than an hour doesn't count"   0 review "${G}" get-stage acme/app 5
is    "each call's cost is recorded"             "$(awk -F'\t' '$3!="old"' "${TRACKER_CACHE_DIR}/ledger-sess-T.tsv" | grep -c .)" 2

# Review attempt 1, F1: the cache's age is the fetch time stored in the file,
# not the file's mtime (GNU and BSD stat differ; a touched file isn't fresh).
fresh 13; c="${TRACKER_CACHE_DIR}/acme_app.ids"
jq -c --argjson t "$(( $(date +%s) - 90000 ))" '. + {fetched: $t}' "${c}" >"${c}.n" && mv "${c}.n" "${c}"
"${G}" get-stage acme/app 5 >/dev/null 2>&1
is    "a cache fetched 25 h ago is re-read, whatever its mtime" "$(calls 'projectsV2')" 1
fresh 14; "${G}" get-stage acme/app 5 >/dev/null 2>&1
is    "a cache fetched just now is not re-read"  "$(calls 'projectsV2')" 0

# Review attempt 1, F2: the reset time comes from the refused response's own
# X-RateLimit-Reset header, never from REST /rate_limit.
fresh 15; echo 1 >"${STUB}/rl.n"; echo $(( $(date +%s) + 2 )) >"${STUB}/hreset"; echo $(( $(date +%s) + 1800 )) >"${STUB}/reset"
o="$("${G}" get-stage acme/app 5 2>/dev/null)"; rc=$?
is    "reset from the refused response's header (2 s), not REST (30 min)" "${rc}/${o}" "0/review"
is    "REST /rate_limit is never read"           "$(calls 'api rate_limit')" 0

# Review attempt 1, F3: a deferral during the write keeps its message, and no
# temp file is left behind.
fresh 16; mkdir -p "${STUB}/tmp"; echo 5 >"${STUB}/rl.n"; echo updateProjectV2ItemFieldValue >"${STUB}/rl.on"; echo $(( $(date +%s) + 1800 )) >"${STUB}/hreset"
TMPDIR="${STUB}/tmp" "${G}" set-stage acme/app 5 spec >/dev/null 2>"${STUB}/err"; rc=$?
is    "write rate-limited, reset 30 min away: 4"  "${rc}" 4
is    "the deferral message reaches the caller"  "$(grep -c 'deferred until' "${STUB}/err")" 1
is    "no temp file left behind"                 "$(ls -A "${STUB}/tmp" | grep -c .)" 0

# Review attempt 1, N5: the item on page 1, warm cache: page, write, read-back.
fresh 17; echo spec >"${STUB}/stage"; "${G}" get-stage acme/factory 5 >/dev/null 2>&1; : >"${STUB}/calls.log"   # warm acme/factory's cache
check "set-stage acme/factory#5 review (page 1, warm)" 0 review "${G}" set-stage acme/factory 5 review
is    "one page, warm: exactly 3 GraphQL calls"  "$(calls 'api graphql')" 3

# #218 (b): the board write hangs (B23, a dead connection). It ends at its
# limit with a reason that names the call, the write isn't sent twice, and
# nothing of it is left running.
mkdir -p "${B}/hang"
cat >"${B}/hang/gh" <<SH
#!/usr/bin/env bash
case "\$*" in *updateProjectV2ItemFieldValue*) echo hung >>"\${STUB}/hung"; sleep 12 & echo "\$\$ \$!" >"\${STUB}/pids"; wait; echo "dead connection" >&2; exit 1 ;; esac
exec "${B}/bin/gh" "\$@"
SH
chmod +x "${B}/hang/gh"
fresh 18; t0="$(date +%s)"
o="$(PATH="${B}/hang:${PATH}" FACTORY_NET_TIMEOUT=1 "${G}" set-stage acme/app 5 spec 2>"${STUB}/err")"; rc=$?
took=$(( $(date +%s) - t0 ))
is    "hung board write: refused, 1"             "${rc}/${o}" "1/"
is    "hung board write: ends at its limit"      "$([[ ${took} -lt 10 ]] && echo yes || echo "no, ${took} s")" yes
is    "the reason names the call and its limit"  "$(grep -c 'gh api graphql: no answer in 1s' "${STUB}/err")" 1
is    "the hung write isn't sent again"          "$(grep -c . "${STUB}/hung")" 1
left=0; read -r p1 p2 <"${STUB}/pids"; for p in "${p1}" "${p2}"; do kill -0 "${p}" 2>/dev/null && left=$((left+1)); done
is    "hung board write: no process left"        "${left}" 0
check "a limit that isn't 1 to 600: refused"     1 "" env FACTORY_NET_TIMEOUT=0 "${G}" pr-state https://github.com/acme/app/pull/1
export PATH="${OLDPATH}"

echo "tracker-gh: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
