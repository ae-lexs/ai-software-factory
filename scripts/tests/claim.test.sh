#!/usr/bin/env bash
# needs: docker
# Tests for the owner field, checkpoints and resume (claim.sh, checkpoint.sh,
# resume.sh, manifest.sh), on fixture manifests. Usage: scripts/tests/claim.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
# manifest.sh mirrors advance, reopen and close-unfinished to the tracker
# (#55): a stub here, never the network.
printf '#!/usr/bin/env bash\nexit 0\n' >"${T}/tracker-stub"; chmod +x "${T}/tracker-stub"; export FACTORY_TRACKER="${T}/tracker-stub"
mkdir -p "${T}/work/1" "${T}/work/2" "${T}/work/3"
for n in 1 2 3; do cat >"${T}/work/${n}/manifest.md" <<MD
---
type: manifest
schema_version: 1
id: ${n}
title: Item ${n}
stage: execute
issue: https://github.com/acme/app/issues/${n}
pr: null
branch: null
repo: ae-lexs/realtime-messaging-platform
owner: null
claimed_at: null
artifacts:
  - https://github.com/acme/app/issues/${n}
stages:
  - name: execute
    entered: 2000-01-01T00:00:00Z
    left: null
    gate_evidence: null
updated: 2000-01-01T00:00:00Z
external_updated: 2000-01-01T00:00:00Z
---

# Work item ${n}

## Log

| When (UTC) | Stage | Change |
|---|---|---|
| 2000-01-01T00:00:00Z | execute | Entered. |

## References
MD
done
printf 'FACTORY_REPOS=( "acme/app|%s/work|/nowhere" )\n' "${T}" >"${T}/config"
export FACTORY_CONFIG="${T}/config" RESUME_SKIP_CHECKS=1
unset FACTORY_SESSION_ID CLAUDE_CODE_SESSION_ID
m1="${T}/work/1/manifest.md"; m2="${T}/work/2/manifest.md"; m3="${T}/work/3/manifest.md"

