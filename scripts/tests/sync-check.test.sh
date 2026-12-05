#!/usr/bin/env bash
# Tests for scripts/sync-check.sh on fixture manifests and a fixture Project.
# Usage: scripts/tests/sync-check.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
cat >"${T}/items.json" <<'JSON'
{"items":[
 {"id":"I40","repository":"https://github.com/acme/app","stage":"review","content":{"number":40}},
 {"id":"I41","repository":"https://github.com/acme/app","stage":"spec","content":{"number":41}},
 {"id":"F40","repository":"https://github.com/acme/factory","stage":"done","content":{"number":40}}
]}
JSON
export TRACKER_ITEMS_JSON="${T}/items.json" TRACKER_PROJECT=9
man() { printf -- '---\nid: %s\nstage: %s\nrepo: acme/app\npr: %s\n---\n' "$2" "$3" "$4" >"${T}/$1"; }
man m40-review.md 40 review https://github.com/acme/app/pull/1
man m40-done.md   40 done   https://github.com/acme/app/pull/1
man m41.md        41 execute null
man m41-spec.md   41 spec   null
man m99.md        99 spec   null
# #64: a done item closed as a duplicate (closed_as, superseded_by) on a closed issue.
printf -- '---\nid: 40\nstage: done\nrepo: acme/factory\npr: null\nclosed_as: duplicate\nsuperseded_by: acme/factory#55\n---\n' >"${T}/f40-duplicate.md"

pass=0; fail=0
check() { # name want-exit env... -- manifest
  local name="$1" want="$2"; shift 2
  out="$(env "$@" 2>&1)"; rc=$?
  if [[ ${rc} -eq ${want} ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-56s want=%s got=%s\n' "${s}" "${name}" "${want}" "${rc}"
  [[ ${s} == PASS ]] || sed 's/^/       /' <<<"${out}"
}
S="${HERE}/sync-check.sh"
# The failing case, shaped like RMP #40 after PR #41 merged.
check "review + merged PR: stale"                1 SYNC_PR_STATE=MERGED SYNC_ISSUE_STATE=OPEN "${S}" "${T}/m40-review.md"
check "review + open PR: in sync"                0 SYNC_PR_STATE=OPEN   SYNC_ISSUE_STATE=OPEN "${S}" "${T}/m40-review.md"
check "manifest done, Project review: mismatch"  1 SYNC_ISSUE_STATE=CLOSED "${S}" "${T}/m40-done.md"
check "manifest execute, Project spec: mismatch" 1 SYNC_ISSUE_STATE=OPEN "${S}" "${T}/m41.md"
check "manifest spec, Project spec: in sync"     0 SYNC_ISSUE_STATE=OPEN "${S}" "${T}/m41-spec.md"
check "issue closed, stage spec: mismatch"       1 SYNC_ISSUE_STATE=CLOSED "${S}" "${T}/m41-spec.md"
check "item not on the Project"                  1 SYNC_ISSUE_STATE=OPEN "${S}" "${T}/m99.md"
check "done, closed_as duplicate, issue CLOSED: in sync" 0 SYNC_ISSUE_STATE=CLOSED "${S}" "${T}/f40-duplicate.md"
check "no manifest argument: usage"              2 "${S}"

echo "sync-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
