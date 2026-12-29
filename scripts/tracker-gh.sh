#!/usr/bin/env bash
# Tracker adapter, GitHub implementation (adapters/github-issues.md), as a
# script: the operations that need a Project item, plus closing an issue.
# Everything else (create, update, comment, read changes) is one `gh issue`
# command, documented there.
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
#   scripts/tracker-gh.sh set-stage OWNER/REPO NUMBER STAGE  -> Stage read back (never closes the issue)
#   scripts/tracker-gh.sh close     OWNER/REPO NUMBER [REASON] -> close the issue; CLOSED read back. REASON:
#                                    completed (default), 'not planned' or duplicate (gh issue close --reason;
#                                    the mapping from a manifest's closed_as is in adapters/github-issues.md)
#   scripts/tracker-gh.sh comment   OWNER/REPO NUMBER FILE   -> post FILE as a comment; the comment URL
#   scripts/tracker-gh.sh edit-body OWNER/REPO NUMBER FILE   -> replace the issue body with FILE; the issue URL
#   scripts/tracker-gh.sh pr-state  PR_URL                   -> OPEN|MERGED|CLOSED
#   scripts/tracker-gh.sh issue-state OWNER/REPO NUMBER      -> OPEN|CLOSED
#   scripts/tracker-gh.sh queue-fields OWNER/REPO            -> one line per issue of REPO on its Project:
#                                    NUMBER<TAB>PHASE<TAB>ORDER<TAB>SUB_ISSUES<TAB>STATE (an unset field is
#                                    empty; STATE is OPEN or CLOSED)
#   scripts/tracker-gh.sh sub-issues OWNER/REPO NUMBER       -> OWNER/REPO#N per sub-issue (none: no lines)
#
# The two queue reads (factory#141, A2 a) refuse with exit 2 and print nothing
# on an empty, malformed or failed read (a GraphQL error included); a spent
# budget or a deferred rate limit is still exit 4. Every read of the response
# is a jq filter: no hand-rolled parsing.
#
# The GraphQL budget (#26; adapters/github-issues.md has the cost table):
#   - Reads are narrow: one query asks for each item's id, its issue's repo and
#     number, and its `Stage` value only (about 1 point a page of 100; the old
#     `gh project item-list` read cost about 101), and stops at the match.
#   - The Project's number and id and the Stage field's id and option ids are
#     cached per repo for 24 hours in ${TRACKER_CACHE_DIR:-${XDG_CACHE_HOME:-
#     ~/.cache}/ai-software-factory/tracker}, with the fetch time stored in the
#     file (its age, not the file's mtime). A write that fails drops the cache
#     and re-reads it once. Stage values are never cached.
#   - Each call's cost goes into a ledger per session (FACTORY_SESSION_ID, else
#     CLAUDE_CODE_SESSION_ID). A session that has spent FACTORY_TRACKER_BUDGET
#     points (local config, default 1000) in the last hour gets exit 4 before
#     its next call. GraphQL calls record the cost the response reports; gh
#     issue/pr calls and the write record 1 (an estimate).
#   - A rate-limit refusal waits for the reset (the refused response's own
#     X-RateLimit-Reset header; REST /rate_limit is never read) only when it is at most
#     TRACKER_BACKOFF_CAP seconds away (default 600), then retries once.
#     Otherwise, or when the retry is refused too, exit 4 ("deferred until").
#     Never a loop.
#   - Every gh call has a limit (#218, scripts/lib/net.sh: 120 s, or
#     FACTORY_NET_TIMEOUT). At the limit it is stopped, exit 1 (2 for
#     queue-fields and sub-issues), with a line that names it; a Stage write that hung is never sent again.
#
# Owner and public checks (#55 D2 a). set-stage, close, comment and edit-body
# refuse (exit 1, nothing sent) when the item's manifest (found with
# scripts/factory-config.sh locate) is owned by another session; the refusal
# names the holder and the claim time. No manifest, or no owner: the write goes,
# but "no manifest" counts only when the item's work root is a readable
# directory; a missing or unreadable root, or a config that can't be read,
# means the owner can't be checked: refused (K1).
# comment and edit-body first run scripts/public-artifact-check.sh on FILE and
# send nothing unless it passes (its exit status is theirs).
#
# Test seams (fixtures, not stubs of this script): TRACKER_ITEMS_JSON is a file
# holding `gh project item-list --format json` output; TRACKER_PROJECT pins the
# Project number. With both set, `item` and `get-stage` make no network call.
# TRACKER_CACHE_DIR moves the cache and the ledgers.
#
# Exit 0: ok. Exit 1: not found, ambiguous, a failed call, or the write did not
# read back. Exit 2: usage; for queue-fields and sub-issues also an empty,
# malformed or failed read (above). Exit 4: the session's budget is spent, or the call
# was rate-limited and deferred (try again at the next stop).
set -euo pipefail
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2
# shellcheck source=scripts/lib/net.sh  # net: gh with a limit (#218)
. "${BASH_SOURCE%/*}/lib/net.sh" || exit 2

