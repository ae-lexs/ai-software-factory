#!/usr/bin/env bash
# The OS-level write scope (#51, standards/hooks-and-checks.md): turns on Claude
# Code's sandbox in the user's settings, strict, with the factory's roots as its
# write scope, so a sandboxed shell command can't write or delete outside them
# however it's spelled, in every permission mode and in subagents.
#
# Writes, merging into what is there (arrays are unioned, other keys kept):
#   sandbox.enabled, failIfUnavailable: true; allowUnsandboxedCommands: false
#   sandbox.filesystem.allowWrite  the work roots and clones (FACTORY_REPOS),
#                                  FACTORY_PROMPTS, FACTORY_REPORTS,
#                                  FACTORY_SCRATCH_ROOT, FACTORY_DELETE_ROOTS
#   sandbox.filesystem.denyWrite   the per-user temp folder (both spellings on macOS)
#   sandbox.excludedCommands       "docker *" (Docker can't run sandboxed; #46's
#                                  guard covers it, #52 F19)
#   sandbox.network.allowedDomains GitHub and the Docker registries
#   permissions.deny               Edit on the per-user temp folders (the file tools)
#   hooks.SessionStart             hooks/claude-session-tmpdir (TMPDIR in scratch)
# The session's working directory stays writable: the harness grants it.
#
# Usage:
#   scripts/claude-sandbox.sh install   write the settings above (idempotent)
#   scripts/claude-sandbox.sh status    print check.sandbox=ok | WARN <why> (always exit 0)
# CLAUDE_SETTINGS_FILE overrides the settings file (default: the user-level
# settings.json in ~/.claude). CLAUDE_SANDBOX_USER_TEMP overrides the per-user
# temp folder (default: `getconf DARWIN_USER_TEMP_DIR` on macOS; elsewhere it
# must be set). install refuses (exit 1) a settings file that isn't valid JSON
# or has a wrong-typed value under sandbox, hooks or permissions; a missing
# config or scratch root; and a root that the temp deny would cover (in either
# macOS spelling, or anywhere under /var/folders) or that holds the temp folder.
# It writes atomically. status warns, too, when filesystem isolation is disabled
# or a command other than docker is excluded.
#
# install also refuses (exit 1, nothing written; #70), because the settings take
# effect at once in every running Claude Code session (#69 cause 2):
#   - while any other `claude` process runs. A ps scan; this session is the
#     nearest `claude` above the script. ps failing, a listing that can't be
#     parsed, or a walk up that reaches neither a claude nor a root process (a
#     pid missing from the listing) is a refusal. The message
#     lists each session (pid, and cwd and start time from its session file when
#     there is one). There is no override.
#   - when run inside a session whose TMPDIR is not under FACTORY_SCRATCH_ROOT.
#     A plain terminal is exempt. The first install therefore runs from a plain
#     terminal with no Claude Code session open: the TMPDIR hook it installs
#     only reaches sessions started after it.
# Test seams: CLAUDE_SANDBOX_PS (a command printing `pid ppid comm` lines;
# default `ps -axo pid=,ppid=,comm=`), CLAUDE_SANDBOX_START_PID (where the walk
# up starts; default the script's pid), CLAUDE_SANDBOX_SESSIONS_DIR (default
# ~/.claude/sessions).
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
HOOK="$(cd "${HERE}/../hooks" && pwd -P)/claude-session-tmpdir"
SF="${CLAUDE_SETTINGS_FILE:-${HOME}/.claude/settings.json}"
die() { echo "claude-sandbox: $*" >&2; exit 1; }

DOMAINS='["github.com","*.github.com","*.githubusercontent.com","ghcr.io","registry-1.docker.io","auth.docker.io","*.docker.io","production.cloudflare.docker.com"]'
EDIT_DENY='["Edit(//var/folders/**)","Edit(//private/var/folders/**)"]'

