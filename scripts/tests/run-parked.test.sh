#!/usr/bin/env bash
# The live check of #246: `bin/factory run --agent-merge` on a fixture item at
# review whose diff can't be read. The item is parked, and nothing is reviewed
# or merged. The same fixture with a diff that can be read does merge, so the
# check can't pass by never reaching the merge.
# And #248: a branch that deletes a test stops the line, whether or not git
# prints the test's name in quotes.
#
# Real: bin/factory (run, review-folder, config, queue), git, manifest.sh,
# claim.sh, factory-new.sh, repo-standards.sh and public-artifact-check.sh, in
# a copy of this tree. Stand-ins, since the fixture's repo isn't on GitHub: gh,
# the scripts that only ask GitHub (the board, the checks, merge-eligible), the
# reviewer child, the iteration's verdict, and docker, which only
# artifact-check.sh calls here. The merge is a line in the gh stand-in's record.
# Usage: scripts/tests/run-parked.test.sh
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
unset FACTORY_CLONE FACTORY_SESSION_ID CLAUDE_CODE_SESSION_ID GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR GIT_OBJECT_DIRECTORY GIT_PREFIX
[[ -x "${HERE}/bin/factory" ]] || { echo "FAIL: no ${HERE}/bin/factory; run make install" >&2; exit 1; }
BUILT="$("${HERE}/bin/factory" commit 2>/dev/null)"
[[ "${BUILT}" =~ ^[0-9a-f]{40}$ ]] || { echo "FAIL: ${HERE}/bin/factory was built from '${BUILT}', which factory run refuses (#263); commit the Go changes, then make install" >&2; exit 1; }
REAL_GIT="$(command -v git)" || exit 1
export REAL_GIT GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=fixture GIT_AUTHOR_EMAIL=fixture@example.invalid GIT_COMMITTER_NAME=fixture GIT_COMMITTER_EMAIL=fixture@example.invalid
fails=0
ok() { if [[ "$2" == "$3" ]]; then echo "ok $1"; else echo "FAIL $1: got '$2', want '$3'"; fails=$((fails + 1)); fi; }
die() { echo "FAIL: no fixture: $*" >&2; exit 1; }
REPO=ae-lexs/factory-fixture
BR=fix/7-x

stub() { cat >"$1" && chmod +x "$1"; }

# One fixture per case, in ${T}/NAME: the clone, the target repo and its bare
# origin, the notes repo, and a home of its own.
fixture() { # NAME
  F="${T}/$1"; C="${F}/clone"; REC="${F}/rec"
  mkdir -p "${C}/bin" "${F}/bin" "${F}/home" "${F}/scratch" "${F}/notes/work/7" "${F}/notes/reports" "${F}/repo" || die mkdir
  local d s
  for d in scripts schemas templates stages skills standards factory.yaml; do cp -R "${HERE}/${d}" "${C}/${d}" || die "copy ${d}"; done
  cp "${HERE}/bin/factory" "${C}/bin/factory" || die binary
  { git init -q -b main "${C}" && git -C "${C}" add factory.yaml && git -C "${C}" commit -q -m clone; } || die clone
  # factory run compares the binary's commit with the clone's origin/main (#263):
  # an origin whose main is that commit.
  { git init -q --bare "${F}/clone-origin.git" && git -C "${C}" remote add origin "${F}/clone-origin.git" && git -C "${C}" fetch -q "${HERE}" HEAD \
    && git -C "${C}" push -q origin "${BUILT}:refs/heads/main"; } || die "the clone's origin at ${BUILT}"
  { git init -q --bare -b main "${F}/origin.git" && git init -q -b main "${F}/repo" && git -C "${F}/repo" remote add origin "${F}/origin.git"; } || die repo
  echo a >"${F}/repo/a.txt"
  { mkdir "${F}/repo/t" && echo 'package t' >"${F}/repo/t/a_test.go" && echo 'package t' >"${F}/repo/t/é_test.go"; } || die tests
  { git -C "${F}/repo" add a.txt t && git -C "${F}/repo" commit -q -m a && git -C "${F}/repo" push -q origin main; } || die main
  { git -C "${F}/repo" checkout -q -b "${BR}" && echo b >"${F}/repo/b.txt" && git -C "${F}/repo" add b.txt && git -C "${F}/repo" commit -q -m b \
    && git -C "${F}/repo" push -q origin "${BR}" && git -C "${F}/repo" checkout -q main && git -C "${F}/repo" branch -q -D "${BR}"; } || die branch
  cat >"${F}/notes/work/7/manifest.md" <<MD
---
type: manifest
schema_version: 1
id: 7
title: "fix: a fixture item"
stage: review
issue: https://github.com/${REPO}/issues/7
pr: https://github.com/${REPO}/pull/9
branch: ${BR}
repo: ${REPO}
owner: null
claimed_at: null
artifacts:
  - https://github.com/${REPO}/issues/7
stages:
  - name: review
    entered: 2026-12-25T00:00:00Z
    left: null
    gate_evidence: null
updated: 2026-12-25T00:00:00Z
external_updated: 2026-12-25T00:00:00Z
threat_class: mistakes
appetite: half day
---

# Work item 7

## Log

| When (UTC) | Stage | Change |
|---|---|---|
| 2026-12-25T00:00:00Z | review | fixture |
MD
  printf -- '---\ntype: spec\nschema_version: 1\nwork_item: %s#7\ncreated: 2026-12-25\n---\n\n# Spec\n\nAdd b.txt.\n' "${REPO}" >"${F}/notes/work/7/spec.md"
  printf '# none\n' >"${F}/deny.txt"
  cat >"${F}/config" <<CFG
FACTORY_HOME="${C}"
FACTORY_REPOS=(
  "${REPO}|${F}/notes/work|${F}/repo"
)
PUBLIC_ARTIFACT_DENY_FILE="${F}/deny.txt"
FACTORY_REPORTS="${F}/notes/reports"
FACTORY_NOTES_REPO="${F}/notes"
FACTORY_SCRATCH_ROOT="${F}/scratch"
FACTORY_AGENT_ACCOUNT=fixture-agent
FACTORY_AGENT_GH_CONFIG_DIR="${F}/home"
FACTORY_COMMIT_IDENTITIES="1+fixture-agent@users.noreply.github.com"
CFG
  stub "${F}/bin/gh" <<'SH'
#!/bin/sh
echo "gh $*" >>"${REC}"
case "$1 $2" in "pr view") echo "${BODY:-Adds b.txt (no link: the fixture has nothing to link).}" ;; esac
SH
  # artifact-check.sh's validator image: the macOS CI runner has no Docker, and
  # the fixture's own files aren't what is tested here.
  printf '#!/bin/sh\nexit 0\n' | stub "${F}/bin/docker"
  # git is the real one, but for the read that BREAK names.
  stub "${F}/bin/git" <<'SH'
