#!/usr/bin/env bash
# Scan for secrets with gitleaks in Docker. Nothing is installed on the host.
#
# Usage: scripts/gitleaks-scan.sh staged    (the pre-commit hook)
#        scripts/gitleaks-scan.sh history   (make scan: every commit, as CI does)
#
# Works from a git worktree. A worktree's .git is a file that points into the
# main clone's git directory, outside the working folder, so mounting only the
# working folder leaves gitleaks with no repository: it logs "not a git
# repository", scans 0 bytes and exits 0. Both folders are mounted here, at
# their host paths, so the pointer resolves inside the container.
#
# Fails closed. Any gitleaks error line fails the scan, and so does a scan that
# read nothing while there was something to read: staged added lines but 0
# bytes scanned, or a history scan whose commit count is not the number of
# commits that add or change file content (merges included).
# A history scan of a shallow clone fails too: there, git and gitleaks agree on
# a truncated history, so the count guard alone can't see what is missing.
#
# The count (factory#197; Alexis approved it under execute rule 1,
# https://github.com/ae-lexs/ai-software-factory/pull/196#issuecomment-7676593767).
# gitleaks counts a commit only when its patch has a text hunk in a file it
# does not delete (measured on v8.28.0, factory#197): rename-only, mode-only
# and empty commits, commits that only add empty files, and commits that only
# delete files, are not counted. So the expected number is the commits that
# add or change file content: a commit with, against any parent, a raw line
# that is an add (A) or a typechange (T) whose new blob is not the empty blob,
# or a modify, rename or copy (M, R, C) whose blob id changed. Binary files
# count as content. A typechange is counted even when its blob id stays the
# same (a file whose content is exactly the path a symlink names, turned into
# that symlink, or back): git log -p shows it as a delete plus an add, so
# gitleaks sees a text hunk and counts it (factory#197 review 2 F1). A
# typechange to an empty file adds no hunk, and is not counted by either.
# Every commit gitleaks counts is in that set, so equal counts mean none was
# skipped. Fewer fails (a content commit was not scanned,
# binary-only ones included, as before factory#197). More fails too: then this
# model of what gitleaks counts is wrong, and the count proves nothing. A count
# that can't be read fails (exit 2).
#
# Both sides read history with the same explicit options (LOG_OPTS): --root,
# -M and --diff-merges=separate, so a repo's log.showRoot, diff.renames or
# log.diffMerges can't drop a root commit, merge patches or rename detection
# on one side only; --no-textconv and --no-ext-diff, so no configured driver
# rewrites a patch. The host's count also reads no global or system git config
# (GIT_CONFIG_GLOBAL=/dev/null, GIT_CONFIG_NOSYSTEM=1): the container's git
# has no config that changes a diff (its global config holds only
# safe.directory) (factory#197 review 1 F1, review 2 F3).
#
# CI runs this script (`history`), so the server-side backstop has the same
# guards as `make scan`. Tests: scripts/tests/gitleaks-scan.test.sh.
set -euo pipefail
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2

GITLEAKS_IMAGE="ghcr.io/gitleaks/gitleaks:v8.28.0"
# The history read, the same on both sides (see the header).
LOG_OPTS="--all --full-history --diff-merges=separate --root -M --no-textconv --no-ext-diff"
MODE="${1:?usage: gitleaks-scan.sh staged|history}"

ROOT="$(cd "$(git rev-parse --show-toplevel)" && pwd -P)"
COMMON="$(cd "$(git rev-parse --git-common-dir)" && pwd -P)"

mounts=(-v "${ROOT}:${ROOT}")
case "${COMMON}/" in
  "${ROOT}/"*) ;;                          # a normal clone: .git is inside ROOT
  *) mounts+=(-v "${COMMON}:${COMMON}") ;; # a worktree: mount the common git dir too
esac