usage() { sed -n '/^# Usage:/,/^# The GraphQL budget/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2; }
[[ $# -ge 2 ]] || usage
op="$1"; shift
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"

valid_repo() { [[ "$1" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]] || { echo "tracker-gh: repo must be OWNER/REPO, got '$1'" >&2; exit 2; }; }
valid_num()  { [[ "$1" =~ ^[0-9]+$ ]] || { echo "tracker-gh: issue number must be a number, got '$1'" >&2; exit 2; }; }

# ---- budget: the ledger, the limit, the back-off -------------------------
FACTORY_TRACKER_BUDGET="${FACTORY_TRACKER_BUDGET:-}"
if [[ -z "${FACTORY_TRACKER_BUDGET}" ]]; then
  # No local config (exit 2): the default budget. Any other exit, a refused
  # config (3) above all, refuses: the default could spend points the config
  # limits (factory#134 Q4, ADR-001 D2).
  cfg_rc=0; cfg="$("${HERE}/factory-config.sh" env 2>/dev/null)" || cfg_rc=$?
  if [[ ${cfg_rc} -ne 0 && ${cfg_rc} -ne 2 ]]; then
    "${HERE}/factory-config.sh" env >/dev/null || true   # its own message, naming the line
    echo "tracker-gh: REFUSED. The local config can't be read (factory-config.sh exit ${cfg_rc}), so the budget is unknown; nothing sent" >&2; exit 1
  fi
  FACTORY_TRACKER_BUDGET="$(eval "${cfg}" 2>/dev/null; printf '%s' "${FACTORY_TRACKER_BUDGET:-}")"   # %q-quoted by factory-config.sh
fi
BUDGET="${FACTORY_TRACKER_BUDGET:-1000}"
[[ "${BUDGET}" =~ ^[0-9]+$ ]] || { echo "tracker-gh: FACTORY_TRACKER_BUDGET must be a number, got '${BUDGET}'" >&2; exit 2; }
CACHE="${TRACKER_CACHE_DIR:-${XDG_CACHE_HOME:-${HOME}/.cache}/ai-software-factory/tracker}"
SESSION="${FACTORY_SESSION_ID:-${CLAUDE_CODE_SESSION_ID:-nosession}}"
LEDGER="${CACHE}/ledger-${SESSION//[^A-Za-z0-9_.-]/_}.tsv"
CAP="${TRACKER_BACKOFF_CAP:-600}"

spent() { # points this session spent in the last hour
  [[ -f "${LEDGER}" ]] || { echo 0; return; }
  awk -F'\t' -v since="$(( $(date +%s) - 3600 ))" '$1 > since { s += $2 } END { print s + 0 }' "${LEDGER}"
}
budget_check() {
  local s; s="$(spent)"
  if [[ ${s} -ge ${BUDGET} ]]; then
    echo "tracker-gh: budget spent: ${s} of ${BUDGET} points this hour for session ${SESSION}; nothing called (exit 4)" >&2; exit 4
  fi
}
record() { # cost label
  mkdir -p "${CACHE}"; printf '%s\t%s\t%s\n' "$(date +%s)" "$1" "$2" >>"${LEDGER}"
}

# call LABEL COST|response -- gh ARGS... : budget, one bounded retry on a
# rate-limit refusal, the cost recorded. COST "response" reads the cost from
# the GraphQL response's rateLimit; a number records that estimate.
call() {
  local label="$1" cost="$2"; shift 3
  local err out body attempt reset wait c gql=0
  [[ "$1" == api && "$2" == graphql ]] && gql=1
  budget_check
  tmp_file err
  for attempt in 1 2; do
    # GraphQL calls run with --include: the response's own X-RateLimit-Reset
    # header gives the reset time when a call is refused (#26 review F2).
    if [[ ${gql} -eq 1 ]]; then out="$(net gh "$@" --include 2>"${err}")" && c=0 || c=$?
    else out="$(net gh "$@" 2>"${err}")" && c=0 || c=$?; fi
    if [[ ${gql} -eq 1 ]]; then body="$(awk 'h { print; next } { sub(/\r$/, "") } $0 == "" { h = 1 }' < <(printf '%s\n' "${out}"))"; else body="${out}"; fi
    if [[ ${c} -eq 0 ]]; then
      if [[ "${cost}" == response ]]; then c="$(jq -r '.data.rateLimit.cost // 1' < <(printf '%s\n' "${body}") 2>/dev/null || echo 1)"; else c="${cost}"; fi
      record "${c}" "${label}"; rm -f "${err}"
      printf '%s\n' "${body}"; return 0
    fi
    if ! grep -qi 'rate limit' "${err}"; then cat "${err}" >&2; rm -f "${err}"; return 1; fi
    rm -f "${err}"
    tmp_file err
    record 1 "${label} (refused)"
    if [[ ${attempt} -eq 2 ]]; then
      rm -f "${err}"; echo "tracker-gh: rate-limited again on the retry; deferred (exit 4)" >&2; exit 4; fi
    reset="$(awk 'tolower($0) ~ /^x-ratelimit-reset:/ { sub(/\r$/, ""); sub(/^[^:]*:[ \t]*/, ""); print; exit }' < <(printf '%s\n' "${out}"))"
    [[ "${reset}" =~ ^[0-9]+$ ]] || { rm -f "${err}"; echo "tracker-gh: rate-limited and the response carries no reset time; deferred (exit 4)" >&2; exit 4; }
    wait=$(( reset - $(date +%s) + 1 )); [[ ${wait} -ge 0 ]] || wait=0
    if [[ ${wait} -gt ${CAP} ]]; then
      rm -f "${err}"; echo "tracker-gh: rate-limited; deferred until $(date -u -r "${reset}" +%FT%TZ 2>/dev/null || date -u -d "@${reset}" +%FT%TZ) (more than ${CAP} s away; exit 4)" >&2; exit 4
    fi
    echo "tracker-gh: rate-limited; waiting ${wait} s for the reset, then one retry" >&2
    sleep "${wait}"
  done
}

# ---- the owner check (#55 D2 a) ---------------------------------------------
owner_check() { # repo number: return when this session may write, else exit 1
  local loc man root owner at rc=0
  # Only "the repo is not configured" (locate exit 1) means no manifest, so
  # the write goes. Any other failure, such as no config (exit 2), means the
  # owner can't be checked: refuse (review F3, K1: fail closed).
  loc="$("${HERE}/factory-config.sh" locate "$1#$2" 2>/dev/null)" || rc=$?
  [[ ${rc} -eq 1 ]] && return 0
  [[ ${rc} -eq 0 ]] || { echo "tracker-gh: REFUSED. cannot check the owner of $1#$2 (factory-config.sh locate exit ${rc}: is the config readable?); nothing sent" >&2; exit 1; }
  man="$(eval "${loc}" && printf '%s' "${manifest:-}")" || { echo "tracker-gh: REFUSED. cannot check the owner of $1#$2 (unreadable locate output); nothing sent" >&2; exit 1; }
  [[ -n "${man}" ]] || { echo "tracker-gh: REFUSED. cannot check the owner of $1#$2 (locate gave no manifest path); nothing sent" >&2; exit 1; }
  # "No manifest yet" only when the work root can be read (review attempt 2
  # N2, K1): a root that is missing, not a directory or unreadable (the vault
  # not mounted) hides every manifest, so refuse.
  root="$(dirname "$(dirname "${man}")")"
  [[ -d "${root}" && -r "${root}" && -x "${root}" ]] || { echo "tracker-gh: REFUSED. cannot check the owner of $1#$2 (work root ${root} is missing, not a directory or unreadable); nothing sent" >&2; exit 1; }
  [[ -f "${man}" ]] || return 0
  owner="$("${HERE}/manifest.sh" get "${man}" owner)" || { echo "tracker-gh: cannot read the owner of $1#$2 (${man}); nothing sent" >&2; exit 1; }
  [[ -z "${owner}" || "${owner}" == "${SESSION}" ]] && return 0
  at="$("${HERE}/manifest.sh" get "${man}" claimed_at)" || at=""
  echo "tracker-gh: REFUSED. $1#$2 is held by session ${owner} since ${at:-unknown}, not ${SESSION}; nothing sent" >&2; exit 1
}
public_check() { # file: return when it passes, else exit with the check's status
  [[ -f "$1" && -r "$1" ]] || { echo "tracker-gh: cannot read ${1}" >&2; exit 2; }
  local rc=0
  "${HERE}/public-artifact-check.sh" "$1" >&2 || rc=$?
  [[ ${rc} -eq 0 ]] || { echo "tracker-gh: ${1} did not pass the public-artifact check (exit ${rc}); nothing sent" >&2; exit "${rc}"; }
}

# ---- the Project's fixed ids, cached ---------------------------------------
Q_IDS='query($owner:String!,$name:String!){ repository(owner:$owner,name:$name){
  projectsV2(first:20){ nodes{ number id closed
    field(name:"Stage"){ ... on ProjectV2SingleSelectField{ id options{ id name } } } } } }
  rateLimit{ cost resetAt } }'
ids_file() { local r; r="$(tr '[:upper:]' '[:lower:]' < <(printf '%s\n' "$1"))"; printf '%s/%s.ids' "${CACHE}" "${r//\//_}"; }
ids() { # repo -> JSON {number,id,field:{id,options}} for the one open linked Project
  local repo="$1" f out nodes count
  f="$(ids_file "${repo}")"
  # The cache's age is the fetch time stored in it, not the file's mtime
  # (#26 review F1: GNU and BSD stat differ).
  if [[ -f "${f}" ]] && jq -e --argjson now "$(date +%s)" '(.fetched // 0) > ($now - 86400)' "${f}" >/dev/null 2>&1; then cat "${f}"; return; fi
  out="$(call ids response -- api graphql -f owner="${repo%%/*}" -f name="${repo#*/}" -f query="${Q_IDS}")" || exit $?
  nodes="$(jq -c '[.data.repository.projectsV2.nodes[] | select(.closed|not)]' < <(printf '%s\n' "${out}"))"
  count="$(jq length < <(printf '%s\n' "${nodes}"))"
  if [[ "${count}" -ne 1 ]]; then
    echo "tracker-gh: ${repo} must have exactly one open linked Project, has ${count} ($(jq -r '[.[].number]|join(" ")' < <(printf '%s\n' "${nodes}")))" >&2; exit 1
  fi
  mkdir -p "${CACHE}"
  jq -c --argjson t "$(date +%s)" '.[0] + {fetched: $t}' < <(printf '%s\n' "${nodes}") >"${f}.$$" && mv "${f}.$$" "${f}"   # atomic
  cat "${f}"
}
drop_ids() { rm -f "$(ids_file "$1")"; }

project() { # repo -> Project number
  if [[ -n "${TRACKER_PROJECT:-}" ]]; then echo "${TRACKER_PROJECT}"; return; fi
  local j; j="$(ids "$1")" || exit $?; jq -r .number < <(printf '%s\n' "${j}")
}

# ---- the narrow lookup ------------------------------------------------------
Q_ITEMS='query($pid:ID!,$after:String){ node(id:$pid){ ... on ProjectV2{
  items(first:100, after:$after){ pageInfo{ hasNextPage endCursor }
    nodes{ id content{ ... on Issue{ number repository{ nameWithOwner } } ... on PullRequest{ number repository{ nameWithOwner } } }
      fieldValueByName(name:"Stage"){ ... on ProjectV2ItemFieldSingleSelectValue{ name } } } } } }
  rateLimit{ cost resetAt } }'
