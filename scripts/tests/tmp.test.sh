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
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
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
# Each refusal is checked for its reason (WANT), so a case can't pass because
# another check fired first (review attempt 1, F2). The temp command only
# proposes a name; the stubs propose bad ones.
mkdir -p "${T}/parent/existing" "${T}/elsewhere" "${T}/target"; echo x >"${T}/parent/full"; : >"${T}/parent/empty"
ln -s "${T}/target" "${T}/parent/link"
P="$(cd "${T}/parent" && pwd -P)"
before="$(entries "${P}")"
helper_refuses() { # name mode stub-body want
  local b; b="$(stub "$1" "$3")"
  out="$(cd "${T}" && PATH="${b}:${PATH}" bash -c '. "$1" || exit 9; tmp_'"$2"' V "$2"; echo "reached V=[${V}]"' _ "${HERE}/lib/tmp.sh" "${P}" 2>&1)"; rc=$?
  if [[ ${rc} -eq 2 && "${out}" == *"tmp: FAILED CLOSED"*"$4"* && "${out}" != *reached* ]]; then ok; else bad "helper $2, $1: want exit 2 with '$4' (rc=${rc}): ${out}"; fi
}
for mode in dir file; do
  helper_refuses fails    "${mode}" 'exit 1'                     "failed in"
  helper_refuses empty    "${mode}" 'echo ""'                    "not an absolute path"
  helper_refuses dot      "${mode}" 'echo .'                     "not an absolute path"
  helper_refuses root     "${mode}" 'echo /'                     "is not directly in"
  helper_refuses home     "${mode}" "echo \"${HOME}\""           "is not directly in"
  helper_refuses outside  "${mode}" "echo \"${T}/elsewhere/n\""  "is not directly in"
  helper_refuses dotdot   "${mode}" "echo \"${P}/..\""           "not a plain name"
  # Newness by construction: an existing path in PARENT is refused because it exists.
  helper_refuses link     "${mode}" "echo \"${P}/link\""         "already exists"
  helper_refuses folder   "${mode}" "echo \"${P}/existing\""     "already exists"
  helper_refuses emptyf   "${mode}" "echo \"${P}/empty\""        "already exists"
  helper_refuses full     "${mode}" "echo \"${P}/full\""         "already exists"
done
if [[ "$(entries "${P}")" == "${before}" && -s "${P}/full" && -z "$(entries "${T}/target")" ]]; then ok; else bad "a refusal changed PARENT: [$(entries "${P}")] vs [${before}]"; fi

# I1 (review attempt 2): the file mode accepts only a new, regular, non-symlink,
# empty file. set -C refuses only an existing regular file, so a proposed name
# that is already a symlink to /dev/null or a FIFO used to come back as success.
# Each is refused, and left as it was: the helper didn't create it.
mkdir -p "${T}/i1"; I1="$(cd "${T}/i1" && pwd -P)"
ln -s /dev/null "${I1}/devnull"; mkfifo "${I1}/fifo"
i1_refuses() { # name path want-type
  local b; b="$(stub "i1-$1" "echo \"$2\"")"
  out="$(cd "${T}" && PATH="${b}:${PATH}" bash -c '. "$1" || exit 9; "$3" V "$2"; echo "reached V=[${V}]"' _ "${HERE}/lib/tmp.sh" "${I1}" "${TF}" 2>&1)"; rc=$?
  if [[ ${rc} -eq 2 && "${out}" == *"tmp: FAILED CLOSED"*"not a new regular empty file"* && "${out}" != *reached* ]]; then ok; else bad "file mode accepts an existing $1 (rc=${rc}): ${out}"; fi
  if [[ "$3" == link ]]; then
    if [[ -L "$2" && "$(readlink "$2")" == /dev/null ]]; then ok; else bad "the existing $1 was changed or removed"; fi
  else
    if [[ -p "$2" ]]; then ok; else bad "the existing $1 was changed or removed"; fi
  fi
}
i1_refuses symlink-to-dev-null "${I1}/devnull" link
# A reader keeps the old code's blocking open from hanging this suite: it then
# succeeds, which is the bug. The reader is stopped either way.
cat "${I1}/fifo" >/dev/null 2>&1 & reader=$!
i1_refuses fifo                "${I1}/fifo"    fifo
kill "${reader}" 2>/dev/null; wait "${reader}" 2>/dev/null
if [[ "$(entries "${I1}")" == "devnull fifo" ]]; then ok; else bad "I1: PARENT changed: [$(entries "${I1}")]"; fi

