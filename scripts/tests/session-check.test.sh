#!/usr/bin/env bash
# Tests for scripts/session-check.sh. Each case writes a fixture prompt and
# asserts the exit code. Usage: scripts/tests/session-check.test.sh (make test)
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT

prompt() { # file session-line [stage-entered-line]
  printf '# Fixture prompt\n\n**Prompt id:** `p-1` · **Stage:** execute\n%s\n%s\n\n## Goal\n\nx\n' "$2" "${3:-}" >"$1"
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
# #41 review attempt 3 Q1 (K1): the template's own header, filled the wrong
# way. Ran in session not backticked, or empty, must refuse; it must never
# read the Stage entered time (on its own line in the template) as the id.
TPL_SE="$(grep -m1 -F '**Stage entered:**' "${HERE}/../templates/compiled-prompt.md")"
tpl_prompt() { # file ran-in-session-value
  local l="${TPL_LINE//${BT}<session id>${BT}/$2}"
  l="${l//<stage entered>/2026-12-05T01:00:00Z}"
  if [[ "${TPL_SE}" == "${TPL_LINE}" ]]; then prompt "$1" "${l}"; else prompt "$1" "${l}" "${TPL_SE//<stage entered>/2026-12-05T01:00:00Z}"; fi
}
tpl_prompt "${T}/tpl-nobt.md" "aaaa-1111"
tpl_prompt "${T}/tpl-empty.md" ""
run_case "Q1: template header, id not backticked: refused" 1 "${T}/tpl-nobt.md" zzzz-9999
run_case "Q1: template header, id empty: refused" 1 "${T}/tpl-empty.md" zzzz-9999

# ---- #102 Q1, D2 (a): a field ends at the next **Label:** on its line. A
# field after an unbackticked id is never read as the id (context E1, E2;
# #101 row 26): a prompt that ran in this session must not pass as fresh.
prompt "${T}/q1-other.md" "**Previous:** ${BT}none${BT} · **Ran in session:** abc-123 · **Stage entered:** ${BT}2026-01-01T00:00:00Z${BT}"
prompt "${T}/q1-same.md" "**Previous:** ${BT}none${BT} · **Ran in session:** fx-session · **Stage entered:** ${BT}2026-01-01T00:00:00Z${BT}"
prompt "${T}/q1-bt.md" "**Ran in session:** ${BT}bbbb-2222${BT} · **Stage entered:** ${BT}2026-01-01T00:00:00Z${BT}"
prompt "${T}/q1-split.md" "**Ran in session:** ${BT}bbbb · **Stage entered:** x${BT}"
run_case "#102 Q1 E1: field after an unbackticked id (other): refused" 1 "${T}/q1-other.md" zzzz-9999
run_case "#102 Q1 E2: field after an unbackticked id (this session): refused" 1 "${T}/q1-same.md" fx-session
msg_q1() { # name file session
  out="$(env -u FACTORY_SESSION_ID -u CLAUDE_CODE_SESSION_ID "${HERE}/session-check.sh" "$2" "$3" 2>&1)"; rc=$?
  if [[ ${rc} -eq 1 ]] && grep -qF 'records no session' <<<"${out}"; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-40s want=1 got=%s\n' "${s}" "$1" "${rc}"
  [[ ${s} == PASS ]] || printf '       %s\n' "${out}"
}
msg_q1 "#102 Q1 E2: refused as 'records no session'" "${T}/q1-same.md" fx-session
run_case "#102 D2 (a): backticked id before the next field: read (same)" 1 "${T}/q1-bt.md" bbbb-2222
run_case "#102 D2 (a): backticked id before the next field: read (other)" 0 "${T}/q1-bt.md" zzzz-9999
run_case "#102 D2 (a): a backtick pair across the next label: refused" 1 "${T}/q1-split.md" zzzz-9999

# ---- #41 D2: enforced where an attempt starts.
# session-check.sh --attempt MANIFEST: the n-th execute entry needs its own
# prompt-execute-<n>.md, not yet run by another session. The previous prompt
# must record a session: this one (a continuation, rule 7, Alexis 2026-12-11,
# #188) or another.
mkm() { # dir n-execute-entries
  mkdir -p "$1"; { printf -- '---\ntype: manifest\nschema_version: 1\nid: 7\nstage: execute\nstages:\n'
    for ((k=1; k<=$2; k++)); do printf '  - name: execute\n    entered: 2026-12-05T0%s:00:00Z\n    left: null\n    gate_evidence: null\n' "${k}"; done
    printf -- '---\n'; } >"$1/manifest.md"
}
# #41 review attempt 2 N2: a prompt is tied to the execute entry it was written
# for (its Stage entered); P ties it to the manifest's last entry by default.
SE() { local l; l="$(grep 'entered:' "$1/manifest.md" | tail -n 1)"; printf '%s' "${l##*entered: }"; }
P() { # file session [entered]
  local d; d="$(dirname "$1")"
  prompt "$1" "**Ran in session:** ${BT}$2${BT}" "**Stage entered:** ${BT}${3:-$(SE "${d}")}${BT}"
}
A="${T}/att"
mkm "${A}/1" 1; P "${A}/1/prompt-execute-1.md" aaaa-1111
run_case "--attempt: first entry, its prompt in this session" 0 --attempt "${A}/1/manifest.md" aaaa-1111
run_case "--attempt: first entry, its prompt ran in another session" 1 --attempt "${A}/1/manifest.md" bbbb-2222
mkm "${A}/2" 1
run_case "--attempt: no prompt for the entry: refused" 1 --attempt "${A}/2/manifest.md" aaaa-1111
mkm "${A}/3" 2; P "${A}/3/prompt-execute-1.md" aaaa-1111 2026-12-05T01:00:00Z
run_case "--attempt: retry with no new prompt (the moved case)" 1 --attempt "${A}/3/manifest.md" bbbb-2222
out="$(env -u FACTORY_SESSION_ID -u CLAUDE_CODE_SESSION_ID "${HERE}/session-check.sh" --attempt "${A}/3/manifest.md" bbbb-2222 2>&1)"
if grep -q 'prompt-execute-2' <<<"${out}"; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-40s %s\n' "${s}" "the refusal names the missing prompt" "${out}"
P "${A}/3/prompt-execute-2.md" aaaa-1111
run_case "--attempt: new prompt, same session as the previous (#188 continuation)" 0 --attempt "${A}/3/manifest.md" aaaa-1111
P "${A}/3/prompt-execute-2.md" bbbb-2222
run_case "--attempt: new prompt from another session" 0 --attempt "${A}/3/manifest.md" bbbb-2222
run_case "--attempt: unreadable manifest" 2 --attempt "${A}/nope/manifest.md" aaaa-1111

# ---- #41 review F1 (a), Alexis 2026-12-05: the attempt's prompt is the newest
# prompt-execute-*.md (highest number); the prompt before it is the next lower
# number. The execute-entry count is not used.
mkm "${A}/h" 4; P "${A}/h/prompt-execute-1.md" aaaa-1111; P "${A}/h/prompt-execute-2.md" cccc-3333
run_case "F1a history: 4 entries, newest prompt 2 in this session" 0 --attempt "${A}/h/manifest.md" cccc-3333
mkm "${A}/r" 2; P "${A}/r/prompt-execute-1.md" aaaa-1111; P "${A}/r/prompt-execute-2.md" bbbb-2222; P "${A}/r/prompt-execute-3.md" cccc-3333
run_case "F1b re-issued prompt: 2 entries, newest prompt 3 in this session" 0 --attempt "${A}/r/manifest.md" cccc-3333
run_case "F1b re-issued: the prompt before the newest is 2, not entry-count based" 1 --attempt "${A}/r/manifest.md" bbbb-2222
mkm "${A}/num" 2; P "${A}/num/prompt-execute-2.md" aaaa-1111; P "${A}/num/prompt-execute-10.md" cccc-3333
run_case "numeric order: 10 is newer than 2 (this session)" 0 --attempt "${A}/num/manifest.md" cccc-3333
run_case "numeric order: 10 is newer than 2 (2's session refused)" 1 --attempt "${A}/num/manifest.md" aaaa-1111
mkm "${A}/gap" 2; P "${A}/gap/prompt-execute-1.md" aaaa-1111; P "${A}/gap/prompt-execute-3.md" aaaa-1111
run_case "a gap in numbering: the next lower prompt ran in this session (#188 continuation)" 0 --attempt "${A}/gap/manifest.md" aaaa-1111

# ---- #41 review F2 (K4): the attempt check runs after the prompt exists: not
# in SKILL step 2, and in step 7 after factory-new compiled-prompt.
SK="${HERE}/../skills/factory-run/SKILL.md"
step2="$(grep -m1 '^2\. \*\*Session check' "${SK}" || true)"
if [[ -n "${step2}" && "${step2}" != *"--attempt"* ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-40s\n' "${s}" "SKILL step 2 does not run --attempt"
step7="$(awk '/^7\. \*\*Do the stage/ {s=1} s && /^8\. / {exit} s' "${SK}")"
fn="${step7%%factory-new compiled-prompt*}"; sc="${step7%%session-check.sh --attempt*}"
if [[ "${fn}" != "${step7}" && "${sc}" != "${step7}" && ${#fn} -lt ${#sc} ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-40s\n' "${s}" "SKILL step 7: factory-new compiled-prompt, then session-check.sh --attempt"
TPL="${HERE}/../templates/compiled-prompt.md"
if sed -n '/^## Standing rules/,/^## /p' "${TPL}" | grep -qF -- '--attempt'; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-40s\n' "${s}" "the template's standing rules name --attempt (review N2)"

# ---- #41 review attempt 2 N1 (K1): never a silent exit. A prompt-execute-*.md
# whose name has no number, or that is not a regular file, and no prompt at
# all, each refuse with a message naming the cause. One shared listing
# (scripts/lib/prompts.sh), so factory-new refuses the same names.
msg_case() { # name expected-exit pattern args...
  local name="$1" want="$2" pat="$3"; shift 3
  out="$(env -u FACTORY_SESSION_ID -u CLAUDE_CODE_SESSION_ID "${HERE}/session-check.sh" "$@" 2>&1)"; rc=$?
  if [[ ${rc} -eq ${want} ]] && grep -qF -- "${pat}" <<<"${out}"; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-40s want=%s got=%s\n' "${s}" "${name}" "${want}" "${rc}"
  [[ ${s} == PASS ]] || printf '%s\n' "${out:-<no output>}" | sed 's/^/       /'
}
mkm "${A}/s" 1; P "${A}/s/prompt-execute-1.md" aaaa-1111; printf 'notes\n' >"${A}/s/prompt-execute-notes.md"
msg_case "N1: a prompt-execute name with no number: refused, named" 1 'prompt-execute-notes.md' --attempt "${A}/s/manifest.md" aaaa-1111
mkm "${A}/d" 1; P "${A}/d/prompt-execute-1.md" aaaa-1111; mkdir -p "${A}/d/prompt-execute-2.md"
msg_case "N1: a prompt-execute directory: refused, named" 1 'prompt-execute-2.md' --attempt "${A}/d/manifest.md" aaaa-1111
msg_case "N1: no prompt: refused with its message" 1 'No compiled prompt' --attempt "${A}/2/manifest.md" aaaa-1111
mkm "${A}/dup" 1; P "${A}/dup/prompt-execute-1.md" aaaa-1111; P "${A}/dup/prompt-execute-01.md" aaaa-1111
msg_case "duplicate numbers (1, 01): refused, named" 1 'More than one' --attempt "${A}/dup/manifest.md" aaaa-1111

# ---- #41 review attempt 2 N2 (K1): the newest prompt is tied to the current
# execute entry. A retry in the same session with no new prompt (the newest
# prompt still tied to the first entry) is refused.
mkm "${A}/t" 2; P "${A}/t/prompt-execute-1.md" aaaa-1111 2026-12-05T01:00:00Z
msg_case "N2: same-session retry, no new prompt: refused" 1 'Stage entered' --attempt "${A}/t/manifest.md" aaaa-1111
mkm "${A}/u" 1; prompt "${A}/u/prompt-execute-1.md" "**Ran in session:** ${BT}aaaa-1111${BT}"
msg_case "N2: a prompt with no Stage entered: refused" 1 'Stage entered' --attempt "${A}/u/manifest.md" aaaa-1111
mkm "${A}/v" 1; prompt "${A}/v/prompt-execute-1.md" "**Ran in session:** ${BT}aaaa-1111${BT}" "**Stage entered:** ${BT}<stage entered>${BT}"
msg_case "N2: Stage entered left as the placeholder: refused" 1 'Stage entered' --attempt "${A}/v/manifest.md" aaaa-1111
msg_case "N2: a prompt tied to the current entry passes" 0 'first prompt of execute' --attempt "${A}/1/manifest.md" aaaa-1111

# ---- #102 Q3 (context E7): the last execute entry has no entered time; the
# entered of an earlier execute entry is never carried over to it.
mkdir -p "${A}/q3"; printf -- '---\ntype: manifest\nschema_version: 1\nid: 7\nstage: execute\nstages:\n  - name: execute\n    entered: 2026-01-01T00:00:00Z\n    left: 2026-01-02T00:00:00Z\n    gate_evidence: x\n  - name: review\n    entered: 2026-01-02T00:00:00Z\n    left: 2026-01-03T00:00:00Z\n    reopened: back\n  - name: execute\n    left: null\n---\n' >"${A}/q3/manifest.md"
P "${A}/q3/prompt-execute-1.md" aaaa-1111 2026-01-01T00:00:00Z
msg_case "#102 Q3 E7: no entered on the last execute entry: refused" 1 'no entered time' --attempt "${A}/q3/manifest.md" aaaa-1111

echo "session-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
