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
# factory#130 (factory#114 review I2): every delete-root entry is an absolute path,
# never ~, $HOME or any unexpanded variable, never relative or with .., never /,
# home itself or a parent of home. A refusal exits 3 and names the value.
H="${T}/home"; mkdir -p "${H}/x" "${T}/ok one" "${T}/ok2"; ln -s "${H}" "${T}/to-home"; ln -s "${T}" "${T}/to-parent"
dr() { # value-line-for-the-config -> runs delete-roots on a config holding it (HOME=${H})
  printf 'FACTORY_REPOS=( "acme/app|/w|/c" )\n%s\n' "$1" >"${T}/cfg-dr"
  ( unset FACTORY_DELETE_ROOTS; HOME="${H}" FACTORY_CONFIG="${T}/cfg-dr" "${HERE}/factory-config.sh" delete-roots )
}
# shellcheck disable=SC2034  # out, rc and want are read by ok's eval
refused() { # name config-line value-to-name
  local out rc want="'$3'"; out="$(dr "$2" 2>&1 >/dev/null)"; rc=$?
  ok "delete-roots refuses $1 (exit 3, names it)" '[[ ${rc} -eq 3 ]] && grep -qF -- "${want}" <<<"${out}"'
}
ok "delete-roots prints absolute entries one per line, a space intact" \
  '[[ "$(dr "FACTORY_DELETE_ROOTS=\"${T}/ok one:${T}/ok2\"")" == "${T}/ok one"$'"'"'\n'"'"'"${T}/ok2" ]]'
ok "delete-roots with no value prints nothing, exit 0" '[[ -z "$(dr "")" ]]'
ok "delete-roots skips an empty entry" '[[ "$(dr "FACTORY_DELETE_ROOTS=\"${T}/ok2::\"")" == "${T}/ok2" ]]'
refused "a bare ~"                    'FACTORY_DELETE_ROOTS="~"'                    '~'
# shellcheck disable=SC2088  # a literal ~ is the input under test
refused "~/x"                         'FACTORY_DELETE_ROOTS="~/x"'                  '~/x'
refused "~ after a colon (I2)"        'FACTORY_DELETE_ROOTS="/tmp/x:~"'             '~'
refused "a ~ inside a path"           'FACTORY_DELETE_ROOTS="/a/~b"'                '/a/~b'
refused "a literal \$HOME"            "FACTORY_DELETE_ROOTS='\$HOME/x'"             '$HOME/x'
refused "a literal \${HOME}"          "FACTORY_DELETE_ROOTS='\${HOME}'"             '${HOME}'
refused "any unexpanded variable"     "FACTORY_DELETE_ROOTS='/a/\$FOO'"             '/a/$FOO'
refused "a relative path"             'FACTORY_DELETE_ROOTS="rel/x"'                'rel/x'
refused "a ./ path"                   'FACTORY_DELETE_ROOTS="./x"'                  './x'
refused "a .. component"              'FACTORY_DELETE_ROOTS="/tmp/.."'              '/tmp/..'
refused "/"                           'FACTORY_DELETE_ROOTS="/"'                    '/'
refused "//"                          'FACTORY_DELETE_ROOTS="//"'                   '//'
refused "home itself"                 "FACTORY_DELETE_ROOTS=\"${H}\""               "${H}"
refused "home with a trailing /"      "FACTORY_DELETE_ROOTS=\"${H}/\""              "${H}/"
refused "home spelled with /./"       "FACTORY_DELETE_ROOTS=\"${T}/./home\""        "${T}/./home"
refused "a parent of home"            "FACTORY_DELETE_ROOTS=\"${T}\""               "${T}"
refused "a link to home"              "FACTORY_DELETE_ROOTS=\"${T}/to-home\""       "${T}/to-home"
refused "a link to a parent of home"  "FACTORY_DELETE_ROOTS=\"${T}/to-parent\""     "${T}/to-parent"
# Review attempt 1 (PR #131): another spelling of the same folder, judged by inode.
# A case-insensitive file system (APFS) and the macOS firmlink each name home by a
# path the string compare missed; each case runs only where the spelling names it.
UH="${T}/HOME"; UP="$(tr '[:lower:]' '[:upper:]' <<<"${T}")"; FL="/System/Volumes/Data$(cd "${H}" && pwd -P)"
if [[ "${UH}" -ef "${H}" ]]; then refused "home in other letter case" "FACTORY_DELETE_ROOTS=\"${UH}\"" "${UH}"; fi
if [[ "${UP}" -ef "${T}" ]]; then refused "a parent of home in other letter case" "FACTORY_DELETE_ROOTS=\"${UP}\"" "${UP}"; fi
if [[ "${FL}" -ef "${H}" ]]; then refused "home through the firmlink" "FACTORY_DELETE_ROOTS=\"${FL}\"" "${FL}"; fi
if [[ "${FL%/home}" -ef "${T}" ]]; then refused "a parent of home through the firmlink" "FACTORY_DELETE_ROOTS=\"${FL%/home}\"" "${FL%/home}"; fi
if [[ "${FL}" -ef "${H}" ]]; then refused "the data volume's root, which holds home through the firmlink" 'FACTORY_DELETE_ROOTS="/System/Volumes/Data"' "/System/Volumes/Data"; fi
if [[ "${FL}" -ef "${H}" ]]; then refused "/System/Volumes, above the firmlink's target" 'FACTORY_DELETE_ROOTS="/System/Volumes"' "/System/Volumes"; fi
# Review attempt 2 (PR #131): macOS's magic root folders reach home without
# sharing an inode with / (/.nofollow/Users/<me> is home); any top-level dot folder
# is refused. And with no home to compare by inode, no entry is accepted.
refused "/.nofollow"                  'FACTORY_DELETE_ROOTS="/.nofollow"'           '/.nofollow'
refused "/.resolve"                   'FACTORY_DELETE_ROOTS="/.resolve"'            '/.resolve'
refused "/.vol/1"                     'FACTORY_DELETE_ROOTS="/tmp/ok:/.vol/1"'      '/.vol/1'
ok "delete-roots refuses any entry when HOME doesn't exist (exit 3)" \
  '( printf "FACTORY_REPOS=()\nFACTORY_DELETE_ROOTS=\"/tmp/ok\"\n" >"${T}/cfg-nh"; HOME="${T}/no-home" FACTORY_CONFIG="${T}/cfg-nh" "${HERE}/factory-config.sh" delete-roots >/dev/null 2>&1; [[ $? -eq 3 ]] )'
