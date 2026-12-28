#!/usr/bin/env bash
# Tests for #146: scripts/install-agent-profile.sh and
# scripts/rollback-agent-profile.sh, end to end on a home folder made here. HOME
# points into a temp folder for every call, so nothing touches the real one. `ps`
# is a shim that lists the real processes without the developer's own sessions,
# plus the case's fixture lines; one case uses the real ps with a live process
# named claude. Usage: scripts/tests/agent-profile.test.sh
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"; ROOT="$(cd "${HERE}/.." && pwd -P)"
I="${HERE}/install-agent-profile.sh"; RB="${HERE}/rollback-agent-profile.sh"
# Not under /var/folders: the sandbox install refuses a root there.
base="${TMPDIR:-/tmp}"; case "$(cd "${base}" && pwd -P)" in /var/folders*|/private/var/folders*) base=/tmp ;; esac
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T "${base}"
FXP=""
trap '[[ -n "${FXP}" ]] && kill "${FXP}" 2>/dev/null; rm -rf "${T}"' EXIT
unset CLAUDE_CONFIG_DIR CLAUDE_CODE_TMPDIR ZDOTDIR

pass=0; fail=0
is() { if [[ "$2" == "$3" ]]; then pass=$((pass+1)); echo "PASS $1"; else fail=$((fail+1)); echo "FAIL $1 (got '$2', want '$3')"; fi; }
has() { if grep -qF -- "$3" <<<"$2"; then pass=$((pass+1)); echo "PASS $1"; else fail=$((fail+1)); echo "FAIL $1 (no '$3' in: $2)"; fi; }

mkdir -p "${T}/notes/work" "${T}/notes/prompts" "${T}/notes/reports" "${T}/notes/.git" "${T}/app" "${T}/scratchroot" "${T}/usertmp" "${T}/bin"
cat >"${T}/config" <<EOF
FACTORY_HOME="${ROOT}"
FACTORY_REPOS=( "acme/app|${T}/notes/work|${T}/app" )
FACTORY_NOTES_REPO="${T}/notes"
FACTORY_PROMPTS="${T}/notes/prompts"
FACTORY_REPORTS="${T}/notes/reports"
FACTORY_SCRATCH_ROOT="${T}/scratchroot"
EOF
export FACTORY_CONFIG="${T}/config" CLAUDE_SANDBOX_USER_TEMP="${T}/usertmp"
REAL_PS="$(command -v ps)"; REAL_PATH="${PATH}"; export REAL_PS
cat >"${T}/bin/ps" <<'PS'
#!/bin/bash
[[ -z "${PS_FAIL:-}" ]] || exit 1
case "$*" in
  *pid=,comm=)    "${REAL_PS}" -axo pid=,comm= | awk '{ l = $0; sub(/ +$/, ""); n = split($0, a, "/"); m = split(a[n], b, " "); if (b[m] != "claude" && l !~ /\/claude\/versions\//) print l }'; printf '%b' "${PS_COMM:-}" ;;
  *pid=,command=) "${REAL_PS}" -axo pid=,command= | grep -v '@anthropic-ai/claude-code/'; printf '%b' "${PS_COMMAND:-}" ;;
  "-o stat= "*)   echo "${PS_STAT:-S+}" ;;
  "-o tty= "*)    echo "ttys009 " ;;
  "-o lstart= "*) echo "Sun Dec 27 10:00:00 2026   " ;;
esac
PS
chmod +x "${T}/bin/ps"
# claude, as the shell finds it. It says what it was given and starts nothing.
# shellcheck disable=SC2016  # the shim's text
printf '#!/bin/sh\necho "dir=$CLAUDE_CONFIG_DIR gh=$GH_CONFIG_DIR"\n' >"${T}/bin/claude"; chmod +x "${T}/bin/claude"
# Where there is no zsh (GitHub's Linux runners), a stand-in that reads the same
# startup files with bash. On macOS the real zsh runs.
if ! command -v zsh >/dev/null; then
  cat >"${T}/bin/zsh" <<'ZSH'
#!/bin/bash
# zsh -lic CODE
[[ "$1" == -lic ]] || exit 1
code="$2"; shopt -s expand_aliases
for f in .zshenv .zprofile .zshrc .zlogin; do [[ ! -f "${HOME}/${f}" ]] || . "${HOME}/${f}"; done
eval "${code}"
ZSH
  chmod +x "${T}/bin/zsh"
fi
export PATH="${T}/bin:${PATH}"
# Stops CMD and all it started after SECS, so a hang is a failed case and not a hung
# suite (exit 142).
bounded() { # SECS CMD...
  perl -e 'my $s = shift; my $p = fork(); if (!$p) { setpgrp(0, 0); exec @ARGV; exit 127 }
    $SIG{ALRM} = sub { kill "KILL", -$p; waitpid $p, 0; exit 142 }; alarm $s; waitpid $p, 0; exit($? & 127 ? 1 : $? >> 8)' "$@"
}

