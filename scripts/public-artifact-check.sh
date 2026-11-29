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
# Exit 0: clean. Exit 1: a reference was found (each is printed). Exit 2: usage,
# or the deny file is unset, empty or unreadable.
set -euo pipefail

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

found=0
for f in "$@"; do
  for p in "${patterns[@]}"; do
    if hits="$(grep -n -E -i -- "${p}" "${f}" 2>/dev/null)"; then
      while IFS= read -r h; do
        echo "${f}:${h%%:*}: matches /${p}/" >&2
      done <<<"${hits}"
      found=1
    fi
  done
done

if [[ "${found}" -ne 0 ]]; then
  echo "public-artifact-check: FAILED. Cite a resource the reader can open (PR, commit, published doc), or drop the reference." >&2
  exit 1
fi
echo "public-artifact-check: clean ($# input(s), ${#patterns[@]} patterns)"
