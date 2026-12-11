# The shell reader on main before factory#102: scripts/session-check.sh at 9fe2c87, without its first (#!) line so ShellCheck's baseline doesn't list a frozen copy. FuzzPrevPrompt and FuzzAttempt run it as the reference (bash session-check.bash ...). Never edit: it is main's behaviour, not code to maintain.
# Fresh-session precondition: a run must not happen in the session that ran
# the previous one. Compares the current session id with the `Ran in session`
# field of the previous run's stored prompt (templates/compiled-prompt.md).
# Came from a correction: phase 9 of the pilot ran in phase 8's session.
#
# Usage: scripts/session-check.sh PREVIOUS_PROMPT [CURRENT_SESSION_ID]
#        scripts/session-check.sh --attempt MANIFEST [CURRENT_SESSION_ID]
#   PREVIOUS_PROMPT     the stored prompt of the previous run, or `none` for
#                       the first run of a chain
#   --attempt MANIFEST  at the start of an execute attempt (#41 D2), right
#                       after its prompt is written: the attempt's prompt is the
#                       newest prompt-execute-<n>.md in the manifest's folder
#                       (highest n, read as a number; #41 review F1 a, Alexis,
#                       2026-12-05). It must record this session (a prompt that
#                       ran in another session is not run again), and the check
#                       above must pass against the prompt before it (the next
#                       lower number), if there is one. The count of execute
#                       entries is not used: prompts and entries can differ
#                       (history, a re-issued prompt). Its `Stage entered`
#                       must be the `entered` of the manifest's last execute
#                       entry, so a retry without a new prompt is refused
#                       (review attempt 2 N2). The prompts are listed by
#                       scripts/lib/prompts.sh, as factory-new lists them: a
#                       name with no number, a non-regular file, a duplicate
#                       number or no prompt refuses with a message (N1)
#   CURRENT_SESSION_ID  defaults to $FACTORY_SESSION_ID, then
#                       $CLAUDE_CODE_SESSION_ID
#
# The field (#41 D1 a): on the first line holding the label `**Ran in
# session:**`, the first backticked value after the label is the id; prose
# before it (`a subagent of `<id>``) or after it is allowed. The template's
# placeholder `<session id>`, or no backticked value, records no session.
#
# Exit 0: different session (or no previous run). Exit 1: same session, the
# previous prompt records no session, so freshness can't be proven (fails
# closed), or (--attempt) the attempt's own prompt is missing, ran in another
# session, or is not tied to the current execute entry, or the prompts can't
# be listed. Exit 2: usage, an unreadable file, or no current session id.
#
# The other place a session id is recorded is the manifest's `owner`, held only
# while a stage is claimed (scripts/claim.sh); the stored prompt keeps it.
set -euo pipefail
# shellcheck source=scripts/lib/prompts.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/prompts.sh" || exit 2

