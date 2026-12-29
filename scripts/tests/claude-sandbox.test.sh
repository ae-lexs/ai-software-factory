#!/usr/bin/env bash
# Tests for #51: scripts/claude-sandbox.sh (install, status), which turns on
# Claude Code's sandbox in the user settings with the factory's write scope, and
# hooks/claude-session-tmpdir, the SessionStart hook that points TMPDIR at the
# session's own scratch directory (spec A8, A9). Everything runs on fixture
# settings, config and payloads under a temp dir, with HOME pointed into it;
# nothing touches the real user settings. Usage: scripts/tests/claude-sandbox.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
I="${HERE}/claude-sandbox.sh"
H="${HERE}/../hooks/claude-session-tmpdir"
# Not under /var/folders: install refuses a root there (the temp deny and the
# Edit deny cover it; review attempt 1 F1), and the fixture's roots live here.
base="${TMPDIR:-/tmp}"; case "$(cd "${base}" && pwd -P)" in /var/folders*|/private/var/folders*) base=/tmp ;; esac
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T "${base}"
FXP=""   # a live fixture `claude` process (#70 review F2), stopped on exit
trap '[[ -n "${FXP}" ]] && kill "${FXP}" 2>/dev/null; rm -rf "${T}"' EXIT

# The fixture world: a notes repo with a work root, prompts and reports; a clone;
# a scratch root; an extra delete root; a "per-user temp" folder to deny.
N="${T}/notes"; C="${T}/app"; SR="${T}/scratchroot"; X1="${T}/extra1"; X2="${T}/extra2"; UT="${T}/usertmp"
mkdir -p "${N}/work" "${N}/prompts" "${N}/reports" "${N}/.git" "${C}" "${SR}" "${X1}" "${X2}" "${UT}" "${T}/home"
cat >"${T}/config" <<EOF
FACTORY_REPOS=( "acme/app|${N}/work|${C}" )
FACTORY_NOTES_REPO="${N}"
FACTORY_PROMPTS="${N}/prompts"
FACTORY_REPORTS="${N}/reports"
FACTORY_SCRATCH_ROOT="${SR}"
FACTORY_DELETE_ROOTS="${X1}:${X2}"
EOF
export FACTORY_CONFIG="${T}/config" HOME="${T}/home" CLAUDE_SANDBOX_USER_TEMP="${UT}"
printf '1 0 /sbin/launchd\n50 1 claude\n100 50 bash\n' >"${T}/ps-in3"   # factory#134: inside a session
# #70: the install looks for other Claude Code sessions in a process list
# (`pid ppid comm` lines) and walks up from its own pid to find the session it
# runs in. The fixture list stands in for `ps`, so the developer's own live
# sessions never reach these tests. Default world: a plain terminal (pid 100 under
# a shell), no claude process anywhere.
cat >"${T}/ps" <<'PS'
#!/bin/sh
cat "${PSF}"
PS
chmod +x "${T}/ps"
printf '1 0 /sbin/launchd\n90 1 -zsh\n100 90 bash\n' >"${T}/ps-plain"
SD="${T}/home/.claude/sessions"; mkdir -p "${SD}"
export CLAUDE_SANDBOX_PS="${T}/ps" PSF="${T}/ps-plain" CLAUDE_SANDBOX_START_PID=100 CLAUDE_SANDBOX_SESSIONS_DIR="${SD}"

pass=0; fail=0
is() { if [[ "$2" == "$3" ]]; then pass=$((pass+1)); echo "PASS $1"; else fail=$((fail+1)); echo "FAIL $1 (got '$2', want '$3')"; fi; }

# ---- A8: scripts/claude-sandbox.sh ----------------------------------------------
SF="${T}/settings.json"
echo '{"model":"x","hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"/f/hooks/claude-delete-guard"}]}]},"permissions":{"deny":["Bash(curl *)"]},"sandbox":{"allowUnsandboxedCommands":true,"filesystem":{"allowWrite":["/keep/me"]}}}' >"${SF}"
st() { CLAUDE_SETTINGS_FILE="$1" "${I}" status 2>/dev/null; }
st "${SF}" | grep -q '^check.sandbox=WARN'; is "status before install: WARN" "$?" 0
CLAUDE_SETTINGS_FILE="${SF}" "${I}" install >/dev/null 2>&1; is "install: exit 0" "$?" 0
j() { jq -c "$1" "${SF}"; }
is "sandbox.enabled true"                 "$(j '.sandbox.enabled')" true
is "sandbox.failIfUnavailable true"       "$(j '.sandbox.failIfUnavailable')" true
is "allowUnsandboxedCommands set false (was true)" "$(j '.sandbox.allowUnsandboxedCommands')" false
is "docker excluded"                      "$(j '[.sandbox.excludedCommands[] | select(. == "docker *")] | length')" 1
for r in "${N}/work" "${C}" "${N}/prompts" "${N}/reports" "${SR}" "${X1}" "${X2}"; do
  is "allowWrite holds ${r#"${T}"/}" "$(jq --arg r "${r}" '[.sandbox.filesystem.allowWrite[] | select(. == $r)] | length' "${SF}")" 1
