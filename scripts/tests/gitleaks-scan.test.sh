#!/usr/bin/env bash
# Tests for the guards in scripts/gitleaks-scan.sh history (make scan and CI).
# A stub `docker` on PATH stands in for the gitleaks container and prints the
# log line each case needs, so the guards are tested without a real scan.
# Each case runs in a fixture repo (3 content commits, or one of the mixed
# fixtures below); no repo's hooks are touched.
# Usage: scripts/tests/gitleaks-scan.test.sh (run by the repo's make target for script tests)
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT

# The stub: prints $STUB_OUT, exits $STUB_RC (as `docker run gitleaks` would).
mkdir -p "${T}/bin"
cat >"${T}/bin/docker" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$@" >"${STUB_ARGS:-/dev/null}"
printf '%b\n' "${STUB_OUT:-}"
exit "${STUB_RC:-0}"
STUB
chmod +x "${T}/bin/docker"

# The fixture: 3 commits.
g() { git -C "$1" -c user.name=fixture -c user.email=fixture@example.invalid -c commit.gpgsign=false "${@:2}"; }
git init -q -b main "${T}/repo"
for i in 1 2 3; do echo "${i}" >"${T}/repo/f"; g "${T}/repo" add f; g "${T}/repo" commit -q -m "c${i}"; done
# A shallow clone of it: 1 commit, which git and gitleaks would agree on.
git clone -q --depth 1 "file://${T}/repo" "${T}/shallow"

# factory#197: commits that add no file content, which gitleaks v8.28.0 does not
# count (measured on factory#197): rename-only, mode-only, empty, deleting a file.
# 7 commits, 3 of them content.
git init -q -b main "${T}/mixed"
echo 1 >"${T}/mixed/f"; echo d >"${T}/mixed/d"; g "${T}/mixed" add f d; g "${T}/mixed" commit -q -m c1
for i in 2 3; do echo "${i}" >"${T}/mixed/f"; g "${T}/mixed" add f; g "${T}/mixed" commit -q -m "c${i}"; done
g "${T}/mixed" mv f g; g "${T}/mixed" commit -q -m rename-only
chmod +x "${T}/mixed/g"; g "${T}/mixed" add g; g "${T}/mixed" commit -q -m mode-only
g "${T}/mixed" commit -q --allow-empty -m empty
g "${T}/mixed" rm -q d; g "${T}/mixed" commit -q -m delete-file
# A binary-only commit is content that gitleaks does not scan: it still fails.
git clone -q "file://${T}/repo" "${T}/binary"
printf '\000\001\002' >"${T}/binary/b.dat"; g "${T}/binary" add b.dat; g "${T}/binary" commit -q -m binary-only
# factory#197 review 1 F2: a binary file renamed, then chmodded, is not content;
# nor is an added empty file. c1 adds a text file and the binary together.
git init -q -b main "${T}/binmove"
echo 1 >"${T}/binmove/f"; printf '\000\001\002' >"${T}/binmove/b.dat"; g "${T}/binmove" add f b.dat; g "${T}/binmove" commit -q -m c1
for i in 2 3; do echo "${i}" >"${T}/binmove/f"; g "${T}/binmove" add f; g "${T}/binmove" commit -q -m "c${i}"; done
g "${T}/binmove" mv b.dat c.dat; g "${T}/binmove" commit -q -m binary-rename-only
chmod +x "${T}/binmove/c.dat"; g "${T}/binmove" add c.dat; g "${T}/binmove" commit -q -m binary-mode-only
: >"${T}/binmove/e"; g "${T}/binmove" add e; g "${T}/binmove" commit -q -m empty-file-add
# factory#197 review 1 F1: the count does not depend on git config. A repo-local
# log.showRoot=false and diff.renames=false, and the same in a global config.
git clone -q "file://${T}/mixed" "${T}/cfg"
g "${T}/cfg" config log.showRoot false; g "${T}/cfg" config diff.renames false
printf '[log]\n\tshowRoot = false\n[diff]\n\trenames = false\n' >"${T}/global.gitconfig"
# factory#197 review 2 F1: a typechange (file to symlink, or back) whose blob id
# stays the same: the file's content is exactly the path the symlink names.
# git log -p shows it as a delete plus an add, so gitleaks counts it; the raw
# line is T with old blob = new blob. 5 commits, all content: f, f, add l,
# l to a symlink, l back to a file.
git init -q -b main "${T}/tchange"
echo 1 >"${T}/tchange/f"; g "${T}/tchange" add f; g "${T}/tchange" commit -q -m c1
echo 2 >"${T}/tchange/f"; g "${T}/tchange" add f; g "${T}/tchange" commit -q -m c2
printf f >"${T}/tchange/l"; g "${T}/tchange" add l; g "${T}/tchange" commit -q -m add-l
rm "${T}/tchange/l"; ln -s f "${T}/tchange/l"; g "${T}/tchange" add l; g "${T}/tchange" commit -q -m file-to-symlink-same-blob
rm "${T}/tchange/l"; printf f >"${T}/tchange/l"; g "${T}/tchange" add l; g "${T}/tchange" commit -q -m symlink-to-file-same-blob
# Review 2 F1 (c, d): the typechange's count must not cancel a skipped content
# commit. c1 (text), a binary-only commit gitleaks can't read, l to a symlink
# (same blob), f changed: 4 content commits, gitleaks counts 3.
git init -q -b main "${T}/tmask"
echo 1 >"${T}/tmask/f"; printf f >"${T}/tmask/l"; g "${T}/tmask" add f l; g "${T}/tmask" commit -q -m c1
printf '\000\001\002' >"${T}/tmask/b.dat"; g "${T}/tmask" add b.dat; g "${T}/tmask" commit -q -m binary-only
rm "${T}/tmask/l"; ln -s f "${T}/tmask/l"; g "${T}/tmask" add l; g "${T}/tmask" commit -q -m file-to-symlink-same-blob
echo 2 >"${T}/tmask/f"; g "${T}/tmask" add f; g "${T}/tmask" commit -q -m c4
# Review 2 F2: a symlink turned into an empty file adds no content (gitleaks
# does not count it). 2 content commits: add f and the symlink l, change f.
git init -q -b main "${T}/tempty"
echo 1 >"${T}/tempty/f"; ln -s f "${T}/tempty/l"; g "${T}/tempty" add f l; g "${T}/tempty" commit -q -m c1
echo 2 >"${T}/tempty/f"; g "${T}/tempty" add f; g "${T}/tempty" commit -q -m c2
rm "${T}/tempty/l"; : >"${T}/tempty/l"; g "${T}/tempty" add l; g "${T}/tempty" commit -q -m symlink-to-empty-file
# A git that fails `git log` (every other subcommand is the real git), so the
# content count can't be read (K1).
REAL_GIT="$(command -v git)"
mkdir -p "${T}/badgit"
cat >"${T}/badgit/git" <<STUB
#!/usr/bin/env bash
for a in "\$@"; do [[ "\${a}" == log ]] && { echo "fatal: stub log failure" >&2; exit 128; }; done
exec "${REAL_GIT}" "\$@"
STUB
chmod +x "${T}/badgit/git"

