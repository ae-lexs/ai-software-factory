#!/usr/bin/env bash
# Local configuration: where this machine keeps work items and clones. Nothing
# here is committed. The factory repo names no operator path; every location
# comes from the local config file:
#   ${FACTORY_CONFIG:-${XDG_CONFIG_HOME:-$HOME/.config}/ai-software-factory/config}
# a shell file that sets (example: docs/ADOPTING.md §6):
#   FACTORY_REPOS=( "owner/repo|<work root>|<clone>" ... )  one entry per repo;
#       a work item's manifest is <work root>/<issue number>/manifest.md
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
#   FACTORY_DELETE_ROOTS=<dir>:<dir>    the deletion guard: extra allowed folders; each an
#       absolute path, never ~, $HOME or another variable, .., /, home or a parent of home
#       (read them through `delete-roots`, which checks them; factory#130)
#
# Usage:
#   scripts/factory-config.sh locate OWNER/REPO#N   -> manifest, work_dir, clone (KEY=VALUE lines,
#                                                      shell-quoted: eval "$(... locate ...)")
#   scripts/factory-config.sh roots                 -> every work root, one per line
#   scripts/factory-config.sh clones                -> every clone, one per line
#   scripts/factory-config.sh delete-roots          -> every FACTORY_DELETE_ROOTS entry, checked, one
#                                                      per line (exit 3 naming a refused entry)
#   scripts/factory-config.sh env                   -> PUBLIC_ARTIFACT_DENY_FILE, FACTORY_PROMPTS,
#                                                      FACTORY_REPORTS, FACTORY_NOTES_REPO,
#                                                      FACTORY_TRACKER_BUDGET, FACTORY_SCRATCH_ROOT,
#                                                      FACTORY_PROJECTS_ROOT, FACTORY_DELETE_ROOTS
# Exit 0: ok. Exit 1: the repo is not configured. Exit 2: usage or no config.
# Exit 3: the config is present but a value in it is refused (delete-roots).
set -euo pipefail

cfg="${FACTORY_CONFIG:-${XDG_CONFIG_HOME:-${HOME}/.config}/ai-software-factory/config}"
[[ -r "${cfg}" ]] || { echo "factory-config: no local config at ${cfg} (see docs/ADOPTING.md §6)" >&2; exit 2; }
FACTORY_REPOS=(); PUBLIC_ARTIFACT_DENY_FILE="${PUBLIC_ARTIFACT_DENY_FILE:-}"; FACTORY_PROMPTS="${FACTORY_PROMPTS:-}"
FACTORY_REPORTS="${FACTORY_REPORTS:-}"; FACTORY_NOTES_REPO="${FACTORY_NOTES_REPO:-}"; FACTORY_TRACKER_BUDGET="${FACTORY_TRACKER_BUDGET:-}"
FACTORY_SCRATCH_ROOT="${FACTORY_SCRATCH_ROOT:-}"; FACTORY_PROJECTS_ROOT="${FACTORY_PROJECTS_ROOT:-}"; FACTORY_DELETE_ROOTS="${FACTORY_DELETE_ROOTS:-}"
# shellcheck source=/dev/null
source "${cfg}"

