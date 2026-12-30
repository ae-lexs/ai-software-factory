#!/usr/bin/env bash
# Tests for scripts/shellcheck-baseline.sh (#57, spec B1): ShellCheck with a
# committed baseline of finding counts per (file, code). The tool it calls,
# ShellCheck, is stubbed through SHELLCHECK (the standard allows stubbing the
# tool a check calls, never the check): the stub prints a fixture json1 report
# and exits with a fixture code. The real ShellCheck runs in `make lint`.
# Usage: scripts/tests/shellcheck-baseline.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
L="${HERE}/shellcheck-baseline.sh"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT

# A fixture repo: two shell files (by shebang), a Python file, a text file.
G="${T}/repo"; mkdir -p "${G}/bin"
git -C "${T}" init -q repo
printf '#!/usr/bin/env bash\necho a\n' >"${G}/a.sh"
printf '#!/bin/sh\necho b\n' >"${G}/bin/b"
printf '#!/usr/bin/env python3\nprint(1)\n' >"${G}/c.py"
printf 'text\n' >"${G}/README"
git -C "${G}" add -A

# The stub: records its arguments, prints ${STUB_JSON}, exits ${STUB_RC}.
cat >"${T}/stub" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "$@" >"${STUB_ARGS}"
cat "${STUB_JSON}"
exit "${STUB_RC}"
EOF
chmod +x "${T}/stub"
export FACTORY_SHELLCHECK="${T}/stub" STUB_ARGS="${T}/args"

pass=0; fail=0
is() { if [[ "$2" == "$3" ]]; then pass=$((pass+1)); echo "PASS $1"; else fail=$((fail+1)); echo "FAIL $1 (got '$2', want '$3')"; fi; }
c() { printf '{"file":"%s","line":%s,"column":1,"level":"%s","code":%s,"message":"m"}' "$1" "$2" "$3" "$4"; }
report() { local IFS=,; printf '{"comments":[%s]}\n' "$*" >"${T}/r.json"; }
run() { STUB_JSON="${T}/r.json" STUB_RC="${1}" "${L}" "${2}" --root "${G}" >"${T}/out" 2>&1; echo $?; }

# #295: the list of files can't be read: not "no shell files".
report; cp "${G}/.git/index" "${T}/index"; printf x >"${G}/.git/index"
is "a damaged index: exit 2" "$(run 0 check)" 2
cp "${T}/index" "${G}/.git/index"
report "$(c a.sh 2 info 2016)" "$(c a.sh 5 info 2016)" "$(c bin/b 1 warning 2034)"
is "update: exit 0" "$(run 1 update)" 0
is "update: one line per (file, code), counted" "$(grep -v '^#' "${G}/.shellcheck-baseline")" "$(printf '2 SC2016 a.sh\n1 SC2034 bin/b')"
is "only the shell files are passed to ShellCheck" "$(grep -v -e '^-' -e '^json1$' "${T}/args" | sort | tr '\n' ' ')" "a.sh bin/b "
is "check on the same findings: exit 0" "$(run 1 check)" 0
report "$(c a.sh 2 info 2016)" "$(c a.sh 5 info 2016)" "$(c a.sh 9 info 2016)" "$(c bin/b 1 warning 2034)"
is "one more finding of a baselined (file, code): exit 1" "$(run 1 check)" 1
grep -q 'a.sh:9.*SC2016' "${T}/out"; is "the new finding is named, with its line" "$?" 0
report "$(c a.sh 2 info 2016)" "$(c a.sh 5 info 2016)" "$(c bin/b 1 warning 2034)" "$(c bin/b 3 warning 2086)"
is "a new code: exit 1" "$(run 1 check)" 1
grep -q 'bin/b:3.*SC2086' "${T}/out"; is "the new code is named" "$?" 0
report "$(c a.sh 2 info 2016)"
is "fewer findings: exit 0" "$(run 1 check)" 0
grep -q 'can shrink' "${T}/out"; is "fewer findings: says the baseline can shrink" "$?" 0
report
is "no findings at all: exit 0" "$(run 0 check)" 0
for rc in 2 3 4; do
  report "$(c a.sh 2 info 2016)"
  is "ShellCheck exit ${rc} (could not check): exit 2, never a pass" "$(run "${rc}" check)" 2