# One spelling for comparison: macOS's /private/var and /private/tmp as /var and /tmp.
canon() { case "$1" in /private/var/*|/private/var|/private/tmp/*|/private/tmp) printf '%s\n' "${1#/private}" ;; *) printf '%s\n' "$1" ;; esac; }

# The wanted fragment, as JSON, from the local config. Fails (non-zero) with a reason.
wanted() {
  local cfg r roots=() deny=() ut
  cfg="$("${HERE}/factory-config.sh" env 2>/dev/null)" || { echo "no readable local factory config (scripts/factory-config.sh)"; return 1; }
  # shellcheck disable=SC2034  # FACTORY_DELETE_ROOTS: kept local so the eval below can't leak it; read via delete-roots (factory#130)
  local FACTORY_PROMPTS="" FACTORY_REPORTS="" FACTORY_SCRATCH_ROOT="" FACTORY_DELETE_ROOTS=""
  eval "${cfg}"
  [[ -n "${FACTORY_SCRATCH_ROOT}" ]] || { echo "FACTORY_SCRATCH_ROOT isn't set: TMPDIR has nowhere to go"; return 1; }
  # A refused roots or clones read refuses the install, never reads as "no
  # roots" (K1; factory#134 review attempt 1 F1).
  local rts cls
  rts="$("${HERE}/factory-config.sh" roots 2>/dev/null)" || { echo "the local factory config's work roots can't be read (scripts/factory-config.sh roots)"; return 1; }
  cls="$("${HERE}/factory-config.sh" clones 2>/dev/null)" || { echo "the local factory config's clones can't be read (scripts/factory-config.sh clones)"; return 1; }
  while IFS= read -r r; do [[ -n "${r}" ]] && roots+=("${r}"); done <<<"${rts}${rts:+$'\n'}${cls}"
  for r in "${FACTORY_PROMPTS}" "${FACTORY_REPORTS}" "${FACTORY_SCRATCH_ROOT}"; do [[ -n "${r}" ]] && roots+=("${r}"); done
  # Checked entries, not the eval'd env value: on bash 3.2 its ~ becomes home (factory#130).
  # stdout only: a line the config prints on stderr is never a root (PR #131 review).
  local drs; drs="$("${HERE}/factory-config.sh" delete-roots 2>/dev/null)" || { "${HERE}/factory-config.sh" delete-roots 2>&1 >/dev/null | sed 's/^factory-config: //'; return 1; }
  while IFS= read -r r; do [[ -n "${r}" ]] && roots+=("${r}"); done <<<"${drs}"
  ut="${CLAUDE_SANDBOX_USER_TEMP:-$(getconf DARWIN_USER_TEMP_DIR 2>/dev/null || true)}"
  [[ -n "${ut}" ]] || { echo "can't tell the per-user temp folder (set CLAUDE_SANDBOX_USER_TEMP)"; return 1; }
  ut="${ut%/}"
  # A root the deny would cover makes it unwritable; a deny inside a root is a
  # mistake too. Compared in one spelling (macOS /var and /tmp are /private/...),
  # since the deny is written in both (review attempt 1, F1). Anything under
  # /var/folders is refused: the Edit deny there is merged into the write deny.
  local cu cr; cu="$(canon "${ut}")"
  for r in "${roots[@]}"; do
    cr="$(canon "${r%/}")"
    case "${cr}/" in /var/folders/*) echo "the root ${r} is under /var/folders, which the temp and Edit denies cover"; return 1 ;; esac
    case "${cr}/" in "${cu}/"*) echo "the root ${r} is inside the temp folder to deny (${ut})"; return 1 ;; esac
    case "${cu}/" in "${cr}/"*) echo "the temp folder to deny (${ut}) is inside the root ${r}"; return 1 ;; esac
  done
  deny+=("${ut}")
  [[ "${ut}" == /var/* ]] && deny+=("/private${ut}")
  [[ "${ut}" == /private/var/* ]] && deny+=("${ut#/private}")
  jq -n --argjson w "$(jq -n '$ARGS.positional' --args "${roots[@]}")" \
        --argjson d "$(jq -n '$ARGS.positional' --args "${deny[@]}")" \
        --argjson dom "${DOMAINS}" --argjson ed "${EDIT_DENY}" --arg h "${HOOK}" \
    '{allow: $w, deny: $d, domains: $dom, edit: $ed, hook: $h}'
}

# Sessions the install would reach (#70; Alexis, 2026-12-05, D1-D3). Settings
# take effect at once in every running Claude Code session, and one started
# before the TMPDIR hook still has the temp folder the install denies (#69
# cause 2). So: any `claude` process other than this session's own is another
# session (a ps scan; this session is the nearest `claude` above this script,
# since pgrep hides its own ancestors), and inside a session, TMPDIR must be
# under the scratch root. A plain terminal is exempt from the TMPDIR rule.
# Prints the reasons to refuse and returns 1, or prints nothing.
sessions_check() {
  local list found self="" pid f label cfg t tr sr in_scratch=no others=() reasons=()
  if [[ -n "${CLAUDE_SANDBOX_PS:-}" ]]; then list="$("${CLAUDE_SANDBOX_PS}" 2>/dev/null)" || list=""
  else list="$(ps -axo pid=,ppid=,comm= 2>/dev/null)" || list=""; fi
  [[ -n "${list}" ]] || { echo "can't list processes to look for other Claude Code sessions (ps failed or printed nothing)"; return 1; }
  # One pass: each pid's parent and whether its comm's basename is exactly claude;
  # then walk up from this script (at most 64 hops) to the first claude. The walk
  # must end at that claude or at a root (ppid 0, or its own parent); a pid missing
  # from the listing, or no end within 64 hops, means the listing can't be trusted,
  # and so does a parser failure: both refuse (review attempt 1, F1).
  found="$(awk -v start="${CLAUDE_SANDBOX_START_PID:-$$}" '
    $1 ~ /^[0-9]+$/ && $2 ~ /^[0-9]+$/ {
      pid = $1; par[pid] = $2; $1 = ""; $2 = ""; sub(/^ +/, ""); sub(/ +$/, "")
      n = split($0, a, "/"); cl[pid] = (a[n] == "claude")
    }
    END {
      self = ""; walk = "broken"; p = start
      for (h = 0; h < 64 && (p in par); h++) {
        if (cl[p]) { self = p; walk = "ok"; break }
        if (par[p] == 0 || par[p] == p) { walk = "ok"; break }
        p = par[p]
      }
      print "walk " walk
      print "self " self
      for (q in cl) if (cl[q] && q != self) print "other " q
    }' <<<"${list}")" || { echo "can't parse the process list to look for other Claude Code sessions"; return 1; }
  grep -qx 'walk ok' <<<"${found}" || { echo "can't follow this script's parent chain in the process list (a pid is missing from it, or it isn't ps output), so other Claude Code sessions can't be ruled out"; return 1; }
  self="$(sed -n 's/^self //p' <<<"${found}")"
  while read -r _ pid; do [[ -n "${pid}" ]] && others+=("${pid}"); done < <(grep '^other ' <<<"${found}" | sort -n -k2)
  for pid in ${others[@]+"${others[@]}"}; do
    label="pid ${pid}"
    f="${CLAUDE_SANDBOX_SESSIONS_DIR:-${HOME}/.claude/sessions}/${pid}.json"
    # The session file only labels the line (an undocumented internal, never the signal).
    [[ -f "${f}" ]] && label+="$(jq -r '(if (.cwd|type) == "string" then "  cwd " + .cwd else "" end) + (if (.procStart|type) == "string" then "  started " + .procStart else "" end)' "${f}" 2>/dev/null || true)"
    reasons+=("  another Claude Code session is running: ${label}")
  done
  if [[ -n "${self}" ]]; then
    # Read again for the scratch root: any failure refuses, never an empty config
    # (factory#134 Q4; wanted() already refused a missing one).
    cfg="$("${HERE}/factory-config.sh" env 2>/dev/null)" || { echo "no readable local factory config (scripts/factory-config.sh: $("${HERE}/factory-config.sh" env 2>&1 >/dev/null | head -1)), so this session's TMPDIR can't be checked"; return 1; }
    local FACTORY_SCRATCH_ROOT=""; eval "${cfg}"
    t="${TMPDIR:-}"; tr=""; sr=""
    [[ -n "${t}" ]] && tr="$(cd "${t}" 2>/dev/null && pwd -P)"
    [[ -n "${FACTORY_SCRATCH_ROOT}" ]] && sr="$(cd "${FACTORY_SCRATCH_ROOT}" 2>/dev/null && pwd -P)"
    if [[ -n "${tr}" && -n "${sr}" ]]; then case "$(canon "${tr%/}")/" in "$(canon "${sr%/}")/"*) in_scratch=yes ;; esac; fi
    [[ -n "${t}" && -z "${tr}" ]] && t="${t}, which doesn't exist"
    [[ "${in_scratch}" == yes ]] || reasons+=("  this session's TMPDIR (${t:-unset}) is not under the scratch root (${FACTORY_SCRATCH_ROOT:-unset}): the TMPDIR hook this installs only reaches sessions started after it, so run the install from a plain terminal with no Claude Code session open")
  fi
  [[ ${#reasons[@]} -eq 0 ]] && return 0
  echo "refused: the install takes effect at once in every running Claude Code session (#69), and:"
  printf '%s\n' "${reasons[@]}"
  echo "End those sessions and run the install again; there is no override."
  return 1
}

case "${1:-}" in
  status)
    [[ -f "${SF}" ]] || { echo "check.sandbox=WARN no Claude Code settings file (make install-claude-sandbox)"; exit 0; }
    jq -e . "${SF}" >/dev/null 2>&1 || { echo "check.sandbox=WARN the settings file isn't valid JSON"; exit 0; }
    w="$(wanted 2>/dev/null)" || { echo "check.sandbox=WARN $(wanted 2>&1 || true)"; exit 0; }
    why="$(jq -r --argjson w "${w}" '
      def missing(a; b): (a // []) as $a | [b[] | select(. as $x | $a | any(.[]; . == $x) | not)];
      if .sandbox.enabled != true then "sandbox.enabled is not true"
      elif .sandbox.filesystem.disabled == true then "sandbox.filesystem.disabled is true (no filesystem isolation)"
      elif ([(.sandbox.excludedCommands // [])[] | select(. != "docker *")] | length) > 0 then "excludedCommands holds more than docker * (" + ([(.sandbox.excludedCommands // [])[] | select(. != "docker *")] | join(", ")) + "): each runs outside the sandbox"
      elif .sandbox.failIfUnavailable != true then "sandbox.failIfUnavailable is not true"
      elif .sandbox.allowUnsandboxedCommands != false then "sandbox.allowUnsandboxedCommands is not false (the unsandboxed retry is on)"
      elif (missing(.sandbox.filesystem.allowWrite; $w.allow) | length) > 0 then "allowWrite lacks " + (missing(.sandbox.filesystem.allowWrite; $w.allow) | join(", "))
      elif (missing(.sandbox.filesystem.denyWrite; $w.deny) | length) > 0 then "denyWrite lacks the per-user temp folder"
      elif (missing(.permissions.deny; $w.edit) | length) > 0 then "the Edit deny rules for the temp folders are missing"
      elif ([(.hooks.SessionStart // [])[] | (.hooks // [])[] | select((.command // "") | endswith("/hooks/claude-session-tmpdir"))] | length) == 0 then "the SessionStart TMPDIR hook is missing"
      else "" end' "${SF}")"
    if [[ -z "${why}" ]]; then echo "check.sandbox=ok"; else echo "check.sandbox=WARN ${why} (make install-claude-sandbox)"; fi ;;
  install)
    w="$(wanted)" || die "$(wanted 2>&1 || true); not touching ${SF}"
    refusal="$(sessions_check)" || die "${refusal}"$'\n'"Not touching ${SF}."
    if [[ -f "${SF}" ]]; then jq -e 'type == "object"' "${SF}" >/dev/null 2>&1 || die "${SF} isn't valid JSON (an object); not touching it"
    else mkdir -p "$(dirname "${SF}")"; echo '{}' >"${SF}"; fi
    jq -e 'def obj(x): (x // {}) | type == "object"; def arr(x): (x // []) | type == "array";
      obj(.sandbox) and obj(.sandbox.filesystem) and obj(.sandbox.network) and obj(.hooks) and obj(.permissions)
      and arr(.sandbox.excludedCommands) and arr(.sandbox.filesystem.allowWrite) and arr(.sandbox.filesystem.denyWrite)
      and arr(.sandbox.network.allowedDomains) and arr(.permissions.deny) and arr(.hooks.SessionStart)' "${SF}" >/dev/null 2>&1 \
      || die "${SF} isn't shaped like Claude Code settings (an object or list where one is expected, under sandbox, hooks or permissions); not touching it"
    tmp="${SF}.tmp.$$"; trap 'rm -f "${tmp}"' EXIT
    jq --argjson w "${w}" '
      def union(a; b): (a // []) as $a | $a + [b[] | select(. as $x | $a | any(.[]; . == $x) | not)];
      .sandbox.enabled = true
      | .sandbox.failIfUnavailable = true
      | .sandbox.allowUnsandboxedCommands = false
      | .sandbox.excludedCommands = union(.sandbox.excludedCommands; ["docker *"])
      | .sandbox.filesystem.allowWrite = union(.sandbox.filesystem.allowWrite; $w.allow)
      | .sandbox.filesystem.denyWrite = union(.sandbox.filesystem.denyWrite; $w.deny)
      | .sandbox.network.allowedDomains = union(.sandbox.network.allowedDomains; $w.domains)
      | .permissions.deny = union(.permissions.deny; $w.edit)
      | if ([(.hooks.SessionStart // [])[] | (.hooks // [])[] | select((.command // "") | endswith("/hooks/claude-session-tmpdir"))] | length) > 0 then .
        else .hooks.SessionStart = ((.hooks.SessionStart // []) + [{hooks: [{type: "command", command: $w.hook}]}]) end
    ' "${SF}" >"${tmp}"
    if cmp -s "${tmp}" "${SF}"; then echo "claude-sandbox: already installed in ${SF}"; exit 0; fi
    mv "${tmp}" "${SF}"
    echo "installed: the sandbox, its write scope and the TMPDIR hook (${HOOK}) in ${SF}" ;;
  *) sed -n '/^# Usage:/,/^set -euo/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2 ;;
esac