# A path with // collapsed, /./ dropped and no trailing / ("/" stays "/").
norm() {
  local p="$1" s=/ d=// dd=/./   # variables: bash 3.2 keeps the \ of a \/ replacement
  while [[ "${p}" == *//* ]]; do p="${p//"${d}"/${s}}"; done
  while [[ "${p}" == */./* ]]; do p="${p//"${dd}"/${s}}"; done
  [[ "${p}" == */. ]] && p="${p%/.}"
  p="${p%/}"; printf '%s\n' "${p:-/}"
}
# 0 when $1 is / or is $2 or a parent of it (both normalized).
covers() { [[ "$1" == / || "$1" == "$2" || "$2" == "$1/"* ]]; }

case "${1:-}" in
  delete-roots)
    # factory#130 (factory#114 review I2): a delete root makes everything under it
    # deletable. On bash 3.2, printf %q leaves a leading ~ (and one after :)
    # unescaped, so a caller that evals `env` turns "/tmp/x:~" into home. Every
    # entry is checked here, and nothing is printed unless all of them pass.
    h="${HOME:-}"
    [[ "${h}" == /* ]] || { echo "factory-config: HOME ('${h}') isn't an absolute path, so FACTORY_DELETE_ROOTS can't be checked against it; refused (${cfg})" >&2; exit 3; }
    hn="$(norm "${h}")"; hp="$(cd "${h}" 2>/dev/null && pwd -P)" || hp=""
    # With no home folder there is nothing to compare by inode, so no entry can be shown safe.
    [[ -n "${hp}" || -z "${FACTORY_DELETE_ROOTS//:/}" ]] || { echo "factory-config: HOME (${h}) isn't a folder, so the FACTORY_DELETE_ROOTS entries can't be checked against it; refused (${cfg})" >&2; exit 3; }
    out=(); rest="${FACTORY_DELETE_ROOTS}:"
    while [[ -n "${rest}" ]]; do
      r="${rest%%:*}"; rest="${rest#*:}"
      [[ -n "${r}" ]] || continue
      bad=""
      case "${r}" in
        *[[:cntrl:]]*) bad="holds a control character" ;;
        *'~'*) bad="holds ~, which a caller that evals the config may expand to home" ;;
        *'$'*) bad="holds \$, an unexpanded variable" ;;
        /.*) bad="is under a top-level dot folder: macOS's /.nofollow, /.resolve and /.vol reach home by another path (PR #131 review attempt 2)" ;;
        /*) ;;
        *) bad="isn't an absolute path" ;;
      esac
      [[ -z "${bad}" ]] && case "${r}/" in */../*) bad="has a .. component" ;; esac
      if [[ -z "${bad}" ]]; then
        n="$(norm "${r}")"
        if covers "${n}" "${hn}" || covers "${n}" "${hp}"; then bad="is /, home (${h}) or a parent of home"
        elif [[ -e "${r}" ]]; then
          # By inode, not by string (PR #131 review attempt 1): on macOS a path in
          # other letter case, or through the /System/Volumes/Data firmlink, names
          # home or a parent without matching it. Every folder on home's chain of
          # parents is compared with -ef (links, case and firmlinks alike); on
          # macOS the firmlinks lead from / into /System/Volumes/Data, so home's
          # chain there is walked too. Known limit: a parent of a Linux bind mount.
          for a in "${hp}" "/System/Volumes/Data${hp}"; do
            [[ "${a}" -ef "${hp}" ]] || continue
            while :; do
              [[ "${r}" -ef "${a}" ]] && { bad="is the same folder as ${a}: /, home (${h}) or a parent of home"; break 2; }
              [[ "${a}" == / ]] && break
              a="${a%/*}"; a="${a:-/}"
            done
          done
        fi
      fi
      [[ -z "${bad}" ]] || { echo "factory-config: the FACTORY_DELETE_ROOTS entry '${r}' ${bad}; refused. Write each entry as a literal absolute path (${cfg})" >&2; exit 3; }
      out+=("${r}")
    done
    [[ ${#out[@]} -eq 0 ]] || printf '%s\n' "${out[@]}" ;;
  locate)
    [[ "${2:-}" =~ ^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#([0-9]+)$ ]] || { echo "usage: factory-config.sh locate OWNER/REPO#N" >&2; exit 2; }
    repo="${BASH_REMATCH[1]}"; n="${BASH_REMATCH[2]}"
    for e in "${FACTORY_REPOS[@]}"; do
      IFS='|' read -r r root clone <<<"${e}"
      if [[ "$(tr '[:upper:]' '[:lower:]' <<<"${r}")" == "$(tr '[:upper:]' '[:lower:]' <<<"${repo}")" ]]; then
        printf 'repo=%q\nnumber=%q\nwork_dir=%q\nmanifest=%q\nclone=%q\n' "${r}" "${n}" "${root}/${n}" "${root}/${n}/manifest.md" "${clone}"
        exit 0
      fi
    done
    echo "factory-config: ${repo} is not in FACTORY_REPOS (${cfg})" >&2; exit 1 ;;
  roots) for e in "${FACTORY_REPOS[@]}"; do IFS='|' read -r _ root _ <<<"${e}"; echo "${root}"; done ;;
  clones) for e in "${FACTORY_REPOS[@]}"; do IFS='|' read -r _ _ clone <<<"${e}"; echo "${clone}"; done ;;
  env)   printf 'PUBLIC_ARTIFACT_DENY_FILE=%q\nFACTORY_PROMPTS=%q\nFACTORY_REPORTS=%q\nFACTORY_NOTES_REPO=%q\nFACTORY_TRACKER_BUDGET=%q\nFACTORY_SCRATCH_ROOT=%q\nFACTORY_PROJECTS_ROOT=%q\nFACTORY_DELETE_ROOTS=%q\n' \
           "${PUBLIC_ARTIFACT_DENY_FILE}" "${FACTORY_PROMPTS}" "${FACTORY_REPORTS}" "${FACTORY_NOTES_REPO}" "${FACTORY_TRACKER_BUDGET}" \
           "${FACTORY_SCRATCH_ROOT}" "${FACTORY_PROJECTS_ROOT}" "${FACTORY_DELETE_ROOTS}" ;;
  *) echo "usage: factory-config.sh locate OWNER/REPO#N | roots | clones | delete-roots | env" >&2; exit 2 ;;
esac
