#!/usr/bin/env bash
# needs: docker
# Tests for the execute-gate rule in manifest.sh advance (#71; Alexis,
# 2026-12-05): in a direct-push repo, or one that lists gate targets (#123),
# closing execute needs a gate-check.sh PASS
# log for the head of the manifest's branch, with the repo's gate targets at
# that commit; the merge mode must read cleanly. advance validates the work
# directory with artifact-check.sh in Docker, so this suite needs Docker (the
# macOS CI job skips it, like the other Docker suites). Split from
# gate-check.test.sh, whose gate-check.sh cases run everywhere.
# Usage: scripts/tests/gate-check-advance.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
# manifest.sh mirrors advance, reopen and close-unfinished to the tracker
# (#55): a stub here, never the network.
printf '#!/usr/bin/env bash\nexit 0\n' >"${T}/tracker-stub"; chmod +x "${T}/tracker-stub"; export FACTORY_TRACKER="${T}/tracker-stub"
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE
# gate-check.sh checks who committed (#222): the fixtures commit as this agent account.
unset GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL
printf 'FACTORY_REPOS=()\nFACTORY_AGENT_ACCOUNT=t\nFACTORY_COMMIT_IDENTITIES=t@users.noreply.github.com\n' >"${T}/gate-config"
export FACTORY_CONFIG="${T}/gate-config"
G="${HERE}/gate-check.sh"
pass=0; fail=0
ok()  { pass=$((pass+1)); }
bad() { fail=$((fail+1)); echo "FAIL $*"; }
g() { git -c user.name=t -c user.email=t@users.noreply.github.com -c init.defaultBranch=main "$@"; }

# A fixture repo whose Makefile targets do what each commit says.
R="${T}/repo"; mkdir -p "${R}"; g -C "${R}" init -q
g -C "${R}" remote add origin https://github.com/ae-lexs/ai-software-factory.git
# T4 (#76): a standards: block before `gate`, so the targets are read past it.
printf 'repos:\n  ae-lexs/ai-software-factory:\n    merge: direct-push\n    standards:\n      sources: [standards/README.md]\n      branch: "{type}/{issue}-{slug}"\n      commit: conventional\n      pr_template: templates/pr.md\n      issue_template: templates/ticket.md\n      red_commit: allowed-on-branch\n    gate: [test, lint]\n' >"${R}/factory.yaml"
commit() { # message makefile-body
  printf '%s\n' "$2" >"${R}/Makefile"; g -C "${R}" add -A; g -C "${R}" commit -q -m "$1"; g -C "${R}" rev-parse HEAD
}
TAB="$(printf '\t')"
GREEN="$(commit green "$(printf 'test:\n%secho tests ok\nlint:\n%secho lint ok\n' "${TAB}" "${TAB}")")"
RED="$(commit red "$(printf 'test:\n%secho a test failed; exit 1\nlint:\n%secho lint ok\n' "${TAB}" "${TAB}")")"
DIRTY="$(commit dirty "$(printf 'test:\n%stouch stray-file\nlint:\n%secho lint ok\n' "${TAB}" "${TAB}")")"
OUT="${T}/out"; mkdir -p "${OUT}"

run() { "${G}" --repo "${R}" --out "${OUT}" --targets "test lint" "$@" >"${T}/stdout" 2>&1; }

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
# The good case: the head's PASS log with the listed targets.
adv "${D}" "gate-${GREEN}.log: make test, lint green"; rc=$?
if [[ ${rc} -eq 0 ]] && grep -q '^stage: review$' "${D}/manifest.md"; then ok; else bad "advance refused the head's PASS log (rc=${rc}): $(cat "${T}/stdout")"; fi
# A pull-request repo (D1) keeps free-text evidence.
P="${T}/w/pr"
mk_manifest "${P}" ae-lexs/realtime-messaging-platform
adv "${P}" "CI green on the PR head"; rc=$?
if [[ ${rc} -eq 0 ]]; then ok; else bad "advance refused prose in a pull-request repo (rc=${rc}): $(cat "${T}/stdout")"; fi


# I3: a log whose name and recorded commit differ is refused: the header names
# another SHA, though the name and the last line agree.
H3="${T}/w/header"; mk_manifest "${H3}" ae-lexs/ai-software-factory work/9
sed "1s/.*/gate-check: ${RED}/" "${OUT2}/gate-${GREEN}.log" >"${H3}/gate-${GREEN}.log"
refused "a log whose header names another commit" "${H3}" "gate-${GREEN}.log" "records commit"

