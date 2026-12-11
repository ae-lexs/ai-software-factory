#!/usr/bin/env bash
# Tests for scripts/preflight.sh, the wrapper of `factory preflight` (#178,
# R2 of #176), and its callers. The checks themselves are tested in Go
# (internal/preflight); here:
# - the wrapper keeps the binary's ready (0), its not-ready (3) and its own
#   usage (2), and turns anything else into not ready (3) saying "run make
#   install in <clone>": a missing binary (127), a binary built before the
#   preflight subcommand (usage, exit 2), a crash. Alexis, 2026-12-11: pulling
#   new main without rebuilding locked every session out.
# - through the real binary: a gh account other than the configured one, and a
#   config whose FACTORY_HOME is another clone, are not ready.
# - scripts/resume.sh refuses to start (exit 1, nothing else printed) when
#   preflight fails, and skips it under RESUME_SKIP_CHECKS=1 with the other checks.
# - /factory-run runs it before anything else.
# Usage: scripts/tests/preflight.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
pass=0; fail=0
is() { # name got want
  if [[ "$2" == "$3" ]]; then pass=$((pass+1)); printf 'PASS %s\n' "$1"; else fail=$((fail+1)); printf 'FAIL %s (got %s, want %s)\n' "$1" "$2" "$3"; fi
}

# ---- the wrapper, in a stub clone with a stub binary ----------------------------
WC="${T}/wclone"; mkdir -p "${WC}/scripts" "${WC}/bin"
cp "${HERE}/preflight.sh" "${WC}/scripts/preflight.sh" 2>/dev/null; chmod +x "${WC}/scripts/preflight.sh" 2>/dev/null
WCR="$(cd "${WC}" && pwd -P)"
wr() { local out rc; out="$("${WC}/scripts/preflight.sh" 2>&1)"; rc=$?; printf '%s\n%s' "${rc}" "${out}"; }
stub() { printf '#!/bin/sh\n%s\n' "$1" >"${WC}/bin/factory"; chmod +x "${WC}/bin/factory"; }

rm -f "${WC}/bin/factory"
r="$(wr)"; is "no binary: not ready (3)" "$(head -1 <<<"${r}")" 3
grep -q "run make install in ${WCR}" <<<"${r}"; is "no binary: says run make install in the clone" "$?" 0
stub 'echo "usage: factory version | factory pin FACTORY_YAML | factory config <subcommand>" >&2; exit 2'
r="$(wr)"; is "a binary older than preflight (usage, exit 2): not ready (3)" "$(head -1 <<<"${r}")" 3
grep -q "run make install in ${WCR}" <<<"${r}"; is "a binary older than preflight: says run make install in the clone" "$?" 0
stub 'echo "factory: REFUSED the pin differs from this binary'"'"'s version: x; run make install in /c" >&2; exit 3'
r="$(wr)"; is "a refused pin (3): not ready (3)" "$(head -1 <<<"${r}")" 3
grep -q "run make install in ${WCR}" <<<"${r}"; is "a refused pin (an exit 3 with no preflight line): says run make install in the clone" "$?" 0
stub 'echo "preflight: not ready: stub reason" >&2; exit 3'
r="$(wr)"; is "the binary says not ready (3): 3" "$(head -1 <<<"${r}")" 3
is "the binary's not ready: its own line, no make install" "$(grep -c 'stub reason' <<<"${r}")|$(grep -c 'make install' <<<"${r}")" "1|0"
stub 'echo "preflight: usage: factory preflight (no arguments)" >&2; exit 2'
r="$(wr)"; is "preflight's own usage (2): 2" "$(head -1 <<<"${r}")" 2
stub 'exit 1'
r="$(wr)"; is "a crash (exit 1): not ready (3)" "$(head -1 <<<"${r}")" 3
grep -q "exit 1.*run make install in ${WCR}" <<<"${r}"; is "a crash: names the exit and make install" "$?" 0
stub 'echo "preflight: ready"; exit 0'
r="$(wr)"; is "the binary is ready (0): 0" "$(head -1 <<<"${r}")|$(tail -1 <<<"${r}")" "0|preflight: ready"
# shellcheck disable=SC2016  # the stub binary's script, expanded by the stub, not here
stub '[ "$1" = preflight ] && [ $# -eq 1 ] && [ "$FACTORY_CLONE" = "'"${WCR}"'" ] && exit 0; echo "args: $* clone: $FACTORY_CLONE" >&2; exit 1'
r="$(wr)"; is "the wrapper runs <clone>/bin/factory preflight with FACTORY_CLONE" "$(head -1 <<<"${r}")" 0

