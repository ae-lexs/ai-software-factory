#!/usr/bin/env bash
# needs: docker
# Tests for the artifact schemas (standards/artifacts.md): the validator
# (artifact-check.sh), /factory-new (factory-new.sh), the writer and gate guards
# in manifest.sh, the notes-repo hook (hooks/notes-pre-commit, notes-hook.sh),
# the resume warning and the one-off migration (artifact-migrate.sh).
# Fixture files and throwaway git repos only, hooks on; the validator runs in
# its pinned uv container. Usage: scripts/tests/artifact-check.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
ROOT="$(cd "${HERE}/.." && pwd -P)"
# shellcheck source=/dev/null  # scripts/lib/tmp.sh, a dynamic path (as in factory-config.sh)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2   # tmp_dir / tmp_file (#68)
tmp_dir T; trap 'rm -rf "${T}"' EXIT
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
repo: acme/app
owner: null
claimed_at: null
backlog_order: 3
appetite: 1 day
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
for t in context-packet review verify-report compiled-prompt; do
  check "factory-new ${t}: created"                   0 -- "${NEW}" "${t}" acme/app#5
done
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
check "advance with evidence holding ': ' and ' #'"   0 -- "${HERE}/manifest.sh" advance "${T}/work/8/manifest.md" 'spec.md: D1 answered on issue #21' review "Gate: green."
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
( cd "${M}" && find . -type f -exec cksum {} + | sort ) >"${T}/mig.1"
check "migration: second run"                         0 -- env FACTORY_CONFIG="${T}/mig.config" "${HERE}/artifact-migrate.sh"
( cd "${M}" && find . -type f -exec cksum {} + | sort ) >"${T}/mig.2"
cmp -s "${T}/mig.1" "${T}/mig.2"; result $(( $? == 0 )) "migration is idempotent"
printf '# what\n' >"${M}/work/3/unknown-thing.md"
check "migration: an unmapped file name stops it"    1 'unknown-thing' -- env FACTORY_CONFIG="${T}/mig.config" "${HERE}/artifact-migrate.sh"
rm "${M}/work/3/unknown-thing.md"; printf '# orphan\n' >"${M}/work/4/spec.md"
check "migration: a work dir without a manifest stops it" 1 'work/4/spec.md' -- env FACTORY_CONFIG="${T}/mig.config" "${HERE}/artifact-migrate.sh"

echo "artifact-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
