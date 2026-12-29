#!/usr/bin/env bash
# No here-document (<<EOF) or here-string (<<<"x") in a factory script (#290).
# bash 3.2, the macOS version, writes each one's temp file in the system temp
# folder whatever TMPDIR is, and in the current folder when it can't; a
# sandboxed session refuses both, so the script fails there. Use a quoted
# string, or `< <(printf '%s\n' "$x")`, which is a pipe.
#
# Reads every tracked shell file (a sh or bash shebang, or a first line
# `# shellcheck shell=`) outside scripts/tests/: the suites run from a checkout
# they can write in. Comment lines are skipped. A heuristic: a << in code or a
# string that a delimiter follows counts, so an arithmetic shift by a variable would too.
# Run by `make lint`. Exit 0: clean. Exit 1: findings, one `file:line: why`
# each. Exit 2: usage, or the root is not a git work tree.
#
# Usage: scripts/heredoc-check.sh [--root DIR]
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
if [[ $# -eq 2 && "$1" == --root ]]; then root="$2"; elif [[ $# -ne 0 ]]; then echo "usage: scripts/heredoc-check.sh [--root DIR]" >&2; exit 2; fi
git -C "${root}" rev-parse --is-inside-work-tree >/dev/null 2>&1 \
  || { echo "heredoc-check: ${root} is not a git work tree" >&2; exit 2; }
root="$(git -C "${root}" rev-parse --show-toplevel)"

found=0
while IFS= read -r -d '' f; do
  [[ "${f}" != scripts/tests/* && -f "${root}/${f}" ]] || continue
  head -n 1 "${root}/${f}" | grep -qE '^#(!.*(/|env )(ba)?sh([[:space:]]|$)| shellcheck shell=)' || continue
  out="$(awk -v F="${f}" '
    /^[[:space:]]*#/ { next }
    /<<[<]/ || /<<-?[[:space:]]*(\\|["\047])?[A-Za-z_]/ { print F ":" NR ": a here-document or here-string; its temp file ignores TMPDIR in bash 3.2" }
  ' "${root}/${f}")"
  if [[ -n "${out}" ]]; then printf '%s\n' "${out}"; found=1; fi
done < <(git -C "${root}" ls-files -z)

if [[ ${found} -ne 0 ]]; then
  printf '%s\n' "heredoc-check: FAILED. Use a quoted string, or a printf in a process substitution (#290)" >&2
  exit 1
fi
echo "heredoc-check: clean"