pass=0; fail=0
run_case() { # name expected-exit dir stub-out stub-rc [extra PATH dir]
  local name="$1" want="$2" dir="$3" extra="${6:+$6:}"
  out="$(cd "${dir}" && PATH="${extra}${T}/bin:${PATH}" STUB_OUT="$4" STUB_RC="$5" "${HERE}/gitleaks-scan.sh" history 2>&1)"; rc=$?
  if [[ ${rc} -eq ${want} ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-62s want=%s got=%s\n' "${s}" "${name}" "${want}" "${rc}"
  [[ ${s} == PASS ]] || sed 's/^/       /' <<<"${out}"
}

ok='1:00AM INF 3 commits scanned.\n1:00AM INF no leaks found'
run_case "all 3 commits scanned"                      0 "${T}/repo"    "${ok}" 0
run_case "fewer commits scanned than exist (1 of 3)"  1 "${T}/repo"    '1:00AM INF 1 commits scanned.\n1:00AM INF no leaks found' 0
run_case "no commit count logged (0 of 3)"            1 "${T}/repo"    '1:00AM INF no leaks found' 0
run_case "0 commits scanned (the worktree bug's log)" 1 "${T}/repo"    '1:00AM INF 0 commits scanned.\n1:00AM INF scanned ~0 bytes' 0
run_case "gitleaks logged an error"                   1 "${T}/repo"    "1:00AM ERR not a git repository\n${ok}" 0
run_case "gitleaks found a leak"                      1 "${T}/repo"    '1:00AM WRN leaks found: 1' 1
run_case "shallow clone, counts agree (1 of 1)"       1 "${T}/shallow" '1:00AM INF 1 commits scanned.\n1:00AM INF no leaks found' 0

# factory#197: the expected count is the commits that add or change file content.
scanned() { printf '1:00AM INF %s commits scanned.\n1:00AM INF no leaks found' "$1"; }
run_case "rename/mode/empty/delete commits not expected (3 of 7)" 0 "${T}/mixed" "$(scanned 3)" 0
run_case "a content commit skipped (2 of 3 content)"      1 "${T}/mixed"  "$(scanned 2)" 0
run_case "more scanned than content commits (4 of 3)"     1 "${T}/mixed"  "$(scanned 4)" 0
run_case "more scanned than content commits (4 of 3), plain" 1 "${T}/repo" "$(scanned 4)" 0
run_case "binary-only commit is content, not scanned (3 of 4)" 1 "${T}/binary" "$(scanned 3)" 0
run_case "the content count can't be read (git log fails)" 2 "${T}/repo"   "$(scanned 3)" 0 "${T}/badgit"
run_case "binary rename-only and mode-only, empty add not expected (3 of 6)" 0 "${T}/binmove" "$(scanned 3)" 0
run_case "repo-local showRoot/renames off: still 3 expected (3 of 7)" 0 "${T}/cfg" "$(scanned 3)" 0
run_case "repo-local showRoot off: a skipped root commit fails (2 of 3)" 1 "${T}/cfg" "$(scanned 2)" 0
GIT_CONFIG_GLOBAL="${T}/global.gitconfig" run_case "global showRoot/renames off: still 3 expected (3 of 3)" 0 "${T}/repo" "$(scanned 3)" 0
GIT_CONFIG_GLOBAL="${T}/global.gitconfig" run_case "global showRoot off: a skipped root commit fails (2 of 3)" 1 "${T}/repo" "$(scanned 2)" 0

run_case "same-blob typechanges are content (5 of 5)"     0 "${T}/tchange" "$(scanned 5)" 0
run_case "same-blob typechange: a skipped one fails (4 of 5)" 1 "${T}/tchange" "$(scanned 4)" 0
run_case "typechange can't mask a skipped binary-only commit (3 of 4)" 1 "${T}/tmask" "$(scanned 3)" 0
run_case "typechange plus binary, all scanned (4 of 4)"   0 "${T}/tmask"   "$(scanned 4)" 0
run_case "symlink to empty file is not content (2 of 3)"  0 "${T}/tempty"  "$(scanned 2)" 0

# factory#197 review 1 F1: gitleaks gets the log options explicitly, so a repo's
# config can't drop the root commit or turn rename detection off.
STUB_ARGS="${T}/args" run_case "args recorded (3 of 3)" 0 "${T}/repo" "$(scanned 3)" 0
for want in --root -M --diff-merges=separate --no-textconv --no-ext-diff; do
  if grep -q -- "^--log-opts=.*[[:space:]]${want}\([[:space:]]\|$\)" "${T}/args"; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-62s\n' "${s}" "gitleaks's --log-opts has ${want}"
done

# factory#295 review 1 F3: the staged guard counts each file's added lines, whatever its
# name. A name that starts with a tab gives an empty field, as a rename does.
staged() { # name expected-exit dir [settings file]
  out="$(cd "$3" && GIT_CONFIG_GLOBAL="${4:-/dev/null}" PATH="${T}/bin:${PATH}" STUB_OUT='1:00AM INF scanned ~0 bytes (0) in 1ms\n1:00AM INF no leaks found' "${HERE}/gitleaks-scan.sh" staged 2>&1)"; rc=$?
  if [[ ${rc} -eq $2 ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-62s want=%s got=%s\n' "${s}" "$1" "$2" "${rc}"
  [[ ${s} == PASS ]] || printf '%s\n' "${out}" | sed 's/^/       /'
}
TABNAME="$(printf '\tname')"
git init -q -b main "${T}/st"; echo a >"${T}/st/${TABNAME}"; printf '1\n2\n3\n4\n5\n6\n' >"${T}/st/f"; echo z >"${T}/st/zz"
g "${T}/st" add -A; g "${T}/st" commit -q -m c1
git clone -q "${T}/st" "${T}/st2"; git clone -q "${T}/st" "${T}/st3"; git clone -q "${T}/st" "${T}/st4"
g "${T}/st" rm -q -- "${TABNAME}"; echo y >>"${T}/st/zz"; g "${T}/st" add -A
staged "staged: a line added after a name that starts with a tab"  1 "${T}/st"
g "${T}/st2" mv f g; echo y >>"${T}/st2/zz"; g "${T}/st2" add -A
staged "staged: a line added after a rename"                       1 "${T}/st2"
g "${T}/st3" mv f 7   # a name that would count as 7 lines
staged "staged: a rename alone adds nothing"                       0 "${T}/st3"
staged "staged: a rename alone, diff.renames=false"                0 "${T}/st3" "${T}/global.gitconfig"
# The history count skips a rename's two names, whatever they look like.
g "${T}/st4" mv f ':100644 100644 a b M'; g "${T}/st4" mv zz zz2; g "${T}/st4" commit -q -m rename
g "${T}/st4" mv ':100644 100644 a b M' 'commit abc'; g "${T}/st4" commit -q -m rename-again
echo y >"${T}/st4/$(printf 'n\n:1 1 a b A')"; g "${T}/st4" add -A; g "${T}/st4" commit -q -m odd-name
run_case "history: names that look like git's own lines (2 of 4)" 0 "${T}/st4" "$(scanned 2)" 0

echo "gitleaks-scan: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
