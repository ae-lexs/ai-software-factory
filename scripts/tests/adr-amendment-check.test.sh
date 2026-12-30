#!/usr/bin/env bash
# needs: docker
# Tests for scripts/adr-amendment-check.sh: each case commits an edit to a
# fixture ADR in a throwaway git repo and asserts pass or fail, and which rule.
# Usage: scripts/tests/adr-amendment-check.test.sh     (run by: make test)
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT

base_adr() {
  cat <<'EOF'
# ADR-001: Example

- **Status**: Accepted
- **Date**: 2026-01-01
- **Amended**: 2026-02-01 (v1.1 — retries)

## Decision Outcome

A retry replays the recorded outcome under the caller's read authorization.

Keys expire after 24 hours.

## Changelog

| Version | Date | Changes |
|---|---|---|
| v1.1 | 2026-02-01 | Retries. |
| v1.0 | 2026-01-01 | Accepted. |
EOF
}

GOOD_ROW='| v1.2 | 2026-11-29 | Replay authorization. **Reason:** the old text let a demoted caller receive an outcome. **Evidence:** PR #41, 55771b0. **Security change:** yes. |'
OLD_LINE='A retry replays the recorded outcome under the caller'"'"'s read authorization.'
GOOD_BODY="~~${OLD_LINE}~~ **(v1.2, amended.)** A retry re-checks the caller's current role."

pass=0; fail=0
run_case() { # name expect(pass|fail) rule-substring editor-function
  local name="$1" expect="$2" rule="$3" edit="$4" repo="${T}/${1}"
  mkdir -p "${repo}/docs/adr" && cd "${repo}" || return
  git init -q -b main && git config user.email t@t && git config user.name t
  base_adr >docs/adr/ADR-001.md && git add -A && git commit -q -m base
  git checkout -q -b change
  "${edit}" docs/adr/ADR-001.md
  git add -A && git commit -q -m change --allow-empty
  out="$("${HERE}/adr-amendment-check.sh" main HEAD 2>&1)"; rc=$?
  got=$([[ $rc -eq 0 ]] && echo pass || echo fail)
  ok=1; [[ "${got}" == "${expect}" ]] || ok=0
  [[ -z "${rule}" ]] || grep -q -- "${rule}" <<<"${out}" || ok=0
  if [[ ${ok} -eq 1 ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-44s expect=%-4s got=%-4s %s\n' "${s}" "${name}" "${expect}" "${got}" "${rule:+(${rule})}"
  [[ ${ok} -eq 1 ]] || sed 's/^/       /' <<<"${out}"
}

sub() { python3 - "$@" <<'PY'
import sys; p, a, b = sys.argv[1:4]; s = open(p).read(); assert a in s, a; open(p, "w").write(s.replace(a, b, 1))
PY
}
amended() { sub "$1" "${OLD_LINE}" "${GOOD_BODY}"; sub "$1" "(v1.1 — retries)" "(v1.1 — retries; v1.2 — replay authorization)"; sub "$1" "| v1.1 |" "${GOOD_ROW}
| v1.1 |"; }

e_silent()        { sub "$1" "read authorization" "current role"; }
e_add_only()      { sub "$1" "Keys expire after 24 hours." "Keys expire after 24 hours.

Keys are lowercased."; }
e_no_bump()       { amended "$1"; sub "$1" "| v1.2 | 2026-11-29 |" "| v1.1 | 2026-11-29 |"; sub "$1" "(v1.2, amended.)" "(v1.1, amended.)"; }
e_no_security()   { amended "$1"; sub "$1" " **Security change:** yes." ""; }
e_no_evidence()   { amended "$1"; sub "$1" "**Evidence:** PR #41, 55771b0." "**Evidence:** see the PR."; }
e_no_reason()     { amended "$1"; sub "$1" "**Reason:** the old text let a demoted caller receive an outcome." ""; }
e_bad_date()      { amended "$1"; sub "$1" "| 2026-11-29 |" "| yesterday |"; }
e_no_header()     { amended "$1"; sub "$1" "; v1.2 — replay authorization" ""; }
e_no_marker()     { amended "$1"; sub "$1" " **(v1.2, amended.)**" " **(amended.)**"; }
e_deleted_orig()  { amended "$1"; sub "$1" "~~${OLD_LINE}~~ " ""; }
e_status_change() { sub "$1" "- **Status**: Accepted" "- **Status**: Superseded"; }
e_proper()        { amended "$1"; }
e_changelog_only(){ sub "$1" "| v1.0 | 2026-01-01 | Accepted. |" "| v1.0 | 2026-01-01 | Accepted (typo fixed). |"; }
e_new_adr()       { printf '# ADR-002: New\n\nText.\n' >"$(dirname "$1")/ADR-002.md"; }
e_delete_adr()    { rm "$1"; }
# #295: git quotes a name with a non-ASCII character, a quote or a tab.
odd_adr() { local o; o="$(dirname "$1")/$2"; mv "$1" "${o}" && git add -A && git commit -q -m "odd name" && git branch -f main && e_silent "${o}"; }
e_accent()        { odd_adr "$1" "ADR-é.md"; }
e_quote()         { odd_adr "$1" 'ADR-"1".md'; }
e_tab()           { odd_adr "$1" "$(printf 'ADR-\t1.md')"; }
e_no_adr_change() { echo "x" >"$(dirname "$1")/../README.md"; }

echo "== failing cases (each must fail, on the named rule)"
run_case silent-edit             fail R1 e_silent
run_case addition-without-entry  fail R1 e_add_only
run_case no-version-bump         fail R3 e_no_bump
run_case no-security-flag        fail "Security change" e_no_security
run_case evidence-without-ref    fail "Evidence" e_no_evidence
run_case no-reason               fail "Reason" e_no_reason
run_case bad-date                fail "YYYY-MM-DD" e_bad_date
run_case version-not-in-header   fail R4 e_no_header
run_case no-inline-marker        fail R5 e_no_marker
run_case original-text-deleted   fail R6 e_deleted_orig
run_case status-change-silent    fail R1 e_status_change
run_case adr-deleted             fail "ADR deleted" e_delete_adr
run_case name-with-an-accent     fail R1 e_accent
run_case name-with-a-quote       fail R1 e_quote
run_case name-with-a-tab         fail R1 e_tab
# #295 review 1 F4: git can't list the changes. Not "no ADR changed".
REAL_GIT="$(command -v git)"; mkdir -p "${T}/badgit"
# shellcheck disable=SC2016  # the stub expands these
printf '#!/usr/bin/env bash\nif [[ "$1" == diff ]]; then echo "fatal: stub" >&2; exit 128; fi\nexec "%s" "$@"\n' "${REAL_GIT}" >"${T}/badgit/git"; chmod +x "${T}/badgit/git"
KEEP="${PATH}"; PATH="${T}/badgit:${PATH}"
run_case the-list-cannot-be-read fail "can't be listed" e_silent
PATH="${KEEP}"
echo "== passing cases"
run_case proper-amendment        pass "" e_proper
run_case changelog-only-edit     pass "" e_changelog_only
run_case new-adr                 pass "" e_new_adr
run_case no-adr-changed          pass "" e_no_adr_change

echo "adr-amendment-check tests: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