ok "with no entries, a missing HOME is no error" \
  '( printf "FACTORY_REPOS=()\n" >"${T}/cfg-nh0"; unset FACTORY_DELETE_ROOTS; HOME="${T}/no-home" FACTORY_CONFIG="${T}/cfg-nh0" "${HERE}/factory-config.sh" delete-roots >/dev/null 2>&1 )'
ok "a folder inside home is allowed" '[[ "$(dr "FACTORY_DELETE_ROOTS=\"${H}/x\"")" == "${H}/x" ]]'
ok "delete-roots refuses a ~ seeded from the environment (exit 3)" \
  '( printf "FACTORY_REPOS=()\n" >"${T}/cfg-env"; HOME="${H}" FACTORY_DELETE_ROOTS="~" FACTORY_CONFIG="${T}/cfg-env" "${HERE}/factory-config.sh" delete-roots >/dev/null 2>&1; [[ $? -eq 3 ]] )'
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
# factory#114 review N2: an empty config names a real position, line 1, not line 0.
cfg_case "an empty config" 3 'case.config:1: no key is set' ""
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
# factory#114 review attempt 2 I1: a control character after a backslash in a word.
cfg_case "I1: a backslash then a tab inside a word" 3 'case.config:1: .*FACTORY_HOME' "FACTORY_HOME=/a\\${TB}b
"
# factory#134 review attempt 1 F1: a newline inside a double-quoted value or a
# FACTORY_REPOS entry is a control character too, refused (exit 3) before any
# root or eval'able line is printed: a newline there would print one more root
# (roots, clones, the deletion guard, the sandbox) or a line continuation.
NL=$'\n'
cfg_case "F1': a newline inside a quoted value" 3 'case.config:1: a control character in the value of FACTORY_HOME' "FACTORY_HOME=\"/a${NL}/b\"
"
cfg_case "F1': a newline inside a FACTORY_REPOS entry" 3 'case.config:1: a FACTORY_REPOS entry must be .*control character' "FACTORY_REPOS=( \"a/b|/w|/c${NL}/injected\" )
"
cfg_case "F1': a newline inside an entry on a continuation line" 3 'case.config:2: a FACTORY_REPOS entry must be' "FACTORY_REPOS=(
  \"a/b|/w${NL}/injected|/c\"
)
"
cfg_case "F1': a carriage return inside a quoted value" 3 'case.config:1: a control character' "$(printf 'FACTORY_HOME="/a\rb"')
"
printf 'FACTORY_REPOS=( "a/b|/w|/c\n/injected-clone" )\n' >"${T}/nlc.config"
printf 'FACTORY_REPOS=( "a/b|/w\n/injected-root|/c" )\n' >"${T}/nlr.config"
for sub in roots clones "locate a/b#1"; do
  for c in nlc nlr; do
    # shellcheck disable=SC2086  # sub is a subcommand and its argument
    out="$(FACTORY_CONFIG="${T}/${c}.config" "${HERE}/factory-config.sh" ${sub} 2>/dev/null)"; rc=$?
    if [[ ${rc} -eq 3 && -z "${out}" ]]; then r=0; else r=1; fi
    res "F1': ${sub} on an entry holding a newline (${c}): exit 3, no root printed (got ${rc}: ${out//${NL}/|})" "${r}"
  done
