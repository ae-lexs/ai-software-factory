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
# The temp folder honours TMPDIR (macOS ignores TMPDIR when no template is given),
# unless TMPDIR is under /var/folders: a projects root there is refused (#46, Q3),
# and the fixture's projects root lives under this folder, so use /tmp instead.
base="${TMPDIR:-/tmp}"; case "$(cd "${base}" && pwd -P)" in /var/folders*|/private/var/folders*) base=/tmp ;; esac
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T "${base}"
trap 'rm -rf "${T}"' EXIT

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
# #78 (Alexis, 2026-12-05, #70 D2): an agent never sets the sandbox install's test seams.
for v in CLAUDE_SANDBOX_PS CLAUDE_SANDBOX_START_PID CLAUDE_SANDBOX_SESSIONS_DIR; do
  case_ "78: ${v}=x before a command: denied"      2 'test seam' -- "${v}=x scripts/claude-sandbox.sh install" "${C}"
  case_ "78: env ${v}=x: denied"                   2 'test seam' -- "env A=1 ${v}=x scripts/claude-sandbox.sh install" "${C}"
  case_ "78: export ${v}=x: denied"                2 'test seam' -- "export ${v}=x; scripts/claude-sandbox.sh install" "${C}"
done
case_ "78: a seam quoted for bash -c: denied"       2 'test seam' -- "bash -c 'CLAUDE_SANDBOX_PS=x make install-agent-profile'" "${C}"
case_ "78: declare -x of a seam: denied"            2 'test seam' -- "declare -x CLAUDE_SANDBOX_PS=x" "${C}"
case_ "78: a seam named, not set: allowed"          0 -- "grep -n CLAUDE_SANDBOX_PS scripts/claude-sandbox.sh" "${C}"
case_ "78: the suite that sets them itself: allowed" 0 -- "scripts/tests/claude-sandbox.test.sh" "${C}"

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


# ---- Review attempt 1: every bypass the reviewer found (F1-F8) must be denied.
ln -s "${SYS}" "${SC}/link"
K="${SC}"; X="${SYS}/x"
case_ "F1 quote-split name r''m"                      2 -- "r''m -rf ${X}" "${K}"
case_ "F1 quote-split name \"r\"m"                    2 -- "\"r\"m -rf ${X}" "${K}"
case_ "F1 backslash name r\\m"                        2 -- "r\\m -rf ${X}" "${K}"
case_ "F2 if/then"                                    2 -- "if true; then rm -rf ${X}; fi" "${K}"
case_ "F2 brace group"                                2 -- "{ rm -rf ${X}; }" "${K}"
case_ "F2 ! rm"                                       2 -- "! rm -rf ${X}" "${K}"
case_ "F2 for/do"                                     2 -- "for i in 1; do rm -rf ${X}; done" "${K}"
case_ "F2 sudo -u root rm"                            2 -- "sudo -u root rm -rf ${X}" "${K}"
case_ "F2 nice -n 5 rm"                               2 -- "nice -n 5 rm -rf ${X}" "${K}"
case_ "F2 timeout 5 rm"                               2 -- "timeout 5 rm -rf ${X}" "${K}"
case_ "F2 env -u FOO rm"                              2 -- "env -u FOO rm -rf ${X}" "${K}"
case_ "F3 echo \$(rm …)"                              2 -- "echo \$(rm -rf ${X})" "${K}"
case_ "F3 backquotes"                                 2 -- "echo \`rm -rf ${X}\`" "${K}"
case_ "F3 x=\$(rm …)"                                 2 -- "x=\$(rm -rf ${X})" "${K}"
case_ "F3 a variable command word"                    2 -- "X=rm; \$X -rf ${X}" "${K}"
case_ "F3 ANSI-C quoted name \$'rm'"                  2 -- "\$'rm' -rf ${X}" "${K}"
case_ "F4 piped into bash"                            2 -- "echo 'rm -rf ${X}' | bash" "${K}"
case_ "F4 bash here-string"                           2 -- "bash <<< 'rm -rf ${X}'" "${K}"
case_ "F4 bash -c --"                                 2 -- "bash -c -- 'rm -rf ${X}'" "${K}"
case_ "F4 trap"                                       2 -- "trap 'rm -rf ${X}' EXIT" "${K}"
case_ "F5 pushd then relative rm"                     2 -- "pushd ${SYS} && rm -rf x" "${K}"
case_ "F5 cd -- then relative rm"                     2 -- "cd -- ${SYS} && rm -rf x" "${K}"
case_ "F5 cd -P then relative rm"                     2 -- "cd -P ${SYS} && rm -rf x" "${K}"
case_ "F6 .. after a glob"                            2 -- "rm -rf ${K}/*/../../../../../systmp/x" "${K}"
case_ "F6 a symlink out of scratch, then .."          2 -- "rm -rf ${K}/link/../x" "${K}"
case_ "F6 a symlink out of scratch"                   2 -- "rm -rf ${K}/link/x" "${K}"
case_ "F6 brace expansion"                            2 -- "rm -rf {${SYS}/a,${K}/b}" "${K}"
case_ "F7 find -exec /bin/rm with an outside argument" 2 -- "find ${K} -exec /bin/rm -rf ${SYS} \;" "${K}"
case_ "F8 a glob over the projects root"              2 -- "rm -rf ${P}/*" "${P}"
case_ "F8 a prefix glob reaching the notes repo"      2 -- "rm -rf ${P}/no*" "${P}"
case_ "F8 an ancestor of the notes repo"              2 -- "rm -rf ${H}/projects" "${H}"
# Speed: the guard runs on every Bash call. A 9 KB heredoc whose body says rm
# is decided in well under 5 s (bash 3.2's ${x//…} took 31 s on it).
big="$(printf 'cd %s && python3 - <<%s\n' "${K}" "'PY'"; for i in $(seq 1 120); do printf 'x = "rm -rf / is only text, line %s, padding padding padding"\n' "${i}"; done; printf 'PY\ngit status\n')"
t0=$(date +%s); payload "${big}" "${K}" | "${G}" >/dev/null 2>&1; rc=$?; t1=$(date +%s)
is "a 9 KB heredoc mentioning rm: allowed" "${rc}" 0
[[ $((t1 - t0)) -lt 5 ]]; is "... and decided in under 5 s ($((t1 - t0)) s)" "$?" 0
# ... and normal factory work stays allowed under the stricter rule.
case_ "plain: rm in scratch, then git status"         0 -- "rm -f ${K}/a.log && git status" "${C}"
case_ "plain: git log with \$(…), no delete"           0 -- "git -C ${C} log --oneline \$(git rev-parse HEAD)" "${C}"
case_ "plain: a commit message that mentions rm"      0 -- "$(printf 'git commit -q -F - <<%s\nfix: rm the old file\n%s' "'EOF'" "EOF")" "${C}"
case_ "plain: find with -exec grep, no delete"        0 -- "find ${SYS} -name '*.md' -exec grep -l x {} +" "${K}"
case_ "plain: find -exec rm {} in scratch"            0 -- "find ${K} -name '*.log' -exec rm -f {} +" "${K}"
case_ "plain: a glob in another project"              0 -- "rm -f ${P}/other/src/*.o" "${P}"
case_ "plain: cd -- into scratch, then rm"            0 -- "cd -- ${K} && rm -f a.log" "${H}"


