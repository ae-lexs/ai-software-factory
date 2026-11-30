#!/usr/bin/env bash
# Tests for the temp-path helper scripts/lib/tmp.sh and every script and suite
# that creates a temp path (#68, standards/hooks-and-checks.md). On 2026-11-30
# a failed temp-folder call nested in cd's arguments turned into the current
# folder, and the cleanup trap deleted the factory clone and a worktree.
#
# 1. The helper's own checks: a stub that fails, or prints an empty path, ".",
#    "/", $HOME, an existing folder, a symlink, or a path outside PARENT, makes
#    it exit 2 with nothing set; the good paths set the variable.
# 2. Every target (the scripts and the suites) is run with a temp command that
#    always fails, from a sentinel folder holding one marker file. It must exit
#    non-zero, say "tmp: FAILED CLOSED", and leave the sentinel as it was. A
#    target that doesn't source the helper fails without being run: running
#    today's code that way is what deleted the clone.
#
# The temp command's name is never written whole here: scripts/mktemp-check.sh
# allows it only inside the helper. Usage: scripts/tests/tmp.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=/dev/null  # scripts/lib/tmp.sh, a dynamic path (as in factory-config.sh)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T; trap 'rm -rf "${T}"' EXIT
MK="mk""temp" TD="tmp_""dir" TF="tmp_""file"
pass=0; fail=0
ok()  { pass=$((pass+1)); }
bad() { fail=$((fail+1)); echo "FAIL $*"; }
# The names in folder $1, space-separated (dotfiles too), without ls.
entries() { local e out=""; for e in "$1"/* "$1"/.[!.]* "$1"/..?*; do [[ -e "${e}" || -L "${e}" ]] && out+="${e##*/} "; done; printf '%s' "${out% }"; }

# A bin folder whose temp command runs BODY (sh).
stub() { # name body
  mkdir -p "${T}/bin-$1"; printf '#!/bin/sh\n%s\n' "$2" >"${T}/bin-$1/${MK}"; chmod +x "${T}/bin-$1/${MK}"
  printf '%s' "${T}/bin-$1"
}

# ---- 1. the helper
mkdir -p "${T}/parent" "${T}/elsewhere" "${T}/existing"; : >"${T}/parent/full"; echo x >"${T}/parent/full"
ln -s "${T}/existing" "${T}/parent/link"
P="$(cd "${T}/parent" && pwd -P)"
helper_refuses() { # name mode stub-body
  local b; b="$(stub "$1" "$3")"
  out="$(cd "${T}" && PATH="${b}:${PATH}" bash -c '. "$1" || exit 9; tmp_'"$2"' V "$2"; echo "reached V=[${V}]"' _ "${HERE}/lib/tmp.sh" "${P}" 2>&1)"; rc=$?
  if [[ ${rc} -eq 2 && "${out}" == *"tmp: FAILED CLOSED"* && "${out}" != *reached* ]]; then ok; else bad "helper $2 accepts '$1' (rc=${rc}): ${out}"; fi
}
for mode in dir file; do
  helper_refuses fails   "${mode}" 'exit 1'
  helper_refuses empty   "${mode}" 'echo ""'
  helper_refuses dot     "${mode}" 'echo .'
  helper_refuses root    "${mode}" 'echo /'
  helper_refuses home    "${mode}" "echo \"${HOME}\""
  helper_refuses outside "${mode}" "echo \"${T}/elsewhere\""
  helper_refuses link    "${mode}" "echo \"${P}/link\""
done
helper_refuses existing dir  "echo \"${T}/existing\""
helper_refuses full     file "echo \"${P}/full\""
if [[ -s "${P}/full" ]]; then ok; else bad "helper removed a non-empty file it did not create"; fi

# "Not the current folder" compares resolved paths on both sides: the current
# folder is <real>/x, the parent is given through a symlink, and the stub prints
# the current folder (resolved, then through the symlink). WANT: the message the
# refusal must carry.
refuses_cwd() { # name mode cwd parent printed want
  local b; b="$(stub "$1" "echo \"$5\"")"
  out="$(cd "$3" && PATH="${b}:${PATH}" bash -c '. "$1" || exit 9; tmp_'"$2"' V "$2"; echo "reached V=[${V}]"' _ "${HERE}/lib/tmp.sh" "$4" 2>&1)"; rc=$?
  if [[ ${rc} -eq 2 && "${out}" == *"$6"* && "${out}" != *reached* ]]; then ok; else bad "helper $2 accepts the current folder: $1 (rc=${rc}): ${out}"; fi
}
mkdir -p "${T}/real/x"; ln -s "${T}/real" "${T}/via"; RX="$(cd "${T}/real/x" && pwd -P)"
refuses_cwd cwd-resolved   dir "${T}/real/x" "${T}/via" "${RX}"     "the current folder"
refuses_cwd cwd-via-link   dir "${T}/real/x" "${T}/via" "${T}/via/x" "is not directly in"
# The case that bit: macOS /tmp is a symlink to /private/tmp.
if [[ -d /private/tmp && "$(cd /tmp && pwd -P)" == /private/tmp ]]; then
  tmp_dir X /tmp; trap 'rm -rf "${T}" "${X}"' EXIT
  refuses_cwd cwd-private-tmp      dir "${X}" /tmp "${X}"             "the current folder"
  refuses_cwd cwd-private-tmp-file file "${X}" /tmp "${X}"            "the current folder"
  refuses_cwd cwd-tmp-spelling     dir "${X}" /tmp "/tmp/${X##*/}"    "is not directly in"
