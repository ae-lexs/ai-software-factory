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
# A session's exported identity would win over the fixtures' own (#172, #222).
unset GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL
# The agent account the commit check reads (#222), in a fixture config.
printf 'FACTORY_REPOS=()\nFACTORY_AGENT_ACCOUNT=acme-bot\nFACTORY_COMMIT_IDENTITIES="12+acme-bot@users.noreply.github.com person@example.invalid"\n' >"${T}/config"
export FACTORY_CONFIG="${T}/config"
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
# The fixture's own commits are main's; the #222 cases below add a branch's.
MAIN="${DIRTY}"; git -C "${R}" update-ref refs/remotes/origin/main "${MAIN}"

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

# #295: a person's git settings don't hide the file a target leaves.
printf '[status]\n\tshowUntrackedFiles = no\n[color]\n\tui = always\n' >"${T}/settings"
( export GIT_CONFIG_GLOBAL="${T}/settings"; run "${DIRTY}" ); rc=$?
if [[ ${rc} -eq 2 && "$(tail -n 1 "${OUT}/gate-${DIRTY}.log")" == "gate-check: FAIL ${DIRTY} dirty-after" ]]; then ok; else bad "dirty, showUntrackedFiles=no: rc=${rc}: $(tail -n 3 "${OUT}/gate-${DIRTY}.log" 2>/dev/null)"; fi

# Review 1 F1 of #295: nor does a person's own ignore file, or a setting on submodules.
printf '*\n' >"${T}/ignore"; printf '[core]\n\texcludesFile = %s\n' "${T}/ignore" >"${T}/settings"
( export GIT_CONFIG_GLOBAL="${T}/settings"; run "${DIRTY}" ); rc=$?
if [[ ${rc} -eq 2 && "$(tail -n 1 "${OUT}/gate-${DIRTY}.log")" == "gate-check: FAIL ${DIRTY} dirty-after" ]]; then ok; else bad "dirty, core.excludesFile: rc=${rc}: $(tail -n 3 "${OUT}/gate-${DIRTY}.log" 2>/dev/null)"; fi
S="${T}/subrepo"; g clone -q "${R}" "${S}"; g -C "${S}" checkout -q -b s
g init -q "${T}/inner"; g -C "${T}/inner" commit -q --allow-empty -m i
printf '%s\n' "$(printf 'test:\n%sgit init -q sub && git -C sub -c user.name=t -c user.email=t@example.invalid commit -q --allow-empty -m other\nlint:\n%secho lint ok\n' "${TAB}" "${TAB}")" >"${S}/Makefile"
g -C "${S}" add Makefile; g -C "${S}" update-index --add --cacheinfo "160000,$(git -C "${T}/inner" rev-parse HEAD),sub"
g -C "${S}" commit -q -m submodule; SUB="$(git -C "${S}" rev-parse HEAD)"; g -C "${S}" update-ref refs/remotes/origin/main "${SUB}"
printf '[diff]\n\tignoreSubmodules = all\n' >"${T}/settings"
( export GIT_CONFIG_GLOBAL="${T}/settings"; "${G}" --repo "${S}" --out "${OUT}" --targets "test lint" "${SUB}" >"${T}/stdout" 2>&1 ); rc=$?
if [[ ${rc} -eq 2 && "$(tail -n 1 "${OUT}/gate-${SUB}.log")" == "gate-check: FAIL ${SUB} dirty-after" ]]; then ok; else bad "a moved submodule, diff.ignoreSubmodules=all: rc=${rc}: $(tail -n 5 "${OUT}/gate-${SUB}.log" 2>/dev/null) $(cat "${T}/stdout")"; fi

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

