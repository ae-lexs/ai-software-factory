#!/usr/bin/env bash
# The documents agree with execute's late checks (#207 review 1 F1, F2).
# Execute's CI wait lets stages.execute.late_checks (test-macos) finish later,
# so no definition-of-done document, comment or help text may still say that
# execute ends only on a green head, and docs/ADOPTING.md starts at its H1 with
# its merge-checks row naming --late. A phrase coming back fails here.
# Usage: scripts/tests/late-checks-docs.test.sh
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd -P)"
pass=0; fail=0
result() { # ok name
  if [[ "$1" -eq 1 ]]; then pass=$((pass+1)); printf 'PASS %s\n' "$2"; else fail=$((fail+1)); printf 'FAIL %s\n' "$2"; fi
}
lacks() { # name file fixed-string: the file is readable and has no such line
  if [[ -r "${ROOT}/$2" ]] && ! grep -qF -- "$3" "${ROOT}/$2"; then result 1 "$1"; else result 0 "$1"; fi
}
has() { # name file fixed-string
  if [[ -r "${ROOT}/$2" ]] && grep -qF -- "$3" "${ROOT}/$2"; then result 1 "$1"; else result 0 "$1"; fi
}

# F1: the H1 is line 1, and the merge-checks row names --late.
first="$(head -n 1 "${ROOT}/docs/ADOPTING.md" 2>/dev/null)"
result "$([[ "${first}" == "# Adopting the factory in a new project" ]] && echo 1 || echo 0)" "ADOPTING.md line 1 is its H1"
row="$(grep -F "| \`scripts/merge-checks.sh\` |" "${ROOT}/docs/ADOPTING.md" 2>/dev/null)"
result "$([[ "${row}" == *'--late NAME'* ]] && echo 1 || echo 0)" "ADOPTING.md's merge-checks row names --late"

# F2: no "execute ends only on a green head" left.
lacks "execute.md Gate: no green-head-only review"   stages/execute.md "review starts only on a green head"
lacks "execute.md Next stage: no green-head-only"    stages/execute.md "review, only on a green head"
lacks "review.md Inputs: no green-head-only"         stages/review.md  "**on a green head**"
lacks "stages/README.md: no green-head-only"         stages/README.md  "review starts only on a green head"
lacks "ADOPTING.md: no green-head-only"              docs/ADOPTING.md  "review starts only on a green head"
lacks "factory.yaml order rules: no green-head-only" factory.yaml      "review starts only on a green"
lacks "factory.yaml execute next: no green-head-only" factory.yaml     "only on a green head"
lacks "factory-run skill: no green-on-the-head gate" skills/factory-run/SKILL.md "| the checks are green on the head |"
lacks "merge-checks.sh header: not green-only"       scripts/merge-checks.sh "every check on the commit has finished green."
lacks "merge-checks.sh exit 0: not green-only"       scripts/merge-checks.sh "Exit 0: every check finished green."
# And each says where the late checks go.
has "execute.md Next stage names the late checks"    stages/execute.md "review, on a head green except the late checks"
has "review.md Inputs names the late checks"         stages/review.md  "except the late checks"
has "stages/README.md names the late checks"         stages/README.md  "except the late checks"
has "ADOPTING.md names the late checks"              docs/ADOPTING.md  "except the late checks"
has "factory.yaml names the late checks"             factory.yaml      "except the late checks"
has "factory-run skill names the late checks"        skills/factory-run/SKILL.md "except the late checks"
has "merge-checks.sh header names --late"            scripts/merge-checks.sh "a check named with --late"
has "factory run help names the late checks"         internal/run/cmd.go "--late"

printf '%d passed, %d failed\n' "${pass}" "${fail}"
[[ ${fail} -eq 0 ]]