Q_STAGE='query($iid:ID!){ node(id:$iid){ ... on ProjectV2Item{
  fieldValueByName(name:"Stage"){ ... on ProjectV2ItemFieldSingleSelectValue{ name } } } }
  rateLimit{ cost resetAt } }'

# The lookup. Both repo and number must match: never number alone.
item_filter='.items[] | select(.content.number == $n and
  ((.repository // .content.repository // "") | ascii_downcase | sub("^https://github.com/"; "")) == ($r | ascii_downcase))'

find_item() { # repo number -> "id<TAB>stage", or exit 1
  local repo="$1" n="$2" out pid after="" hit ids count
  if [[ -n "${TRACKER_ITEMS_JSON:-}" ]]; then   # the offline seam
    out="$(cat "${TRACKER_ITEMS_JSON}")" || { echo "tracker-gh: cannot read TRACKER_ITEMS_JSON" >&2; exit 1; }
    jq -e '.items | type == "array"' >/dev/null 2>&1 < <(printf '%s\n' "${out}") \
      || { echo "tracker-gh: Project item list is not valid item-list JSON; nothing written" >&2; exit 1; }
    ids="$(jq -r --arg r "${repo}" --argjson n "${n}" "${item_filter} | [.id, (.stage // \"\")] | @tsv" < <(printf '%s\n' "${out}"))"
    count="$(grep -c . < <(printf '%s\n' "${ids}") || true)"
    [[ "${count}" -eq 1 ]] || { echo "tracker-gh: ${repo}#${n}: expected one Project item, found ${count}" >&2; exit 1; }
    echo "${ids}"; return
  fi
  local j; j="$(ids "${repo}")" || exit $?; pid="$(jq -r .id < <(printf '%s\n' "${j}"))"
  while :; do
    if [[ -n "${after}" ]]; then
      out="$(call items response -- api graphql -f pid="${pid}" -f after="${after}" -f query="${Q_ITEMS}")" || exit $?
    else
      out="$(call items response -- api graphql -f pid="${pid}" -f query="${Q_ITEMS}")" || exit $?
    fi
    hit="$(jq -r --arg r "${repo}" --argjson n "${n}" '.data.node.items.nodes[]
      | select(.content.number == $n and ((.content.repository.nameWithOwner // "") | ascii_downcase) == ($r | ascii_downcase))
      | [.id, (.fieldValueByName.name // "")] | @tsv' < <(printf '%s\n' "${out}") | head -n 1)"
    [[ -z "${hit}" ]] || { echo "${hit}"; return; }
    [[ "$(jq -r '.data.node.items.pageInfo.hasNextPage' < <(printf '%s\n' "${out}"))" == true ]] || break
    after="$(jq -r '.data.node.items.pageInfo.endCursor' < <(printf '%s\n' "${out}"))"
  done
  echo "tracker-gh: ${repo}#${n}: expected one Project item, found 0" >&2; exit 1
}

M_SET='mutation($p:ID!,$i:ID!,$f:ID!,$o:String!){ updateProjectV2ItemFieldValue(
  input:{projectId:$p, itemId:$i, fieldId:$f, value:{singleSelectOptionId:$o}}){ projectV2Item{ id } } }'
write_stage() { # repo item stage -> 0, or 1 (prints the error)
  local repo="$1" iid="$2" s="$3" j pid fid opt
  j="$(ids "${repo}")" || return $?; pid="$(jq -r .id < <(printf '%s\n' "${j}"))"; fid="$(jq -r '.field.id // ""' < <(printf '%s\n' "${j}"))"
  opt="$(jq -r --arg s "${s}" '.field.options[]? | select(.name==$s) | .id' < <(printf '%s\n' "${j}"))"
  [[ -n "${fid}" && -n "${opt}" ]] || { echo "tracker-gh: Project $(jq -r .number < <(printf '%s\n' "${j}")) has no Stage option '${s}'" >&2; return 1; }
  call write 1 -- api graphql -f p="${pid}" -f i="${iid}" -f f="${fid}" -f o="${opt}" -f query="${M_SET}" >/dev/null
}

# ---- the queue reads (factory#141, A2 a) ----------------------------------
# One paged query; each page is checked by jq (error() on any shape it does not
# expect) and printed only when every page passed, so a refusal prints nothing.
# shellcheck disable=SC2016  # GraphQL's or jq's variables, not the shell's
Q_QUEUE='query($pid:ID!,$after:String){ node(id:$pid){ ... on ProjectV2{
  items(first:100, after:$after){ pageInfo{ hasNextPage endCursor }
    nodes{ content{ __typename ... on Issue{ number state repository{ nameWithOwner } subIssuesSummary{ total } } }
      phase: fieldValueByName(name:"Phase"){ ... on ProjectV2ItemFieldSingleSelectValue{ name } }
      order: fieldValueByName(name:"Order"){ ... on ProjectV2ItemFieldNumberValue{ number } } } } } }
  rateLimit{ cost resetAt } }'
# The page's shape, then its pageInfo as one JSON value: {"next":bool,"cursor":string|null}.
# shellcheck disable=SC2016  # GraphQL's or jq's variables, not the shell's
JQ_PAGE='def bad(m): error(m);
  if type != "object" then bad("the response is not an object") else . end
  | if has("errors") then bad("the response carries GraphQL errors") else . end
  | (.data.node.items // bad("the response has no Project items")) as $it
  | if ($it.nodes | type) != "array" then bad("items.nodes is not a list") else . end
  | if ($it.pageInfo.hasNextPage | type) != "boolean" then bad("pageInfo.hasNextPage is missing") else . end
  | if $it.pageInfo.hasNextPage and (($it.pageInfo.endCursor | type) != "string") then bad("a next page with no endCursor") else . end
  | {next: $it.pageInfo.hasNextPage, cursor: $it.pageInfo.endCursor}'
# The page's issues of repo $r, as TSV rows; a field of the wrong type is an error.
# shellcheck disable=SC2016  # GraphQL's or jq's variables, not the shell's
JQ_ROWS='def bad(m): error(m);
  def int: type == "number" and . == floor;
  .data.node.items.nodes[]
  | if type != "object" then bad("an item is not an object") else . end
  | select((.content | type) == "object" and .content.__typename == "Issue")
  | if (.content.repository.nameWithOwner | type) != "string" then bad("an issue with no repository") else . end
  | select((.content.repository.nameWithOwner | ascii_downcase) == ($r | ascii_downcase))
  | if (.content.number | int) | not then bad("an issue number is not an integer") else . end
  | if (.content.subIssuesSummary.total | int) | not then bad("issue #\(.content.number): no sub-issue count") else . end
  | if .phase != null and ((.phase.name | type) != "string") then bad("issue #\(.content.number): Phase is set but not a single-select value") else . end
  | if .order != null and ((.order.number | type) != "number") then bad("issue #\(.content.number): Order is set but not a number") else . end
  | if (.content.state | IN("OPEN", "CLOSED")) | not then bad("issue #\(.content.number): its state is not OPEN or CLOSED") else . end
  | [.content.number, (.phase.name // ""), (.order.number // ""), .content.subIssuesSummary.total, .content.state] | @tsv'

refuse() { echo "tracker-gh: $1: REFUSED. $2; nothing printed (exit 2)" >&2; exit 2; }
# read_rc RC OP WHAT: a failed call keeps exit 4 (deferred, budget); anything else refuses.
read_rc() { [[ "$1" -eq 4 ]] && exit 4; refuse "$2" "$3"; }

queue_fields() { # repo -> TSV rows on stdout, all or nothing
  local repo="$1" j pid out info rows="" page after="" rc
  j="$(ids "${repo}")" || read_rc $? queue-fields "the Project of ${repo} can't be read"
  pid="$(jq -er '.id | strings' < <(printf '%s\n' "${j}"))" || refuse queue-fields "the cached Project id of ${repo} is unreadable"
  while :; do
    rc=0
    if [[ -n "${after}" ]]; then
      out="$(call queue-fields response -- api graphql -f pid="${pid}" -f after="${after}" -f query="${Q_QUEUE}")" || rc=$?
    else
      out="$(call queue-fields response -- api graphql -f pid="${pid}" -f query="${Q_QUEUE}")" || rc=$?
    fi
    [[ ${rc} -eq 0 ]] || read_rc "${rc}" queue-fields "the Project read failed"
    info="$(jq -ec "${JQ_PAGE}" < <(printf '%s\n' "${out}") 2>&1)" || refuse queue-fields "malformed Project page (${info:-not JSON})"
    page="$(jq -er --arg r "${repo}" "${JQ_ROWS}" < <(printf '%s\n' "${out}") 2>&1)" || {
      # jq -e exits 4 when the filter printed nothing: a page with none of this repo's issues.
      [[ -z "${page}" ]] || refuse queue-fields "malformed Project page (${page})"; }
    [[ -z "${page}" ]] || rows+="${page}"$'\n'
    [[ "$(jq -r '.next' < <(printf '%s\n' "${info}"))" == true ]] || break
    after="$(jq -r '.cursor' < <(printf '%s\n' "${info}"))"
  done
  [[ -n "${rows}" ]] || refuse queue-fields "the Project holds no issue of ${repo} (an empty read)"
  printf '%s' "${rows}"
}

# shellcheck disable=SC2016  # GraphQL's or jq's variables, not the shell's
Q_SUBS='query($owner:String!,$name:String!,$n:Int!){ repository(owner:$owner,name:$name){
  issue(number:$n){ subIssues(first:100){ totalCount nodes{ number repository{ nameWithOwner } } } } }
  rateLimit{ cost resetAt } }'
# shellcheck disable=SC2016  # GraphQL's or jq's variables, not the shell's
JQ_SUBS='def bad(m): error(m);
  if type != "object" then bad("the response is not an object") else . end
  | if has("errors") then bad("the response carries GraphQL errors") else . end
  | (.data.repository.issue // bad("no such issue")) as $i
  | ($i.subIssues // bad("no sub-issue list")) as $s
  | if ($s.nodes | type) != "array" or ($s.totalCount | type) != "number" then bad("a malformed sub-issue list") else . end
  | if $s.totalCount > 100 then bad("more than 100 sub-issues (one page is read)") else . end
  | if ($s.nodes | length) != $s.totalCount then bad("totalCount and the list disagree") else . end
  | $s.nodes[]
  | if (.number | type) != "number" or (.repository.nameWithOwner | type) != "string" then bad("a malformed sub-issue") else . end
  | "\(.repository.nameWithOwner)#\(.number)"'
sub_issues() { # repo number -> OWNER/REPO#N lines, all or nothing
  local repo="$1" n="$2" out list rc=0
  out="$(call sub-issues response -- api graphql -f owner="${repo%%/*}" -f name="${repo#*/}" -F n="${n}" -f query="${Q_SUBS}")" || rc=$?
  [[ ${rc} -eq 0 ]] || read_rc "${rc}" sub-issues "the read of ${repo}#${n} failed"
  list="$(jq -r "${JQ_SUBS}" < <(printf '%s\n' "${out}") 2>&1)" || refuse sub-issues "${repo}#${n}: ${list:-not JSON}"
  [[ -z "${list}" ]] || printf '%s\n' "${list}"
}

case "${op}" in
  project)   valid_repo "$1"; project "$1" ;;
  item)      [[ $# -eq 2 ]] || usage; valid_repo "$1"; valid_num "$2"; hit="$(find_item "$1" "$2")" || exit $?; cut -f1 < <(printf '%s\n' "${hit}") ;;
  get-stage) [[ $# -eq 2 ]] || usage; valid_repo "$1"; valid_num "$2"; hit="$(find_item "$1" "$2")" || exit $?; cut -f2 < <(printf '%s\n' "${hit}") ;;
  set-stage)
    [[ $# -eq 3 ]] || usage; valid_repo "$1"; valid_num "$2"
    repo="$1"; n="$2"; s="$3"
    case "${s}" in context|spec|split|execute|review|verify|done) ;; *) echo "tracker-gh: unknown stage '${s}'" >&2; exit 2 ;; esac
    owner_check "${repo}" "${n}"
    # Resolve the item before any write: a failed lookup must stop here, not
    # reach the write with an empty id (phase 11: a rate-limited read did).
    hit="$(find_item "${repo}" "${n}")" || exit $?
    IID="$(cut -f1 < <(printf '%s\n' "${hit}"))"
    # The write runs in a subshell so an exit 4 (deferred, budget) keeps its
    # message and its status (#26 review F3). Only a failed write (exit 1)
    # means a stale cached id: drop the cache and re-read once.
    werr=""
    tmp_file werr
    rc=0
    ( write_stage "${repo}" "${IID}" "${s}" ) 2>"${werr}" || rc=$?
    cat "${werr}" >&2
    # A write that hung may have landed: it is never sent again (#218).
    hung=0; if grep -q '^factory timeout: .* no answer in ' "${werr}"; then hung=1; fi
    rm -f "${werr}"
    if [[ ${rc} -eq 4 ]]; then exit 4; fi
    if [[ ${rc} -ne 0 && ${hung} -eq 1 ]]; then exit 1; fi
    if [[ ${rc} -ne 0 ]]; then
      drop_ids "${repo}"
      write_stage "${repo}" "${IID}" "${s}" || exit $?
      echo "tracker-gh: the write failed once on cached ids; re-read them and it landed" >&2
    fi
    out="$(call readback response -- api graphql -f iid="${IID}" -f query="${Q_STAGE}")" || exit $?
    got="$(jq -r '.data.node.fieldValueByName.name // ""' < <(printf '%s\n' "${out}"))"
    [[ "${got}" == "${s}" ]] || { echo "tracker-gh: set-stage read back '${got}', wanted '${s}'" >&2; exit 1; }
    echo "${got}"
    ;;
  close)
    [[ $# -eq 2 || $# -eq 3 ]] || usage; valid_repo "$1"; valid_num "$2"
    reason="${3:-completed}"
    case "${reason}" in completed|"not planned"|duplicate) ;; *) echo "tracker-gh: close reason is completed, 'not planned' or duplicate, not '${reason}'" >&2; exit 2 ;; esac
    owner_check "$1" "$2"
    call close 1 -- issue close "$2" --repo "$1" --reason "${reason}" >/dev/null || exit $?
    got="$(call issue-state 1 -- issue view "$2" --repo "$1" --json state --jq .state)" || exit $?
    [[ "${got}" == CLOSED ]] || { echo "tracker-gh: close read back '${got}', wanted CLOSED" >&2; exit 1; }
    echo "${got}"
    ;;
  comment|edit-body)
    [[ $# -eq 3 ]] || usage; valid_repo "$1"; valid_num "$2"
    public_check "$3"
    owner_check "$1" "$2"
    if [[ "${op}" == comment ]]; then
      call comment 1 -- issue comment "$2" --repo "$1" --body-file "$3" || exit $?
    else
      call edit-body 1 -- issue edit "$2" --repo "$1" --body-file "$3" || exit $?
    fi
    ;;
  pr-state)  call pr-state 1 -- pr view "$1" --json state --jq .state ;;
  issue-state) [[ $# -eq 2 ]] || usage; valid_repo "$1"; valid_num "$2"; call issue-state 1 -- issue view "$2" --repo "$1" --json state --jq .state ;;
  queue-fields) [[ $# -eq 1 ]] || usage; valid_repo "$1"; queue_fields "$1" ;;
  sub-issues) [[ $# -eq 2 ]] || usage; valid_repo "$1"; valid_num "$2"; sub_issues "$1" "$2" ;;
  *) usage ;;
esac
