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
# The reader is `factory config` (Go, internal/config; factory#134, ADR-001
# slice 1): the config is read as data, never run. This wrapper finds the binary
# relative to the factory clone, bin/factory as built by `make install`, never
# by PATH (Q2). It resolves its own real path first, so a symlink to it or
# `bash factory-config.sh` from scripts/ still finds the clone (Q3). A missing
# binary exits 127.
s="${BASH_SOURCE[0]}"
while [[ -L "${s}" ]]; do t="$(readlink "${s}")"; [[ "${t}" == /* ]] || t="$(dirname "${s}")/${t}"; s="${t}"; done
clone="$(cd "$(dirname "${s}")/.." && pwd -P)" || { echo "factory-config: can't find the factory clone from ${BASH_SOURCE[0]}" >&2; exit 2; }
exec env FACTORY_CLONE="${clone}" "${clone}/bin/factory" config "$@"