done
# The environment fills absent keys (D6): a newline there is refused too.
printf 'FACTORY_REPOS=( "a/b|/w|/c" )\n' >"${T}/nlenv.config"
out="$(FACTORY_SCRATCH_ROOT="/a${NL}/injected" FACTORY_CONFIG="${T}/nlenv.config" "${HERE}/factory-config.sh" env 2>"${T}/nlenv.err")"; rc=$?
if [[ ${rc} -eq 3 && -z "${out}" ]] && grep -q 'FACTORY_SCRATCH_ROOT' "${T}/nlenv.err"; then r=0; else r=1; fi
res "F1': a newline in a value from the environment: exit 3 naming the key, nothing printed (got ${rc})" "${r}"
out="$(FACTORY_PROMPTS="/a$(printf '\033')b" FACTORY_CONFIG="${T}/nlenv.config" "${HERE}/factory-config.sh" roots 2>/dev/null)"; rc=$?
if [[ ${rc} -eq 3 && -z "${out}" ]]; then r=0; else r=1; fi
res "F1': an escape character in a value from the environment: exit 3 (got ${rc})" "${r}"
# factory#134 review attempt 2 F1 (orchestrator decision, 2026-12-10): a value,
# an entry and a value from the environment hold only printable ASCII
# (0x20-0x7E). Every other character, all non-ASCII included, is refused
# (exit 3) naming its line and column. The UTF-8 bytes are written with printf
# so this file stays ASCII: U+2028 (line separator), U+FDD0 (a noncharacter),
# U+E0041 (a tag character) and U+00E9 (e acute, to show plain non-ASCII is
# refused too).
cfg_case "F1'': U+2028 in a quoted value" 3 'case.config:1: column 17: U\+2028, a character outside printable ASCII, in the value of FACTORY_HOME' "$(printf 'FACTORY_HOME="/a\342\200\250b"')
"
cfg_case "F1'': a noncharacter in an entry" 3 'case.config:1: column 24: U\+FDD0, a character outside printable ASCII, in a FACTORY_REPOS entry' "$(printf 'FACTORY_REPOS=( "a/b|/w\357\267\220|/c" )')
"
cfg_case "F1'': a tag character in a bare word" 3 'case.config:1: column 16: U\+E0041, a character outside printable ASCII, in the value of FACTORY_HOME' "$(printf 'FACTORY_HOME=/a\363\240\201\201b')
"
cfg_case "F1'': e acute in a quoted value" 3 'case.config:1: column 19: U\+00E9, a character outside printable ASCII, in the value of FACTORY_HOME' "$(printf 'FACTORY_HOME="/caf\303\251"')
"
printf 'FACTORY_REPOS=( "a/b|/w\303\251|/c" "a/c|/w2|/c2" )\n' >"${T}/na.config"
out="$(FACTORY_CONFIG="${T}/na.config" "${HERE}/factory-config.sh" roots 2>/dev/null)"; rc=$?
if [[ ${rc} -eq 3 && -z "${out}" ]]; then r=0; else r=1; fi
res "F1'': roots on an entry holding e acute: exit 3, no root printed (got ${rc})" "${r}"
for v in '\342\200\250' '\357\267\220' '\363\240\201\201' '\303\251'; do
  # shellcheck disable=SC2059  # v is a printf escape on purpose
  out="$(FACTORY_SCRATCH_ROOT="$(printf "/a${v}")" FACTORY_CONFIG="${T}/nlenv.config" "${HERE}/factory-config.sh" env 2>"${T}/naenv.err")"; rc=$?
  if [[ ${rc} -eq 3 && -z "${out}" ]] && grep -q 'FACTORY_SCRATCH_ROOT.*character 3 (U+' "${T}/naenv.err"; then r=0; else r=1; fi
  res "F1'': ${v} in a value from the environment: exit 3 naming the key and position (got ${rc})" "${r}"