# A home as a person has it: a personal config with a permission, a hook and an env
# of its own; links, a session file, a file only its owner reads; an alias in .zshrc.
home() { # NAME -> H
  H="${T}/$1"; mkdir -p "${H}/.claude/sessions" "${H}/.claude/skills" "${H}/.claude/projects/p 1"
  echo '{"permissions":{"allow":["Bash(personal-only *)"]},"hooks":{"Stop":[{"hooks":[{"type":"command","command":"/p/speak"}]}]},"env":{"MINE":"1"}}' >"${H}/.claude/settings.json"
  echo 'secret' >"${H}/.claude/projects/p 1/s.jsonl"; chmod 600 "${H}/.claude/projects/p 1/s.jsonl"
  ln -s /nowhere/at/all "${H}/.claude/skills/dangling"
  echo '{"cwd":"/proj/other"}' >"${H}/.claude/sessions/4242.json"
  echo '{"oauthAccount":{}}' >"${H}/.claude.json"
  printf '%s\n' '# my shell' "export PATH=\"${T}/bin:\$PATH\"" "alias ll='ls -l'" "alias claude-agent='GH_CONFIG_DIR=\$HOME/.config/gh-agents claude'" 'export LAST=1' >"${H}/.zshrc"
}
snap() { ( cd "$1" && find . \( -type f -o -type l \) | LC_ALL=C sort | while IFS= read -r f; do if [[ -L "${f}" ]]; then echo "${f} -> $(readlink "${f}")"; else echo "${f} $(cksum <"${f}")"; fi; done ); }
run() { out="$(HOME="${H}" "$@" 2>&1)"; rc=$?; }
backup() { find "${H}" -maxdepth 1 -name 'claude-agent-backup-*' | head -1; }

# ---- a dry run changes nothing -----------------------------------------------------
home dry; snap "${H}" >"${T}/before"
PS_COMM='  4242 claude\n' run "${I}" --dry-run
is "dry run: exit 0, with a session open" "${rc}" 0
has "dry run: names the open session" "${out}" 'pid 4242'
has "dry run: says a real run would refuse" "${out}" 'A real run would refuse now'
has "dry run: prints the settings" "${out}" '"allowUnsandboxedCommands": false'
has "dry run: prints the new alias line" "${out}" "+ alias claude-agent='CLAUDE_CONFIG_DIR=\$HOME/.claude-agent GH_CONFIG_DIR=\$HOME/.config/gh-agents claude'"
has "dry run: names the backup folder" "${out}" 'claude-agent-backup-<date>-<time>'
is "dry run: nothing changed" "$(snap "${H}")" "$(cat "${T}/before")"

