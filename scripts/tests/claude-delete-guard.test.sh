#!/usr/bin/env bash
# Tests for hooks/claude-delete-guard (#46): a Claude Code PreToolUse hook that
# blocks deletes outside the allowed roots. Each case feeds a fixture payload to
# the real hook on stdin and asserts its exit (0 allow, 2 deny) and reason.
# Nothing is deleted: the hook only decides. Every path is under a temp dir,
# with HOME pointed into it. Also tests scripts/claude-hook.sh (install, status)
# on a fixture settings file. Usage: scripts/tests/claude-delete-guard.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
G="${HERE}/../hooks/claude-delete-guard"
T="$(cd "$(mktemp -d)" && pwd -P)"; trap 'rm -rf "${T}"' EXIT

# The fixture world: home, a projects root under it, the notes repo under the
# projects root, a clone, a scratch root outside home, a "system temp" folder.
H="${T}/home"; P="${H}/projects"; N="${P}/notes"; C="${P}/app"; SR="${T}/scratchroot"; SYS="${T}/systmp"
SID=sess-A; SC="${SR}/proj-x/${SID}/scratchpad"; OTHER="${SR}/proj-x/sess-B/scratchpad"
mkdir -p "${N}/work/21" "${N}/prompts" "${N}/reports" "${C}/src" "${P}/other/src" "${SC}/wt-26" "${OTHER}" "${SYS}" "${H}/docs"
cat >"${T}/config" <<EOF
FACTORY_REPOS=( "acme/app|${N}/work|${C}" )
FACTORY_NOTES_REPO="${N}"
FACTORY_PROMPTS="${N}/prompts"
FACTORY_REPORTS="${N}/reports"
FACTORY_SCRATCH_ROOT="${SR}"
FACTORY_PROJECTS_ROOT="${P}"
EOF
export FACTORY_CONFIG="${T}/config" HOME="${H}"
unset CLAUDE_CODE_SESSION_ID

pass=0; fail=0
payload() { # command cwd [session] [extra-jq]
  jq -n --arg c "$1" --arg d "$2" --arg s "${3:-${SID}}" '{session_id:$s, cwd:$d, hook_event_name:"PreToolUse", tool_name:"Bash", tool_input:{command:$c}}' | jq -c "${4:-.}"
}
case_() { # name want(0|2) [reason-pattern] -- command cwd [session] [extra-jq]
  local name="$1" want="$2" pat="" out rc ok=1; shift 2
  if [[ "$1" != "--" ]]; then pat="$1"; shift; fi; shift
  out="$(payload "$@" | "${G}" 2>&1)"; rc=$?
  [[ ${rc} -eq ${want} ]] || ok=0
  [[ -z "${pat}" ]] || grep -q -E -- "${pat}" <<<"${out}" || ok=0
  if [[ ${ok} -eq 1 ]]; then pass=$((pass+1)); printf 'PASS %s (want=%s got=%s)\n' "${name}" "${want}" "${rc}"
  else fail=$((fail+1)); printf 'FAIL %s (want=%s got=%s)\n' "${name}" "${want}" "${rc}"; sed 's/^/       /' <<<"${out}"; fi
}
is() { if [[ "$2" == "$3" ]]; then pass=$((pass+1)); echo "PASS $1"; else fail=$((fail+1)); echo "FAIL $1 (got '$2', want '$3')"; fi; }

