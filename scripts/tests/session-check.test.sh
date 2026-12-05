#!/usr/bin/env bash
# Tests for scripts/session-check.sh. Each case writes a fixture prompt and
# asserts the exit code. Usage: scripts/tests/session-check.test.sh (make test)
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT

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


BT="$(printf '\140')"   # a literal backtick, kept out of single quotes (SC2016)
# ---- #41 D1 (a): the first backticked id after the label, whatever comes before it.
prompt "${T}/subagent.md" "**Ran in session:** a subagent of ${BT}aaaa-1111${BT}, given only the spec"
prompt "${T}/prose-after.md" "**Ran in session:** ${BT}bbbb-2222${BT} (resumed after a checkpoint)"
prompt "${T}/two-ids.md" "**Previous:** ${BT}cccc-3333${BT} · **Ran in session:** ${BT}bbbb-2222${BT}, then ${BT}dddd-4444${BT}"
prompt "${T}/label-only.md" '**Ran in session:** not recorded'
run_case "E2 form: prose before the id, same session" 1 "${T}/subagent.md" aaaa-1111
run_case "E2 form: prose before the id, other session" 0 "${T}/subagent.md" zzzz-9999
run_case "prose after the id still read"     0 "${T}/prose-after.md" aaaa-1111
run_case "two ids: the first after the label (same)" 1 "${T}/two-ids.md" bbbb-2222
run_case "two ids: a backticked id before the label is not read" 0 "${T}/two-ids.md" cccc-3333
run_case "label with no backticked id: refused" 1 "${T}/label-only.md" aaaa-1111
# Drift: the template's own line, placeholder replaced, must be read.
TPL_LINE="$(grep -m1 -F '**Ran in session:**' "${HERE}/../templates/compiled-prompt.md")"
if [[ -n "${TPL_LINE}" ]]; then result_tpl=0; else result_tpl=1; fi
prompt "${T}/tpl-filled.md" "${TPL_LINE//<session id>/eeee-5555}"
prompt "${T}/tpl-raw.md" "${TPL_LINE}"
if [[ ${result_tpl} -eq 0 ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-40s\n' "${s}" "the template has a Ran in session line"
run_case "template line filled: read (same session)" 1 "${T}/tpl-filled.md" eeee-5555
run_case "template line filled: read (other session)" 0 "${T}/tpl-filled.md" aaaa-1111
run_case "template line unfilled: refused"   1 "${T}/tpl-raw.md" aaaa-1111

# ---- #41 D2: enforced where an attempt starts.
# session-check.sh --attempt MANIFEST: the n-th execute entry needs its own
# prompt-execute-<n>.md, not yet run by another session, and the previous
# prompt must have run in another session.
mkm() { # dir n-execute-entries
  mkdir -p "$1"; { printf -- '---\ntype: manifest\nschema_version: 1\nid: 7\nstage: execute\nstages:\n'
    for ((k=1; k<=$2; k++)); do printf '  - name: execute\n    entered: 2026-12-05T0%s:00:00Z\n    left: null\n    gate_evidence: null\n' "${k}"; done
    printf -- '---\n'; } >"$1/manifest.md"
}
A="${T}/att"
mkm "${A}/1" 1; prompt "${A}/1/prompt-execute-1.md" "**Ran in session:** ${BT}aaaa-1111${BT}"
run_case "--attempt: first entry, its prompt in this session" 0 --attempt "${A}/1/manifest.md" aaaa-1111
run_case "--attempt: first entry, its prompt ran in another session" 1 --attempt "${A}/1/manifest.md" bbbb-2222
mkm "${A}/2" 1
run_case "--attempt: no prompt for the entry: refused" 1 --attempt "${A}/2/manifest.md" aaaa-1111
mkm "${A}/3" 2; prompt "${A}/3/prompt-execute-1.md" "**Ran in session:** ${BT}aaaa-1111${BT}"
run_case "--attempt: retry with no new prompt (the moved case)" 1 --attempt "${A}/3/manifest.md" bbbb-2222
out="$(env -u FACTORY_SESSION_ID -u CLAUDE_CODE_SESSION_ID "${HERE}/session-check.sh" --attempt "${A}/3/manifest.md" bbbb-2222 2>&1)"
if grep -q 'prompt-execute-2' <<<"${out}"; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-40s %s\n' "${s}" "the refusal names the missing prompt" "${out}"
prompt "${A}/3/prompt-execute-2.md" "**Ran in session:** ${BT}aaaa-1111${BT}"
run_case "--attempt: new prompt, same session as the previous" 1 --attempt "${A}/3/manifest.md" aaaa-1111
prompt "${A}/3/prompt-execute-2.md" "**Ran in session:** ${BT}bbbb-2222${BT}"
run_case "--attempt: new prompt from another session" 0 --attempt "${A}/3/manifest.md" bbbb-2222
run_case "--attempt: unreadable manifest" 2 --attempt "${A}/nope/manifest.md" aaaa-1111

# factory-new.sh compiled-prompt refuses a new prompt in the session that ran the previous one.
FW="${T}/fw"; mkdir -p "${FW}/7"
printf 'FACTORY_REPOS=( "acme/app|%s|/nowhere" )\n' "${FW}" >"${T}/fw.config"
prompt "${FW}/7/prompt-execute-1.md" "**Ran in session:** ${BT}aaaa-1111${BT}"
nw() { env FACTORY_CONFIG="${T}/fw.config" FACTORY_SESSION_ID="$1" "${HERE}/factory-new.sh" compiled-prompt acme/app#7 >/dev/null 2>&1; }
nw aaaa-1111; rc=$?
if [[ ${rc} -eq 1 && ! -e "${FW}/7/prompt-execute-2.md" ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-40s want=1 got=%s\n' "${s}" "factory-new: same session as the previous prompt: refused, no file" "${rc}"
nw bbbb-2222; rc=$?
if [[ ${rc} -eq 0 && -e "${FW}/7/prompt-execute-2.md" ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-40s want=0 got=%s\n' "${s}" "factory-new: another session: prompt-execute-2 written" "${rc}"

echo "session-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