done
is "allowWrite keeps an existing entry"   "$(j '[.sandbox.filesystem.allowWrite[] | select(. == "/keep/me")] | length')" 1
is "the notes repo itself is not in allowWrite" "$(jq --arg r "${N}" '[.sandbox.filesystem.allowWrite[] | select(. == $r)] | length' "${SF}")" 0
is "denyWrite holds the per-user temp folder" "$(jq --arg r "${UT}" '[.sandbox.filesystem.denyWrite[] | select(. == $r)] | length' "${SF}")" 1
is "the scratch root is never denied"     "$(jq --arg r "${SR}" '[.sandbox.filesystem.denyWrite[] | select(. == $r)] | length' "${SF}")" 0
is "github.com allowed"                   "$(j '[.sandbox.network.allowedDomains[] | select(. == "github.com")] | length')" 1
is "a Docker registry allowed"            "$(j '[.sandbox.network.allowedDomains[] | select(. == "registry-1.docker.io")] | length')" 1
is "Edit deny on the per-user temp folders" "$(j '[.permissions.deny[] | select(. == "Edit(//var/folders/**)" or . == "Edit(//private/var/folders/**)")] | length')" 2
is "existing deny rule kept"              "$(j '[.permissions.deny[] | select(. == "Bash(curl *)")] | length')" 1
is "SessionStart hook installed"          "$(j '[.hooks.SessionStart[].hooks[] | select(.command | endswith("/hooks/claude-session-tmpdir"))] | length')" 1
is "the deletion guard entry kept"        "$(j '[.hooks.PreToolUse[].hooks[] | select(.command | endswith("/hooks/claude-delete-guard"))] | length')" 1
is "other settings kept"                  "$(j '.model')" '"x"'
cp "${SF}" "${T}/once.json"
CLAUDE_SETTINGS_FILE="${SF}" "${I}" install >/dev/null 2>&1; is "install twice: exit 0" "$?" 0
cmp -s "${SF}" "${T}/once.json"; is "install twice: the file doesn't change" "$?" 0
st "${SF}" | grep -q '^check.sandbox=ok$'; is "status after install: ok" "$?" 0
jq '.sandbox.allowUnsandboxedCommands = true' "${SF}" >"${T}/loose.json"
st "${T}/loose.json" | grep -q '^check.sandbox=WARN.*allowUnsandboxedCommands'; is "status: the retry turned back on is a WARN" "$?" 0
jq '.hooks.SessionStart = []' "${SF}" >"${T}/nohook.json"
st "${T}/nohook.json" | grep -q '^check.sandbox=WARN.*SessionStart'; is "status: no TMPDIR hook is a WARN" "$?" 0
jq --arg r "${C}" '.sandbox.filesystem.allowWrite -= [$r]' "${SF}" >"${T}/noroot.json"
st "${T}/noroot.json" | grep -q '^check.sandbox=WARN'; is "status: a root missing from allowWrite is a WARN" "$?" 0
printf '{not json' >"${T}/bad.json"
CLAUDE_SETTINGS_FILE="${T}/bad.json" "${I}" install >/dev/null 2>&1; is "install on invalid JSON: refused (1)" "$?" 1
is "invalid JSON left as it was" "$(cat "${T}/bad.json")" '{not json'
CLAUDE_SETTINGS_FILE="${T}/new/settings.json" "${I}" install >/dev/null 2>&1; is "install on a missing file: creates it" "$?" 0
CLAUDE_SANDBOX_USER_TEMP="${SR}/x" CLAUDE_SETTINGS_FILE="${T}/s2.json" "${I}" install >/dev/null 2>&1; is "a temp deny inside the scratch root is refused (1)" "$?" 1
FACTORY_CONFIG="${T}/missing" CLAUDE_SETTINGS_FILE="${T}/s3.json" "${I}" install >/dev/null 2>&1; is "no config: refused (1)" "$?" 1
st "${T}/does-not-exist.json" | grep -q '^check.sandbox=WARN'; is "status with no settings file: WARN" "$?" 0

# Review attempt 1, F1: an allowed root the deny would cover, in either spelling.
mkr() { sed "s#^FACTORY_SCRATCH_ROOT=.*#FACTORY_SCRATCH_ROOT=\"$1\"#" "${T}/config" >"${T}/cfg-$2"; echo "${T}/cfg-$2"; }
c="$(mkr /private/var/folders/zz/T/claude-501 priv)"
FACTORY_CONFIG="${c}" CLAUDE_SANDBOX_USER_TEMP=/var/folders/zz/T CLAUDE_SETTINGS_FILE="${T}/f1a.json" "${I}" install >/dev/null 2>&1; is "F1: scratch root in the temp folder's /private spelling: refused (1)" "$?" 1
c="$(mkr /var/folders/zz/T/claude-501 pub)"
FACTORY_CONFIG="${c}" CLAUDE_SANDBOX_USER_TEMP=/private/var/folders/zz/T CLAUDE_SETTINGS_FILE="${T}/f1b.json" "${I}" install >/dev/null 2>&1; is "F1: temp folder in /private spelling over a /var scratch root: refused (1)" "$?" 1
c="$(mkr /var/folders/yy/C/scratch edit)"
FACTORY_CONFIG="${c}" CLAUDE_SETTINGS_FILE="${T}/f1c.json" "${I}" install >/dev/null 2>&1; is "F1: a root under /var/folders (the Edit deny covers it): refused (1)" "$?" 1
sed "s#^FACTORY_DELETE_ROOTS=.*#FACTORY_DELETE_ROOTS=\"${UT}/sub\"#" "${T}/config" >"${T}/cfg-xr"
FACTORY_CONFIG="${T}/cfg-xr" CLAUDE_SETTINGS_FILE="${T}/f1d.json" "${I}" install >/dev/null 2>&1; is "F1: an extra root inside the temp folder: refused (1)" "$?" 1
# factory#130: a delete root of ~ is refused, the value named, not widened to home.
sed "s#^FACTORY_DELETE_ROOTS=.*#FACTORY_DELETE_ROOTS=\"${X1}:~\"#" "${T}/config" >"${T}/cfg-tilde"
out="$(FACTORY_CONFIG="${T}/cfg-tilde" CLAUDE_SETTINGS_FILE="${T}/f130.json" "${I}" install 2>&1)"; rc=$?
is "#130 a delete root of ~: install refused (1)" "${rc}" 1
grep -qF "'~'" <<<"${out}"; is "#130 the refusal names the value" "$?" 0
is "#130 nothing written" "$([[ -e "${T}/f130.json" ]] && echo written || echo none)" none
# factory#134 (D4a): the config is data, never run. A config holding a command
# is refused: install exits 1 and writes nothing.
{ cat "${T}/config"; echo 'echo /stray-root >&2'; } >"${T}/cfg-cmd"
FACTORY_CONFIG="${T}/cfg-cmd" CLAUDE_SETTINGS_FILE="${T}/f134c.json" "${I}" install >/dev/null 2>&1
is "#134 a config holding a command: install refused (1)" "$?" 1
is "#134 a config holding a command: nothing written" "$([[ -e "${T}/f134c.json" ]] && echo written || echo none)" none
# factory#134 review attempt 1 F1: a newline inside a quoted FACTORY_REPOS entry
# never becomes a write root: the config is refused, install exits 1, writes nothing.
{ grep -v '^FACTORY_REPOS=' "${T}/config"; printf 'FACTORY_REPOS=( "acme/app|%s|%s\n/injected/root" )\n' "${N}/work" "${C}"; } >"${T}/cfg-nl"
FACTORY_CONFIG="${T}/cfg-nl" CLAUDE_SETTINGS_FILE="${T}/f134nl.json" "${I}" install >/dev/null 2>&1
is "#134 F1 a newline in an entry: install refused (1)" "$?" 1
is "#134 F1 a newline in an entry: nothing written, no /injected/root" "$([[ -e "${T}/f134nl.json" ]] && echo written || echo none)" none
# A roots or clones read the reader refuses (no FACTORY_REPOS line: exit 3,
# while env still reads) refuses the install, never "no repo roots".
grep -v '^FACTORY_REPOS=' "${T}/config" >"${T}/cfg-norepos"
out="$(FACTORY_CONFIG="${T}/cfg-norepos" CLAUDE_SETTINGS_FILE="${T}/f134nr.json" "${I}" install 2>&1)"; rc=$?
is "#134 F1 roots refused (no FACTORY_REPOS line): install refused (1)" "${rc}" 1
grep -q "work roots can't be read" <<<"${out}"; is "#134 F1 roots refused: the refusal says so" "$?" 0
is "#134 F1 roots refused: nothing written" "$([[ -e "${T}/f134nr.json" ]] && echo written || echo none)" none
# Review attempt 1 (PR #131): a line the reader prints on stderr never becomes a
# write root. A copy of the install runs against a stub reader that wraps the
# real one and prints a path on stderr on every call.
mkdir -p "${T}/stub/hooks" "${T}/stub/scripts"
mkdir -p "${T}/stub/scripts/lib"; cp "${HERE}/lib/time-limit.sh" "${T}/stub/scripts/lib/"; cp "${I}" "${T}/stub/scripts/claude-sandbox.sh"; cp "${H}" "${T}/stub/hooks/claude-session-tmpdir"
cat >"${T}/stub/scripts/factory-config.sh" <<EOF
#!/usr/bin/env bash
"${HERE}/factory-config.sh" "\$@"; rc=\$?; echo /stray-root >&2; exit "\${rc}"
EOF
chmod +x "${T}/stub/scripts/claude-sandbox.sh" "${T}/stub/hooks/claude-session-tmpdir" "${T}/stub/scripts/factory-config.sh"
CLAUDE_SETTINGS_FILE="${T}/f130s.json" "${T}/stub/scripts/claude-sandbox.sh" install >/dev/null 2>&1
is "#130 reader stderr: install exit 0" "$?" 0
is "#130 reader stderr is not a write root" "$(jq -c '[.sandbox.filesystem.allowWrite[]? | select(. == "/stray-root")] | length' "${T}/f130s.json" 2>/dev/null)" 0
is "#130 reader stderr: the extra roots still written" "$(jq -c --arg a "${X1}" '[.sandbox.filesystem.allowWrite[]? | select(. == $a)] | length' "${T}/f130s.json" 2>/dev/null)" 1
# factory#134 Q4: the sessions check reads the config again (TMPDIR under the
# scratch root). A reader that fails there with exit 3 refuses the install; it is
# not read as an empty config. The stub passes every call but the env call after
# the first, which exits 3.
mkdir -p "${T}/stub3/hooks" "${T}/stub3/scripts"
mkdir -p "${T}/stub3/scripts/lib"; cp "${HERE}/lib/time-limit.sh" "${T}/stub3/scripts/lib/"; cp "${I}" "${T}/stub3/scripts/claude-sandbox.sh"; cp "${H}" "${T}/stub3/hooks/claude-session-tmpdir"
cat >"${T}/stub3/scripts/factory-config.sh" <<EOF
#!/usr/bin/env bash
if [[ "\$1" == env ]]; then
  if [[ -e "${T}/stub3/env-seen" ]]; then echo "factory-config: REFUSED stub" >&2; exit 3; fi
  : >"${T}/stub3/env-seen"
fi
exec "${HERE}/factory-config.sh" "\$@"
EOF
chmod +x "${T}/stub3/scripts/claude-sandbox.sh" "${T}/stub3/hooks/claude-session-tmpdir" "${T}/stub3/scripts/factory-config.sh"
out="$(PSF="${T}/ps-in3" TMPDIR="${SR}/s/1/scratchpad/tmp" CLAUDE_SETTINGS_FILE="${T}/f134s.json" "${T}/stub3/scripts/claude-sandbox.sh" install 2>&1)"; rc=$?
is "#134 the sessions check's config read refused (3): install refused (1)" "${rc}" 1
is "#134 the sessions check's config read refused: named" "$(grep -c 'REFUSED stub\|config' <<<"${out}" | awk '{print ($1>0)}')" 1
is "#134 the sessions check's config read refused: nothing written" "$([[ -e "${T}/f134s.json" ]] && echo written || echo none)" none
c="$(mkr "${UT}/sr" rev)"
FACTORY_CONFIG="${c}" CLAUDE_SETTINGS_FILE="${T}/f1e.json" "${I}" install >/dev/null 2>&1; is "F1: the scratch root inside the temp folder: refused (1)" "$?" 1
CLAUDE_SANDBOX_USER_TEMP=/var/folders/qq/T CLAUDE_SETTINGS_FILE="${T}/f1f.json" "${I}" install >/dev/null 2>&1
is "the deny carries both spellings" "$(jq -c '[.sandbox.filesystem.denyWrite[] | select(. == "/var/folders/qq/T" or . == "/private/var/folders/qq/T")] | length' "${T}/f1f.json")" 2
# F2: loosenings status must see.
jq '.sandbox.filesystem.disabled = true' "${SF}" >"${T}/f2a.json"
st "${T}/f2a.json" | grep -q '^check.sandbox=WARN.*disabled'; is "F2: filesystem.disabled true: WARN" "$?" 0
jq '.sandbox.excludedCommands += ["*"]' "${SF}" >"${T}/f2b.json"
st "${T}/f2b.json" | grep -q '^check.sandbox=WARN.*excludedCommands'; is "F2: an exclusion other than docker: WARN" "$?" 0
jq '.sandbox.enabled = false' "${SF}" >"${T}/f2c.json"
st "${T}/f2c.json" | grep -q '^check.sandbox=WARN.*enabled'; is "status: enabled false: WARN" "$?" 0
jq '.sandbox.failIfUnavailable = false' "${SF}" >"${T}/f2d.json"
st "${T}/f2d.json" | grep -q '^check.sandbox=WARN.*failIfUnavailable'; is "status: failIfUnavailable false: WARN" "$?" 0
jq --arg u "${UT}" '.sandbox.filesystem.denyWrite -= [$u]' "${SF}" >"${T}/f2e.json"
st "${T}/f2e.json" | grep -q '^check.sandbox=WARN.*denyWrite'; is "status: the temp deny removed: WARN" "$?" 0
jq '.permissions.deny -= ["Edit(//var/folders/**)"]' "${SF}" >"${T}/f2f.json"
st "${T}/f2f.json" | grep -q '^check.sandbox=WARN.*Edit'; is "status: an Edit deny removed: WARN" "$?" 0
# N2: a nested value of the wrong type is the script's refusal, not a jq error.
echo '{"sandbox":{"filesystem":"x"}}' >"${T}/n2a.json"
CLAUDE_SETTINGS_FILE="${T}/n2a.json" "${I}" install >/dev/null 2>&1; is "N2: sandbox.filesystem a string: refused (1)" "$?" 1
echo '{"sandbox":{"excludedCommands":"docker *"}}' >"${T}/n2b.json"
CLAUDE_SETTINGS_FILE="${T}/n2b.json" "${I}" install >/dev/null 2>&1; is "N2: excludedCommands a string: refused (1)" "$?" 1
echo '{"permissions":{"deny":"x"}}' >"${T}/n2c.json"
CLAUDE_SETTINGS_FILE="${T}/n2c.json" "${I}" install >/dev/null 2>&1; is "N2: permissions.deny a string: refused (1)" "$?" 1
is "N2: a refused file is left as it was" "$(cat "${T}/n2c.json")" '{"permissions":{"deny":"x"}}'

# ---- #70: refuse while other sessions run, or while TMPDIR is outside scratch ----
# D1 (a): a process whose comm basename is `claude`, other than this session's own
# claude ancestor, is another session; `ps` failing is a refusal. D2 (a): no
# override, the refusal lists the sessions. D3 (a): inside a session, TMPDIR must
# be under FACTORY_SCRATCH_ROOT; a plain terminal is exempt.
seed() { echo '{"model":"x"}' >"$1"; cp "$1" "$1.before"; }
same() { cmp -s "$1" "$1.before"; }
mkdir -p "${SR}/s/1/scratchpad/tmp"
# T1: another claude process is live (plain terminal, so every claude is "other").
printf '1 0 /sbin/launchd\n90 1 -zsh\n100 90 bash\n200 1 claude\n' >"${T}/ps-t1"
seed "${T}/t1.json"
out="$(PSF="${T}/ps-t1" CLAUDE_SETTINGS_FILE="${T}/t1.json" "${I}" install 2>&1)"; rc=$?
is "70 T1: another session live: refused (1)" "${rc}" 1
same "${T}/t1.json"; is "70 T1: the settings are byte-identical" "$?" 0
grep -q 'pid 200' <<<"${out}"; is "70 T1: the refusal names the other session's pid" "$?" 0
grep -qi 'end' <<<"${out}"; is "70 T1: the refusal says to end the sessions" "$?" 0
# T2: inside a session (claude 50 above us), TMPDIR outside the scratch root.
printf '1 0 /sbin/launchd\n50 1 claude\n100 50 bash\n' >"${T}/ps-in"
seed "${T}/t2.json"
out="$(PSF="${T}/ps-in" TMPDIR="${UT}" CLAUDE_SETTINGS_FILE="${T}/t2.json" "${I}" install 2>&1)"; rc=$?
is "70 T2: TMPDIR outside the scratch root, inside a session: refused (1)" "${rc}" 1
same "${T}/t2.json"; is "70 T2: nothing written" "$?" 0
grep -q 'plain terminal' <<<"${out}"; is "70 T2: the refusal names the plain-terminal route" "$?" 0
seed "${T}/t2b.json"
PSF="${T}/ps-in" env -u TMPDIR CLAUDE_SETTINGS_FILE="${T}/t2b.json" "${I}" install >/dev/null 2>&1; is "70 T2: TMPDIR unset, inside a session: refused (1)" "$?" 1
# T3: inside a session, its own claude is not "other", TMPDIR under the scratch root.
seed "${T}/t3.json"
PSF="${T}/ps-in" TMPDIR="${SR}/s/1/scratchpad/tmp" CLAUDE_SETTINGS_FILE="${T}/t3.json" "${I}" install >/dev/null 2>&1; is "70 T3: own session only, TMPDIR in scratch: exit 0" "$?" 0
is "70 T3: the sandbox is written" "$(jq -c '.sandbox.enabled' "${T}/t3.json")" true
out="$(PSF="${T}/ps-in" TMPDIR="${SR}/s/1/scratchpad/tmp" CLAUDE_SETTINGS_FILE="${T}/t3.json" "${I}" install 2>&1)"
grep -q 'already installed' <<<"${out}"; is "70 T3: a second run says already installed" "$?" 0
# T4: a plain terminal, no claude anywhere, TMPDIR in the denied folder: allowed.
seed "${T}/t4.json"
TMPDIR="${UT}" CLAUDE_SETTINGS_FILE="${T}/t4.json" "${I}" install >/dev/null 2>&1; is "70 T4: plain terminal, any TMPDIR: exit 0" "$?" 0
# T5: a stale session file (no such process) doesn't count and isn't listed.
echo '{"pid":300,"cwd":"/proj/stale","procStart":"Mon Nov 30 03:00:00 2026"}' >"${SD}/300.json"
seed "${T}/t5.json"
CLAUDE_SETTINGS_FILE="${T}/t5.json" "${I}" install >/dev/null 2>&1; is "70 T5: a stale session file: exit 0" "$?" 0
# T6: a session file for a live other session labels its line; the stale one stays out.
echo '{"pid":200,"cwd":"/proj/other","procStart":"Sat Dec  5 02:59:29 2026"}' >"${SD}/200.json"
seed "${T}/t6.json"
out="$(PSF="${T}/ps-t1" CLAUDE_SETTINGS_FILE="${T}/t6.json" "${I}" install 2>&1)"
grep 'pid 200' <<<"${out}" | grep -q '/proj/other'; is "70 T6: the refusal line shows the session's cwd" "$?" 0
grep -q '/proj/stale' <<<"${out}"; is "70 T6: the stale session isn't listed" "$?" 1
rm -f "${SD}/200.json" "${SD}/300.json"
# T7: the process list can't be read: refused.
seed "${T}/t7.json"
CLAUDE_SANDBOX_PS=false CLAUDE_SETTINGS_FILE="${T}/t7.json" "${I}" install >/dev/null 2>&1; is "70 T7: ps fails: refused (1)" "$?" 1
same "${T}/t7.json"; is "70 T7: nothing written" "$?" 0
printf '' >"${T}/ps-empty"; seed "${T}/t7b.json"
PSF="${T}/ps-empty" CLAUDE_SETTINGS_FILE="${T}/t7b.json" "${I}" install >/dev/null 2>&1; is "70 T7: an empty process list: refused (1)" "$?" 1
# T8: comm is matched on its basename, exactly.
printf '1 0 /sbin/launchd\n100 1 bash\n210 1 /usr/local/bin/claude\n' >"${T}/ps-path"; seed "${T}/t8.json"
PSF="${T}/ps-path" CLAUDE_SETTINGS_FILE="${T}/t8.json" "${I}" install >/dev/null 2>&1; is "70 T8: a claude given by full path counts: refused (1)" "$?" 1
printf '1 0 /sbin/launchd\n100 1 bash\n220 1 claude-helper\n230 1 /Applications/My App.app/claudette\n' >"${T}/ps-near"; seed "${T}/t8b.json"
PSF="${T}/ps-near" CLAUDE_SETTINGS_FILE="${T}/t8b.json" "${I}" install >/dev/null 2>&1; is "70 T8: claude-helper and claudette don't count: exit 0" "$?" 0
# Both conditions: other sessions AND a foreign TMPDIR are both reported.
printf '1 0 /sbin/launchd\n50 1 claude\n100 50 bash\n200 1 claude\n' >"${T}/ps-both"; seed "${T}/t9.json"
out="$(PSF="${T}/ps-both" TMPDIR="${UT}" CLAUDE_SETTINGS_FILE="${T}/t9.json" "${I}" install 2>&1)"; rc=$?
is "70 T9: other session + foreign TMPDIR: refused (1)" "${rc}" 1
grep -q 'pid 200' <<<"${out}" && grep -q 'TMPDIR' <<<"${out}"; is "70 T9: both reasons are reported" "$?" 0
grep -q 'pid 50' <<<"${out}"; is "70 T9: this session's own claude isn't listed" "$?" 1

# Review attempt 1, F1: a listing the script can't follow its own parent chain in
# is a refusal, never "a plain terminal with no other session".
printf 'garbage\nmore garbage\n' >"${T}/ps-junk"; seed "${T}/f1j.json"
PSF="${T}/ps-junk" CLAUDE_SETTINGS_FILE="${T}/f1j.json" "${I}" install >/dev/null 2>&1; is "F1: an unparseable listing: refused (1)" "$?" 1
same "${T}/f1j.json"; is "F1: an unparseable listing: nothing written" "$?" 0
printf '1 0 /sbin/launchd\n100 400 bash\n' >"${T}/ps-broken"; seed "${T}/f1b.json"
PSF="${T}/ps-broken" CLAUDE_SETTINGS_FILE="${T}/f1b.json" "${I}" install >/dev/null 2>&1; is "F1: a parent missing from the listing: refused (1)" "$?" 1
printf '1 0 /sbin/launchd\n90 1 -zsh\n' >"${T}/ps-noself"; seed "${T}/f1s.json"
PSF="${T}/ps-noself" CLAUDE_SETTINGS_FILE="${T}/f1s.json" "${I}" install >/dev/null 2>&1; is "F1: the script's own pid missing from the listing: refused (1)" "$?" 1
mkdir -p "${T}/badbin"; printf '#!/bin/sh\nexit 2\n' >"${T}/badbin/awk"; chmod +x "${T}/badbin/awk"; seed "${T}/f1a.json"
PATH="${T}/badbin:${PATH}" CLAUDE_SETTINGS_FILE="${T}/f1a.json" "${I}" install >/dev/null 2>&1; is "F1: the parser (awk) fails: refused (1)" "$?" 1
same "${T}/f1a.json"; is "F1: the parser fails: nothing written" "$?" 0

# Review attempt 1, F2: the real `ps` path, with a live process whose comm is
# `claude`. Made whichever way the platform reports: a copy of sleep named claude
# (Linux; macOS kills a copied platform binary), else argv0 (macOS ps reports it).
comm_claude() { # PID: ps reports it as claude, within 5 s (#78: no fixed wait)
  local c
  for _ in $(seq 50); do
    c="$(ps -o comm= -p "$1" 2>/dev/null)" || return 1; c="${c%"${c##*[! ]}"}"
    [[ "${c##*/}" == claude ]] && return 0
    sleep 0.1
  done
  return 1
}
mk_claude() {
  local d="${T}/fx" pid
  mkdir -p "${d}"
  if cp "$(command -v sleep)" "${d}/claude" 2>/dev/null; then
    "${d}/claude" 60 >/dev/null 2>&1 & pid=$!; comm_claude "${pid}" && { echo "${pid}"; return 0; }
    kill "${pid}" 2>/dev/null
  fi
  bash -c 'exec -a claude sleep 60' >/dev/null 2>&1 & pid=$!; comm_claude "${pid}" && { echo "${pid}"; return 0; }
  kill "${pid}" 2>/dev/null; return 1
}
FXP="$(mk_claude)"
is "F2: a live fixture claude process exists" "$([[ -n "${FXP}" ]] && echo yes)" yes
seed "${T}/f2r.json"
out="$(env -u CLAUDE_SANDBOX_PS -u CLAUDE_SANDBOX_START_PID CLAUDE_SETTINGS_FILE="${T}/f2r.json" "${I}" install 2>&1)"; rc=$?
is "F2: real ps, another claude live: refused (1)" "${rc}" 1
same "${T}/f2r.json"; is "F2: real ps: nothing written" "$?" 0
grep -qE "pid ${FXP:-none}( |\$)" <<<"${out}"; is "F2: real ps: the fixture's pid is listed" "$?" 0

# ---- #146: #56 (N3 to N6), #78's order and message, the widenings, render ----------
st "${SF}" | grep -q '^check.sandbox=ok$'; is "146: status still ok" "$?" 0
is "146: gh's TLS service is open"  "$(j '.sandbox.enableWeakerNetworkIsolation')" true
is "146: the Docker socket is open" "$(j '[.sandbox.network.allowUnixSockets[] | select(endswith("/docker.sock"))] | length > 0')" true
is "146: the tracker's cache is a write root" "$(jq --arg r "${HOME}/.cache/ai-software-factory/tracker" '[.sandbox.filesystem.allowWrite[] | select(. == $r)] | length' "${SF}")" 1
warn() { jq "$2" "${SF}" >"${T}/w.json"; st "${T}/w.json" | grep -q "^check.sandbox=WARN.*$3"; is "$1" "$?" 0; }
warn "146: status, gh's TLS service closed: WARN" '.sandbox.enableWeakerNetworkIsolation = false' enableWeakerNetworkIsolation
warn "146: status, no Docker socket: WARN" '.sandbox.network.allowUnixSockets = []' allowUnixSockets
warn "56 N3: a TMPDIR hook whose file is gone: WARN" '.hooks.SessionStart[0].hooks[0].command = "/gone/hooks/claude-session-tmpdir"' '/gone/hooks/claude-session-tmpdir'
: >"${T}/claude-session-tmpdir"; mkdir -p "${T}/hooks"; mv "${T}/claude-session-tmpdir" "${T}/hooks/"
warn "56 N3: a TMPDIR hook that can't be run: WARN" ".hooks.SessionStart[0].hooks[0].command = \"${T}/hooks/claude-session-tmpdir\"" 'TMPDIR hook'
warn "56 N6: allowWrite holds /: WARN" '.sandbox.filesystem.allowWrite += ["/"]' 'allowWrite holds /'
warn "56 N6: allowWrite holds ~: WARN" '.sandbox.filesystem.allowWrite += ["~"]' 'allowWrite holds ~'
warn "56 N6: allowWrite holds the home folder with a slash: WARN" ".sandbox.filesystem.allowWrite += [\"${HOME}/\"]" 'allowWrite holds'
warn "56 N6: allowWrite holds a parent of home: WARN" ".sandbox.filesystem.allowWrite += [\"${T}\"]" 'allowWrite holds'
# shellcheck disable=SC2088  # the tilde is what the settings hold
for x in "//" "/**" "${HOME}/**" "~/**" "${HOME}/missing/.." "~/missing/.." "/." "${HOME}/*"; do
  jq --arg x "${x}" '.sandbox.filesystem.allowWrite += [$x]' "${SF}" >"${T}/w.json"
  st "${T}/w.json" | grep -q '^check.sandbox=WARN.*allowWrite holds'; is "146 F4: allowWrite holds ${x#"${T}"}: WARN" "$?" 0
done
warn "146 F8: additionalDirectories: WARN" '.permissions.additionalDirectories = ["/"]' additionalDirectories
warn "146 F8: an Edit allow rule: WARN" '.permissions.allow = ["Edit(//**)"]' 'Edit(//'
warn "146 F8: a Write allow rule: WARN" '.permissions.allow = ["Write"]' 'Write'
warn "146 F8: every domain: WARN" '.sandbox.network.allowedDomains += ["*"]' 'allowedDomains'
warn "146 F8: every socket: WARN" '.sandbox.network.allowAllUnixSockets = true' allowAllUnixSockets
warn "146 F8: hooks off: WARN" '.disableAllHooks = true' disableAllHooks
jq '.sandbox.filesystem.allowWrite = "/"' "${SF}" >"${T}/w.json"; out="$(st "${T}/w.json" 2>&1)"; rc=$?
is "146 F8: allowWrite is text: exit 0, one WARN line" "${rc} $(grep -c '' <<<"${out}") $(cut -c1-18 <<<"${out}")" "0 1 check.sandbox=WARN"
jq '.hooks.PreToolUse = [{matcher: "Bash", hooks: [{type: "command", command: "/gone/hooks/claude-delete-guard"}]}]' "${SF}" >"${T}/w.json"
out="$(CLAUDE_SETTINGS_FILE="${T}/w.json" "${HERE}/claude-hook.sh" status)"; is "146 F8: the guard's file is gone: WARN" "${out%% *}" check.delete_guard=WARN
mkdir -p "${T}/sp ace"; cp -R "${HERE}" "${HERE}/../hooks" "${T}/sp ace/"
echo '{}' >"${T}/sp.json"; CLAUDE_SETTINGS_FILE="${T}/sp.json" "${T}/sp ace/scripts/claude-hook.sh" install >/dev/null 2>&1; is "146 F5: the guard from a path with a space: refused (1)" "$?" 1
is "146 F5: nothing written" "$(cat "${T}/sp.json")" '{}'
jq --arg h "${HOME}" '.sandbox.filesystem.allowWrite += [$h]' "${SF}" >"${T}/br.json"; cp "${T}/br.json" "${T}/br0.json"
CLAUDE_SETTINGS_FILE="${T}/br.json" "${I}" install >/dev/null 2>&1; is "56 N6: install over a broad write root: refused (1)" "$?" 1
cmp -s "${T}/br.json" "${T}/br0.json"; is "56 N6: nothing written" "$?" 0
c="$(mkr "${HOME}" homeroot)"; FACTORY_CONFIG="${c}" CLAUDE_SETTINGS_FILE="${T}/br2.json" "${I}" install >/dev/null 2>&1; is "56 N6: the home folder as a root: refused (1)" "$?" 1
# N5: a root is compared as a folder, not as text.
mkdir -p "${UT}/inner"; ln -s "${UT}/inner" "${T}/via-link"
for x in "${T}/via-link" "${T}//usertmp/inner" "${T}/scratchroot/../usertmp/inner" "${T}/via-link/not-made-yet"; do
  c="$(mkr "${x}" n5)"; out="$(FACTORY_CONFIG="${c}" CLAUDE_SETTINGS_FILE="${T}/n5.json" "${I}" install 2>&1)"; rc=$?
  is "56 N5: a scratch root spelled ${x#"${T}"}: refused (1)" "${rc}" 1
done
is "56 N5: nothing written" "$([[ -e "${T}/n5.json" ]] && echo written || echo none)" none
# render: the merged settings on stdout, sessions or not, and nothing written.
seed "${T}/r.json"
PSF="${T}/ps-t1" CLAUDE_SETTINGS_FILE="${T}/r.json" "${I}" render >"${T}/r.out" 2>/dev/null; is "146: render with a session open: exit 0" "$?" 0
same "${T}/r.json"; is "146: render writes nothing" "$?" 0
is "146: render prints the sandbox and keeps the rest" "$(jq -c '[.sandbox.enabled, .model]' "${T}/r.out")" '[true,"x"]'
# The settings file is the config folder's in use.
mkdir -p "${T}/cc"; jq --arg g "$(cd "${HERE}/../hooks" && pwd -P)/claude-delete-guard" '.hooks.PreToolUse = [{matcher: "Bash", hooks: [{type: "command", command: $g}]}]' "${SF}" >"${T}/cc/settings.json"
is "146: status reads CLAUDE_CONFIG_DIR's settings" "$(CLAUDE_CONFIG_DIR="${T}/cc" "${I}" status 2>/dev/null)" check.sandbox=ok
is "146: the guard's status reads them too" "$(CLAUDE_CONFIG_DIR="${T}/cc" "${HERE}/claude-hook.sh" status)" check.delete_guard=ok
# The personal settings never get the sandbox: run-attempt refuses reviewers over it.
echo '{"mine":1}' >"${HOME}/.claude/settings.json"
out="$("${I}" install 2>&1)"; rc=$?; is "146: install into the personal settings: refused (1)" "${rc}" 1
grep -q 'install-agent-profile.sh' <<<"${out}"; is "146: it names the install to use" "$?" 0
is "146: the personal settings are as they were" "$(cat "${HOME}/.claude/settings.json")" '{"mine":1}'
# #78: a bad settings file is reported before the sessions; the broken chain says which.
out="$(PSF="${T}/ps-t1" CLAUDE_SETTINGS_FILE="${T}/bad.json" "${I}" install 2>&1)"; grep -q "isn't valid JSON" <<<"${out}"; is "78: a bad file and a session: the file is reported" "$?" 0
seed "${T}/m.json"
out="$(PSF="${T}/ps-broken" CLAUDE_SETTINGS_FILE="${T}/m.json" "${I}" install 2>&1)"; grep -q 'pid 400 is missing' <<<"${out}"; is "78: a missing parent: its pid is named" "$?" 0
{ echo '1 0 /sbin/launchd'; echo '100 1000 bash'; for n in $(seq 1000 1080); do echo "${n} $((n+1)) bash"; done; echo '1081 1 bash'; } >"${T}/ps-deep"
out="$(PSF="${T}/ps-deep" CLAUDE_SETTINGS_FILE="${T}/m.json" "${I}" install 2>&1)"; rc=$?; is "78: a chain that is too deep: refused (1)" "${rc}" 1
grep -q '64' <<<"${out}"; is "78: a chain that is too deep: says so" "$?" 0
# N4: resume.sh prints this check, and the hook's messages.
# shellcheck disable=SC2016  # the text of the script
grep -q '^"${HERE}/claude-sandbox.sh" status$' "${HERE}/resume.sh"; is "56 N4: resume.sh runs the status" "$?" 0
err="$(echo garbage | CLAUDE_ENV_FILE="${T}/n4" "${H}" 2>&1 >/dev/null)"; grep -q 'TMPDIR not changed' <<<"${err}"; is "56 N4: a payload that isn't JSON: says TMPDIR is not changed" "$?" 0
sed '/^FACTORY_SCRATCH_ROOT=/d' "${T}/config" >"${T}/cfg-nosr"; : >"${T}/n4b"
pl0='{"session_id":"sess-n4","cwd":"/x","source":"startup"}'
echo "${pl0}" | FACTORY_CONFIG="${T}/cfg-nosr" CLAUDE_ENV_FILE="${T}/n4b" "${H}" 2>/dev/null; is "56 N4: no scratch root: exit 0" "$?" 0
is "56 N4: no scratch root: nothing written" "$(wc -c <"${T}/n4b" | tr -d ' ')" 0

# ---- A9: hooks/claude-session-tmpdir -----------------------------------------------
pl() { jq -nc --arg s "$1" --arg d "$2" --arg src "${3:-startup}" '{session_id:$s, cwd:$d, hook_event_name:"SessionStart", source:$src}'; }
EF="${T}/env1"; : >"${EF}"; echo 'export KEEP=1' >>"${EF}"
mkdir -p "${SR}/-proj-a/sess-1/scratchpad"
pl sess-1 /any/where | CLAUDE_ENV_FILE="${EF}" "${H}" 2>/dev/null; is "an existing session folder: exit 0" "$?" 0
want="export TMPDIR=${SR}/-proj-a/sess-1/scratchpad/tmp"
is "an existing session folder is reused" "$(grep -c -x -F "${want}" "${EF}")" 1
[[ -d "${SR}/-proj-a/sess-1/scratchpad/tmp" ]]; is "its tmp folder is created" "$?" 0
is "other lines in the env file are kept" "$(grep -c -x 'export KEEP=1' "${EF}")" 1
pl sess-1 /any/where resume | CLAUDE_ENV_FILE="${EF}" "${H}" 2>/dev/null
is "run again (resume): still one TMPDIR line" "$(grep -c '^export TMPDIR=' "${EF}")" 1
EF2="${T}/env2"; : >"${EF2}"
pl sess-2 /Users/someone/my_proj | CLAUDE_ENV_FILE="${EF2}" "${H}" 2>/dev/null; is "a new session: exit 0" "$?" 0
D2="${SR}/-Users-someone-my-proj/sess-2/scratchpad/tmp"
is "a new session: the derived folder (/ and _ as -), for bash and for zsh (#290)" "$(cat "${EF2}")" "export TMPDIR=${D2}"$'\n'"export TMPPREFIX=${D2}/zsh"
[[ -d "${SR}/-Users-someone-my-proj/sess-2/scratchpad/tmp" ]]; is "the derived tmp folder is created" "$?" 0
EF3="${T}/env3"; : >"${EF3}"
pl '../../etc' /x | CLAUDE_ENV_FILE="${EF3}" "${H}" 2>/dev/null; is "a session id with a path in it: exit 1 (#158 D1, a bad payload)" "$?" 1
is "a session id with a path in it: nothing written" "$(wc -c <"${EF3}" | tr -d ' ')" 0
pl sess-3 /x | FACTORY_CONFIG="${T}/missing" CLAUDE_ENV_FILE="${EF3}" "${H}" 2>/dev/null; is "no config: exit 0" "$?" 0
is "no config: nothing written" "$(wc -c <"${EF3}" | tr -d ' ')" 0
# factory#134 Q4: a refused config (exit 3) is an error, not "no config": the hook
# writes nothing and exits 1, which Claude Code reports without blocking the session.
{ cat "${T}/config"; echo 'FACTORY_SCRATCH_ROOT=/twice'; } >"${T}/config-refused"
err="$(pl sess-3 /x | FACTORY_CONFIG="${T}/config-refused" CLAUDE_ENV_FILE="${EF3}" "${H}" 2>&1 >/dev/null)"; rc=$?
is "#134 a refused config: exit 1" "${rc}" 1
is "#134 a refused config: named on stderr" "$(grep -c 'set twice' <<<"${err}")" 1
is "#134 a refused config: nothing written" "$(wc -c <"${EF3}" | tr -d ' ')" 0
pl sess-3 /x | env -u CLAUDE_ENV_FILE "${H}" 2>/dev/null; is "no CLAUDE_ENV_FILE: exit 0" "$?" 0
SPACE="${T}/scratch root"; mkdir -p "${SPACE}"; sed "s#^FACTORY_SCRATCH_ROOT=.*#FACTORY_SCRATCH_ROOT=\"${SPACE}\"#" "${T}/config" >"${T}/config-sp"
EF4="${T}/env4"; : >"${EF4}"
pl sess-4 /p | FACTORY_CONFIG="${T}/config-sp" CLAUDE_ENV_FILE="${EF4}" "${H}" 2>/dev/null
is "a scratch root with a space: the line is shell-quoted" "$(bash -c "source '${EF4}'; printf %s \"\${TMPDIR}\"")" "${SPACE}/-p/sess-4/scratchpad/tmp"

# ---- #163 (H-1, #158 D1): a bad payload is exit 1, each with its own message ----
# Rows 131-133 of the fail-closed table (#101).
EF5="${T}/env5"; : >"${EF5}"
tp() { local out rc; out="$(CLAUDE_ENV_FILE="${EF5}" "${H}" 2>&1)"; rc=$?; printf '%s\n%s' "${rc}" "${out}"; }
r="$(tp <"${T}")";          is "163 row 131 stdin a folder: exit 1" "$(head -1 <<<"${r}")" 1
grep -qE 'claude-session-tmpdir: .*payload' <<<"${r}"; is "163 row 131: names the payload" "$?" 0
r="$(printf '' | tp)";      is "163 row 132 empty stdin: exit 1" "$(head -1 <<<"${r}")" 1
grep -qE 'payload .*empty' <<<"${r}"; is "163 row 132: 'payload is empty'" "$?" 0
r="$(echo garbage | tp)";   is "163 row 133 garbage: exit 1" "$(head -1 <<<"${r}")" 1
grep -q "isn't JSON" <<<"${r}"; is "163 row 133: 'isn't JSON'" "$?" 0
r="$(printf '{"cwd":"/x"}' | tp)"; is "163 no session id: exit 1" "$(head -1 <<<"${r}")" 1
r="$(printf '{"session_id":"s-1","cwd":"/x"}\001' | tp)"; is "163 a control character (pre-parse check): exit 1" "$(head -1 <<<"${r}")" 1
is "163 bad payloads: nothing written" "$(wc -c <"${EF5}" | tr -d ' ')" 0
# A1: the wrapper maps any exit but 0 and 1 to 1, saying to run make install.
WC="${T}/wclone"; mkdir -p "${WC}/hooks" "${WC}/bin"; cp "${H}" "${WC}/hooks/claude-session-tmpdir"; chmod +x "${WC}/hooks/claude-session-tmpdir"
tw() { local out rc; out="$(pl sess-9 /x | CLAUDE_ENV_FILE="${EF5}" "${WC}/hooks/claude-session-tmpdir" 2>&1)"; rc=$?; printf '%s\n%s' "${rc}" "${out}"; }
r="$(tw)"; is "163 A1 binary missing: exit 1" "$(head -1 <<<"${r}")" 1
grep -q 'run make install' <<<"${r}"; is "163 A1 binary missing: says run make install" "$?" 0
printf '#!/bin/sh\nexit 3\n' >"${WC}/bin/factory"; chmod +x "${WC}/bin/factory"
r="$(tw)"; is "163 A1 pin mismatch (3): exit 1" "$(head -1 <<<"${r}")" 1
grep -q 'exit 3.*run make install' <<<"${r}"; is "163 A1 pin mismatch: names the exit and make install" "$?" 0
printf '#!/bin/sh\nexit 2\n' >"${WC}/bin/factory"
r="$(tw)"; is "163 A1 exit 2: exit 1" "$(head -1 <<<"${r}")" 1
# Review attempt 1 F2: a 0.1.0-style binary (usage, exit 2) says run make install.
printf '#!/bin/sh\necho "usage: factory version | factory pin FACTORY_YAML | factory config <subcommand>" >&2\nexit 2\n' >"${WC}/bin/factory"
r="$(tw)"; is "163 F2 a 0.1.0-style binary: exit 1" "$(head -1 <<<"${r}")" 1
grep -q 'run make install' <<<"${r}"; is "163 F2 a 0.1.0-style binary: says run make install" "$?" 0
# Review attempt 1 F1: nesting and lone surrogates, exit 1 with their own reason.
r="$(printf '{"session_id":"s-1","cwd":"/x","y":%s}' "$(printf '%*s' 300 '' | tr ' ' '[')$(printf '%*s' 300 '' | tr ' ' ']')" | tp)"; is "163 F1 a field nested 301 levels: exit 1" "$(head -1 <<<"${r}")" 1
grep -q 'nesting' <<<"${r}"; is "163 F1 nesting: named" "$?" 0
r="$(printf '%s' '{"session_id":"s-1","cwd":"/x\ud800"}' | tp)"; is "163 F1 a lone surrogate: exit 1" "$(head -1 <<<"${r}")" 1
grep -q 'surrogate' <<<"${r}"; is "163 F1 lone surrogate: named" "$?" 0
is "163 F1: nothing written" "$(wc -c <"${EF5}" | tr -d ' ')" 0

# ---- #146 attempt 3: relative paths, and a time limit on status ----------------------
# Stops CMD and all it started after SECS, so a hang is a failed case and not a hung
# suite (exit 142).
bounded() { # SECS CMD...
  perl -e 'my $s = shift; my $p = fork(); if (!$p) { setpgrp(0, 0); exec @ARGV; exit 127 }
    $SIG{ALRM} = sub { kill "KILL", -$p; waitpid $p, 0; exit 142 }; alarm $s; waitpid $p, 0; exit($? & 127 ? 1 : $? >> 8)' "$@"
}
RSF="${T}/rel-settings.json"; CLAUDE_SETTINGS_FILE="${RSF}" "${I}" render >"${T}/rel-r" 2>/dev/null; cp "${T}/rel-r" "${RSF}"
is "attempt 3: the settings pass before the config is changed" "$(CLAUDE_SETTINGS_FILE="${RSF}" "${I}" status)" "check.sandbox=ok"
for kv in 'FACTORY_PROMPTS=prompts' 'FACTORY_REPORTS=a/b' 'FACTORY_SCRATCH_ROOT=scratch' 'FACTORY_NOTES_REPO=notes' 'FACTORY_PROMPTS=~/notes'; do
  { grep -v "^${kv%%=*}=" "${T}/config"; printf '%s="%s"\n' "${kv%%=*}" "${kv#*=}"; } >"${T}/config.rel"
  r="$(FACTORY_CONFIG="${T}/config.rel" CLAUDE_SETTINGS_FILE="${RSF}" bounded 15 "${I}" status 2>/dev/null)"; rc=$?
  is "attempt 3: ${kv}: status exits 0" "${rc}" 0
  is "attempt 3: ${kv}: status names it" "$(grep -cF "check.sandbox=WARN ${kv%%=*} (${kv#*=}) is not an absolute path" <<<"${r}")" 1
  r="$(FACTORY_CONFIG="${T}/config.rel" CLAUDE_SETTINGS_FILE="${RSF}" bounded 8 "${I}" render 2>&1)"; rc=$?
  is "attempt 3: ${kv}: render refuses (1)" "${rc}" 1
  is "attempt 3: ${kv}: render names it" "$(grep -cF "${kv%%=*} (${kv#*=}) is not an absolute path" <<<"${r}")" 1
done
r="$(XDG_CACHE_HOME=rel CLAUDE_SETTINGS_FILE="${RSF}" bounded 15 "${I}" status 2>/dev/null)"
is "attempt 3: a relative XDG_CACHE_HOME: named" "$(grep -c 'WARN XDG_CACHE_HOME (rel) is not an absolute path' <<<"${r}")" 1
# Anything else that never ends: here, jq.
mkdir -p "${T}/hang"; printf '#!/bin/sh\necho $$ >>"%s/hang/pids"\nexec sleep 300\n' "${T}" >"${T}/hang/jq"; chmod +x "${T}/hang/jq"
t0=$(date +%s); r="$(PATH="${T}/hang:${PATH}" CLAUDE_SETTINGS_FILE="${RSF}" bounded 15 "${I}" status 2>/dev/null)"; rc=$?; t1=$(date +%s)
is "attempt 3: a step that never ends: status exits 0" "${rc}" 0
is "attempt 3: a step that never ends: WARN, with the reason" "$(grep -c "^check.sandbox=WARN the check didn't finish in" <<<"${r}")" 1
is "attempt 3: a step that never ends: one line" "$(grep -c . <<<"${r}")" 1
is "attempt 3: a step that never ends: within 15 s" "$([[ $((t1-t0)) -le 14 ]] && echo yes || echo "$((t1-t0)) s")" yes
is "attempt 3: a step that never ends: it is stopped" "$(while read -r p; do kill -0 "${p}" 2>/dev/null && { echo "${p} runs"; kill "${p}"; }; done <"${T}/hang/pids")" ""

# ---- #285: what a real work item needs, and nothing wider ------------------------------
# Each rule was measured in a sandboxed session (docs/work/285/). The notes repo gets its
# .git, for commits, never its hooks or config: git runs those outside the sandbox later.
mkdir -p "${N}/.git/hooks" "${N}/metrics"; : >"${N}/gap-review-candidates.md"; : >"${N}/STATUS.md"; : >"${N}/.git/config"
NSF="${T}/s285.json"
# shellcheck disable=SC2016  # jq's variables
jq --arg n "${N}" '.sandbox.filesystem.allowWrite -= [$n + "/.git"]' "${T}/rel-r" >"${NSF}"
stn() { CLAUDE_SETTINGS_FILE="$1" "${I}" status 2>/dev/null; }
is "285: an earlier install lacks the new roots: WARN names the .git" "$(stn "${NSF}" | grep -c "^check.sandbox=WARN allowWrite lacks .*${N}/\.git")" 1
CLAUDE_SETTINGS_FILE="${T}/none285.json" "${I}" render >"${NSF}" 2>/dev/null; is "285: render: exit 0" "$?" 0
jn() { jq -c --arg n "${N}" "$1" "${NSF}"; }
is "285: a child session reaches the model" "$(jn '[.sandbox.network.allowedDomains[] | select(test("anthropic"))]')" '["api.anthropic.com"]'
is "285: no telemetry, module or package host" "$(jn '[.sandbox.network.allowedDomains[] | select(test("datadog|golang|pypi|npm|claude\\.ai"))]')" '[]'
# shellcheck disable=SC2016  # jq's variables
is "285: the write roots in the notes repo, each one" "$(jn '[.sandbox.filesystem.allowWrite[] | select(startswith($n)) | ltrimstr($n)] | sort')" '["/.git","/gap-review-candidates.md","/metrics","/prompts","/reports","/work"]'
# shellcheck disable=SC2016  # jq's variables
is "285: its git hooks and config stay denied" "$(jn '[.sandbox.filesystem.denyWrite[] | select(startswith($n)) | ltrimstr($n)] | sort')" '["/.git/commondir","/.git/config","/.git/hooks"]'
is "285: telemetry and error reports are off, by environment" "$(jq -c .env "${NSF}")" '{"DISABLE_TELEMETRY":"1","DISABLE_ERROR_REPORTING":"1"}'
is "285: status: ok" "$(stn "${NSF}")" check.sandbox=ok
is "285: an image build from a script: buildx's two state folders, not the rest of ~/.docker" "$(jq -c --arg h "${HOME}/.docker" '[.sandbox.filesystem.allowWrite[] | select(startswith($h)) | ltrimstr($h)] | sort' "${NSF}")" '["/buildx/activity","/buildx/refs"]'
warnn() { jq --arg n "${N}" "$2" "${NSF}" >"${T}/w285.json"; is "$1" "$(stn "${T}/w285.json" | grep -c "^check.sandbox=WARN.*$3")" 1; }
warnn "285: status, no api.anthropic.com: WARN" '.sandbox.network.allowedDomains -= ["api.anthropic.com"]' 'allowedDomains lacks api.anthropic.com'
# shellcheck disable=SC2016  # jq's variables
warnn "285: status, the notes repo's hooks not denied: WARN" '.sandbox.filesystem.denyWrite -= [$n + "/.git/hooks"]' 'denyWrite lacks .*/\.git/hooks'
# shellcheck disable=SC2016  # jq's variables
warnn "285: status, the notes repo's config not denied: WARN" '.sandbox.filesystem.denyWrite -= [$n + "/.git/config"]' 'denyWrite lacks .*/\.git/config'
# shellcheck disable=SC2016  # jq's variables
warnn "285: status, .git/commondir not denied (it sends git to another folder's hooks): WARN" '.sandbox.filesystem.denyWrite -= [$n + "/.git/commondir"]' 'denyWrite lacks .*/\.git/commondir'
warnn "285: status, telemetry not off: WARN" 'del(.env.DISABLE_TELEMETRY)' 'env lacks DISABLE_TELEMETRY=1'
warnn "285: status, error reports not off: WARN" '.env.DISABLE_ERROR_REPORTING = "0"' 'env lacks DISABLE_ERROR_REPORTING=1'
warnn "285: status, no env at all: WARN names both" 'del(.env)' 'env lacks DISABLE_TELEMETRY=1, DISABLE_ERROR_REPORTING=1'
printf '{"env":{"KEEP":"x"}}' >"${T}/env285.json"
is "285: render keeps another variable that is there" "$(CLAUDE_SETTINGS_FILE="${T}/env285.json" "${I}" render 2>/dev/null | jq -c .env)" '{"KEEP":"x","DISABLE_TELEMETRY":"1","DISABLE_ERROR_REPORTING":"1"}'
printf '{"env":[]}' >"${T}/env285.json"
CLAUDE_SETTINGS_FILE="${T}/env285.json" "${I}" render >/dev/null 2>&1; is "285: render, env isn't an object: refused" "$?" 1
# shellcheck disable=SC2016  # jq's variables
r285() { FACTORY_CONFIG="$1" CLAUDE_SETTINGS_FILE="${T}/none285.json" "${I}" render 2>/dev/null | jq -c --arg n "${N}" '[.sandbox.filesystem | (.allowWrite + .denyWrite)[] | select(startswith($n)) | ltrimstr($n)] | sort'; }
grep -v '^FACTORY_NOTES_REPO=' "${T}/config" >"${T}/cfg-nonotes"
is "285: no FACTORY_NOTES_REPO: only the configured folders" "$(r285 "${T}/cfg-nonotes")" '["/prompts","/reports","/work"]'
sed "s#^FACTORY_REPORTS=.*#FACTORY_REPORTS=\"${X1}/reports\"#" "${T}/config" >"${T}/cfg-reports"; mkdir -p "${X1}/reports" "${X1}/metrics"
is "285: reports outside the notes repo: no folder beside them" "$(FACTORY_CONFIG="${T}/cfg-reports" CLAUDE_SETTINGS_FILE="${T}/none285.json" "${I}" render 2>/dev/null | jq -c '[.sandbox.filesystem.allowWrite[] | select(endswith("/metrics") or endswith("gap-review-candidates.md"))]')" '[]'
# A notes repo whose .git isn't a folder at its top (a linked worktree, or a folder inside
# the repo) would get no .git rule: named, never passed over.
mkdir -p "${T}/wt285/sub"; echo "gitdir: ${N}/.git/worktrees/x" >"${T}/wt285/.git"
for d in "${T}/wt285" "${T}/wt285/sub"; do
  sed "s#^FACTORY_NOTES_REPO=.*#FACTORY_NOTES_REPO=\"${d}\"#" "${T}/config" >"${T}/cfg-wt"
  err="$(FACTORY_CONFIG="${T}/cfg-wt" CLAUDE_SETTINGS_FILE="${T}/none285.json" "${I}" render 2>&1 >/dev/null)"; is "285: no .git folder in ${d#"${T}"/}: refused, named" "$?|$(grep -cF "FACTORY_NOTES_REPO (${d}) has no .git folder" <<<"${err}")" "1|1"
  is "285: no .git folder in ${d#"${T}"/}: status WARN" "$(FACTORY_CONFIG="${T}/cfg-wt" CLAUDE_SETTINGS_FILE="${NSF}" "${I}" status 2>/dev/null | grep -cF "check.sandbox=WARN FACTORY_NOTES_REPO (${d}) has no .git folder")" 1
done
rm -rf "${N}/metrics" "${N}/gap-review-candidates.md"
is "285: what isn't there isn't a root" "$(r285 "${T}/config")" '["/.git","/.git/commondir","/.git/config","/.git/hooks","/prompts","/reports","/work"]'

# The notes repo's commit hook runs in that repo's top folder, which a sandboxed command
# can't write to. macOS's bash 3.2 needs a writable folder for a here-document (it tries
# /var/tmp, then the current one), so the hook moves to TMPDIR before the check.
FX="${T}/fx"; mkdir -p "${FX}/hooks" "${FX}/scripts" "${T}/nr" "${T}/hooktmp"
cp "${HERE}/../hooks/notes-pre-commit" "${FX}/hooks/"
printf '#!/bin/sh\npwd -P >"%s/seen-cwd"\nprintf "%%s\\n" "$@" >"%s/seen-args"\n' "${T}" "${T}" >"${FX}/scripts/artifact-check.sh"; chmod +x "${FX}/scripts/artifact-check.sh"
( cd "${T}/nr" && git init -q . && echo a >a.md && git add a.md && TMPDIR="${T}/hooktmp" "${FX}/hooks/notes-pre-commit" ) >/dev/null 2>&1; is "285: the notes hook: exit 0" "$?" 0
is "285: the notes hook runs the check in TMPDIR" "$(cat "${T}/seen-cwd")" "$(cd "${T}/hooktmp" && pwd -P)"
is "285: the notes hook names the file by its full path" "$(cat "${T}/seen-args")" "$(cd "${T}/nr" && pwd -P)/a.md"
( cd "${T}/nr" && TMPDIR="${T}/not-there" "${FX}/hooks/notes-pre-commit" ) >/dev/null 2>&1; is "285: no TMPDIR folder: the check still runs" "$?|$(cat "${T}/seen-cwd")" "0|$(cd "${T}/nr" && pwd -P)"
echo b >>"${T}/nr/a.md"
err="$(cd "${T}/nr" && TMPDIR="${T}/hooktmp" "${FX}/hooks/notes-pre-commit" 2>&1)"; is "285: a staged file with unstaged changes: refused, named" "$?|$(grep -cx '  a.md' <<<"${err}")" "1|1"
is "285: the notes hook needs no temp file of its own before the move" "$(sed '/^cd /,$d' "${HERE}/../hooks/notes-pre-commit" | grep -v '^#' | grep -c '<<')" 0

echo "claude-sandbox: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
