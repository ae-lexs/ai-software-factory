#!/usr/bin/env bash
# Tests for scripts/macos-native-status.sh (#289): the commit status macos-native
# comes from a gate log committed on the pull request's head, and never says
# success for a run that failed, didn't finish or was for other code. Fixture
# repos; `gh` is a stand-in on PATH that records what is posted.
# Usage: scripts/tests/macos-native-status.test.sh
set -uo pipefail
S="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)/macos-native-status.sh"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.invalid GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.invalid
printf 'FACTORY_REPOS=()\nFACTORY_AGENT_ACCOUNT=acme-bot\nFACTORY_COMMIT_IDENTITIES="12+acme-bot@users.noreply.github.com"\n' >"${T}/config"
mkdir -p "${T}/bin"
cat >"${T}/bin/gh" <<'EOF'
#!/bin/bash
[[ "$1" == api ]] || { echo "stub: gh $*" >&2; exit 9; }
case "$*" in
  "api user") echo "{\"login\":\"${LOGIN:-acme-bot}\"}" ;;
  "api repos/o/r/pulls/9") echo "{\"state\":\"${PR_STATE:-open}\",\"head\":{\"sha\":\"$(cat "${STUB}/head")\"}}" ;;
  *"repos/o/r/statuses/"*)
    [[ "${POST_FAIL:-0}" == 0 ]] || { echo "gh: HTTP 403" >&2; exit 1; }
    printf '%s\n' "$@" >"${STUB}/posted"
    st="$(sed -n 's/^state=//p' "${STUB}/posted")"
    echo "{\"state\":\"${ANSWER:-${st}}\",\"context\":\"macos-native\",\"creator\":{\"login\":\"acme-bot\"}}" ;;
  *) echo "stub: unexpected gh $*" >&2; exit 9 ;;
esac
EOF
chmod +x "${T}/bin/gh"
export STUB="${T}" FACTORY_CONFIG="${T}/config" PATH="${T}/bin:${PATH}"
pass=0; fail=0

R=""; C=""; n=0
D=docs/work/7
new() { # [gate list]: a repo with main and one code commit C on a branch
  n=$((n+1)); R="${T}/r${n}"; mkdir -p "${R}/${D}"
  git init -q -b main "${R}"
  git -C "${R}" remote add origin https://github.com/o/r.git
  printf 'repos:\n  o/r:\n    merge: pull-request\n    gate: [%s]\n' "${1:-test, macos-native, lint}" >"${R}/factory.yaml"
  put a.txt a; git -C "${R}" checkout -q -b b; put a.txt b; C="$(git -C "${R}" rev-parse HEAD)"
}
put() { mkdir -p "$(dirname "${R}/$1")"; printf '%s\n' "$2" >"${R}/$1"; git -C "${R}" add -A; git -C "${R}" commit -q -m "$1"; git -C "${R}" rev-parse HEAD >"${T}/head"; }
gatelog() { # SHA LAST_LINE [targets]: commits the log for SHA
  put "${D}/gate-$1.log" "gate-check: $1
targets: ${3:-test macos-native lint}
target test: exit 0
$2"
}
check() { # NAME WANT_EXIT WANT_TEXT WANT_STATE|none
  local out rc=0 st=none
  rm -f "${T}/posted"
  out="$("${S}" --repo "${R}" "o/r#7" 9 2>&1)" || rc=$?
  [[ -f "${T}/posted" ]] && st="$(sed -n 's/^state=//p' "${T}/posted")"
  if [[ ${rc} -eq $2 && "${out}" == *"$3"* && "${st}" == "$4" ]]; then pass=$((pass+1)); echo "PASS $1"
  else fail=$((fail+1)); echo "FAIL $1: rc=${rc} (want $2), posted ${st} (want $4), no '$3' in: ${out}"; fi
}
posted() { if grep -qxF -- "$2" "${T}/posted" 2>/dev/null; then pass=$((pass+1)); echo "PASS $1"; else fail=$((fail+1)); echo "FAIL $1: no '$2' in $(cat "${T}/posted" 2>/dev/null)"; fi; }

# ---- success ---------------------------------------------------------------
new; gatelog "${C}" "gate-check: PASS ${C}"; H="$(cat "${T}/head")"
check "the log committed on top of its commit" 0 "success" success
posted "on the pull request's head" "repos/o/r/statuses/${H}"
posted "the context" "context=macos-native"
posted "the log's path in the description" "description=gate PASS on ${C:0:7}: ${D}/gate-${C}.log"
posted "a link to the log at the head" "target_url=https://github.com/o/r/blob/${H}/${D}/gate-${C}.log"
put "${D}/review.md" r; put "${D}/review-1.md" r
check "a review on top of the log" 0 "success" success

# ---- failure ---------------------------------------------------------------
for t in test macos-native; do
  new; gatelog "${C}" "gate-check: FAIL ${C} ${t}"
  check "the gate failed at ${t}" 1 "failure" failure