#!/bin/sh
case "${BREAK:-}:$*" in
  names:"diff --name-status "* | gate:"diff -U0 "*)
    echo "fatal: unable to read tree" >&2; exit 128 ;;
esac
exec "${REAL_GIT}" "$@"
SH
  stub "${C}/scripts/tracker-gh.sh" <<'SH'
#!/bin/sh
case "$1" in
  queue-fields) printf '7\tFixture\t1\t0\tOPEN\n' ;;
  # As the real script: nothing is sent that the public-artifact check refuses.
  comment) "$(dirname "$0")/public-artifact-check.sh" "$4" >&2 || exit 1; echo "comment $(cat "$4")" >>"${REC}" ;;
  *) echo "tracker $*" >>"${REC}" ;;
esac
SH
  for s in merge-checks sync-check merge-eligible; do printf '#!/bin/sh\nexit 0\n' | stub "${C}/scripts/${s}.sh"; done
  printf '#!/bin/sh\necho next=done\n' | stub "${C}/scripts/iteration.sh"
  # The reviewer child: a review.md in its working folder, and its session.
  stub "${C}/scripts/run-attempt.sh" <<'SH'
#!/bin/sh
echo "child $*" >>"${REC}"
while [ $# -gt 0 ]; do
  case "$1" in --workdir) w="$2"; shift ;; --out) o="$2"; shift ;; --session-id) s="$2"; shift ;; esac
  shift
done
echo "# review" >"${w}/review.md"
printf '{"session_id":"%s"}\n' "${s}" >"${o}/result.json"
SH
}

