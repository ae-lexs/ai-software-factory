#!/usr/bin/env bash
# The notes repo's artifact hook (standards/artifacts.md): hooks/notes-pre-commit
# validates the staged artifacts before every commit of the notes repo that
# holds the work roots. It is a local, uncommitted link, like `make
# install-skill`; the notes repo is FACTORY_NOTES_REPO in the local config.
#
# Usage:
#   scripts/notes-hook.sh install   link hooks/notes-pre-commit as the notes repo's pre-commit
#   scripts/notes-hook.sh status    print check.notes_hook=ok | WARN <why> (always exit 0)
# install refuses (exit 1) when another pre-commit hook is there, or when the
# local config is refused (factory-config.sh exits other than 0 or 2); exit 2
# when the notes repo is not configured or is not a git repo.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
SRC="$(cd "${HERE}/../hooks" && pwd -P)/notes-pre-commit"
FACTORY_NOTES_REPO=""
# No local config (exit 2): the notes repo is not configured. Any other exit, a
# refused config (3) above all, is named, never read as "not set" (factory#134 Q4).
cfg_rc=0; cfg="$("${HERE}/factory-config.sh" env 2>/dev/null)" || cfg_rc=$?
cfg_refused=""
if [[ ${cfg_rc} -eq 0 ]]; then eval "${cfg}"
elif [[ ${cfg_rc} -ne 2 ]]; then
  cfg_refused="REFUSED. The local config can't be read (factory-config.sh exit ${cfg_rc}): $({ "${HERE}/factory-config.sh" env 2>&1 >/dev/null || true; } | head -1)"
fi

HOOK=""
find_hook() { # sets HOOK to the notes repo's pre-commit path; prints why not, if it can't
  [[ -n "${FACTORY_NOTES_REPO}" ]] || { echo "FACTORY_NOTES_REPO is not set in the local config (docs/ADOPTING.md §9)"; return 1; }
  local d
  d="$(git -C "${FACTORY_NOTES_REPO}" rev-parse --path-format=absolute --git-path hooks 2>/dev/null)" \
    || { echo "${FACTORY_NOTES_REPO} is not a git repo"; return 1; }
  HOOK="${d}/pre-commit"
}
ours() { [[ -L "${HOOK}" && "$(readlink "${HOOK}")" == */hooks/notes-pre-commit && -x "${HOOK}" ]]; }

case "${1:-}" in
  status)
    [[ -z "${cfg_refused}" ]] || { echo "check.notes_hook=WARN the local config is refused: ${cfg_refused}"; exit 0; }
    if ! why="$(find_hook)"; then echo "check.notes_hook=WARN ${why}"; exit 0; fi
    find_hook
    if ours; then echo "check.notes_hook=ok"; else echo "check.notes_hook=WARN the notes repo's pre-commit is not the artifact hook (make install-notes-hook)"; fi ;;
  install)
    [[ -z "${cfg_refused}" ]] || { echo "notes-hook: ${cfg_refused}" >&2; exit 1; }
    if ! why="$(find_hook)"; then echo "notes-hook: ${why}" >&2; exit 2; fi
    find_hook
    if [[ -e "${HOOK}" || -L "${HOOK}" ]] && ! ours; then
      echo "notes-hook: ${HOOK} is another pre-commit hook; not replacing it (chain ${SRC} from it by hand)" >&2; exit 1
    fi
    mkdir -p "$(dirname "${HOOK}")"
    ln -sfn "${SRC}" "${HOOK}"
    echo "installed: ${HOOK} -> ${SRC}" ;;
  *) sed -n '/^# Usage:/,/^set -euo/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2 ;;
esac