# `git commit -a` (and `git commit <path>`) runs the hook against a temporary
# index named in GIT_INDEX_FILE. Without it the container reads the real index,
# which holds none of those changes, and scans 0 bytes. Pass it through, as an
# absolute path; it lives inside the git directory, which is mounted above.
envs=()
if [[ -n "${GIT_INDEX_FILE:-}" ]]; then
  idx="${GIT_INDEX_FILE}"
  [[ "${idx}" = /* ]] || idx="${PWD}/${idx}"
  envs+=(-e "GIT_INDEX_FILE=${idx}")
fi

case "${MODE}" in
  staged)  args=(--staged) ;;
  # --diff-merges=separate (what -m means by default): give merge commits a
  # patch against each parent. Without it `git log -p`
  # shows no diff for a merge, so lines that only a merge introduced (an "evil
  # merge") are never scanned: a fake token added that way passed.
  history) args=(--verbose "--log-opts=${LOG_OPTS}") ;;
  *) echo "gitleaks-scan: unknown mode '${MODE}' (staged|history)" >&2; exit 2 ;;
esac

if [[ "${MODE}" == history && "$(git rev-parse --is-shallow-repository)" == true ]]; then
  echo "gitleaks-scan: FAILED (shallow clone: history is incomplete; CI needs checkout fetch-depth: 0)" >&2
  exit 1
fi

log=""
tmp_file log
trap 'rm -f "${log}"' EXIT

set +e
docker run --rm "${mounts[@]}" "${envs[@]+"${envs[@]}"}" -w "${ROOT}" "${GITLEAKS_IMAGE}" \
  git "${ROOT}" "${args[@]}" --redact --no-banner --exit-code 1 2>&1 | tee "${log}"
status="${PIPESTATUS[0]}"
set -e

if [[ "${status}" -ne 0 ]]; then
  echo "gitleaks-scan: FAILED (gitleaks exit ${status}: a leak was found or the scan errored)" >&2
  exit "${status}"
fi

plain="$(sed 's/\x1b\[[0-9;]*m//g' "${log}")"

if grep -q ' ERR ' < <(printf '%s\n' "${plain}"); then
  echo "gitleaks-scan: FAILED (gitleaks logged an error; the scan is not trustworthy)" >&2
  exit 1
fi

case "${MODE}" in
  staged)
    # -z: "<added> TAB <deleted> TAB <name>"; a rename's name is empty, and its two
    # names follow on their own. A name may start with a tab, which gives a fourth field.
    added="$(git diff -z --cached --numstat -M --no-relative --ignore-submodules=none | LC_ALL=C tr '\0\n' '\n\001' | LC_ALL=C awk -F '\t' '
      skip > 0 { skip--; next }
      { a += ($1 == "-" ? 0 : $1); if (NF == 3 && $3 == "") skip = 2 }
      END { print a + 0 }')"
    if [[ "${added}" -gt 0 ]] && grep -q 'scanned ~0 bytes' < <(printf '%s\n' "${plain}"); then
      echo "gitleaks-scan: FAILED (${added} staged lines added, but gitleaks scanned 0 bytes)" >&2
      exit 1
    fi
    ;;
  history)
    # The commits that add or change file content (see the header), from the
    # raw diff: ":<old mode> <new mode> <old blob> <new blob> <status>", then
    # the name, or the two names of a rename or copy, each on its own (-z).
    export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
    if ! empty="$(git hash-object -t blob --stdin </dev/null)"; then
      echo "gitleaks-scan: FAILED (git can't name the empty blob; the scan's count can't be checked)" >&2
      exit 2
    fi
    # shellcheck disable=SC2086 # LOG_OPTS is a list of plain options, split on purpose
    if ! raw="$(git log ${LOG_OPTS} -z --raw -M --no-relative --ignore-submodules=none --no-show-signature --no-abbrev --format='commit %H' | LC_ALL=C tr '\0\n' '\n\001')"; then
      echo "gitleaks-scan: FAILED (git can't list the commits that add or change file content; the scan's count can't be checked)" >&2
      exit 2
    fi
    expected="$(LC_ALL=C awk -v empty="${empty}" '
      skip > 0 { skip--; next }
      { sub(/^\001/, "") }
      $1 == "commit" && NF == 2 { c = $2; next }
      /^:/ { skip = ($5 ~ /^[RC]/ ? 2 : 1) }
      /^:/ && (($5 ~ /^[AT]/ && $4 != empty) || ($5 ~ /^[MRC]/ && $3 != $4)) && !seen[c]++ { n++ }
      END { print n + 0 }' < <(printf '%s\n' "${raw}"))"
    total="$(git rev-list --count --all)"
    scanned="$(sed -n 's/.*INF \([0-9][0-9]*\) commits scanned.*/\1/p' < <(printf '%s\n' "${plain}") | tail -1)"
    if [[ "${scanned:-0}" -ne "${expected}" ]]; then
      echo "gitleaks-scan: FAILED (${expected} of ${total} commits add or change file content, but gitleaks scanned ${scanned:-0})" >&2
      exit 1
    fi
    ;;
esac
