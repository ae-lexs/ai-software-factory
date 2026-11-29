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
# line, '#' comments allowed. Without that file the check still runs, and says
# that the private-name patterns were skipped.
#
# Exit 0: clean. Exit 1: a reference was found (each is printed). Exit 2: usage.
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
if [[ -n "${deny}" ]]; then
  [[ -r "${deny}" ]] || { echo "public-artifact-check: cannot read PUBLIC_ARTIFACT_DENY_FILE=${deny}" >&2; exit 2; }
  while IFS= read -r line; do
    line="${line%%#*}"; line="${line%"${line##*[![:space:]]}"}"
    [[ -n "${line}" ]] && patterns+=("${line}")
  done <"${deny}"
else
  echo "public-artifact-check: PUBLIC_ARTIFACT_DENY_FILE unset; private-name patterns skipped" >&2
fi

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