fi

# Good paths: a new empty folder under the temp root; a new empty file in PARENT.
if out="$(bash -c '. "$1" || exit 9; "$2" D; [[ -d "${D}" && -z "$(find "${D}" -mindepth 1 -print -quit)" ]] && printf %s "${D}"; rmdir "${D}"' _ "${HERE}/lib/tmp.sh" "${TD}")" && [[ -n "${out}" ]]; then ok; else bad "tmp_dir did not create a new empty folder"; fi
if out="$(bash -c '. "$1" || exit 9; "$3" F "$2"; [[ -f "${F}" && ! -s "${F}" && "${F%/*}" == "$2" ]] && printf %s "${F}"; rm -f "${F}"' _ "${HERE}/lib/tmp.sh" "${P}" "${TF}")" && [[ -n "${out}" ]]; then ok; else bad "tmp_file did not create a new empty file in PARENT"; fi
if bash -c '. "$1" || exit 9; tmp_dir "bad name"' _ "${HERE}/lib/tmp.sh" >/dev/null 2>&1; [[ $? -eq 2 ]]; then ok; else bad "helper accepts a bad variable name"; fi

# D3: a failed manifest write leaves no temp file beside the manifest.
mkdir -p "${T}/m"; printf 'no frontmatter\n' >"${T}/m/manifest.md"
"${HERE}/manifest.sh" set "${T}/m/manifest.md" updated x >/dev/null 2>&1
if [[ "$(entries "${T}/m")" == manifest.md ]]; then ok; else bad "manifest.sh left a temp file: $(entries "${T}/m")"; fi

# ---- 2. every target, with a temp command that always fails
FAILB="$(stub fail 'echo "denied" >&2; exit 1')"
mkdir -p "${T}/cfg"; printf 'PUBLIC_ARTIFACT_DENY_FILE=%q\nFACTORY_REPOS=( "o/r|%s|%s" )\n' "${T}/cfg/deny" "${T}/cfg/work" "${T}/cfg" >"${T}/cfg/config"
: >"${T}/cfg/deny"; mkdir -p "${T}/cfg/work"
printf -- '---\ntype: manifest\n---\n' >"${T}/m/ok.md"
n=0
target() { # file -- command...
  local file="$1"; shift 2; n=$((n+1))
  if ! grep -qE '^\. "\$\{BASH_SOURCE%/\*\}/(\.\./)?lib/tmp\.sh" \|\| exit 2([[:space:]]+#.*)?$' "${file}"; then
    bad "${file#"${HERE}/"}: does not source lib/tmp.sh (not run)"; return
  fi
  local s="${T}/sentinel-${n}"; mkdir -p "${s}"; : >"${s}/marker"
  ( cd "${s}" && PATH="${FAILB}:${PATH}" FACTORY_CONFIG="${T}/cfg/config" PUBLIC_ARTIFACT_DENY_FILE="${T}/cfg/deny" "$@" ) >"${T}/log-${n}" 2>&1 </dev/null; rc=$?
  if [[ ${rc} -ne 0 ]] && grep -q 'tmp: FAILED CLOSED' "${T}/log-${n}" && [[ "$(entries "${s}")" == marker ]]; then ok
  else bad "${file#"${HERE}/"} (rc=${rc}, sentinel: $(entries "${s}")): $(tail -n 2 "${T}/log-${n}" | tr '\n' ' ')"; fi
}
S="${HERE}"
target "${S}/artifact-check.sh"        -- "${S}/artifact-check.sh" "${T}/m/ok.md"
# adr-amendment-check reaches its temp folder only when a .md changed under ADR_DIR in the range.
GD="$(git -C "${HERE}" rev-parse --absolute-git-dir)"; C="$(git -C "${HERE}" log -1 --format=%H -- ":(top)standards")"
target "${S}/adr-amendment-check.sh"   -- env GIT_DIR="${GD}" ADR_DIR=standards "${S}/adr-amendment-check.sh" "${C}^" "${C}"
target "${S}/artifact-migrate.sh"      -- "${S}/artifact-migrate.sh"
target "${S}/factory-new.sh"           -- "${S}/factory-new.sh" context-packet o/r#1
git init -q "${T}/g"
target "${S}/gitleaks-scan.sh"         -- env GIT_DIR="${T}/g/.git" GIT_WORK_TREE=. "${S}/gitleaks-scan.sh" staged
target "${S}/manifest.sh"              -- "${S}/manifest.sh" set "${T}/m/ok.md" updated x
target "${S}/tracker-gh.sh"            -- "${S}/tracker-gh.sh" issue-state o/r 1
# shellcheck disable=SC2016  # the fixture script expands $1 itself
target "${S}/public-artifact-check.sh" -- bash -c 'echo x | "$1" -' _ "${S}/public-artifact-check.sh"
target "${S}/shared-drift-check.sh"    -- "${S}/shared-drift-check.sh"
for t in "${S}"/tests/*.test.sh; do
  case "${t##*/}" in tmp.test.sh|mktemp-check.test.sh) continue ;; esac
  grep -q "${MK}\|lib/tmp.sh" "${t}" || continue
  target "${t}" -- bash "${t}"
done

echo "tmp: ${pass} passed, ${fail} failed (${n} targets)"
[[ ${fail} -eq 0 ]]
