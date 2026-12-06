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
echo "factory-config: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
