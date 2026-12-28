#!/usr/bin/env bash
# The agent profile (factory#146): gives `claude-agent` its own Claude Code config
# folder, ~/.claude-agent, so agent sessions get the factory's hooks, allow list and
# sandbox, and nothing from the personal config. A PERSON runs it, from a plain
# terminal. It never changes ~/.claude: a sandbox block there would stop every
# sandboxed reviewer child (run-attempt refuses it).
#
# Usage: scripts/install-agent-profile.sh [--dry-run]
#   --dry-run   print every change and make none; works while sessions are open
#
# In order:
#   1. refuses, naming each one, while any Claude Code process runs;
#   2. copies ~/.claude, ~/.claude.json, .zshrc and an earlier ~/.claude-agent to
#      ~/claude-agent-backup-<date>-<time>/ (mode 700: it holds sign-ins), compares
#      the copy with the source, and prints the path;
#   3. looks for running processes again, then writes ~/.claude-agent/settings.json
#      (profile/settings.json, telemetry off included (#285), the deletion guard, the TMPDIR hook, the sandbox) and
#      links the skills factory-run and factory-new;
#   4. adds CLAUDE_CONFIG_DIR to the claude-agent alias in .zshrc;
#   5. checks the result end to end, and only then prints "Installed": a new login shell
#      (zsh, no terminal, 20 s at most) runs claude-agent with a stand-in for claude, which
#      must get the profile's CLAUDE_CONFIG_DIR, once, with no flag that leaves its
#      settings out (check.claude_agent=ok); then check.delete_guard=ok and
#      check.sandbox=ok on that folder. Otherwise it fails and names what it found.
# An earlier profile's settings.json is replaced whole; its sessions and sign-in stay.
#
# It refuses, with nothing changed: a clone that isn't the config's FACTORY_HOME, or
# whose path holds a space or another special character; ~/.claude, ~/.claude.json,
# the profile or its skills folder being a link; no claude-agent alias, two of them,
# or one that isn't settings followed by claude; CLAUDE_CODE_TMPDIR in the
# environment, .zshrc or the profile; a WebFetch allow rule in the profile; auto mode
# rules in it that aren't soft_deny with "$defaults"; a relative path in the local
# config; a deletion guard that doesn't deny the delete of a planted folder, or that
# denies a harmless command.
# Links inside ~/.claude are copied as links: what they point to isn't in the backup.
# Undo: scripts/rollback-agent-profile.sh BACKUP
# Exit 0: done, or a dry run. 1: refused or failed. 2: usage.
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)" || exit 1
die() { echo "install-agent-profile: $*" >&2; exit 1; }
# shellcheck source=scripts/lib/tmp.sh
. "${HERE}/lib/tmp.sh" || exit 1
# shellcheck source=scripts/lib/agent-profile.sh
. "${HERE}/lib/agent-profile.sh" || exit 1
# shellcheck source=scripts/lib/time-limit.sh
. "${HERE}/lib/time-limit.sh" || exit 1

dry=0
case "$#:${1:-}" in
  0:) ;;
  1:--dry-run) dry=1 ;;
  *) sed -n '/^# Usage:/,/^# Exit/p' "$0" | sed 's/^# \{0,1\}//' >&2; exit 2 ;;
esac
command -v jq >/dev/null || die "jq isn't installed"
unset CLAUDE_SETTINGS_FILE   # a seam of the two status checks; here they read the profile
getconf DARWIN_USER_TEMP_DIR >/dev/null 2>&1 && unset CLAUDE_SANDBOX_USER_TEMP   # needed only where the system can't tell
ap_paths
CLONE="$(cd "${HERE}/.." && pwd -P)"
cfg="$("${HERE}/factory-config.sh" env 2>&1)" || die "the local factory config can't be read: ${cfg}"
FACTORY_HOME=""; eval "${cfg}"
[[ -n "${FACTORY_HOME}" && "$(cd "${FACTORY_HOME}" 2>/dev/null && pwd -P)" == "${CLONE}" ]] \
  || die "this is ${CLONE}, and the local config's FACTORY_HOME is ${FACTORY_HOME:-unset}; run it from that clone"
[[ "${CLONE}" =~ ^[A-Za-z0-9_./+@-]+$ ]] || die "the clone's path ${CLONE} holds a space or another special character: Claude Code couldn't run the hooks from it"
[[ -z "${CLAUDE_CODE_TMPDIR:-}" ]] || die "CLAUDE_CODE_TMPDIR is set in this shell; it moves the sandbox's temp folder, so an agent session never has it"
ap_no_links
[[ -d "${PERSONAL}" ]] || die "${PERSONAL} isn't a folder"