# I1: advance fails closed when the merge mode can't be read. A copy of the
# scripts, schemas and factory.yaml is run with each broken factory.yaml.
UL="${T}/w/unlisted"; mk_manifest "${UL}" acme/unlisted work/9
refused "a repo not listed in factory.yaml" "${UL}" "anything" "merge mode"
# factory#134: a fixture copy of the clone breaks factory.yaml on purpose, which
# the wrapper's pin check (ADR-001 D5) would refuse before manifest.sh reads it.
# Its factory-config.sh forwards to the real clone's wrapper, so the config is
# read under the real clone's pin, and the refusal under test is manifest.sh's.
fwd() { printf '#!/usr/bin/env bash\nexec %q "$@"\n' "${HERE}/factory-config.sh" >"$1/scripts/factory-config.sh" && chmod +x "$1/scripts/factory-config.sh" || exit 2; }
fx_refused() { # name how-to-break
  local fx="${T}/fx-$1"; mkdir -p "${fx}"
  cp -R "${HERE}" "${fx}/scripts"; cp -R "${HERE}/../schemas" "${fx}/schemas"; cp "${HERE}/../factory.yaml" "${fx}/factory.yaml"
  fwd "${fx}"
  ( cd "${fx}" && eval "$2" )
  local d="${T}/w/fx-$1"; mk_manifest "${d}" ae-lexs/ai-software-factory work/9
  FACTORY_CONFIG="${T}/cfg" "${fx}/scripts/manifest.sh" advance "${d}/manifest.md" "prose" review "gate" >"${T}/stdout" 2>&1; rc=$?
  chmod -R u+rw "${fx}" 2>/dev/null
  if [[ ${rc} -eq 2 ]] && grep -q '^stage: execute$' "${d}/manifest.md" && grep -q "merge mode" "${T}/stdout"; then ok; else bad "I1: $1 (rc=${rc}): $(cat "${T}/stdout")"; fi
}
fx_refused missing    'rm -f factory.yaml'
fx_refused unreadable 'chmod 000 factory.yaml'
fx_refused comment    "sed -i.bak 's|^  ae-lexs/ai-software-factory:\$|  ae-lexs/ai-software-factory:   # the factory|' factory.yaml"

# #123 (D1 a): a repo that lists `gate` targets needs the gate-check log to
# close execute whatever its merge mode, so moving the factory to the
# pull-request flow weakens nothing. A copy whose factory.yaml sets the factory
# to pull-request (its gate list kept) still refuses prose evidence.
PRG="${T}/fx-prgate"; mkdir -p "${PRG}"
cp -R "${HERE}" "${PRG}/scripts"; cp -R "${HERE}/../schemas" "${PRG}/schemas"; fwd "${PRG}"
awk '$0=="  ae-lexs/ai-software-factory:"{inr=1; print; next} inr && /^  [^ ]/{inr=0} inr && /^    merge:/{print "    merge: pull-request"; next} {print}' "${HERE}/../factory.yaml" >"${PRG}/factory.yaml"
if grep -q '^    merge: pull-request$' "${PRG}/factory.yaml" && grep -q '^    gate: ' "${PRG}/factory.yaml"; then ok; else bad "#123: the fixture factory.yaml isn't pull-request with a gate list"; fi
PD="${T}/w/prgate"; mk_manifest "${PD}" ae-lexs/ai-software-factory work/9
FACTORY_CONFIG="${T}/cfg" "${PRG}/scripts/manifest.sh" advance "${PD}/manifest.md" "CI green on the PR head" review "gate" >"${T}/stdout" 2>&1; rc=$?
if [[ ${rc} -eq 2 ]] && grep -q '^stage: execute$' "${PD}/manifest.md" && grep -q 'needs a gate-check.sh log' "${T}/stdout"; then ok; else bad "#123: a pull-request repo with gate targets closed execute on prose (rc=${rc}): $(cat "${T}/stdout")"; fi

# #123 review attempt 1, F1 (K1): a `gate` key the reader doesn't know the shape
# of is a refusal, never "no gate" (which would let prose close execute). Each
# variant names the same key; all but `nested` are valid YAML (nested is a
# parse error, also refused).
gate_shape() { # name sed-expression
  local d="${T}/fx-gs-$1" w="${T}/w/gs-$1"
  mkdir -p "${d}"; cp -R "${PRG}/scripts" "${d}/scripts"; cp -R "${PRG}/schemas" "${d}/schemas"; fwd "${d}"
  sed "$2" "${PRG}/factory.yaml" >"${d}/factory.yaml"
  if ! grep -q '^    gate: ' "${d}/factory.yaml"; then :; else bad "#123 F1 $1: the fixture still has a plain gate line"; return; fi
  mk_manifest "${w}" ae-lexs/ai-software-factory work/9
  FACTORY_CONFIG="${T}/cfg" "${d}/scripts/manifest.sh" advance "${w}/manifest.md" "CI green on the PR head" review "gate" >"${T}/stdout" 2>&1; rc=$?
  if [[ ${rc} -eq 2 ]] && grep -q '^stage: execute$' "${w}/manifest.md" && grep -q 'gate' "${T}/stdout"; then ok; else bad "#123 F1 $1: an unknown gate shape closed execute or wasn't refused (rc=${rc}): $(cat "${T}/stdout")"; fi
}
gate_shape double-quoted 's|^    gate: |    "gate": |'
gate_shape single-quoted "s|^    gate: |    'gate': |"
gate_shape spaced        's|^    gate: |    gate : |'
gate_shape nested        's|^    gate: |      gate: |'

