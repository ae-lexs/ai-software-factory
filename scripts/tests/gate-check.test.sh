#!/usr/bin/env bash
# Tests for scripts/gate-check.sh and the execute-gate rule in manifest.sh
# advance (#71; Alexis, 2026-12-05, D1-D4 a). gate-check.sh runs a repo's gate
# targets in a clean detached worktree of a SHA and writes gate-<sha>.log; in a
# direct-push repo, advance from execute accepts only such a PASS log as
# evidence. Fixture repos with a stub Makefile only; nothing touches this repo.
# Usage: scripts/tests/gate-check.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE
G="${HERE}/gate-check.sh"
pass=0; fail=0
ok()  { pass=$((pass+1)); }
bad() { fail=$((fail+1)); echo "FAIL $*"; }
g() { git -c user.name=t -c user.email=t@example.invalid -c init.defaultBranch=main "$@"; }

# A fixture repo whose Makefile targets do what each commit says.
R="${T}/repo"; mkdir -p "${R}"; g -C "${R}" init -q
g -C "${R}" remote add origin https://github.com/ae-lexs/ai-software-factory.git
printf 'repos:\n  ae-lexs/ai-software-factory:\n    merge: direct-push\n    gate: [test, lint]\n' >"${R}/factory.yaml"
commit() { # message makefile-body
  printf '%s\n' "$2" >"${R}/Makefile"; g -C "${R}" add -A; g -C "${R}" commit -q -m "$1"; g -C "${R}" rev-parse HEAD
}
TAB="$(printf '\t')"
GREEN="$(commit green "$(printf 'test:\n%secho tests ok\nlint:\n%secho lint ok\n' "${TAB}" "${TAB}")")"
RED="$(commit red "$(printf 'test:\n%secho a test failed; exit 1\nlint:\n%secho lint ok\n' "${TAB}" "${TAB}")")"
DIRTY="$(commit dirty "$(printf 'test:\n%stouch stray-file\nlint:\n%secho lint ok\n' "${TAB}" "${TAB}")")"
OUT="${T}/out"; mkdir -p "${OUT}"

run() { "${G}" --repo "${R}" --out "${OUT}" --targets "test lint" "$@" >"${T}/stdout" 2>&1; }

# Green: exit 0, the log is named by the full SHA and ends in PASS.
run "${GREEN}"; rc=$?
if [[ ${rc} -eq 0 && -f "${OUT}/gate-${GREEN}.log" && "$(tail -n 1 "${OUT}/gate-${GREEN}.log")" == "gate-check: PASS ${GREEN}" ]]; then ok; else bad "green: rc=${rc}: $(cat "${T}/stdout")"; fi
if grep -q '^target test: exit 0$' "${OUT}/gate-${GREEN}.log" && grep -q '^target lint: exit 0$' "${OUT}/gate-${GREEN}.log"; then ok; else bad "green log lacks the target lines"; fi
# A short SHA resolves to the full one.
run "${GREEN:0:10}"; rc=$?
if [[ ${rc} -eq 0 && -f "${OUT}/gate-${GREEN}.log" ]]; then ok; else bad "short SHA: rc=${rc}"; fi

# Red: exit 1, FAIL naming the target, and lint never runs after the failure.
run "${RED}"; rc=$?
if [[ ${rc} -eq 1 && "$(tail -n 1 "${OUT}/gate-${RED}.log")" == "gate-check: FAIL ${RED} test" ]]; then ok; else bad "red: rc=${rc}: $(tail -n 3 "${OUT}/gate-${RED}.log" 2>/dev/null)"; fi
if ! grep -q '^target lint:' "${OUT}/gate-${RED}.log"; then ok; else bad "red: a target ran after the failure"; fi

# Dirty: a target that writes into the tree fails, exit 2.
run "${DIRTY}"; rc=$?
if [[ ${rc} -eq 2 && "$(tail -n 1 "${OUT}/gate-${DIRTY}.log")" == "gate-check: FAIL ${DIRTY} dirty-after" ]]; then ok; else bad "dirty: rc=${rc}: $(tail -n 3 "${OUT}/gate-${DIRTY}.log" 2>/dev/null)"; fi

# Unknown SHA: exit 2, no log.
run 0123456789abcdef0123456789abcdef01234567; rc=$?
if [[ ${rc} -eq 2 && ! -e "${OUT}/gate-0123456789abcdef0123456789abcdef01234567.log" ]]; then ok; else bad "unknown SHA: rc=${rc}"; fi

