#!/usr/bin/env bash
# Undoes scripts/install-agent-profile.sh (factory#146) from its backup. A person
# runs it, from a plain terminal. Nothing is deleted: whatever it replaces is moved
# into BACKUP/replaced-<date>-<time>/.
#
# Usage: scripts/rollback-agent-profile.sh BACKUP [--personal-too] [--dry-run]
#   BACKUP          the folder the install printed
#   --personal-too  also put back ~/.claude and ~/.claude.json as they were. The
#                   install doesn't change them, and your sessions since then are in
#                   them, so leave this out unless they are damaged
#   --dry-run       print what would be done and do nothing
#
# It puts back the claude-agent line of .zshrc (other edits to the file stay) and the
# earlier ~/.claude-agent, or moves the profile away if there was none. It refuses,
# with nothing changed, while any Claude Code process runs, and a folder that isn't
# a complete backup of this home.
# Exit 0: done, or a dry run. 1: refused or failed. 2: usage.
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)" || exit 1
die() { echo "rollback-agent-profile: $*" >&2; exit 1; }
# shellcheck source=scripts/lib/agent-profile.sh
. "${HERE}/lib/agent-profile.sh" || exit 1
usage() { sed -n '/^# Usage:/,/^# Exit/p' "$0" | sed 's/^# \{0,1\}//' >&2; exit 2; }

B=""; dry=0; personal=0
for a in "$@"; do
  case "${a}" in
    --dry-run) dry=1 ;;
    --personal-too) personal=1 ;;
    -*|'') usage ;;
    *) [[ -z "${B}" ]] || usage; B="${a}" ;;
  esac
done
[[ -n "${B}" ]] || usage
command -v jq >/dev/null || die "jq isn't installed"
ap_paths
B="$(cd "${B}" 2>/dev/null && pwd -P)" || die "the backup folder can't be read. Nothing was changed."
jq -e --arg home "${HOME}" --arg rc "${RC}" '.type == "factory-agent-profile-backup" and .version == 1 and .home == $home and .rc == $rc and (.had_profile | type) == "boolean"' \
  "${B}/backup.json" >/dev/null 2>&1 || die "${B} isn't a complete backup of this home (backup.json). Nothing was changed."
had="$(jq -r .had_profile "${B}/backup.json")"
[[ ! -L "${B}/claude" && ! -L "${B}/claude-agent" ]] || die "${B} holds a link where a copy should be. Nothing was changed."
[[ -d "${B}/claude" && -f "${B}/zshrc" ]] || die "${B} lacks claude or zshrc. Nothing was changed."
[[ "${had}" == false || -d "${B}/claude-agent" ]] || die "${B} lacks claude-agent. Nothing was changed."
old="$(ap_alias "${B}/zshrc")" || die "${old}. Nothing was changed."
now="$(ap_alias "${RC}")" || die "${now}. Nothing was changed. The line to have there is: ${old}"

R="${B}/replaced-$(date +%Y-%m-%d-%H%M%S)"
if [[ ${dry} -eq 1 ]]; then
  echo "DRY RUN: nothing is changed."
  running="$(ap_procs)"
  [[ -z "${running}" ]] || printf 'A real run would refuse now:\n%s\n' "${running}"
else
  ap_none_running
  mkdir "${R}" || die "can't make ${R}. Nothing was changed."
fi

failed() { die "$1"$'\n'"Stopped there. What was replaced is in ${R}; the backup in ${B} is whole."; }
# Moves DST away, then puts the backup's copy in its place.
put_back() { # DST SRC|"" NAME
  if [[ -e "$1" || -L "$1" ]]; then
    echo "move $1 to ${R}/$3"
    [[ ${dry} -eq 1 ]] || mv "$1" "${R}/$3" || failed "can't move $1"
  fi
  if [[ -n "$2" ]]; then
    echo "restore $1 from $2"
    [[ ${dry} -eq 1 ]] || cp -RPp "$2" "$1" || failed "can't restore $1"
  fi
}
if [[ "${now}" == "${old}" ]]; then
  echo "${RC}: the claude-agent line is already as it was"
else
  echo "put back in ${RC}: ${old}"
  if [[ ${dry} -eq 0 ]]; then
    cp -p "${RC}" "${R}/zshrc" || failed "can't keep a copy of ${RC}"
    msg="$(ap_set_alias "${RC}" "${old}")" || failed "${msg}"
  fi
fi
src=""; [[ "${had}" == true ]] && src="${B}/claude-agent"
put_back "${PROFILE}" "${src}" claude-agent
if [[ ${personal} -eq 1 ]]; then
  put_back "${PERSONAL}" "${B}/claude" claude
  [[ ! -f "${B}/claude.json" ]] || put_back "${PERSONAL_JSON}" "${B}/claude.json" claude.json
fi
[[ ${dry} -eq 1 ]] || echo "Rolled back. What was replaced is in ${R}. Open a new terminal before you use claude-agent."
