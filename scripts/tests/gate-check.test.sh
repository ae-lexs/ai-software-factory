#!/usr/bin/env bash
# Tests for scripts/gate-check.sh (#71; Alexis, 2026-12-05): a repo's gate
# targets run in a clean detached worktree of a SHA, and gate-<sha>.log ends in
# PASS or FAIL; a '-' target and the caller's make flags are refused. No Docker,
# so it runs on every CI job. The execute-gate rule in manifest.sh advance is
# tested in gate-check-advance.test.sh (needs Docker). Fixture repos only.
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

# F2: a target that starts with '-' is refused by gate-check.sh.
"${G}" --repo "${R}" --out "${OUT}" --targets "-n test" "${GREEN}" >"${T}/stdout" 2>&1; rc=$?
if [[ ${rc} -eq 2 ]] && grep -q "starts with '-'" "${T}/stdout"; then ok; else bad "a '-' target: rc=${rc}: $(cat "${T}/stdout")"; fi

# I2: the caller's make flags can't turn a red target green: a dry run (n) or
# ignore-errors (i) in MAKEFLAGS, MFLAGS or GNUMAKEFLAGS still gives FAIL at test.
for v in "MAKEFLAGS=n" "MAKEFLAGS=i" "MFLAGS=-i" "GNUMAKEFLAGS=-n"; do
  env "${v}" "${G}" --repo "${R}" --out "${OUT}" --targets "test lint" "${RED}" >"${T}/stdout" 2>&1; rc=$?
  if [[ ${rc} -eq 1 && "$(tail -n 1 "${OUT}/gate-${RED}.log")" == "gate-check: FAIL ${RED} test" ]]; then ok; else bad "I2: ${v} let a red target pass (rc=${rc}): $(tail -n 1 "${OUT}/gate-${RED}.log")"; fi
done

# #72 D1: every run also writes its log to factory/gate/ in the repo's git
# common dir, byte for byte, so the pre-push hook finds it from any worktree.
CD="$(cd "${R}" && cd "$(git rev-parse --git-common-dir)" && pwd -P)/factory/gate"
run "${GREEN}"
if cmp -s "${OUT}/gate-${GREEN}.log" "${CD}/gate-${GREEN}.log"; then ok; else bad "72 D1: no identical copy in ${CD}"; fi

echo "gate-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
