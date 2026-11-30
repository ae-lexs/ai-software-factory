#!/usr/bin/env bash
# Check text bound for a public artifact (an issue body or comment, a PR body,
# a published doc) for references its readers cannot open.
# Standard: standards/public-artifacts.md.
#
# Usage: scripts/public-artifact-check.sh FILE...    (or - for stdin)
#
# Built-in patterns catch wiki-links, local file paths and private-note URLs.
# Names that are private to the operator (the vault's folder name, its note
# names) cannot be listed in a public repo without leaking them, so they come
# from a file outside it: PUBLIC_ARTIFACT_DENY_FILE, one extended regex per
# line, '#' comments allowed. The check fails closed without that file: unset,
# empty or unreadable, it exits 2 and reports nothing clean, because without
# the private names it can't tell a clean text from one naming a private note
# (Alexis, 2026-11-29; factory#18). A project with no private names points it at
# a file with no patterns, which is an explicit choice.
#
# Every input is checked by every pattern, or the check refuses (factory#20):
# each FILE must be a regular, readable file; stdin (`-`, at most once) is read
# once and every pattern runs on that copy; a grep error (an invalid pattern in
# the deny file, an unreadable input) exits 2 instead of counting as no match.
#
# Exit 0: clean. Exit 1: a reference was found (each is printed). Exit 2: usage,
# the deny file is unset, empty or unreadable, an input is missing or not a
# file, or grep failed on a pattern.
set -euo pipefail
# shellcheck source=/dev/null  # scripts/lib/tmp.sh, a dynamic path (as in factory-config.sh)
. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2   # tmp_dir / tmp_file (#68)

[[ $# -ge 1 ]] || { echo "usage: public-artifact-check.sh FILE... (or -)" >&2; exit 2; }

builtin_patterns=(
  '\[\['                                   # Obsidian wiki-link
  'obsidian://'                            # Obsidian URI
  '\.obsidian/'                            # a vault's config folder
  'file://'                                # local file URL
  '(^|[^A-Za-z0-9_.])/(Users|home)/[A-Za-z0-9._-]+'  # macOS or Linux home path
  '(^|[^A-Za-z0-9_.])/(private/(tmp|var)|var/folders)/'  # macOS temp paths
  '(^|[[:space:]`(])~/'                    # home-relative path
  '[A-Za-z]:\\(Users|Documents)\\'         # Windows home path
)

patterns=("${builtin_patterns[@]}")
deny="${PUBLIC_ARTIFACT_DENY_FILE:-}"
if [[ -z "${deny}" ]]; then
  echo "public-artifact-check: FAILED CLOSED. PUBLIC_ARTIFACT_DENY_FILE is unset or empty, so private names can't be checked. Set it to your deny file (a file with no patterns if the project has no private names)." >&2
  exit 2
fi
# A regular, readable file: a directory passes -r, but read fails on it and
# would load no names (review F1).
[[ -f "${deny}" && -r "${deny}" ]] || { echo "public-artifact-check: FAILED CLOSED. PUBLIC_ARTIFACT_DENY_FILE=${deny} is not a readable file" >&2; exit 2; }
# `|| [[ -n ... ]]` keeps a last line that has no final newline (review F2).
while IFS= read -r line || [[ -n "${line}" ]]; do
  line="${line%%#*}"; line="${line%"${line##*[![:space:]]}"}"
  [[ -n "${line}" ]] && patterns+=("${line}")
done <"${deny}"

# Inputs first, before any pattern runs: nothing unreadable is reported clean.
stdin_copy=""
trap 'if [[ -n "${stdin_copy}" ]]; then rm -f "${stdin_copy}"; fi' EXIT
for f in "$@"; do
  if [[ "${f}" == - ]]; then
    [[ -z "${stdin_copy}" ]] || { echo "public-artifact-check: FAILED CLOSED. stdin (-) given more than once; it can be read only once" >&2; exit 2; }
    # Read stdin once: grep would consume it on the first pattern (review F3).
    # A copy that can't be made or read is "cannot run" (2), never "found" (review F2).
    tmp_file stdin_copy
    cat >"${stdin_copy}" || { echo "public-artifact-check: FAILED CLOSED. cannot read stdin" >&2; exit 2; }
  else
    [[ -f "${f}" && -r "${f}" ]] || { echo "public-artifact-check: FAILED CLOSED. input ${f} is not a readable file" >&2; exit 2; }
  fi
done

found=0
for f in "$@"; do
  src="${f}"; [[ "${f}" == - ]] && src="${stdin_copy}"
  for p in "${patterns[@]}"; do
    # grep: 0 match, 1 no match, anything else an error, never "no match" (review F4).
    # -a: input with a NUL byte is still text, so every hit is "N:..." and BSD grep
    # never prints "Binary file <path> matches" with the temp path (factory#20 F1).
    rc=0; hits="$(grep -a -n -E -i -- "${p}" "${src}" 2>/dev/null)" || rc=$?
    case "${rc}" in
      0) while IFS= read -r h; do echo "${f}:${h%%:*}: matches /${p}/" >&2; done <<<"${hits}"; found=1 ;;
      1) ;;
      *) echo "public-artifact-check: FAILED CLOSED. grep failed (exit ${rc}) on pattern /${p}/ for input ${f} (an invalid pattern, or an input it could not read)" >&2; exit 2 ;;
    esac
  done
done

if [[ "${found}" -ne 0 ]]; then
  echo "public-artifact-check: FAILED. Cite a resource the reader can open (PR, commit, published doc), or drop the reference." >&2
  exit 1
fi
echo "public-artifact-check: clean ($# input(s), ${#patterns[@]} patterns)"