done
printf 'not json' >"${T}/r.json"
is "a report that isn't JSON: exit 2" "$(run 1 check)" 2
rm -f "${G}/.shellcheck-baseline"
report "$(c a.sh 2 info 2016)"
is "findings and no baseline file: exit 1" "$(run 1 check)" 1
is "an unknown mode: exit 2" "$(run 0 nonsense)" 2

# Review attempt 1: N7, a new code in a file the baseline doesn't name at all.
printf '#!/usr/bin/env bash\necho d\n' >"${G}/d.sh"; git -C "${G}" add d.sh
report "$(c a.sh 2 info 2016)"; run 1 update >/dev/null
report "$(c a.sh 2 info 2016)" "$(c d.sh 4 warning 2086)"
is "N7: a new code in a file not in the baseline: exit 1" "$(run 1 check)" 1
grep -q 'd.sh:4.*SC2086' "${T}/out"; is "N7: it is named" "$?" 0
# N1: a (file, code) listed twice is a broken baseline, never a pass.
report "$(c a.sh 2 info 2016)" "$(c a.sh 3 info 2016)"
printf '1 SC2016 a.sh\n1 SC2016 a.sh\n' >"${G}/.shellcheck-baseline"
is "N1: a duplicated baseline line: exit 2" "$(run 1 check)" 2
# N3: a path with a space.
printf '#!/bin/sh\necho e\n' >"${G}/with space.sh"; git -C "${G}" add "with space.sh"
report "$(c 'with space.sh' 1 info 2016)"; run 1 update >/dev/null
is "N3: a baselined file with a space in its name: exit 0" "$(run 1 check)" 0
report "$(c 'with space.sh' 1 info 2016)" "$(c 'with space.sh' 2 info 2016)"
is "N3: one more finding there: exit 1" "$(run 1 check)" 1
# N2: no shell files found, while the baseline lists findings: can't check, exit 2.
E="${T}/empty"; git -C "${T}" init -q empty; printf 'text\n' >"${E}/README"; git -C "${E}" add README
printf '1 SC2016 a.sh\n' >"${E}/.shellcheck-baseline"
report
is "N2: no shell files but a non-empty baseline: exit 2" "$(STUB_JSON="${T}/r.json" STUB_RC=0 "${L}" check --root "${E}" >/dev/null 2>&1; echo $?)" 2
# N4: the stub variable is FACTORY_SHELLCHECK; a stray SHELLCHECK in the
# operator's shell is ignored (it would replace the pinned image).
report "$(c a.sh 2 info 2016)"
is "N4: SHELLCHECK alone is ignored, FACTORY_SHELLCHECK is used" "$(env -u FACTORY_SHELLCHECK SHELLCHECK=/nonexistent FACTORY_SHELLCHECK="${T}/stub" STUB_JSON="${T}/r.json" STUB_RC=1 "${L}" check --root "${G}" >/dev/null 2>&1; echo $?)" 1

# #295: git quotes such a name in its plain output, and no file has the quoted one.
O="${T}/odd"; git -C "${T}" init -q odd
for f in "é.sh" 'a "b".sh' "$(printf 'a\tb.sh')"; do printf '#!/usr/bin/env bash\necho a\n' >"${O}/${f}"; done
git -C "${O}" add -A; report; : >"${T}/args"
STUB_JSON="${T}/r.json" STUB_RC=0 "${L}" check --root "${O}" >/dev/null 2>&1
is "#295: a script with an accent, a quote or a tab in its name is checked" "$(grep -c '\.sh$' "${T}/args")" 3

echo "shellcheck-baseline: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