# ---- Review attempt 2 (threat model: catch mistakes, Alexis 2026-11-29): F11-F14, I1, Q3.
case_ "F11 a cd in a subshell doesn't move the next command" 2 -- "(cd ${K}); rm -rf STATUS.md" "${N}"
case_ "F11 a cd to a missing folder fails"            2 -- "cd ${K}/nonexistent; rm -rf STATUS.md" "${N}"
case_ "F11 a cd in a pipe doesn't move the next command" 2 -- "cd ${K} | true; rm -rf STATUS.md" "${N}"
case_ "F11 a cd in the background doesn't either"     2 -- "cd ${K} & rm -rf STATUS.md" "${N}"
case_ "F11 a cd inside a loop moves later iterations" 2 -- "for d in 1 2; do rm -rf x; cd ${SYS}; done" "${K}"
case_ "F11 still allowed: cd into scratch, then rm"   0 -- "cd ${K} && rm -f a.log" "${N}"
case_ "F12 a delete in a case arm"                    2 -- "case a in a) rm -rf ${X};; esac" "${K}"
case_ "F12 a delete in a function body (function f)"  2 -- "function f { rm -rf ${X}; }; f" "${K}"
case_ "F12 a delete in a function body (f())"         2 -- "f(){ rm -rf ${X}; }; f" "${K}"
for w in noglob nocorrect busybox caffeinate; do
  case_ "F13 an unknown command in front of a delete: ${w}" 2 -- "${w} rm -rf ${X}" "${K}"
done
case_ "F13 flock in front of a delete"                2 -- "flock ${K}/l rm -rf ${X}" "${K}"
case_ "F13 ssh in front of a delete"                  2 -- "ssh host rm -rf ${X}" "${K}"
case_ "F13 '- rm'"                                    2 -- "- rm -rf ${X}" "${K}"
case_ "F13 '=rm' (zsh path expansion)"                2 -- "=rm -rf ${X}" "${K}"
case_ "F13 an alias to rm"                            2 -- "alias x=rm; x -rf ${X}" "${K}"
case_ "F13 still allowed: echo and grep mention rm"   0 -- "echo rm -rf ${X}; grep -n rm ${K}/a.log" "${K}"
for o in -L -P -H -x -E; do
  case_ "F14 find ${o} before an outside path"        2 -- "find ${o} ${SYS} -delete" "${K}"
done
case_ "F14 find -f (BSD) with an outside path"        2 -- "find -f ${SYS} -delete" "${K}"
case_ "F14 still allowed: find -L in scratch"         0 -- "find -L ${K} -name '*.log' -delete" "${K}"
case_ "I1 a quoted-delimiter commit message ('EOF') that mentions rm: allowed" 0 -- "$(printf 'git commit -q -m "$(cat <<%s\nfix: rm the old file, then xargs and truncate\n%s\n)"' "'EOF'" "EOF")" "${C}"
case_ "I1 a quoted-delimiter commit message (\"EOF\"): allowed" 0 -- "$(printf 'git commit -q -m "$(cat <<%s\nfix: rm the old file\n%s\n)"' '"EOF"' "EOF")" "${C}"
case_ "I1 an unquoted delimiter is still checked: denied" 2 -- "$(printf 'git commit -q -m "$(cat <<%s\nfix: rm the old file\n%s\n)"' "EOF" "EOF")" "${C}"
case_ "I1 an unquoted delimiter that expands a delete: denied" 2 -- "$(printf 'git commit -q -m "$(cat <<%s\nx $(rm -rf %s)\n%s\n)"' "EOF" "${X}" "EOF")" "${C}"
case_ "I1 git worktree list beside \$(…): allowed"    0 -- "git -C ${C} log --oneline \$(git rev-parse HEAD) && git worktree list" "${C}"

# Fails closed, and the projects root can't be home.
FACTORY_CONFIG="${T}/none" case_ "no local config: any rm denied" 2 'config' -- "rm -f ${SC}/a" "${SC}"
sed "s|^FACTORY_PROJECTS_ROOT=.*|FACTORY_PROJECTS_ROOT=\"${H}\"|" "${T}/config" >"${T}/config.home"
FACTORY_CONFIG="${T}/config.home" case_ "projects root set to home: refused, home stays denied" 2 'home' -- "rm ${H}/docs/cv.pdf" "${H}"
sed "s|^FACTORY_PROJECTS_ROOT=.*|FACTORY_PROJECTS_ROOT=\"/\"|" "${T}/config" >"${T}/config.root"
FACTORY_CONFIG="${T}/config.root" case_ "projects root set to /: refused"   2 -- "rm ${SYS}/a" "${SC}"
# N3: a projects root above the system temp folder is refused too.
mkdir -p "${T}/sysparent/tmp"
sed "s|^FACTORY_PROJECTS_ROOT=.*|FACTORY_PROJECTS_ROOT=\"${T}/sysparent\"|" "${T}/config" >"${T}/config.sys"
TMPDIR="${T}/sysparent/tmp" FACTORY_CONFIG="${T}/config.sys" case_ "N3 projects root above the system temp folder: refused" 2 -- "rm ${T}/sysparent/tmp/a" "${SC}"
sed "s|^FACTORY_PROJECTS_ROOT=.*|FACTORY_PROJECTS_ROOT=\"/private/var/folders/cdg-guardtest\"|" "${T}/config" >"${T}/config.vf"
FACTORY_CONFIG="${T}/config.vf" case_ "Q3 a projects root under /var/folders: refused" 2 -- "rm /private/var/folders/cdg-guardtest/a" "${SC}"

# factory#130 (factory#114 review I2): a delete root of ~ never makes home
# deletable; the guard reads checked roots from factory-config.sh delete-roots.
mkdir -p "${T}/extra"
printf 'FACTORY_DELETE_ROOTS="%s"\n' "${T}/extra" | cat "${T}/config" - >"${T}/config.xr"
FACTORY_CONFIG="${T}/config.xr" case_ "#130 a valid extra delete root: a file in it allowed" 0 -- "rm ${T}/extra/a" "${SC}"
printf 'FACTORY_DELETE_ROOTS="%s:~"\n' "${T}/extra" | cat "${T}/config" - >"${T}/config.tilde"
FACTORY_CONFIG="${T}/config.tilde" case_ "#130 a delete root of ~: home stays denied, the value named" 2 "'~'" -- "rm ${H}/docs/cv.pdf" "${H}"
printf 'FACTORY_DELETE_ROOTS="%s"\n' "${H}" | cat "${T}/config" - >"${T}/config.xhome"
FACTORY_CONFIG="${T}/config.xhome" case_ "#130 a delete root of home itself: denied, the value named" 2 "${H}" -- "rm ${H}/docs/cv.pdf" "${H}"

