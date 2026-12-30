#!/usr/bin/env bash
# The execute gate's evidence, bound to a commit (#71; #69 cause 5; Alexis,
# 2026-12-05, D1-D4 a). Runs a repo's gate targets in a clean detached worktree
# of SHA, never in the working folder, and writes gate-<full sha>.log to --out.
#   1. SHA must resolve to a commit (else exit 2, no log).
#   2. A detached worktree of it, in a temp folder from scripts/lib/tmp.sh;
#      `git status --porcelain` must be empty before the targets run.
#      Before any target, every commit of SHA that origin/main doesn't have (as
#      last fetched; every commit of SHA when there is no origin/main) must have
#      the agent account's email as author and committer (#222;
#      scripts/lib/agent-commits.sh). Any other is named in the log and on
#      stderr, and no target runs. No identity in the local config, or a shallow
#      clone, whose list of commits isn't whole: exit 2, no log.
#   3. Each target runs as `make <target>` in that worktree, in order, stopping
#      at the first failure. Afterwards the status must still be empty, so a
#      target that writes into the tree fails.
#   4. The worktree is removed; the log is written either way.
# Targets come from factory.yaml at SHA, `repos.<owner/repo>.gate` for the
# repo's origin (--targets "a b" overrides it, for tests; advance then refuses
# the log, because its targets differ from the list); none found: exit 2 (fail
# closed, D4). The log's last line is `gate-check: PASS <sha>` or
# `gate-check: FAIL <sha> <target|commit-identity|dirty-before|dirty-after>`; manifest.sh
# advance accepts only the PASS form as execute evidence in a direct-push repo
# or one that lists gate targets, such as the factory on the pull-request flow (#123).
# Docker skips reported by the test runner are listed in the log. The log is
# also copied to factory/gate/ under `git rev-parse --git-common-dir` (#72 D1),
# where .githooks/pre-push looks for it before a push to main.
# Exit 0: every target passed. Exit 1: a target failed, or a commit isn't the
# agent account's. Exit 2: usage, unknown SHA, no targets, no agent identity in
# the local config, a shallow clone, commits that can't be listed, or a dirty tree.
#
# Usage: scripts/gate-check.sh --out DIR [--repo DIR] [--targets "t1 t2"] SHA
set -euo pipefail
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2
# shellcheck source=scripts/lib/gate-log.sh  # gate_log_dir: the copy the pre-push hook reads (#72 D1)
. "${BASH_SOURCE%/*}/lib/gate-log.sh" || exit 2
# shellcheck source=scripts/lib/agent-commits.sh  # agent_email, agent_commits_bad (#222)
. "${BASH_SOURCE%/*}/lib/agent-commits.sh" || exit 2
usage() { sed -n '/^# Usage:/,/^set -euo/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2; }
die() { echo "gate-check: $*" >&2; exit 2; }

repo="."; out=""; targets=""; targets_set=0; sha=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --repo) [[ $# -ge 2 ]] || usage; repo="$2"; shift 2 ;;
    --out) [[ $# -ge 2 ]] || usage; out="$2"; shift 2 ;;
    --targets) [[ $# -ge 2 ]] || usage; targets="$2"; targets_set=1; shift 2 ;;
    -*) usage ;;
    *) [[ -z "${sha}" ]] || usage; sha="$1"; shift ;;
  esac
done
[[ -n "${sha}" && -n "${out}" ]] || usage
[[ -d "${out}" ]] || die "--out '${out}' is not a folder"
# I2 (review 2, Alexis): the caller's make flags (a dry run n, ignore-errors i)
# must not reach the targets, or a red target would exit 0.
unset MAKEFLAGS MFLAGS GNUMAKEFLAGS
# A hook that calls this exports these; the worktree must not inherit them.
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR GIT_OBJECT_DIRECTORY GIT_PREFIX
repo="$(cd "${repo}" && git rev-parse --show-toplevel)" || die "'${repo}' is not a git work tree"
full="$(git -C "${repo}" rev-parse --verify --quiet "${sha}^{commit}")" || die "unknown SHA '${sha}'"

if [[ ${targets_set} -eq 0 ]]; then
  url="$(git -C "${repo}" remote get-url origin 2>/dev/null || true)"
  slug="$(sed -E 's#^(git@[^:]+:|https?://[^/]+/)##; s#\.git$##' < <(printf '%s\n' "${url}"))"
  # F2: the list from factory.yaml at that commit, not the working copy's.
  if [[ -n "${slug}" ]]; then
    targets="$( { git -C "${repo}" show "${full}:factory.yaml" 2>/dev/null || true; } | awk -v r="  ${slug}:" '
      $0 == r { inrepo = 1; next }
      inrepo && /^  [^ ]/ { inrepo = 0 }
      inrepo && /^    gate:[[:space:]]*\[/ { s = $0; sub(/^[^[]*\[/, "", s); sub(/\].*$/, "", s); gsub(/,/, " ", s); print s; exit }
    ')"
  fi
fi
read -r -a tlist < <(printf '%s\n' "${targets}") || true
for t in "${tlist[@]+"${tlist[@]}"}"; do
  [[ "${t}" != -* ]] || die "target '${t}' starts with '-' (make would read it as an option)"
done
[[ ${#tlist[@]} -gt 0 ]] || die "no gate targets for '${slug:-${repo}}' (factory.yaml repos.<repo>.gate, or --targets)"

agent="$(agent_email "${BASH_SOURCE%/*}/factory-config.sh")" || die "${agent}"
# A shallow clone's log stops at its boundary, so the commits can't all be read.
[[ "$(git -C "${repo}" rev-parse --is-shallow-repository)" == false ]] \
  || die "${repo} is a shallow clone (or can't say), so who made the branch's commits can't be checked; fetch the whole history (git fetch --unshallow)"
tmp_dir T
wt="${T}/wt"
# On exit: remove the worktree from git's list, then the temp folder the helper made.
trap 'git -C "${repo}" worktree remove --force "${wt}" >/dev/null 2>&1 || true; git -C "${repo}" worktree prune >/dev/null 2>&1 || true; rm -rf "${T}"' EXIT
log="${T}/log"
{
  echo "gate-check: ${full}"
  echo "repo: ${slug:-${repo}}"
  echo "time: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "targets: ${tlist[*]}"
} >"${log}"

finish() { # rc last-line
  grep -E '^SKIP ' "${log}" | sed 's/^/skipped: /' >>"${log}.skips" || true
  if [[ -s "${log}.skips" ]]; then cat "${log}.skips" >>"${log}"; fi
  echo "$2" >>"${log}"
  cp "${log}" "${out}/gate-${full}.log"
  # #72 D1: the same bytes in factory/gate/ under the git common dir, where the
  # pre-push hook looks; every worktree of the clone resolves the same folder.
  local gd
  if gd="$(gate_log_dir "${repo}")" && mkdir -p "${gd}" && cp "${log}" "${gd}/gate-${full}.log"; then :
  else echo "gate-check: could not copy the log to ${gd:-the git common dir}; the pre-push hook won't find it" >&2; fi
  echo "$2"
  exit "$1"
}

git -C "${repo}" worktree add --quiet --detach "${wt}" "${full}" >>"${log}" 2>&1 || finish 2 "gate-check: FAIL ${full} worktree"
# What is in the worktree beyond its commit, whatever the person's git settings
# and own ignore file (#295). The repo's .gitignore and .git/info/exclude still count.
left() { git -c core.excludesFile=/dev/null -C "${wt}" status --porcelain -z --untracked-files=all --ignore-submodules=none 2>>"${log}" | tr '\0' '\n'; }
if ! dirt="$(left)" || [[ -n "${dirt}" ]]; then
  printf '%s\n' "${dirt:-git gives no status for the worktree}" >>"${log}"
  finish 2 "gate-check: FAIL ${full} dirty-before"
fi
echo "status before: clean" >>"${log}"
base=()
if git -C "${repo}" rev-parse --verify --quiet refs/remotes/origin/main >/dev/null; then base=(--not refs/remotes/origin/main); fi
# One field a line, joined by 0x1f once any 0x1f inside a field is gone; no
# replace ref stands in for a commit.
if ! commits="$(git --no-replace-objects -C "${repo}" log --no-show-signature --format='%H%n%ae%n%ce%n%s' "${full}" ${base[@]+"${base[@]}"} 2>>"${log}" \
  | LC_ALL=C tr '\037' ' ' | paste -d $'\037' - - - -)"; then
  finish 2 "gate-check: FAIL ${full} commit-identity"
fi
bad="$(agent_commits_bad "${agent}" < <(printf '%s\n' "${commits}"))"
if [[ -n "${bad}" ]]; then
  while IFS= read -r line; do echo "gate-check: not the agent account's commit (#222): ${line}"; done < <(printf '%s\n' "${bad}") | tee -a "${log}" >&2
  finish 1 "gate-check: FAIL ${full} commit-identity"
fi
echo "commits since main: $(grep -c . < <(printf '%s\n' "${commits}") || true), all by the agent account" >>"${log}"
for t in "${tlist[@]}"; do
  rc=0
  make -C "${wt}" "${t}" >>"${log}" 2>&1 || rc=$?
  echo "target ${t}: exit ${rc}" >>"${log}"
  if [[ ${rc} -ne 0 ]]; then finish 1 "gate-check: FAIL ${full} ${t}"; fi
done
if ! dirt="$(left)" || [[ -n "${dirt}" ]]; then
  printf '%s\n' "${dirt:-git gives no status for the worktree}" >>"${log}"
  finish 2 "gate-check: FAIL ${full} dirty-after"
fi
echo "status after: clean" >>"${log}"
finish 0 "gate-check: PASS ${full}"