# F1: the variable is read back. A readonly one fails, and the path the helper
# created is removed first (D3, F3). A name with the helper's prefix is refused;
# a name that was a local before the prefix (out, here) now works.
for mode in dir file; do
  mkdir -p "${T}/ro-${mode}"
  out="$(bash -c '. "$1" || exit 9; readonly R=x; tmp_'"${mode}"' R "$2"; echo reached' _ "${HERE}/lib/tmp.sh" "${T}/ro-${mode}" 2>&1)"; rc=$?
  if [[ ${rc} -eq 2 && "${out}" == *"could not set R"* && "${out}" != *reached* && -z "$(entries "${T}/ro-${mode}")" ]]; then ok
  else bad "readonly variable, ${mode}: rc=${rc}, left [$(entries "${T}/ro-${mode}")]: ${out}"; fi
done
out="$(bash -c '. "$1" || exit 9; "$2" __tmp_path; echo reached' _ "${HERE}/lib/tmp.sh" "${TD}" 2>&1)"; rc=$?
if [[ ${rc} -eq 2 && "${out}" == *"own prefix"* ]]; then ok; else bad "a __tmp_ variable name is accepted (rc=${rc}): ${out}"; fi
for v in out here mode var parent; do
  if got="$(bash -c '. "$1" || exit 9; "$2" "$3"; [[ -d "${!3}" ]] && printf %s "${!3}"; rmdir "${!3}"' _ "${HERE}/lib/tmp.sh" "${TD}" "${v}")" && [[ "${got}" == /* ]]; then ok; else bad "variable named ${v} not set"; fi
done

# The current folder through a symlinked parent (Alexis, point 2): <real>/x as
# the current folder, the parent given through a symlink. It exists, so it is
# refused whatever spelling the temp command proposes.
refuses_cwd() { # name mode cwd parent printed want
  local b; b="$(stub "$1" "echo \"$5\"")"
  out="$(cd "$3" && PATH="${b}:${PATH}" bash -c '. "$1" || exit 9; tmp_'"$2"' V "$2"; echo "reached V=[${V}]"' _ "${HERE}/lib/tmp.sh" "$4" 2>&1)"; rc=$?
  if [[ ${rc} -eq 2 && "${out}" == *"$6"* && "${out}" != *reached* ]]; then ok; else bad "helper $2 accepts the current folder: $1 (rc=${rc}): ${out}"; fi
}
mkdir -p "${T}/real/x"; ln -s "${T}/real" "${T}/via"; RX="$(cd "${T}/real/x" && pwd -P)"
refuses_cwd cwd-resolved   dir "${T}/real/x" "${T}/via" "${RX}"     "already exists"
refuses_cwd cwd-via-link   dir "${T}/real/x" "${T}/via" "${T}/via/x" "is not directly in"
# The case that bit: macOS /tmp is a symlink to /private/tmp.
if [[ -d /private/tmp && "$(cd /tmp && pwd -P)" == /private/tmp ]]; then
  tmp_dir X /tmp
  trap 'rm -rf "${T}" "${X}"' EXIT
  refuses_cwd cwd-private-tmp      dir "${X}" /tmp "${X}"             "already exists"
  refuses_cwd cwd-private-tmp-file file "${X}" /tmp "${X}"            "already exists"
  refuses_cwd cwd-tmp-spelling     dir "${X}" /tmp "/tmp/${X##*/}"    "is not directly in"
fi

# Good paths: a new empty folder under the temp root; a new empty file in PARENT.
if out="$(bash -c '. "$1" || exit 9; "$2" D; [[ -d "${D}" && -z "$(find "${D}" -mindepth 1 -print -quit)" ]] && printf %s "${D}"; rmdir "${D}"' _ "${HERE}/lib/tmp.sh" "${TD}")" && [[ -n "${out}" ]]; then ok; else bad "the dir mode did not create a new empty folder"; fi
if out="$(bash -c '. "$1" || exit 9; "$3" F "$2"; [[ -f "${F}" && ! -s "${F}" && "${F%/*}" == "$2" ]] && printf %s "${F}"; rm -f "${F}"' _ "${HERE}/lib/tmp.sh" "${P}" "${TF}")" && [[ -n "${out}" ]]; then ok; else bad "the file mode did not create a new empty file in PARENT"; fi
if bash -c '. "$1" || exit 9; "$2" "bad name"' _ "${HERE}/lib/tmp.sh" "${TD}" >/dev/null 2>&1; [[ $? -eq 2 ]]; then ok; else bad "helper accepts a bad variable name"; fi

# D3: a failed manifest write leaves no temp file beside the manifest.
mkdir -p "${T}/m"; printf 'no frontmatter\n' >"${T}/m/manifest.md"
"${HERE}/manifest.sh" set "${T}/m/manifest.md" updated x >/dev/null 2>&1
if [[ "$(entries "${T}/m")" == manifest.md ]]; then ok; else bad "manifest.sh left a temp file: $(entries "${T}/m")"; fi

# ---- 2. every target, with a temp command that always fails
FAILB="$(stub fail 'echo "denied" >&2; exit 1')"
mkdir -p "${T}/cfg"; printf 'PUBLIC_ARTIFACT_DENY_FILE=%q\nFACTORY_AGENT_ACCOUNT=acme-bot\nFACTORY_COMMIT_IDENTITIES=12+acme-bot@users.noreply.github.com\nFACTORY_REPOS=( "o/r|%s|%s" )\n' "${T}/cfg/deny" "${T}/cfg/work" "${T}/cfg" >"${T}/cfg/config"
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
target "${S}/git-read-check.sh"        -- "${S}/git-read-check.sh"
target "${S}/assignee-check.sh"        -- "${S}/assignee-check.sh"
target "${S}/shellcheck-baseline.sh"   -- env FACTORY_SHELLCHECK=true "${S}/shellcheck-baseline.sh" check
target "${S}/manifest.sh"              -- "${S}/manifest.sh" set "${T}/m/ok.md" updated x
target "${S}/tracker-gh.sh"            -- "${S}/tracker-gh.sh" issue-state o/r 1
# shellcheck disable=SC2016  # the fixture script expands $1 itself
target "${S}/public-artifact-check.sh" -- bash -c 'echo x | "$1" -' _ "${S}/public-artifact-check.sh"
target "${S}/shared-drift-check.sh"    -- "${S}/shared-drift-check.sh"
mkdir -p "${T}/tcc"; : >"${T}/tcc/compose.yaml"; echo PROJECT_ID=x >"${T}/tc.env"
target "${S}/teardown-check.sh"        -- "${S}/teardown-check.sh" "${T}/tc.env" "${T}/tcc"
target "${S}/gate-check.sh"            -- "${S}/gate-check.sh" --repo "${HERE}/.." --out "${T}" --targets test HEAD
target "${S}/macos-native-status.sh" -- "${S}/macos-native-status.sh" --repo "${HERE}/.." o/r#1 1
# macos-native.sh refuses a system that isn't macOS first, so uname is a stand-in.
mkdir -p "${T}/mac"
# shellcheck disable=SC2016  # the stand-in expands $1 itself
printf '#!/bin/sh\n[ "$1" = -s ] && echo Darwin || echo arm64\n' >"${T}/mac/uname"; chmod +x "${T}/mac/uname"
# shellcheck disable=SC2016  # the inner shell expands them
target "${S}/macos-native.sh"          -- env FACTORY_TOOLS_CACHE="${T}/mac/cache" bash -c 'PATH="$2:${PATH}" exec "$1" go1.26.11 "$3" "$3"' _ "${S}/macos-native.sh" "${T}/mac" "$(printf '%064d' 0)"
for t in "${S}"/tests/*.test.sh; do
  case "${t##*/}" in tmp.test.sh|mktemp-check.test.sh) continue ;; esac
  grep -q -e "${MK}" -e 'lib/tmp.sh' "${t}" || continue
  target "${t}" -- bash "${t}"
done

# F5: exactly one target per migrated file: every tracked shell file that
# sources the helper, except this suite and mktemp-check's.
want="$(git -C "${HERE}/.." ls-files -- scripts | grep -v -e '^scripts/tests/tmp.test.sh$' -e '^scripts/tests/mktemp-check.test.sh$' \
  | while IFS= read -r f; do grep -qE '^\. "\$\{BASH_SOURCE%/\*\}/(\.\./)?lib/tmp\.sh" \|\| exit 2$' "${HERE}/../${f}" && echo "${f}"; done | wc -l | tr -d ' ')"
if [[ ${n} -eq ${want} ]]; then ok; else bad "ran ${n} targets; the migrated files are ${want} (27 at #68)"; fi

echo "tmp: ${pass} passed, ${fail} failed (${n} targets)"
[[ ${fail} -eq 0 ]]
