#!/usr/bin/env bash
# Tests for the two queue reads of scripts/tracker-gh.sh (factory#141, A2 a):
# `queue-fields OWNER/REPO` and `sub-issues OWNER/REPO NUMBER`. `gh` is stubbed
# on PATH, serving fixture pages; the adapter itself is never stubbed. Each
# refusal is a fail-closed row: exit 2 (4 when deferred) and nothing on stdout.
# Usage: scripts/tests/tracker-gh-queue.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
G="${HERE}/tracker-gh.sh"

mkdir -p "${T}/bin"
cat >"${T}/bin/gh" <<'SH'
#!/usr/bin/env bash
echo "$*" >>"${STUB}/calls.log"
q=""; after=""; for a in "$@"; do case "$a" in query=*) q="${a#query=}" ;; after=*) after="${a#after=}" ;; esac; done
inc=0; for a in "$@"; do [[ "$a" == --include ]] && inc=1; done
hdr() { [[ ${inc} -eq 1 ]] && printf 'HTTP/2.0 %s\r\nX-Ratelimit-Reset: 4102444800\r\n\r\n' "$1"; return 0; }
[[ "$1" == api && "$2" == graphql ]] || { echo "stub: unexpected gh $*" >&2; exit 9; }
case "${q}" in
  *projectsV2*) hdr "200 OK"; echo '{"data":{"repository":{"projectsV2":{"nodes":[{"number":9,"id":"PROJ_9","closed":false,"field":{"id":"F","options":[]}}]}},"rateLimit":{"cost":1}}}' ;;
  *subIssuesSummary*|*subIssues\(first*)
    f="${STUB}/page-${after:-first}"; [[ "${q}" == *subIssues\(first* ]] && f="${STUB}/subs"
    if [[ -f "${f}.err" ]]; then hdr "$(cat "${f}.status" 2>/dev/null || echo '200 OK')"; cat "${f}.err" >&2; exit 1; fi
    hdr "200 OK"; cat "${f}" ;;
  *) echo "stub: unexpected query" >&2; exit 9 ;;
