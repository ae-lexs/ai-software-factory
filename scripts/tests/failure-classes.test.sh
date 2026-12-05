#!/usr/bin/env bash
# The known failure classes (#96; Alexis, 2026-12-05): standards/hooks-and-checks.md
# lists K1-K5, and every execute run is sent to them before it writes code: the
# execute contract and the compiled-prompt template both name the section. A
# rename or a dropped pointer fails here.
# Usage: scripts/tests/failure-classes.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
ROOT="${HERE}/.."
STD="${ROOT}/standards/hooks-and-checks.md"
pass=0; fail=0
result() { # ok name
  if [[ "$1" -eq 1 ]]; then pass=$((pass+1)); printf 'PASS %s\n' "$2"; else fail=$((fail+1)); printf 'FAIL %s\n' "$2"; fi
}
has() { # name file fixed-string
  if [[ -r "$2" ]] && grep -qF -- "$3" "$2"; then result 1 "$1"; else result 0 "$1"; fi
}

has "the standard has the section" "${STD}" "## Known failure classes"
for k in K1 K2 K3 K4 K5; do
  # One table row per class, inside the section.
  n="$(awk '/^## Known failure classes/ {s=1; next} s && /^## / {s=0} s' "${STD}" 2>/dev/null | grep -c "^| ${k} |" || true)"
  result "$(( n == 1 ))" "the section has exactly one ${k} row"
done
has "K2 names MAKEFLAGS" "${STD}" "MAKEFLAGS"
has "execute contract names the section" "${ROOT}/stages/execute.md" "Known failure classes"
has "compiled-prompt template names the section" "${ROOT}/templates/compiled-prompt.md" "Known failure classes"
has "factory-run skill names the section" "${ROOT}/skills/factory-run/SKILL.md" "Known failure classes"

echo "failure-classes: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
