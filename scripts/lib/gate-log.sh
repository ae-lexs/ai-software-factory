# shellcheck shell=bash
# The shared gate-log check (#72 D4; Alexis, 2026-12-05). Sourced by
# scripts/manifest.sh (advance, closing execute in a direct-push repo or one
# that lists gate targets, #123) and by
# .githooks/pre-push (a push to main), so the two accept the same logs.
#
#   gate_list SLUG              factory.yaml on stdin -> the repo's gate targets, space-separated
#   gate_slug REPO_DIR          origin's fetch URL -> OWNER/REPO ('' when there is none)
#   gate_log_dir REPO_DIR       factory/gate/ under `git rev-parse --git-common-dir` (#72 D1): one
#                               folder per clone, shared by its worktrees, never committed
#   gate_log_check LOG SHA REPO_DIR SLUG
#                               0 when LOG is gate-<SHA>.log, its first line is `gate-check: <SHA>`,
#                               its last line is `gate-check: PASS <SHA>`, and its `targets:` line is
#                               the gate list for SLUG in factory.yaml at SHA in REPO_DIR. Otherwise 1,
#                               with the reason on stdout (the caller adds its own prefix).
# A log from gate-check.sh --targets (an override, for tests) is refused: its
# targets differ from the list (#71 F2).

gate_list() {
  awk -v r="  $1:" '
    $0 == r { inrepo = 1; next }
    inrepo && /^  [^ ]/ { inrepo = 0 }
    inrepo && /^    gate:[[:space:]]*\[/ { s = $0; sub(/^[^[]*\[/, "", s); sub(/\].*$/, "", s); gsub(/,/, " ", s); gsub(/[[:space:]]+/, " ", s); sub(/^ /, "", s); sub(/ $/, "", s); print s; exit }
  '
}

gate_slug() {
  local url
  url="$(git -C "$1" remote get-url origin 2>/dev/null || true)"
  [[ -n "${url}" ]] || return 0
  sed -E 's#^(git@[^:]+:|https?://[^/]+/)##; s#\.git$##' < <(printf '%s\n' "${url}")
}

gate_log_dir() {
  local cd
  cd="$(cd "$1" && cd "$(git rev-parse --git-common-dir)" && pwd -P)" || return 1
  printf '%s/factory/gate\n' "${cd}"
}

gate_log_check() {
  local log="$1" sha="$2" repo="$3" slug="$4" name want got first
  name="${log##*/}"
  [[ "${name}" == "gate-${sha}.log" ]] || { echo "${name} is not named for ${sha}"; return 1; }
  [[ -f "${log}" ]] || { echo "${name} is not in ${log%/*}"; return 1; }
  [[ "$(tail -n 1 "${log}")" == "gate-check: PASS ${sha}" ]] \
    || { echo "${name} does not end in 'gate-check: PASS ${sha}'"; return 1; }
  first="$(head -n 1 "${log}")"
  [[ "${first}" == "gate-check: ${sha}" ]] \
    || { echo "${name} records commit '${first#gate-check: }', not ${sha}"; return 1; }
  want="$(git -C "${repo}" show "${sha}:factory.yaml" 2>/dev/null | gate_list "${slug}")"
  got="$(sed -n 's/^targets: //p' "${log}" | head -n 1)"
  [[ -n "${want}" && "${got}" == "${want}" ]] \
    || { echo "${name} ran targets '${got}', but factory.yaml at ${sha} lists '${want}' for ${slug}"; return 1; }
  return 0
}
