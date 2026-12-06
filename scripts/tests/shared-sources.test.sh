#!/usr/bin/env bash
# Shared sources read correctly in any repo (factory#108; the "Shared scripts"
# section of standards/hooks-and-checks.md). For every file in that section's
# table:
#   (a) the file exists and can be read;
#   (b) it carries no bare issue reference: a '#' and digits not preceded by a
#       letter, digit, '_', '/', '#' or '-' (write factory#68, not #68: copied
#       into another repo, #68 names that repo's issue);
#   (c) every lib/<name>.sh it sources is in the table too, so a consuming
#       repo knows to keep it as a pinned copy.
# The table is read from the standard; no row, an unreadable standard or an
# unreadable listed file fails (K1). Fixture lines pin the bare-reference pattern.
# Usage: scripts/tests/shared-sources.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
ROOT="${HERE}/.."
STD="${ROOT}/standards/hooks-and-checks.md"
pass=0; fail=0
result() { # ok name
  if [[ "$1" -eq 1 ]]; then pass=$((pass+1)); printf 'PASS %s\n' "$2"; else fail=$((fail+1)); printf 'FAIL %s\n' "$2"; fi
}
# The pattern, as an ERE for grep -E.
BARE='(^|[^A-Za-z0-9_/#-])#[0-9]+'
is_bare() { printf '%s\n' "$1" | grep -qE -- "${BARE}"; }

# The pattern itself.
for line in '# cites #68 here' '(#77 review F1)' '#12 at the start'; do
  if is_bare "${line}"; then r=1; else r=0; fi
  result "${r}" "pattern: '${line}' is a bare reference"
done
for line in '# cites factory#68' 'see RMP#105' 'issues/68#issuecomment-1' 'file.sh#L12' 'a-#3' '#!/usr/bin/env bash' '# no ref'; do
  if is_bare "${line}"; then r=0; else r=1; fi
  result "${r}" "pattern: '${line}' is not a bare reference"
done

[[ -r "${STD}" ]] || { echo "shared-sources: FAILED CLOSED. cannot read ${STD}" >&2; exit 2; }
# The table's File column: backticked paths in rows of the section.
files=()
while IFS= read -r f; do files+=("${f}"); done < <(
  awk '/^## Shared scripts/ {s=1; next} s && /^## / {s=0} s && /^\| /' "${STD}" \
    | cut -d'|' -f2 | grep -oE "\`[^\`]+\`" | tr -d "\`"
)
result "$(( ${#files[@]} > 0 ))" "the shared-scripts table lists files (${#files[@]})"
[[ ${#files[@]} -gt 0 ]] || { printf 'shared-sources: %d passed, %d failed\n' "${pass}" "${fail}"; exit 1; }

listed() { local x; for x in "${files[@]}"; do [[ "${x}" == "$1" ]] && return 0; done; return 1; }

for f in "${files[@]}"; do
  p="${ROOT}/${f}"
  if [[ -f "${p}" && -r "${p}" ]]; then r=1; else r=0; fi
  result "${r}" "(a) ${f} exists and is readable"
  [[ "${r}" -eq 1 ]] || continue
  hits="$(grep -nE -- "${BARE}" "${p}" || true)"
  if [[ -z "${hits}" ]]; then r=1; else r=0; printf '%s\n' "${hits}" | sed "s|^|  ${f}:|"; fi
  result "${r}" "(b) ${f} has no bare issue reference"
  while IFS= read -r lib; do
    [[ -n "${lib}" ]] || continue
    if listed "scripts/lib/${lib}"; then r=1; else r=0; fi
    result "${r}" "(c) scripts/lib/${lib}, sourced by ${f}, is in the table"
  done < <(grep -E '^[[:space:]]*(\.|source)[[:space:]].*lib/[A-Za-z0-9_.-]+\.sh' "${p}" \
             | grep -oE 'lib/[A-Za-z0-9_.-]+\.sh' | sed 's|^lib/||' | sort -u)
done

printf 'shared-sources: %d passed, %d failed\n' "${pass}" "${fail}"
[[ "${fail}" -eq 0 ]]