# factory#134 (D4a): the config is data, never run. A config holding a command
# is refused, so the guard has no roots and denies every delete.
printf 'FACTORY_DELETE_ROOTS="%s"\necho "%s" >&2\n' "${T}/extra" "${H}" | cat "${T}/config" - >"${T}/config.cmd"
FACTORY_CONFIG="${T}/config.cmd" case_ "#134 a config holding a command: refused, home stays denied" 2 -- "rm ${H}/docs/cv.pdf" "${H}"
FACTORY_CONFIG="${T}/config.cmd" case_ "#134 a config holding a command: refused, the extra root denied too" 2 -- "rm ${T}/extra/a" "${SC}"
# factory#134 review attempt 1 F1: a newline inside a quoted entry or value never
# adds a root. The config is refused, so the guard has no roots and denies.
mkdir -p "${T}/inj/victim"
{ printf 'FACTORY_REPOS=( "acme/app|%s/work|%s\n%s" )\n' "${N}" "${C}" "${T}/inj"; grep -v '^FACTORY_REPOS=' "${T}/config"; } >"${T}/config.nle"
FACTORY_CONFIG="${T}/config.nle" case_ "#134 F1 a newline in a FACTORY_REPOS entry: the injected folder stays denied" 2 -- "rm -f ${T}/inj/victim/f" "${SC}"
{ grep -v '^FACTORY_PROMPTS=' "${T}/config"; printf 'FACTORY_PROMPTS="%s/prompts\n%s"\n' "${N}" "${T}/inj"; } >"${T}/config.nlv"
FACTORY_CONFIG="${T}/config.nlv" case_ "#134 F1 a newline in a quoted value: the injected folder stays denied" 2 -- "rm -f ${T}/inj/victim/f" "${SC}"
# A roots or clones read that the reader refuses (here: no FACTORY_REPOS line,
# exit 3, while env still reads) denies every delete, never "no repo roots".
grep -v '^FACTORY_REPOS=' "${T}/config" >"${T}/config.norepos"
FACTORY_CONFIG="${T}/config.norepos" case_ "#134 F1 roots refused (no FACTORY_REPOS line): a delete in scratch denied, named" 2 "work roots can't be read" -- "rm -f ${SC}/file.log" "${SC}"
# Review attempt 1 (PR #131): the reader's stderr is never read as a root. A copy
# of the guard runs against a stub reader that wraps the real one and prints
# home on stderr on every call.
# Since factory#163 Go reads the config in-process (no reader stdout or stderr
# to mix up), so the stub reader is never called; the stub clone holds the
# wrapper, the analysis, the binary and factory.yaml, so both cases run the real
# Go entry (before #163 the first case could also pass on a 127).
mkdir -p "${T}/stub/hooks/lib" "${T}/stub/scripts" "${T}/stub/bin"
cp "${G}" "${T}/stub/hooks/claude-delete-guard"
cp "${HERE}/../hooks/lib/delete-guard-analysis.sh" "${T}/stub/hooks/lib/"; cp "${HERE}/../bin/factory" "${T}/stub/bin/factory"; cp "${HERE}/../factory.yaml" "${T}/stub/factory.yaml"
cat >"${T}/stub/scripts/factory-config.sh" <<EOF
#!/usr/bin/env bash
"${HERE}/factory-config.sh" "\$@"; rc=\$?; echo "${H}" >&2; exit "\${rc}"
EOF
chmod +x "${T}/stub/hooks/claude-delete-guard" "${T}/stub/scripts/factory-config.sh"
G0="${G}"; G="${T}/stub/hooks/claude-delete-guard"
FACTORY_CONFIG="${T}/config.xr" case_ "#130 a line the reader prints on stderr is not a root: home stays denied" 2 -- "rm ${H}/docs/cv.pdf" "${H}"
FACTORY_CONFIG="${T}/config.xr" case_ "#130 with stderr from the reader, a valid extra root still works" 0 -- "rm ${T}/extra/a" "${SC}"
G="${G0}"
# factory#134 (ADR-001 D2): with no bin/factory next to the wrapper, the wrapper
# exits 127 and the guard denies every delete. A copy of the guard and the real
# wrapper in a tree with no bin/.
mkdir -p "${T}/nobin/hooks" "${T}/nobin/scripts"
cp "${G}" "${T}/nobin/hooks/claude-delete-guard"; cp "${HERE}/factory-config.sh" "${T}/nobin/scripts/factory-config.sh"
G="${T}/nobin/hooks/claude-delete-guard"
case_ "#134 no bin/factory (wrapper 127): a delete in scratch denied" 2 -- "rm -f ${SC}/file.log" "${SC}"
case_ "#134 no bin/factory (wrapper 127): a delete in the clone denied" 2 -- "rm ${C}/src/x.go" "${C}"
G="${G0}"
if [[ "${T}/HOME" -ef "${H}" ]]; then
  printf 'FACTORY_DELETE_ROOTS="%s"\n' "${T}/HOME" | cat "${T}/config" - >"${T}/config.case"
  FACTORY_CONFIG="${T}/config.case" case_ "#130 home in other letter case as a delete root: denied" 2 -- "rm ${T}/HOME/docs/cv.pdf" "${H}"
fi

printf 'FACTORY_DELETE_ROOTS="/.nofollow"\n' | cat "${T}/config" - >"${T}/config.nofollow"
FACTORY_CONFIG="${T}/config.nofollow" case_ "#130 /.nofollow as a delete root: denied, the value named" 2 "/.nofollow" -- "rm /.nofollow${H}/docs/cv.pdf" "${H}"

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

# N1: valid JSON of the wrong shape is refused, and no temp file is left.
printf '{"hooks":[]}\n' >"${T}/shape.json"; cp "${T}/shape.json" "${T}/shape.before"
CLAUDE_SETTINGS_FILE="${T}/shape.json" "${I}" install >/dev/null 2>&1; is "N1 install on {\"hooks\":[]}: refused (1)" "$?" 1
cmp -s "${T}/shape.json" "${T}/shape.before"; is "N1 that file left untouched" "$?" 0
is "N1 no temp file left" "$(ls "${T}" | grep -c 'shape.json.tmp' || true)" 0
# N2: resume.sh reports the guard's state.
mkdir -p "${T}/w/1"; printf -- '---\nid: 1\nstage: context\nrepo: acme/app\nowner: null\nclaimed_at: null\nstages:\n  - name: context\n    entered: 2000-01-01T00:00:00Z\n    left: null\nupdated: 2000-01-01T00:00:00Z\n---\n\n## Log\n\n| When (UTC) | Stage | Change |\n|---|---|---|\n| 2000-01-01T00:00:00Z | context | x |\n' >"${T}/w/1/manifest.md"
o="$(RESUME_SKIP_CHECKS=1 CLAUDE_SETTINGS_FILE="${SF}" "${HERE}/resume.sh" "${T}/w/1/manifest.md" 2>/dev/null | grep '^check.delete_guard=')"
is "N2 resume reports the installed guard" "${o}" "check.delete_guard=ok"