done
# factory#134 review attempt 3 F1: C0, DEL, C1 and invalid UTF-8 name their
# line and column too, and invalid UTF-8 gets its own message and the right
# line, also inside a multi-line FACTORY_REPOS list.
cfg_case "F1 (attempt 3): C1 in a quoted value names its column" 3 'case.config:1: .*column 17: U\+0085 \(a control character\)' "$(printf 'FACTORY_HOME="/a\302\205b"')
"
cfg_case "F1 (attempt 3): C1 in an entry names its column" 3 'case.config:1: .*column 24: U\+0085 \(a control character\)' "$(printf 'FACTORY_REPOS=( "a/b|/w\302\205|/c" )')
"
cfg_case "F1 (attempt 3): an escape character names its column" 3 'case.config:1: .*column 17: U\+001B \(a control character\)' "$(printf 'FACTORY_HOME="/a\033b"')
"
cfg_case "F1 (attempt 3): invalid UTF-8 in a value names the byte and its column" 3 'case.config:2: column 17: the byte 0xFF \(not valid UTF-8\)' "$(printf 'FACTORY_REPOS=()\nFACTORY_HOME="/a\377b"')
"
cfg_case "F1 (attempt 3): invalid UTF-8 in a multi-line list names its line" 3 'case.config:3: column 14: the byte 0xFF \(not valid UTF-8\)' "$(printf 'FACTORY_REPOS=(\n  "a/b|/w|/c"\n  "a/c|/w2|/c\377"\n)')
"
for v in '\302\205' '\377' '\033'; do
  # shellcheck disable=SC2059  # v is a printf escape on purpose
  out="$(FACTORY_SCRATCH_ROOT="$(printf "/a${v}b")" FACTORY_CONFIG="${T}/nlenv.config" "${HERE}/factory-config.sh" env 2>"${T}/naenv.err")"; rc=$?
  if [[ ${rc} -eq 3 && -z "${out}" ]] && grep -q 'FACTORY_SCRATCH_ROOT.*character 3 (' "${T}/naenv.err"; then r=0; else r=1; fi
  res "F1 (attempt 3): ${v} in a value from the environment: exit 3 naming the key and position (got ${rc})" "${r}"
done
# A comment may hold any character except a newline (a tab and C1 included);
# invalid UTF-8 and other C0 controls or DEL are refused on any line. The
# printable-ASCII rule is for values and entries (review attempt 3 F2).
cfg_case "F1'': non-ASCII in a comment is accepted" 0 '' "$(printf '# caf\303\251 \342\200\250\nFACTORY_REPOS=( "a/b|/w|/c" ) # na\303\257ve')
"
# factory#134 review attempt 1 F2: a ~ inside double quotes is a literal
# character, as when main's reader sourced the file (bash does no tilde
# expansion inside double quotes); env quotes it as bash 5's printf %q does
# (\~ at the start and after : or =), so a caller that evals it never expands home.
# shellcheck disable=SC2088  # literal ~ under test
printf 'FACTORY_SCRATCH_ROOT="~/x"\nFACTORY_PROMPTS="/p:~"\nFACTORY_REPORTS="/a=~b"\nFACTORY_NOTES_REPO="/x~y"\n' >"${T}/tilde.config"
out="$(FACTORY_CONFIG="${T}/tilde.config" "${HERE}/factory-config.sh" env)"; rc=$?
for want in 'FACTORY_SCRATCH_ROOT=\~/x' 'FACTORY_PROMPTS=/p:\~' 'FACTORY_REPORTS=/a=\~b' 'FACTORY_NOTES_REPO=/x~y'; do
  if [[ ${rc} -eq 0 ]] && grep -qxF -- "${want}" <<<"${out}"; then r=0; else r=1; fi
  res "F2: a ~ inside double quotes reads literally and prints as bash 5 does: ${want}" "${r}"