# #123 review attempt 2, F1' (K1; orchestrator decision, 2026-12-06): has_gate
# accepts only the canonical form of a repo entry. A comment line inside the
# entry (at any indent), a tagged, anchored or explicit key, or an alias value
# exits 2 and names the line (factory.yaml:<n>), so prose never closes execute
# and the reader never guesses. Each case is valid YAML naming the same gate.
entry_refused() { # name awk-program want-text
  local d="${T}/fx-en-$1" w="${T}/w/en-$1"
  mkdir -p "${d}"; cp -R "${PRG}/scripts" "${d}/scripts"; cp -R "${PRG}/schemas" "${d}/schemas"; fwd "${d}"
  awk "$2" "${PRG}/factory.yaml" >"${d}/factory.yaml"
  if cmp -s "${PRG}/factory.yaml" "${d}/factory.yaml"; then bad "#123 F1' $1: the fixture didn't change factory.yaml"; return; fi
  mk_manifest "${w}" ae-lexs/ai-software-factory work/9
  FACTORY_CONFIG="${T}/cfg" "${d}/scripts/manifest.sh" advance "${w}/manifest.md" "CI green on the PR head" review "gate" >"${T}/stdout" 2>&1; rc=$?
  if [[ ${rc} -eq 2 ]] && grep -q '^stage: execute$' "${w}/manifest.md" \
    && grep -Eq "factory\.yaml:[0-9]+: .*$3" "${T}/stdout"; then ok
  else bad "#123 F1' $1: not refused with the line named (rc=${rc}): $(cat "${T}/stdout")"; fi
}
G4="\$0 ~ /^    gate: /"
entry_refused comment-2 "${G4} { print \"  # gate targets\" } { print }" '# gate targets'
entry_refused comment-4 "${G4} { print \"    # gate targets\" } { print }" '# gate targets'
entry_refused comment-0 "${G4} { print \"# gate targets\" } { print }" '# gate targets'
entry_refused comment-6 "\$0 ~ /^      commit: / { print \"      # commit style\" } { print }" '# commit style'
entry_refused tag       "${G4} { sub(/^    gate:/, \"    !!str gate:\") } { print }" '!!str gate'
entry_refused anchor    "${G4} { \$0 = \"    &k gate: [test, lint, scan]\" } { print }" '&k gate'
entry_refused explicit  "${G4} { print \"    ? gate\"; sub(/^    gate:/, \"    :\") } { print }" '\? gate'
entry_refused alias     "${G4} { \$0 = \"    gate: *g\" } { print }" 'gate: \*g'
entry_refused anchored-value "${G4} { \$0 = \"    gate: &g [test, lint, scan]\" } { print }" 'gate: &g'
# A tagged merge value is refused before has_gate runs, by I1 (merge mode
# unreadable). The real file's shape (a column-0 comment past a blank line
# after the entry, trailing comments on value lines) still reads: the
# pull-request copy above was refused for the log, not for its form.

# #123: the factory itself is on the pull-request flow (#105).
fm="$(awk '$0=="  ae-lexs/ai-software-factory:"{inr=1; next} inr && /^  [^ ]/{inr=0} inr && /^    merge:/{v=$0; sub(/^    merge:[[:space:]]*/, "", v); sub(/[[:space:]]+#.*$/, "", v); print v; exit}' "${HERE}/../factory.yaml")"
if [[ "${fm}" == pull-request ]]; then ok; else bad "#123: factory.yaml sets the factory's merge to '${fm}', want pull-request"; fi

