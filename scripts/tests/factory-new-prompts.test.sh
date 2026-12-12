#!/usr/bin/env bash
# needs: docker
# Tests for scripts/factory-new.sh compiled-prompt and session-check (#41):
# factory-new validates what it writes with scripts/artifact-check.sh, which
# runs in Docker, so these cases are apart from session-check.test.sh, whose
# other cases run everywhere (macOS CI included). Usage: make test
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT

BT="$(printf '\140')"   # a literal backtick, kept out of single quotes (SC2016)
prompt() { # file session-line [stage-entered-line]
  printf '# Fixture prompt\n\n**Prompt id:** %sp-1%s · **Stage:** execute\n%s\n%s\n\n## Goal\n\nx\n' "${BT}" "${BT}" "$2" "${3:-}" >"$1"
}

pass=0; fail=0

mkm() { # dir n-execute-entries
  mkdir -p "$1"; { printf -- '---\ntype: manifest\nschema_version: 1\nid: 7\nstage: execute\nstages:\n'
    for ((k=1; k<=$2; k++)); do printf '  - name: execute\n    entered: 2026-12-05T0%s:00:00Z\n    left: null\n    gate_evidence: null\n' "${k}"; done
    printf -- '---\n'; } >"$1/manifest.md"
}
SE() { local l; l="$(grep 'entered:' "$1/manifest.md" | tail -n 1)"; printf '%s' "${l##*entered: }"; }
P() { # file session [entered]
  local d; d="$(dirname "$1")"
  prompt "$1" "**Ran in session:** ${BT}$2${BT}" "**Stage entered:** ${BT}${3:-$(SE "${d}")}${BT}"
}

