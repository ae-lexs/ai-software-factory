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
#
# Usage:
#   scripts/factory-config.sh locate OWNER/REPO#N   -> manifest, work_dir, clone (KEY=VALUE lines,
#                                                      shell-quoted: eval "$(... locate ...)")
#   scripts/factory-config.sh roots                 -> every work root, one per line
#   scripts/factory-config.sh env                   -> PUBLIC_ARTIFACT_DENY_FILE, FACTORY_PROMPTS,
#                                                      FACTORY_REPORTS, FACTORY_NOTES_REPO,
#                                                      FACTORY_TRACKER_BUDGET
# Exit 0: ok. Exit 1: the repo is not configured. Exit 2: usage or no config.
set -euo pipefail

cfg="${FACTORY_CONFIG:-${XDG_CONFIG_HOME:-${HOME}/.config}/ai-software-factory/config}"
[[ -r "${cfg}" ]] || { echo "factory-config: no local config at ${cfg} (see docs/ADOPTING.md §6)" >&2; exit 2; }
FACTORY_REPOS=(); PUBLIC_ARTIFACT_DENY_FILE="${PUBLIC_ARTIFACT_DENY_FILE:-}"; FACTORY_PROMPTS="${FACTORY_PROMPTS:-}"
FACTORY_REPORTS="${FACTORY_REPORTS:-}"; FACTORY_NOTES_REPO="${FACTORY_NOTES_REPO:-}"; FACTORY_TRACKER_BUDGET="${FACTORY_TRACKER_BUDGET:-}"
# shellcheck source=/dev/null
source "${cfg}"

case "${1:-}" in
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
  env)   printf 'PUBLIC_ARTIFACT_DENY_FILE=%q\nFACTORY_PROMPTS=%q\nFACTORY_REPORTS=%q\nFACTORY_NOTES_REPO=%q\nFACTORY_TRACKER_BUDGET=%q\n' \
           "${PUBLIC_ARTIFACT_DENY_FILE}" "${FACTORY_PROMPTS}" "${FACTORY_REPORTS}" "${FACTORY_NOTES_REPO}" "${FACTORY_TRACKER_BUDGET}" ;;
  *) echo "usage: factory-config.sh locate OWNER/REPO#N | roots | env" >&2; exit 2 ;;
esac
