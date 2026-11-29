#!/usr/bin/env bash
# Tracker adapter, GitHub implementation (adapters/github-issues.md), as a
# script: the operations that need a Project item. Everything else (create,
# update, comment, read changes) is one `gh issue` command, documented there.
#
# A work item is always named by repo AND number. Issue numbers are unique per
# repo only, so a lookup by number alone can return another repo's item, or
# two (phase 10 friction 1). Each repo has its own Project (one Project per
# repo, Alexis, 2026-11-29), found from the repo's linked Projects at run time;
# no Project number or ID is hard-coded.
#
# Usage:
#   scripts/tracker-gh.sh project   OWNER/REPO               -> Project number
#   scripts/tracker-gh.sh item      OWNER/REPO NUMBER        -> Project item id
#   scripts/tracker-gh.sh get-stage OWNER/REPO NUMBER        -> Stage value
#   scripts/tracker-gh.sh set-stage OWNER/REPO NUMBER STAGE  -> Stage read back
#   scripts/tracker-gh.sh pr-state  PR_URL                   -> OPEN|MERGED|CLOSED
#   scripts/tracker-gh.sh issue-state OWNER/REPO NUMBER      -> OPEN|CLOSED
#
# Test seams (fixtures, not stubs of this script): TRACKER_ITEMS_JSON is a file
# holding `gh project item-list --format json` output; TRACKER_PROJECT pins the
# Project number. With both set, `item` and `get-stage` make no network call.
#
# Exit 0: ok. Exit 1: not found, ambiguous, or the write did not read back.
# Exit 2: usage.
set -euo pipefail

usage() { sed -n '/^# Usage:/,/^# Test seams/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2; }
[[ $# -ge 2 ]] || usage
op="$1"; shift

valid_repo() { [[ "$1" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]] || { echo "tracker-gh: repo must be OWNER/REPO, got '$1'" >&2; exit 2; }; }
valid_num()  { [[ "$1" =~ ^[0-9]+$ ]] || { echo "tracker-gh: issue number must be a number, got '$1'" >&2; exit 2; }; }

project() { # repo -> number of the one open Project linked to it
  local repo="$1"
  if [[ -n "${TRACKER_PROJECT:-}" ]]; then echo "${TRACKER_PROJECT}"; return; fi
  local nums
  nums="$(gh api graphql -f owner="${repo%%/*}" -f name="${repo#*/}" -f query='
    query($owner:String!,$name:String!){ repository(owner:$owner,name:$name){
      projectsV2(first:20){ nodes{ number closed } } } }' \
    --jq '[.data.repository.projectsV2.nodes[] | select(.closed|not) | .number] | .[]')"
  local count; count="$(grep -c . <<<"${nums}" || true)"
  if [[ "${count}" -ne 1 ]]; then
    echo "tracker-gh: ${repo} must have exactly one open linked Project, has ${count} (${nums//$'\n'/ })" >&2
    exit 1
  fi
  echo "${nums}"
}

items_json() { # repo -> item-list JSON for the repo's Project; exit 1 if the read fails
  local out
  if [[ -n "${TRACKER_ITEMS_JSON:-}" ]]; then
    out="$(cat "${TRACKER_ITEMS_JSON}")" || { echo "tracker-gh: cannot read TRACKER_ITEMS_JSON" >&2; exit 1; }
  else
    local n; n="$(project "$1")"
    out="$(gh project item-list "${n}" --owner "${1%%/*}" --format json --limit 1000)" \
      || { echo "tracker-gh: reading Project ${n} failed (see the gh error above); nothing written" >&2; exit 1; }
  fi
  jq -e '.items | type == "array"' >/dev/null 2>&1 <<<"${out}" \
    || { echo "tracker-gh: Project item list is not valid item-list JSON; nothing written" >&2; exit 1; }
  printf '%s\n' "${out}"
}

# The lookup. Both repo and number must match: never number alone.
item_filter='.items[] | select(.content.number == $n and
  ((.repository // .content.repository // "") | ascii_downcase | sub("^https://github.com/"; "")) == ($r | ascii_downcase))'

item() { # repo number -> one item id, or exit 1
  local repo="$1" n="$2" ids count json
  json="$(items_json "${repo}")" || exit 1
  ids="$(jq -r --arg r "${repo}" --argjson n "${n}" "${item_filter} | .id" <<<"${json}")"
  count="$(grep -c . <<<"${ids}" || true)"
  [[ "${count}" -eq 1 ]] || { echo "tracker-gh: ${repo}#${n}: expected one Project item, found ${count}" >&2; exit 1; }
  echo "${ids}"
}

get_stage() { # repo number -> stage, or empty when the field is unset
  local repo="$1" n="$2"
  item "${repo}" "${n}" >/dev/null || exit 1
  items_json "${repo}" | jq -r --arg r "${repo}" --argjson n "${n}" "${item_filter} | .stage // \"\""
}

case "${op}" in
  project)   valid_repo "$1"; project "$1" ;;
  item)      [[ $# -eq 2 ]] || usage; valid_repo "$1"; valid_num "$2"; item "$1" "$2" ;;
  get-stage) [[ $# -eq 2 ]] || usage; valid_repo "$1"; valid_num "$2"; get_stage "$1" "$2" ;;
  set-stage)
    [[ $# -eq 3 ]] || usage; valid_repo "$1"; valid_num "$2"
    repo="$1"; n="$2"; s="$3"
    case "${s}" in context|spec|split|execute|review|verify|done) ;; *) echo "tracker-gh: unknown stage '${s}'" >&2; exit 2 ;; esac
    N="$(project "${repo}")" || exit 1; owner="${repo%%/*}"
    # Resolve the item before any write: a failed lookup must stop here, not
    # reach item-edit with an empty id (phase 11: a rate-limited read did).
    IID="$(item "${repo}" "${n}")" || exit 1
    PID="$(gh project view "${N}" --owner "${owner}" --format json | jq -r .id)"
    FIELD="$(gh project field-list "${N}" --owner "${owner}" --format json | jq -c '.fields[] | select(.name=="Stage")')"
    FID="$(jq -r .id <<<"${FIELD}")"
    OPT="$(jq -r --arg s "${s}" '.options[] | select(.name==$s) | .id' <<<"${FIELD}")"
    [[ -n "${OPT}" ]] || { echo "tracker-gh: Project ${N} has no Stage option '${s}'" >&2; exit 1; }
    gh project item-edit --id "${IID}" --project-id "${PID}" --field-id "${FID}" --single-select-option-id "${OPT}" >/dev/null
    [[ "${s}" == done ]] && gh issue close "${n}" --repo "${repo}" >/dev/null 2>&1 || true
    got="$(get_stage "${repo}" "${n}")"
    [[ "${got}" == "${s}" ]] || { echo "tracker-gh: set-stage read back '${got}', wanted '${s}'" >&2; exit 1; }
    echo "${got}"
    ;;
  pr-state)  gh pr view "$1" --json state --jq .state ;;
  issue-state) [[ $# -eq 2 ]] || usage; valid_repo "$1"; valid_num "$2"; gh issue view "$2" --repo "$1" --json state --jq .state ;;
  *) usage ;;
esac
