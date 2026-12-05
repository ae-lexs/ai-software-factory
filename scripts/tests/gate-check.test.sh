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
"${G}" --repo "${R}" --out "${OUT}" "${GREEN}" >"${T}/stdout" 2>&1; rc=$?
if [[ ${rc} -eq 2 ]] && grep -q 'no gate targets' "${T}/stdout"; then ok; else bad "no targets: rc=${rc}: $(cat "${T}/stdout")"; fi
# Usage.
"${G}" >/dev/null 2>&1; rc=$?
if [[ ${rc} -eq 2 ]]; then ok; else bad "usage: rc=${rc}"; fi

# ---- manifest.sh advance from execute, in a direct-push repo (D1): the
# evidence must be a PASS log from gate-check.sh in the manifest's folder.
mk_manifest() { # dir repo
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
branch: null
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
adv() { "${HERE}/manifest.sh" advance "$1/manifest.md" "$2" review "gate" >"${T}/stdout" 2>&1; }
D="${T}/w/direct"
mk_manifest "${D}" ae-lexs/ai-software-factory
cp "${OUT}/gate-${GREEN}.log" "${D}/"
cp "${OUT}/gate-${RED}.log" "${D}/"
adv "${D}" "looks fine"; rc=$?
if [[ ${rc} -eq 2 ]] && grep -q '^stage: execute$' "${D}/manifest.md"; then ok; else bad "advance accepted prose as execute evidence (rc=${rc}): $(cat "${T}/stdout")"; fi
adv "${D}" "gate-${RED}.log"; rc=$?
if [[ ${rc} -eq 2 ]] && grep -q '^stage: execute$' "${D}/manifest.md"; then ok; else bad "advance accepted a FAIL log (rc=${rc})"; fi
cp "${D}/gate-${GREEN}.log" "${D}/gate-${RED}.log"
adv "${D}" "gate-${RED}.log"; rc=$?
if [[ ${rc} -eq 2 ]] && grep -q '^stage: execute$' "${D}/manifest.md"; then ok; else bad "advance accepted a log whose SHA differs from its name (rc=${rc})"; fi
adv "${D}" "gate-${GREEN}.log: make test, lint, scan green"; rc=$?
if [[ ${rc} -eq 0 ]] && grep -q '^stage: review$' "${D}/manifest.md"; then ok; else bad "advance refused a PASS log (rc=${rc}): $(cat "${T}/stdout")"; fi
# A pull-request repo (D1) keeps free-text evidence.
P="${T}/w/pr"
mk_manifest "${P}" ae-lexs/realtime-messaging-platform
adv "${P}" "CI green on the PR head"; rc=$?
if [[ ${rc} -eq 0 ]]; then ok; else bad "advance refused prose in a pull-request repo (rc=${rc}): $(cat "${T}/stdout")"; fi

echo "gate-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
