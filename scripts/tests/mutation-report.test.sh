#!/usr/bin/env bash
# needs: docker
# Tests for scripts/mutation-report.sh (#83) end to end: the wrapper, the
# binary, the pinned gremlins (downloaded once, then from the cache) and its
# container, on a small Go module. The rest is in internal/mutationreport.
# Usage: scripts/tests/mutation-report.test.sh
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
R="${T}/repo"
g() { git -C "${R}" -c user.name=fixture -c user.email=fixture@example.invalid -c commit.gpgsign=false "$@"; }
commit() { g add -A && g commit -q -m "$1" && g rev-parse HEAD; }

mkdir -p "${R}/calc" "${R}/other"
git init -q -b main "${R}"
printf 'module example.invalid/fixture\n\ngo 1.26\n' >"${R}/go.mod"
printf 'package calc\n\n// Old is on main already, untested: never mutated here.\nfunc Old(a, b int) int { return a - b }\n' >"${R}/calc/calc.go"
# A config of the repo's own can't leave the changed files out.
printf 'unleash:\n  exclude-files:\n    - ".*"\n' >"${R}/.gremlins.yaml"
commit base >/dev/null

# Strong is tested in its package, Far only from another one, Weak by a test
# that checks nothing, None by no test.
cat >>"${R}/calc/calc.go" <<'GO'

func Strong(a, b int) int { return a + b }

func Weak(a, b int) int { return a * b }

func Far(a, b int) int { return a / b }

func None(a, b int) int { return a % b }
GO
cat >"${R}/calc/calc_test.go" <<'GO'
package calc

import "testing"

func TestStrong(t *testing.T) {
	if Strong(2, 3) != 5 {
		t.Fatal("Strong")
	}
}

func TestWeak(t *testing.T) { Weak(2, 3) }
GO
printf 'package other\n' >"${R}/other/other.go"
cat >"${R}/other/other_test.go" <<'GO'
package other

import (
	"testing"

	"example.invalid/fixture/calc"
)

func TestFar(t *testing.T) {
	if calc.Far(6, 3) != 2 {
		t.Fatal("Far")
	}
}
GO
code="$(commit code)"
echo notes >"${R}/notes.md"; docs="$(commit docs)"
printf 'package calc\n\nimport "testing"\n\nfunc TestBroken(t *testing.T) { t.Fatal("red on its own") }\n' >"${R}/calc/broken_test.go"
printf '\nfunc Last(a int) int { return a + 1 }\n' >>"${R}/calc/calc.go"
red="$(commit red)"

pass=0; fail=0
ok() { if [[ "$2" == 1 ]]; then pass=$((pass+1)); else fail=$((fail+1)); echo "FAIL $1"; sed 's/^/    /' "${T}/$3.out"; tail -5 "${T}/$3.err" | sed 's/^/    err: /'; fi; }
run() { local n="$1"; shift; "${HERE}/mutation-report.sh" --repo "${R}" "$@" >"${T}/${n}.out" 2>"${T}/${n}.err"; echo $? >"${T}/${n}.rc"; }
has() { grep -qF -- "$2" "${T}/$1.out" && echo 1 || echo 0; }
rc() { [[ "$(cat "${T}/$1.rc")" == "$2" ]] && echo 1 || echo 0; }

run code "${code}" & run red "${red}" & run docs "${docs}" & run short --limit 1 "${code}" & wait

ok "a finished run: exit 0" "$(rc code 0)" code
ok "a finished run says so" "$(has code '**Finished**')" code
ok "4 mutants: 2 caught (one from another package), 1 survived, 1 on a line no test runs" "$(has code '| 4 | 2 | 1 | 1 | 0 | 0 |')" code
ok "the survivor is named with its line" "$(has code 'calc/calc.go:8')" code
ok "the survivor's change is shown" "$(has code '-func Weak(a, b int) int { return a * b }')" code
ok "the line no test runs is named" "$(has code 'calc/calc.go:12')" code
ok "a red suite: exit 3" "$(rc red 3)" red
ok "a red suite: not run, with the test's name" "$([[ "$(has red '**Not run**')$(has red 'TestBroken')" == 11 ]] && echo 1 || echo 0)" red
ok "no Go change: exit 0" "$(rc docs 0)" docs
ok "no Go change: nothing to mutate" "$(has docs '**Nothing to mutate:**')" docs
ok "past the limit: exit 3" "$(rc short 3)" short
ok "past the limit: not finished" "$([[ "$(has short '**Finished**')" == 0 && "$(has short '**Not run**')" == 1 ]] && echo 1 || echo 0)" short
ok "the repo is left as it was" "$([[ -z "$(g status --porcelain)" ]] && echo 1 || echo 0)" code
ok "no container is left" "$([[ -z "$(docker ps -aq --filter name=factory-mutation-)" ]] && echo 1 || echo 0)" code
echo "mutation-report: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