# #222: a branch with any commit, of those origin/main doesn't have, whose
# author or committer isn't the agent account is refused before a target runs.
AE="12+acme-bot@users.noreply.github.com"
as() { # author-email committer-email message -> the sha of a new commit on R's branch
  GIT_AUTHOR_NAME=x GIT_AUTHOR_EMAIL="$1" GIT_COMMITTER_NAME=x GIT_COMMITTER_EMAIL="$2" git -C "${R}" commit -q --allow-empty -m "$3"; git -C "${R}" rev-parse HEAD
}
identity_refused() { # name sha want-line
  run "$2"; rc=$?
  if [[ ${rc} -eq 1 && "$(tail -n 1 "${OUT}/gate-$2.log")" == "gate-check: FAIL $2 commit-identity" ]] && grep -q -- "$3" "${OUT}/gate-$2.log" \
    && grep -q -- "$3" "${T}/stdout" && ! grep -q '^target ' "${OUT}/gate-$2.log"; then ok; else bad "222: $1 (rc=${rc}): $(cat "${T}/stdout")"; fi
}
g -C "${R}" checkout -q -B id "${GREEN}"
git -C "${R}" update-ref refs/remotes/origin/main "${GREEN}"
A1="$(as "${AE}" "${AE}" "agent one")"
run "${A1}"; rc=$?
if [[ ${rc} -eq 0 ]] && grep -q '^commits since main: 1, all by the agent account' "${OUT}/gate-${A1}.log"; then ok; else bad "222: the agent's own commits (rc=${rc}): $(cat "${T}/stdout")"; fi
UP="$(as "12+Acme-Bot@Users.noreply.github.com" "${AE}" "case differs")"
run "${UP}"; rc=$?; if [[ ${rc} -eq 0 ]]; then ok; else bad "222: an address in another case (rc=${rc})"; fi
BA="$(as person@example.invalid "${AE}" "bad author")"
identity_refused "a person's author" "${BA}" "${BA:0:7}.* author person@example.invalid committer ${AE} 'bad author'"
# The bad commit is not the head: every commit of the branch counts.
OLD="$(as "${AE}" "${AE}" "good on top of bad")"
identity_refused "a bad commit under a good head" "${OLD}" "author person@example.invalid"
g -C "${R}" checkout -q -B id2 "${A1}"
BC="$(as "${AE}" noreply@github.com "bad committer")"
identity_refused "a committer that isn't the agent" "${BC}" "committer noreply@github.com 'bad committer'"
# An empty email is no identity, and the subject never stands in for it.
g -C "${R}" checkout -q -B id3 "${A1}"
BE="$(as '' "${AE}" "${AE}")"
if [[ "${BE}" != "${A1}" ]]; then ok; else bad "222: (setup) git made no commit with an empty author email"; fi
identity_refused "an empty author email" "${BE}" "author <none> committer ${AE}"
# A commit main already has is main's, whoever made it.
git -C "${R}" update-ref refs/remotes/origin/main "${OLD}"
run "${OLD}"; rc=$?; if [[ ${rc} -eq 0 ]]; then ok; else bad "222: commits main has are not checked (rc=${rc}): $(cat "${T}/stdout")"; fi
# No origin/main: the whole history is checked (fails closed).
git -C "${R}" update-ref -d refs/remotes/origin/main
identity_refused "no origin/main: the whole history" "${A1}" "author t@example.invalid"
git -C "${R}" update-ref refs/remotes/origin/main "${GREEN}"
# K1: a config that gives no identity, or no config, is exit 2: nothing run, no log.
printf 'FACTORY_REPOS=()\nFACTORY_COMMIT_IDENTITIES="%s"\n' "${AE}" >"${T}/cfg-noaccount"
OUT="${T}/out-k1"; mkdir -p "${OUT}"
for c in cfg-noaccount cfg-missing; do
  FACTORY_CONFIG="${T}/${c}" run "${A1}"; rc=$?
  if [[ ${rc} -eq 2 && ! -e "${OUT}/gate-${A1}.log" ]] && grep -q "agent account" "${T}/stdout"; then ok; else bad "222: ${c} (rc=${rc}): $(cat "${T}/stdout")"; fi
done

# Review 1 F1: the identity comes from the config file, never the environment.
printf 'FACTORY_REPOS=()\nFACTORY_COMMIT_IDENTITIES="%s 9+person@users.noreply.github.com"\n' "${AE}" >"${T}/cfg-envaccount"
g -C "${R}" checkout -q -B id4 "${A1}"
PE="$(as 9+person@users.noreply.github.com 9+person@users.noreply.github.com "a person's")"
FACTORY_AGENT_ACCOUNT=person FACTORY_CONFIG="${T}/cfg-envaccount" run "${PE}"; rc=$?
if [[ ${rc} -eq 2 && ! -e "${OUT}/gate-${PE}.log" ]]; then ok; else bad "222 F1: an account from the environment (rc=${rc}): $(cat "${T}/stdout")"; fi
# F2: a shallow clone's list of commits stops at its boundary: refused, exit 2.
SH="${T}/shallow"; g clone -q --depth 1 --branch id "file://${R}" "${SH}"
SHEAD="$(git -C "${SH}" rev-parse HEAD)"
"${G}" --repo "${SH}" --out "${OUT}" --targets "good" "${SHEAD}" >"${T}/stdout" 2>&1; rc=$?
if [[ ${rc} -eq 2 ]] && grep -q shallow "${T}/stdout"; then ok; else bad "222 F2: a shallow clone (rc=${rc}): $(cat "${T}/stdout")"; fi
# F6: a replace ref can't stand in for a commit, nor a separator in an email
# for the columns after it.
git -C "${R}" replace "${PE}" "${A1}"
identity_refused "F6: a replace ref over a person's commit" "${PE}" "author 9+person@users.noreply.github.com"
git -C "${R}" replace -d "${PE}" >/dev/null
g -C "${R}" checkout -q -B id5 "${A1}"
US="$(as "${AE}"$'\x1f'"${AE}" person@example.invalid "separator")"
identity_refused "F6: a separator in the author's email" "${US}" "committer person@example.invalid 'separator'"
# F4: a refusal leaves no temp folder.
mkdir -p "${T}/tmproot"
TMPDIR="${T}/tmproot" FACTORY_CONFIG="${T}/cfg-missing" run "${A1}"; rc=$?
if [[ ${rc} -eq 2 && -z "$(ls -A "${T}/tmproot")" ]]; then ok; else bad "222 F4: temp left behind (rc=${rc}): $(ls "${T}/tmproot")"; fi

echo "gate-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