pass=0; fail=0
check() { # name want-exit cmd...
  local name="$1" want="$2"; shift 2
  out="$("$@" 2>&1)"; rc=$?
  if [[ ${rc} -eq ${want} ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-58s want=%s got=%s\n' "${s}" "${name}" "${want}" "${rc}"
  [[ ${s} == PASS ]] || sed 's/^/       /' <<<"${out}"
}
has() { # name file pattern
  if grep -q -E -- "$3" "$2"; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-58s\n' "${s}" "$1"
}

check "session A claims item 1"                          0 "${HERE}/claim.sh" claim "${m1}" sess-A
has   "owner and claimed_at written"                     "${m1}" '^owner: sess-A$'
has   "claim logged"                                     "${m1}" 'Claimed by session `sess-A`'
# The failing case: a second session tries to claim a held item.
check "session B claims held item 1: REFUSED"            1 "${HERE}/claim.sh" claim "${m1}" sess-B
has   "owner unchanged after the refusal"                "${m1}" '^owner: sess-A$'
check "session A re-claims its own item (idempotent)"    0 "${HERE}/claim.sh" claim "${m1}" sess-A
check "session A claims a second item: REFUSED (one per session)" 1 "${HERE}/claim.sh" claim "${m2}" sess-A
check "session B checkpoints item 1: REFUSED"            1 "${HERE}/checkpoint.sh" "${m1}" "x" sess-B
check "session A checkpoints item 1"                     0 "${HERE}/checkpoint.sh" "${m1}" "red committed; next: green" sess-A
has   "checkpoint row in the log"                        "${m1}" '\| execute \(checkpoint\) \| red committed; next: green \|'
out="$("${HERE}/resume.sh" "${m1}")"
if grep -q '^last_checkpoint=.*red committed' <<<"${out}" && grep -q '^owner=sess-A$' <<<"${out}"; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-58s\n' "${s}" "resume reports owner and the last checkpoint"
check "session B releases item 1: REFUSED"               1 "${HERE}/claim.sh" release "${m1}" sess-B
check "session A releases item 1"                        0 "${HERE}/claim.sh" release "${m1}" sess-A
has   "owner cleared"                                    "${m1}" '^owner: null$'
check "session B claims item 1 after release"            0 "${HERE}/claim.sh" claim "${m1}" sess-B
check "Alexis clears B's claim (--by-alexis)"            0 "${HERE}/claim.sh" release "${m1}" --by-alexis
has   "stale-claim clearing logged"                      "${m1}" 'cleared by Alexis'
check "no session id: usage error"                       2 "${HERE}/claim.sh" claim "${m1}"
# Two sessions claim item 3 at the same moment: exactly one wins.
( "${HERE}/claim.sh" claim "${m3}" sess-C >"${T}/c.out" 2>&1; echo $? >"${T}/c.rc" ) &
( "${HERE}/claim.sh" claim "${m3}" sess-D >"${T}/d.out" 2>&1; echo $? >"${T}/d.rc" ) &
wait
wins=$(( ( $(cat "${T}/c.rc") == 0 ) + ( $(cat "${T}/d.rc") == 0 ) ))
if [[ ${wins} -eq 1 ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-58s wins=%s\n' "${s}" "concurrent claims: exactly one wins" "${wins}"

# manifest.sh advance: left is never set without gate evidence.
check "advance without evidence: refused"              2 "${HERE}/manifest.sh" advance "${m2}" "" review "x"
has   "refused advance left the stage open"              "${m2}" '^stage: execute$'
check "advance with evidence"                          0 "${HERE}/manifest.sh" advance "${m2}" "ci-run-1" review "Gate: green."
has   "left and gate_evidence set together"            "${m2}" '^    gate_evidence: ci-run-1$'
has   "next stage entry appended"                      "${m2}" '^  - name: review$'
has   "transition logged"                              "${m2}" '\| execute → review \| Gate: green. \|'

# factory#134 (#114 D8, ADR-001 D2): claim tolerates exactly exit 2 from
# factory-config.sh (no config). A refused config (exit 3) refuses the claim: read
# as "no roots" it would skip the one-item-held check.
printf 'FACTORY_REPOS=( "acme/app|%s/work|/nowhere" )\nFACTORY_PROMTPS=/typo\n' "${T}" >"${T}/bad.config"
mkdir -p "${T}/work/4"; m4="${T}/work/4/manifest.md"   # an unclaimed item (m3 is held after the race above)
sed -e 's/^owner: .*/owner: null/' -e 's/^claimed_at: .*/claimed_at: null/' -e 's/^id: 3$/id: 4/' "${m3}" >"${m4}"
check "#134 a refused config refuses the claim"          1 env FACTORY_CONFIG="${T}/bad.config" "${HERE}/claim.sh" claim "${m4}" sess-C
has   "#134 the refused claim wrote no owner"            "${m4}" '^owner: null$'
check "#134 no config at all (exit 2) is still tolerated" 0 env FACTORY_CONFIG="${T}/none" "${HERE}/claim.sh" claim "${m4}" sess-C
check "#134 release after the tolerated claim"           0 "${HERE}/claim.sh" release "${m4}" sess-C

# factory#168: get refuses a manifest it can't read; claim never reads one as
# unowned. status exits with get's 2; a claim with an unreadable manifest under
# a work root (it may be this session's) is refused, nothing written.
mkdir -p "${T}/work/5"; : >"${T}/work/5/manifest.md"
check "#168 status of an empty manifest: 2"              2 "${HERE}/claim.sh" status "${T}/work/5/manifest.md"
check "#168 an unreadable manifest under a root refuses the claim" 1 "${HERE}/claim.sh" claim "${m4}" sess-F168
has   "#168 the refused claim wrote no owner"            "${m4}" '^owner: null$'
rm -r "${T}/work/5"
check "#168 the same claim once it is gone"              0 "${HERE}/claim.sh" claim "${m4}" sess-F168
check "#168 release"                                     0 "${HERE}/claim.sh" release "${m4}" sess-F168

# factory#168 review 1 F1: a key get refuses (a mapping value) is never read
# as '' inside an echo or an argument: resume exits with get's 2, checkpoint
# writes no row.
mkdir -p "${T}/work/6"; m6="${T}/work/6/manifest.md"
sed -e 's/^owner: .*/owner: {a: b}/' -e 's/^id: 3$/id: 6/' "${m3}" >"${m6}"
check "#168 F1 resume, owner a mapping: 2"               2 "${HERE}/resume.sh" "${m6}"
sed -e 's/^owner: .*/owner: sess-F168b/' -e 's/^stage: .*/stage: {a: b}/' -e 's/^id: 3$/id: 6/' "${m3}" >"${m6}"
cp "${m6}" "${T}/m6.before"
check "#168 F1 checkpoint, stage a mapping: 2"           2 "${HERE}/checkpoint.sh" "${m6}" "x" sess-F168b
check "#168 F1 the refused checkpoint wrote nothing"     0 cmp -s "${T}/m6.before" "${m6}"
rm -r "${T}/work/6"

echo "claim: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