done
got="$(eval "$(grep '^FACTORY_SCRATCH_ROOT=' <<<"${out}")"; printf '%s' "${FACTORY_SCRATCH_ROOT}")"
# shellcheck disable=SC2088  # literal ~ expected
if [[ "${got}" == '~/x' ]]; then r=0; else r=1; fi; res "F2: eval of env keeps the ~ literal, never home (got ${got})" "${r}"
# shellcheck disable=SC2088  # literal ~ under test
out="$(FACTORY_PROMPTS='~/fromenv' FACTORY_CONFIG="${T}/nlenv.config" "${HERE}/factory-config.sh" env | grep '^FACTORY_PROMPTS=')"
if [[ "${out}" == 'FACTORY_PROMPTS=\~/fromenv' ]]; then r=0; else r=1; fi; res "F2: a ~ from the environment prints as \\~ (got ${out})" "${r}"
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
# factory#134 Q2, Q3: the wrapper finds bin/factory relative to the clone,
# whatever PATH holds, and through a symlink or a bare `bash factory-config.sh`
# call from scripts/. `env` prints FACTORY_HOME only from the Go reader (#114 D7).
ln -s "${HERE}/factory-config.sh" "${T}/fc-link"
got="$(PATH=/usr/bin:/bin "${T}/fc-link" env | grep -c '^FACTORY_HOME=')"
if [[ "${got}" == 1 ]]; then r=0; else r=1; fi; res "Q3: a symlink to the wrapper reaches bin/factory (PATH without it)" "${r}"
got="$(cd "${HERE}" && PATH=/usr/bin:/bin bash factory-config.sh env | grep -c '^FACTORY_HOME=')"
if [[ "${got}" == 1 ]]; then r=0; else r=1; fi; res "Q3: bash factory-config.sh from scripts/ reaches bin/factory" "${r}"
mkdir -p "${T}/nobin/scripts"; cp "${HERE}/factory-config.sh" "${T}/nobin/scripts/"
"${T}/nobin/scripts/factory-config.sh" env >/dev/null 2>&1; rc=$?
if [[ ${rc} -eq 127 ]]; then r=0; else r=1; fi; res "Q2: no bin/factory next to the clone exits 127 (got ${rc})" "${r}"
# factory#134 (ADR-001 D5): the pin. A tree with the real wrapper and binary and
# a fixture factory.yaml; the wrapper sets FACTORY_CLONE to that tree.
own="$("${HERE}/../bin/factory" version)"
mkdir -p "${T}/pin/scripts" "${T}/pin/bin"; cp "${HERE}/factory-config.sh" "${T}/pin/scripts/"; cp "${HERE}/../bin/factory" "${T}/pin/bin/"
printf 'tooling:\n  factory:\n    version: %s\n' "${own}" >"${T}/pin/factory.yaml"
"${T}/pin/scripts/factory-config.sh" roots >/dev/null 2>&1; rc=$?
if [[ ${rc} -eq 0 ]]; then r=0; else r=1; fi; res "D5: the pin matches the binary: the config is read (got ${rc})" "${r}"
FACTORY_CONFIG="${T}/none" "${T}/pin/scripts/factory-config.sh" roots >/dev/null 2>&1; rc=$?
if [[ ${rc} -eq 2 ]]; then r=0; else r=1; fi; res "D5: the pin matches, no config: still 2 (got ${rc})" "${r}"
printf 'tooling:\n  factory:\n    version: 99.0.0\n' >"${T}/pin/factory.yaml"
err="$(FACTORY_CONFIG="${T}/none" "${T}/pin/scripts/factory-config.sh" roots 2>&1 >/dev/null)"; rc=$?
if [[ ${rc} -eq 3 && "${err}" == *"99.0.0"* && "${err}" == *"this binary is ${own}"* ]]; then r=0; else r=1; fi
res "D5: the pin differs: 3 before the config is read, naming both (got ${rc}: ${err})" "${r}"
printf 'stages: {}\n' >"${T}/pin/factory.yaml"
err="$("${T}/pin/scripts/factory-config.sh" roots 2>&1 >/dev/null)"; rc=$?
if [[ ${rc} -eq 3 && "${err}" == *"this binary is ${own}"* ]]; then r=0; else r=1; fi; res "D5: no pin in factory.yaml: 3, naming the binary's version (got ${rc})" "${r}"
mv "${T}/pin/factory.yaml" "${T}/pin/factory.yaml.off" || exit 2
"${T}/pin/scripts/factory-config.sh" roots >/dev/null 2>&1; rc=$?
if [[ ${rc} -eq 3 ]]; then r=0; else r=1; fi; res "D5: no factory.yaml at all: 3 (got ${rc})" "${r}"
env -u FACTORY_CLONE "${T}/pin/bin/factory" config roots >/dev/null 2>&1; rc=$?
if [[ ${rc} -eq 0 ]]; then r=0; else r=1; fi; res "D5: no FACTORY_CLONE (factory from PATH): no pin check (got ${rc})" "${r}"
got="$("${T}/pin/scripts/factory-config.sh" --help 2>/dev/null | grep -c 'FACTORY_DELETE_ROOTS=<dir>:<dir>')"
if [[ "${got}" == 1 ]]; then r=0; else r=1; fi; res "the contract moved to factory config --help, which needs no pin" "${r}"
if [[ "$("${HERE}/../bin/factory" version)" == "$("${HERE}/../bin/factory" pin "${HERE}/../factory.yaml")" ]]; then r=0; else r=1; fi
res "make install stamped bin/factory with factory.yaml's pin" "${r}"
echo "factory-config: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