tmp_dir W
trap 'rm -rf "${W}"' EXIT
tmp_dir PLANT /tmp   # outside the scratch root, also when TMPDIR is inside it
trap 'rm -rf "${W}" "${PLANT}"' EXIT

# ---- the profile's settings, built whole in a temp folder ------------------------
jq --arg h "${CLONE}" 'walk(if type == "string" then gsub("\\{\\{FACTORY_HOME\\}\\}"; $h) else . end)' \
  "${CLONE}/profile/settings.json" >"${W}/base.json" || die "profile/settings.json can't be read"
out="$(CLAUDE_SETTINGS_FILE="${W}/base.json" "${HERE}/claude-hook.sh" install 2>&1)" || die "the deletion guard: ${out}"
CLAUDE_SETTINGS_FILE="${W}/base.json" "${HERE}/claude-sandbox.sh" render >"${W}/settings.json" 2>"${W}/err" || die "the sandbox: $(cat "${W}/err")"
# env is checked in the profile file itself: render fills in the two variables (#285).
why="$(jq -r --slurpfile base "${W}/base.json" '["autoMode", "env", "hooks", "permissions", "sandbox"] as $ours
  | if ((.env // {}) | has("CLAUDE_CODE_TMPDIR")) then "env.CLAUDE_CODE_TMPDIR is set; it moves the sandbox temp folder"
    elif ([(.permissions.allow // [])[] | select(test("^WebFetch(\\(|$)"))] | length) > 0 then "it has a WebFetch allow rule, which opens the sandbox network"
    elif (keys - $ours | length) > 0 then "it holds " + (keys - $ours | join(", ")) + "; only autoMode, env, hooks, permissions and sandbox belong there"
    elif $base[0].env != {DISABLE_TELEMETRY: "1", DISABLE_ERROR_REPORTING: "1"} then "its env may hold only DISABLE_TELEMETRY and DISABLE_ERROR_REPORTING, both 1 (#285)"
    elif has("autoMode") and (.autoMode | type != "object" or keys != ["soft_deny"]) then "its autoMode may hold only soft_deny rules"
    elif has("autoMode") and (.autoMode.soft_deny | type != "array" or index("$defaults") == null) then "its autoMode.soft_deny lacks \"$defaults\", which keeps Claude Code\u0027s own rules"
    else "" end' "${W}/settings.json")" || die "the profile's settings can't be checked"
[[ -z "${why}" ]] || die "the agent profile is refused: ${why}"
guard="$(jq -r '.hooks.PreToolUse[0].hooks[0].command' "${W}/settings.json")"
msg="$(ap_guard_test "${guard}" "${W}" "${PLANT}")" || die "${msg}"

# ---- the alias -------------------------------------------------------------------
old="$(ap_alias "${RC}")" || die "${old}; it is the line this install edits"
code="$(grep -vE '^[[:space:]]*#' "${RC}")"
[[ "${code}" != *CLAUDE_CODE_TMPDIR* ]] || die "${RC} sets CLAUDE_CODE_TMPDIR; it moves the sandbox's temp folder, so remove it first"
new="$(ap_new_alias "${old}")" || die "${RC}: ${new}"

# ---- the plan --------------------------------------------------------------------
stamp="$(date +%Y-%m-%d-%H%M%S)"; B="${HOME}/claude-agent-backup-${stamp}"
if [[ ${dry} -eq 1 ]]; then
  echo "DRY RUN: nothing is changed."
  printf '\n1. Running Claude Code processes:\n'
  if ! running="$(ap_procs)"; then echo "  ${running}. A real run would refuse now."
  elif [[ -n "${running}" ]]; then printf '%s\n  A real run would refuse now, until these have ended.\n' "${running}"
  else echo "  none"; fi
  printf '\n2. Backed up first, to %s/claude-agent-backup-<date>-<time>/:\n' "${HOME}"
  for p in "${PERSONAL}" "${PERSONAL_JSON}" "${RC}" "${PROFILE}"; do
    if [[ -e "${p}" ]]; then echo "  ${p}  ($(du -sh "${p}" 2>/dev/null | awk '{print $1}'))"; else echo "  ${p}  (not there)"; fi
  done
  printf '\n3. %s/settings.json' "${PROFILE}"
  if [[ ! -e "${PROFILE}/settings.json" ]]; then echo ", a new file:"; sed 's/^/  /' "${W}/settings.json"
  elif cmp -s "${PROFILE}/settings.json" "${W}/settings.json"; then echo ": no change"
  else echo ", replaced. The differences:"; diff -u "${PROFILE}/settings.json" "${W}/settings.json" | sed 's/^/  /'; fi
  printf '\n4. Links:\n'
  for s in factory-run factory-new; do echo "  ${PROFILE}/skills/${s} -> ${CLONE}/skills/${s}"; done
  printf '\n5. %s, one line:\n' "${RC}"
  if [[ "${old}" == "${new}" ]]; then echo "  no change"; else printf '  - %s\n  + %s\n' "${old}" "${new}"; fi
  printf '\nNot changed: %s, %s.\n' "${PERSONAL}" "${PERSONAL_JSON}"
  exit 0
fi
ap_none_running

# ---- the backup, checked before anything changes ---------------------------------
clone_flag=""; [[ "$(uname -s)" == Darwin ]] && clone_flag="-c"   # an APFS clone: quick, takes no space; else a plain copy
( umask 077; mkdir "${B}" ) || die "can't make ${B}. Nothing was changed."
echo "Backing up to ${B}"
partial="Nothing was changed; the partial backup is ${B}"
copy_dir() { # SRC DST: the comparison decides, not cp's exit, which is 1 for a stale socket
  # shellcheck disable=SC2086  # the flag is empty or one word
  cp ${clone_flag} -RPp "$1" "$2" 2>"${W}/err" || true
  ap_listing "$1" >"${W}/a" || die "$1 can't be read whole. ${partial}"
  ap_listing "$2" >"${W}/b" || die "the copy of $1 can't be read: $(head -3 "${W}/err"). ${partial}"
  cmp -s "${W}/a" "${W}/b" || die "the copy of $1 differs from it: $(head -3 "${W}/err"). ${partial}"
}
copy_file() { # SRC DST
  { cp -p "$1" "$2" && cmp -s "$1" "$2"; } || die "the copy of $1 failed. ${partial}"
}
copy_dir "${PERSONAL}" "${B}/claude"
[[ ! -e "${PERSONAL_JSON}" ]] || copy_file "${PERSONAL_JSON}" "${B}/claude.json"
copy_file "${RC}" "${B}/zshrc"
had=false; if [[ -e "${PROFILE}" ]]; then had=true; copy_dir "${PROFILE}" "${B}/claude-agent"; fi
# Written last: a backup without it is incomplete, and the rollback refuses it.
jq -n --arg home "${HOME}" --arg rc "${RC}" --arg at "${stamp}" --argjson had "${had}" \
  '{type: "factory-agent-profile-backup", version: 1, home: $home, rc: $rc, created: $at, had_profile: $had}' >"${B}/backup.json" \
  || die "can't write ${B}/backup.json. ${partial}"
echo "Backup complete and checked: ${B}"
printf 'To undo: %q %q\n' "${HERE}/rollback-agent-profile.sh" "${B}"
ap_none_running   # one may have started during the copy

# ---- the changes -----------------------------------------------------------------
undo() { die "$*"$'\n'"The install is not complete. Undo it with: $(printf '%q %q' "${HERE}/rollback-agent-profile.sh" "${B}")"; }
( umask 077; mkdir -p "${PROFILE}/skills" ) || undo "can't make ${PROFILE}"
( umask 077; cat "${W}/settings.json" >"${PROFILE}/settings.json.new" ) || undo "can't write ${PROFILE}/settings.json.new"
mv "${PROFILE}/settings.json.new" "${PROFILE}/settings.json" || undo "can't write ${PROFILE}/settings.json"
for s in factory-run factory-new; do
  ln -sfn "${CLONE}/skills/${s}" "${PROFILE}/skills/${s}" || undo "can't link the skill ${s}"
  [[ "$(readlink "${PROFILE}/skills/${s}")" == "${CLONE}/skills/${s}" ]] || undo "the skill ${s} isn't linked to the clone"
done
if [[ "${old}" != "${new}" ]]; then msg="$(ap_set_alias "${RC}" "${new}")" || undo "${msg}"; fi
msg="$(ap_fresh_shell "${W}")" || undo "claude-agent doesn't reach the profile: ${msg}"
echo "check.claude_agent=ok"
g="$(CLAUDE_CONFIG_DIR="${PROFILE}" "${HERE}/claude-hook.sh" status)"
b="$(CLAUDE_CONFIG_DIR="${PROFILE}" "${HERE}/claude-sandbox.sh" status)"
[[ "${g}" == check.delete_guard=ok && "${b}" == check.sandbox=ok ]] || undo "the result doesn't pass its checks: ${g}; ${b}"
printf '%s\n%s\n' "${g}" "${b}"
echo "Installed: ${PROFILE}. Open a new terminal and run claude-agent. It asks you to sign in once."