# The failing case: the 2026-11-29 incident, a variable target in zsh glob form.
case_ "the incident: rm -f \"\$D\"/tmp.*(N) is denied"            2 'literal path' -- 'D=/var/folders/x/T; rm -f "$D"/tmp.*(N)' "${SC}"
case_ "a literal target in the system temp folder: denied"     2 'outside' -- "rm -rf ${SYS}/tmp.abc" "${SC}"
case_ "a file in the session's own scratch: allowed"           0 -- "rm -f ${SC}/file.log" "${SC}"
case_ "another session's scratch: denied"                      2 -- "rm -f ${OTHER}/file.log" "${SC}"
case_ "a work-item log in the notes repo: allowed"             0 -- "rm ${N}/work/21/red-1.log" "${N}"
case_ "a prompt in FACTORY_PROMPTS: allowed"                   0 -- "rm ${N}/prompts/p.md" "${N}"
case_ "a note in the notes repo outside its work roots: denied" 2 -- "rm ${N}/STATUS.md" "${N}"
case_ "a file in the clone: allowed"                           0 -- "rm ${C}/src/x.go" "${C}"
case_ "a file in another project under the projects root: allowed" 0 -- "rm -rf ${P}/other/src" "${P}/other"
case_ "a file in home outside the projects root: denied"       2 -- "rm ${H}/docs/cv.pdf" "${H}"
case_ "~ expands to home: rm ~/docs/cv.pdf denied"             2 -- 'rm ~/docs/cv.pdf' "${SC}"
case_ "a root itself (the clone): denied"                      2 -- "rm -rf ${C}" "${P}"
case_ "relative, after cd into scratch: allowed"               0 -- "cd ${SC} && rm -rf wt-26" "${H}"
case_ "relative, from the payload's cwd: allowed"              0 -- "rm -rf wt-26" "${SC}"
case_ ".. out of a root: denied"                               2 -- "rm -rf ${SC}/../../../../systmp/x" "${SC}"
case_ "cd to a variable, then a relative rm: denied"           2 -- 'cd "$X" && rm -f a' "${SC}"
case_ "a command substitution target: denied"                  2 -- "rm -rf \$(pwd)/x" "${SC}"
case_ "a glob inside scratch: allowed"                         0 -- "rm -f ${SC}/*.log" "${SC}"
case_ "a glob in the system temp folder: denied"               2 -- "rm -f ${SYS}/tmp.*" "${SC}"
case_ "two targets, one outside: denied"                       2 -- "rm -f ${SC}/a ${SYS}/b" "${SC}"
case_ "rm -- with a dash-named file in scratch: allowed"        0 -- "rm -- ${SC}/-x" "${SC}"
case_ "rmdir, unlink, shred, truncate outside: denied"          2 -- "unlink ${SYS}/a" "${SC}"
case_ "truncate -s 0 on a scratch file: allowed"               0 -- "truncate -s 0 ${SC}/a.log" "${SC}"
case_ "find -delete outside: denied"                           2 -- "find ${SYS} -name 'tmp.*' -delete" "${SC}"
case_ "find -exec rm in scratch: allowed"                      0 -- "find ${SC} -name '*.log' -exec rm {} +" "${SC}"
case_ "find without a delete, outside: allowed"                0 -- "find ${SYS} -name x" "${SC}"
case_ "bash -c with an outside rm: denied"                     2 -- "bash -c 'rm -rf ${SYS}/x'" "${SC}"
case_ "eval with an outside rm: denied"                        2 -- "eval rm -rf ${SYS}/x" "${SC}"
case_ "xargs rm: denied (targets the guard can't see)"         2 -- "ls | xargs rm" "${SC}"
case_ "git clean in the clone: allowed"                        0 -- "git clean -fdx" "${C}"
case_ "git -C outside, clean: denied"                          2 -- "git -C ${SYS} clean -fdx" "${SC}"
case_ "git worktree remove in scratch: allowed"                0 -- "git worktree remove ${SC}/wt-26" "${C}"
case_ "sudo rm outside: denied"                                2 -- "sudo rm -rf ${SYS}/x" "${SC}"
case_ "no false positive: echo rm; ls"                         0 -- "echo rm -rf /; ls" "${SC}"
case_ "no false positive: a heredoc body that says rm"         0 -- "$(printf 'cat > %s/x.sh <<%s\nrm -rf /\n%s\necho done' "${SC}" "'EOF'" "EOF")" "${SC}"
case_ "a comment that says rm: allowed"                        0 -- "ls # rm -rf /" "${SC}"
case_ "rm output redirected to a log outside: allowed (the log isn't a target)" 0 -- "rm -f ${SC}/a 2>${SYS}/err.log" "${SC}"
case_ "a subagent's call (agent_id) follows the same rules"    2 -- "rm -rf ${SYS}/x" "${SC}" "${SID}" '. + {agent_id:"agent-1", agent_type:"general-purpose"}'
case_ "the Write tool is out of scope here: allowed"           0 -- "x" "${SC}" "${SID}" '.tool_name = "Write" | .tool_input = {file_path:"/etc/x", content:"y"}'
printf 'not json' | "${G}" >/dev/null 2>&1; is "unreadable payload: denied" "$?" 2

# Fails closed, and the projects root can't be home.
FACTORY_CONFIG="${T}/none" case_ "no local config: any rm denied" 2 'config' -- "rm -f ${SC}/a" "${SC}"
sed "s|^FACTORY_PROJECTS_ROOT=.*|FACTORY_PROJECTS_ROOT=\"${H}\"|" "${T}/config" >"${T}/config.home"
FACTORY_CONFIG="${T}/config.home" case_ "projects root set to home: refused, home stays denied" 2 'home' -- "rm ${H}/docs/cv.pdf" "${H}"
sed "s|^FACTORY_PROJECTS_ROOT=.*|FACTORY_PROJECTS_ROOT=\"/\"|" "${T}/config" >"${T}/config.root"
FACTORY_CONFIG="${T}/config.root" case_ "projects root set to /: refused"   2 -- "rm ${SYS}/a" "${SC}"

# Install: a fixture settings file.
I="${HERE}/claude-hook.sh"; SF="${T}/settings.json"
printf '{"model":"x","hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo bye"}]}]}}\n' >"${SF}"
CLAUDE_SETTINGS_FILE="${SF}" "${I}" status 2>/dev/null | grep -q '^check.delete_guard=WARN'; is "status before install: WARN" "$?" 0
CLAUDE_SETTINGS_FILE="${SF}" "${I}" install >/dev/null 2>&1; is "install: exit 0" "$?" 0
is "install: one PreToolUse Bash entry pointing at the guard" "$(jq '[.hooks.PreToolUse[] | select(.matcher=="Bash") | .hooks[] | select(.command|endswith("/hooks/claude-delete-guard"))] | length' "${SF}")" 1
is "install keeps the other settings" "$(jq -r '.model + " " + (.hooks.Stop|length|tostring)' "${SF}")" "x 1"
CLAUDE_SETTINGS_FILE="${SF}" "${I}" install >/dev/null 2>&1
is "install twice: still one entry" "$(jq '[.hooks.PreToolUse[] | .hooks[] | select(.command|endswith("/hooks/claude-delete-guard"))] | length' "${SF}")" 1
CLAUDE_SETTINGS_FILE="${SF}" "${I}" status 2>/dev/null | grep -q '^check.delete_guard=ok$'; is "status after install: ok" "$?" 0
printf '{bad json' >"${T}/bad.json"; cp "${T}/bad.json" "${T}/bad.before"
CLAUDE_SETTINGS_FILE="${T}/bad.json" "${I}" install >/dev/null 2>&1; is "install on invalid JSON: refused (1)" "$?" 1
cmp -s "${T}/bad.json" "${T}/bad.before"; is "invalid settings left untouched" "$?" 0
CLAUDE_SETTINGS_FILE="${T}/new/settings.json" "${I}" install >/dev/null 2>&1; is "install with no settings file yet: creates it" "$(jq '.hooks.PreToolUse|length' "${T}/new/settings.json" 2>/dev/null)" 1

echo "claude-delete-guard: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
