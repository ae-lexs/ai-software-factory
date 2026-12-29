#!/usr/bin/env bash
# The OS-level write scope (#51, standards/hooks-and-checks.md): turns on Claude
# Code's sandbox in the agent profile's settings (#146,
# scripts/install-agent-profile.sh; never the personal ones), strict, with the
# factory's roots as its write scope, so a sandboxed shell command can't write or
# delete outside them however it's spelled, in every permission mode and in subagents.
#
# Writes, merging into what is there (arrays are unioned, other keys kept):
#   sandbox.enabled, failIfUnavailable: true; allowUnsandboxedCommands: false
#   sandbox.filesystem.allowWrite  the work roots and clones (FACTORY_REPOS),
#                                  FACTORY_PROMPTS, FACTORY_REPORTS,
#                                  FACTORY_SCRATCH_ROOT, FACTORY_DELETE_ROOTS,
#                                  the cache of scripts/tracker-gh.sh (#146), Docker
#                                  buildx's activity and refs folders (#285), and in
#                                  FACTORY_NOTES_REPO its .git, for commits (#285), and
#                                  beside FACTORY_REPORTS metrics/ and
#                                  gap-review-candidates.md, each when it is there
#   sandbox.filesystem.denyWrite   the per-user temp folder (both spellings on macOS);
#                                  the notes repo's .git/hooks and .git/config, which
#                                  git obeys outside the sandbox later (#285)
#   sandbox.excludedCommands       "docker *" (Docker can't run sandboxed; #46's
#                                  guard covers it, #52 F19)
#   sandbox.network.allowedDomains GitHub, the Docker registries, and api.anthropic.com
#                                  for child sessions (claude -p, #285)
#   sandbox.network.allowUnixSockets  the Docker socket: make and the commit hook
#                                  run Docker from scripts, which "docker *" misses
#   sandbox.enableWeakerNetworkIsolation  true: gh checks certificates through
#                                  macOS's trust service (both measured on #146)
#   permissions.deny               Edit on the per-user temp folders (the file tools)
#   hooks.SessionStart             hooks/claude-session-tmpdir (TMPDIR in scratch)
# The session's working directory stays writable: the harness grants it.
#
# Usage:
#   scripts/claude-sandbox.sh install   write the settings above (idempotent)
#   scripts/claude-sandbox.sh render    print those settings; write nothing
#   scripts/claude-sandbox.sh status    print check.sandbox=ok | WARN <why> (always exit 0;
#                                       WARN too when the check takes over 10 s)
# CLAUDE_SETTINGS_FILE overrides the settings file (default: settings.json
# in the config folder in use, CLAUDE_CONFIG_DIR or ~/.claude). CLAUDE_SANDBOX_USER_TEMP overrides the per-user
# temp folder (default: `getconf DARWIN_USER_TEMP_DIR` on macOS; elsewhere it
# must be set). install refuses (exit 1) a settings file that isn't valid JSON
# or has a wrong-typed value under sandbox, hooks or permissions; a path in the
# local config, or XDG_CACHE_HOME, that isn't absolute; a missing
# config or scratch root; and a root that the temp deny would cover (in either
# macOS spelling, or anywhere under /var/folders) or that holds the temp folder.
# It also refuses a write root that is /, the home folder or a parent of it. Roots are
# compared as folders: links followed, letter case as the file system has it (#56).
# It writes atomically. status warns, too, when filesystem isolation is disabled,
# a command other than docker is excluded, allowWrite holds such a broad root, or the
# TMPDIR hook's file can't be run.
#
# install refuses ~/.claude/settings.json: while the personal settings hold a sandbox
# block, run-attempt launches no sandboxed reviewer (#146). render prints what install
# would write, writes nothing, and doesn't look for sessions.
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
SF="${CLAUDE_SETTINGS_FILE:-${CLAUDE_CONFIG_DIR:-${HOME}/.claude}/settings.json}"
die() { echo "claude-sandbox: $*" >&2; exit 1; }
STATUS_LIMIT=10   # seconds; a normal status takes under one
# shellcheck source=scripts/lib/time-limit.sh
. "${HERE}/lib/time-limit.sh" || exit 1

