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
# Pass: a log in H's tree for such a C, a commit of the branch, that
# gate_log_check accepts (scripts/lib/gate-log.sh: the check manifest.sh advance
# and the pre-push hook use), whose targets hold `test` and `macos-native`.
# Failure: a log for the same code that ends in FAIL at `test` or
# `macos-native`, in any commit H holds: replaced by a later run on the same
# commit, deleted, or for a commit an amend left behind.
# One failure posts `failure`, whatever else passed: the code is the same. A
# flaky failure is no exception. As with a CI check that failed and then passed,
# the code changes or a person decides. A pass and no failure posts `success`.
# Neither: nothing is posted, and a log that counts for nothing is named.
#
# The agent account posts it, and nothing else on GitHub vouches for it. It is a
# report by an honest but fallible agent, tied to a SHA and backed by the
# committed log its description and link name (orchestrator, 2026-12-28).
#
# Exit 0: success was posted. Exit 1: failure was posted. Exit 2: no status, or
# one GitHub didn't confirm: usage, no log that counts, a pull request that isn't
# open, a head this clone doesn't have, a failure on a commit it doesn't have,
# another account, or a call that failed.
#
# Usage: scripts/macos-native-status.sh [--repo DIR] OWNER/REPO#ITEM PR
set -euo pipefail
here="${BASH_SOURCE%/*}"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2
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
tmp_dir T
trap 'rm -rf "${T}"' EXIT

ident="$("${here}/factory-config.sh" agent-identity)" || die "the agent account can't be read from the local config"
account="$(sed -n 's/^name=//p' < <(printf '%s\n' "${ident}"))"
login="$(net gh api user | jq -r '.login // empty')" || die "gh can't say which account it uses"
[[ -n "${account}" && "$(tr '[:upper:]' '[:lower:]' < <(printf '%s\n' "${login}"))" == "$(tr '[:upper:]' '[:lower:]' < <(printf '%s\n' "${account}"))" ]] \
  || die "gh uses the account '${login}', not the agent's '${account}'"

ans="$(net gh api "repos/${slug}/pulls/${pr}")" || die "${slug}#${pr} can't be read"
state="$(jq -r '.state // empty' < <(printf '%s\n' "${ans}"))" || die "the answer for ${slug}#${pr} can't be read"
head="$(jq -r '.head.sha // empty' < <(printf '%s\n' "${ans}"))" || die "the answer for ${slug}#${pr} can't be read"
[[ "${head}" =~ ^[0-9a-f]{40}$ ]] || die "GitHub gives no head for ${slug}#${pr}"
[[ "${state}" == open ]] || die "${slug}#${pr} is ${state:-in no state}, not open"
git -C "${dir}" cat-file -e "${head}^{commit}" 2>/dev/null || die "the head ${head} isn't in this clone; fetch it first"

own="^${work}/(review(-[0-9]+)?\.md|[A-Za-z0-9._-]+\.log)$"
# covers SHA: every change from SHA to the head is the item's own review or log.
covers() {
  local p
  git -C "${dir}" diff -z --name-only --no-renames --no-relative --ignore-submodules=none "$1" "${head}" >"${T}/changed" || die "the changes since $1 can't be listed"
  while IFS= read -r -d '' p; do [[ "${p}" =~ ${own} ]] || return 1; done <"${T}/changed"
}
notes=""
note() { notes="${notes}; $1"; }

# Failures: every version of every gate log of the item in the head's history.
failed=""; failed_at=""
git -C "${dir}" log -z --full-history --no-follow -m --diff-filter=AM --no-renames --no-relative --ignore-submodules=none --no-show-signature --format='commit %H' --name-only "${head}" -- "${work}/" >"${T}/versions" \
  || die "the history of ${work}/ can't be read"
at=""
while IFS= read -r -d '' l; do
  l="${l#$'\n'}"   # git puts a line break before a commit's first name
  if [[ "${l}" == "commit "* ]]; then at="${l#commit }"; continue; fi
  [[ "${l}" =~ ^${work}/gate-([0-9a-f]{40})\.log$ ]] || continue
  c="${BASH_REMATCH[1]}"
  git -C "${dir}" show "${at}:${l}" >"${T}/version" || die "${l} at ${at} can't be read"
  last="$(tail -n 1 "${T}/version")"
  [[ "${last}" == "gate-check: FAIL ${c} test" || "${last}" == "gate-check: FAIL ${c} macos-native" ]] || continue
  git -C "${dir}" cat-file -e "${c}^{commit}" 2>/dev/null \
    || die "${l} records a failure on ${c}, which this clone doesn't have, so whether it was this code can't be told; fetch that commit"
  if covers "${c}"; then failed="${c}"; failed_at="${at}"; break; fi
done <"${T}/versions"

# Passes: the logs in the head's own tree.
passed=""
git -C "${dir}" ls-tree -z --name-only "${head}" "${work}/" >"${T}/names" || die "the files of ${work}/ can't be listed"
while IFS= read -r -d '' l; do
  [[ "${l}" =~ ^${work}/gate-([0-9a-f]{40})\.log$ ]] || continue
  c="${BASH_REMATCH[1]}"; log="${T}/gate-${c}.log"
  if ! git -C "${dir}" merge-base --is-ancestor "${c}" "${head}" 2>/dev/null; then note "gate-${c:0:7}: its commit isn't in the branch"; continue; fi
  if ! covers "${c}"; then note "gate-${c:0:7}: it ran on other code"; continue; fi
  targets=" $(git -C "${dir}" show "${c}:factory.yaml" 2>/dev/null | gate_list "${slug}") "
  if [[ "${targets}" != *" test "* || "${targets}" != *" macos-native "* ]]; then note "gate-${c:0:7}: the gate there doesn't list both test and macos-native"; continue; fi
  git -C "${dir}" show "${head}:${l}" >"${log}" || die "${l} can't be read"
  if why="$(gate_log_check "${log}" "${c}" "${dir}" "${slug}")"; then passed="${c}"; else note "gate-${c:0:7}: ${why}"; fi
done <"${T}/names"

if [[ -n "${failed}" ]]; then to=failure; word=FAIL; sha="${failed}"; at="${failed_at}"
elif [[ -n "${passed}" ]]; then to=success; word=PASS; sha="${passed}"; at="${head}"
else die "no gate log in ${work}/ on ${head:0:7} speaks for its code, so nothing is posted${notes}. Run scripts/gate-check.sh on the head, commit its log there, push, and run this again"; fi
log="${work}/gate-${sha}.log"
ans="$(net gh api -X POST "repos/${slug}/statuses/${head}" -f "state=${to}" -f "context=macos-native" \
  -f "description=gate ${word} on ${sha:0:7}: ${log}" -f "target_url=https://github.com/${slug}/blob/${at}/${log}" 2>&1)" \
  || die "GitHub refused the status: ${ans}"
got="$(jq -r '"\(.context) \(.state)"' < <(printf '%s\n' "${ans}") 2>/dev/null)" || got="an answer that can't be read"
[[ "${got}" == "macos-native ${to}" ]] || die "GitHub answered '${got}', not 'macos-native ${to}'"
echo "macos-native-status: ${to} on ${slug}@${head}, from ${log}"
[[ "${to}" == success ]] || exit 1