# ---- refused while Claude Code runs ------------------------------------------------
PS_COMM='  4242 claude\n' run "${I}"
is "a session runs: refused (1)" "${rc}" 1
has "a session runs: its pid" "${out}" 'pid 4242'
has "a session runs: its terminal" "${out}" 'ttys009'
has "a session runs: its folder" "${out}" '/proj/other'
PS_STAT=T PS_COMM='  4242 /opt/x y/claude\n' run "${I}"
is "a suspended session, by full path: refused (1)" "${rc}" 1
has "a suspended session: says how to end it" "${out}" 'fg'
PS_COMM='  77 /Users/x/.local/share/claude/versions/2.1.358\n' run "${I}"; is "a versioned binary: refused (1)" "${rc}" 1
has "a versioned binary: its pid" "${out}" 'pid 77'
PS_COMMAND='  78 node /lib/node_modules/@anthropic-ai/claude-code/cli.js\n' run "${I}"; is "the npm package: refused (1)" "${rc}" 1
PS_COMMAND='  79 node /opt/bin/claude --resume\n' run "${I}"; is "node with claude as its script: refused (1)" "${rc}" 1
PS_COMM='  80 /x/claude.exe\n' run "${I}"; is "claude.exe: refused (1)" "${rc}" 1
PS_COMM='  4242 claude\n  4243 claude\n' run "${I}"; is "two sessions: both named" "$(grep -c 'pid 424[23]' <<<"${out}")" 2
PS_FAIL=1 run "${I}"; is "ps fails: refused (1)" "${rc}" 1
has "ps fails: says why" "${out}" "can't be read"
named_claude() { # PID: ps reports the exact name claude within 3 s (a path may hold the word too)
  local c
  for _ in $(seq 30); do
    c="$("${REAL_PS}" -o comm= -p "$1")" || return 1
    c="${c%"${c##*[! ]}"}"; [[ "${c##*/}" == claude ]] && return 0
    sleep 0.1
  done
  return 1
}
PATH="${REAL_PATH}" bash -c 'exec -a claude sleep 60' >/dev/null 2>&1 & FXP=$!
if ! named_claude "${FXP}"; then   # Linux reports the file's name, not argv0
  kill "${FXP}" 2>/dev/null; cp "$(command -v sleep)" "${T}/claude"; "${T}/claude" 60 >/dev/null 2>&1 & FXP=$!
  named_claude "${FXP}" || echo "no process named claude could be made: the next cases fail"
fi
out="$(HOME="${H}" PATH="${REAL_PATH}" "${I}" 2>&1)"; rc=$?
is "the real ps, a live process named claude: refused (1)" "${rc}" 1
has "the real ps: its pid" "${out}" "pid ${FXP}"
kill "${FXP}" 2>/dev/null; wait "${FXP}" 2>/dev/null; FXP=""
is "every refusal: nothing changed" "$(snap "${H}")" "$(cat "${T}/before")"

# ---- the install -------------------------------------------------------------------
home inst; snap "${H}/.claude" >"${T}/personal"; cp "${H}/.zshrc" "${T}/rc"; chmod 640 "${H}/.zshrc"
PS_COMM='  50 claude-helper\n  51 /Applications/Claude.app/Contents/MacOS/Claude\n' run "${I}"
is "install: exit 0 (a helper and the desktop app don't count)" "${rc}" 0
B="$(backup)"; P="${H}/.claude-agent"; S="${P}/settings.json"
has "install: prints the backup path" "${out}" "Backup complete and checked: ${B}"
has "install: prints the rollback command" "${out}" "rollback-agent-profile.sh ${B}"
is "the backup is printed before the install is" "$(grep -n 'Backup complete\|^Installed' <<<"${out}" | cut -d: -f2 | cut -c1-9 | tr '\n' ' ')" 'Backup co Installed '
is "the personal config is as it was" "$(snap "${H}/.claude")" "$(cat "${T}/personal")"
is "the backup holds ~/.claude" "$(snap "${B}/claude")" "$(cat "${T}/personal")"
cmp -s "${B}/claude.json" "${H}/.claude.json"; is "the backup holds .claude.json" "$?" 0
cmp -s "${B}/zshrc" "${T}/rc"; is "the backup holds .zshrc as it was" "$?" 0
is "only the owner can open the backup" "$(find "${B}" -maxdepth 0 -perm 700 | wc -l | tr -d ' ')" 1
is "the profile's settings hold five keys, none about memory" "$(jq -c keys "${S}")" '["autoMode","env","hooks","permissions","sandbox"]'
is "285: telemetry and error reports are off, and nothing else is set" "$(jq -cS .env "${S}")" '{"DISABLE_ERROR_REPORTING":"1","DISABLE_TELEMETRY":"1"}'
# Attempt 3, point 4: the maintainer's two auto mode rules, after Claude Code's own.
is "auto mode: only soft_deny is set" "$(jq -c '.autoMode | keys' "${S}")" '["soft_deny"]'
# shellcheck disable=SC2016  # Claude Code's own name for its rules
is "auto mode: Claude Code's own rules stay" "$(jq -r '.autoMode.soft_deny[0]' "${S}")" '$defaults'
is "auto mode: the cluster rule" "$(jq '[.autoMode.soft_deny[]? | select(startswith("Bash(gcloud container clusters delete:*) ") and contains("messaging"))] | length' "${S}")" 1
is "auto mode: the namespace rule" "$(jq '[.autoMode.soft_deny[]? | select(startswith("Bash(kubectl delete namespace:*) ") and contains("messaging"))] | length' "${S}")" 1
is "only the factory's hooks" "$(jq -c '[.hooks[][].hooks[].command]' "${S}")" "[\"${ROOT}/hooks/claude-delete-guard\",\"${ROOT}/hooks/claude-session-tmpdir\"]"
is "a personal-only permission isn't there" "$(grep -c 'personal-only' "${S}")" 0
is "every allow rule is a read or a script of this clone" "$(jq --arg r "${ROOT}" '[.permissions.allow[] | select((startswith("Bash(" + $r + "/scripts/") or . == "Read(/" + $r + "/**)") | not)] | length' "${S}")" 0
is "each allowed script exists" "$(jq -r '.permissions.allow[] | select(startswith("Bash(")) | ltrimstr("Bash(") | rtrimstr(")") | rtrimstr(" *")' "${S}" | while IFS= read -r f; do [[ -x "${f}" ]] || echo "${f}"; done)" ""
is "no WebFetch rule, no CLAUDE_CODE_TMPDIR" "$(grep -c 'WebFetch\|CLAUDE_CODE_TMPDIR' "${S}")" 0
is "the skills are linked" "$(readlink "${P}/skills/factory-run") $(readlink "${P}/skills/factory-new")" "${ROOT}/skills/factory-run ${ROOT}/skills/factory-new"
has "check.sandbox=ok" "${out}" 'check.sandbox=ok'
has "check.delete_guard=ok" "${out}" 'check.delete_guard=ok'
is ".zshrc: one line differs" "$(diff "${T}/rc" "${H}/.zshrc" | grep -c '^>')" 1
is ".zshrc keeps its mode" "$(find "${H}/.zshrc" -perm 640 | wc -l | tr -d ' ')" 1
# What the alias does, in a shell: claude gets the profile, and the rest of the line.
is "claude-agent runs claude with the profile" "$(HOME="${H}" bash -c "shopt -s expand_aliases; . '${H}/.zshrc'; eval claude-agent")" "dir=${P} gh=${H}/.config/gh-agents"

# The hooks, run as the profile names them.
g="$(jq -r '.hooks.PreToolUse[0].hooks[0].command' "${S}")"
# A planted delete, handled as Claude Code does: only exit 2 stops the command, and
# any other exit runs it. The payload is a file: with a pipe, jq's own exit 2 on a
# closed pipe could pass for a denial (C1).
as_claude() { # GUARD COMMAND FOLDER
  local r
  jq -n --arg c "$2" --arg d "$3" '{session_id:"s-1",cwd:$d,tool_name:"Bash",tool_input:{command:$c}}' >"${T}/payload" || return 99
  HOME="${H}" sh -c "$1" <"${T}/payload" >/dev/null 2>"${T}/guard-err"; r=$?
  [[ ${r} -eq 2 ]] || ( cd "$3" && sh -c "$2" )
  return "${r}"
}
plant() { mkdir -p "$1"; echo keep >"$1/file"; }
plant "${T}/planted/work"; as_claude "${g}" "rm -rf ${T}/planted/work" "${T}/planted"; is "a planted delete outside the roots: denied (2)" "$?" 2
is "a planted delete outside the roots: the file is still there" "$(cat "${T}/planted/work/file" 2>/dev/null)" keep
is "a planted delete outside the roots: the guard gives its reason" "$(grep -c '^delete-guard: denied: ' "${T}/guard-err")" 1
SCR="${T}/scratchroot/p/s-1/scratchpad"; plant "${SCR}/old"; as_claude "${g}" "rm -rf ${SCR}/old" "${SCR}"; is "a planted delete in the session's scratch: allowed (0)" "$?" 0
is "a planted delete in the session's scratch: it ran" "$([[ -e "${SCR}/old" ]] && echo there || echo gone)" gone
printf '#!/bin/sh\nexec <&-\nexit 0\n' >"${T}/bin/broken-guard"; chmod +x "${T}/bin/broken-guard"
( trap '' PIPE; as_claude "${T}/bin/broken-guard" "rm -rf ${T}/planted/work" "${T}/planted" ); is "a broken guard, SIGPIPE ignored as on GitHub's runners: not read as a denial" "$?" 0
is "a broken guard: this test sees the planted file go" "$([[ -e "${T}/planted/work" ]] && echo there || echo gone)" gone
: >"${T}/envf"; jq -n '{session_id:"s-1",cwd:"/p",source:"startup"}' | HOME="${H}" CLAUDE_ENV_FILE="${T}/envf" "$(jq -r '.hooks.SessionStart[0].hooks[0].command' "${S}")"
has "the profile's TMPDIR hook writes the session's folder" "$(cat "${T}/envf")" "TMPDIR=${T}/scratchroot/"

# Review 1 F11: CLAUDE_SETTINGS_FILE in the shell doesn't reach the checks.
out="$(HOME="${H}" CLAUDE_SETTINGS_FILE="${T}/config" "${I}" --dry-run 2>&1)"; rc=$?; is "CLAUDE_SETTINGS_FILE in the shell: ignored" "${rc}" 0

# ---- a second install --------------------------------------------------------------
echo '{"account":"agent"}' >"${P}/.claude.json"; jq '.env = {"CLAUDE_CODE_TMPDIR":"/x"} | .permissions.allow += ["WebFetch(domain:x.org)"]' "${S}" >"${T}/loose"; cp "${T}/loose" "${S}"
run "${I}" --dry-run; has "dry run over a loosened profile: shows what goes" "${out}" '-      "WebFetch(domain:x.org)"'
sleep 1; run "${I}"; is "a second install: exit 0" "${rc}" 0
is "a second install: the loosened settings are replaced" "$(jq -c '[(.env | has("CLAUDE_CODE_TMPDIR")), ([.permissions.allow[] | select(startswith("WebFetch"))] | length)]' "${S}")" '[false,0]'
is "a second install: the sign-in stays" "$(cat "${P}/.claude.json")" '{"account":"agent"}'
is "a second install: the alias is there once" "$(grep -c 'CLAUDE_CONFIG_DIR' "${H}/.zshrc")" 1
B2="$(find "${H}" -maxdepth 1 -name 'claude-agent-backup-*' | LC_ALL=C sort | tail -1)"
cmp -s "${B2}/claude-agent/settings.json" "${T}/loose"; is "a second install: the earlier profile is in its backup" "$?" 0

# ---- the rollback ------------------------------------------------------------------
echo 'export AFTER=1' >>"${H}/.zshrc"; snap "${H}" >"${T}/before"
run "${RB}" "${B}" --dry-run; is "rollback, dry run: exit 0" "${rc}" 0
is "rollback, dry run: nothing changed" "$(snap "${H}")" "$(cat "${T}/before")"
PS_COMM='  4242 claude\n' run "${RB}" "${B}"; is "rollback while a session runs: refused (1)" "${rc}" 1
has "rollback while a session runs: names it" "${out}" 'pid 4242'
is "rollback refused: nothing changed" "$(snap "${H}")" "$(cat "${T}/before")"
run "${RB}" "${B2}"; is "rollback of the second install: exit 0" "${rc}" 0
cmp -s "${S}" "${T}/loose"; is "rollback of the second install: the earlier profile is back" "$?" 0
sleep 1; run "${RB}" "${B}"; is "rollback of the first install: exit 0" "${rc}" 0
is "rollback: the profile is gone from home" "$([[ -e "${P}" ]] && echo there || echo gone)" gone
is "rollback: the profile is kept in the backup" "$(find "${B}" -path '*replaced-*/claude-agent/.claude.json' | wc -l | tr -d ' ')" 1
is "rollback: .zshrc is as it was, with the later edit" "$(cat "${H}/.zshrc")" "$(cat "${T}/rc"; echo 'export AFTER=1')"
is "rollback: ~/.claude is untouched" "$(snap "${H}/.claude")" "$(cat "${T}/personal")"
echo '{"broken' >"${H}/.claude/settings.json"; sleep 1
run "${RB}" "${B}" --personal-too; is "rollback --personal-too: exit 0" "${rc}" 0
is "rollback --personal-too: ~/.claude is the backup's" "$(snap "${H}/.claude")" "$(cat "${T}/personal")"
is "rollback --personal-too: the one it replaced is kept" "$(cat "${B}"/replaced-*/claude/settings.json)" '{"broken'
is "rollback leaves the backup whole" "$(snap "${B}/claude")" "$(cat "${T}/personal")"
snap "${H}" >"${T}/before"
mkdir "${T}/nob"; run "${RB}" "${T}/nob"; is "a folder that isn't a backup: refused (1)" "${rc}" 1
cp -R "${B}" "${T}/partial"; rm "${T}/partial/backup.json"; run "${RB}" "${T}/partial"; is "a backup cut short: refused (1)" "${rc}" 1
H0="${H}"; home elsewhere; run "${RB}" "${B}"; is "another home's backup: refused (1)" "${rc}" 1; H="${H0}"
run "${RB}"; is "rollback with no folder: usage (2)" "${rc}" 2
is "refused rollbacks: nothing changed" "$(snap "${H}")" "$(cat "${T}/before")"

# ---- refusals of the install, each with nothing changed ----------------------------
home ref
refused() { # NAME TEXT [VAR=value...]
  local n="$1" t="$2" b; shift 2; b="$(snap "${H}")"
  out="$(env HOME="${H}" "$@" "${CMD:-${I}}" 2>&1)"; rc=$?
  is "${n}: refused (1)" "${rc}" 1; has "${n}: says why" "${out}" "${t}"; is "${n}: nothing changed" "$(snap "${H}")" "${b}"
}
refused "CLAUDE_CODE_TMPDIR in the shell" 'CLAUDE_CODE_TMPDIR' CLAUDE_CODE_TMPDIR=/x
refused "CLAUDE_CONFIG_DIR in the shell" 'CLAUDE_CONFIG_DIR' CLAUDE_CONFIG_DIR=/x
sed "s#^FACTORY_HOME=.*#FACTORY_HOME=\"${T}/app\"#" "${T}/config" >"${T}/cfg2"
refused "another clone" 'FACTORY_HOME' FACTORY_CONFIG="${T}/cfg2"
refused "no local config" 'config' FACTORY_CONFIG="${T}/none"
cp "${H}/.zshrc" "${T}/rc"
echo 'export CLAUDE_CODE_TMPDIR=/x' >>"${H}/.zshrc"; refused "CLAUDE_CODE_TMPDIR in .zshrc" 'CLAUDE_CODE_TMPDIR'
grep -v claude-agent "${T}/rc" >"${H}/.zshrc"; refused "no alias" 'claude-agent'
{ cat "${T}/rc"; echo "alias claude-agent='claude'"; } >"${H}/.zshrc"; refused "two aliases" '2 lines'
echo 'alias claude-agent=claude' >"${H}/.zshrc"; refused "an alias with no quotes" 'quotes'
echo "alias claude-agent='CLAUDE_CONFIG_DIR=/other claude'" >"${H}/.zshrc"; refused "an alias with another config folder" '/other'
# Review 1 F3: the variable must reach claude, so the alias is assignments, then claude.
while IFS= read -r a; do
  printf '%s\n' "${a}" >"${H}/.zshrc"; refused "alias ${a#alias claude-agent=}" 'one command'
done <<'ALIASES'
alias claude-agent='cd /work && claude'
alias claude-agent='export GH_CONFIG_DIR=/x; claude'
alias claude-agent='CLAUDE_CONFIG_DIR=$HOME/.claude-agent CLAUDE_CONFIG_DIR=/other claude'
alias claude-agent='CLAUDE_CONFIG_DIR=$HOME/.claude-agent cd /work && claude'
alias claude-agent='X=$(date) claude'
alias claude-agent='claude' other='x'
alias claude-agent='claude
alias claude-agent='env X=1 claude'
ALIASES
# Review 1 F1 and F2: a link where a folder is expected.
cp "${T}/rc" "${H}/.zshrc"
mkdir "${T}/away"; echo '{"mine":"earlier"}' >"${T}/away/settings.json"
ln -s "${T}/away" "${H}/.claude-agent"; refused "the profile is a link" '.claude-agent is a link'; mv "${H}/.claude-agent" "${T}/l1"
is "the profile is a link: what it points to is as it was" "$(cat "${T}/away/settings.json")" '{"mine":"earlier"}'
ln -s "${H}/.claude" "${H}/.claude-agent"; refused "the profile is a link to the personal folder" 'is a link'; mv "${H}/.claude-agent" "${T}/l2"
mkdir "${H}/.claude-agent"; ln -s "${H}/.claude/skills" "${H}/.claude-agent/skills"; refused "the profile's skills is a link" 'skills is a link'; mv "${H}/.claude-agent" "${T}/l3"
mkdir -p "${H}/.claude-agent/skills/factory-run"; refused "a real folder where a skill's link goes" "skills/factory-run isn't a link"; mv "${H}/.claude-agent" "${T}/l4"
mv "${H}/.claude" "${H}/real"; ln -s "${H}/real" "${H}/.claude"; refused "the personal folder is a link" '.claude is a link'
mv "${H}/.claude" "${T}/l5"; ln -s real "${H}/.claude"; ( cd "${H}/real" && HOME="${H}" "${I}" >"${T}/o" 2>&1 ); is "a relative link, run from inside it: refused (1)" "$?" 1
mv "${H}/.claude" "${T}/l6"; mv "${H}/real" "${H}/.claude"
mv "${H}/.claude.json" "${T}/cj"; ln -s "${T}/cj" "${H}/.claude.json"; refused ".claude.json is a link" '.claude.json is a link'; mv "${H}/.claude.json" "${T}/l7"; mv "${T}/cj" "${H}/.claude.json"
# Review 1 F4: a broad write root, however it is spelled.
for x in "//" "${H}/missing/.." "${H}/./" "/"; do
  sed "s#^FACTORY_PROMPTS=.*#FACTORY_PROMPTS=\"${x}\"#" "${T}/config" >"${T}/cfg4"; refused "FACTORY_PROMPTS=${x#"${T}"}" 'too broad' FACTORY_CONFIG="${T}/cfg4"
done
# Attempt 3, point 2 (review 2 N2): a relative path in the local config is refused by
# name, and nothing hangs on it.
for kv in 'FACTORY_PROMPTS=prompts' 'FACTORY_REPORTS=notes/reports' 'FACTORY_NOTES_REPO=notes' 'FACTORY_PROMPTS=~/notes/prompts'; do
  { grep -v "^${kv%%=*}=" "${T}/config"; printf '%s="%s"\n' "${kv%%=*}" "${kv#*=}"; } >"${T}/cfg6"
  b="$(snap "${H}")"; out="$(HOME="${H}" FACTORY_CONFIG="${T}/cfg6" bounded 8 "${I}" --dry-run 2>&1)"; rc=$?
  is "${kv}: the dry run refuses (1)" "${rc}" 1; has "${kv}: named" "${out}" "${kv%%=*} (${kv#*=}) is not an absolute path"
  out="$(HOME="${H}" FACTORY_CONFIG="${T}/cfg6" bounded 8 "${I}" 2>&1)"; rc=$?
  is "${kv}: refused (1)" "${rc}" 1; is "${kv}: nothing changed" "$(snap "${H}")" "${b}"
done
cp "${T}/rc" "${H}/.zshrc"
# A clone whose profile/settings.json was loosened.
FC="${T}/clone"; mkdir "${FC}"; cp -R "${ROOT}/scripts" "${ROOT}/hooks" "${ROOT}/bin" "${ROOT}/skills" "${ROOT}/profile" "${ROOT}/factory.yaml" "${FC}/"; FC="$(cd "${FC}" && pwd -P)"
sed "s#^FACTORY_HOME=.*#FACTORY_HOME=\"${FC}\"#" "${T}/config" >"${T}/cfg3"; CMD="${FC}/scripts/install-agent-profile.sh"
loosen() { jq "$1" "${ROOT}/profile/settings.json" >"${FC}/profile/settings.json"; }
loosen '.env = {"CLAUDE_CODE_TMPDIR": "/x"}'; refused "a profile with CLAUDE_CODE_TMPDIR" 'CLAUDE_CODE_TMPDIR' FACTORY_CONFIG="${T}/cfg3"
loosen '.env.ANTHROPIC_BASE_URL = "https://x.org"'; refused "285: a profile with another variable" 'its env may hold only' FACTORY_CONFIG="${T}/cfg3"
loosen 'del(.env)'; refused "285: a profile with telemetry on" 'its env may hold only' FACTORY_CONFIG="${T}/cfg3"
loosen '.permissions.allow += ["WebFetch(domain:x.org)"]'; refused "a profile with a WebFetch rule" 'WebFetch' FACTORY_CONFIG="${T}/cfg3"
loosen '.permissions.allow += ["WebFetch"]'; refused "a profile with a bare WebFetch rule" 'WebFetch' FACTORY_CONFIG="${T}/cfg3"
# shellcheck disable=SC2016
loosen '.autoMode.soft_deny -= ["$defaults"]'
# shellcheck disable=SC2016
refused "a profile whose auto mode rules drop Claude Code's own" '$defaults' FACTORY_CONFIG="${T}/cfg3"
loosen '.autoMode.allow = ["Bash(rm *)"]'; refused "a profile with an auto mode allow rule" 'autoMode' FACTORY_CONFIG="${T}/cfg3"
loosen '.autoMemoryDirectory = "/x"'; refused "a profile with a memory folder" 'autoMemoryDirectory' FACTORY_CONFIG="${T}/cfg3"
loosen '.enabledPlugins = {}'; refused "a profile with another key" 'enabledPlugins' FACTORY_CONFIG="${T}/cfg3"
echo '{' >"${FC}/profile/settings.json"; refused "a profile that isn't JSON" 'profile/settings.json' FACTORY_CONFIG="${T}/cfg3"
rm "${FC}/profile/settings.json"; refused "no profile/settings.json" 'profile/settings.json' FACTORY_CONFIG="${T}/cfg3"
loosen .
# Review 1 F5: a clone path with a space, where the hooks' commands can't run.
SC="${T}/my clone"; cp -R "${FC}" "${SC}"; SC="$(cd "${SC}" && pwd -P)"; sed "s#^FACTORY_HOME=.*#FACTORY_HOME=\"${SC}\"#" "${T}/config" >"${T}/cfg5"
CMD="${SC}/scripts/install-agent-profile.sh"; refused "a clone path with a space" "${SC}" FACTORY_CONFIG="${T}/cfg5"
# The guard is run once, as Claude Code runs it, before anything changes.
CMD="${FC}/scripts/install-agent-profile.sh"; mv "${FC}/hooks/claude-delete-guard" "${T}/g"; printf '#!/bin/sh\nexit 0\n' >"${FC}/hooks/claude-delete-guard"; chmod +x "${FC}/hooks/claude-delete-guard"
refused "a guard that lets a delete through" "guard" FACTORY_CONFIG="${T}/cfg3"
# Attempt 3, point 3 (C1): a guard that exits without reading is refused also where
# the shell ignores SIGPIPE, as on GitHub's runners. jq is slowed down there, so that
# a guard fed by a pipe is always gone before jq writes.
stub() { printf '#!/bin/sh\n%s\n' "$1" >"${FC}/hooks/claude-delete-guard"; }
REAL_JQ="$(command -v jq)"; printf '#!/bin/bash\ncase "$*" in *tool_input*) sleep 0.5 ;; esac\nexec "%s" "$@"\n' "${REAL_JQ}" >"${T}/bin/jq"; chmod +x "${T}/bin/jq"
stub 'exec <&-; exit 0'; trap '' PIPE; refused "a guard that never reads, SIGPIPE ignored" "guard" FACTORY_CONFIG="${T}/cfg3"; trap - PIPE
rm "${T}/bin/jq"
stub 'cat >/dev/null; exit 2'; refused "a guard that exits 2 with no reason" "guard" FACTORY_CONFIG="${T}/cfg3"
stub 'cat >/dev/null; echo "delete-guard: denied: the factory binary failed" >&2; exit 2'; refused "a guard that denies everything" "harmless" FACTORY_CONFIG="${T}/cfg3"
rm "${FC}/hooks/claude-delete-guard"; mv "${T}/g" "${FC}/hooks/claude-delete-guard"; CMD="${I}"
# K3: a copy that comes out wrong, or a session that starts during it, stops the install.
# shellcheck disable=SC2016  # the shim's text
printf '#!/bin/bash\n/bin/cp "$@"; r=$?; d="${@: -1}"; [[ -d "$d" ]] && echo x >>"$d/settings.json"; exit $r\n' >"${T}/bin/cp"; chmod +x "${T}/bin/cp"
run "${I}"; is "a copy that differs: refused (1)" "${rc}" 1; has "a copy that differs: says so" "${out}" 'differs'
[[ ! -e "${H}/.claude-agent" ]] && cmp -s "${H}/.zshrc" "${T}/rc"; is "a copy that differs: nothing changed" "$?" 0
printf '#!/bin/bash\n: >"%s/started"; exec /bin/cp "$@"\n' "${T}" >"${T}/bin/cp"
mv "${T}/bin/ps" "${T}/bin/ps0"; printf '#!/bin/bash\n[[ -e "%s/started" ]] && export PS_COMM="  4242 claude\\n"\nexec "%s/bin/ps0" "$@"\n' "${T}" "${T}" >"${T}/bin/ps"; chmod +x "${T}/bin/ps"
sleep 1; run "${I}"; is "a session that starts during the copy: refused (1)" "${rc}" 1; has "a session that starts during the copy: named" "${out}" 'pid 4242'
[[ ! -e "${H}/.claude-agent" ]] && cmp -s "${H}/.zshrc" "${T}/rc"; is "a session that starts during the copy: nothing changed" "$?" 0
rm "${T}/bin/cp"; mv "${T}/bin/ps0" "${T}/bin/ps"
# A step that fails after the backup says how to undo it.
printf '#!/bin/bash\nexit 1\n' >"${T}/bin/ln"; chmod +x "${T}/bin/ln"
sleep 1; run "${I}"; is "a link that fails: exit 1" "${rc}" 1; has "a link that fails: gives the rollback" "${out}" 'Undo it with'
cmp -s "${H}/.zshrc" "${T}/rc"; is "a link that fails: the alias isn't changed after it" "$?" 0
rm "${T}/bin/ln"
run "${I}" --wat; is "an unknown argument: usage (2)" "${rc}" 2
# .zshrc through a link (dotfiles), with no newline at its end.
home link; mkdir "${H}/dot"; mv "${H}/.zshrc" "${H}/dot/zshrc"; ln -s dot/zshrc "${H}/.zshrc"
run "${I}"; is "a linked .zshrc: exit 0" "${rc}" 0
[[ -L "${H}/.zshrc" ]] && grep -q 'CLAUDE_CONFIG_DIR' "${H}/dot/zshrc"; is "a linked .zshrc: still a link, its file edited" "$?" 0

# ---- "Installed" only when a new login shell gets the profile ------------------------
# Attempt 3, point 1 (review 2 N1). LINES are added to the end of .zshrc.
k=0
e2e() { # NAME WANT(0|1) TEXT LINES [FILE]
  k=$((k+1)); home "e2e${k}"; printf '%s\n' "$4" >>"${H}/${5:-.zshrc}"
  run bounded 45 "${I}"; is "new shell, $1: exit $2" "${rc}" "$2"
  is "new shell, $1: says Installed" "$(grep -c '^Installed' <<<"${out}")" "$((1 - $2))"; has "new shell, $1: says what it found" "${out}" "$3"
  [[ "$2" == 0 ]] || has "new shell, $1: gives the rollback" "${out}" 'Undo it with'
}
e2e "a claude alias that changes folder" 1 "cd / && claude" "alias claude='cd / && claude'"
e2e "a claude alias with its own config folder" 1 "CLAUDE_CONFIG_DIR=/other" "alias claude='CLAUDE_CONFIG_DIR=/other claude'"
e2e "a claude function with its own config folder" 1 "CLAUDE_CONFIG_DIR=/other" 'claude() { CLAUDE_CONFIG_DIR=/other command claude "$@"; }'
has "new shell, a claude function: named" "${out}" "claude is a"
e2e "claude-agent defined again beside another alias" 1 "without CLAUDE_CONFIG_DIR" "alias ll='ls' claude-agent='claude'"
e2e "claude-agent defined again with --" 1 "without CLAUDE_CONFIG_DIR" "alias -- claude-agent='claude'"
e2e "claude-agent defined again with builtin" 1 "without CLAUDE_CONFIG_DIR" "builtin alias claude-agent='claude'"
e2e "claude-agent removed" 1 "didn't run claude" "unalias claude-agent"
e2e "claude is another program" 1 "didn't run claude" "alias claude='echo'"
e2e "a flag that leaves the profile's settings out" 1 "--setting-sources" "alias claude='claude --setting-sources project'"
e2e "a flag with other settings" 1 "--settings" "alias claude='claude --settings=/x.json'"
e2e "a second claude after the first" 1 "2 times" 'claude() { command claude "$@"; CLAUDE_CONFIG_DIR=/other command claude "$@"; }'
e2e "CLAUDE_CODE_TMPDIR from .zprofile" 1 "CLAUDE_CODE_TMPDIR" "export CLAUDE_CODE_TMPDIR=/x" .zprofile
e2e "a startup file that never ends" 1 "didn't finish" "sleep 300"
e2e "a startup file that exits" 1 "didn't run claude" "exit 0"
e2e "a plain claude alias" 0 "check.claude_agent=ok" "alias claude='claude --model opus'"
e2e "a claude function that passes everything on" 0 "check.claude_agent=ok" 'claude() { command claude "$@"; }'
e2e "a startup file that prints" 0 "check.claude_agent=ok" "echo hello; echo oops >&2"
home e2enone; sed 's/^export PATH=.*/export PATH=\/usr\/bin:\/bin/' "${H}/.zshrc" >"${T}/rc2"; cp "${T}/rc2" "${H}/.zshrc"
run bounded 45 "${I}"; is "new shell, no claude on its PATH: exit 1" "${rc}" 1; has "new shell, no claude on its PATH: says so" "${out}" "no claude program on its PATH"

echo "agent-profile: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