# factory-new.sh compiled-prompt writes execute attempt 2 in the session that
# ran attempt 1 (#188: rule 7, Alexis 2026-12-11), and in another session too.
# A prompt of any other stage is still refused in the session that ran the
# previous one: a review runs in a fresh context.
# Each fixture has a manifest in an execute entry: since #102 Q2, factory-new
# refuses to write a prompt without one (cases below).
FW="${T}/fw"; mkm "${FW}/7" 1
printf 'FACTORY_REPOS=( "acme/app|%s|/nowhere" )\n' "${FW}" >"${T}/fw.config"
prompt "${FW}/7/prompt-execute-1.md" "**Ran in session:** ${BT}aaaa-1111${BT}"
nw() { env FACTORY_CONFIG="${T}/fw.config" FACTORY_SESSION_ID="$1" "${HERE}/factory-new.sh" compiled-prompt acme/app#7 >/dev/null 2>&1; }
nw aaaa-1111; rc=$?
if [[ ${rc} -eq 0 && -e "${FW}/7/prompt-execute-2.md" ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-40s want=0 got=%s\n' "${s}" "factory-new: execute, same session as the previous prompt: prompt-execute-2 written (#188)" "${rc}"
nw bbbb-2222; rc=$?
if [[ ${rc} -eq 0 && -e "${FW}/7/prompt-execute-3.md" ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-40s want=0 got=%s\n' "${s}" "factory-new: another session: prompt-execute-3 written" "${rc}"
FR="${T}/fr"; mkdir -p "${FR}/7"
printf -- '---\ntype: manifest\nschema_version: 1\nid: 7\nstage: review\nstages:\n  - name: review\n    entered: 2026-12-05T01:00:00Z\n    left: null\n    gate_evidence: null\n---\n' >"${FR}/7/manifest.md"
printf 'FACTORY_REPOS=( "acme/app|%s|/nowhere" )\n' "${FR}" >"${T}/fr.config"
prompt "${FR}/7/prompt-review-1.md" "**Ran in session:** ${BT}aaaa-1111${BT}"
env FACTORY_CONFIG="${T}/fr.config" FACTORY_SESSION_ID=aaaa-1111 "${HERE}/factory-new.sh" compiled-prompt acme/app#7 stage=review >/dev/null 2>&1; rc=$?
if [[ ${rc} -eq 1 && ! -e "${FR}/7/prompt-review-2.md" ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-40s want=1 got=%s\n' "${s}" "factory-new: review, same session as the previous prompt: refused, no file (#188)" "${rc}"
# Review F1 (a), one rule in both places: factory-new numbers after the highest
# prompt, so the prompt it writes is the newest one --attempt reads.
FG="${T}/fg"; mkm "${FG}/7" 1
printf 'FACTORY_REPOS=( "acme/app|%s|/nowhere" )\n' "${FG}" >"${T}/fg.config"
prompt "${FG}/7/prompt-execute-1.md" "**Ran in session:** ${BT}aaaa-1111${BT}"
prompt "${FG}/7/prompt-execute-3.md" "**Ran in session:** ${BT}bbbb-2222${BT}"
env FACTORY_CONFIG="${T}/fg.config" FACTORY_SESSION_ID=cccc-3333 "${HERE}/factory-new.sh" compiled-prompt acme/app#7 >/dev/null 2>&1; rc=$?
if [[ ${rc} -eq 0 && -e "${FG}/7/prompt-execute-4.md" && ! -e "${FG}/7/prompt-execute-2.md" ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-40s want=0 got=%s\n' "${s}" "factory-new after a gap (1, 3): writes 4, the newest" "${rc}"

# factory-new: the same listing refuses the same names, and it fills Stage
# entered from the manifest's current entry.
fn_case() { # name expected-exit pattern config
  local name="$1" want="$2" pat="$3" cfg="$4"
  out="$(env FACTORY_CONFIG="${cfg}" FACTORY_SESSION_ID=zzzz-9999 "${HERE}/factory-new.sh" compiled-prompt acme/app#7 2>&1)"; rc=$?
  if [[ ${rc} -eq ${want} ]] && grep -qF -- "${pat}" <<<"${out}"; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-40s want=%s got=%s\n' "${s}" "${name}" "${want}" "${rc}"
  [[ ${s} == PASS ]] || printf '%s\n' "${out:-<no output>}" | sed 's/^/       /'
}
FS="${T}/fs"; mkdir -p "${FS}/7"; printf 'FACTORY_REPOS=( "acme/app|%s|/nowhere" )\n' "${FS}" >"${T}/fs.config"
P "${FS}/7/prompt-execute-1.md" aaaa-1111 x; printf 'notes\n' >"${FS}/7/prompt-execute-notes.md"
fn_case "factory-new: a name with no number: refused, named" 1 'prompt-execute-notes.md' "${T}/fs.config"
if [[ ! -e "${FS}/7/prompt-execute-2.md" ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-40s\n' "${s}" "factory-new refused: no file written"
FD="${T}/fd"; mkdir -p "${FD}/7"; printf 'FACTORY_REPOS=( "acme/app|%s|/nowhere" )\n' "${FD}" >"${T}/fd.config"
P "${FD}/7/prompt-execute-1.md" aaaa-1111 x; P "${FD}/7/prompt-execute-01.md" aaaa-1111 x
fn_case "factory-new: duplicate numbers: refused" 1 'More than one' "${T}/fd.config"
FE="${T}/fe"; mkm "${FE}/7" 2; printf 'FACTORY_REPOS=( "acme/app|%s|/nowhere" )\n' "${FE}" >"${T}/fe.config"
fn_case "factory-new: first prompt written" 0 'prompt-execute-1.md' "${T}/fe.config"
if grep -qF "**Stage entered:** ${BT}2026-12-05T02:00:00Z${BT}" "${FE}/7/prompt-execute-1.md"; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-40s\n' "${s}" "factory-new: Stage entered = the current execute entry"

# ---- #102 Q2 (K1; #101 rows 104-107): the manifest missing, unreadable, empty,
# or not in an execute entry: exit 2, a factory-new message, nothing written.
q2() { # name pattern setup-fn
  local d="${T}/q2-$3"; mkdir -p "${d}/7"; printf 'FACTORY_REPOS=( "acme/app|%s|/nowhere" )\n' "${d}" >"${d}.config"
  "$3" "${d}/7/manifest.md"
  fn_case "$1" 2 "$2" "${d}.config"
  if [[ -z "$(find "${d}/7" -name 'prompt-*' -print -quit)" ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-40s\n' "${s}" "  ...and no prompt written"
}
m_missing() { :; }
m_unreadable() { echo x >"$1"; chmod 000 "$1"; }
m_dir() { mkdir -p "$1"; }
m_empty() { : >"$1"; }
m_hello() { printf 'hello world\n' >"$1"; }
m_review() { printf -- '---\nstages:\n  - name: execute\n    entered: 2026-01-01T00:00:00Z\n  - name: review\n    entered: 2026-01-02T00:00:00Z\n---\n' >"$1"; }
m_noentered() { printf -- '---\nstages:\n  - name: execute\n    entered: 2026-01-01T00:00:00Z\n  - name: review\n    entered: 2026-01-02T00:00:00Z\n  - name: execute\n    left: null\n---\n' >"$1"; }
q2 "#102 Q2: manifest missing: refused" 'factory-new: REFUSED. cannot read the manifest' m_missing
if [[ "$(id -u)" -ne 0 ]]; then q2 "#102 Q2: manifest unreadable: refused" 'factory-new: REFUSED. cannot read the manifest' m_unreadable; fi
q2 "#102 Q2: manifest is a folder: refused" 'factory-new: REFUSED. cannot read the manifest' m_dir
q2 "#102 Q2: manifest empty: refused" 'is empty' m_empty
q2 "#102 Q2: manifest not in an execute entry (no frontmatter): refused" 'is not in the execute stage' m_hello
q2 "#102 Q2: manifest in a review entry: refused" 'is not in the execute stage' m_review
# #102 Q3 (context E7): the current execute entry has no entered; the earlier
# execute entry's is not carried over.
q2 "#102 Q3: current entry has no entered: refused, no carry-over" 'has no entered time' m_noentered
# #102 review attempt 1 I3 (K1): the current execute entry's entered is not a
# time (null, ~, a quoted value): such a prompt's Stage entered could never
# equal what --attempt reads, so factory-new refuses with exit 2, nothing written.
m_entered() { printf -- '---\nstages:\n  - name: execute\n    entered: %s\n    left: null\n---\n' "$2" >"$1"; }
m_e_null() { m_entered "$1" null; }
m_e_tilde() { m_entered "$1" '~'; }
m_e_dquoted() { m_entered "$1" '"2026-01-01T00:00:00Z"'; }
m_e_squoted() { m_entered "$1" "'2026-01-01T00:00:00Z'"; }
q2 "#102 I3: entered is null: refused" 'is not a time' m_e_null
q2 "#102 I3: entered is ~: refused" 'is not a time' m_e_tilde
q2 "#102 I3: entered is double-quoted: refused" 'is not a time' m_e_dquoted
q2 "#102 I3: entered is single-quoted: refused" 'is not a time' m_e_squoted
chmod -R u+rwX "${T}" 2>/dev/null || true

echo "factory-new-prompts: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
