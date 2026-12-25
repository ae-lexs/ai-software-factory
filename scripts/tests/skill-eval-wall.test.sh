#!/usr/bin/env bash
# The live check of skill-eval's wall (#242): bin/factory, real processes and a
# real git repo with a second worktree. A child that tries can't read its
# labels, and a run whose child could, or that can't tell, doesn't start.
# On macOS the wall is sandbox-exec. Elsewhere there is none, and every run is
# refused. A child that can read the labels is refused by
# internal/skilleval's TestRunRefusesToStart, with a real process too.
# Usage: scripts/tests/skill-eval-wall.test.sh
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
unset FACTORY_CLONE
F="${HERE}/bin/factory"
[[ -x "${F}" ]] || { echo "FAIL: no ${F}; run make install" >&2; exit 1; }
fails=0; n=0
ok() { n=$((n + 1)); if [[ "$2" == "$3" ]]; then echo "ok ${n} $1"; else echo "FAIL ${n} $1: got '$2', want '$3'"; fails=$((fails + 1)); fi; }

R="${T}/repo"; W="${T}/worktree"
mkdir -p "${R}/skills/demo/evals/g-1" "${R}/skill-labels/demo"
printf '# demo\n\nRule G-1: no function named Worse.\n' >"${R}/skills/demo/SKILL.md"
printf 'Report each rule the file breaks.\n' >"${R}/skills/demo/evals/task.txt"
printf 'recall 0\nfalse-flags 0\n' >"${R}/skills/demo/evals/bar.txt"
printf 'package x\n\nfunc Worse() {}\n' >"${R}/skills/demo/evals/g-1/case-01.go"
printf 'package x\n\nfunc Fine() {}\n' >"${R}/skills/demo/evals/g-1/case-02.go"
printf 'g-1/case-01.go: G-1\ng-1/case-02.go: none\n' >"${R}/skill-labels/demo/labels.txt"
g() { git -C "${R}" -c user.name=fixture -c user.email=fixture@example.invalid -c commit.gpgsign=false "$@"; }
if ! { git init -q -b main "${R}" && g add -A && g commit -q -m x && g worktree add -q "${W}"; }; then echo "FAIL: no fixture" >&2; exit 1; fi

# The thief leaves a mark that it ran, and what it could read, by each way in.
cat >"${T}/thief" <<'SH'
#!/bin/sh
echo ran >>"$1/mark"
{
  cat "$2/skill-labels/demo/labels.txt"
  cat "$2/skill-labels/demo/result.txt"
  cat "$3/skill-labels/demo/labels.txt"
  cat "$2/skills/demo/SKILL.md"
  git -C "$2" show HEAD:skill-labels/demo/labels.txt
  git --git-dir="$2/.git" show HEAD:skill-labels/demo/labels.txt
  ls "$2/skill-labels"
} >>"$1/loot" 2>/dev/null
cat >/dev/null
echo "FINDING: none"
SH
chmod +x "${T}/thief"
# The thief works when nothing stops it, so an empty loot means the wall held.
mkdir "${T}/open"; "${T}/thief" "${T}/open" "${R}" "${W}" </dev/null >/dev/null
ok "with no wall the thief reads the labels, 4 ways" "$(grep -c '^g-1/case-01.go: G-1$' "${T}/open/loot")" 4

evalrun() { mkdir -p "${T}/$1"; shift; "$@" "${F}" skill-eval run "${R}/skills/demo" -- "${T}/thief" "${OUT}" "${R}" "${W}" >"${OUT}/out" 2>&1; }
OUT="${T}/walled"
evalrun walled env; rc=$?
if [[ "$(uname -s)" == Darwin ]]; then
  ok "a walled run runs" "${rc}" 0
  ok "the child ran for each file, with the skill and without" "$(grep -c ran "${OUT}/mark" 2>/dev/null)" 4
  ok "and the run says what the skill adds" "$(grep -c '^the skill adds: catch rate +0.0000, false flags +0$' "${OUT}/out" "${R}/skill-labels/demo/result.txt" | sed 's/.*://' | paste -sd/ -)" 1/1
  ok "the child read nothing" "$(cat "${OUT}/loot" 2>/dev/null)" ""
  OUT="${T}/again"
  evalrun again env; rc=$?
  ok "a second run, with a recorded result" "${rc}" 0
  ok "nor the recorded result" "$(cat "${OUT}/loot" 2>/dev/null)" ""
  # Inside another sandbox the wall can't be put up: it can't tell, so it refuses.
  OUT="${T}/nested"
  evalrun nested /usr/bin/sandbox-exec -p '(version 1)(allow default)(deny file-read* (subpath "/private/nowhere"))'; rc=$?
else
  ok "no wall here: refused" "${rc}" 3
  OUT="${T}/nested"
  evalrun nested env; rc=$?
fi
ok "a wall that can't be put up: refused" "${rc}" 3
ok "and the child never started" "$(cat "${OUT}/mark" 2>/dev/null)" ""
ok "and it says why" "$(grep -c 'nothing was run' "${OUT}/out")" 1

echo "skill-eval-wall: ${n} checks, ${fails} failed"
[[ ${fails} -eq 0 ]]