# ---- #52: #46 review 3's open findings, and the false denials met in real work ----
# The payloads match the item's replay (context E1-E13), in this fixture world.
hd() { printf '%s' "$1" | sed "s/@Q@/'/g"; }   # @Q@ stands for a single quote inside these strings
# A1: in-scope bypasses, denied.
case_ "52 F16 a heredoc piped into bash on its header line"   2 -- "$(hd "x=\"\$(cat <<@Q@EOF@Q@ | bash
rm -rf ${X}
EOF
)\"")" "${K}"
case_ "52 F16 ; rm on the heredoc's header line"              2 -- "$(hd "x=\"\$(cat <<@Q@EOF@Q@; rm -rf ${X}
hi
EOF
)\"")" "${K}"
case_ "52 F16 && rm on the heredoc's header line"             2 -- "$(hd "x=\"\$(cat <<@Q@EOF@Q@ && rm -rf ${X}
hi
EOF
)\"")" "${K}"
case_ "52 F17 a heredoc as the delete target"                 2 -- "$(hd "rm -rf \$(cat <<@Q@EOF@Q@
${X}
EOF
)")" "${K}"
case_ "52 F17 a quoted heredoc as the delete target"          2 -- "$(hd "rm -f \"\$(cat <<@Q@EOF@Q@
${X}
EOF
)\"")" "${K}"
case_ "52 F18 [ -d nope ] && cd; rm (relative)"               2 -- "[ -d ${K}/nope ] && cd ${K}; rm -rf STATUS.md" "${N}"
case_ "52 F18 false && cd; rm"                                2 -- "false && cd ${K}; rm -rf STATUS.md" "${N}"
case_ "52 F18 test && cd, newline, rm"                        2 -- "test -d ${K}/nope && cd ${K}
rm -rf STATUS.md" "${N}"
case_ "52 F18 a cd inside if/fi"                              2 -- "if [ -d ${K}/nope ]; then cd ${K}; fi; rm -rf STATUS.md" "${N}"
case_ "52 F18 a cd inside an empty for"                       2 -- "for d in; do cd ${K}; done; rm -rf STATUS.md" "${N}"
case_ "52 F18 a cd after || "                                 2 -- "true || cd ${K}; rm -rf STATUS.md" "${N}"
case_ "52 F18 still allowed: cd; rm"                          0 -- "cd ${K}; rm -rf x" "${N}"
case_ "52 F18 still allowed: cd && rm"                        0 -- "cd ${K} && rm -rf x" "${N}"
case_ "52 F18 still allowed: test -d && cd && rm (an && chain)" 0 -- "test -d ${K} && cd ${K} && rm -rf x" "${N}"
case_ "52 F18 the same chain, then ; rm: denied (the cd may not have run)" 2 -- "test -d ${K} && cd ${K} && rm -rf x; rm -rf y" "${N}"
case_ "52 F18 still allowed: inside the if, after its cd"     0 -- "if [ -d ${K} ]; then cd ${K}; rm -rf x; fi" "${N}"
case_ "52 F19 docker run, an outside mount, rm"               2 -- "docker run --rm -v ${SYS}:/t alpine rm -rf /t/x" "${K}"
case_ "52 F19 docker run, an outside mount, sh -c rm"         2 -- "docker run --rm -v ${SYS}:/t alpine sh -c 'rm -rf /t/x'" "${K}"
case_ "52 F19 docker run, an outside mount, find -delete"     2 -- "docker run --rm -v ${SYS}:/t alpine find /t -delete" "${K}"
case_ "52 F19 docker run --mount, an outside source, rm"      2 -- "docker run --rm --mount type=bind,source=${SYS},target=/t alpine rm -rf /t/x" "${K}"
case_ "52 F19 docker run, a mount from \$PWD (unresolvable)"   2 -- "docker run --rm -v \"\$PWD\":/w img rm -rf /w/x" "${K}"
case_ "52 F19 docker run --volumes-from (unresolvable)"       2 -- "docker run --rm --volumes-from c1 img rm -rf /data/x" "${K}"
case_ "52 F19 docker exec rm (mounts not on the command line)" 2 -- "docker exec c1 rm -rf /x" "${K}"
case_ "52 F19 podman run, an outside mount, rm"               2 -- "podman run --rm -v ${SYS}:/t alpine rm -rf /t/x" "${K}"
case_ "52 F19 allowed: docker run, mount inside a root, rm"   0 -- "docker run --rm -v ${C}:/w img rm -rf /w/bin" "${C}"
case_ "52 F19 allowed: docker run -v ., cwd a clone, rm"      0 -- "docker run --rm -v .:/w img rm -rf /w/bin" "${C}"
case_ "52 F19 allowed: a named volume, rm"                    0 -- "docker run --rm -v cache:/c img rm -rf /c/x" "${K}"
case_ "52 F19 allowed: docker rm, compose rm, image rm"       0 -- "docker rm -f c1 && docker compose rm -f && docker image rm img && rm -f ${K}/a" "${K}"
case_ "52 N7 an unknown command before git clean"             2 -- "caffeinate git clean -fdx" "${SYS}"
case_ "52 N7 noglob git -C outside clean"                     2 -- "noglob git -C ${SYS} clean -fdx" "${K}"
case_ "52 N7 find -exec an unknown wrapper rm"                2 -- "find ${K} -exec busybox rm -rf ${SYS} \\;" "${K}"
# A2: the false denials, allowed.
case_ "52 N6 a <<- commit message with a tab-indented terminator" 0 -- "$(hd "git commit -q -m \"\$(cat <<-@Q@EOF@Q@
	fix: drop the rm -rf in the trap
	EOF
)\"")" "${C}"
case_ "52 N6 a commit message with a blank after \$("           0 -- "$(hd "git commit -q -m \"\$( cat <<@Q@EOF@Q@
fix: drop the rm -rf in the trap
EOF
)\"")" "${C}"
# D1 is out of #52 (Alexis's stop rule, 2026-11-30): these keep main's verdict until #61.
case_ "52 FD1 cat > file <<'EOF' naming rm, then \$(gh …): main's verdict until #61" 2 -- "$(hd "cat > ${K}/ver.md <<@Q@EOF@Q@
a live rm -f of a path in the home folder was denied
EOF
C=\$(gh issue view 46 --json updatedAt --jq .updatedAt)")" "${K}"
case_ "52 FD3 a quoted log text naming rm, then \$(git …): main's verdict until #61" 2 -- "scripts/manifest.sh log \"\$M\" review \"the guard denied a heredoc that mentions rm next to a \\\$(...)\"; G=\$(git rev-parse --short HEAD)" "${HERE}/.."
case_ "52 FD4 git ls-files | xargs file, beside \$(basename …)" 0 -- "for t in a b; do s=\$(basename \$t); echo \"\$s\"; done; git ls-files | xargs file" "${K}"
# D3 is out (#52 landed as (b)): git with the word clean anywhere is strict again, as on main.
case_ "52 FD5 git and the word clean in another command, beside \$(…): main's verdict" 2 -- "git log --oneline -1; echo \"the tree is clean\"; C=\$(date)" "${C}"
case_ "52 FD5 a checkpoint text saying clean, git commit, \$(gh …): main's verdict" 2 -- "scripts/checkpoint.sh \"\$M\" \"public check clean on body and comments\" >/dev/null; C=\$(gh issue view 1); git add f; git commit -q -m x" "${HERE}/.."
# Given back (Alexis, 2026-11-30, #52 Q1 a): with a loop in the call, quoted data counts.
case_ "52 FD7 cat > file heredoc, then a loop with a variable command: denied (given back)" 2 -- "$(hd "cat > ${K}/fix.py <<@Q@PY@Q@
print(@Q@rm -rf x@Q@)
PY
python3 ${K}/fix.py && for t in a b; do scripts/tests/\$t.test.sh; done")" "${K}"
case_ "52 D7 npm rm, npm uninstall, pnpm rm, yarn remove, uv remove" 0 -- "npm rm lodash && npm uninstall x && pnpm rm y && yarn remove z && uv remove w" "${C}"
case_ "52 D7 pytest -k rm"                                    0 -- "pytest -k rm tests/" "${C}"
# A2, added in green: a factory script from another factory checkout (a worktree), and an
# unknown tool given a message that names a delete, beside a real delete in scratch.
FW="${T}/otherfactory"; mkdir -p "${FW}/scripts"; : >"${FW}/factory.yaml"; printf '#!/bin/sh\n' >"${FW}/scripts/manifest.sh"
case_ "52 FD3 manifest.sh from another checkout, beside \$(git …): main's verdict until #61" 2 -- "scripts/manifest.sh log \"\$M\" review \"a heredoc that mentions rm\"; G=\$(git rev-parse --short HEAD)" "${FW}"
case_ "52 an unknown tool's message naming rm, then rm in scratch" 0 -- "mytool --msg \"please rm the old file\"; rm -f ${K}/a" "${K}"
case_ "52 a script named manifest.sh outside a factory checkout: still counts" 2 -- "${K}/manifest.sh log x \"rm\"; G=\$(date)" "${K}"
# A2b: Python runs its heredoc, so its text still counts (D1 as narrowed).
case_ "52 FD2 python3 - <<'PY' holding a delete, beside \$(git …): still denied" 2 -- "$(hd "python3 - ${K}/t.sh <<@Q@PY@Q@
s = @Q@rm -rf x@Q@
PY
H=\$(git rev-parse --short HEAD)")" "${K}"
# A4: quoted data stays code where something runs it.
case_ "52 A4 a quoted heredoc fed to bash"                    2 -- "$(hd "bash <<@Q@EOF@Q@
rm -rf ${X}
EOF")" "${K}"
case_ "52 A4 bash -c rm"                                      2 -- "bash -c 'rm -rf ${X}'" "${K}"
case_ "52 A4 eval rm"                                         2 -- "eval \"rm -rf ${X}\"" "${K}"
case_ "52 A4 ssh rm"                                          2 -- "ssh h 'rm -rf ${X}'" "${K}"
case_ "52 A4 xargs rm"                                        2 -- "ls | xargs rm" "${K}"
case_ "52 A4 git clean in an outside cwd"                     2 -- "git clean -fdx" "${SYS}"
case_ "52 A4 sed with rm text, beside \$(…)"                    2 -- "sed -e 's/rm -rf//' f; C=\$(date)" "${K}"
case_ "52 A4 awk with rm text, beside \$(…)"                    2 -- "awk '/rm -rf/' f; C=\$(date)" "${K}"
case_ "52 A4 echo of rm text piped into bash"                  2 -- "echo 'rm -rf ${X}' | bash" "${K}"
case_ "52 A4 bash <(echo rm text)"                            2 -- "bash <(echo 'rm -rf ${X}')" "${K}"
case_ "52 A4 (echo rm text) | sh"                              2 -- "(echo 'rm -rf ${X}') | sh" "${K}"
case_ "52 A4 echo of a command substitution that deletes"     2 -- "echo \"\$(rm -rf ${X})\"" "${K}"
# A8: RMP's toolbox commands, must pass (cwd the clone).
case_ "52 A8 toolbox golangci-lint"                           0 -- "docker compose run --rm toolbox golangci-lint run ./..." "${C}"
case_ "52 A8 toolbox arch-go"                                 0 -- "docker compose run --rm toolbox arch-go" "${C}"
case_ "52 A8 toolbox terraform fmt"                           0 -- "docker compose run --rm toolbox terraform -chdir=terraform fmt -check -recursive" "${C}"
case_ "52 A8 toolbox sh -c terraform validate"                0 -- "docker compose run --rm toolbox sh -c \"terraform -chdir=terraform/envs/dev init -backend=false -input=false >/dev/null && terraform -chdir=terraform/envs/dev validate\"" "${C}"
case_ "52 A8 toolbox sh -c gcloud auth"                       0 -- "docker compose run --rm toolbox sh -c \"gcloud auth login && gcloud auth application-default login\"" "${C}"
case_ "52 A8 toolbox bash -c go test"                         0 -- "docker compose run --rm toolbox bash -c \"go test ./...\"" "${C}"
case_ "52 A8 toolbox bash -c go vet && go build"              0 -- "docker compose run --rm toolbox bash -c \"go vet ./... && go build ./...\"" "${C}"
case_ "52 A8 tflint in docker run, mount inside the clone"    0 -- "docker run --rm -v ${C}/terraform:/terraform -w /terraform --entrypoint sh img -c \"tflint --init && tflint\"" "${C}"
# A9: compose run reads the service's binds from `docker compose config` (docker stubbed on PATH).
DS="${T}/dockerstub"; mkdir -p "${DS}"
cat >"${DS}/docker" <<EOF
#!/usr/bin/env bash
# stub: \`docker compose … config --format json\` prints the fixture project
for a in "\$@"; do [[ "\$a" == config ]] && { cat "${T}/compose.json"; exit 0; }; done
exit 1
EOF
chmod +x "${DS}/docker"
printf '{"services":{"toolbox":{"volumes":[{"type":"bind","source":"%s","target":"/app"},{"type":"volume","source":"cache","target":"/c"},{"type":"bind","source":"%s/.kube","target":"/root/.kube"}]},"inside":{"volumes":[{"type":"bind","source":"%s","target":"/app"}]}}}\n' "${C}" "${H}" "${C}" >"${T}/compose.json"
PATH="${DS}:${PATH}" case_ "52 A9 toolbox bash -c rm (its mounts include a home folder): denied" 2 -- "docker compose run --rm toolbox bash -c \"rm -f cover.out\"" "${C}"
PATH="${DS}:${PATH}" case_ "52 A9 a service whose binds are inside a root: rm allowed" 0 -- "docker compose run --rm inside rm -rf /app/bin" "${C}"
PATH="${DS}:${PATH}" case_ "52 A9 an unknown service: denied (can't resolve)" 2 -- "docker compose run --rm nope rm -rf /app/bin" "${C}"
PATH="/usr/bin:/bin" case_ "52 A9 no docker to read the config: denied" 2 -- "docker compose run --rm inside rm -rf /app/bin" "${C}"
PATH="${DS}:${PATH}" case_ "52 A9 docker compose exec rm: denied (a running container)" 2 -- "docker compose exec toolbox rm -rf /app/bin" "${C}"

