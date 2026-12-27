#!/usr/bin/env bash
# needs: docker
# Tests for the artifact schemas (standards/artifacts.md): the validator
# (artifact-check.sh), /factory-new (factory-new.sh), the writer and gate guards
# in manifest.sh (advance, forward only, with the spec → execute appetite check
# and closed_as on done; reopen; close-unfinished: section 12), the notes-repo hook (hooks/notes-pre-commit, notes-hook.sh),
# the resume warning and the one-off migration (artifact-migrate.sh).
# Fixture files and throwaway git repos only, hooks on; the validator runs in
# its pinned uv container. Usage: scripts/tests/artifact-check.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
ROOT="$(cd "${HERE}/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
# manifest.sh mirrors advance, reopen and close-unfinished to the tracker
# (#55): a stub here, never the network.
printf '#!/usr/bin/env bash\nexit 0\n' >"${T}/tracker-stub"; chmod +x "${T}/tracker-stub"; export FACTORY_TRACKER="${T}/tracker-stub"
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 RESUME_SKIP_CHECKS=1
g() { git -c user.name=t -c user.email=t@example.invalid -c init.defaultBranch=main "$@"; }
mkdir -p "${T}/work" "${T}/other" "${T}/prompts" "${T}/reports"
printf 'FACTORY_REPOS=( "acme/app|%s/work|/nowhere" )\nFACTORY_PROMPTS=%q\nFACTORY_REPORTS=%q\nFACTORY_NOTES_REPO=%q\n' \
  "${T}" "${T}/prompts" "${T}/reports" "${T}/notes" >"${T}/config"
export FACTORY_CONFIG="${T}/config"
CHECK="${HERE}/artifact-check.sh"

pass=0; fail=0
result() { # ok name [output]
  if [[ "$1" -eq 1 ]]; then pass=$((pass+1)); printf 'PASS %s\n' "$2"; else fail=$((fail+1)); printf 'FAIL %s\n' "$2"; [[ -z "${3:-}" ]] || sed 's/^/       /' <<<"$3"; fi
}
check() { # name want-exit [grep-pattern] -- cmd...
  local name="$1" want="$2" pat="" out rc ok=1; shift 2
  if [[ "$1" != "--" ]]; then pat="$1"; shift; fi; shift
  out="$("$@" 2>&1)"; rc=$?
  [[ ${rc} -eq ${want} ]] || ok=0
  [[ -z "${pat}" ]] || grep -q -E -- "${pat}" <<<"${out}" || ok=0
  result ${ok} "${name} (want=${want} got=${rc})" "${out}"
}
has() { # name file pattern
  if grep -q -E -- "$3" "$2"; then result 1 "$1"; else result 0 "$1" "$(cat "$2")"; fi
}

