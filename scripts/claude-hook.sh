#!/usr/bin/env bash
# The deletion guard's install (#46, standards/hooks-and-checks.md): adds one
# PreToolUse entry (matcher Bash) for hooks/claude-delete-guard to the user's
# Claude Code settings, so it covers every project and every subagent.
#
# Usage:
#   scripts/claude-hook.sh install   add the entry (idempotent; keeps every other setting)
#   scripts/claude-hook.sh status    print check.delete_guard=ok | WARN <why> (always exit 0)
# CLAUDE_SETTINGS_FILE overrides the settings file (default: settings.json
# in the config folder in use, CLAUDE_CONFIG_DIR or ~/.claude; #146). install refuses (exit 1) a settings file that
# isn't valid JSON, and writes atomically.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
GUARD="$(cd "${HERE}/../hooks" && pwd -P)/claude-delete-guard"
SF="${CLAUDE_SETTINGS_FILE:-${CLAUDE_CONFIG_DIR:-${HOME}/.claude}/settings.json}"
has='[(.hooks.PreToolUse // [])[] | select(.matcher == "Bash") | (.hooks // [])[] | select((.command // "") | endswith("/hooks/claude-delete-guard"))] | length'

case "${1:-}" in
  status)
    if [[ -f "${SF}" ]] && [[ "$(jq "${has}" "${SF}" 2>/dev/null || echo 0)" -ge 1 ]]; then
      bad=""
      while IFS= read -r g; do [[ -f "${g}" && -x "${g}" && "${g}" =~ ^[A-Za-z0-9_./+@-]+$ ]] || bad="${g}"; done \
        < <(jq -r '(.hooks.PreToolUse // [])[] | select(.matcher == "Bash") | (.hooks // [])[] | (.command // "") | select(endswith("/hooks/claude-delete-guard"))' "${SF}")
      if [[ -z "${bad}" ]]; then echo "check.delete_guard=ok"; else echo "check.delete_guard=WARN the deletion guard ${bad} isn't there or can't be run"; fi
    else echo "check.delete_guard=WARN the deletion guard isn't in the Claude Code settings (make install-claude-hook)"; fi ;;
  install)
    # Claude Code runs the command through a shell: a space in it would end the path (#146).
    [[ "${GUARD}" =~ ^[A-Za-z0-9_./+@-]+$ ]] || { echo "claude-hook: the path ${GUARD} holds a space or another special character, so the hook couldn't run; not touching ${SF}" >&2; exit 1; }
    if [[ -f "${SF}" ]]; then jq -e . "${SF}" >/dev/null 2>&1 || { echo "claude-hook: ${SF} isn't valid JSON; not touching it" >&2; exit 1; }
    else mkdir -p "$(dirname "${SF}")"; echo '{}' >"${SF}"; fi
    # The shape the entry goes into: an object, whose hooks is an object (or absent), whose PreToolUse is a list (or absent).
    jq -e 'type == "object" and ((.hooks // {}) | type == "object") and ((.hooks.PreToolUse // []) | type == "array")' "${SF}" >/dev/null 2>&1 \
      || { echo "claude-hook: ${SF} isn't shaped like Claude Code settings (hooks must be an object, hooks.PreToolUse a list); not touching it" >&2; exit 1; }
    if [[ "$(jq "${has}" "${SF}")" -ge 1 ]]; then echo "claude-hook: already installed in ${SF}"; exit 0; fi
    tmp="${SF}.tmp.$$"; trap 'rm -f "${tmp}"' EXIT
    jq --arg g "${GUARD}" '.hooks.PreToolUse = ((.hooks.PreToolUse // []) + [{matcher: "Bash", hooks: [{type: "command", command: $g}]}])' "${SF}" >"${tmp}"
    [[ "$(jq "${has}" "${tmp}")" -ge 1 ]] || { echo "claude-hook: the merged settings don't hold the entry; not written" >&2; exit 1; }
    mv "${tmp}" "${SF}"
    echo "installed: the deletion guard (${GUARD}) in ${SF}" ;;
  *) sed -n '/^# Usage:/,/^set -euo/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2 ;;
esac
