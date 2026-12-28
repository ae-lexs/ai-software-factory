# shellcheck shell=bash
# The compiled prompts of one stage in a work item's folder, for
# scripts/factory-new.sh. `factory session-check` (scripts/session-check.sh
# since #102) lists them with its Go port of this function
# (internal/sessioncheck ListPrompts), with the same messages, so both accept and
# refuse the same names (#41 review attempt 2 N1, Alexis 2026-12-05; K1); the
# shell suites run the same names against both.
#
#   . "${BASH_SOURCE%/*}/lib/prompts.sh" || exit 2
#   prompt_list DIR STAGE
#     stdout: one "<n> <path>" line per prompt-<STAGE>-<n>.md, sorted by n read
#     as a number (10 after 2). No prompt: no output, return 0.
#     Return 1, nothing on stdout and a message on stderr naming the cause,
#     when DIR is not a readable folder, a prompt-<STAGE>-*.md name has no
#     number, such a name is not a regular file (a folder, a dangling link), or
#     two files share a number (1 and 01).
prompt_list() { # dir stage
  local dir="$1" stage="$2" p b lines="" dup
  if [[ ! -d "${dir}" || ! -r "${dir}" || ! -x "${dir}" ]]; then
    echo "prompts: ${dir} is not a readable folder; can't list its prompts" >&2; return 1
  fi
  for p in "${dir}/prompt-${stage}-"*.md; do
    [[ -e "${p}" || -L "${p}" ]] || continue   # the glob matched nothing
    b="${p##*/prompt-"${stage}"-}"; b="${b%.md}"
    if [[ ! "${b}" =~ ^[0-9]{1,9}$ ]]; then
      echo "prompts: ${p##*/} in ${dir} is not a numbered prompt (prompt-${stage}-<n>.md); rename or move it" >&2; return 1
    fi
    if [[ ! -f "${p}" ]]; then
      echo "prompts: ${p##*/} in ${dir} is not a regular file; move it" >&2; return 1
    fi
    lines+="$((10#${b})) ${p}"$'\n'
  done
  [[ -n "${lines}" ]] || return 0
  lines="$(sort -n -k1,1 < <(printf '%s\n' "${lines%$'\n'}"))"
  dup="$(cut -d' ' -f1 < <(printf '%s\n' "${lines}") | uniq -d | head -n 1)"
  if [[ -n "${dup}" ]]; then
    echo "prompts: More than one prompt-${stage} file for number ${dup} in ${dir}; can't tell which is the newest" >&2; return 1
  fi
  printf '%s\n' "${lines}"
}