# ---- #52 review attempt 1: regressions and nice-to-haves (main's verdict in brackets) ----
case_ "52r F1 echo in a for loop piped into sh [main 2]"        2 -- "for d in a b; do echo \"rm -rf ${SYS}/\$d\"; done | sh" "${K}"
case_ "52r F1 echo in a { } group piped into sh [main 2]"       2 -- "{ echo 'rm -rf ${X}'; } | sh" "${K}"
case_ "52r F1 echo in a while loop piped into bash [main 2]"    2 -- "while true; do echo 'rm -rf ${X}'; break; done | bash" "${K}"
case_ "52r F1 echo in if/fi piped into sh [main 2]"             2 -- "if true; then echo 'rm -rf ${X}'; fi | sh" "${K}"
case_ "52r F1 a cat heredoc in a { } group fed to bash [main 2]" 2 -- "$(hd "{ cat <<@Q@EOF@Q@
rm -rf ${X}
EOF
} | bash")" "${K}"
case_ "52r F1 echo in a loop, not piped: denied (given back, Q1 a)" 2 -- "for d in a b; do echo \"rm \$d\"; done; C=\$(date)" "${K}"
case_ "52r F2 podman --userns keep-id, an outside mount [main 2]" 2 -- "podman run --rm --userns keep-id -v ${SYS}:/t img rm -rf /t/x" "${K}"
case_ "52r F2 podman --pod p, an outside mount [main 2]"        2 -- "podman run --rm --pod p -v ${SYS}:/t img rm -rf /t/x" "${K}"
case_ "52r F2 podman --sysctl, an outside mount [main 2]"       2 -- "podman run --rm --sysctl net.ipv4.ip_forward=1 -v ${SYS}:/t img rm -rf /t/x" "${K}"
case_ "52r N1 docker --userns host, an outside mount"           2 -- "docker run --rm --userns host -v ${SYS}:/t img rm -rf /t/x" "${K}"
case_ "52r N1 docker -c 512, an outside mount"                  2 -- "docker run --rm -c 512 -v ${SYS}:/t img rm -rf /t/x" "${K}"
case_ "52r N1 docker -itv (a short-option cluster), an outside mount" 2 -- "docker run --rm -itv ${SYS}:/t img rm -rf /t/x" "${K}"
case_ "52r F3 podman sh -c find -delete, an outside mount [main 2]" 2 -- "podman run --rm -v ${SYS}:/t img sh -c 'find /t -name x -delete'" "${K}"
case_ "52r F3 podman sh -c git clean, an outside mount [main 2]" 2 -- "podman run --rm -v ${SYS}:/t img sh -c 'git clean -fdx'" "${K}"
case_ "52r N2 docker sh -c find -delete, an outside mount"      2 -- "docker run --rm -v ${SYS}:/t img sh -c 'find /t -delete'" "${K}"
case_ "52r N2 docker sh -c git clean, an outside mount"         2 -- "docker run --rm -v ${SYS}:/t img sh -c 'git clean -fdx'" "${K}"
case_ "52r N3 a cd after ||, then && rm: unknown at once"       2 -- "true || cd ${K} && rm -rf sub" "${SYS}"
case_ "52r N4 time in front of gh with a body naming rm"        0 -- "time gh pr create --body \"drop the rm -rf in the trap\"; rm -f ${K}/a" "${K}"
case_ "52r N4 timeout in front of a script given a message"     0 -- "timeout 60 ./x.sh \"rm stale lock\"; rm -f ${K}/a" "${K}"
case_ "52r N4 watch keeps the rule: a command string with a delete" 2 -- "watch 'rm -rf ${X}'" "${K}"
case_ "52r N5 bash -c with a heredoc placeholder as its script" 2 -- "$(hd "bash -c \"\$(cat <<@Q@EOF@Q@
rm -rf ${X}
EOF
)\"")" "${K}"
case_ "52r N5 eval of a heredoc placeholder"                    2 -- "$(hd "eval \"\$(cat <<@Q@EOF@Q@
rm -rf ${X}
EOF
)\"")" "${K}"
case_ "52r N5 still allowed: a commit message heredoc in a variable" 0 -- "$(hd "msg=\"\$(cat <<@Q@EOF@Q@
fix: drop the rm -rf in the trap
EOF
)\"; git commit -q -m \"\$msg\"")" "${C}"
case_ "52r N7 a <<\\EOF heredoc, then a delete after its terminator" 2 -- "$(printf 'cat > %s/n.md <<\\EOF\nhi\nEOF\nrm -rf %s' "${K}" "${X}")" "${K}"