# The run, as Alexis starts it.
run() { # [BREAK]
  : >"${REC}"
  env REC="${REC}" BREAK="${1:-}" HOME="${F}/home" FACTORY_CONFIG="${F}/config" PATH="${F}/bin:${PATH}" \
    "${C}/scripts/run.sh" --phase Fixture --minutes 600 --agent-merge "${REPO}" >"${F}/out" 2>&1
}
count() { grep -c -- "$1" "$2" 2>/dev/null; }
result() { sed -n 's/^| #7 | review | \([a-z]*\) |.*/\1/p' "${F}"/notes/reports/*.md; }
parked() { # NAME
  ok "$1: the run ends well" "${rc}" 0
  ok "$1: the report says parked" "$(result)" parked
  ok "$1: the issue is told why" "$(count '^comment .*run started' "${REC}")/$(count "the diff can't be read" "${REC}")" 1/1
  ok "$1: no reviewer starts" "$(count '^child' "${REC}")" 0
  ok "$1: nothing merges" "$(count '^gh pr merge' "${REC}")" 0
  ok "$1: the item stays at review, unclaimed" "$(grep -cE '^(stage: review|owner: null)$' "${F}/notes/work/7/manifest.md")" 2
}

readable() {
  fixture readable; run; rc=$?
  ok "a diff that can be read: the reviewer runs" "$(count '^child' "${REC}")" 1
  ok "a diff that can be read: it merges" "$(count '^gh pr merge' "${REC}")" 1
  ok "a diff that can be read: the report says merged" "$(result)" merged
  [[ ${fails} -eq 0 ]] || cat "${F}/out" "${REC}" "${F}"/notes/reports/*.md
}
# A claim in the pull request's body with no link and no reason (#294).
bareclaim() {
  fixture bareclaim; export BODY="Adds b.txt, and the [[ -f b.txt ]] test passes."; run; rc=$?
  ok "an unlinked claim: the run ends well" "${rc}" 0
  ok "an unlinked claim: the report says parked" "$(result)" parked
  ok "an unlinked claim: the issue is told which" "$(count 'line 1: no evidence link' "${REC}")/$(count '\[\[' "${REC}")" 1/0
  ok "an unlinked claim: no reviewer, no merge" "$(count '^child' "${REC}")/$(count '^gh pr merge' "${REC}")" 0/0
  [[ ${fails} -eq 0 ]] || cat "${F}/out" "${REC}" "${F}"/notes/reports/*.md
}
names() { fixture names; run names; rc=$?; parked "the file list fails"; }
gate() { fixture gate; run gate; rc=$?; parked "the factory.yaml read fails"; }
# With nothing in git's way: a branch that shares no history with main.
orphan() {
  fixture orphan
  { git -C "${F}/repo" checkout -q --orphan lone && git -C "${F}/repo" commit -q -m lone && git -C "${F}/repo" push -q -f origin "lone:${BR}" && git -C "${F}/repo" checkout -q main; } || die orphan
  run; rc=$?
  parked "no common history"
}

# A branch that also deletes a test: the run stops there, with the item left
# where it was. The ASCII name shows that the fixture reaches the check.
deleted() { # NAME TEST
  fixture "$1"
  { git -C "${F}/repo" checkout -q "${BR}" && git -C "${F}/repo" rm -q -- "$2" && git -C "${F}/repo" commit -q -m gone && git -C "${F}/repo" push -q origin "${BR}" && git -C "${F}/repo" checkout -q main; } || die "$1"
  run; rc=$?
  ok "$2 deleted: the run stops the line" "$((rc != 0))/$(count 'stop-the-line: #7' "${F}/out")" 1/1
  ok "$2 deleted: the stop names the file" "$(count "$2 (deleted)" "${F}/out")" 1
  ok "$2 deleted: the report says stopped" "$(result)" stopped
  ok "$2 deleted: no reviewer starts" "$(count '^child' "${REC}")" 0
  ok "$2 deleted: nothing merges" "$(count '^gh pr merge' "${REC}")" 0
  ok "$2 deleted: the item stays at review, unclaimed" "$(grep -cE '^(stage: review|owner: null)$' "${F}/notes/work/7/manifest.md")" 2
}
ascii() { deleted ascii t/a_test.go; }
nonascii() { deleted nonascii t/é_test.go; }
# A changed gate: line, with git set to colour everything (#248 review 1 F1).
gateline() {
  fixture gateline
  { git -C "${F}/repo" checkout -q "${BR}" && echo '  gate: "true"' >"${F}/repo/factory.yaml" && git -C "${F}/repo" add factory.yaml \
    && git -C "${F}/repo" commit -q -m gate && git -C "${F}/repo" push -q origin "${BR}" && git -C "${F}/repo" checkout -q main \
    && git -C "${F}/repo" config color.ui always; } || die gateline
  run; rc=$?
  ok "a gate: line changed, in colour: the run stops the line" "$((rc != 0))/$(count 'stop-the-line: #7' "${F}/out")" 1/1
  ok "a gate: line changed, in colour: the report says stopped" "$(result)" stopped
  ok "a gate: line changed, in colour: no reviewer, no merge" "$(count '^child' "${REC}")/$(count '^gh pr merge' "${REC}")" 0/0
}

# The cases share nothing, so they run side by side, each in a subshell with
# its own log. The total is fixed: a case that dies early is a failure.
for c in readable bareclaim names gate orphan ascii nonascii gateline; do "${c}" >"${T}/${c}.log" 2>&1 & done
wait
cat "${T}"/{readable,bareclaim,names,gate,orphan,ascii,nonascii,gateline}.log
passed="$(cat "${T}"/*.log | grep -c '^ok ')"
echo "run-parked: ${passed} of 40 checks passed"
[[ "${passed}" -eq 40 ]]