usage() { echo "usage: session-check.sh PREVIOUS_PROMPT|none [CURRENT_SESSION_ID] | --attempt MANIFEST [CURRENT_SESSION_ID]" >&2; exit 2; }
[[ $# -ge 1 ]] || usage
mode=prompt
if [[ "$1" == --attempt ]]; then mode=attempt; shift; fi
[[ $# -ge 1 && $# -le 2 ]] || usage
target="$1"
cur="${2:-${FACTORY_SESSION_ID:-${CLAUDE_CODE_SESSION_ID:-}}}"
[[ -n "${cur}" ]] || { echo "session-check: no current session id (pass it, or set FACTORY_SESSION_ID)" >&2; exit 2; }

# A field of a prompt file: on the first line holding **LABEL:**, the first
# backticked value after the label ('' when none, or the template placeholder).
field_of() { # file label placeholder
  local line after v
  line="$(grep -m1 -F "**$2:**" "$1" || true)"
  [[ -n "${line}" ]] || return 0
  after="${line#*"**$2:**"}"
  v="$(sed -nE 's/^[^`]*`([^`]+)`.*$/\1/p' <<<"${after}")"
  [[ "${v}" == "$3" ]] && v=""
  printf '%s' "${v}"
}
# The recorded id of a prompt file ('' when it records none).
recorded_of() { field_of "$1" 'Ran in session' '<session id>'; }

# The check against a previous prompt: returns 0 fresh, 1 not provably fresh.
check_prev() { # prompt
  local prev="$1" recorded
  [[ -r "${prev}" && -f "${prev}" ]] || { echo "session-check: cannot read ${prev}" >&2; exit 2; }
  recorded="$(recorded_of "${prev}")"
  if [[ -z "${recorded}" ]]; then
    echo "session-check: FAILED. ${prev} records no session (no 'Ran in session' id), so a fresh session can't be proven." >&2
    return 1
  fi
  if [[ "${recorded}" == "${cur}" ]]; then
    echo "session-check: FAILED. This is session ${cur}, which ran the previous run (${prev}). Start a fresh session." >&2
    return 1
  fi
  echo "session-check: fresh (previous ${recorded}, current ${cur})"
  return 0
}

if [[ "${mode}" == prompt ]]; then
  if [[ "${target}" == "none" ]]; then
    echo "session-check: first run of the chain; current session ${cur}"
    exit 0
  fi
  rc=0; check_prev "${target}" || rc=$?
  exit "${rc}"
fi

# --attempt MANIFEST
[[ -r "${target}" && -f "${target}" ]] || { echo "session-check: cannot read ${target}" >&2; exit 2; }
dir="$(dirname "${target}")"
n="$(awk 'NR==1 && $0!="---" {exit} NR>1 && $0=="---" {exit} $0=="  - name: execute" {c++} END {print c+0}' "${target}")"
[[ "${n}" =~ ^[0-9]+$ && "${n}" -ge 1 ]] || { echo "session-check: ${target} has no execute entry; an attempt starts in execute" >&2; exit 2; }
# The prompts, "<number> <file>" sorted by number, from the listing factory-new
# uses too (scripts/lib/prompts.sh). A name it doesn't expect refuses with its
# own message, never a silent exit (review attempt 2 N1, K1).
list="$(prompt_list "${dir}" execute)" || { echo "session-check: FAILED. The prompts in ${dir} can't be read as prompt-execute-<n>.md (above); fix the folder, then run this check." >&2; exit 1; }
# The current execute entry: the `entered` of the manifest's last execute entry.
entered="$(awk 'NR==1 && $0!="---" {exit} NR>1 && $0=="---" {exit}
  $0=="  - name: execute" {x=1; next} /^  - name: / {x=0}
  x && /^    entered: / {v=$2; x=0} END {print v}' "${target}")"
[[ -n "${entered}" ]] || { echo "session-check: FAILED. ${target}'s last execute entry has no entered time; can't tie a prompt to it." >&2; exit 1; }
if [[ -z "${list}" ]]; then
  echo "session-check: FAILED. No compiled prompt in ${dir}; write prompt-execute-1.md with scripts/factory-new.sh compiled-prompt, fill its Ran in session, then run this check." >&2
  exit 1
fi
own="$(tail -n1 <<<"${list}")"; num="${own%% *}"; own="${own#* }"
prev=""; if [[ "$(grep -c . <<<"${list}")" -gt 1 ]]; then prev="$(tail -n2 <<<"${list}" | head -n1)"; prev="${prev#* }"; fi
[[ -r "${own}" ]] || { echo "session-check: cannot read ${own}" >&2; exit 2; }
mine="$(recorded_of "${own}")"
if [[ -z "${mine}" ]]; then
  echo "session-check: FAILED. ${own} (the newest prompt) records no session; fill its Ran in session field with this session (${cur}), then run this check." >&2
  exit 1
fi
if [[ "${mine}" != "${cur}" ]]; then
  echo "session-check: FAILED. ${own} (the newest prompt) already ran in session ${mine}; this attempt (session ${cur}) needs a new compiled prompt (prompt-execute-$((num+1)).md, scripts/factory-new.sh compiled-prompt)." >&2
  exit 1
fi
# Tied to this attempt (review attempt 2 N2, Alexis 2026-12-05): the newest
# prompt's Stage entered is the current execute entry's, so a retry with no
# new prompt, in any session, is refused.
tied="$(field_of "${own}" 'Stage entered' '<stage entered>')"
if [[ "${tied}" != "${entered}" ]]; then
  echo "session-check: FAILED. ${own} (the newest prompt) has Stage entered '${tied:-none}', but the current execute entry was entered ${entered}; this attempt needs a new compiled prompt (prompt-execute-$((num+1)).md, scripts/factory-new.sh compiled-prompt, written after the execute entry opens)." >&2
  exit 1
fi
if [[ -n "${prev}" ]]; then
  rc=0; check_prev "${prev}" || rc=$?
  exit "${rc}"
fi
echo "session-check: first prompt of execute, ${own##*/} in session ${cur}"
