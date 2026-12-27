# shellcheck shell=bash
# Shared by scripts/install-agent-profile.sh and scripts/rollback-agent-profile.sh
# (factory#146): the paths, the search for running Claude Code processes, and the
# edit of the claude-agent alias. The caller defines `die` first.

# Sets PERSONAL, PERSONAL_JSON, PROFILE and RC from HOME. A shell that already sets
# CLAUDE_CONFIG_DIR keeps its personal config elsewhere, so it is refused.
ap_paths() {
  [[ "${HOME:-}" == /* && -d "${HOME}" ]] || die "HOME (${HOME:-unset}) is not a folder"
  [[ -z "${CLAUDE_CONFIG_DIR:-}" ]] || die "CLAUDE_CONFIG_DIR is set in this shell (${CLAUDE_CONFIG_DIR}); run this from a plain terminal"
  # shellcheck disable=SC2034  # read by the two scripts
  PERSONAL="${HOME}/.claude" PERSONAL_JSON="${HOME}/.claude.json" PROFILE="${HOME}/.claude-agent" RC="${ZDOTDIR:-${HOME}}/.zshrc"
}

# Prints one line for each running Claude Code process. Returns 1, with the reason
# on stdout, when the process list can't be read (K1: never "none running").
# A process is one when its executable is named `claude`, when it runs from a
# claude/versions/ folder, or when its command line names the npm package. There is
# no exemption: run from inside a session, that session is listed too.
ap_procs() {
  local comms cmds found pid stat tty start cwd f note
  comms="$(ps -axo pid=,comm= 2>/dev/null)" || comms=""
  cmds="$(ps -axo pid=,command= 2>/dev/null)" || cmds=""
  if ! grep -qE "^ *$$ " <<<"${comms}" || ! grep -qE "^ *$$ " <<<"${cmds}"; then
    echo "the process list can't be read (ps), so a running Claude Code session can't be ruled out"; return 1
  fi
  found="$(awk '{ pid = $1; sub(/^ *[0-9]+ +/, ""); sub(/ +$/, ""); n = split($0, a, "/")
                  if (a[n] == "claude" || $0 ~ /\/claude\/versions\//) print pid }' <<<"${comms}")" \
    && found+=$'\n'"$(awk '/@anthropic-ai\/claude-code\// { print $1 }' <<<"${cmds}")" \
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
  done <<<"$(sort -un <<<"${found}")"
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
    set -e
    cd "$1"
    find . -type d -exec printf 'd %s\n' {} +
    # shellcheck disable=SC2016  # expanded by the inner sh
    find . -type l -exec sh -c 'for l; do printf "l %s -> %s\n" "$l" "$(readlink "$l")"; done' _ {} +
    find . -type f -exec cksum {} +
  ) | LC_ALL=C sort
}
