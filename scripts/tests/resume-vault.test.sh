#!/usr/bin/env bash
# Tests for resume.sh's backup warning: the repo that holds the work items (the
# operator's notes) must not sit ahead of its remote, or a disk failure loses
# what was not pushed. Fixture git repos only; no network.
# Usage: scripts/tests/resume-vault.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=/dev/null  # scripts/lib/tmp.sh, a dynamic path (as in factory-config.sh)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2   # tmp_dir / tmp_file (#68)
tmp_dir T; trap 'rm -rf "${T}"' EXIT
export RESUME_SKIP_CHECKS=1 GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
g() { git -c user.name=t -c user.email=t@example.invalid -c init.defaultBranch=main "$@"; }

manifest() { # dir
  mkdir -p "$1"; cat >"$1/manifest.md" <<'MD'
---
id: 1
stage: context
repo: acme/app
owner: null
claimed_at: null
stages:
  - name: context
    entered: 2000-01-01T00:00:00Z
    left: null
updated: 2000-01-01T00:00:00Z
---

## Log

| When (UTC) | Stage | Change |
|---|---|---|
| 2000-01-01T00:00:00Z | context | Entered. |
MD
}

# synced: a clone whose main matches its remote
g init -q --bare "${T}/remote.git"
g clone -q "${T}/remote.git" "${T}/synced" 2>/dev/null
manifest "${T}/synced/work/1"; g -C "${T}/synced" add -A; g -C "${T}/synced" commit -qm one; g -C "${T}/synced" push -q origin main 2>/dev/null
# ahead: the same, plus two commits not pushed
g clone -q "${T}/remote.git" "${T}/ahead" 2>/dev/null
for n in 1 2; do echo "${n}" >>"${T}/ahead/work/1/manifest.md"; g -C "${T}/ahead" commit -qam "local ${n}"; done
# no remote: a repo with no upstream at all (the vault before phase 12)
g init -q "${T}/noremote"; manifest "${T}/noremote/work/1"; g -C "${T}/noremote" add -A; g -C "${T}/noremote" commit -qm one
# not a repo
manifest "${T}/plain/work/1"

pass=0; fail=0
check() { # name manifest want-line
  local out got
  out="$("${HERE}/resume.sh" "$2" 2>&1)"; got="$(grep -m1 '^check.vault=' <<<"${out}" || true)"
  if [[ "${got}" == "$3" ]]; then printf 'PASS %s\n' "$1"; pass=$((pass+1)); else printf 'FAIL %s (got "%s", want "%s")\n' "$1" "${got}" "$3"; fail=$((fail+1)); fi
}
check "in sync with its remote: ok" "${T}/synced/work/1/manifest.md" "check.vault=ok"
check "two commits not pushed: warns with the count" "${T}/ahead/work/1/manifest.md" "check.vault=WARN ahead of origin/main by 2 commits; push the notes"
check "no upstream: warns there is no backup" "${T}/noremote/work/1/manifest.md" "check.vault=WARN no remote; the notes have no backup"
check "not in a git repo: says so" "${T}/plain/work/1/manifest.md" "check.vault=WARN not a git repo; the notes have no backup"

# A warning never changes the exit code: resume stays usable offline.
"${HERE}/resume.sh" "${T}/ahead/work/1/manifest.md" >/dev/null 2>&1; rc=$?
if [[ ${rc} -eq 0 ]]; then echo "PASS a warning keeps exit 0"; pass=$((pass+1)); else echo "FAIL a warning keeps exit 0 (got ${rc})"; fail=$((fail+1)); fi

echo "resume-vault: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
