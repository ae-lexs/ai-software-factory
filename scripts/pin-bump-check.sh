#!/usr/bin/env bash
# The pin-bump check (#167, M-1 of #145; ADR-001 D5 as amended in v1.1, #134
# Q5 a): a change to the Go code bumps the factory pin, so a clone that pulls it
# rebuilds its binary instead of running the old one behind a matching pin.
#
# Go code is any path under cmd/ or internal/, and go.mod and go.sum, changed
# between the merge base of BASE and HEAD and HEAD (`git diff BASE...HEAD`,
# added, changed, deleted or renamed; read with -z, so a name git would quote
# still counts; matched in any case, since a case-insensitive checkout builds
# Internal/x/a.go as internal/x; --no-relative, so diff.relative in the repo's
# config can't narrow the diff to a subfolder). When there is such a change, the pin
# in HEAD's factory.yaml (tooling.factory.version) must differ from the pin in
# BASE's: BASE is the base branch tip, not the merge base, so a branch that only
# matches a bump main made since it forked still needs its own.
# Both pins are read by this clone's bin/factory (`factory pin`), never by sed,
# and the head's pin is read even with no Go change, so an unreadable
# factory.yaml never passes (standards/hooks-and-checks.md K1).
#
# Run by `make pin-bump` (PIN_BUMP_BASE, PIN_BUMP_HEAD, PIN_BUMP_REPO from the
# environment), which the CI job `pin-bump` runs on every pull request.
#
# The caller's GIT_* variables are cleared first (GIT_DIR, GIT_WORK_TREE,
# GIT_CONFIG_COUNT and the rest), so git reads the repo --repo names, never one
# a hook's GIT_DIR points at (#167 attempt 4, K1).
#
# Exit 0: no Go change, or the pin bumped. Exit 1: a Go change and the same pin
# (both named). Exit 2: usage; the repo is not a git work tree; BASE or HEAD
# is not a commit; the diff can't be read; factory.yaml or its pin can't be read
# at BASE or HEAD. Exit 127: no bin/factory in this clone (run make install).
#
# Usage: scripts/pin-bump-check.sh [--repo DIR] BASE HEAD
set -uo pipefail

usage() { echo "usage: scripts/pin-bump-check.sh [--repo DIR] BASE HEAD" >&2; exit 2; }
die() { echo "pin-bump-check: REFUSED. $*" >&2; exit 2; }

names="$(compgen -e)" || die "can't list the environment"
while IFS= read -r v; do
  if [[ "${v}" == GIT_* ]]; then unset "${v}" || die "can't unset ${v}"; fi
done < <(printf '%s\n' "${names}")

repo="."
if [[ $# -ge 1 && "$1" == "--repo" ]]; then
  [[ $# -ge 2 ]] || usage
  repo="$2"; shift 2
fi
[[ $# -eq 2 && -n "$1" && -n "$2" ]] || usage
base="$1"; head="$2"

s="${BASH_SOURCE[0]}"
while [[ -L "${s}" ]]; do t="$(readlink "${s}")"; [[ "${t}" == /* ]] || t="$(dirname "${s}")/${t}"; s="${t}"; done
clone="$(cd "$(dirname "${s}")/.." && pwd -P)" || die "can't find the factory clone from ${BASH_SOURCE[0]}"
bin="${clone}/bin/factory"
[[ -x "${bin}" ]] || { echo "pin-bump-check: REFUSED. no ${bin} (run make install)" >&2; exit 127; }

git -C "${repo}" rev-parse --is-inside-work-tree >/dev/null 2>&1 || die "'${repo}' is not a git work tree"
for ref in "${base}" "${head}"; do
  git -C "${repo}" rev-parse --verify --quiet "${ref}^{commit}" >/dev/null || die "'${ref}' is not a commit in ${repo}"
done

# pin REF: the pin in REF's factory.yaml, read by bin/factory from the blob.
pin() {
  local y v
  y="$(git -C "${repo}" show "$1:factory.yaml" 2>/dev/null)" || die "can't read factory.yaml at $1"
  v="$(printf '%s\n' "${y}" | "${bin}" pin /dev/stdin 2>&1)" || die "can't read the pin at $1: ${v}"
  printf '%s' "${v}"
}

# goonly: read NUL-separated paths (git diff -z) on stdin and print each one
# under cmd/ or internal/, or go.mod or go.sum, as "  changed: PATH". -z paths
# are never quoted (core.quotePath), so a non-ASCII byte, a quote or a newline
# in a name can't hide it from the match (#167 review F1, K1). The match ignores
# case: on a case-insensitive file system (macOS) Internal/x/a.go is compiled
# as part of internal/x (#167 review attempt 2 N1). The match runs in the C
# locale: each byte is a character, so a byte that isn't valid UTF-8 still
# matches `*`, and case folds the same whatever the caller's locale (glibc's
# tr_TR folds I to a dotless i). C folds only ASCII letters; non-ASCII folding
# (go.ſum on APFS) is tracked in the follow-up issue (#167 attempt 4).
goonly() {
  local p LC_ALL=C
  shopt -s nocasematch
  while IFS= read -r -d '' p || [[ -n "${p}" ]]; do
    case "${p}" in
      cmd/*|internal/*|go.mod|go.sum) printf '  changed: %s\n' "${p}" ;;
    esac
  done
}

hpin="$(pin "${head}")" || exit 2
# pipefail: a git failure fails the pipeline, whatever goonly prints (K3).
gofiles="$(git -C "${repo}" diff -z --name-only --no-renames --no-relative --ignore-submodules=none "${base}...${head}" -- | goonly)" \
  || die "can't read the diff ${base}...${head}"
if [[ -z "${gofiles}" ]]; then
  echo "pin-bump-check: no Go change in ${base}...${head}; pin ${hpin}"
  exit 0
fi
bpin="$(pin "${base}")" || exit 2
if [[ "${bpin}" == "${hpin}" ]]; then
  echo "pin-bump-check: FAIL. a Go change needs a pin bump (tooling.factory.version in factory.yaml): base ${bpin}, head ${hpin}" >&2
  printf '%s\n' "${gofiles}" >&2
  exit 1
fi
echo "pin-bump-check: pin bumped ${bpin} -> ${hpin} with a Go change in ${base}...${head}"