# No worktree is left behind, and the fixture checkout is untouched.
if [[ "$(g -C "${R}" worktree list | wc -l | tr -d ' ')" == 1 && -z "$(g -C "${R}" status --porcelain)" ]]; then ok; else bad "worktrees left: $(g -C "${R}" worktree list)"; fi

# D4: without --targets, the repo needs a gate list in factory.yaml; a repo
# that isn't listed fails closed (exit 2).
R2="${T}/repo2"; mkdir -p "${R2}"; g -C "${R2}" init -q; printf 'test:\n\techo ok\n' >"${R2}/Makefile"; g -C "${R2}" add -A; g -C "${R2}" commit -q -m one
"${G}" --repo "${R2}" --out "${OUT}" HEAD >"${T}/stdout" 2>&1; rc=$?
if [[ ${rc} -eq 2 ]] && grep -q 'no gate targets' "${T}/stdout"; then ok; else bad "no targets: rc=${rc}: $(cat "${T}/stdout")"; fi
# Usage.
"${G}" >/dev/null 2>&1; rc=$?
if [[ ${rc} -eq 2 ]]; then ok; else bad "usage: rc=${rc}"; fi

# ---- manifest.sh advance from execute, in a direct-push repo (D1): the
# evidence must be a PASS log from gate-check.sh in the manifest's folder.
mk_manifest() { # dir repo [branch]
  mkdir -p "$1"
  cat >"$1/manifest.md" <<EOF
---
type: manifest
schema_version: 1
id: 9
title: "fixture"
stage: execute
issue: https://github.com/$2/issues/9
pr: null
branch: ${3:-null}
repo: $2
owner: null
claimed_at: null
artifacts: []
stages:
  - name: execute
    entered: 2026-12-05T00:00:00Z
    left: null
    gate_evidence: null
updated: 2026-12-05T00:00:00Z
external_updated: 2026-12-05T00:00:00Z
---

# Work item 9

## Log

| When (UTC) | Stage | Change |
|---|---|---|
EOF
}
adv() { FACTORY_CONFIG="${T}/cfg" "${HERE}/manifest.sh" advance "$1/manifest.md" "$2" review "gate" >"${T}/stdout" 2>&1; }
refused() { # name dir evidence want-message
  adv "$2" "$3"; rc=$?
  if [[ ${rc} -eq 2 ]] && grep -q '^stage: execute$' "$2/manifest.md" && grep -q -- "$4" "${T}/stdout"; then ok; else bad "advance: $1 (rc=${rc}): $(cat "${T}/stdout")"; fi
}
# The local config maps the repo to the fixture clone R (F1: the branch head is read there).
mkdir -p "${T}/wroot"; : >"${T}/deny"
printf 'PUBLIC_ARTIFACT_DENY_FILE=%q\nFACTORY_REPOS=( "ae-lexs/ai-software-factory|%s|%s" )\n' "${T}/deny" "${T}/wroot" "${R}" >"${T}/cfg"
g -C "${R}" branch -f work/9 "${GREEN}"
OUT2="${T}/out2"; mkdir -p "${OUT2}"
"${G}" --repo "${R}" --out "${OUT2}" "${GREEN}" >/dev/null 2>&1   # targets from factory.yaml at GREEN
"${G}" --repo "${R}" --out "${OUT2}" "${RED}" >/dev/null 2>&1
D="${T}/w/direct"
mk_manifest "${D}" ae-lexs/ai-software-factory work/9
cp "${OUT2}/gate-${GREEN}.log" "${OUT2}/gate-${RED}.log" "${D}/"
refused "prose"            "${D}" "looks fine"                 "needs a gate-check.sh log"
refused "a FAIL log"       "${D}" "gate-${RED}.log"            "does not end in"
refused "a missing log"    "${D}" "gate-0123456789abcdef0123456789abcdef01234567.log" "is not in"
# F1: the log must name the branch head; a missing or unresolvable branch fails closed.
NB="${T}/w/nobranch"; mk_manifest "${NB}" ae-lexs/ai-software-factory; cp "${OUT2}/gate-${GREEN}.log" "${NB}/"
refused "no branch"        "${NB}" "gate-${GREEN}.log"         "needs the manifest's branch"
UB="${T}/w/unknownbranch"; mk_manifest "${UB}" ae-lexs/ai-software-factory work/none; cp "${OUT2}/gate-${GREEN}.log" "${UB}/"
refused "unresolvable branch" "${UB}" "gate-${GREEN}.log"      "does not resolve"
g -C "${R}" branch -f work/9 "${DIRTY}"
refused "a log for an older SHA" "${D}" "gate-${GREEN}.log"    "but work/9 is at"
g -C "${R}" branch -f work/9 "${GREEN}"
# F2: the log's targets must be the repo's list at that commit.
TD2="${T}/w/targets"; mk_manifest "${TD2}" ae-lexs/ai-software-factory work/9
"${G}" --repo "${R}" --out "${TD2}" --targets "lint" "${GREEN}" >/dev/null 2>&1
refused "a log with other targets" "${TD2}" "gate-${GREEN}.log" "ran targets 'lint'"
# F2: a target that starts with '-' is refused by gate-check.sh.
"${G}" --repo "${R}" --out "${OUT2}" --targets "-n test" "${GREEN}" >"${T}/stdout" 2>&1; rc=$?
if [[ ${rc} -eq 2 ]] && grep -q "starts with '-'" "${T}/stdout"; then ok; else bad "a '-' target: rc=${rc}: $(cat "${T}/stdout")"; fi
# The good case: the head's PASS log with the listed targets.
adv "${D}" "gate-${GREEN}.log: make test, lint green"; rc=$?
if [[ ${rc} -eq 0 ]] && grep -q '^stage: review$' "${D}/manifest.md"; then ok; else bad "advance refused the head's PASS log (rc=${rc}): $(cat "${T}/stdout")"; fi
# A pull-request repo (D1) keeps free-text evidence.
P="${T}/w/pr"
mk_manifest "${P}" ae-lexs/realtime-messaging-platform
adv "${P}" "CI green on the PR head"; rc=$?
if [[ ${rc} -eq 0 ]]; then ok; else bad "advance refused prose in a pull-request repo (rc=${rc}): $(cat "${T}/stdout")"; fi

