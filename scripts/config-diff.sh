#!/usr/bin/env bash
# The differential for factory#134 (ADR-001 D3): run the shell reader
# (scripts/factory-config.sh as it is at BASE) and `factory config` on every
# subcommand over the local config, and compare stdout and exit codes. Prints
# counts and the names of differing keys or subcommands only, never a value,
# so the result can be posted on the issue.
# Usage: scripts/config-diff.sh FACTORY_BINARY [BASE]   (BASE defaults to origin/main)
# Exit 0: no difference. Exit 1: a difference (listed). Exit 2: usage or setup.
set -uo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
bin="${1:-}"; base="${2:-origin/main}"
[[ -n "${bin}" && -x "${bin}" ]] || { echo "usage: config-diff.sh FACTORY_BINARY [BASE]" >&2; exit 2; }
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${here}/lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
git -C "${here}/.." show "${base}:scripts/factory-config.sh" >"${T}/old.sh" || { echo "config-diff: can't read scripts/factory-config.sh at ${base}" >&2; exit 2; }
# The repos to locate: every repo factory.yaml lists (public names), issue 1.
repos=()
while IFS= read -r r; do repos+=("${r}"); done < <(awk '/^repos:/{inr=1; next} inr && /^[^ #]/{inr=0} inr && /^  [^ #][^:]*:$/{s=$0; sub(/^  /, "", s); sub(/:$/, "", s); print s}' "${here}/../factory.yaml")
same=0; diffs=()
cmp_one() { # label args...
  local label="$1"; shift
  bash "${T}/old.sh" "$@" >"${T}/a.out" 2>/dev/null; local ra=$?
  "${bin}" config "$@" >"${T}/b.out" 2>/dev/null; local rb=$?
  if [[ ${ra} -ne ${rb} ]]; then diffs+=("${label}: exit ${ra} vs ${rb}"); return; fi
  if cmp -s "${T}/a.out" "${T}/b.out"; then same=$((same+1)); return; fi
  # Name the differing keys (KEY=... lines) or the numbers of differing lines; never a value.
  local keys
  keys="$(diff <(grep -o '^[A-Za-z_][A-Za-z0-9_]*=' "${T}/a.out") <(grep -o '^[A-Za-z_][A-Za-z0-9_]*=' "${T}/b.out") | grep -E '^[<>]' | sed 's/^[<>] //; s/=$//' | sort -u | tr '\n' ' ')"
  local kv
  kv="$(paste -d'\t' "${T}/a.out" "${T}/b.out" 2>/dev/null | awk -F'\t' '$1!=$2{ if (index($1, "=")) { k=$1; sub(/=.*/, "", k); print k } else print "line " NR }' | sort -u | tr '\n' ' ')"
  diffs+=("${label}: output differs (keys only in one: ${keys:-none}; lines that differ: ${kv:-none})")
}
for s in env roots clones delete-roots; do cmp_one "${s}" "${s}"; done
for r in "${repos[@]}"; do cmp_one "locate ${r}#1" locate "${r}#1"; done
cmp_one "locate (no argument)" locate
echo "config-diff: $((same + ${#diffs[@]})) compared, ${same} identical, ${#diffs[@]} different (base ${base})"
for d in "${diffs[@]}"; do echo "  ${d}"; done
[[ ${#diffs[@]} -eq 0 ]]