# Telemetry and error reports go to hosts the sandbox denies: off by environment (#285).
ENV_OFF='{"DISABLE_TELEMETRY":"1","DISABLE_ERROR_REPORTING":"1"}'
DOMAINS='["github.com","*.github.com","*.githubusercontent.com","ghcr.io","registry-1.docker.io","auth.docker.io","*.docker.io","production.cloudflare.docker.com","api.anthropic.com"]'
EDIT_DENY='["Edit(//var/folders/**)","Edit(//private/var/folders/**)"]'

# One spelling for comparison: macOS's /private/var and /private/tmp as /var and /tmp.
canon() { case "$1" in /private/var/*|/private/var|/private/tmp/*|/private/tmp) printf '%s\n' "${1#/private}" ;; *) printf '%s\n' "$1" ;; esac; }

# PATH as the file system has it: its nearest folder that exists, links followed,
# plus the rest, where . and .. and extra slashes are worked out as text (what isn't
# there yet can't be a link).
physical() {
  local p="$1" rest="" d c
  while [[ ! -d "${p}" && "${p}" == */* && "${p}" != / ]]; do rest="${p##*/}/${rest}"; p="${p%/*}"; [[ -n "${p}" ]] || p=/; done
  d="$(cd "${p}" 2>/dev/null && pwd -P)" || d="${p}"
  while [[ "${d}" == //* ]]; do d="${d#/}"; done; d="${d%/}"   # bash's pwd -P keeps a leading //
  while [[ -n "${rest}" ]]; do
    c="${rest%%/*}"; rest="${rest#*/}"
    case "${c}" in ''|.) ;; ..) d="${d%/*}" ;; *) d="${d}/${c}" ;; esac
  done
  printf '%s\n' "${d:-/}"
}
# A is B or inside it: as text after the links, or as folders (-ef: another letter
# case is the same folder).
within() { # A B
  local p b; p="$(physical "$1")"; b="$(canon "$(physical "$2")")"
  case "$(canon "${p}")/" in "${b%/}/"*) return 0 ;; esac
  while [[ "${p}" == /* ]]; do   # a relative path would never get shorter (review 2 N2)
    [[ -e "${p}" && "${p}" -ef "$2" ]] && return 0
    p="${p%/*}"
  done
  return 1
}
# A write root that is /, the home folder or a parent of it, also as /** or /*.
broad() {
  local p="$1"
  while [[ "${p}" == */\* || "${p}" == */\*\* ]]; do p="${p%/*}"; [[ -n "${p}" ]] || p=/; done
  if [[ "${p%%/*}" == '~' ]]; then p="${HOME}${p:1}"; fi
  [[ "${p}" == /* ]] && within "${HOME}" "${p}"
}

# The wanted fragment, as JSON, from the local config. Fails (non-zero) with a reason.
wanted() {
  local cfg r roots=() deny=() ut beside
  cfg="$("${HERE}/factory-config.sh" env 2>/dev/null)" || { echo "no readable local factory config (scripts/factory-config.sh)"; return 1; }
  # shellcheck disable=SC2034  # FACTORY_DELETE_ROOTS: kept local so the eval below can't leak it; read via delete-roots (factory#130)
  local FACTORY_PROMPTS="" FACTORY_REPORTS="" FACTORY_SCRATCH_ROOT="" FACTORY_DELETE_ROOTS=""
  # shellcheck disable=SC2034  # read as ${!r} below
  local FACTORY_HOME="" FACTORY_NOTES_REPO="" FACTORY_PROJECTS_ROOT="" PUBLIC_ARTIFACT_DENY_FILE=""
  eval "${cfg}"
  # A relative path means another folder in each working folder (#146 review 2 N2).
  for r in FACTORY_HOME FACTORY_NOTES_REPO FACTORY_PROMPTS FACTORY_REPORTS FACTORY_SCRATCH_ROOT FACTORY_PROJECTS_ROOT PUBLIC_ARTIFACT_DENY_FILE XDG_CACHE_HOME; do
    [[ -z "${!r:-}" || "${!r}" == /* ]] || { echo "${r} (${!r}) is not an absolute path"; return 1; }
  done
  [[ -n "${FACTORY_SCRATCH_ROOT}" ]] || { echo "FACTORY_SCRATCH_ROOT isn't set: TMPDIR has nowhere to go"; return 1; }
  # A refused roots or clones read refuses the install, never reads as "no
  # roots" (K1; factory#134 review attempt 1 F1).
  local rts cls
  rts="$("${HERE}/factory-config.sh" roots 2>/dev/null)" || { echo "the local factory config's work roots can't be read (scripts/factory-config.sh roots)"; return 1; }
  cls="$("${HERE}/factory-config.sh" clones 2>/dev/null)" || { echo "the local factory config's clones can't be read (scripts/factory-config.sh clones)"; return 1; }
  while IFS= read -r r; do [[ -n "${r}" ]] && roots+=("${r}"); done < <(printf '%s\n' "${rts}${rts:+$'\n'}${cls}")
  for r in "${FACTORY_PROMPTS}" "${FACTORY_REPORTS}" "${FACTORY_SCRATCH_ROOT}"; do [[ -n "${r}" ]] && roots+=("${r}"); done
  # Checked entries, not the eval'd env value: on bash 3.2 its ~ becomes home (factory#130).
  # stdout only: a line the config prints on stderr is never a root (PR #131 review).
  local drs; drs="$("${HERE}/factory-config.sh" delete-roots 2>/dev/null)" || { "${HERE}/factory-config.sh" delete-roots 2>&1 >/dev/null | sed 's/^factory-config: //'; return 1; }
  while IFS= read -r r; do [[ -n "${r}" ]] && roots+=("${r}"); done < <(printf '%s\n' "${drs}")
  roots+=("${XDG_CACHE_HOME:-${HOME}/.cache}/ai-software-factory/tracker")   # scripts/tracker-gh.sh's cache (#146)
  roots+=("${HOME}/.docker/buildx/activity" "${HOME}/.docker/buildx/refs")   # an image build that make or a script starts (#285)
  # The notes repo (#285): commits need its .git. Its hooks and config stay denied: git
  # obeys them outside the sandbox, the next time a person runs it there. The two notes
  # beside the reports folder are the ones sessions write from the shell.
  # .git/commondir, normally not there, would send git to another folder's hooks and config.
  if [[ -n "${FACTORY_NOTES_REPO}" ]]; then
    [[ -d "${FACTORY_NOTES_REPO}/.git" ]] || { echo "FACTORY_NOTES_REPO (${FACTORY_NOTES_REPO}) has no .git folder, so a notes commit can't be allowed: set it to the top folder of the repo's main checkout"; return 1; }
    roots+=("${FACTORY_NOTES_REPO}/.git")
    deny+=("${FACTORY_NOTES_REPO}/.git/hooks" "${FACTORY_NOTES_REPO}/.git/config" "${FACTORY_NOTES_REPO}/.git/commondir")
  fi
  if [[ -n "${FACTORY_NOTES_REPO}" && -n "${FACTORY_REPORTS}" ]]; then
    beside="$(dirname "${FACTORY_REPORTS}")"
    if within "${beside}" "${FACTORY_NOTES_REPO}"; then
      [[ ! -d "${beside}/metrics" ]] || roots+=("${beside}/metrics")
      [[ ! -f "${beside}/gap-review-candidates.md" ]] || roots+=("${beside}/gap-review-candidates.md")
    fi
  fi
  ut="${CLAUDE_SANDBOX_USER_TEMP:-$(getconf DARWIN_USER_TEMP_DIR 2>/dev/null || true)}"
  [[ -n "${ut}" ]] || { echo "can't tell the per-user temp folder (set CLAUDE_SANDBOX_USER_TEMP)"; return 1; }
  ut="${ut%/}"
  # A root the deny would cover makes it unwritable; a deny inside a root is a
  # mistake too. Compared in one spelling (macOS /var and /tmp are /private/...),
  # since the deny is written in both (review attempt 1, F1). Anything under
  # /var/folders is refused: the Edit deny there is merged into the write deny.
  for r in "${roots[@]}"; do
    [[ "${r}" == /* ]] || { echo "the root ${r} is not an absolute path"; return 1; }
    if broad "${r}"; then echo "the root ${r} is the home folder, or holds it: too broad for a write scope"; return 1; fi
    if within "${r}" /var/folders; then echo "the root ${r} is under /var/folders, which the temp and Edit denies cover"; return 1; fi
    if within "${r}" "${ut}"; then echo "the root ${r} is inside the temp folder to deny (${ut})"; return 1; fi
    if within "${ut}" "${r}"; then echo "the temp folder to deny (${ut}) is inside the root ${r}"; return 1; fi
  done
  deny+=("${ut}")
  [[ "${ut}" == /var/* ]] && deny+=("/private${ut}")
  [[ "${ut}" == /private/var/* ]] && deny+=("${ut#/private}")
  jq -n --argjson w "$(jq -n '$ARGS.positional' --args "${roots[@]}")" \
        --argjson d "$(jq -n '$ARGS.positional' --args "${deny[@]}")" \
        --argjson dom "${DOMAINS}" --argjson env "${ENV_OFF}" --argjson ed "${EDIT_DENY}" --arg h "${HOOK}" \
        --argjson so "$(jq -n '$ARGS.positional' --args "${HOME}/.docker/run/docker.sock" /var/run/docker.sock)" \
    '{allow: $w, deny: $d, domains: $dom, env: $env, edit: $ed, hook: $h, sockets: $so}'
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
      self = ""; walk = "deep"; p = start
      for (h = 0; h < 64; h++) {
        if (!(p in par)) { walk = "missing " p; break }
        if (cl[p]) { self = p; walk = "ok"; break }
        if (par[p] == 0 || par[p] == p) { walk = "ok"; break }
        p = par[p]
      }
      print "walk " walk
      print "self " self
      for (q in cl) if (cl[q] && q != self) print "other " q
    }' < <(printf '%s\n' "${list}"))" || { echo "can't parse the process list to look for other Claude Code sessions"; return 1; }
  local walk; walk="$(sed -n 's/^walk //p' < <(printf '%s\n' "${found}"))"
  case "${walk}" in
    ok) ;;
    missing*) echo "can't follow this script's parent chain in the process list: pid ${walk#missing } is missing from it (or it isn't ps output), so other Claude Code sessions can't be ruled out"; return 1 ;;
    *) echo "can't follow this script's parent chain in the process list: no end within 64 processes, so other Claude Code sessions can't be ruled out"; return 1 ;;
  esac
  self="$(sed -n 's/^self //p' < <(printf '%s\n' "${found}"))"
  while read -r _ pid; do [[ -n "${pid}" ]] && others+=("${pid}"); done < <(grep '^other ' < <(printf '%s\n' "${found}") | sort -n -k2)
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
    # The check itself runs as status-now, under the time limit.
    out="$(time_limit "${STATUS_LIMIT}" "${HERE}/claude-sandbox.sh" status-now 2>/dev/null)" && rc=0 || rc=$?
    if [[ ${rc} -eq 0 && "${out}" == check.sandbox=* ]]; then printf '%s\n' "${out}"
    elif [[ ${rc} -eq 124 ]]; then echo "check.sandbox=WARN the check didn't finish in ${STATUS_LIMIT} s, so the sandbox can't be told (scripts/claude-sandbox.sh status)"
    else echo "check.sandbox=WARN the check failed (exit ${rc}), so the sandbox can't be told (scripts/claude-sandbox.sh status)"; fi ;;
  status-now)
    [[ -f "${SF}" ]] || { echo "check.sandbox=WARN no Claude Code settings file (scripts/install-agent-profile.sh)"; exit 0; }
    jq -e . "${SF}" >/dev/null 2>&1 || { echo "check.sandbox=WARN the settings file isn't valid JSON"; exit 0; }
    w="$(wanted 2>/dev/null)" || { echo "check.sandbox=WARN $(wanted 2>&1 || true)"; exit 0; }
    why="$(jq -r --argjson w "${w}" '
      def bare: sub("\\(.*"; "");
      def missing(a; b): (a // []) as $a | [b[] | select(. as $x | $a | any(.[]; . == $x) | not)];
      . as $s |
      if .sandbox.enabled != true then "sandbox.enabled is not true"
      elif .sandbox.filesystem.disabled == true then "sandbox.filesystem.disabled is true (no filesystem isolation)"
      elif ([(.sandbox.excludedCommands // [])[] | select(. != "docker *")] | length) > 0 then "excludedCommands holds more than docker * (" + ([(.sandbox.excludedCommands // [])[] | select(. != "docker *")] | join(", ")) + "): each runs outside the sandbox"
      elif .sandbox.failIfUnavailable != true then "sandbox.failIfUnavailable is not true"
      elif .sandbox.allowUnsandboxedCommands != false then "sandbox.allowUnsandboxedCommands is not false (the unsandboxed retry is on)"
      elif (missing(.sandbox.filesystem.allowWrite; $w.allow) | length) > 0 then "allowWrite lacks " + (missing(.sandbox.filesystem.allowWrite; $w.allow) | join(", "))
      elif (missing(.sandbox.filesystem.denyWrite; $w.deny) | length) > 0 then "denyWrite lacks " + (missing(.sandbox.filesystem.denyWrite; $w.deny) | join(", "))
      elif (missing(.sandbox.network.allowedDomains; $w.domains) | length) > 0 then "allowedDomains lacks " + (missing(.sandbox.network.allowedDomains; $w.domains) | join(", "))
      elif ([$w.env | to_entries[] | select(.value != $s.env[.key])] | length) > 0 then "env lacks " + ([$w.env | to_entries[] | select(.value != $s.env[.key]) | "\(.key)=\(.value)"] | join(", ")) + " (each session tries a telemetry host the sandbox denies)"
      elif .sandbox.enableWeakerNetworkIsolation != true then "sandbox.enableWeakerNetworkIsolation is not true (the GitHub CLI fails to check certificates)"
      elif (missing(.sandbox.network.allowUnixSockets; $w.sockets) | length) > 0 then "allowUnixSockets lacks the Docker socket (make and the commit hook fail to run Docker)"
      elif (missing(.permissions.deny; $w.edit) | length) > 0 then "the Edit deny rules for the temp folders are missing"
      elif ([(.hooks.SessionStart // [])[] | (.hooks // [])[] | select((.command // "") | endswith("/hooks/claude-session-tmpdir"))] | length) == 0 then "the SessionStart TMPDIR hook is missing"
      elif .disableAllHooks == true then "disableAllHooks is true (no guard, no TMPDIR hook)"
      elif .sandbox.network.allowAllUnixSockets == true then "sandbox.network.allowAllUnixSockets is true"
      elif (.sandbox.network.allowedDomains // [] | any(.[]; . == "*")) then "allowedDomains holds * (every host)"
      elif (.permissions.additionalDirectories // [] | length) > 0 then "permissions.additionalDirectories widens the write scope"
      elif (.permissions.allow // [] | any(.[]; bare | IN("Edit", "Write", "MultiEdit", "NotebookEdit"))) then "an allow rule widens the write scope: " + ([.permissions.allow[] | select(bare | IN("Edit", "Write", "MultiEdit", "NotebookEdit"))] | join(", "))
      elif (.sandbox.filesystem.allowWrite | type) != "array" then "allowWrite is not a list"
      else "" end' "${SF}" 2>/dev/null)" || why="the settings aren't shaped like Claude Code settings, so they can't be checked"
    if [[ -z "${why}" ]]; then
      while IFS= read -r r; do
        if broad "${r}"; then why="allowWrite holds ${r}: the home folder, or one that holds it"; fi
      done < <(jq -r '.sandbox.filesystem.allowWrite[] | strings' "${SF}")
      while IFS= read -r r; do
        [[ -f "${r}" && -x "${r}" ]] || why="the SessionStart TMPDIR hook ${r} isn't there or can't be run"
      done < <(jq -r '.hooks.SessionStart[] | (.hooks // [])[] | (.command // "") | select(endswith("/hooks/claude-session-tmpdir"))' "${SF}")
    fi
    if [[ -z "${why}" ]]; then echo "check.sandbox=ok"; else echo "check.sandbox=WARN ${why} (scripts/install-agent-profile.sh)"; fi ;;
  install|render)
    w="$(wanted)" || die "$(wanted 2>&1 || true); not touching ${SF}"
    cur='{}'
    if [[ -f "${SF}" ]]; then cur="$(jq -e 'if type == "object" then . else empty end' "${SF}" 2>/dev/null)" || die "${SF} isn't valid JSON (an object); not touching it"; fi
    merged="$(jq --argjson w "${w}" '
      def obj(x): (x // {}) | type == "object"; def arr(x): (x // []) | type == "array";
      def union(a; b): (a // []) as $a | $a + [b[] | select(. as $x | $a | any(.[]; . == $x) | not)];
      if (obj(.sandbox) and obj(.sandbox.filesystem) and obj(.sandbox.network) and obj(.hooks) and obj(.permissions) and obj(.env)
        and arr(.sandbox.excludedCommands) and arr(.sandbox.filesystem.allowWrite) and arr(.sandbox.filesystem.denyWrite)
        and arr(.sandbox.network.allowedDomains) and arr(.sandbox.network.allowUnixSockets)
        and arr(.permissions.deny) and arr(.hooks.SessionStart)) then . else error("shape") end
      | .env = ((.env // {}) + $w.env)
      | .sandbox.enabled = true
      | .sandbox.failIfUnavailable = true
      | .sandbox.allowUnsandboxedCommands = false
      | .sandbox.enableWeakerNetworkIsolation = true
      | .sandbox.excludedCommands = union(.sandbox.excludedCommands; ["docker *"])
      | .sandbox.filesystem.allowWrite = union(.sandbox.filesystem.allowWrite; $w.allow)
      | .sandbox.filesystem.denyWrite = union(.sandbox.filesystem.denyWrite; $w.deny)
      | .sandbox.network.allowedDomains = union(.sandbox.network.allowedDomains; $w.domains)
      | .sandbox.network.allowUnixSockets = union(.sandbox.network.allowUnixSockets; $w.sockets)
      | .permissions.deny = union(.permissions.deny; $w.edit)
      | if ([(.hooks.SessionStart // [])[] | (.hooks // [])[] | select((.command // "") | endswith("/hooks/claude-session-tmpdir"))] | length) > 0 then .
        else .hooks.SessionStart = ((.hooks.SessionStart // []) + [{hooks: [{type: "command", command: $w.hook}]}]) end
    ' < <(printf '%s\n' "${cur}") 2>/dev/null)" && [[ -n "${merged}" ]] \
      || die "${SF} isn't shaped like Claude Code settings (an object or list where one is expected, under sandbox, hooks, permissions or env); not touching it"
    while IFS= read -r r; do
      if broad "${r}"; then die "allowWrite in ${SF} holds ${r}: the home folder, or one that holds it, is too broad for a write scope; not touching it"; fi
    done < <(jq -r '.sandbox.filesystem.allowWrite[] | strings' < <(printf '%s\n' "${merged}"))
    if [[ "$1" == render ]]; then printf '%s\n' "${merged}"; exit 0; fi
    if [[ "$(physical "$(dirname "${SF}")")/$(basename "${SF}")" == "$(physical "${HOME}/.claude")/settings.json" ]]; then
      die "${SF} is the personal settings: with a sandbox block there, run-attempt launches no sandboxed reviewer. The sandbox goes in the agent profile: scripts/install-agent-profile.sh"
    fi
    refusal="$(sessions_check)" || die "${refusal}"$'\n'"Not touching ${SF}."
    if [[ -f "${SF}" && "${merged}" == "$(cat "${SF}")" ]]; then echo "claude-sandbox: already installed in ${SF}"; exit 0; fi
    mkdir -p "$(dirname "${SF}")"
    tmp="${SF}.tmp.$$"; trap 'rm -f "${tmp}"' EXIT
    printf '%s\n' "${merged}" >"${tmp}"
    mv "${tmp}" "${SF}"
    echo "installed: the sandbox, its write scope and the TMPDIR hook (${HOOK}) in ${SF}" ;;
  *) sed -n '/^# Usage:/,/^set -euo/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2 ;;
esac
