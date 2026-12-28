#!/usr/bin/env bash
# Tests for scripts/macos-native.sh (#289): the gate's native Go run on macOS.
# uname, sw_vers and curl are stand-ins on PATH, and the Go archive is a small
# fixture whose `go` records what it was asked, so this runs on Linux too.
# Usage: scripts/tests/macos-native.test.sh
set -uo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd -P)"
N="${ROOT}/scripts/macos-native.sh"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
pass=0; fail=0
ok() { if [[ "$1" -eq 1 ]]; then pass=$((pass+1)); echo "PASS $2"; else fail=$((fail+1)); echo "FAIL $2: rc=${rc}: ${out}"; fi; }
check() { # NAME WANT_EXIT WANT_TEXT
  local good=0
  [[ ${rc} -eq $2 && "${out}" == *"$3"* ]] && good=1
  ok "${good}" "$1"
}

mkdir -p "${T}/bin" "${T}/srv" "${T}/mod"
export STUB="${T}"
cat >"${T}/bin/uname" <<'EOF'
#!/bin/bash
case "$1" in -s) cat "${STUB}/os" ;; -m) cat "${STUB}/arch" ;; esac
EOF
printf '#!/bin/bash\necho 26.6.2\n' >"${T}/bin/sw_vers"
# curl: the last argument is the URL; the file served is srv/<its name>.
cat >"${T}/bin/curl" <<'EOF'
#!/bin/bash
echo "$*" >>"${STUB}/curls"
o=""; prev=""; for a in "$@"; do [[ "${prev}" == --output ]] && o="${a}"; prev="${a}"; done
[[ -f "${STUB}/srv/${prev##*/}" ]] || exit 22
cp "${STUB}/srv/${prev##*/}" "${o}"
EOF
chmod +x "${T}/bin/uname" "${T}/bin/sw_vers" "${T}/bin/curl"
archive() { # NAME REPORTED_VERSION: srv/NAME, a Go archive whose go says that version
  mkdir -p "${T}/tree/go/bin"
  cat >"${T}/tree/go/bin/go" <<EOF
#!/bin/bash
[[ "\$1" == version ]] && { echo "go version $2 darwin/arm64"; exit 0; }
echo "\$*|\$(env | grep '^GO' | sort | tr '\n' ' ')|\$(pwd -P)" >>"\${STUB}/gos"
echo "ok  	example.invalid/m	0.1s"
exit "\$(cat "\${STUB}/gorc")"
EOF
  chmod +x "${T}/tree/go/bin/go"
  tar -czf "${T}/srv/$1" -C "${T}/tree" go
}
A=go1.26.11.darwin-arm64.tar.gz
archive "${A}" go1.26.11
SUM="$(shasum -a 256 "${T}/srv/${A}" | cut -d' ' -f1)"
reset() { echo Darwin >"${T}/os"; echo arm64 >"${T}/arch"; echo 0 >"${T}/gorc"; : >"${T}/curls"; : >"${T}/gos"; }
run() { # VERSION ARM64_SUM AMD64_SUM, with a new cache unless CACHE is set
  rc=0
  out="$(cd "${T}/mod" && PATH="${T}/bin:${PATH}" FACTORY_TOOLS_CACHE="${CACHE:-${T}/cache-$((pass+fail))}" GOFLAGS=-run=None GOTOOLCHAIN=auto GORACE=exitcode=0 GOWORK=/x GODEBUG=x=1 "${N}" "$@" 2>&1)" || rc=$?
}

reset; run go1.26.11 "${SUM}" x; check "a pass: exit 0, the last line" 0 "macos-native: ok"
ok "$([[ "${out}" == *"macOS 26.6.2, go version go1.26.11 darwin/arm64"* ]] && echo 1 || echo 0)" "the log names the system and the Go version"
ok "$([[ "$(cat "${T}/gos")" == "test -race -count=1 ./...|GOENV=off GOTOOLCHAIN=local |$(cd "${T}/mod" && pwd -P)" ]] && echo 1 || echo 0)" "it runs the race tests in the current folder, without the caller's Go settings ($(cat "${T}/gos"))"
ok "$(grep -q "https://go.dev/dl/${A}" "${T}/curls" && echo 1 || echo 0)" "the archive comes from go.dev"

