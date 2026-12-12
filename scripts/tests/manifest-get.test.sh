#!/usr/bin/env bash
# Tests for `scripts/manifest.sh get` (factory#168, M-2 of #145; fixes #110):
# the wrapper runs `factory manifest get`, which refuses a manifest it can't
# read (exit 2) where the shell read it as empty (exit 0). Rows 18 and 19 are
# #101's two manifest.sh rows for #110. Usage: scripts/tests/manifest-get.test.sh
# (make test; make install first, the suite runs against bin/factory).
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT

pass=0; fail=0
# check NAME WANT_RC WANT_STDOUT WANT_STDERR_SUBSTRING -- ARGS (to manifest.sh, or $MS)
check() {
  local name="$1" want="$2" wout="$3" werr="$4" s; shift 5
  out="$("${MS:-${HERE}/manifest.sh}" "$@" 2>"${T}/err")"; rc=$?
  if [[ ${rc} -eq ${want} && "${out}" == "${wout}" && "$(cat "${T}/err")" == *"${werr}"* ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-58s want=%s got=%s\n' "${s}" "${name}" "${want}" "${rc}"
  [[ ${s} == PASS ]] || { printf '       stdout %q, want %q\n' "${out}" "${wout}"; sed 's/^/       stderr: /' "${T}/err"; }
}

: >"${T}/empty.md"
printf 'hello world\n' >"${T}/nofm.md"
cat >"${T}/m.md" <<'MD'
---
type: manifest
id: 7
title: "factory manifest get reads it whole (fixes #110; #145)"
stage: execute   # comment
pr: null
blocked_by:
  - ae-lexs/ai-software-factory#167
artifacts: [a, "b: c"]
stages:
  - name: execute
---

# Body
MD

check "row 18: an empty manifest is refused, 2"            2 "" "is empty"              -- get "${T}/empty.md" stage
check "row 19: a manifest with no frontmatter is refused, 2" 2 "" "has no frontmatter"  -- get "${T}/nofm.md" stage
check "an unreadable manifest: 2, cannot read"             2 "" "manifest: cannot read" -- get "${T}/none.md" stage
check "a key the schema lacks: 2"                          2 "" "stag is not a manifest key" -- get "${T}/m.md" stag
check "a list of mappings (stages): 2"                     2 "" "stages is a mapping"   -- get "${T}/m.md" stages
check "a title holding ' #N' is read whole (E8)"           0 "factory manifest get reads it whole (fixes #110; #145)" "" -- get "${T}/m.md" title
check "a scalar, its comment dropped"                      0 "execute" ""               -- get "${T}/m.md" stage
check "null reads as ''"                                   0 "" ""                      -- get "${T}/m.md" pr
check "an absent key reads as ''"                          0 "" ""                      -- get "${T}/m.md" owner
check "a block list, in flow form"                         0 "[ae-lexs/ai-software-factory#167]" "" -- get "${T}/m.md" blocked_by
check "a flow list, an item quoted"                        0 '[a, "b: c"]' ""           -- get "${T}/m.md" artifacts
check "too few arguments: usage, 2"                        2 "" "usage"                 -- get "${T}/m.md"

# The wrapper (ADR-001 D2 v1.1): found through a symlink; 127 with no
# bin/factory; 3 when the clone pins another version than the binary's.
ln -s "${HERE}/manifest.sh" "${T}/ms-link"
MS="${T}/ms-link" check "through a symlink to the script"   0 "execute" ""               -- get "${T}/m.md" stage
mkdir -p "${T}/nobin/scripts"; cp "${HERE}/manifest.sh" "${T}/nobin/scripts/"
MS="${T}/nobin/scripts/manifest.sh" check "no bin/factory: 127"   127 "" "" -- get "${T}/m.md" stage
mkdir -p "${T}/pin/scripts" "${T}/pin/bin" "${T}/pin/schemas"
cp "${HERE}/manifest.sh" "${T}/pin/scripts/"; cp "${HERE}/../bin/factory" "${T}/pin/bin/"; cp "${HERE}/../schemas/manifest.schema.yaml" "${T}/pin/schemas/"
printf 'tooling:\n  factory:\n    version: 99.0.0\n' >"${T}/pin/factory.yaml"
MS="${T}/pin/scripts/manifest.sh" check "the clone pins another version: 3" 3 "" "pins factory 99.0.0" -- get "${T}/m.md" stage
printf 'tooling:\n  factory:\n    version: %s\n' "$("${HERE}/../bin/factory" version)" >"${T}/pin/factory.yaml"
MS="${T}/pin/scripts/manifest.sh" check "the same clone at this binary's pin: 0" 0 "execute" "" -- get "${T}/m.md" stage

printf '\n%d passed, %d failed\n' "${pass}" "${fail}"
[[ ${fail} -eq 0 ]]
