#!/usr/bin/env bash
# Tests for scripts/session-check.sh. Each case writes a fixture prompt and
# asserts the exit code. Usage: scripts/tests/session-check.test.sh (make test)
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=/dev/null  # scripts/lib/tmp.sh, a dynamic path (as in factory-config.sh)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2   # tmp_dir / tmp_file (#68)
tmp_dir T; trap 'rm -rf "${T}"' EXIT

prompt() { # file session-line
  printf '# Fixture prompt\n\n**Prompt id:** `p-1` · **Stage:** execute\n%s\n\n## Goal\n\nx\n' "$2" >"$1"
}
prompt "${T}/same.md"     '**Ran in session:** `aaaa-1111`'
prompt "${T}/other.md"    '**Ran in session:** `bbbb-2222`'
prompt "${T}/missing.md"  ''
prompt "${T}/template.md" '**Ran in session:** `<session id>`'

pass=0; fail=0
run_case() { # name expected-exit args...
  local name="$1" want="$2"; shift 2
  out="$(env -u FACTORY_SESSION_ID -u CLAUDE_CODE_SESSION_ID "${HERE}/session-check.sh" "$@" 2>&1)"; rc=$?
  if [[ ${rc} -eq ${want} ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-40s want=%s got=%s\n' "${s}" "${name}" "${want}" "${rc}"
  [[ ${s} == PASS ]] || sed 's/^/       /' <<<"${out}"
}

run_case "same session as previous"          1 "${T}/same.md" aaaa-1111
run_case "different session"                 0 "${T}/other.md" aaaa-1111
run_case "previous records no session"       1 "${T}/missing.md" aaaa-1111
run_case "previous has the template placeholder" 1 "${T}/template.md" aaaa-1111
run_case "first run of a chain"              0 none aaaa-1111
run_case "no current session id"             2 "${T}/other.md"
run_case "unreadable previous prompt"        2 "${T}/nope.md" aaaa-1111
# The id can come from the environment, as a Claude Code session provides it.
out="$(env -u FACTORY_SESSION_ID CLAUDE_CODE_SESSION_ID=aaaa-1111 "${HERE}/session-check.sh" "${T}/same.md" 2>&1)"; rc=$?
if [[ ${rc} -eq 1 ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-40s want=1 got=%s\n' "${s}" "same session, id from environment" "${rc}"

echo "session-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
