#!/usr/bin/env bash
# Sync check: compare a work item's manifest with its tracker before acting on it.
# The manifest owns stage (adapters/tracker.md); the tracker mirrors it. Fails when
#   1. the tracker's Stage differs from the manifest's stage;
#   2. the manifest says execute or review but its PR is merged (stage is stale:
#      the merge moves work to verify);
#   3. the manifest says done but the issue is open, or not done but closed.
# Came from phase 10 friction 8: RMP #40 still read review after PR #41 merged.
#
# Usage: scripts/sync-check.sh MANIFEST
# Test seams: TRACKER_ITEMS_JSON and TRACKER_PROJECT (see tracker-gh.sh),
# SYNC_PR_STATE and SYNC_ISSUE_STATE replace the two gh reads with a fixture value.
#
# Exit 0: in sync. Exit 1: out of sync (each mismatch printed). Exit 2: usage,
# a manifest without repo, id and stage, or MANIFEST is one
# `manifest.sh get` refuses (factory#168): its 2 (a manifest it can't read)
# and its 3 (a refused pin) and 127 (no bin/factory; run make install) pass
# through unchanged (factory#138).
# Exit 4: the tracker read was deferred (the session's GraphQL budget is spent, or
# a rate limit; scripts/tracker-gh.sh): sync is unknown, so don't act on the item.
set -euo pipefail
[[ $# -eq 1 ]] || { echo "usage: sync-check.sh MANIFEST" >&2; exit 2; }
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
m="$1"; get() { "${HERE}/manifest.sh" get "${m}" "$1"; }

repo="$(get repo)"; id="$(get id)"; stage="$(get stage)"; pr="$(get pr)"
[[ -n "${repo}" && -n "${id}" && -n "${stage}" ]] || { echo "sync-check: ${m} needs repo, id and stage" >&2; exit 2; }
id="${id##*#}"   # accept repo-qualified ids such as factory#3

bad=0
rc=0; mirror="$("${HERE}/tracker-gh.sh" get-stage "${repo}" "${id}")" || rc=$?
if [[ ${rc} -eq 4 ]]; then echo "sync-check: ${repo}#${id}: tracker read deferred (budget or rate limit); sync unknown" >&2; exit 4; fi
[[ ${rc} -eq 0 ]] || { echo "sync-check: ${repo}#${id}: its Stage can't be read (the reason is above, if there is one; else it is not on its Project)" >&2; exit 1; }
if [[ "${mirror}" != "${stage}" ]]; then
  echo "sync-check: ${repo}#${id}: tracker Stage '${mirror:-unset}' != manifest stage '${stage}'" >&2; bad=1
fi
if [[ -n "${pr}" && ( "${stage}" == execute || "${stage}" == review ) ]]; then
  prs="${SYNC_PR_STATE:-$("${HERE}/tracker-gh.sh" pr-state "${pr}")}"
  if [[ "${prs}" == MERGED ]]; then
    echo "sync-check: ${repo}#${id}: stage '${stage}' is stale, its PR is merged (${pr})" >&2; bad=1
  fi
fi
is="${SYNC_ISSUE_STATE:-$("${HERE}/tracker-gh.sh" issue-state "${repo}" "${id}")}"
if [[ "${stage}" == done && "${is}" != CLOSED ]]; then
  echo "sync-check: ${repo}#${id}: manifest done but the issue is ${is}" >&2; bad=1
elif [[ "${stage}" != done && "${is}" == CLOSED ]]; then
  echo "sync-check: ${repo}#${id}: issue CLOSED but manifest stage is '${stage}'" >&2; bad=1
fi

[[ ${bad} -eq 0 ]] || { echo "sync-check: FAILED for ${m}. The manifest owns stage: fix it there, then set-stage." >&2; exit 1; }
echo "sync-check: in sync (${repo}#${id} at ${stage})"