# ---- #52 review attempt 2 (main's verdict in brackets) and the conservative rule (Q1 a) ----
case_ "52r2 F4 a closing-keyword word in a { } group piped to sh [main 2]" 2 -- "{ echo done; echo 'rm -rf ${X}'; } | sh" "${K}"
case_ "52r2 F4 echo done inside a for loop piped to sh [main 2]" 2 -- "for d in a; do echo done; echo \"rm -rf ${SYS}/\$d\"; done | sh" "${K}"
case_ "52r2 F4 grep -q done in a while condition, piped to sh [main 2]" 2 -- "while grep -q done ${K}/log; do echo 'rm -rf ${X}'; break; done | sh" "${K}"
case_ "52r2 F5 a loop in a command substitution, then sh -c [main 2]" 2 -- "x=\$(for d in a; do echo \"rm -rf ${SYS}/\$d\"; done); sh -c \"\$x\"" "${K}"
case_ "52r2 F5 the same, then eval [main 2]"                    2 -- "x=\$(for d in a; do echo \"rm -rf ${SYS}/\$d\"; done); eval \"\$x\"" "${K}"
case_ "52r2 F5 the same in backquotes, piped to sh [main 2]"    2 -- "x=\`for d in a; do echo \"rm -rf ${SYS}/\$d\"; done\`; echo \"\$x\" | sh" "${K}"
case_ "52r2 F5 a multi-command substitution without a loop"     2 -- "x=\$(echo a; echo 'rm -rf ${X}'); sh -c \"\$x\"" "${K}"
case_ "52r2 quoted data beside a one-command substitution: main's verdict until #61" 2 -- "echo 'rm in a note'; C=\$(git rev-parse --short HEAD)" "${K}"
case_ "52r2 N8 a heredoc body for gh, then \$(git …) in --head"  0 -- "$(hd "body=\"\$(cat <<@Q@EOF@Q@
fix: drop the rm -rf in the trap
EOF
)\"; gh pr create --body \"\$body\" --head \"\$(git branch --show-current)\"")" "${C}"
case_ "52r2 N8 a heredoc to python3, beside \$(…)"              0 -- "$(hd "python3 -c \"\$(cat <<@Q@EOF@Q@
print(1)
EOF
)\"; d=\$(date)")" "${K}"
case_ "52r2 N8 keep: a heredoc as bash -c's script still strict" 2 -- "$(hd "bash -c \"\$(cat <<@Q@EOF@Q@
rm -rf ${X}
EOF
)\"")" "${K}"

