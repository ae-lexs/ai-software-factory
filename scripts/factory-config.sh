#!/usr/bin/env bash
# Local configuration: where this machine keeps work items and clones. Nothing
# here is committed. The factory repo names no operator path; every location
# comes from the local config file:
#   ${FACTORY_CONFIG:-${XDG_CONFIG_HOME:-$HOME/.config}/ai-software-factory/config}
# read as data, never run (factory#114; grammar below and in docs/ADOPTING.md §9), setting:
#   FACTORY_REPOS=( "owner/repo|<work root>|<clone>" ... )  one entry per repo;
#       a work item's manifest is <work root>/<issue number>/manifest.md
#       FACTORY_REPOS=() is "no repos"; a config without the line refuses
#       locate, roots and clones (exit 3, factory#114 D5), env still works
#   FACTORY_HOME=<dir>                  optional: the factory clone (printed by env)
#   PUBLIC_ARTIFACT_DENY_FILE=<file>    private-name patterns (required by the
#       public-artifact check)
#   FACTORY_PROMPTS=<dir>               optional: where compiled prompts are stored
#   FACTORY_REPORTS=<dir>               optional: where phase reports are stored
#   FACTORY_NOTES_REPO=<dir>            optional: the notes repo that holds the work
#       roots; make install-notes-hook links the artifact hook into it
#   FACTORY_TRACKER_BUDGET=<points>     optional: GraphQL points a session may spend per
#       hour through scripts/tracker-gh.sh (default 1000)
#   FACTORY_SCRATCH_ROOT=<dir>          the deletion guard (hooks/claude-delete-guard): the
#       folder holding agents' scratch dirs, <root>/<project>/<session id>/
#   FACTORY_PROJECTS_ROOT=<dir>         the deletion guard: the folder holding the operator's
#       projects (never home itself, nor an ancestor of it)
#   FACTORY_DELETE_ROOTS=<dir>:<dir>    the deletion guard: extra allowed folders
# A key the config leaves out keeps the caller's environment value (factory#114 D6).
#
# Usage:
#   scripts/factory-config.sh locate OWNER/REPO#N   -> manifest, work_dir, clone (KEY=VALUE lines,
#                                                      shell-quoted: eval "$(... locate ...)")
#   scripts/factory-config.sh roots                 -> every work root, one per line
#   scripts/factory-config.sh clones                -> every clone, one per line
#   scripts/factory-config.sh env                   -> PUBLIC_ARTIFACT_DENY_FILE, FACTORY_PROMPTS,
#                                                      FACTORY_REPORTS, FACTORY_NOTES_REPO,
#                                                      FACTORY_TRACKER_BUDGET, FACTORY_SCRATCH_ROOT,
#                                                      FACTORY_PROJECTS_ROOT, FACTORY_DELETE_ROOTS,
#                                                      FACTORY_HOME
# Exit 0: ok. Exit 1: the repo is not in FACTORY_REPOS. Exit 2: usage, or no
# config or an unreadable one. Exit 3: the config is there but refused, with
# "<file>:<line>: why" (factory#114 D4), or is not a regular file, such as a
# directory (review F3); callers refuse on 3 and may tolerate 2.
set -euo pipefail

