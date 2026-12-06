#!/usr/bin/env bash
# Shared sources read correctly in any repo (factory#108; the "Shared scripts"
# section of standards/hooks-and-checks.md). The table is read from that section:
#   every line of the section that starts with '|' is a table line. The first is
#   the header (File | Used by), the second the separator; every other one is a
#   row whose File cell is one or more backticked relative paths, comma-separated,
#   and whose Used by cell is not empty. A line in any other shape FAILS, naming
#   its line number and text (factory#108 review I1, K1: never skipped).
# For every listed file:
#   (a) the file exists and can be read;
#   (b) it carries no bare issue reference: a '#' and digits not preceded by a
#       letter, digit, '_', '/', '#' or '-' (write factory#68, not #68: copied
#       into another repo, #68 names that repo's issue). '${#1}' or '#336699'
#       also match: the check fails safe, so reword such a line;
#   (c) every file it loads is in the table too, so a consuming repo knows to
#       keep it as a pinned copy (factory#108 review I2). Loads it finds:
#       - shell: '.' or 'source' as a command word anywhere on a line (at its
#         start, or after ; & | ( { ! a backtick, '$(', a keyword such as if,
#         then, do, else, or command/builtin/exec, or VAR=value prefixes), with
#         continuation lines joined. The argument must be written
#         "${BASH_SOURCE%/*}/<path>", "${BASH_SOURCE[0]%/*}/<path>" or
#         "$(dirname "${BASH_SOURCE[0]}")/<path>" (quotes anywhere); it is
#         resolved against the file's own folder. Any other argument (${HERE}/x,
#         a bare or absolute path, a variable) FAILS as unresolvable;
#       - a '# shellcheck source=<path>' directive: the path must be listed;
#       - Python: 'import a, b' and 'from a import ...' whose first module names
#         a sibling a.py or package a/: a.py must be listed, a package FAILS; a
#         relative import ('from . import', 'from .a import') and a dynamic load
#         (__import__, importlib, runpy, exec(open) FAIL as unresolvable.
#       Running another script (bash x.sh, python3 x.py) is not a load and is not
#       checked here.
# An unreadable standard, a missing section or a table with no rows fails (K1).
# Fixtures pin the pattern, the table reader and each load form.
# Usage: scripts/tests/shared-sources.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
ROOT="${HERE}/.."
STD_REL="standards/hooks-and-checks.md"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
pass=0; fail=0
result() { # ok name
  if [[ "$1" -eq 1 ]]; then pass=$((pass+1)); printf 'PASS %s\n' "$2"; else fail=$((fail+1)); printf 'FAIL %s\n' "$2"; fi
}
# The pattern, as an ERE for grep -E.
BARE='(^|[^A-Za-z0-9_/#-])#[0-9]+'
is_bare() { printf '%s\n' "$1" | grep -qE -- "${BARE}"; }

# --- The table reader --------------------------------------------------------
BT='`'
CELL_PATH="${BT}[A-Za-z0-9._/-]+${BT}"
ROW_RE="^[[:space:]]*\\|[[:space:]]*(${CELL_PATH}([[:space:]]*,[[:space:]]*${CELL_PATH})*)[[:space:]]*\\|([^|]*[^|[:space:]][^|]*)\\|[[:space:]]*\$"
HEAD_RE='^[[:space:]]*\|[[:space:]]*File[[:space:]]*\|[[:space:]]*Used by[[:space:]]*\|[[:space:]]*$'
SEP_RE='^[[:space:]]*\|[[:space:]]*:?-+:?[[:space:]]*\|[[:space:]]*:?-+:?[[:space:]]*\|[[:space:]]*$'