manifest() { # file [extra frontmatter lines]
  mkdir -p "$(dirname "$1")"; cat >"$1" <<MD
---
type: manifest
schema_version: 1
id: 1
title: "Fixture item"
stage: execute
issue: https://github.com/acme/app/issues/1
pr: null
branch: null
repo: ae-lexs/realtime-messaging-platform
owner: null
claimed_at: null
backlog_order: 3
appetite: 1 day
threat_class: mistakes
blocked_by: [acme/app#2]
${2:-}
artifacts:
  - https://github.com/acme/app/issues/1
stages:
  - name: execute
    entered: 2000-01-01T00:00:00Z
    left: null
    gate_evidence: null
updated: 2000-01-01T00:00:00Z
external_updated: 2000-01-01T00:00:00Z
---

# Work item 1

## Log

| When (UTC) | Stage | Change |
|---|---|---|
| 2000-01-01T00:00:00Z | execute | Entered. |
MD
}
prose() { # file type [id-line]
  mkdir -p "$(dirname "$1")"
  printf -- '---\ntype: %s\nschema_version: 1\n%s\ncreated: 2000-01-01\n---\n\n# Body\n\nFree Markdown.\n' "$2" "${3:-work_item: acme/app#1}" >"$1"
}

# 1. A valid file of each type passes.
manifest "${T}/work/1/manifest.md"
for t in context-packet spec review verify-report escalation; do prose "${T}/work/1/${t}.md" "${t}"; done
prose "${T}/work/1/prompt-execute-1.md" compiled-prompt
prose "${T}/prompts/phase-1.md" compiled-prompt "phase: factory-phase-1"
prose "${T}/reports/phase-1.md" report "phase: Phase 1"
check "a valid file of each type: 0"                 0 '0 violations' -- "${CHECK}" "${T}/work/1" "${T}/prompts" "${T}/reports"


# 1b. The two types of a paid environment (#266). Each template, filled in, is
# valid; a wrong or missing value isn't.
environment() { # file window
  mkdir -p "$(dirname "$1")"
  sed -e 's|<owner/name>|acme/app|g; s|<environment>|dev|g; s|<the deploy events file, relative to this file>|../metrics/deploys.csv|' \
    -e "s|^window: null .*|window: $2|" "${ROOT}/templates/environment.md" >"$1"
}
baseline() { # file commit
  mkdir -p "$(dirname "$1")"
  sed -e 's|<owner/name>|acme/app|g; s|<YYYY-MM-DD>|2000-01-01|g; s|<what the numbers stand for>|low-load|; s|<the load it was measured under>|4 ops/s|; s|<what read the numbers>|a query|' \
    -e "s|<the deployed commit>|$2|" "${ROOT}/templates/baseline.md" >"$1"
}
W40=0123456789abcdef0123456789abcdef01234567
OPEN="{id: 2000-01-01T00:00:00Z, owner: s-1, commit: ${W40}, started: 2000-01-01T00:00:00Z, deadline: 2000-01-01T03:00:00Z, settings: 0123456789abcdef, riders: [{item: 1, data: two users}], resources: [tf/a, k8s/-/Namespace/b]}"
environment "${T}/env/idle.md" null
environment "${T}/env/open.md" "${OPEN}"
baseline "${T}/env/base.md" a8cb861
check "environment (idle, open window) and baseline: 0" 0 '3 checked, 0 skipped, 0 violations' -- "${CHECK}" "${T}/env"
environment "${T}/envbad/nodeadline.md" "${OPEN/, deadline: 2000-01-01T03:00:00Z/}"
check "environment: a window with no deadline: 1"     1 'nodeadline.md: window' -- "${CHECK}" "${T}/envbad/nodeadline.md"
environment "${T}/envbad/nosettings.md" "${OPEN/, settings: 0123456789abcdef/}"
check "environment: a window with no settings digest: 1 (#267)" 1 'nosettings.md: window' -- "${CHECK}" "${T}/envbad/nosettings.md"
environment "${T}/envbad/nothing.md" "${OPEN/resources: \[tf\/a, k8s\/-\/Namespace\/b\]/resources: []}"
check "environment: a window that records nothing: 1 (#267)" 1 'nothing.md: window' -- "${CHECK}" "${T}/envbad/nothing.md"
environment "${T}/envbad/absent.md" null; sed -i.b '/^window: null$/d' "${T}/envbad/absent.md"
check "environment: no window key: 1"                 1 "'window' is a required property" -- "${CHECK}" "${T}/envbad/absent.md"
baseline "${T}/envbad/commit.md" main
check "baseline: a branch for a commit: 1"            1 'commit.md: commit' -- "${CHECK}" "${T}/envbad/commit.md"
manifest "${T}/envbad/owed/manifest.md" "live_check: owed"
check "manifest: live_check: owed is valid: 0"        0 -- "${CHECK}" "${T}/envbad/owed/manifest.md"
manifest "${T}/envbad/maybe/manifest.md" "live_check: maybe"
check "manifest: live_check: maybe: 1"                1 'live_check' -- "${CHECK}" "${T}/envbad/maybe/manifest.md"
manifest "${T}/envbad/repairs/manifest.md" "repairs: o/app#7"
check "manifest: repairs: o/app#7 is valid: 0 (#12)"  0 -- "${CHECK}" "${T}/envbad/repairs/manifest.md"
manifest "${T}/envbad/repairsbare/manifest.md" 'repairs: "#7"'
check "manifest: repairs: #7 without its repo: 1 (#12)" 1 'repairs' -- "${CHECK}" "${T}/envbad/repairsbare/manifest.md"

# 2-4. Manifest rules.
manifest "${T}/bad/stray/manifest.md" "artifacts_note: stray"
check "unknown key in a manifest: 1, names the key"  1 'artifacts_note' -- "${CHECK}" "${T}/bad/stray/manifest.md"
manifest "${T}/bad/stage/manifest.md"; sed -i.b 's/^stage: execute$/stage: shipping/' "${T}/bad/stage/manifest.md"
check "stage: shipping: 1"                            1 'shipping' -- "${CHECK}" "${T}/bad/stage/manifest.md"
manifest "${T}/bad/appetite/manifest.md"; sed -i.b 's/^appetite: 1 day$/appetite: 3 days/' "${T}/bad/appetite/manifest.md"
check "appetite: 3 days: 1"                           1 '3 days' -- "${CHECK}" "${T}/bad/appetite/manifest.md"
manifest "${T}/bad/blocked/manifest.md"; sed -i.b 's/^blocked_by: .*/blocked_by: [21]/' "${T}/bad/blocked/manifest.md"
check "blocked_by as a bare number: 1"                1 'blocked_by' -- "${CHECK}" "${T}/bad/blocked/manifest.md"
manifest "${T}/bad/claimed/manifest.md"; sed -i.b '/^claimed_at: null$/d' "${T}/bad/claimed/manifest.md"
check "claimed_at absent: still valid (optional)"     0 -- "${CHECK}" "${T}/bad/claimed/manifest.md"
manifest "${T}/bad/yaml/manifest.md"; sed -i.b 's/^branch: null$/branch: a: b/' "${T}/bad/yaml/manifest.md"
check "frontmatter that is not YAML: 1"               1 'YAML' -- "${CHECK}" "${T}/bad/yaml/manifest.md"

# 5. Type missing, or no frontmatter, under a work root fails; elsewhere it is skipped.
mkdir -p "${T}/work/2"; printf -- '---\nschema_version: 1\n---\n# x\n' >"${T}/work/2/notes.md"
check "no type under a work root: 1"                  1 'notes.md' -- "${CHECK}" "${T}/work/2/notes.md"
printf '# Spec\n\nNo frontmatter.\n' >"${T}/work/2/spec.md"
check "no frontmatter under a work root: 1"           1 'spec.md' -- "${CHECK}" "${T}/work/2/spec.md"
printf '# A note\n' >"${T}/other/note.md"
check "no frontmatter outside a work root: skipped"  0 '1 skipped' -- "${CHECK}" "${T}/other/note.md"
check "--require-type: no frontmatter anywhere: 1"   1 -- "${CHECK}" --require-type "${T}/other/note.md"
check "non-Markdown files are ignored"                0 -- "${CHECK}" "${T}/work/1"
printf '# A loose report\n' >"${T}/reports/loose.md"
check "no frontmatter under FACTORY_REPORTS: 1"      1 'loose.md' -- "${CHECK}" "${T}/reports/loose.md"
printf '# A loose prompt\n' >"${T}/prompts/loose.md"
check "no frontmatter under FACTORY_PROMPTS: 1"      1 'loose.md' -- "${CHECK}" "${T}/prompts/loose.md"
rm -f "${T}/reports/loose.md" "${T}/prompts/loose.md"

# 6. Fails closed.
prose "${T}/bad/banana.md" banana
check "unknown type: 2"                               2 'banana' -- "${CHECK}" "${T}/bad/banana.md"
mkdir -p "${T}/schemas"; cp "${ROOT}"/schemas/*.schema.yaml "${T}/schemas/" 2>/dev/null; rm -f "${T}/schemas/spec.schema.yaml"
check "schema file missing: 2"                        2 'spec' -- env ARTIFACT_SCHEMA_DIR="${T}/schemas" "${CHECK}" "${T}/work/1/spec.md"
check "no path: usage, 2"                             2 -- "${CHECK}"

# 6b. Review findings (factory#139 D1, D8): each listed kind passes; an
# unlisted or missing kind, an unknown severity or status, an extra field and
# a findings value that is not a list fail. A review without findings (from
# before template v0.4) still passes (section 1).
reviewf() { # file findings-yaml
  mkdir -p "$(dirname "$1")"
  printf -- '---\ntype: review\nschema_version: 1\nwork_item: acme/app#1\ncreated: 2000-01-01\n%s---\n\n# Body\n' "$2" >"$1"
}
kinds="fail-open injection claim-without-proof docs-code-mismatch test-gap scope-drift other"
for k in ${kinds}; do
  reviewf "${T}/rf/ok-${k}/review.md" "findings:
  - {id: F1, severity: important, kind: ${k}, status: open}
  - {id: N1, severity: nice-to-have, kind: ${k}, status: fixed}
  - {id: N2, severity: important, kind: ${k}, status: deferred}
  - {id: N3, severity: critical, kind: ${k}, status: fixed}
"
  check "review finding kind ${k}: 0"                  0 '0 violations' -- "${CHECK}" "${T}/rf/ok-${k}/review.md"
done
reviewf "${T}/rf/empty/review.md" "findings: []
"
check "review findings: [] (a PASS): 0"               0 '0 violations' -- "${CHECK}" "${T}/rf/empty/review.md"
reviewf "${T}/rf/kind/review.md" "findings:
  - {id: F1, severity: important, kind: typo, status: open}
"
check "review finding kind not on the list: 1"        1 'typo' -- "${CHECK}" "${T}/rf/kind/review.md"
reviewf "${T}/rf/nokind/review.md" "findings:
  - {id: F1, severity: important, status: open}
"
check "review finding without a kind: 1"              1 'kind' -- "${CHECK}" "${T}/rf/nokind/review.md"
reviewf "${T}/rf/sev/review.md" "findings:
  - {id: F1, severity: major, kind: other, status: open}
"
check "review finding severity major: 1"              1 'major' -- "${CHECK}" "${T}/rf/sev/review.md"
reviewf "${T}/rf/status/review.md" "findings:
  - {id: F1, severity: important, kind: other, status: closed}
"
check "review finding status closed: 1"               1 'closed' -- "${CHECK}" "${T}/rf/status/review.md"
reviewf "${T}/rf/extra/review.md" "findings:
  - {id: F1, severity: important, kind: other, status: open, note: x}
"
check "review finding with an extra field: 1"         1 'note' -- "${CHECK}" "${T}/rf/extra/review.md"
reviewf "${T}/rf/critdef/review.md" "findings:
  - {id: F1, severity: critical, kind: other, status: deferred}
"
check "review finding critical and deferred: 1 (a critical finding is never deferred, #139 review 1 F1)" 1 'deferred|critical' -- "${CHECK}" "${T}/rf/critdef/review.md"
reviewf "${T}/rf/scalar/review.md" "findings: none
"
check "review findings not a list: 1"                 1 'findings' -- "${CHECK}" "${T}/rf/scalar/review.md"
reviewf "${T}/rf/noid/review.md" "findings:
  - {id: '', severity: important, kind: other, status: open}
"
check "review finding with an empty id: 1"            1 'id' -- "${CHECK}" "${T}/rf/noid/review.md"

# 6c. attempt, verdict and safety (#231): filled in or null, never another value.
vd() { check "review $1: $2" "$2" "$3" -- "${CHECK}" "${T}/vd/$4/review.md"; }
reviewf "${T}/vd/ok/review.md" "attempt: 2
verdict: fail
safety: [F1]
findings:
  - {id: F1, severity: important, kind: other, status: open}
"
vd "with attempt, verdict and safety" 0 '0 violations' ok
i=0
for bad in "attempt: 0" "attempt: two" "verdict: PASS" "verdict: maybe" "safety: none" "safety: ['']" "safety: [1]"; do
  i=$((i+1)); reviewf "${T}/vd/b${i}/review.md" "${bad}
findings: []
"
  vd "${bad}" 1 "${bad%%:*}" "b${i}"
done

# The schema's stages are factory.yaml's stages plus done.
want="$(awk '/^stages:/{s=1;next} s&&/^[^ #]/{s=0} s&&/^  [a-z]+:$/{sub(/:$/,"");print $1}' "${ROOT}/factory.yaml"; echo done)"
got="$(awk '/^  stage:/{s=1;next} s&&/enum:/{gsub(/.*\[|\].*/,"");gsub(/, */,"\n");print;exit}' "${ROOT}/schemas/manifest.schema.yaml" 2>/dev/null)"
[[ "$(sort <<<"${want}")" == "$(sort <<<"${got}")" && -n "${got}" ]]; result $(( $? == 0 )) "manifest stage enum = factory.yaml stages + done" "want: ${want}
got: ${got}"

