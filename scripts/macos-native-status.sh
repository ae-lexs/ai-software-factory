#!/usr/bin/env bash
# Posts the commit status `macos-native` on a pull request's head, from the gate
# log committed there (#289). Run it after the push, each time the head moves.
#
# gate-check.sh ran on a commit C, on this Mac: its `test` target runs the shell
# suites, and `macos-native` the Go tests. Its log can't be in C itself, so it is
# committed on top, as docs/work/ITEM/gate-<C>.log, and the review after it. The
# log speaks for the head H only when every change from C to H is one of the
# item's own docs/work/ITEM/review.md, review-<k>.md and *.log.
#
# From H back along its first parents, for each such C with a log in H's tree:
#   - a log that gate_log_check accepts (scripts/lib/gate-log.sh: the check
#     manifest.sh advance and the pre-push hook use), whose targets hold `test`
#     and `macos-native`: a pass;
#   - a log of the same shape that ends in FAIL at `test` or `macos-native`: a
#     failure;
#   - any other log (cut short, other targets, a failure at another target)
#     counts for nothing, and is named.
# One failure posts `failure`, whatever else passed: the code is the same. A pass
# and no failure posts `success`. Neither: nothing is posted.
#
# The agent account posts it, and nothing else on GitHub vouches for it. It is a
# report by an honest but fallible agent, tied to a SHA and backed by the
# committed log its description and link name (orchestrator, 2026-12-28).
#
# Exit 0: success was posted. Exit 1: failure was posted. Exit 2: no status, or
# one GitHub didn't confirm: usage, no log that counts, a pull request that isn't
# open, a head this clone doesn't have, another account, or a call that failed.
#
# Usage: scripts/macos-native-status.sh [--repo DIR] OWNER/REPO#ITEM PR
set -euo pipefail
here="${BASH_SOURCE%/*}"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${here}/lib/tmp.sh" || exit 2
# shellcheck source=scripts/lib/net.sh  # net: gh with a limit (#218)
. "${here}/lib/net.sh" || exit 2
# shellcheck source=scripts/lib/gate-log.sh  # gate_log_check, gate_list
. "${here}/lib/gate-log.sh" || exit 2
usage() { sed -n '/^# Usage:/,/^set -euo/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2; }
die() { echo "macos-native-status: $*" >&2; exit 2; }

dir="."
if [[ "${1:-}" == --repo ]]; then [[ $# -ge 2 ]] || usage; dir="$2"; shift 2; fi
[[ $# -eq 2 && "$1" =~ ^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#([1-9][0-9]*)$ ]] || usage
slug="${BASH_REMATCH[1]}"; item="${BASH_REMATCH[2]}"; pr="$2"
[[ "${pr}" =~ ^[1-9][0-9]*$ ]] || usage
dir="$(git -C "${dir}" rev-parse --show-toplevel)" || die "'${dir}' is not a git work tree"
work="docs/work/${item}"

ident="$("${here}/factory-config.sh" agent-identity)" || die "the agent account can't be read from the local config"
account="$(sed -n 's/^name=//p' <<<"${ident}")"
login="$(net gh api user | jq -r '.login // empty')" || die "gh can't say which account it uses"
[[ -n "${account}" && "$(tr '[:upper:]' '[:lower:]' <<<"${login}")" == "$(tr '[:upper:]' '[:lower:]' <<<"${account}")" ]] \
  || die "gh uses the account '${login}', not the agent's '${account}'"

ans="$(net gh api "repos/${slug}/pulls/${pr}")" || die "${slug}#${pr} can't be read"
state="$(jq -r '.state // empty' <<<"${ans}")" || die "the answer for ${slug}#${pr} can't be read"
head="$(jq -r '.head.sha // empty' <<<"${ans}")" || die "the answer for ${slug}#${pr} can't be read"
[[ "${head}" =~ ^[0-9a-f]{40}$ ]] || die "GitHub gives no head for ${slug}#${pr}"
[[ "${state}" == open ]] || die "${slug}#${pr} is ${state:-in no state}, not open"
git -C "${dir}" cat-file -e "${head}^{commit}" 2>/dev/null || die "the head ${head} isn't in this clone; fetch it first"

tmp_dir T
trap 'rm -rf "${T}"' EXIT

# judge SHA: pass, fail, none (no log for SHA in the head's tree), or why the
# log there counts for nothing.
judge() {
  local sha="$1" log="${T}/gate-$1.log" targets why last
  git -C "${dir}" cat-file -e "${head}:${work}/gate-${sha}.log" 2>/dev/null || { echo none; return 0; }
  git -C "${dir}" show "${head}:${work}/gate-${sha}.log" >"${log}" || { echo "it can't be read"; return 0; }
  targets=" $(git -C "${dir}" show "${sha}:factory.yaml" 2>/dev/null | gate_list "${slug}") "
  [[ "${targets}" == *" test "* && "${targets}" == *" macos-native "* ]] \
    || { echo "the gate at ${sha:0:7} doesn't list both test and macos-native"; return 0; }
  last="$(tail -n 1 "${log}")"
  if [[ "${last}" == "gate-check: FAIL ${sha} test" || "${last}" == "gate-check: FAIL ${sha} macos-native" ]]; then
    # The same check of its name, first line and targets, on a copy that ends in PASS.
    { sed '$d' "${log}"; echo "gate-check: PASS ${sha}"; } >"${log}.pass" && mv "${log}.pass" "${log}" || { echo "it can't be read"; return 0; }
    if why="$(gate_log_check "${log}" "${sha}" "${dir}" "${slug}")"; then echo fail; else echo "${why}"; fi
  elif why="$(gate_log_check "${log}" "${sha}" "${dir}" "${slug}")"; then echo pass
  else echo "${why}"; fi
}

own="^${work}/(review(-[0-9]+)?\.md|[A-Za-z0-9._-]+\.log)$"
passed=""; failed=""; notes=""
commits="$(git -C "${dir}" rev-list --first-parent "${head}")" || die "the commits of ${head} can't be listed"
while IFS= read -r c; do
  changed="$(git -C "${dir}" diff --name-only --no-renames "${c}" "${head}")" || die "the changes since ${c} can't be listed"
  if [[ -n "${changed}" ]] && grep -qvE "${own}" <<<"${changed}"; then break; fi
  v="$(judge "${c}")"
  case "${v}" in
    pass) passed="${passed:-${c}}" ;;
    fail) failed="${failed:-${c}}" ;;
    none) ;;
    *) notes="${notes}; gate-${c:0:7}: ${v}" ;;
  esac
done <<<"${commits}"

if [[ -n "${failed}" ]]; then to=failure; word=FAIL; sha="${failed}"
elif [[ -n "${passed}" ]]; then to=success; word=PASS; sha="${passed}"
else die "no gate log in ${work}/ on ${head:0:7} speaks for its code, so nothing is posted${notes}. Run scripts/gate-check.sh on the head, commit its log there, push, and run this again"; fi
log="${work}/gate-${sha}.log"
ans="$(net gh api -X POST "repos/${slug}/statuses/${head}" -f "state=${to}" -f "context=macos-native" \
  -f "description=gate ${word} on ${sha:0:7}: ${log}" -f "target_url=https://github.com/${slug}/blob/${head}/${log}" 2>&1)" \
  || die "GitHub refused the status: ${ans}"
got="$(jq -r '"\(.context) \(.state)"' <<<"${ans}" 2>/dev/null)" || got="an answer that can't be read"
[[ "${got}" == "macos-native ${to}" ]] || die "GitHub answered '${got}', not 'macos-native ${to}'"
echo "macos-native-status: ${to} on ${slug}@${head}, from ${log}"
[[ "${to}" == success ]] || exit 1
