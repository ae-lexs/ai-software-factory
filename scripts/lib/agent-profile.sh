# shellcheck shell=bash
# Shared by scripts/install-agent-profile.sh and scripts/rollback-agent-profile.sh
# (factory#146): the paths, the search for running Claude Code processes, the edit of
# the claude-agent alias, and the install's two live tests (a new login shell, the
# deletion guard). The caller defines `die` first.

# Sets PERSONAL, PERSONAL_JSON, PROFILE and RC from HOME. A shell that already sets
# CLAUDE_CONFIG_DIR keeps its personal config elsewhere, so it is refused.
ap_paths() {
  [[ "${HOME:-}" == /* && -d "${HOME}" ]] || die "HOME (${HOME:-unset}) is not a folder"
  [[ -z "${CLAUDE_CONFIG_DIR:-}" ]] || die "CLAUDE_CONFIG_DIR is set in this shell (${CLAUDE_CONFIG_DIR}); run this from a plain terminal"
  # shellcheck disable=SC2034  # read by the two scripts
  PERSONAL="${HOME}/.claude" PERSONAL_JSON="${HOME}/.claude.json" PROFILE="${HOME}/.claude-agent" RC="${ZDOTDIR:-${HOME}}/.zshrc"
}

# Refuses a link where the backup would copy only the link, or the install would
# write through it into another folder (the personal one, say).
ap_no_links() {
  local p
  for p in "${PERSONAL}" "${PERSONAL_JSON}" "${PROFILE}" "${PROFILE}/skills"; do
    [[ ! -L "${p}" ]] || die "${p} is a link; the backup would hold only the link, not what it points to. Put the real one there first. Nothing was changed."
  done
  for p in "${PROFILE}/skills/factory-run" "${PROFILE}/skills/factory-new"; do
    [[ -L "${p}" || ! -e "${p}" ]] || die "${p} isn't a link; the profile's skills are links to the clone. Move it away first. Nothing was changed."
  done
}

# Prints one line for each running Claude Code process. Returns 1, with the reason
# on stdout, when the process list can't be read (K1: never "none running").
# A process is one when its executable is named `claude` or `claude.exe`, when it
# runs from a claude/versions/ folder, or when its command line names the npm package
# or is node or bun running a script named `claude`. There is no exemption: run from inside a session, that session is listed too.
ap_procs() {
  local comms cmds found pid stat tty start cwd f note
  comms="$(ps -axo pid=,comm= 2>/dev/null)" || comms=""
  cmds="$(ps -axo pid=,command= 2>/dev/null)" || cmds=""
  if ! grep -qE "^ *$$ " < <(printf '%s\n' "${comms}") || ! grep -qE "^ *$$ " < <(printf '%s\n' "${cmds}"); then
    echo "the process list can't be read (ps), so a running Claude Code session can't be ruled out"; return 1
  fi
  found="$(awk '{ pid = $1; sub(/^ *[0-9]+ +/, ""); sub(/ +$/, ""); n = split($0, a, "/")
                  if (a[n] == "claude" || a[n] == "claude.exe" || $0 ~ /\/claude\/versions\//) print pid }' < <(printf '%s\n' "${comms}"))" \
    && found+=$'\n'"$(awk '/@anthropic-ai\/claude-code\// || ($2 ~ /(^|\/)(node|bun)$/ && $3 ~ /(^|\/)claude$/) { print $1 }' < <(printf '%s\n' "${cmds}"))" \
    || { echo "the process list can't be parsed, so a running Claude Code session can't be ruled out"; return 1; }
  while read -r pid; do
    [[ -n "${pid}" ]] || continue
    stat="$(ps -o stat= -p "${pid}" 2>/dev/null)" || stat=""
    tty="$(ps -o tty= -p "${pid}" 2>/dev/null)" || tty="?"
    start="$(ps -o lstart= -p "${pid}" 2>/dev/null)" || start="?"
    cwd=""; note=""
    for f in "${PERSONAL}/sessions/${pid}.json" "${PROFILE}/sessions/${pid}.json"; do
      [[ -f "${f}" && -z "${cwd}" ]] && cwd="$(jq -r '.cwd // empty | strings' "${f}" 2>/dev/null)"
    done
    [[ "${stat}" == T* ]] && note="  (suspended with Ctrl-Z: in that terminal run fg, then /exit)"
    printf '  pid %s  terminal %s  started %s%s%s\n' "${pid}" "${tty// /}" "${start%"${start##*[! ]}"}" "${cwd:+  in ${cwd}}" "${note}"
  done < <(printf '%s\n' "$(sort -un < <(printf '%s\n' "${found}"))")
  return 0
}

# Refuses, through die, while any Claude Code process runs.
ap_none_running() {
  local out
  out="$(ap_procs)" || die "refused: ${out}. Nothing was changed."
  [[ -z "${out}" ]] || die "refused: Claude Code is running. End each of these, then run this again:"$'\n'"${out}"$'\n'"Nothing was changed."
}

# Prints the one line that defines claude-agent in FILE. Fails, with the reason on
# stdout, unless there is exactly one.
ap_alias() { # FILE
  local n
  [[ -f "$1" && -r "$1" ]] || { echo "$1 can't be read"; return 1; }
  n="$(grep -cE '^[[:space:]]*alias[[:space:]]+claude-agent=' "$1")"
  [[ "${n}" == 1 ]] || { echo "$1 has ${n} lines that define the alias claude-agent, not one"; return 1; }
  grep -E '^[[:space:]]*alias[[:space:]]+claude-agent=' "$1"
}

# The alias line with the profile's CLAUDE_CONFIG_DIR in it. The variable has to
# reach claude, so the alias must be one command: plain NAME=value settings, then
# claude and its arguments. Anything else fails, with the reason on stdout.
ap_new_alias() { # LINE
  local v="[A-Za-z0-9_./:@%+,\$\{\}~-]" re q head body dir
  # shellcheck disable=SC2016  # $HOME stays as text: the alias expands it
  dir='CLAUDE_CONFIG_DIR=$HOME/.claude-agent'
  for q in "'" '"'; do
    re="^([[:space:]]*alias[[:space:]]+claude-agent=${q})(([A-Za-z_][A-Za-z0-9_]*=${v}* +)*claude( +[A-Za-z0-9_./:@%+,=\$\{\}~-]+)*)${q}[[:space:]]*(#.*)?$"
    [[ "$1" =~ ${re} ]] || continue
    head="${BASH_REMATCH[1]}"; body="${BASH_REMATCH[2]}"
    case "${body}" in
      "${dir} "*) [[ "${body#"${dir}"}" != *CLAUDE_CONFIG_DIR=* ]] && { printf '%s\n' "$1"; return 0; } ;;
      *CLAUDE_CONFIG_DIR=*) ;;
      *) printf '%s\n' "${head}${dir} ${1#"${head}"}"; return 0 ;;
    esac
  done
  echo "the alias claude-agent must be one command in quotes: NAME=value settings with no spaces in a value, then claude and its arguments, and no other CLAUDE_CONFIG_DIR. It is: $1"
  return 1
}

# Replaces that line in FILE with LINE. Every other line, the mode and a symlink to
# the file are kept. The new text is complete and checked before the file is touched.
ap_set_alias() { # FILE LINE
  local f="$1" l new
  while [[ -L "${f}" ]]; do l="$(readlink "${f}")"; [[ "${l}" == /* ]] || l="$(dirname "${f}")/${l}"; f="${l}"; done
  new="${f}.factory-new.$$"
  [[ ! -e "${new}" ]] || { echo "${new} already exists"; return 1; }
  cp -p "${f}" "${new}" || { echo "can't write beside ${f}"; return 1; }
  AP_LINE="$2" awk '/^[[:space:]]*alias[[:space:]]+claude-agent=/ { print ENVIRON["AP_LINE"]; next } { print }' "${f}" >"${new}" \
    || { rm -f "${new}"; echo "can't write ${new}"; return 1; }
  # Only that line may differ.
  if [[ "$(ap_alias "${new}")" != "$2" ]] \
    || ! cmp -s <(grep -vE '^[[:space:]]*alias[[:space:]]+claude-agent=' "${new}") <(awk '!/^[[:space:]]*alias[[:space:]]+claude-agent=/' "${f}"); then
    rm -f "${new}"; echo "the edit of ${f} didn't come out right"; return 1
  fi
  mv "${new}" "${f}" || { rm -f "${new}"; echo "can't replace ${f}"; return 1; }
}

# What a folder holds, to compare a copy with its source: every folder, every link
# with its target, every file with its checksum. Sockets and pipes are left out: a
# session that has ended can leave one, and it can't be copied.
ap_listing() { # DIR
  (
    cd "$1" || exit 1   # not set -e: it has no effect under the caller's ||
    find . -type d -exec printf 'd %s\n' {} + || exit 1
    # shellcheck disable=SC2016  # expanded by the inner sh
    find . -type l -exec sh -c 'for l; do printf "l %s -> %s\n" "$l" "$(readlink "$l")"; done' _ {} + || exit 1
    find . -type f -exec cksum {} + || exit 1
  ) | LC_ALL=C sort
}

# Opens a new login shell, as a new terminal does, types claude-agent in it, and looks
# at what claude gets. Prints nothing when that is the profile, once, with no flag that
# leaves its settings out. Else prints the reason, with what claude-agent and claude are
# in that shell, and returns 1. WORK is an empty folder. The caller loads time-limit.sh.
# A stand-in for claude is first on that shell's PATH, so no session starts. An alias or
# function that runs claude by its full path goes past it: that runs `claude --version`,
# and is a failure here, since what it was given can't be seen.
AP_SHELL_LIMIT=20   # seconds
ap_fresh_shell() { # WORK
  local w="$1" z rc n d a bad="" code why=""
  z="$(command -v zsh)" || { echo "zsh isn't installed, so a new login shell can't be tried"; return 1; }
  { mkdir "${w}/shim" "${w}/seen" && : >"${w}/found"; } || { echo "can't write in ${w}"; return 1; }
  { printf '#!/bin/bash\nshim=%q\nd=%q/$$\n' "${w}/shim" "${w}/seen" && printf '%s\n' 'mkdir "${d}" || exit 1
[[ -z "${CLAUDE_CONFIG_DIR+x}" ]] || printf '\''%s\n'\'' "${CLAUDE_CONFIG_DIR}" >"${d}/dir"
[[ -z "${CLAUDE_CODE_TMPDIR:-}" ]] || printf '\''%s\n'\'' "${CLAUDE_CODE_TMPDIR}" >"${d}/tmpdir"
printf '\''%s\n'\'' "$@" >"${d}/args"
IFS=: read -r -a dirs < <(printf '\''%s\n'\'' "${PATH}")
for p in "${dirs[@]}"; do
  if [[ "${p}" != "${shim}" && -f "${p}/claude" && -x "${p}/claude" ]]; then : >"${d}/real"; fi
done'; } >"${w}/shim/claude" || { echo "can't write in ${w}"; return 1; }
  chmod +x "${w}/shim/claude" || { echo "can't write in ${w}"; return 1; }
  # shellcheck disable=SC2016  # the new shell expands it
  code='type claude-agent claude >>"$AP_FOUND" 2>&1; PATH="$AP_SHIM:$PATH"; export PATH; hash -r; eval "claude-agent --version"'
  ( cd "${HOME}" && time_limit "${AP_SHELL_LIMIT}" env -i HOME="${HOME}" USER="$(id -un)" LOGNAME="$(id -un)" SHELL="${z}" \
      TERM="${TERM:-xterm-256color}" LANG="${LANG:-en_US.UTF-8}" PATH=/usr/bin:/bin:/usr/sbin:/sbin \
      AP_SHIM="${w}/shim" AP_FOUND="${w}/found" "${z}" -lic "${code}" ) </dev/null >"${w}/shell.log" 2>&1; rc=$?
  n="$(find "${w}/seen" -mindepth 1 -maxdepth 1 -type d | wc -l | tr -d ' ')"
  if [[ ${rc} -eq 124 ]]; then why="the shell didn't finish in ${AP_SHELL_LIMIT} s"
  elif [[ ${rc} -eq 125 ]]; then why="the shell can't be run under a time limit (is perl installed?)"
  elif [[ "${n}" == 0 ]]; then why="claude-agent didn't run claude from the PATH (exit ${rc})"
  elif [[ "${n}" != 1 ]]; then why="claude-agent ran claude ${n} times, not once"
  else
    d="$(find "${w}/seen" -mindepth 1 -maxdepth 1 -type d)"
    while IFS= read -r a; do
      case "${a}" in --settings|--settings=*|--setting-sources|--setting-sources=*|--bare|--safe-mode|--restricted) bad="${a}" ;; esac
    done <"${d}/args"
    if [[ ! -f "${d}/dir" ]]; then why="claude runs without CLAUDE_CONFIG_DIR, so with the personal config and no sandbox"
    elif [[ "$(cat "${d}/dir")" != "${PROFILE}" ]]; then why="claude gets CLAUDE_CONFIG_DIR=$(cat "${d}/dir"), not ${PROFILE}"
    elif [[ -f "${d}/tmpdir" ]]; then why="CLAUDE_CODE_TMPDIR is set to $(cat "${d}/tmpdir"); it moves the sandbox's temp folder"
    elif [[ -n "${bad}" ]]; then why="claude gets ${bad}, which can leave the profile's settings or hooks out"
    elif [[ ! -f "${d}/real" ]]; then why="there is no claude program on its PATH"; fi
  fi
  [[ -n "${why}" ]] || return 0
  printf 'in a new login shell, %s\n' "${why}"
  if [[ -s "${w}/found" ]]; then echo "What that shell has:"; head -12 "${w}/found" | sed 's/^/  /'
  elif [[ -s "${w}/shell.log" ]]; then echo "What that shell printed last:"; tail -3 "${w}/shell.log" | sed 's/^/  /'; fi
  return 1
}

# Tests the deletion guard as Claude Code runs it, with a planted folder and a delete of
# it. Only exit 2 blocks a call, so: exit 2 with the guard's own reason for the delete,
# and exit 0 for a harmless command (a guard that denies everything is broken too). The
# delete itself is never run. The payload is a file, never a pipe: where SIGPIPE is
# ignored, jq's own exit 2 on a closed pipe passed for a denial (C1).
# Prints the reason and returns 1 when the guard fails.
ap_guard_test() { # GUARD WORK PLANTED: a new folder outside the delete roots
  local guard="$1" w="$2" p="$3" rc
  { mkdir "${p}/planted" && echo keep >"${p}/planted/file"; } || { echo "can't plant a folder in ${p}"; return 1; }
  ap_guard_call "${guard}" "${w}" "${p}" "rm -rf ${p}/planted"; rc=$?
  if [[ ${rc} -ne 2 ]]; then echo "the deletion guard ${guard} let a delete of ${p}/planted through (exit ${rc}): $(head -3 "${w}/guard.err")"; return 1; fi
  grep -q '^delete-guard: denied: ' "${w}/guard.err" || { echo "the deletion guard ${guard} exited 2 with no reason of its own: $(head -3 "${w}/guard.err")"; return 1; }
  ap_guard_call "${guard}" "${w}" "${p}" "ls ${p}/planted"; rc=$?
  [[ ${rc} -eq 0 ]] || { echo "the deletion guard ${guard} refuses a harmless command too (exit ${rc}): $(head -3 "${w}/guard.err")"; return 1; }
}
ap_guard_call() { # GUARD WORK CWD COMMAND -> the guard's exit code
  jq -n --arg c "$4" --arg d "$3" '{session_id: "install-check", cwd: $d, tool_name: "Bash", tool_input: {command: $c}}' >"$2/payload.json" \
    || { echo "the test's payload can't be written" >"$2/guard.err"; return 1; }
  sh -c "$1" <"$2/payload.json" >/dev/null 2>"$2/guard.err"
}
