#!/usr/bin/env bash
# The known failure classes (#96; Alexis, 2026-12-05): standards/hooks-and-checks.md
# lists K1-K5, and every execute run is sent to them before it writes code: the
# execute contract and the compiled-prompt template both name the section. A
# rename or a dropped pointer fails here. K5's advice is also run against make
# itself (#96 review F1): a value from the environment survives only when the
# recipe reads it as $$VAR.
# Usage: scripts/tests/failure-classes.test.sh
set -uo pipefail
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT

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

# K5, the text: the row tells the reader to read an environment value as $$VAR.
k5="$(awk '/^## Known failure classes/ {s=1; next} s && /^## / {s=0} s' "${STD}" 2>/dev/null | grep "^| K5 |" || true)"
# Quoted, so the shell does not split or glob it (#96 review attempt 2 N1), and
# the half that fixes review F1: never $(VAR) (N2).
want="\"\$\$VAR\""
if [[ "${k5}" == *"${want}"* ]]; then r=1; else r=0; fi
result "${r}" "K5 says to read an environment value as ${want}"
want="never \`\$(VAR)\`"
if [[ "${k5}" == *"${want}"* ]]; then r=1; else r=0; fi
result "${r}" "K5 says ${want}"

# K5, the behaviour (#96 review F1): GNU make imports the environment as make
# variables, so $(V) in a recipe is still expanded by make; $$V is read by the
# shell. Fixture values hold $(echo x) and $$. K2: the caller's MAKEFLAGS are cleared.
cat >"${T}/Makefile" <<'MAKEFILE' || { echo "failure-classes: cannot write the make fixture" >&2; exit 2; }
show:
	@printf "%s\n" "make-ref=[$(V)]" "shell-ref=[$$V]"
MAKEFILE
k5make() { env -u MAKEFLAGS -u MFLAGS -u GNUMAKEFLAGS make -s -f "${T}/Makefile" "$@" 2>&1; }
for v in "\$(echo x)" "a\$\$b"; do
  out="$(V="${v}" k5make show)"
  if [[ "${out}" == *"shell-ref=[${v}]"* ]]; then r=1; else r=0; fi
  result "${r}" "K5: an environment value read as \$\$V arrives unchanged (${v})"
  if [[ "${out}" != *"make-ref=[${v}]"* ]]; then r=1; else r=0; fi
  result "${r}" "K5: an environment value read as \$(V) is changed by make (${v})"
  out="$(k5make show "V=${v}")"
  if [[ "${out}" != *"shell-ref=[${v}]"* && "${out}" != *"make-ref=[${v}]"* ]]; then r=1; else r=0; fi
  result "${r}" "K5: make V=<value> is changed by make either way (${v})"
done

has "execute contract names the section" "${ROOT}/stages/execute.md" "Known failure classes"
has "compiled-prompt template names the section" "${ROOT}/templates/compiled-prompt.md" "Known failure classes"
has "factory-run skill names the section" "${ROOT}/skills/factory-run/SKILL.md" "Known failure classes"

echo "failure-classes: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