reset; echo 1 >"${T}/gorc"; run go1.26.11 "${SUM}" x; check "a failing test: exit 1" 1 "macos-native: FAILED"
ok "$([[ "${out}" != *"macos-native: ok"* ]] && echo 1 || echo 0)" "a failing test never says ok"

reset; echo Linux >"${T}/os"; run go1.26.11 "${SUM}" x; check "another system: refused" 2 "not macOS"
ok "$([[ ! -s "${T}/gos" && ! -s "${T}/curls" ]] && echo 1 || echo 0)" "another system: nothing downloaded or run"
reset; echo ppc >"${T}/arch"; run go1.26.11 "${SUM}" x; check "an unknown machine: refused" 2 "ppc"

reset; run go1.26.11 "${SUM/[0-9a-f]/z}" x; check "a sum that isn't one: refused" 2 "checksum"
BAD="$(printf '%064d' 0)"
reset; run go1.26.11 "${BAD}" "${SUM}"; check "another checksum: refused" 2 "checksum"
ok "$([[ ! -s "${T}/gos" ]] && echo 1 || echo 0)" "another checksum: nothing run"
reset; run go1.26.11; check "no checksums: usage" 2 "Usage"
reset; run go1.26.12 "${SUM}" x; check "the download fails: refused" 2 "download"
archive go1.26.11.darwin-amd64.tar.gz go1.25.0
OLD="$(shasum -a 256 "${T}/srv/go1.26.11.darwin-amd64.tar.gz" | cut -d' ' -f1)"
reset; echo x86_64 >"${T}/arch"; run go1.26.11 "${SUM}" "${OLD}"; check "an archive that holds another version: refused" 2 "go1.25.0"
ok "$([[ ! -s "${T}/gos" ]] && echo 1 || echo 0)" "another version: no test run"

# The cache: used when its checksum holds, replaced when it doesn't.
CACHE="${T}/kept"
reset; run go1.26.11 "${SUM}" x; reset; run go1.26.11 "${SUM}" x; check "a second run" 0 "macos-native: ok"
ok "$([[ ! -s "${T}/curls" ]] && echo 1 || echo 0)" "a second run downloads nothing"
echo damaged >"${CACHE}/${A}"; reset; run go1.26.11 "${SUM}" x; check "a damaged copy in the cache is replaced" 0 "macos-native: ok"
ok "$([[ -s "${T}/curls" ]] && echo 1 || echo 0)" "a damaged copy is downloaded again"
CACHE=""

# The make target, and the gate's list.
sums="$(sed -n 's/^GO_DARWIN_[A-Z0-9]*_SHA256 := //p' "${ROOT}/Makefile")"
rc=0; out="${sums}"; ok "$([[ "$(grep -cE '^[0-9a-f]{64}$' <<<"${sums}")" -eq 2 ]] && echo 1 || echo 0)" "the Makefile pins both archives' checksums"
rc=0; out="$(env -u MAKEFLAGS -u MFLAGS -u GNUMAKEFLAGS make -n -C "${ROOT}" macos-native 2>&1)" || rc=$?
check "make macos-native passes the pinned version" 0 "scripts/macos-native.sh go1.26.11 "
out="$(. "${ROOT}/scripts/lib/gate-log.sh"; gate_list ae-lexs/ai-software-factory <"${ROOT}/factory.yaml")"; rc=0
ok "$([[ " ${out} " == *" test "* && " ${out} " == *" macos-native "* ]] && echo 1 || echo 0)" "the factory's gate runs test and macos-native"

echo "macos-native: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