# 7. /factory-new.
NEW="${HERE}/factory-new.sh"
check "factory-new spec acme/app#5: created"          0 'spec.md' -- "${NEW}" spec acme/app#5
check "the new spec validates"                        0 -- "${CHECK}" --require-type "${T}/work/5/spec.md"
has   "the new spec names its work item"              "${T}/work/5/spec.md" '^work_item: acme/app#5$'
check "factory-new spec twice: refused"               1 'exists' -- "${NEW}" spec acme/app#5
check "factory-new manifest needs a title"            2 -- "${NEW}" manifest acme/app#5
check "factory-new manifest acme/app#5"               0 -- "${NEW}" manifest acme/app#5 'title=Colons: and #hashes'
for t in context-packet review verify-report; do
  check "factory-new ${t}: created"                   0 -- "${NEW}" "${t}" acme/app#5
done
has   "factory-new review: template v0.4 starts an empty findings list" "${T}/work/5/review.md" '^findings: \[\]$'
# A compiled prompt is for the manifest's current stage (#102 Q2): the new
# manifest is in context, so the prompt is a context one.
check "factory-new compiled-prompt: created"          0 'prompt-context-1.md' -- "${NEW}" compiled-prompt acme/app#5 stage=context
check "every rendered template in the work dir validates" 0 '6 checked' -- "${CHECK}" --require-type "${T}/work/5"
has   "the manifest keeps its title"                  "${T}/work/5/manifest.md" '^title: "Colons: and #hashes"$'
check "factory-new a key the type lacks: refused"     1 'nonsense' -- "${NEW}" review acme/app#6 nonsense=1
[[ ! -e "${T}/work/6/review.md" ]]; result $(( $? == 0 )) "refused render left no file"
check "factory-new unknown type: 2"                   2 -- "${NEW}" banana acme/app#5
check "factory-new report: 2 (a phase, not an item)"  2 'phase' -- "${NEW}" report acme/app#5
# A check that cannot run (no review schema) is exit 2, not an invalid render,
# and its output names the target, never the temp file (resolved or not). The
# work root is given unresolved, so a leaked macOS /private prefix shows.
U="${T}"; [[ "${T}" == /private/* && -d "${T#/private}" ]] && U="${T#/private}"
printf 'FACTORY_REPOS=( "acme/app|%s/work|/nowhere" )\n' "${U}" >"${T}/unresolved.config"
mkdir -p "${T}/noreview"; cp "${ROOT}"/schemas/*.schema.yaml "${T}/noreview/"; rm -f "${T}/noreview/review.schema.yaml"
out="$(env FACTORY_CONFIG="${T}/unresolved.config" ARTIFACT_SCHEMA_DIR="${T}/noreview" "${NEW}" review acme/app#10 2>&1)"; rc=$?
result $(( rc == 2 )) "factory-new with the check unable to run: 2 (got=${rc})" "${out}"
[[ ! -e "${T}/work/10/review.md" ]]; result $(( $? == 0 )) "the check that could not run left no file"
grep -q '/private/' <<<"${out}"; result $(( $? != 0 )) "its output has no /private/ path" "${out}"
grep -q -F "${U}/work/10/review.md" <<<"${out}"; result $(( $? == 0 )) "its output names the target" "${out}"
sed -e 's/<phase>/12 A/' -e 's/<YYYY-MM-DD>/2000-01-01/' "${ROOT}/templates/report.md" >"${T}/reports/filled.md"
check "the report template, filled, validates"       0 '1 checked' -- "${CHECK}" "${T}/reports/filled.md"

# 8. manifest.sh set refuses a key the schema doesn't define.
manifest "${T}/work/7/manifest.md"; cp "${T}/work/7/manifest.md" "${T}/m7.before"
check "manifest.sh set stray_key: refused"            2 'stray_key' -- "${HERE}/manifest.sh" set "${T}/work/7/manifest.md" stray_key x
cmp -s "${T}/m7.before" "${T}/work/7/manifest.md"; result $(( $? == 0 )) "refused set left the manifest unchanged"
check "manifest.sh set owner: allowed"                0 -- "${HERE}/manifest.sh" set "${T}/work/7/manifest.md" owner sess-A

# 9. manifest.sh advance validates the work dir before it sets left.
manifest "${T}/work/8/manifest.md"; printf '# loose note\n' >"${T}/work/8/notes.md"; cp "${T}/work/8/manifest.md" "${T}/m8.before"
check "advance on an invalid work dir: 1"             1 'notes.md' -- "${HERE}/manifest.sh" advance "${T}/work/8/manifest.md" ev review "x"
cmp -s "${T}/m8.before" "${T}/work/8/manifest.md"; result $(( $? == 0 )) "refused advance left the manifest unchanged"
has   "stage unchanged after the refused advance"     "${T}/work/8/manifest.md" '^stage: execute$'
rm "${T}/work/8/notes.md"
# (#55: evidence whose first word names a file in the work folder must name a
# non-empty one, and this fixture has no spec.md; the quoting case is unchanged.)
check "advance with evidence holding ': ' and ' #'"   0 -- "${HERE}/manifest.sh" advance "${T}/work/8/manifest.md" 'spec gate: D1 answered on issue #21' review "Gate: green."
check "the advanced manifest still validates"         0 -- "${CHECK}" --require-type "${T}/work/8"
manifest "${T}/work/9/manifest.md"; cp "${T}/work/9/manifest.md" "${T}/m9.before"
check "advance to a stage the schema lacks: 2"        2 'shipping' -- "${HERE}/manifest.sh" advance "${T}/work/9/manifest.md" ev shipping "x"
cmp -s "${T}/m9.before" "${T}/work/9/manifest.md"; result $(( $? == 0 )) "refused advance to shipping left the manifest unchanged"

# 10. The notes-repo hook, installed in a fixture notes repo (hooks on).
N="${T}/notes"; g init -q "${N}"; mkdir -p "${N}/work"
printf 'FACTORY_REPOS=( "acme/app|%s/work|/nowhere" )\nFACTORY_NOTES_REPO=%q\n' "${N}" "${N}" >"${T}/notes.config"
export FACTORY_CONFIG="${T}/notes.config"
check "resume warns: notes hook not installed"        0 '^check.notes_hook=WARN' -- "${HERE}/resume.sh" "${T}/work/1/manifest.md"
check "install the notes hook"                        0 -- "${HERE}/notes-hook.sh" install
check "resume: notes hook ok"                         0 '^check.notes_hook=ok$' -- "${HERE}/resume.sh" "${T}/work/1/manifest.md"
manifest "${N}/work/1/manifest.md" "stray_key: 1"; g -C "${N}" add -A
check "commit with a stray key: refused by the hook"  1 'stray_key' -- g -C "${N}" commit -qm stray
manifest "${N}/work/1/manifest.md"; g -C "${N}" add -A
check "commit of a valid manifest: accepted"          0 -- g -C "${N}" commit -qm ok
printf '# Not an artifact\n' >"${N}/journal.md"; g -C "${N}" add -A
check "commit of a non-artifact note: accepted"       0 -- g -C "${N}" commit -qm note
sed -i.b 's/^title: .*/title: "Renamed"/' "${N}/work/1/manifest.md"; rm -f "${N}/work/1/manifest.md.b"; g -C "${N}" add -A
echo "stray_key: 1" >"${T}/frag"; sed -i.b '/^owner: null$/r '"${T}/frag" "${N}/work/1/manifest.md"; rm -f "${N}/work/1/manifest.md.b"
check "staged file with unstaged changes: refused"    1 'unstaged' -- g -C "${N}" commit -qm partial
g -C "${N}" checkout -q -- work/1/manifest.md
rm "${N}/.git/hooks/pre-commit"; printf '#!/bin/sh\nexit 0\n' >"${N}/.git/hooks/pre-commit"; chmod +x "${N}/.git/hooks/pre-commit"
check "install refuses over another pre-commit hook"  1 'pre-commit' -- "${HERE}/notes-hook.sh" install
# factory#134 Q4: a refused config (exit 3) is not read as "FACTORY_NOTES_REPO is
# not set": install refuses naming the refusal, status says so.
{ cat "${T}/notes.config"; echo 'FACTORY_NOTES_REPO=/twice'; } >"${T}/notes-refused.config"
check "#134 notes-hook install, a refused config: 1, names it" 1 'REFUSED.*set twice' -- env FACTORY_CONFIG="${T}/notes-refused.config" "${HERE}/notes-hook.sh" install
check "#134 notes-hook status, a refused config: WARN naming it" 0 '^check.notes_hook=WARN .*refused' -- env FACTORY_CONFIG="${T}/notes-refused.config" "${HERE}/notes-hook.sh" status
check "#134 notes-hook install, no config (exit 2): not configured, 2" 2 'not set' -- env FACTORY_CONFIG="${T}/none" "${HERE}/notes-hook.sh" install
export FACTORY_CONFIG="${T}/config"

# 11. The one-off migration.
M="${T}/mig"; mkdir -p "${M}/work/3" "${M}/work/4" "${M}/prompts" "${M}/reports"
printf 'FACTORY_REPOS=( "acme/app|%s/work|/nowhere" )\nFACTORY_PROMPTS=%q\nFACTORY_REPORTS=%q\n' "${M}" "${M}/prompts" "${M}/reports" >"${T}/mig.config"
cat >"${M}/work/3/manifest.md" <<'MD'
---
id: 3
title: Old item
stage: done
issue: https://github.com/acme/app/issues/3
pr: null
branch: work/3
repo: acme/app
owner: null
backlog_order: 1
appetite: half day
blocked_by: [21]
artifacts:
  - https://github.com/acme/app/issues/3
stages:
  - name: context
    entered: 2000-01-01T00:00:00Z
    left: 2000-01-01T01:00:00Z
    gate_evidence: context.md: E1-E3; see issue #3
updated: 2000-01-01T00:00:00Z
external_updated: 2000-01-01T00:00:00Z
---

# Work item 3

## Log

| When (UTC) | Stage | Change |
|---|---|---|
MD
for f in context spec review review-1 review-2 verify prompt-execute-1 gate-decision-pending; do printf '# %s\n\nBody.\n' "${f}" >"${M}/work/3/${f}.md"; done
echo "a log" >"${M}/work/3/red-1.log"
printf '# Prompt\n' >"${M}/prompts/factory-phase-9-1 — something.md"
printf '# Report\n' >"${M}/reports/2026-11-29 Phase 9 — something.md"
check "migration: before, the validator fails"        1 -- env FACTORY_CONFIG="${T}/mig.config" "${CHECK}" "${M}/work" "${M}/prompts" "${M}/reports"
check "migration runs"                                0 -- env FACTORY_CONFIG="${T}/mig.config" "${HERE}/artifact-migrate.sh"
check "migration: after, every artifact validates"    0 '11 checked, 0 skipped, 0 violations' -- env FACTORY_CONFIG="${T}/mig.config" "${CHECK}" --require-type "${M}/work" "${M}/prompts" "${M}/reports"
has   "migration: blocked_by rewritten to OWNER/REPO#N" "${M}/work/3/manifest.md" '^blocked_by: \[acme/app#21\]$'
has   "migration: claimed_at filled"                  "${M}/work/3/manifest.md" '^claimed_at: null$'
has   "migration: prose type from the file name"      "${M}/work/3/gate-decision-pending.md" '^type: escalation$'
has   "migration: review-N (a review attempt) is a review" "${M}/work/3/review-2.md" '^type: review$'
has   "migration: report phase from the file name"    "${M}/reports/2026-11-29 Phase 9 — something.md" '^phase: '
has   "migration: body kept"                          "${M}/work/3/spec.md" '^# spec$'
has   "migration: a done manifest gets closed_as: completed (#64)" "${M}/work/3/manifest.md" '^closed_as: completed$'
( cd "${M}" && find . -type f -exec cksum {} + | sort ) >"${T}/mig.1"
check "migration: second run"                         0 -- env FACTORY_CONFIG="${T}/mig.config" "${HERE}/artifact-migrate.sh"
( cd "${M}" && find . -type f -exec cksum {} + | sort ) >"${T}/mig.2"
cmp -s "${T}/mig.1" "${T}/mig.2"; result $(( $? == 0 )) "migration is idempotent"
printf '# what\n' >"${M}/work/3/unknown-thing.md"
check "migration: an unmapped file name stops it"    1 'unknown-thing' -- env FACTORY_CONFIG="${T}/mig.config" "${HERE}/artifact-migrate.sh"
rm "${M}/work/3/unknown-thing.md"; printf '# orphan\n' >"${M}/work/4/spec.md"
check "migration: a work dir without a manifest stops it" 1 'work/4/spec.md' -- env FACTORY_CONFIG="${T}/mig.config" "${HERE}/artifact-migrate.sh"

# 12. Going back a stage, the size check, and how a done item ended (#64).
# m12 FILE CUR [STAGES...]: a manifest at CUR whose entries are STAGES (default:
# the pipeline up to CUR), each closed with gate evidence ev-<name> except CUR.
m12() {
  local f="$1" cur="$2" s all; shift 2
  if [[ $# -eq 0 ]]; then
    read -r -a all <<<"context spec execute review verify"
    for s in "${all[@]}"; do set -- "$@" "${s}"; [[ "${s}" != "${cur}" ]] || break; done
  fi
  manifest "${f}"
  { for s in "$@"; do
      printf '  - name: %s\n    entered: 2000-01-01T00:00:00Z\n' "${s}"
      if [[ "${s}" == "${cur}" ]]; then printf '    left: null\n    gate_evidence: null\n'; else printf '    left: 2000-01-01T00:00:00Z\n    gate_evidence: ev-%s\n' "${s}"; fi
    done; } >"${T}/m12.stages"
  awk -v cur="${cur}" -v sf="${T}/m12.stages" '
    $0=="stage: execute" { print "stage: " cur; next }
    $0=="stages:" { print; while ((getline l < sf) > 0) print l; skip=1; next }
    skip && /^  / { next }
    { skip=0; print }' "${f}" >"${f}.n" && mv "${f}.n" "${f}"
}
entry() { # file name [nth, default last] -> the entry's lines
  awk -v n="$2" -v k="${3:-0}" '$0=="  - name: "n {c++; e=""; on=1; next} on && /^    / {e=e $0 "\n"; next} on {on=0; b[c]=e} END {if(on) b[c]=e; print b[k?k:c]}' "$1"
}
same() { cmp -s "$1" "$2"; result $(( $? == 0 )) "$3"; }
MS="${HERE}/manifest.sh"
w=12

# reopen execute -> spec.
m12 "${T}/work/${w}/manifest.md" execute
check "reopen execute -> spec: 0"                    0 -- "${MS}" reopen "${T}/work/${w}/manifest.md" spec "split asked"
has   "after reopen: stage spec"                     "${T}/work/${w}/manifest.md" '^stage: spec$'
e="$(entry "${T}/work/${w}/manifest.md" execute)"
grep -qE '^    left: [0-9]{4}-' <<<"${e}" && grep -qx '    gate_evidence: null' <<<"${e}" && grep -qx '    reopened: split asked' <<<"${e}"
result $(( $? == 0 )) "the execute entry: left set, no gate evidence, reopened: the reason" "${e}"
e="$(entry "${T}/work/${w}/manifest.md" spec)"
grep -qx '    left: null' <<<"${e}" && grep -qx '    gate_evidence: null' <<<"${e}"
result $(( $? == 0 )) "a new, open spec entry" "${e}"
grep -qx '    gate_evidence: ev-spec' <<<"$(entry "${T}/work/${w}/manifest.md" spec 1)"; result $(( $? == 0 )) "the first spec entry keeps its gate evidence"
check "one log row execute ⟲ spec"                   0 'execute ⟲ spec' -- "${MS}" last-log "${T}/work/${w}/manifest.md"
check "the reopened manifest validates"              0 -- "${CHECK}" --require-type "${T}/work/${w}/manifest.md"
# advance after the reopen closes the new spec entry, not the old one.
check "advance after reopen: 0"                      0 -- "${MS}" advance "${T}/work/${w}/manifest.md" ev-spec-2 execute "again"
grep -qx '    gate_evidence: ev-spec-2' <<<"$(entry "${T}/work/${w}/manifest.md" spec)" && grep -qx '    gate_evidence: ev-spec' <<<"$(entry "${T}/work/${w}/manifest.md" spec 1)"
result $(( $? == 0 )) "advance after reopen closed the new spec entry, not the old one" "$(cat "${T}/work/${w}/manifest.md")"
check "the manifest after reopen and advance validates" 0 -- "${CHECK}" --require-type "${T}/work/${w}/manifest.md"

# reopen refusals: exit 2, nothing written.
refused() { # name file cmd...
  local name="$1" f="$2"; shift 2; cp "${f}" "${T}/m12.before"
  check "${name}: 2"                                 2 -- "$@"
  same "${T}/m12.before" "${f}" "${name}: manifest unchanged"
}
w=13; m12 "${T}/work/${w}/manifest.md" execute; f="${T}/work/${w}/manifest.md"
refused "reopen to the same stage"   "${f}" "${MS}" reopen "${f}" execute "x"
refused "reopen to a later stage"    "${f}" "${MS}" reopen "${f}" review "x"
refused "reopen with an empty reason" "${f}" "${MS}" reopen "${f}" spec ""
refused "reopen to a stage the schema lacks" "${f}" "${MS}" reopen "${f}" shipping "x"
w=14; m12 "${T}/work/${w}/manifest.md" verify; f="${T}/work/${w}/manifest.md"
"${MS}" advance "${f}" ev-verify "done" "Done." >/dev/null 2>&1
refused "reopen a done item"         "${f}" "${MS}" reopen "${f}" execute "x"

# advance moves forward only.
w=15; m12 "${T}/work/${w}/manifest.md" execute; f="${T}/work/${w}/manifest.md"; cp "${f}" "${T}/m12.before"
check "advance to an earlier stage: 2, names reopen" 2 'reopen' -- "${MS}" advance "${f}" ev spec "x"
same "${T}/m12.before" "${f}" "advance to an earlier stage: manifest unchanged"
refused "advance to the same stage"  "${f}" "${MS}" advance "${f}" ev execute "x"

# The size check: spec -> execute needs an appetite.
w=16; m12 "${T}/work/${w}/manifest.md" spec; f="${T}/work/${w}/manifest.md"; sed -i.b '/^appetite: /d' "${f}"; rm -f "${f}.b"; cp "${f}" "${T}/m12.before"
check "advance spec -> execute, no appetite: 2, says split" 2 'split' -- "${MS}" advance "${f}" ev execute "x"
same "${T}/m12.before" "${f}" "no appetite: manifest unchanged"
w=17; m12 "${T}/work/${w}/manifest.md" spec; f="${T}/work/${w}/manifest.md"
check "advance spec -> execute, appetite 1 day: 0"  0 -- "${MS}" advance "${f}" ev execute "x"

# advance ... done writes closed_as: completed.
w=18; m12 "${T}/work/${w}/manifest.md" verify; f="${T}/work/${w}/manifest.md"
check "advance verify -> done: 0"                    0 -- "${MS}" advance "${f}" ev-verify "done" "Done."
has   "advance ... done: closed_as: completed"       "${f}" '^closed_as: completed$'
check "the done manifest validates"                  0 -- "${CHECK}" --require-type "${f}"

# close-unfinished.
for as in merged duplicate; do
  w=$((w+1)); m12 "${T}/work/${w}/manifest.md" context; f="${T}/work/${w}/manifest.md"
  check "close-unfinished ${as} acme/app#55: 0"      0 -- "${MS}" close-unfinished "${f}" "${as}" acme/app#55 "Closed into #55."
  has   "close-unfinished ${as}: stage done"         "${f}" '^stage: done$'
  has   "close-unfinished ${as}: closed_as"          "${f}" "^closed_as: ${as}\$"
  has   "close-unfinished ${as}: superseded_by"      "${f}" '^superseded_by: acme/app#55$'
  grep -qx '    gate_evidence: acme/app#55' <<<"$(entry "${f}" context)"; result $(( $? == 0 )) "close-unfinished ${as}: the open entry's gate evidence is the item" "$(cat "${f}")"
  check "close-unfinished ${as}: validates"          0 -- "${CHECK}" --require-type "${f}"
done
w=$((w+1)); m12 "${T}/work/${w}/manifest.md" spec; f="${T}/work/${w}/manifest.md"
check "close-unfinished wont-do with a link: 0"     0 -- "${MS}" close-unfinished "${f}" wont-do https://github.com/acme/app/issues/1#issuecomment-1 "Alexis: won't do."
has   "wont-do: closed_as"                           "${f}" '^closed_as: wont-do$'
grep -qx '    gate_evidence: https://github.com/acme/app/issues/1#issuecomment-1' <<<"$(entry "${f}" spec)"; result $(( $? == 0 )) "wont-do: the link is the gate evidence" "$(cat "${f}")"
check "close-unfinished wont-do: validates"          0 -- "${CHECK}" --require-type "${f}"
w=$((w+1)); m12 "${T}/work/${w}/manifest.md" spec; f="${T}/work/${w}/manifest.md"
refused "close-unfinished wont-do without a link" "${f}" "${MS}" close-unfinished "${f}" wont-do "no link" "x"
refused "close-unfinished duplicate without an item" "${f}" "${MS}" close-unfinished "${f}" duplicate "no item" "x"
refused "close-unfinished completed (not an unfinished way)" "${f}" "${MS}" close-unfinished "${f}" completed acme/app#55 "x"
refused "close-unfinished banana"    "${f}" "${MS}" close-unfinished "${f}" banana acme/app#55 "x"
# By design (#64 D1/D5, #71 item 3), close-unfinished from execute in a repo
# whose advance needs a gate-check.sh log (the factory: direct-push before,
# gate targets since #123) needs none: its evidence is the superseding item.
# The same fixture's advance out of execute is refused without one, so the
# exemption is close-unfinished's alone, not a missing check.
w=$((w+1)); m12 "${T}/work/${w}/manifest.md" execute; f="${T}/work/${w}/manifest.md"
sed -i.b 's|^repo: .*|repo: ae-lexs/ai-software-factory|' "${f}" && rm -f "${f}.b"
cp "${f}" "${T}/m12.before"
check "factory (gate targets): advance out of execute without a gate-check log: 2, says so" 2 'needs a gate-check.sh log' -- "${MS}" advance "${f}" ev-execute review "x"
same "${T}/m12.before" "${f}" "factory (gate targets): the refused advance left the manifest unchanged"
check "factory (gate targets): close-unfinished merged from execute, no gate-check log: 0" 0 -- "${MS}" close-unfinished "${f}" merged ae-lexs/ai-software-factory#55 "Merged into #55."
has   "factory (gate targets) close-unfinished: closed_as merged" "${f}" '^closed_as: merged$'
grep -qx '    gate_evidence: ae-lexs/ai-software-factory#55' <<<"$(entry "${f}" execute)"; result $(( $? == 0 )) "factory (gate targets) close-unfinished: the execute entry's evidence is the item, not a gate log" "$(cat "${f}")"
ls "$(dirname "${f}")"/gate-*.log >/dev/null 2>&1; result $(( $? != 0 )) "factory (gate targets) close-unfinished: no gate-*.log in the work directory"

# Schema fixtures, each refused by the validator.
bad12() { # name base perl-expression: an edited copy of a base manifest
  local d="${T}/bad12/$1"; mkdir -p "${d}"; cp "$2" "${d}/manifest.md"
  perl -0pi -e "$3" "${d}/manifest.md"
  check "schema: $1: 1"                              1 -- "${CHECK}" "${d}/manifest.md"
}
D="${T}/work/18/manifest.md"; m12 "${T}/m12-open.md" execute; O="${T}/m12-open.md"
bad12 done-no-closed-as         "${D}" 's/^closed_as: .*\n//m'
bad12 duplicate-no-superseded   "${D}" 's/^closed_as: completed$/closed_as: duplicate/m'
bad12 completed-superseded      "${D}" 's/^closed_as: completed$/closed_as: completed\nsuperseded_by: acme\/app#55/m'
bad12 closed-as-before-done     "${O}" 's/^stage: execute$/stage: execute\nclosed_as: completed/m'
bad12 entry-left-neither        "${D}" 's/^    gate_evidence: ev-spec$/    gate_evidence: null/m'
bad12 entry-left-both           "${D}" 's/^    gate_evidence: ev-spec$/    gate_evidence: ev-spec\n    reopened: why/m'
bad12 open-entry-reopened       "${O}" 's/^    gate_evidence: null$/    gate_evidence: null\n    reopened: why/m'
bad12 open-entry-evidence       "${O}" 's/^    gate_evidence: null$/    gate_evidence: ev/m'

# factory#134 (#114 D8, ADR-001 D2): artifact-check tolerates exactly exit 2 from
# factory-config.sh (no config: no roots, as in CI). A refused config (exit 3)
# stops the run: read as "no roots" it would skip untyped files.
printf '# Not an artifact\n' >"${T}/work/untyped.md"
printf 'PUBLIC_ARTIFACT_DENY_FILE=/d\nPUBLIC_ARTIFACT_DENY_FILE=/e\n' >"${T}/refused.config"
check "#134 a refused config stops the run: 2, names it" 2 'REFUSED.*set twice' -- env FACTORY_CONFIG="${T}/refused.config" "${CHECK}" "${T}/work/untyped.md"
check "#134 no config at all (exit 2) is tolerated: no roots" 0 -- env FACTORY_CONFIG="${T}/none" "${CHECK}" "${T}/work/untyped.md"
check "#134 with the config, the same untyped file under a root: 1" 1 'type' -- "${CHECK}" "${T}/work/untyped.md"
rm -f "${T}/work/untyped.md"

echo "artifact-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