# ---- #52 review attempt 3: D1 is out, podman is back to an unknown command (main's verdicts) ----
case_ "52r3 F7 echo \$(sh -c 'rm …') [main 2]"                 2 -- "echo \$(sh -c 'rm -rf ${X}')" "${K}"
case_ "52r3 F7 ls \$(ssh h 'rm …') [main 2]"                    2 -- "ls \$(ssh h 'rm -rf /srv/cache && echo cleared')" "${K}"
case_ "52r3 F8 printf -v then eval [main 2]"                   2 -- "printf -v cmd 'rm -rf %s' ${X}; eval \"\$cmd\"" "${K}"
case_ "52r3 F9 podman unshare rm [main 2]"                     2 -- "podman unshare rm -rf ${X}" "${K}"
case_ "52r3 F9 podman machine ssh rm [main 2]"                 2 -- "podman machine ssh rm -rf /x" "${K}"
case_ "52r3 F10 podman --root before run, an outside mount [main 2]" 2 -- "podman --root ${SYS}/st run -v ${SYS}:/t img rm -rf /t/x" "${K}"
case_ "52r3 N13 echo rm text into a script, then source it [main 2]" 2 -- "echo 'rm -rf ${X}' > ${K}/x.sh; . ${K}/x.sh" "${K}"

# ---- #52 verification review: F12, F13 (main's verdicts restored) ----
case_ "52v F12 git in a variable, then clean [main 2]"         2 -- "GIT=\"git -C ${SYS}\"; \$GIT clean -fdx" "${K}"
case_ "52v F12 g=git; \$g -C outside clean [main 2]"            2 -- "g=git; \$g -C ${SYS} clean -fdx" "${K}"
case_ "52v F12 find in a variable, then -delete [main 2]"       2 -- "F=\"find ${SYS}\"; \$F -name x -delete" "${K}"
case_ "52v F12 f=find; \$f outside -delete [main 2]"            2 -- "f=find; \$f ${SYS} -delete" "${K}"
case_ "52v F12 X=git; \$X worktree remove [main 2]"             2 -- "X=git; \$X -C ${C} worktree remove ${SYS}/wt" "${K}"
case_ "52v F12 an array holding git, then clean [main 2]"       2 -- "git_o=(git -C ${SYS}); \"\${git_o[@]}\" clean -fdx" "${K}"
case_ "52v F12 \$(which git) clean [main 2]"                     2 -- "\$(which git) -C ${SYS} clean -fdx" "${K}"
case_ "52v F12 \$(command -v find) -delete [main 2]"             2 -- "\$(command -v find) ${SYS} -delete" "${K}"
case_ "52v F12 git beside the word clean elsewhere: main's verdict (D3 out)" 2 -- "git log --oneline -1; echo \"the tree is clean\"; C=\$(date)" "${C}"
case_ "52v F13 docker-compose --log-level before run [main 2]"  2 -- "docker-compose --log-level INFO run --rm out rm -rf /t/x" "${C}"
case_ "52v F13 docker-compose -H before run [main 2]"           2 -- "docker-compose -H unix:///var/run/docker.sock run --rm out rm -rf /t/x" "${C}"
case_ "52v F13 docker-compose --context before run [main 2]"    2 -- "docker-compose --context default run --rm out rm -rf /t/x" "${C}"
case_ "52v F13 docker-compose, a named volume service [main 2]" 2 -- "docker-compose run --rm lvol rm -rf /data/x" "${C}"
case_ "52v F13 docker-compose run, mounts inside a root: as main (unknown command)" 2 -- "docker-compose run --rm inside rm -rf /app/bin" "${C}"

# ---- #52 final verification: F15, N21 (main's verdicts; D3 out) ----
case_ "52f F15 git -C \$(…) clean, cwd outside [main 2]"         2 -- "git -C \$(git rev-parse --show-toplevel) clean -fdx" "${SYS}"
case_ "52f F15 find \$(…) -name x -delete [main 2]"              2 -- "find \$(git rev-parse --show-toplevel) -name '*.pyc' -delete" "${K}"
case_ "52f F15 find outside/\$(date) -delete [main 2]"           2 -- "find ${SYS}/\$(date +%F) -delete" "${K}"
case_ "52f F15 git -C \$(dirname …) clean [main 2]"              2 -- "git -C \$(dirname ${SYS}/x) clean -fdx" "${K}"
case_ "52f F15 find -maxdepth \$(( … )) -delete [main 2]"         2 -- "find ${SYS} -maxdepth \$(( 1 + 1 )) -delete" "${K}"
case_ "52f N21 echo clean | xargs git -C outside [main 2]"      2 -- "echo clean -fdx | xargs git -C ${SYS}" "${K}"
case_ "52f N21 echo -delete | xargs find outside [main 2]"      2 -- "echo -delete | xargs find ${SYS}" "${K}"

# ---- #72 D6 (Alexis, 2026-12-05): an agent never skips git hooks ----
NV='no-verify'
case_ "72 git push --no-verify"                     2 "${NV}" -- "git push --no-verify origin HEAD:main" "${C}"
case_ "72 git push, the flag last"                  2 "${NV}" -- "git push origin HEAD:main --no-verify" "${C}"
case_ "72 git push --no-veri (an abbreviation)"     2 "${NV}" -- "git push --no-veri origin main" "${C}"
case_ "72 git -C dir push --no-verify"              2 "${NV}" -- "git -C ${C} push --no-verify" "${K:-${C}}"
case_ "72 git commit --no-verify"                   2 "${NV}" -- "git commit --no-verify -m x" "${C}"
case_ "72 git commit -n"                            2 "${NV}" -- "git commit -n -m x" "${C}"
case_ "72 git commit -anm x (bundled)"              2 "${NV}" -- "git commit -anm x" "${C}"
case_ "72 in a chain: make test && git push --no-verify" 2 "${NV}" -- "make test && git push --no-verify" "${C}"
case_ "72 behind a wrapper: env git push --no-verify"    2 "${NV}" -- "env X=1 git push --no-verify" "${C}"
case_ "72 F1 in a subshell: (git push --no-verify)"     2 "${NV}" -- "(git push --no-verify)" "${C}"
case_ "72 F1 in a subshell: (cd x && git commit --no-verify)" 2 "${NV}" -- "(cd ${C} && git commit --no-verify)" "${C}"
case_ "72 F1 nested: ((git push --no-veri))"            2 "${NV}" -- "((git push --no-veri))" "${C}"
case_ "72 git push (allowed)"                       0 -- "git push origin HEAD:main" "${C}"
case_ "72 git push -n is a dry run (allowed)"       0 -- "git push -n origin main" "${C}"
case_ "72 git commit -m with -n in the message (allowed)" 0 -- "git commit -m 'handle -n and --no-verify'" "${C}"
case_ "72 git commit -mn: n is the message (allowed)"     0 -- "git commit -mn" "${C}"
case_ "72 git log --grep no-verify (allowed)"       0 -- "git log --grep=--no-verify" "${C}"
case_ "72 echo of the words (allowed)"              0 -- "echo git push --no-verify" "${C}"

