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
# shellcheck source=/dev/null  # scripts/lib/tmp.sh, a dynamic path (as in factory-config.sh)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2   # tmp_dir / tmp_file (#68)
tmp_dir T "${base}"; trap 'rm -rf "${T}"' EXIT

# The fixture world: a notes repo with a work root, prompts and reports; a clone;
# a scratch root; an extra delete root; a "per-user temp" folder to deny.
N="${T}/notes"; C="${T}/app"; SR="${T}/scratchroot"; X1="${T}/extra1"; X2="${T}/extra2"; UT="${T}/usertmp"
mkdir -p "${N}/work" "${N}/prompts" "${N}/reports" "${C}" "${SR}" "${X1}" "${X2}" "${UT}" "${T}/home"
cat >"${T}/config" <<EOF
FACTORY_REPOS=( "acme/app|${N}/work|${C}" )
FACTORY_NOTES_REPO="${N}"
FACTORY_PROMPTS="${N}/prompts"
FACTORY_REPORTS="${N}/reports"
FACTORY_SCRATCH_ROOT="${SR}"
FACTORY_DELETE_ROOTS="${X1}:${X2}"
EOF
export FACTORY_CONFIG="${T}/config" HOME="${T}/home" CLAUDE_SANDBOX_USER_TEMP="${UT}"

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
is "a new session: the derived folder (/ and _ as -)" "$(cat "${EF2}")" "export TMPDIR=${SR}/-Users-someone-my-proj/sess-2/scratchpad/tmp"
[[ -d "${SR}/-Users-someone-my-proj/sess-2/scratchpad/tmp" ]]; is "the derived tmp folder is created" "$?" 0
EF3="${T}/env3"; : >"${EF3}"
pl '../../etc' /x | CLAUDE_ENV_FILE="${EF3}" "${H}" 2>/dev/null; is "a session id with a path in it: exit 0" "$?" 0
is "a session id with a path in it: nothing written" "$(wc -c <"${EF3}" | tr -d ' ')" 0
pl sess-3 /x | FACTORY_CONFIG="${T}/missing" CLAUDE_ENV_FILE="${EF3}" "${H}" 2>/dev/null; is "no config: exit 0" "$?" 0
is "no config: nothing written" "$(wc -c <"${EF3}" | tr -d ' ')" 0
pl sess-3 /x | env -u CLAUDE_ENV_FILE "${H}" 2>/dev/null; is "no CLAUDE_ENV_FILE: exit 0" "$?" 0
SPACE="${T}/scratch root"; mkdir -p "${SPACE}"; sed "s#^FACTORY_SCRATCH_ROOT=.*#FACTORY_SCRATCH_ROOT=\"${SPACE}\"#" "${T}/config" >"${T}/config-sp"
EF4="${T}/env4"; : >"${EF4}"
pl sess-4 /p | FACTORY_CONFIG="${T}/config-sp" CLAUDE_ENV_FILE="${EF4}" "${H}" 2>/dev/null
is "a scratch root with a space: the line is shell-quoted" "$(bash -c "source '${EF4}'; printf %s \"\${TMPDIR}\"")" "${SPACE}/-p/sess-4/scratchpad/tmp"

echo "claude-sandbox: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
