#!/usr/bin/env bash
# No assign call names "me" (#301). gh reads that word as the account it is
# logged in as, which for the factory is the agent account (#296), not the
# person who owns the work. A pull request or an issue is assigned to the login
# in factory.yaml's `owner`, by name.
#
# Reads every tracked file, code, contracts and prompts alike, but for
# docs/work/ (records of past items) and third_party/. Flagged: the word as a
# value of --assignee, --add-assignee or -a, after a blank, "=" or nothing,
# quoted or not, anywhere in a comma-separated list, as Go or JSON arguments,
# and on the line after a backslash (the line named is the last one).
# --remove-assignee is no assign call. Not seen: the word held in a variable.
# Run by `make lint`. Exit 0: clean. Exit 1: findings, one `file:line: why`
# each. Exit 2: usage, the root is not a git work tree, or a file can't be read.
#
# Usage: scripts/assignee-check.sh [--root DIR]
set -euo pipefail
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
if [[ $# -eq 2 && "$1" == --root ]]; then root="$2"; elif [[ $# -ne 0 ]]; then echo "usage: scripts/assignee-check.sh [--root DIR]" >&2; exit 2; fi
git -C "${root}" rev-parse --is-inside-work-tree >/dev/null 2>&1 \
  || { echo "assignee-check: ${root} is not a git work tree" >&2; exit 2; }
root="$(git -C "${root}" rev-parse --show-toplevel)"

work=""
tmp_dir work
trap 'rm -rf "${work}"' EXIT
git -C "${root}" ls-files -z >"${work}/files" || { echo "assignee-check: the files of ${root} can't be listed" >&2; exit 2; }

files=()
while IFS= read -r -d '' f; do
  case "${f}" in docs/work/*|third_party/*) continue ;; esac
  [[ -f "${root}/${f}" && ! -L "${root}/${f}" ]] || continue
  files+=("./${f}")   # "./": awk reads a name with "=" in it as an assignment
done <"${work}/files"
[[ ${#files[@]} -gt 0 ]] || { echo "assignee-check: ${root} has no tracked file to read" >&2; exit 2; }

cd "${root}"
LC_ALL=C awk '
  FNR == 1 { part = "" }
  { line = part $0
    if (line ~ /\\$/) { part = substr(line, 1, length(line) - 1) " "; next }
    part = ""
    if (line ~ /(--(add-)?assignee|(^|[^A-Za-z0-9_-])-a)["\047`, \t=]*([A-Za-z0-9-]+,)*@me([^A-Za-z0-9-]|$)/)
      print substr(FILENAME, 3) ":" FNR ": an assign call names the logged-in account, the agent; name the owner in factory.yaml"
  }' "${files[@]}" >"${work}/out" || { echo "assignee-check: a file of ${root} can't be read" >&2; exit 2; }
if [[ -s "${work}/out" ]]; then
  cat "${work}/out"
  echo "assignee-check: FAILED. Assign the owner in factory.yaml by name (#301)" >&2
  exit 1
fi
echo "assignee-check: clean"