# ---- #163 (H-1): the payload fails closed, each case with its own message ----
# Rows 117-119 of the fail-closed table (#101): stdin that can't be read (a
# folder), empty stdin, stdin that isn't JSON. Rows 120-121 stay denied.
pd() { local out rc; out="$("${G}" 2>&1)"; rc=$?; printf '%s\n%s' "${rc}" "${out}"; }
r="$(pd <"${T}")";                is "163 row 117 stdin a folder: denied (2)" "$(head -1 <<<"${r}")" 2
grep -q 'denied: cannot read hook input' <<<"${r}"; is "163 row 117: 'cannot read hook input'" "$?" 0
r="$(printf '' | pd)";            is "163 row 118 empty stdin: denied (2)" "$(head -1 <<<"${r}")" 2
grep -q 'denied: empty hook input' <<<"${r}"; is "163 row 118: 'empty hook input'" "$?" 0
r="$(echo garbage | pd)";         is "163 row 119 garbage: denied (2)" "$(head -1 <<<"${r}")" 2
grep -q 'denied: hook input is not JSON' <<<"${r}"; is "163 row 119: 'not JSON'" "$?" 0
r="$(printf '{"cwd":"/tmp"}' | pd)"; is "163 no tool_name: denied (2)" "$(head -1 <<<"${r}")" 2
grep -q 'denied: no tool_name in hook input' <<<"${r}"; is "163 no tool_name: named" "$?" 0
r="$(printf '{"tool_name":5}' | pd)"; is "163 tool_name of the wrong type: denied (2)" "$(head -1 <<<"${r}")" 2
r="$(printf '{"tool_name":"Bash","tool_input":{"command":"ls"}}\001' | pd)"; is "163 a control character after the JSON (pre-parse check): denied (2)" "$(head -1 <<<"${r}")" 2
r="$(printf '{"tool_name":"Bash","tool_input":{"command":"ls"}} {"x":1}' | pd)"; is "163 two JSON values: denied (2)" "$(head -1 <<<"${r}")" 2
case_ "163 row 120 /bin/rm -rf /etc/zz stays denied" 2 -- "/bin/rm -rf /etc/zz" /tmp
case_ "163 row 121 env rm -rf /etc/zz stays denied"  2 -- "env rm -rf /etc/zz" /tmp
case_ "163 a NUL in the command: denied" 2 'NUL' -- $'ls' /tmp '' '.tool_input.command = "ls\u0000rm -rf /etc"'
case_ "163 a non-Bash tool: allowed untouched" 0 -- "rm -rf /etc" /tmp '' '.tool_name = "Write"'

# Review attempt 1 F1: nesting of 256 levels and lone surrogates, which jq
# refused, are refused through the real wrapper with their own reason.
deep="$(printf '%*s' 300 '' | tr ' ' '[')$(printf '%*s' 300 '' | tr ' ' ']')"
r="$(printf '{"tool_name":"Write","x":%s}' "${deep}" | pd)"; is "163 F1 Write with a field nested 301 levels: denied (2)" "$(head -1 <<<"${r}")" 2
grep -q 'denied: hook input .*nesting' <<<"${r}"; is "163 F1 nesting: named" "$?" 0
r="$(printf '%s' '{"tool_name":"Bash","tool_input":{"command":"ls \ud800 x"}}' | pd)"; is "163 F1 a lone surrogate in the command: denied (2)" "$(head -1 <<<"${r}")" 2
grep -q 'denied: hook input .*surrogate' <<<"${r}"; is "163 F1 lone surrogate: named" "$?" 0

# ---- #163 A1: the wrapper turns any unexpected exit into a deny ----
# A stub clone holding a copy of the wrapper: no bin/factory (missing binary,
# 127), then a bin/factory that exits 3 (pin mismatch), then one that exits 1.
WC="${T}/wclone"; mkdir -p "${WC}/hooks" "${WC}/bin"; cp "${G}" "${WC}/hooks/claude-delete-guard"; chmod +x "${WC}/hooks/claude-delete-guard"
wr() { local out rc; out="$(payload "rm -rf /etc/zz" /tmp | "${WC}/hooks/claude-delete-guard" 2>&1)"; rc=$?; printf '%s\n%s' "${rc}" "${out}"; }
r="$(wr)"; is "163 A1 binary missing: denied (2)" "$(head -1 <<<"${r}")" 2
grep -q 'run make install' <<<"${r}"; is "163 A1 binary missing: says run make install" "$?" 0
printf '#!/bin/sh\necho "factory: REFUSED pin" >&2\nexit 3\n' >"${WC}/bin/factory"; chmod +x "${WC}/bin/factory"
r="$(wr)"; is "163 A1 pin mismatch (3): denied (2)" "$(head -1 <<<"${r}")" 2
grep -q 'exit 3.*run make install' <<<"${r}"; is "163 A1 pin mismatch: names the exit and make install" "$?" 0
printf '#!/bin/sh\nexit 1\n' >"${WC}/bin/factory"
r="$(wr)"; is "163 A1 exit 1: denied (2)" "$(head -1 <<<"${r}")" 2
printf '#!/bin/sh\nexit 0\n' >"${WC}/bin/factory"
r="$(wr)"; is "163 A1 the binary allows (0): allowed" "$(head -1 <<<"${r}")" 0
# Review attempt 1 F2: a binary older than the hook subcommand (0.1.0, every
# operator's before make install) prints usage and exits 2. That exit 2 is not
# the guard's deny: the wrapper denies with "run make install".
printf '#!/bin/sh\necho "usage: factory version | factory pin FACTORY_YAML | factory config <subcommand>" >&2\nexit 2\n' >"${WC}/bin/factory"
r="$(wr)"; is "163 F2 a 0.1.0-style binary (usage, exit 2): denied (2)" "$(head -1 <<<"${r}")" 2
grep -q 'run make install' <<<"${r}"; is "163 F2 a 0.1.0-style binary: says run make install" "$?" 0
printf '#!/bin/sh\nexit 2\n' >"${WC}/bin/factory"
r="$(wr)"; is "163 F2 exit 2 with no deny reason: denied (2)" "$(head -1 <<<"${r}")" 2
grep -q 'run make install' <<<"${r}"; is "163 F2 exit 2 with no deny reason: says run make install" "$?" 0
printf '#!/bin/sh\necho "warning: x" >&2\necho "delete-guard: denied: stub2" >&2\nexit 2\n' >"${WC}/bin/factory"
r="$(wr)"; is "163 F2 a deny line after another line: the guard's deny, no make install" "$(head -1 <<<"${r}")|$(grep -c 'denied: stub2' <<<"${r}")|$(grep -c 'make install' <<<"${r}")" "2|1|0"
printf '#!/bin/sh\necho "delete-guard: denied: stub" >&2\nexit 2\n' >"${WC}/bin/factory"
r="$(wr)"; is "163 A1 the binary denies (2): denied with its own message" "$(head -1 <<<"${r}")|$(grep -c 'denied: stub' <<<"${r}")" "2|1"

echo "claude-delete-guard: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