# ---- Review attempt 2 (Alexis, 2026-12-05).
# I3: a log whose name and recorded commit differ is refused: the header names
# another SHA, though the name and the last line agree.
H3="${T}/w/header"; mk_manifest "${H3}" ae-lexs/ai-software-factory work/9
sed "1s/.*/gate-check: ${RED}/" "${OUT2}/gate-${GREEN}.log" >"${H3}/gate-${GREEN}.log"
refused "a log whose header names another commit" "${H3}" "gate-${GREEN}.log" "records commit"

# I2: the caller's make flags can't turn a red target green: a dry run (n) or
# ignore-errors (i) in MAKEFLAGS, MFLAGS or GNUMAKEFLAGS still gives FAIL at test.
for v in "MAKEFLAGS=n" "MAKEFLAGS=i" "MFLAGS=-i" "GNUMAKEFLAGS=-n"; do
  env "${v}" "${G}" --repo "${R}" --out "${OUT}" --targets "test lint" "${RED}" >"${T}/stdout" 2>&1; rc=$?
  if [[ ${rc} -eq 1 && "$(tail -n 1 "${OUT}/gate-${RED}.log")" == "gate-check: FAIL ${RED} test" ]]; then ok; else bad "I2: ${v} let a red target pass (rc=${rc}): $(tail -n 1 "${OUT}/gate-${RED}.log")"; fi
done

# I1: advance fails closed when the merge mode can't be read. A copy of the
# scripts, schemas and factory.yaml is run with each broken factory.yaml.
UL="${T}/w/unlisted"; mk_manifest "${UL}" acme/unlisted work/9
refused "a repo not listed in factory.yaml" "${UL}" "anything" "merge mode"
fx_refused() { # name how-to-break
  local fx="${T}/fx-$1"; mkdir -p "${fx}"
  cp -R "${HERE}" "${fx}/scripts"; cp -R "${HERE}/../schemas" "${fx}/schemas"; cp "${HERE}/../factory.yaml" "${fx}/factory.yaml"
  ( cd "${fx}" && eval "$2" )
  local d="${T}/w/fx-$1"; mk_manifest "${d}" ae-lexs/ai-software-factory work/9
  FACTORY_CONFIG="${T}/cfg" "${fx}/scripts/manifest.sh" advance "${d}/manifest.md" "prose" review "gate" >"${T}/stdout" 2>&1; rc=$?
  chmod -R u+rw "${fx}" 2>/dev/null
  if [[ ${rc} -eq 2 ]] && grep -q '^stage: execute$' "${d}/manifest.md" && grep -q "merge mode" "${T}/stdout"; then ok; else bad "I1: $1 (rc=${rc}): $(cat "${T}/stdout")"; fi
}
fx_refused missing    'rm -f factory.yaml'
fx_refused unreadable 'chmod 000 factory.yaml'
fx_refused comment    "sed -i.bak 's|^  ae-lexs/ai-software-factory:\$|  ae-lexs/ai-software-factory:   # the factory|' factory.yaml"

echo "gate-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
