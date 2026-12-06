#!/usr/bin/env bash
# Tests for scripts/factory-config.sh. The output is eval'd by the entry skill,
# so paths with spaces must survive (the first /factory-run broke on one).
# Usage: scripts/tests/factory-config.test.sh
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
cat >"${T}/config" <<'CFG'
FACTORY_REPOS=( "acme/app|/notes/My Vault/App work|/src/app" )
PUBLIC_ARTIFACT_DENY_FILE="/notes/My Vault/deny list.txt"
CFG
export FACTORY_CONFIG="${T}/config"
pass=0; fail=0
ok() { if eval "$2"; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi; printf '%-4s %s\n' "${s}" "$1"; }
ok "locate output evals, path with spaces intact" \
  'eval "$("${HERE}/factory-config.sh" locate acme/app#7)" && [[ "${manifest}" == "/notes/My Vault/App work/7/manifest.md" && "${clone}" == /src/app ]]'
ok "env output evals, deny path with spaces intact" \
  'eval "$("${HERE}/factory-config.sh" env)" && [[ "${PUBLIC_ARTIFACT_DENY_FILE}" == "/notes/My Vault/deny list.txt" ]]'
ok "unknown repo exits 1" '! "${HERE}/factory-config.sh" locate acme/other#7 2>/dev/null; [[ $? -eq 0 ]] && { "${HERE}/factory-config.sh" locate acme/other#7 >/dev/null 2>&1; [[ $? -eq 1 ]]; }'
ok "no config exits 2" '( FACTORY_CONFIG="${T}/none" "${HERE}/factory-config.sh" roots >/dev/null 2>&1; [[ $? -eq 2 ]] )'
# --- factory#114: the config is data, never run -------------------------------
res() { # name status: count and print a result
  if [[ "$2" -eq 0 ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi; printf '%-4s %s\n' "${s}" "$1"
}
# cfg_case NAME EXPECTED_RC PATTERN CONTENT: write CONTENT as a config, run
# `roots`, and require the exit code and a stderr line matching PATTERN.
cfg_case() {
  local name="$1" want="$2" pat="$3" body="$4" err rc
  printf '%s' "${body}" >"${T}/case.config"
  err="$(FACTORY_CONFIG="${T}/case.config" "${HERE}/factory-config.sh" roots 2>&1 >/dev/null)"; rc=$?
  [[ ${rc} -eq ${want} ]] && grep -qE -- "${pat}" <<<"${err}"; res "${name}: exit ${want}, says '${pat}'" $?
}
no_marker() { if [[ ! -e "${T}/marker" ]]; then r=0; else r=1; fi; res "$1: no marker" "${r}"; rm -f "${T}/marker"; }
M="${T}/marker"
cfg_case "a command line does not run" 3 'case.config:2: not a comment or a KEY=VALUE line' \
  "PUBLIC_ARTIFACT_DENY_FILE=\"/d\"
touch \"${M}\"
"
no_marker "a command line does not run"
cfg_case "\$(...) in a value is not expanded" 3 'case.config:1: .*PUBLIC_ARTIFACT_DENY_FILE' \
  "PUBLIC_ARTIFACT_DENY_FILE=\"\$(touch ${M})\"
"
no_marker "\$(...) in a value is not expanded"
cfg_case "\$(...) as a bare value is not expanded" 3 'case.config:1: ' "FACTORY_PROMPTS=\$(touch ${M})
"
no_marker "\$(...) as a bare value"
cfg_case "a backtick in a value" 3 'case.config:1: ' "FACTORY_PROMPTS=\"\`touch ${M}\`\"
"
no_marker "a backtick in a value"
cfg_case "an empty config" 3 'case.config:0: no key is set' ""
cfg_case "comments only" 3 'case.config:2: no key is set' "# a comment

"
cfg_case "an unknown key" 3 'case.config:2: unknown key FACTORY_PROMTPS' "PUBLIC_ARTIFACT_DENY_FILE=/d
FACTORY_PROMTPS=/p
"
cfg_case "a key set twice" 3 'case.config:3: FACTORY_PROMPTS is set twice \(first at line 1\)' "FACTORY_PROMPTS=/p
PUBLIC_ARTIFACT_DENY_FILE=/d
FACTORY_PROMPTS=/q
"
cfg_case "FACTORY_REPOS set twice" 3 'case.config:2: FACTORY_REPOS is set twice' "FACTORY_REPOS=()
FACTORY_REPOS=( \"a/b|/w|/c\" )
"
cfg_case "an unclosed array" 3 'case.config:2: FACTORY_REPOS=\( is never closed' "FACTORY_REPOS=(
  \"a/b|/w|/c\"
"
cfg_case "an entry without three fields" 3 'case.config:1: a FACTORY_REPOS entry must be' "FACTORY_REPOS=( \"a/b|/w\" )
"
cfg_case "a relative path in an entry" 3 'case.config:2: a FACTORY_REPOS entry must be' "FACTORY_REPOS=(
  \"a/b|w|/c\"
)
"
cfg_case "\$ in an entry" 3 'case.config:1: a FACTORY_REPOS entry must be' "FACTORY_REPOS=( \"a/b|/w/\$(x)|/c\" )
"
cfg_case "text after the closing )" 3 'case.config:1: text after the closing' "FACTORY_REPOS=( \"a/b|/w|/c\" ) ; touch ${M}
"
no_marker "text after the closing )"
cfg_case "a single-quoted value" 3 "case.config:1: " "FACTORY_PROMPTS='/p'
"
cfg_case "a control character" 3 'case.config:1: a control character' "$(printf 'FACTORY_PROMPTS=/p\r')
"
cfg_case "export before a key" 3 'case.config:1: not a comment or a KEY=VALUE line' "export FACTORY_PROMPTS=/p
"
# factory#114 review F1: no control character inside a value, an entry or a
# word, a tab included; a tab stays allowed as whitespace outside them.
TB="$(printf '\t')"
cfg_case "F1: a tab inside a quoted value" 3 'case.config:1: a control character in the value of FACTORY_HOME' "FACTORY_HOME=\"/a${TB}b\"
"
cfg_case "F1: a tab inside a word" 3 'case.config:1: .*FACTORY_HOME' "FACTORY_HOME=/a${TB}b
"
cfg_case "F1: a tab inside a FACTORY_REPOS entry" 3 'case.config:1: a FACTORY_REPOS entry must be .*control character' "FACTORY_REPOS=( \"a/b|/w${TB}x|/c\" )
"
cfg_case "F1: a tab inside an entry on a continuation line" 3 'case.config:2: a FACTORY_REPOS entry must be' "FACTORY_REPOS=(
  \"a/b|/w|/c${TB}d\"
)
"
cfg_case "F1: an escape character inside a quoted value" 3 'case.config:1: a control character' "$(printf 'FACTORY_HOME="/a\033b"')
"
printf 'FACTORY_REPOS=(\n\t"a/b|/w|/c"\t# entry\n)\nFACTORY_HOME="/x"\t# a tab before the comment\n# a\tcomment\n' >"${T}/tabs.config"
got="$(FACTORY_CONFIG="${T}/tabs.config" "${HERE}/factory-config.sh" env | grep '^FACTORY_HOME=')"; rc=$?
if [[ ${rc} -eq 0 && "${got}" == FACTORY_HOME=/x ]]; then r=0; else r=1; fi; res "F1: a tab as whitespace outside values and in a comment still reads" "${r}"
# factory#114 review F2: the bad-value message is reachable, and the message
# itself is checked, not only file:line.
# shellcheck disable=SC2088  # the literal ~ is a bad value under test, never meant to expand
for bad in "'/p'" "\$(touch ${M})" "\`touch ${M}\`" "~/p" "\$HOME/p" "\"/p"; do
  cfg_case "F2: FACTORY_PROMPTS=${bad}" 3 'case.config:1: the value of FACTORY_PROMPTS is neither' "FACTORY_PROMPTS=${bad}
"
done
no_marker "F2: the bad values"
printf 'FACTORY_PROMPTS=\nPUBLIC_ARTIFACT_DENY_FILE=/d\n' >"${T}/emptyword.config"
got="$(FACTORY_PROMPTS=/from-env FACTORY_CONFIG="${T}/emptyword.config" "${HERE}/factory-config.sh" env | grep '^FACTORY_PROMPTS=')"; rc=$?
if [[ ${rc} -eq 0 && "${got}" == "FACTORY_PROMPTS=''" ]]; then r=0; else r=1; fi; res "F2: KEY= (an empty word) still reads as empty" "${r}"
# factory#114 review F3: a config path that is a directory is refused (exit 3),
# not a crash with exit 1 (which tracker-gh.sh's owner check reads as "repo
# not configured").
mkdir -p "${T}/cfgdir"
err="$(FACTORY_CONFIG="${T}/cfgdir" "${HERE}/factory-config.sh" locate acme/app#1 2>&1 >/dev/null)"; rc=$?
if [[ ${rc} -eq 3 && "${err}" == *"REFUSED"*"cfgdir"*"not a regular file"* ]]; then r=0; else r=1; fi; res "F3: a directory as the config: exit 3, says not a regular file (got ${rc})" "${r}"
FACTORY_CONFIG="${T}/cfgdir" "${HERE}/factory-config.sh" env >/dev/null 2>&1; rc=$?
if [[ ${rc} -eq 3 ]]; then r=0; else r=1; fi; res "F3: a directory as the config: env exit 3 too (got ${rc})" "${r}"
# What keeps working (P5): every form the real configs and the suites write.
cat >"${T}/forms.config" <<'CFG'
# a comment
FACTORY_HOME="/src/factory"   # a trailing comment
FACTORY_REPOS=(
  "acme/app|/notes/My Vault/App work|/src/app"   # an entry comment
  # a comment inside the array
  "acme/two|/w2|/c2" "acme/three|/w3|/c3"
)
PUBLIC_ARTIFACT_DENY_FILE=/notes/My\ Vault/deny\ list.txt
FACTORY_TRACKER_BUDGET=1000
FACTORY_SCRATCH_ROOT=""
CFG
got="$(FACTORY_CONFIG="${T}/forms.config" "${HERE}/factory-config.sh" roots)"
if [[ "${got}" == "/notes/My Vault/App work"$'\n'"/w2"$'\n'"/w3" ]]; then r=0; else r=1; fi; res "the known forms: roots, in order" "${r}"
got="$(FACTORY_CONFIG="${T}/forms.config" "${HERE}/factory-config.sh" clones | tail -1)"
if [[ "${got}" == /c3 ]]; then r=0; else r=1; fi; res "the known forms: clones" "${r}"
env_out="$(FACTORY_CONFIG="${T}/forms.config" "${HERE}/factory-config.sh" env)"
( eval "${env_out}"; [[ "${PUBLIC_ARTIFACT_DENY_FILE}" == "/notes/My Vault/deny list.txt" && "${FACTORY_HOME:-}" == /src/factory \
    && "${FACTORY_TRACKER_BUDGET}" == 1000 && -z "${FACTORY_SCRATCH_ROOT}" ]] )
res "the known forms: %q word decoded, FACTORY_HOME printed, empty value" $?
printf 'FACTORY_REPOS=()\nPUBLIC_ARTIFACT_DENY_FILE=/d\n' >"${T}/norepos.config"
got="$(FACTORY_CONFIG="${T}/norepos.config" "${HERE}/factory-config.sh" roots)"; rc=$?
if [[ ${rc} -eq 0 && -z "${got}" ]]; then r=0; else r=1; fi; res "FACTORY_REPOS=() is no repos: roots prints nothing, exit 0" "${r}"
err="$(FACTORY_CONFIG="${T}/norepos.config" "${HERE}/factory-config.sh" locate acme/app#1 2>&1 >/dev/null)"; rc=$?
if [[ ${rc} -eq 1 && "${err}" == *"is not in FACTORY_REPOS"* ]]; then r=0; else r=1; fi; res "FACTORY_REPOS=() is no repos: locate exits 1, not a crash" "${r}"
printf 'PUBLIC_ARTIFACT_DENY_FILE=/d\n' >"${T}/nokey.config"
FACTORY_CONFIG="${T}/nokey.config" "${HERE}/factory-config.sh" roots >/dev/null 2>&1; rc=$?
if [[ ${rc} -eq 3 ]]; then r=0; else r=1; fi; res "no FACTORY_REPOS line: roots refused with exit 3 (D5 a)" "${r}"
got="$(FACTORY_CONFIG="${T}/nokey.config" "${HERE}/factory-config.sh" env | head -1)"
if [[ "${got}" == PUBLIC_ARTIFACT_DENY_FILE=/d ]]; then r=0; else r=1; fi; res "no FACTORY_REPOS line: env still works" "${r}"
got="$(FACTORY_PROMPTS=/from-env FACTORY_CONFIG="${T}/nokey.config" "${HERE}/factory-config.sh" env | grep '^FACTORY_PROMPTS=')"
if [[ "${got}" == FACTORY_PROMPTS=/from-env ]]; then r=0; else r=1; fi; res "an environment value fills a key the config leaves out (D6 a)" "${r}"
echo "factory-config: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
