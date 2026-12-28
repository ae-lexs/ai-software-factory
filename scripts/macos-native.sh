#!/usr/bin/env bash
# The gate's native Go run on macOS (#289): `go test -race -count=1 ./...` in the
# current folder, with the official Go archive of VERSION. `make macos-native`
# passes the Makefile's GO_VERSION and the archives' SHA-256, and gate-check.sh
# runs that target on a clean worktree of a commit. The shell suites that CI's
# test-macos runs are the gate's `test` target, on the same Mac.
#
# The archive is kept in FACTORY_TOOLS_CACHE (default
# ~/.cache/ai-software-factory/tools). Its checksum is checked on every run: a
# copy that doesn't match is downloaded again from https://go.dev/dl/, and a
# download that doesn't match is refused. The download needs bin/factory (make
# install), for its limit. The archive is unpacked into a temp folder, so
# no Go is needed on the PATH. No variable of the caller's that starts with GO,
# nor its go env file, reaches the run.
#
# Exit 0: the tests passed; the last line is `macos-native: ok`. Exit 1: they
# failed. Exit 2: nothing was run: usage, not macOS, no archive with the
# checksum, or another Go version in it.
#
# Usage: scripts/macos-native.sh VERSION ARM64_SHA256 AMD64_SHA256
set -euo pipefail
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2
# shellcheck source=scripts/lib/net.sh  # net: the download with a limit (#218)
. "${BASH_SOURCE%/*}/lib/net.sh" || exit 2
usage() { sed -n '/^# Usage:/,/^set -euo/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2; }
die() { echo "macos-native: $*; nothing was run" >&2; exit 2; }

[[ $# -eq 3 && "$1" =~ ^go[0-9]+(\.[0-9]+)+$ ]] || usage
version="$1"
os="$(uname -s)"
[[ "${os}" == Darwin ]] || die "this is ${os}, not macOS"
machine="$(uname -m)"
case "${machine}" in
  arm64) arch=arm64; want="$2" ;;
  x86_64) arch=amd64; want="$3" ;;
  *) die "no Go archive is pinned for a '${machine}' machine" ;;
esac
[[ "${want}" =~ ^[0-9a-f]{64}$ ]] || die "the ${arch} checksum isn't a SHA-256: '${want}'"

name="${version}.darwin-${arch}.tar.gz"
cache="${FACTORY_TOOLS_CACHE:-${HOME}/.cache/ai-software-factory/tools}"
mkdir -p "${cache}" || die "can't make ${cache}"
sum() { shasum -a 256 "$1" | cut -d' ' -f1; }
tmp_dir T
trap 'rm -rf "${T}"' EXIT
# Work on a copy, so that what is checked is what is unpacked.
if ! { [[ -f "${cache}/${name}" ]] && cp "${cache}/${name}" "${T}/${name}" && [[ "$(sum "${T}/${name}")" == "${want}" ]]; }; then
  FACTORY_NET_TIMEOUT="${FACTORY_NET_TIMEOUT:-600}" net curl --fail --silent --show-error --location --proto '=https' --output "${T}/${name}" "https://go.dev/dl/${name}" \
    || die "the download of ${name} failed"
  got="$(sum "${T}/${name}")"
  [[ "${got}" == "${want}" ]] || die "${name} has checksum ${got}, not the pinned ${want}"
  { cp "${T}/${name}" "${cache}/${name}.$$" && mv "${cache}/${name}.$$" "${cache}/${name}"; } || die "can't keep ${name} in ${cache}"
fi
tar -xzf "${T}/${name}" -C "${T}" || die "${name} can't be unpacked"

while IFS= read -r v; do unset "${v}"; done < <(compgen -e GO)
unset CGO_ENABLED MAKEFLAGS MFLAGS GNUMAKEFLAGS MAKELEVEL
export PATH="${T}/go/bin:${PATH}" GOTOOLCHAIN=local GOENV=off
got="$(go version)" || die "the unpacked go doesn't run"
[[ "${got}" == "go version ${version} darwin/${arch}" ]] || die "the archive holds '${got}', not ${version} darwin/${arch}"
echo "macos-native: macOS $(sw_vers -productVersion), ${got}, checksum ${want}"
echo "macos-native: go test -race -count=1 ./..."
rc=0
go test -race -count=1 ./... || rc=$?
[[ ${rc} -eq 0 ]] || { echo "macos-native: FAILED (go test exit ${rc})"; exit 1; }
echo "macos-native: ok"
