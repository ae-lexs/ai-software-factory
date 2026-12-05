#!/usr/bin/env bash
# Every check is one make target, called the same way by the local hook,
# gate-check and CI (#77, issue decision 2; D2, Alexis, 2026-12-05). This test
# reads the callers: the pre-commit hook and every CI workflow step must reach
# the secrets scanner through make (`make scan-staged`, `make scan`), never by
# calling scripts/gitleaks-scan.sh directly; the targets run the same script
# with the same mode as before, and the required job name `gitleaks` stays.
# Usage: scripts/tests/check-entrypoints.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
ROOT="${HERE}/.."
pass=0; fail=0
result() { # ok name [detail]
  if [[ "$1" -eq 1 ]]; then pass=$((pass+1)); printf 'PASS %s\n' "$2"; else fail=$((fail+1)); printf 'FAIL %s %s\n' "$2" "${3:-}"; fi
}
yes_if() { if "$@"; then echo 1; else echo 0; fi; }

# The make targets: scan (history) and scan-staged (staged), each one recipe line.
recipe() { awk -v t="$1:" '$1 == t { r = 1; next } r && /^\t/ { sub(/^\t/, ""); print; exit } r && !/^\t/ { exit }' "${ROOT}/Makefile"; }
result "$(yes_if [ "$(recipe scan)" == "scripts/gitleaks-scan.sh history" ])" "make scan runs scripts/gitleaks-scan.sh history" "$(recipe scan)"
result "$(yes_if [ "$(recipe scan-staged)" == "scripts/gitleaks-scan.sh staged" ])" "make scan-staged runs scripts/gitleaks-scan.sh staged" "$(recipe scan-staged)"
result "$(yes_if grep -Eq '^\.PHONY:.*[[:space:]]scan-staged([[:space:]]|$)' "${ROOT}/Makefile")" "scan-staged is .PHONY"

# The pre-commit hook: through make, not the script (comments ignored).
hook_code="$(grep -v '^[[:space:]]*#' "${ROOT}/.githooks/pre-commit")"
result "$(yes_if grep -Eq 'make[[:space:]].*scan-staged' <<<"${hook_code}")" "pre-commit calls make scan-staged"
result "$(yes_if [ "$(grep -c 'gitleaks-scan\.sh' <<<"${hook_code}")" -eq 0 ])" "pre-commit does not call gitleaks-scan.sh directly"

# CI: no workflow step calls the scanner script; the gitleaks job runs make scan.
direct=0
for wf in "${ROOT}"/.github/workflows/*.yaml "${ROOT}"/.github/workflows/*.yml; do
  [[ -f "${wf}" ]] || continue
  n="$(grep -v '^[[:space:]]*#' "${wf}" | grep -c 'gitleaks-scan\.sh' || true)"
  direct=$((direct + n))
done
result "$(yes_if [ "${direct}" -eq 0 ])" "no workflow step calls gitleaks-scan.sh directly" "${direct} found"
gl="${ROOT}/.github/workflows/gitleaks.yaml"
result "$(yes_if grep -Eq '^[[:space:]]+run:[[:space:]]+make scan[[:space:]]*$' "${gl}")" "the gitleaks workflow runs make scan"
result "$(yes_if grep -Eq '^[[:space:]]+name:[[:space:]]+gitleaks[[:space:]]*$' "${gl}")" "the required job name gitleaks is unchanged"
result "$(yes_if grep -Eq 'fetch-depth:[[:space:]]+0' "${gl}")" "the gitleaks job still checks out the full history"

echo "check-entrypoints: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