# #204: `manifest.sh needs-gate-log MANIFEST` is advance's own rule, for the
# Go callers (factory iteration's gate-pass, factory run's gate): exit 0 when
# closing execute needs a gate-check log (direct-push, or the entry has a `gate`
# key), 1 when it doesn't (pull-request with no `gate`: RMP, the fixture), 2
# when it can't tell (K1: never "not needed" on a read it couldn't make). It
# reads factory.yaml only and writes nothing.
needs() { # name factory-dir manifest want-rc [stderr-pattern]
  cp "$3" "${T}/before.md"
  FACTORY_CONFIG="${T}/cfg" "$2/scripts/manifest.sh" needs-gate-log "$3" >"${T}/stdout" 2>&1; rc=$?
  if [[ ${rc} -ne $4 ]]; then bad "#204 $1: exit ${rc}, want $4: $(cat "${T}/stdout")"; return; fi
  if [[ -n "${5:-}" ]] && ! grep -Eq -- "$5" "${T}/stdout"; then bad "#204 $1: no '$5' in: $(cat "${T}/stdout")"; return; fi
  if cmp -s "${T}/before.md" "$3"; then ok; else bad "#204 $1: the manifest changed"; fi
}
REAL="${HERE}/.."
NF="${T}/w/ng-factory"; mk_manifest "${NF}" ae-lexs/ai-software-factory work/9
NR="${T}/w/ng-rmp"; mk_manifest "${NR}" ae-lexs/realtime-messaging-platform work/9
NX="${T}/w/ng-fixture"; mk_manifest "${NX}" ae-lexs/factory-fixture docs/1-x
needs "the factory: pull-request with gate targets" "${REAL}" "${NF}/manifest.md" 0
needs "RMP: pull-request, no gate" "${REAL}" "${NR}/manifest.md" 1
needs "the fixture: pull-request, no gate (its entry exists)" "${REAL}" "${NX}/manifest.md" 1
needs "a repo not listed" "${REAL}" "${UL}/manifest.md" 2 "merge mode"
# A direct-push copy with no gate list still needs the log (#71 D1).
DPN="${T}/fx-dp-nogate"; mkdir -p "${DPN}"
cp -R "${HERE}" "${DPN}/scripts"; cp -R "${HERE}/../schemas" "${DPN}/schemas"; fwd "${DPN}"
awk '$0=="  ae-lexs/ai-software-factory:"{inr=1; print; next} inr && /^  [^ ]/{inr=0} inr && /^    merge:/{print "    merge: direct-push"; next} inr && /^    gate:/{next} {print}' "${HERE}/../factory.yaml" >"${DPN}/factory.yaml"
if grep -q '^    merge: direct-push$' "${DPN}/factory.yaml"; then ok; else bad "#204: the direct-push fixture factory.yaml has no direct-push line"; fi
needs "direct-push, no gate" "${DPN}" "${NF}/manifest.md" 0
NM="${T}/fx-ng-missing"; mkdir -p "${NM}"; cp -R "${HERE}" "${NM}/scripts"; cp -R "${HERE}/../schemas" "${NM}/schemas"; fwd "${NM}"
needs "factory.yaml missing" "${NM}" "${NR}/manifest.md" 2
NC="${T}/fx-ng-comment"; mkdir -p "${NC}"; cp -R "${PRG}/scripts" "${NC}/scripts"; cp -R "${PRG}/schemas" "${NC}/schemas"; fwd "${NC}"
awk "${G4} { print \"    # gate targets\" } { print }" "${PRG}/factory.yaml" >"${NC}/factory.yaml"
needs "an entry line not in canonical form" "${NC}" "${NF}/manifest.md" 2 'factory\.yaml:[0-9]+: .*# gate targets'
FACTORY_CONFIG="${T}/cfg" "${HERE}/manifest.sh" needs-gate-log "${NR}/manifest.md" extra >/dev/null 2>&1; rc=$?
if [[ ${rc} -eq 2 ]]; then ok; else bad "#204: needs-gate-log with an extra argument exited ${rc}, want 2 (usage)"; fi

# #204 review 1 F1: the evidence `factory run` cites where no gate log is
# needed, the head's CI, closes execute in such a repo (with the real
# artifact-check), and never in one that lists gate targets.
ci_evidence() { # name repo want-rc want-stage
  local w="${T}/w/ci-$1" ev="https://github.com/$2/commit/${GREEN}/checks"
  mk_manifest "${w}" "$2" docs/1-x
  FACTORY_CONFIG="${T}/cfg" "${HERE}/manifest.sh" advance "${w}/manifest.md" "${ev}" review "ci" >"${T}/stdout" 2>&1; rc=$?
  if [[ ${rc} -ne $3 ]] || ! grep -q "^stage: $4\$" "${w}/manifest.md"; then bad "#204 F1 $1: exit ${rc}, want $3 at $4: $(cat "${T}/stdout")"; return; fi
  if [[ $3 -ne 0 ]] || grep -qxF "    gate_evidence: ${ev}" "${w}/manifest.md"; then ok; else bad "#204 F1 $1: the evidence isn't ${ev}"; fi
}
ci_evidence fixture ae-lexs/factory-fixture 0 review
ci_evidence rmp ae-lexs/realtime-messaging-platform 0 review
ci_evidence factory ae-lexs/ai-software-factory 2 execute

echo "gate-check-advance: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