cfg="${FACTORY_CONFIG:-${XDG_CONFIG_HOME:-${HOME}/.config}/ai-software-factory/config}"
[[ -e "${cfg}" || -L "${cfg}" ]] || { echo "factory-config: no local config at ${cfg} (see docs/ADOPTING.md §9)" >&2; exit 2; }
# factory#114 review F3: a directory, a dangling link or any other non-regular
# file is refused (exit 3), never read: a directory passes -r and the read loop
# then crashed with exit 1, which callers take for "repo not configured".
[[ -f "${cfg}" ]] || { echo "factory-config: REFUSED ${cfg}: not a regular file (the config is read as data; docs/ADOPTING.md §9)" >&2; exit 3; }
[[ -r "${cfg}" ]] || { echo "factory-config: the local config at ${cfg} can't be read (see docs/ADOPTING.md §9)" >&2; exit 2; }
FACTORY_REPOS=(); PUBLIC_ARTIFACT_DENY_FILE="${PUBLIC_ARTIFACT_DENY_FILE:-}"; FACTORY_PROMPTS="${FACTORY_PROMPTS:-}"
FACTORY_REPORTS="${FACTORY_REPORTS:-}"; FACTORY_NOTES_REPO="${FACTORY_NOTES_REPO:-}"; FACTORY_TRACKER_BUDGET="${FACTORY_TRACKER_BUDGET:-}"
FACTORY_SCRATCH_ROOT="${FACTORY_SCRATCH_ROOT:-}"; FACTORY_PROJECTS_ROOT="${FACTORY_PROJECTS_ROOT:-}"; FACTORY_DELETE_ROOTS="${FACTORY_DELETE_ROOTS:-}"
FACTORY_HOME="${FACTORY_HOME:-}"
# The config is read as data, never run (factory#114): no source, eval or
# expansion; every value is taken from the line with bash pattern matching.
# Grammar (factory#114 D1 a), one form per line:
#   - a blank line, or a comment: '#' after optional spaces;
#   - KEY="value", the value holding no '"', '$', backtick, backslash or control
#     character (a tab included, review F1); or KEY=word, a non-empty word (review F2) the word made of [A-Za-z0-9_./:@%+,=-] and
#     backslash-escaped characters (the printf %q form), decoded literally, or
#     KEY= alone (empty);
#     optionally followed by spaces and a '# comment'. KEY is one of KNOWN;
#   - FACTORY_REPOS=( "owner/repo|<absolute path>|<absolute path>" ... ) (no
#     control character in an entry, a tab included), on one
#     line or several, each entry on its own or several per line, with '# comment'
#     after an entry or on its own line; FACTORY_REPOS=() is "no repos".
# Anything else is refused with exit 3, naming the file and the line: a line in
# no form above, a control character other than a tab anywhere, a tab inside a
# value, an entry or a word (a tab is whitespace only outside them), an unknown key (D2 a), a key set twice (D3 a), an entry not of
# three fields, an unclosed array, a file setting no key at all (empty).
KNOWN=" FACTORY_HOME PUBLIC_ARTIFACT_DENY_FILE FACTORY_PROMPTS FACTORY_REPORTS FACTORY_NOTES_REPO FACTORY_TRACKER_BUDGET FACTORY_SCRATCH_ROOT FACTORY_PROJECTS_ROOT FACTORY_DELETE_ROOTS "
refuse() { echo "factory-config: REFUSED ${cfg}:$1: $2 (the config is read as data; docs/ADOPTING.md §9)" >&2; exit 3; }
DQ='"'; BS=$'\x5c'
QVAL="^${DQ}([^${DQ}\$\`${BS}${BS}[:cntrl:]]*)${DQ}"
WORD="^(([A-Za-z0-9_./:@%+,=-]|${BS}${BS}.)*)"
REST='^[[:space:]]*(#.*)?$'
ENTRY="^${DQ}([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)[|](/[^|${DQ}\$\`${BS}${BS}[:cntrl:]]*)[|](/[^|${DQ}\$\`${BS}${BS}[:cntrl:]]*)${DQ}"
seen=" "; repos_set=0; in_array=0; n=0; nkeys=0; line=""
# array_rest TEXT: entries, ')' and a comment; sets in_array=0 at ')'.
array_rest() {
  local s="$1"
  while :; do
    s="${s#"${s%%[![:space:]]*}"}"
    [[ -z "${s}" || "${s}" == "#"* ]] && return 0
    if [[ "${s}" == ")"* ]]; then
      in_array=0; s="${s#)}"
      [[ "${s}" =~ ${REST} ]] || refuse "${n}" "text after the closing ) of FACTORY_REPOS"
      return 0
    fi
    if [[ "${s}" =~ ${ENTRY} ]]; then
      FACTORY_REPOS+=("${BASH_REMATCH[1]}|${BASH_REMATCH[2]}|${BASH_REMATCH[3]}")
      s="${s:${#BASH_REMATCH[0]}}"
      [[ -z "${s}" || "${s}" =~ ^[[:space:]] || "${s}" == ")"* ]] || refuse "${n}" "an entry must be followed by a space, ) or the line's end"
      continue
    fi
    refuse "${n}" "a FACTORY_REPOS entry must be \"owner/repo|<absolute path>|<absolute path>\", with no \", \$, backtick, backslash or control character (a tab included)"
  done
}
while IFS= read -r line || [[ -n "${line}" ]]; do
  n=$((n+1))
  [[ "${line//$'\t'/ }" =~ [[:cntrl:]] ]] && refuse "${n}" "a control character"
  if [[ ${in_array} -eq 1 ]]; then array_rest "${line}"; continue; fi
  [[ "${line}" =~ ^[[:space:]]*(#.*)?$ ]] && continue
  [[ "${line}" =~ ^([A-Za-z_][A-Za-z0-9_]*)=(.*)$ ]] || refuse "${n}" "not a comment or a KEY=VALUE line"
  key="${BASH_REMATCH[1]}"; val="${BASH_REMATCH[2]}"
  case "${seen}" in *" ${key}:"*)
    prev="${seen#*" ${key}:"}"; refuse "${n}" "${key} is set twice (first at line ${prev%% *})" ;;
  esac
  seen="${seen}${key}:${n} "; nkeys=$((nkeys+1))
  if [[ "${key}" == FACTORY_REPOS ]]; then
    [[ "${val}" == "("* ]] || refuse "${n}" "FACTORY_REPOS must be an array: FACTORY_REPOS=( ... )"
    repos_set=1; in_array=1; FACTORY_REPOS=()
    array_rest "${val#(}"; continue
  fi
  [[ "${KNOWN}" == *" ${key} "* ]] || refuse "${n}" "unknown key ${key}"
  if [[ "${val}" =~ ${QVAL} ]]; then
    v="${BASH_REMATCH[1]}"
  # Review F2: WORD also matches the empty string; an empty match counts only
  # for KEY= alone or KEY= followed by whitespace, so any other value that is
  # not a word reaches the bad-value message below.
  elif [[ "${val}" =~ ${WORD} ]] && [[ -n "${BASH_REMATCH[0]}" || -z "${val}" || "${val:0:1}" == [[:space:]] ]]; then
    v="${BASH_REMATCH[1]}"; dec=""
    while [[ -n "${v}" ]]; do
      if [[ "${v}" == "${BS}"* ]]; then dec="${dec}${v:1:1}"; v="${v:2}"; else dec="${dec}${v:0:1}"; v="${v:1}"; fi
    done
    v="${dec}"
  else
    if [[ "${val}" == "${DQ}"* && "${val#?}" =~ ^[^${DQ}]*[[:cntrl:]] ]]; then
      refuse "${n}" "a control character in the value of ${key} (a tab included; review F1)"
    fi
    refuse "${n}" "the value of ${key} is neither \"text\" (no \", \$, backtick or backslash) nor a plain word"
  fi
  rest="${val:${#BASH_REMATCH[0]}}"
  [[ -z "${rest}" ]] || [[ "${rest}" =~ ^[[:space:]]+(#.*)?$ ]] \
    || refuse "${n}" "text after the value of ${key} (a comment needs a space before #)"
  printf -v "${key}" '%s' "${v}"
done <"${cfg}"
[[ ${in_array} -eq 0 ]] || refuse "${n}" "FACTORY_REPOS=( is never closed with )"
[[ ${nkeys} -gt 0 ]] || refuse "${n}" "no key is set (an empty config)"

need_repos() { # D5 a: "not set" and "set to empty" stay different states
  [[ ${repos_set} -eq 1 ]] || { echo "factory-config: REFUSED ${cfg}: no FACTORY_REPOS line (FACTORY_REPOS=() means no repos)" >&2; exit 3; }
}
case "${1:-}" in
  locate)
    need_repos
    [[ "${2:-}" =~ ^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#([0-9]+)$ ]] || { echo "usage: factory-config.sh locate OWNER/REPO#N" >&2; exit 2; }
    repo="${BASH_REMATCH[1]}"; n="${BASH_REMATCH[2]}"
    for e in ${FACTORY_REPOS[@]+"${FACTORY_REPOS[@]}"}; do   # bash 3.2: an empty array is unset under -u
      IFS='|' read -r r root clone <<<"${e}"
      if [[ "$(tr '[:upper:]' '[:lower:]' <<<"${r}")" == "$(tr '[:upper:]' '[:lower:]' <<<"${repo}")" ]]; then
        printf 'repo=%q\nnumber=%q\nwork_dir=%q\nmanifest=%q\nclone=%q\n' "${r}" "${n}" "${root}/${n}" "${root}/${n}/manifest.md" "${clone}"
        exit 0
      fi
    done
    echo "factory-config: ${repo} is not in FACTORY_REPOS (${cfg})" >&2; exit 1 ;;
  roots) need_repos; for e in ${FACTORY_REPOS[@]+"${FACTORY_REPOS[@]}"}; do IFS='|' read -r _ root _ <<<"${e}"; echo "${root}"; done ;;
  clones) need_repos; for e in ${FACTORY_REPOS[@]+"${FACTORY_REPOS[@]}"}; do IFS='|' read -r _ _ clone <<<"${e}"; echo "${clone}"; done ;;
  env)   printf 'PUBLIC_ARTIFACT_DENY_FILE=%q\nFACTORY_PROMPTS=%q\nFACTORY_REPORTS=%q\nFACTORY_NOTES_REPO=%q\nFACTORY_TRACKER_BUDGET=%q\nFACTORY_SCRATCH_ROOT=%q\nFACTORY_PROJECTS_ROOT=%q\nFACTORY_DELETE_ROOTS=%q\nFACTORY_HOME=%q\n' \
           "${PUBLIC_ARTIFACT_DENY_FILE}" "${FACTORY_PROMPTS}" "${FACTORY_REPORTS}" "${FACTORY_NOTES_REPO}" "${FACTORY_TRACKER_BUDGET}" \
           "${FACTORY_SCRATCH_ROOT}" "${FACTORY_PROJECTS_ROOT}" "${FACTORY_DELETE_ROOTS}" "${FACTORY_HOME}" ;;
  *) echo "usage: factory-config.sh locate OWNER/REPO#N | roots | clones | env" >&2; exit 2 ;;
esac