done
new; gatelog "${C}" "gate-check: FAIL ${C} macos-native"; L="$(cat "${T}/head")"; gatelog "${L}" "gate-check: PASS ${L}"
check "a pass on a later commit with the same code doesn't hide a failure" 1 "failure" failure
# Review 1 F2: a committed failure counts wherever the branch keeps it.
new; gatelog "${C}" "gate-check: FAIL ${C} macos-native"; gatelog "${C}" "gate-check: PASS ${C}"
check "a second run on the same commit doesn't hide a failure" 1 "failure" failure
new; gatelog "${C}" "gate-check: FAIL ${C} macos-native"; git -C "${R}" rm -q "${D}/gate-${C}.log"; git -C "${R}" commit -q -m gone; L="$(git -C "${R}" rev-parse HEAD)"; gatelog "${L}" "gate-check: PASS ${L}"
check "a deleted log of a failure still counts" 1 "failure" failure
new; O="${C}"; git -C "${R}" commit -q --amend -m again; C="$(git -C "${R}" rev-parse HEAD)"; gatelog "${O}" "gate-check: FAIL ${O} test"; gatelog "${C}" "gate-check: PASS ${C}"
check "a failure on the commit before an amend, with the same code" 1 "failure" failure
new; X=0123456789abcdef0123456789abcdef01234567; gatelog "${X}" "gate-check: FAIL ${X} test"; gatelog "${C}" "gate-check: PASS ${C}"
check "a failure on a commit this clone doesn't have" 2 "0123456" none
new; O="$(git -C "${R}" commit-tree -m side "HEAD^{tree}")"; gatelog "${O}" "gate-check: PASS ${O}"
check "a pass on a commit that isn't in the branch" 2 "no gate log" none
new; gatelog "${C}" "gate-check: FAIL ${C} test"; git -C "${R}" checkout -q -b m "${C}"; put "${D}/review.md" r; git -C "${R}" merge -q --no-edit -s ours b; L="$(git -C "${R}" rev-parse HEAD)"; gatelog "${L}" "gate-check: PASS ${L}"
check "a failure that only a merged side holds" 1 "failure" failure
new; gatelog "${C}" "gate-check: FAIL ${C} test"; put a.txt fixed; F="$(cat "${T}/head")"; gatelog "${F}" "gate-check: PASS ${F}"
check "a failure on older code doesn't count" 0 "success" success

# ---- names and settings (#295 review 1 F4) ---------------------------------
printf '[log]\n\tfollow = true\n\tshowSignature = true\n[diff]\n\trelative = true\n\trenames = copies\n\tignoreSubmodules = all\n[color]\n\tui = always\n[core]\n\tquotePath = true\n' >"${T}/settings"
new; gatelog "${C}" "gate-check: FAIL ${C} test"; L="$(cat "${T}/head")"; gatelog "${L}" "gate-check: PASS ${L}"
GIT_CONFIG_GLOBAL="${T}/settings" check "a person's settings don't hide a failure" 1 "failure" failure
new; mkdir -p "${R}/${D}"; echo x >"${R}/${D}/a-first.log"; gatelog "${C}" "gate-check: FAIL ${C} test"; L="$(cat "${T}/head")"; gatelog "${L}" "gate-check: PASS ${L}"
check "a failure that isn't its commit's first file" 1 "failure" failure
new; gatelog "${C}" "gate-check: PASS ${C}"; put "$(printf '%s/x.log\n%s/y.log' "${D}" "${D}")" r
check "a name that reads as two logs" 2 "no gate log" none
new; gatelog "${C}" "gate-check: PASS ${C}"
git -C "${R}" update-index --add --cacheinfo "160000,${C},sub"; git -C "${R}" commit -q -m sub; git -C "${R}" rev-parse HEAD >"${T}/head"
GIT_CONFIG_GLOBAL="${T}/settings" check "a submodule added after the gate, ignoreSubmodules=all" 2 "no gate log" none

# ---- nothing posted --------------------------------------------------------
new; check "no log" 2 "no gate log" none
new; gatelog "${C}" "target macos-native: exit 0"
check "a log cut short" 2 "no gate log" none
new; gatelog "${C}" "gate-check: PASS ${C}"; put a.txt later
check "code changed after the gate" 2 "no gate log" none
new; gatelog "${C}" "gate-check: PASS ${C}"; put "${D}/spec.md" s
check "another file of the item changed after the gate" 2 "no gate log" none
new; gatelog "${C}" "gate-check: PASS ${C}"; put docs/work/8/review.md r
check "another item's review after the gate" 2 "no gate log" none
new; gatelog "${C}" "gate-check: FAIL ${C} lint"
check "the gate failed at another target" 2 "no gate log" none
new; gatelog "${C}" "gate-check: PASS ${C}" "test lint"
check "a log with other targets than the list" 2 "no gate log" none
new "test, lint"; gatelog "${C}" "gate-check: PASS ${C}" "test lint"
check "a gate that has no macos-native" 2 "macos-native" none
new; M="$(git -C "${R}" rev-parse main)"; gatelog "${M}" "gate-check: PASS ${M}"
check "a log for main's commit" 2 "no gate log" none
new; printf 'gate-check: %s\ntargets: test macos-native lint\ngate-check: PASS %s\n' "${C}" "${C}" >"${R}/${D}/gate-${C}.log"
check "a log that isn't committed" 2 "no gate log" none

new; gatelog "${C}" "gate-check: PASS ${C}"
PR_STATE=closed check "a closed pull request" 2 "closed" none
LOGIN=person check "another account" 2 "person" none
POST_FAIL=1 check "GitHub refuses the status" 2 "403" none
ANSWER=pending check "GitHub answers another state" 2 "pending" success
echo 0123456789abcdef0123456789abcdef01234567 >"${T}/head"
check "the head isn't in this clone" 2 "0123456" none
echo "" >"${T}/head"; check "no head in the answer" 2 "head" none
rc=0; "${S}" >/dev/null 2>&1 || rc=$?; if [[ ${rc} -eq 2 ]]; then pass=$((pass+1)); else fail=$((fail+1)); echo "FAIL usage: rc=${rc}"; fi
rc=0; "${S}" "o/r#x" 9 >/dev/null 2>&1 || rc=$?; if [[ ${rc} -eq 2 ]]; then pass=$((pass+1)); else fail=$((fail+1)); echo "FAIL a bad item: rc=${rc}"; fi

echo "macos-native-status: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
