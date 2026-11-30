#!/usr/bin/env bash
# Tests for scripts/factory-config.sh. The output is eval'd by the entry skill,
# so paths with spaces must survive (the first /factory-run broke on one).
# Usage: scripts/tests/factory-config.test.sh
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=/dev/null  # scripts/lib/tmp.sh, a dynamic path (as in factory-config.sh)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2   # tmp_dir / tmp_file (#68)
tmp_dir T; trap 'rm -rf "${T}"' EXIT
cat >"${T}/config" <<'CFG'
FACTORY_REPOS=( "acme/app|/notes/My Vault/App work|/src/app" )
PUBLIC_ARTIFACT_DENY_FILE="/notes/My Vault/deny list.txt"
CFG
export FACTORY_CONFIG="${T}/config"
pass=0; fail=0
ok() { if eval "$2"; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi; printf '%-4s %s\n' "${s}" "$1"; }
ok "locate output evals, path with spaces intact" \
  'eval "$("${HERE}/factory-config.sh" locate acme/app#7)" && [[ "${manifest}" == "/notes/My Vault/App work/7/manifest.md" && "${clone}" == /src/app ]]'
ok "env output evals, deny path with spaces intact" \
  'eval "$("${HERE}/factory-config.sh" env)" && [[ "${PUBLIC_ARTIFACT_DENY_FILE}" == "/notes/My Vault/deny list.txt" ]]'
ok "unknown repo exits 1" '! "${HERE}/factory-config.sh" locate acme/other#7 2>/dev/null; [[ $? -eq 0 ]] && { "${HERE}/factory-config.sh" locate acme/other#7 >/dev/null 2>&1; [[ $? -eq 1 ]]; }'
ok "no config exits 2" '( FACTORY_CONFIG="${T}/none" "${HERE}/factory-config.sh" roots >/dev/null 2>&1; [[ $? -eq 2 ]] )'
echo "factory-config: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