esac
SH
chmod +x "${T}/bin/gh"
export PATH="${T}/bin:${PATH}" FACTORY_SESSION_ID=sess-Q FACTORY_TRACKER_BUDGET=1000
pass=0; fail=0
fresh() { STUB="${T}/s$1"; mkdir -p "${STUB}"; : >"${STUB}/calls.log"; export STUB TRACKER_CACHE_DIR="${T}/cache$1"; }
# run NAME WANT_RC WANT_STDOUT CMD...: stdout and the exit compared; stderr kept apart.
run() {
  local name="$1" want="$2" wout="$3"; shift 3
  out="$("$@" 2>"${STUB}/err")"; rc=$?
  # A refusal must name itself (REFUSED), and a usage row must print the
  # usage: an exit 2 alone could be either.
  local why=ok
  if [[ "${name}" == *usage* ]]; then grep -q '^Usage:' "${STUB}/err" || why=no-usage
  elif [[ "${name}" == *"bad input"* ]]; then grep -q 'must be' "${STUB}/err" || why=no-must-be
  elif [[ ${want} -eq 2 ]]; then grep -q 'REFUSED' "${STUB}/err" || why=no-REFUSED; fi
  if [[ ${rc} -eq ${want} && "${out}" == "${wout}" && "${why}" == ok ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s="FAIL(${why})"; fi
  printf '%-4s %-60s want=%s/[%s] got=%s/[%s] %s\n' "${s}" "${name}" "${want}" "${wout//$'\n'/|}" "${rc}" "${out//$'\n'/|}" "$(tr '\n' ' ' <"${STUB}/err" | cut -c1-120)"
}
says() { # name pattern: stderr of the last run names the reason
  if grep -q -- "$2" "${STUB}/err"; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-60s\n' "${s}" "$1"
}
rl='"rateLimit":{"cost":1,"resetAt":"2026-12-13T00:00:00Z"}'
node() { # number phase order subs [repo]: one Issue item; phase/order "null" for none
  local p o; [[ "$2" == null ]] && p=null || p="{\"name\":\"$2\"}"; [[ "$3" == null ]] && o=null || o="{\"number\":$3}"
  printf '{"content":{"__typename":"Issue","number":%s,"repository":{"nameWithOwner":"%s"},"subIssuesSummary":{"total":%s}},"phase":%s,"order":%s}' "$1" "${5:-acme/factory}" "$4" "${p}" "${o}"
}
page() { # file hasNext cursor nodes...
  local f="$1" h="$2" c="$3"; shift 3
  local IFS=,; printf '{"data":{"node":{"items":{"pageInfo":{"hasNextPage":%s,"endCursor":%s},"nodes":[%s]}}},%s}\n' "${h}" "${c}" "$*" "${rl}" >"${f}"
}

# ---- queue-fields: the good read, over two pages --------------------------
fresh 1
page "${STUB}/page-first" true '"C1"' "$(node 11 2 151 0)" "$(node 16 2 30 3)" \
  '{"content":{"__typename":"PullRequest"},"phase":null,"order":null}' '{"content":{"__typename":"DraftIssue"},"phase":null,"order":null}' \
  "$(node 5 2 21 0 acme/app)" '{"content":null,"phase":null,"order":null}'
page "${STUB}/page-C1" false null "$(node 86 2 23.5 0)" "$(node 94 Later null 0 Acme/Factory)" "$(node 7 null null 0)"
run "queue-fields: this repo's issues, both pages, TSV" 0 $'11\t2\t151\t0\n16\t2\t30\t3\n86\t2\t23.5\t0\n94\tLater\t\t0\n7\t\t\t0' "${G}" queue-fields acme/factory
n="$(grep -c 'subIssuesSummary' "${STUB}/calls.log")"
if [[ "${n}" -eq 2 ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi; printf '%-4s %-60s got=%s\n' "${s}" "queue-fields: one query per page (2)" "${n}"
led="$(cat "${TRACKER_CACHE_DIR}"/ledger-sess-Q.tsv 2>/dev/null | grep -c 'queue-fields')"
if [[ "${led}" -eq 2 ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi; printf '%-4s %-60s got=%s\n' "${s}" "queue-fields: each page in the ledger" "${led}"

# ---- queue-fields: fail closed (exit 2, nothing printed) ------------------
fresh 2; page "${STUB}/page-first" false null "$(node 5 2 21 0 acme/app)"
run "empty (no issue of this repo) -> 2, nothing printed" 2 "" "${G}" queue-fields acme/factory
says "empty: says so" "no issue"
fresh 3; echo 'not json {' >"${STUB}/page-first"
run "malformed: not JSON -> 2" 2 "" "${G}" queue-fields acme/factory
fresh 4; printf '{"data":{"node":{"items":{"pageInfo":{"hasNextPage":false},"nodes":{}}}},%s}\n' "${rl}" >"${STUB}/page-first"
run "malformed: nodes not a list -> 2" 2 "" "${G}" queue-fields acme/factory
fresh 5; printf '{"data":{"node":{"items":{"nodes":[%s]}}},%s}\n' "$(node 11 2 151 0)" "${rl}" >"${STUB}/page-first"
run "malformed: no pageInfo -> 2" 2 "" "${G}" queue-fields acme/factory
fresh 6; page "${STUB}/page-first" true null "$(node 11 2 151 0)"
run "malformed: hasNextPage with no endCursor -> 2" 2 "" "${G}" queue-fields acme/factory
fresh 7; page "${STUB}/page-first" false null '{"content":{"__typename":"Issue","number":"11","repository":{"nameWithOwner":"acme/factory"},"subIssuesSummary":{"total":0}},"phase":null,"order":null}'
run "malformed: number a string -> 2" 2 "" "${G}" queue-fields acme/factory
fresh 8; page "${STUB}/page-first" false null '{"content":{"__typename":"Issue","number":11,"repository":{"nameWithOwner":"acme/factory"},"subIssuesSummary":{"total":0}},"phase":null,"order":{"number":"151"}}'
run "malformed: order a string -> 2" 2 "" "${G}" queue-fields acme/factory
fresh 9; page "${STUB}/page-first" false null '{"content":{"__typename":"Issue","number":11,"repository":{"nameWithOwner":"acme/factory"},"subIssuesSummary":{"total":0}},"phase":{},"order":null}'
run "malformed: Phase set but not a single-select -> 2" 2 "" "${G}" queue-fields acme/factory
fresh 10; page "${STUB}/page-first" false null '{"content":{"__typename":"Issue","number":11,"repository":{"nameWithOwner":"acme/factory"}},"phase":null,"order":null}'
run "malformed: no subIssuesSummary -> 2" 2 "" "${G}" queue-fields acme/factory
fresh 11; page "${STUB}/page-first" false null "$(node 11 2 151 0)" "$(node 12 2 152 0)"; sed -i.b 's/^{"data"/{"errors":[{"message":"partial"}],"data"/' "${STUB}/page-first"; rm -f "${STUB}/page-first.b"
run "GraphQL errors in a 200 response -> 2" 2 "" "${G}" queue-fields acme/factory
fresh 12; echo 'GraphQL: Could not resolve to a node with the global id of PROJ_9' >"${STUB}/page-first.err"
run "GraphQL error (gh exit 1) -> 2" 2 "" "${G}" queue-fields acme/factory
fresh 13; page "${STUB}/page-first" true '"C1"' "$(node 11 2 151 0)"; echo 'garbage' >"${STUB}/page-C1"
run "page 2 malformed after a good page 1 -> 2, nothing printed" 2 "" "${G}" queue-fields acme/factory
fresh 14; echo 'GraphQL: API rate limit exceeded for user ID 1.' >"${STUB}/page-first.err"; echo '403 Forbidden' >"${STUB}/page-first.status"
run "rate-limited, reset far away -> 4 (deferred), nothing printed" 4 "" "${G}" queue-fields acme/factory
fresh 15; mkdir -p "${TRACKER_CACHE_DIR}"; printf '%s\t1000\ttest\n' "$(date +%s)" >"${TRACKER_CACHE_DIR}/ledger-sess-Q.tsv"
run "budget spent -> 4, no call" 4 "" "${G}" queue-fields acme/factory
fresh 16
run "queue-fields with no repo -> usage 2" 2 "" "${G}" queue-fields
run "queue-fields with two args -> usage 2" 2 "" "${G}" queue-fields acme/factory 5
run "queue-fields bad repo -> 2, bad input" 2 "" "${G}" queue-fields 'acme factory'

# A2 (a)'s condition: every read of the response goes through jq, no
# hand-rolled parsing (awk, sed, cut, grep, read, IFS splitting) in the two ops.
body="$(sed -n '/^queue_fields() {/,/^}/p; /^sub_issues() {/,/^}/p' "${G}")"
cmd='(^|[|;&(]|\$\()[[:space:]]*(awk|sed|cut|grep|read|tr|head|tail)([[:space:]]|$)|IFS='
if [[ -n "${body}" ]] && ! grep -Eq "${cmd}" <<<"${body}" && grep -Eq "${cmd}" <<<"x=\"\$(cut -f1 <<<y)\""; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-60s\n' "${s}" "queue_fields, sub_issues: parsing only through jq (the check catches a cut)"

# ---- sub-issues ---------------------------------------------------------------
fresh 20; printf '{"data":{"repository":{"issue":{"subIssues":{"totalCount":2,"nodes":[{"number":104,"repository":{"nameWithOwner":"acme/factory"}},{"number":24,"repository":{"nameWithOwner":"acme/factory"}}]}}}},%s}\n' "${rl}" >"${STUB}/subs"
run "sub-issues of a parent: OWNER/REPO#N lines" 0 $'acme/factory#104\nacme/factory#24' "${G}" sub-issues acme/factory 16
fresh 21; printf '{"data":{"repository":{"issue":{"subIssues":{"totalCount":0,"nodes":[]}}}},%s}\n' "${rl}" >"${STUB}/subs"
run "sub-issues of a leaf: nothing, exit 0" 0 "" "${G}" sub-issues acme/factory 141
fresh 22; printf '{"data":{"repository":{"issue":null}},%s}\n' "${rl}" >"${STUB}/subs"
run "sub-issues: no such issue -> 2" 2 "" "${G}" sub-issues acme/factory 99999
fresh 23; echo '{]' >"${STUB}/subs"
run "sub-issues: malformed -> 2" 2 "" "${G}" sub-issues acme/factory 16
fresh 24; printf '{"data":{"repository":{"issue":{"subIssues":{"totalCount":101,"nodes":[]}}}},%s}\n' "${rl}" >"${STUB}/subs"
run "sub-issues: more than one page (101) -> 2" 2 "" "${G}" sub-issues acme/factory 16
fresh 25; printf '{"data":{"repository":{"issue":{"subIssues":{"totalCount":2,"nodes":[{"number":104,"repository":{"nameWithOwner":"acme/factory"}}]}}}},%s}\n' "${rl}" >"${STUB}/subs"
run "sub-issues: count and list disagree -> 2" 2 "" "${G}" sub-issues acme/factory 16
fresh 26; echo 'GraphQL: Something went wrong' >"${STUB}/subs.err"
run "sub-issues: GraphQL error -> 2" 2 "" "${G}" sub-issues acme/factory 16
fresh 27
run "sub-issues: number not a number -> 2, bad input" 2 "" "${G}" sub-issues acme/factory x

echo "tracker-gh-queue: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