# ---- through the real binary ----------------------------------------------------
mkdir -p "${T}/path" "${T}/work"
# shellcheck disable=SC2016  # the stub gh's script, expanded by the stub, not here
printf '#!/bin/sh\n[ "$*" = "api user --jq .login" ] && echo "${STUB_LOGIN}" && exit 0\nexit 1\n' >"${T}/path/gh"; chmod +x "${T}/path/gh"
: >"${T}/deny.txt"
cfg() { # home
  printf 'FACTORY_REPOS=( "acme/app|%s/work|/src/app" )\nFACTORY_HOME="%s"\nFACTORY_AGENT_ACCOUNT=bot-account\nPUBLIC_ARTIFACT_DENY_FILE="%s/deny.txt"\n' "${T}" "$1" "${T}" >"${T}/config"
}
real() { local out rc; out="$(PATH="${T}/path:${PATH}" FACTORY_CONFIG="${T}/config" FACTORY_SESSION_ID=s-1 STUB_LOGIN="$1" "${HERE}/preflight.sh" 2>&1)"; rc=$?; printf '%s\n%s' "${rc}" "${out}"; }
cfg "${HERE}/.."
r="$(real ae-lexs)"; is "real binary: another gh account: not ready (3)" "$(head -1 <<<"${r}")" 3
grep -q '^preflight: not ready: .*gh account is ae-lexs' <<<"${r}"; is "real binary: another gh account: named" "$?" 0
cfg "${T}/work"
r="$(real bot-account)"; is "real binary: FACTORY_HOME is another folder: not ready (3)" "$(head -1 <<<"${r}")" 3
grep -q '^preflight: not ready: .*FACTORY_HOME' <<<"${r}"; is "real binary: FACTORY_HOME is another folder: named" "$?" 0

# ---- resume.sh refuses to start when preflight fails ----------------------------
cp "${HERE}/resume.sh" "${WC}/scripts/resume.sh"; chmod +x "${WC}/scripts/resume.sh"
printf -- '---\nstage: execute\n---\n' >"${T}/manifest.md"
stub 'touch "'"${T}"'/ran"; echo "preflight: not ready: stub reason" >&2; exit 3'
out="$(env -u RESUME_SKIP_CHECKS "${WC}/scripts/resume.sh" "${T}/manifest.md" 2>&1)"; rc=$?
is "resume: preflight not ready: exit 1" "${rc}" 1
is "resume: the reason is printed as check.preflight" "$(grep -c '^check.preflight=FAILED preflight: not ready: stub reason$' <<<"${out}")" 1
is "resume: nothing else is printed (it refuses to start)" "$(grep -vc '^check.preflight=' <<<"${out}")" 0
rm -f "${T}/ran"
RESUME_SKIP_CHECKS=1 "${WC}/scripts/resume.sh" "${T}/manifest.md" >/dev/null 2>&1
ran=0; [[ -e "${T}/ran" ]] && ran=1
is "resume: RESUME_SKIP_CHECKS=1 skips preflight, with the other checks" "${ran}" 0

# ---- review attempt 1 F1: one stderr line, the wrapper's, in every not-ready case
# A binary older than preflight prints factory's whole usage (many lines); env
# prints its own line for a missing binary. Neither may come before the
# wrapper's "run make install" line, and resume.sh shows that line.
usage14="$(for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14; do printf 'echo "usage line %s" >&2; ' "${i}"; done)"
one() { local err; err="$("${WC}/scripts/preflight.sh" 2>&1 >/dev/null)"; printf '%s|%s' "$(grep -c . <<<"${err}")" "$(grep -c "^preflight: not ready: .*run make install in ${WCR}$" <<<"${err}")"; }
stub "${usage14} exit 2"
is "F1 an old binary's 14-line usage: one stderr line, the make install line" "$(one)" "1|1"
rm -f "${WC}/bin/factory"
is "F1 no binary: one stderr line, the make install line" "$(one)" "1|1"
stub 'echo "panic: x" >&2; echo "goroutine 1" >&2; exit 1'
is "F1 a crash with output: one stderr line, the make install line" "$(one)" "1|1"
stub "${usage14} exit 2"
out="$(env -u RESUME_SKIP_CHECKS "${WC}/scripts/resume.sh" "${T}/manifest.md" 2>&1)"; rc=$?
is "F1 resume with an old binary: exit 1" "${rc}" 1
is "F1 resume with an old binary: check.preflight names make install in the clone" "$(grep -c "^check.preflight=FAILED preflight: not ready: .*run make install in ${WCR}$" <<<"${out}")" 1
rm -f "${WC}/bin/factory"
out="$(env -u RESUME_SKIP_CHECKS "${WC}/scripts/resume.sh" "${T}/manifest.md" 2>&1)"
is "F1 resume with no binary: check.preflight names make install in the clone" "$(grep -c "^check.preflight=FAILED preflight: not ready: .*run make install in ${WCR}$" <<<"${out}")" 1

# ---- /factory-run runs it first --------------------------------------------------
# shellcheck disable=SC2016  # a backtick in the grep pattern, matched literally
grep -q '^0\. \*\*Preflight\.\*\* `scripts/preflight.sh`' "${HERE}/../skills/factory-run/SKILL.md"; is "/factory-run: step 0 is scripts/preflight.sh" "$?" 0

echo "preflight: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
