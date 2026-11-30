#!/usr/bin/env bash
# The temp command only inside the helper (#68, standards/hooks-and-checks.md;
# Alexis, 2026-11-29, D2). Fails on any call of it in a tracked shell file other
# than scripts/lib/tmp.sh, and on tmp_dir / tmp_file inside $( ), backticks or a
# pipeline, where a failure would be discarded. Comment lines and trailing
# comments don't count. Shell files are the tracked files whose first line is a
# sh or bash shebang, as in scripts/shellcheck-baseline.sh. No baseline: zero
# findings allowed. Run by `make lint` after ShellCheck.
# Exit 0: clean. Exit 1: findings, one `file:line: why` each. Exit 2: usage, or
# the root is not a git work tree.
#
# Usage: scripts/mktemp-check.sh [--root DIR]
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
usage() { sed -n '/^# Usage:/,/^set -euo/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2; }

root="${HERE}/.."
while [[ $# -gt 0 ]]; do
  case "$1" in
    --root) [[ $# -ge 2 ]] || usage; root="$2"; shift 2 ;;
    *) usage ;;
  esac
done
git -C "${root}" rev-parse --is-inside-work-tree >/dev/null 2>&1 \
  || { echo "mktemp-check: ${root} is not a git work tree" >&2; exit 2; }
root="$(cd "${root}" && pwd -P)"
HELPER="scripts/lib/tmp.sh"

found=0
while IFS= read -r -d '' f; do
  [[ "${f}" == "${HELPER}" ]] && continue
  [[ -f "${root}/${f}" ]] || continue
  head -n 1 "${root}/${f}" | grep -qE '^#!.*(/|env )(ba)?sh([[:space:]]|$)' || continue
  out="$(awk -v F="${f}" -v W="mk""temp" '   # the word is built, so this file passes its own check
    { line = $0 }
    line ~ /^[[:space:]]*#/ { next }
    { sub(/[[:space:]]#.*$/, "", line) }
    line ~ ("(^|[^A-Za-z0-9_-])" W "([^A-Za-z0-9_-]|$)") {
      print F ":" NR ": the temp command outside scripts/lib/tmp.sh (use tmp_dir or tmp_file)"; next }
    line ~ /\$\(([^)]*[^A-Za-z0-9_])?tmp_(dir|file)([^A-Za-z0-9_]|$)/ || line ~ /`[^`]*tmp_(dir|file)[^`]*`/ {
      print F ":" NR ": tmp_dir/tmp_file inside $( ) or backticks; call it as a plain command"; next }
    line ~ /(^|[^|])\|[^|]*(^|[^A-Za-z0-9_])tmp_(dir|file)([^A-Za-z0-9_]|$)/ || line ~ /(^|[^A-Za-z0-9_])tmp_(dir|file)([^A-Za-z0-9_]|$)[^|;&]*\|([^|]|$)/ {
      print F ":" NR ": tmp_dir/tmp_file in a pipeline; call it as a plain command"; next }
  ' "${root}/${f}")"
  if [[ -n "${out}" ]]; then printf '%s\n' "${out}"; found=1; fi
done < <(git -C "${root}" ls-files -z)

if [[ ${found} -ne 0 ]]; then
  echo "mktemp-check: FAILED. Create temp paths only with tmp_dir/tmp_file from ${HELPER} (#68)" >&2
  exit 1
fi
echo "mktemp-check: clean"