# read_table STD: prints "OK<TAB>path" per listed path, "BAD<TAB>message" per line
# it can't parse.
read_table() {
  local std="$1" n line i=0 cell p
  while IFS=$'\t' read -r n line; do
    i=$((i+1))
    if [[ "${i}" -eq 1 ]]; then
      [[ "${line}" =~ ${HEAD_RE} ]] || printf 'BAD\tline %s is not the header "| File | Used by |": %s\n' "${n}" "${line}"
      continue
    fi
    if [[ "${i}" -eq 2 ]]; then
      [[ "${line}" =~ ${SEP_RE} ]] || printf 'BAD\tline %s is not the separator row: %s\n' "${n}" "${line}"
      continue
    fi
    if [[ ! "${line}" =~ ${ROW_RE} ]]; then
      printf 'BAD\tline %s: cannot read the row (File cell must be backticked relative paths, comma-separated; two cells): %s\n' "${n}" "${line}"
      continue
    fi
    cell="${BASH_REMATCH[1]}"
    while IFS= read -r p; do
      p="${p//${BT}/}"
      if [[ "${p}" == /* || "/${p}/" == */../* || "/${p}/" == */./* ]]; then
        printf 'BAD\tline %s: path %s is not a plain repo-relative path: %s\n' "${n}" "${p}" "${line}"
      else
        printf 'OK\t%s\n' "${p}"
      fi
    done < <(printf '%s\n' "${cell}" | grep -oE "${CELL_PATH}")
  done < <(awk '/^## Shared scripts[[:space:]]*$/ {s=1; next} s && /^## / {s=0} s && /^[[:space:]]*\|/ {print NR "\t" $0}' "${std}")
}

# --- The load finder ---------------------------------------------------------
# normpath DIR REL: DIR/REL with . and .. removed (DIR repo-relative, may be "").
# Fails on a path that climbs above the repo root.
normpath() {
  local IFS=/ part out=()
  # shellcheck disable=SC2206  # split on / on purpose; callers pass [A-Za-z0-9._/-] only
  local parts=($1 $2)
  for part in "${parts[@]}"; do
    case "${part}" in
      ''|.) ;;
      ..) if [[ ${#out[@]} -gt 0 ]]; then unset 'out[${#out[@]}-1]'; else return 1; fi ;;
      *) out+=("${part}") ;;
    esac
  done
  printf '%s\n' "${out[*]}"
}

# shell_word TEXT: the first shell word of TEXT (quotes, ${ } and $( ) kept whole).
shell_word() {
  local s="$1" acc="" c q="" depth=0 i
  for (( i=0; i<${#s}; i++ )); do
    c="${s:i:1}"
    if [[ -n "${q}" ]]; then
      acc+="${c}"; [[ "${c}" == "${q}" ]] && q=""; continue
    fi
    case "${c}" in
      \"|\') q="${c}"; acc+="${c}" ;;
      '('|'{') depth=$((depth+1)); acc+="${c}" ;;
      ')'|'}') if [[ ${depth} -eq 0 ]]; then break; fi; depth=$((depth-1)); acc+="${c}" ;;
      ' '|$'\t'|';'|'&'|'|') if [[ ${depth} -eq 0 ]]; then break; fi; acc+="${c}" ;;
      *) acc+="${c}" ;;
    esac
  done
  printf '%s\n' "${acc}"
}

KW='(if|then|do|else|elif|while|until|command|builtin|exec|time|!)'
ASSIGN='[A-Za-z_][A-Za-z0-9_]*=[^[:space:]]*'
LOAD_RE="(^|[;&|({!${BT}]|\\\$\\()[[:space:]]*((${KW}|${ASSIGN})[[:space:]]+)*(\\.|source)[[:space:]]+"

# resolve_shell_arg FILE WORD: prints the repo-relative path, or fails.
resolve_shell_arg() {
  local file="$1" w="${2//\"/}" rest dir
  w="${w//\'/}"
  # The prefixes are literal text, not expansions.
  # shellcheck disable=SC2016
  case "${w}" in
    '${BASH_SOURCE%/*}'/*) rest="${w#'${BASH_SOURCE%/*}'}" ;;
    '${BASH_SOURCE[0]%/*}'/*) rest="${w#'${BASH_SOURCE[0]%/*}'}" ;;
    '$(dirname ${BASH_SOURCE[0]})'/*) rest="${w#'$(dirname ${BASH_SOURCE[0]})'}" ;;
    *) return 1 ;;
  esac
  [[ "${rest}" =~ ^/[A-Za-z0-9._/-]+$ ]] || return 1
  dir="${file%/*}"; [[ "${dir}" == "${file}" ]] && dir=""
  normpath "${dir}" "${rest}"
}

# loads ROOT FILE: prints "OK<TAB>path<TAB>where" per load it resolves and
# "BAD<TAB>message" per load it can't.
loads() {
  local root="$1" f="$2" p="$1/$2" n line rest word target mod m
  if [[ "${f}" == *.py ]]; then
    while IFS=: read -r n line; do
      if [[ "${line}" =~ (__import__|importlib|runpy|exec\(open) ]]; then
        printf 'BAD\t%s:%s: dynamic load, cannot resolve: %s\n' "${f}" "${n}" "${line}"; continue
      fi
      [[ "${line}" =~ ^[[:space:]]*(import|from)[[:space:]]+(.*)$ ]] || continue
      rest="${BASH_REMATCH[2]}"
      if [[ "${BASH_REMATCH[1]}" == from ]]; then rest="${rest%%[[:space:]]import*}"; else rest="${rest%%#*}"; fi
      while IFS= read -r mod; do
        mod="${mod#"${mod%%[![:space:]]*}"}"; mod="${mod%%[[:space:]]*}"
        [[ -n "${mod}" ]] || continue
        if [[ "${mod}" == .* ]]; then printf 'BAD\t%s:%s: relative import, cannot resolve: %s\n' "${f}" "${n}" "${line}"; continue; fi
        m="${mod%%.*}"
        if [[ -d "$(dirname "${p}")/${m}" ]]; then
          printf 'BAD\t%s:%s: imports the package %s; list its files and load them by path: %s\n' "${f}" "${n}" "${m}" "${line}"
        elif target="$(normpath "$(dirname "${f}")" "${m}.py")" && [[ -f "${root}/${target}" ]]; then
          printf 'OK\t%s\t%s:%s\n' "${target}" "${f}" "${n}"
        fi
      done < <(printf '%s\n' "${rest}" | tr ',' '\n')
    done < <(grep -nE '^[[:space:]]*(import|from)[[:space:]]|__import__|importlib|runpy|exec\(open' "${p}")
    return 0
  fi
  # Shell: join continuation lines, keep the first line number of each.
  while IFS=$'\t' read -r n line; do
    if [[ "${line}" =~ ^[[:space:]]*#[[:space:]]*shellcheck[[:space:]].*source=([^[:space:]]+) ]]; then
      printf 'OK\t%s\t%s:%s (shellcheck source=)\n' "${BASH_REMATCH[1]}" "${f}" "${n}"
      continue
    fi
    [[ "${line}" =~ ^[[:space:]]*# ]] && continue
    rest="${line}"
    while [[ "${rest}" =~ ${LOAD_RE} ]]; do
      rest="${rest#*"${BASH_REMATCH[0]}"}"
      word="$(shell_word "${rest}")"
      if target="$(resolve_shell_arg "${f}" "${word}")"; then
        printf 'OK\t%s\t%s:%s\n' "${target}" "${f}" "${n}"
      else
        # shellcheck disable=SC2016  # the advice names the form literally
        printf 'BAD\t%s:%s: cannot resolve the loaded path %s (write "${BASH_SOURCE%%/*}/<path>"): %s\n' "${f}" "${n}" "${word}" "${line}"
      fi
      rest="${rest#"${word}"}"
    done
  done < <(awk '{ if (cont) { buf = buf " " $0 } else { buf = $0; start = NR }
                  if (sub(/\\$/, "", buf)) { cont = 1 } else { cont = 0; print start "\t" buf } }
                END { if (cont) print start "\t" buf }' "${p}")
}

# check_tree ROOT: (a)-(c) for the table in ROOT/STD_REL, through result().
check_tree() {
  local root="$1" kind msg f p hits r rows=() files=() target where x
  if ! [[ -f "${root}/${STD_REL}" && -r "${root}/${STD_REL}" ]]; then
    result 0 "the standard ${STD_REL} can be read"; return
  fi
  while IFS= read -r msg; do rows+=("${msg}"); done < <(read_table "${root}/${STD_REL}")
  for msg in "${rows[@]+"${rows[@]}"}"; do
    kind="${msg%%$'\t'*}"; msg="${msg#*$'\t'}"
    if [[ "${kind}" == OK ]]; then files+=("${msg}"); else result 0 "table: ${msg}"; fi
  done
  result "$(( ${#files[@]} > 0 ))" "the shared-scripts table lists files (${#files[@]})"
  [[ ${#files[@]} -gt 0 ]] || return
  for f in "${files[@]}"; do
    p="${root}/${f}"
    if [[ -f "${p}" && -r "${p}" ]]; then r=1; else r=0; fi
    result "${r}" "(a) ${f} exists and is readable"
    [[ "${r}" -eq 1 ]] || continue
    hits="$(grep -nE -- "${BARE}" "${p}")"
    case $? in
      0) r=0; printf '%s\n' "${hits}" | sed "s|^|  ${f}:|" ;;
      1) r=1 ;;
      *) r=0; echo "  grep failed on ${f}" ;;
    esac
    result "${r}" "(b) ${f} has no bare issue reference"
    while IFS= read -r msg; do
      kind="${msg%%$'\t'*}"; msg="${msg#*$'\t'}"
      if [[ "${kind}" == BAD ]]; then result 0 "(c) ${msg}"; continue; fi
      target="${msg%%$'\t'*}"; where="${msg#*$'\t'}"
      r=0; for x in "${files[@]}"; do [[ "${x}" == "${target}" ]] && r=1; done
      result "${r}" "(c) ${target}, loaded at ${where}, is in the table"
    done < <(loads "${root}" "${f}")
  done
}

# --- The pattern itself ------------------------------------------------------
for line in '# cites #68 here' '(#77 review F1)' '#12 at the start'; do
  if is_bare "${line}"; then r=1; else r=0; fi
  result "${r}" "pattern: '${line}' is a bare reference"
done
for line in '# cites factory#68' 'see RMP#105' 'issues/68#issuecomment-1' 'file.sh#L12' 'a-#3' '#!/usr/bin/env bash' '# no ref'; do
  if is_bare "${line}"; then r=0; else r=1; fi
  result "${r}" "pattern: '${line}' is not a bare reference"
done

# --- Fixtures: the table reader and each load form ---------------------------
tmp_dir FX
trap 'rm -rf "${FX}"' EXIT
GOOD_HEAD=$'## Shared scripts\n\n| File | Used by |\n|---|---|\n'
# run_fixture DIR NAME EXPECT: runs check_tree on DIR in a subshell; EXPECT is
# "pass", or a fixed string one FAIL line must contain.
run_fixture() {
  local d="$1" name="$2" expect="$3" out rc
  # A fixture fails when any check in it printed FAIL (counters stay this run's).
  out="$(check_tree "${d}")"
  if grep -q '^FAIL' <<<"${out}"; then rc=1; else rc=0; fi
  if [[ "${expect}" == pass ]]; then
    if [[ ${rc} -eq 0 ]]; then r=1; else r=0; printf '%s\n' "${out}" | grep '^FAIL' | sed 's/^/  /'; fi
    result "${r}" "fixture ${name}: passes"
  else
    if [[ ${rc} -ne 0 ]] && printf '%s\n' "${out}" | grep '^FAIL' | grep -qF -- "${expect}"; then r=1; else r=0; printf '%s\n' "${out}" | sed 's/^/  /'; fi
    result "${r}" "fixture ${name}: fails with '${expect}'"
  fi
}
# fixture NAME EXPECT TABLE_ROWS [path content]...: builds a tree and runs it.
fixture() {
  local name="$1" expect="$2" table="$3" d
  shift 3
  d="${FX}/${name}"
  mkdir -p "${d}/standards" || { result 0 "fixture ${name}: setup"; return; }
  printf '%s%s\n\n## Next\n' "${GOOD_HEAD}" "${table}" > "${d}/${STD_REL}" || { result 0 "fixture ${name}: setup"; return; }
  while [[ $# -ge 2 ]]; do
    { mkdir -p "$(dirname "${d}/$1")" && printf '%s\n' "$2" > "${d}/$1"; } || { result 0 "fixture ${name}: setup"; return; }
    shift 2
  done
  run_fixture "${d}" "${name}" "${expect}"
}
LIB='# shellcheck shell=bash'
OKROW=$'| `scripts/lib/x.sh` | sourced |'
# The fixture bodies are shell text, not expansions.
# shellcheck disable=SC2016
{
# The good tree: the real forms pass.
fixture good pass $'| `scripts/a.sh`, `scripts/tests/b.sh` | x |\n'"${OKROW}" \
  scripts/a.sh $'#!/usr/bin/env bash\n# shellcheck source=scripts/lib/x.sh\n. "${BASH_SOURCE%/*}/lib/x.sh" || exit 2' \
  scripts/tests/b.sh $'#!/usr/bin/env bash\nif ! source "$(dirname "${BASH_SOURCE[0]}")/../lib/x.sh"; then exit 2; fi' \
  scripts/lib/x.sh "${LIB}"
# I1: a row the reader can't parse fails, naming the row.
fixture row-no-backticks 'table: line 5: cannot read the row' '| scripts/new.sh | x |' scripts/new.sh '# see #5'
fixture row-no-space-after-pipe 'table: line 6: cannot read the row' $'|`scripts/a.sh`| x |\n| scripts/new.sh | x |' scripts/a.sh 'ok' scripts/new.sh '# see #5'
fixture row-empty-file-cell 'cannot read the row' $'|  | x |\n| `scripts/a.sh` | x |' scripts/a.sh 'ok'
fixture row-empty-used-by 'cannot read the row' '| `scripts/a.sh` |  |' scripts/a.sh 'ok'
fixture row-three-cells 'cannot read the row' '| `scripts/a.sh` | x | y |' scripts/a.sh 'ok'
fixture row-text-beside-path 'cannot read the row' '| `scripts/a.sh` (and more) | x |' scripts/a.sh 'ok'
fixture row-absolute-path 'not a plain repo-relative path' '| `/etc/a.sh` | x |'
fixture row-dotdot-path 'not a plain repo-relative path' '| `scripts/../a.sh` | x |'
# I2: every load form is found; an unlisted target fails.
for form in \
  'line-start:lib/y.sh:. "${BASH_SOURCE%/*}/lib/y.sh"' \
  'if-not:lib/y.sh:if ! . "${BASH_SOURCE%/*}/lib/y.sh"; then exit 2; fi' \
  'after-semicolon:lib/y.sh:set -u; . "${BASH_SOURCE%/*}/lib/y.sh"' \
  'in-braces:lib/y.sh:{ . "${BASH_SOURCE%/*}/lib/y.sh"; }' \
  'after-and:lib/y.sh:true && source "${BASH_SOURCE%/*}/lib/y.sh"' \
  'in-subshell:lib/y.sh:( . "${BASH_SOURCE%/*}/lib/y.sh" )' \
  'quoted-segments:lib/y.sh:. "${BASH_SOURCE%/*}"/lib/"y".sh' \
  'index-form:lib/y.sh:. "${BASH_SOURCE[0]%/*}/lib/y.sh"' \
  'dirname-form:lib/y.sh:source "$(dirname "${BASH_SOURCE[0]}")/lib/y.sh"' \
  'helpers-dir:helpers/y.sh:. "${BASH_SOURCE%/*}/helpers/y.sh"' \
  'sibling:y.sh:. "${BASH_SOURCE%/*}/y.sh"' \
  'second-on-line:lib/y.sh:. "${BASH_SOURCE%/*}/lib/x.sh"; . "${BASH_SOURCE%/*}/lib/y.sh"'; do
  name="${form%%:*}"; body="${form#*:}"; target="scripts/${body%%:*}"; body="${body#*:}"
  fixture "load-${name}" "(c) ${target}, loaded at scripts/a.sh:2, is in the table" "${OKROW}"$'\n| `scripts/a.sh` | x |' \
    scripts/a.sh $'#!/usr/bin/env bash\n'"${body}" scripts/lib/x.sh "${LIB}" \
    scripts/lib/y.sh "${LIB}" scripts/helpers/y.sh "${LIB}" scripts/y.sh "${LIB}"
done
fixture load-continuation '(c) scripts/lib/y.sh, loaded at scripts/a.sh:2, is in the table' '| `scripts/a.sh` | x |' \
  scripts/a.sh $'#!/usr/bin/env bash\n. \\\n  "${BASH_SOURCE%/*}/lib/y.sh"' scripts/lib/y.sh "${LIB}"
# I2: a load whose path the test can't resolve fails.
for form in \
  'here-var:. "${HERE}/gate-log.sh"' \
  'bare-path:. lib/y.sh' \
  'absolute:source /etc/profile' \
  'variable:. "$f"' \
  'dollar-zero:. "$(dirname "$0")/lib/y.sh"'; do
  name="${form%%:*}"; body="${form#*:}"
  fixture "load-${name}" 'cannot resolve the loaded path' '| `scripts/a.sh` | x |' \
    scripts/a.sh $'#!/usr/bin/env bash\n'"${body}"
done
# factory#108 attempt 3 (decision on A2-I1): a load in any form the standard
# doesn't allow fails as a refused form, and so does any eval or coproc, even
# when the target is listed.
for form in \
  'case-arm:case "$1" in a) . "${BASH_SOURCE%/*}/lib/x.sh" ;; esac' \
  'after-redirect:2>/dev/null . "${BASH_SOURCE%/*}/lib/x.sh"' \
  'after-spaced-redirect:> /dev/null . "${BASH_SOURCE%/*}/lib/x.sh"' \
  'env-prefix:X=1 . "${BASH_SOURCE%/*}/lib/x.sh"' \
  'builtin:builtin source "${BASH_SOURCE%/*}/lib/x.sh"' \
  'command:command . "${BASH_SOURCE%/*}/lib/x.sh"' \
  'exec:exec . "${BASH_SOURCE%/*}/lib/x.sh"' \
  'time:time . "${BASH_SOURCE%/*}/lib/x.sh"' \
  'pipe:true | . "${BASH_SOURCE%/*}/lib/x.sh"' \
  'backtick:x=`. "${BASH_SOURCE%/*}/lib/x.sh"`' \
  'in-cmdsubst:x="$(. "${BASH_SOURCE%/*}/lib/x.sh")"' \
  'eval-load:eval . "${BASH_SOURCE%/*}/lib/x.sh"' \
  'eval-string:eval "$code"' \
  'coproc-load:coproc . "${BASH_SOURCE%/*}/lib/x.sh"' \
  'coproc-other:coproc cat'; do
  name="${form%%:*}"; body="${form#*:}"
  fixture "refuse-${name}" 'refused form' "${OKROW}"$'\n| `scripts/a.sh` | x |' \
    scripts/a.sh $'#!/usr/bin/env bash\n'"${body}" scripts/lib/x.sh "${LIB}"
done
for form in \
  'after-semicolon:x = 1; import helper' \
  'try-colon:try: import helper' \
  'if-colon:if True: import helper' \
  'mid-line:pass  import helper' \
  'continued:import re, \' \
  'eval:x = eval("1")'; do
  name="${form%%:*}"; body="${form#*:}"
  fixture "py-refuse-${name}" 'refused form' $'| `scripts/a.py`, `scripts/helper.py` | x |' \
    scripts/a.py "${body}"$'\nhelper' scripts/helper.py 'X = 1'
done
fixture shellcheck-directive '(c) scripts/lib/z.sh, loaded at scripts/a.sh:2 (shellcheck source=)' '| `scripts/a.sh` | x |' \
  scripts/a.sh $'#!/usr/bin/env bash\n# shellcheck source=scripts/lib/z.sh'
fixture py-sibling '(c) scripts/helper.py, loaded at scripts/a.py:1, is in the table' '| `scripts/a.py` | x |' \
  scripts/a.py 'import re, helper' scripts/helper.py 'X = 1'
fixture py-from-sibling '(c) scripts/helper.py, loaded at scripts/a.py:1, is in the table' '| `scripts/a.py` | x |' \
  scripts/a.py 'from helper import X' scripts/helper.py 'X = 1'
fixture py-relative 'relative import' '| `scripts/a.py` | x |' scripts/a.py 'from . import helper'
fixture py-dynamic 'dynamic load' '| `scripts/a.py` | x |' scripts/a.py 'm = __import__("helper")'
fixture py-stdlib pass '| `scripts/a.py` | x |' scripts/a.py $'from __future__ import annotations\nimport difflib\nfrom pathlib import Path'
}
# K1: no standard, and a table with no rows.
mkdir -p "${FX}/no-standard" && run_fixture "${FX}/no-standard" no-standard 'can be read'
fixture no-rows 'lists files (0)' ''

# --- The real table ----------------------------------------------------------
check_tree "${ROOT}"

printf 'shared-sources: %d passed, %d failed\n' "${pass}" "${fail}"
[[ "${fail}" -eq 0 ]]
