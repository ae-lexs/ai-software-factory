#!/usr/bin/env bash
# Tests for scripts/shared-drift-check.sh: a consuming repo's copy of a shared
# script must equal the factory source at the commit its header pins
# (factory#19). Fixture git repos; the source is read through
# SHARED_SOURCE_REPO, so no network. Usage: scripts/tests/shared-drift-check.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=/dev/null  # scripts/lib/tmp.sh, a dynamic path (as in factory-config.sh)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2   # tmp_dir / tmp_file (#68)
tmp_dir T; trap 'rm -rf "${T}"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
g() { git -c user.name=t -c user.email=t@example.invalid -c init.defaultBranch=main "$@"; }

# The source: a script with a shebang and a file without one (like a PEP 723
# Python script), at two commits.
src="${T}/src"; g init -q "${src}"; mkdir -p "${src}/scripts"
printf '#!/usr/bin/env bash\n# a shared script\necho one\n' >"${src}/scripts/a.sh"
printf '# /// script\n# requires-python = ">=3.11"\n# ///\nprint("b")\n' >"${src}/scripts/b.py"
g -C "${src}" add -A; g -C "${src}" commit -qm c1; c1="$(g -C "${src}" rev-parse HEAD)"
printf '#!/usr/bin/env bash\n# a shared script\necho two\n' >"${src}/scripts/a.sh"
g -C "${src}" commit -qam c2; c2="$(g -C "${src}" rev-parse HEAD)"
export SHARED_SOURCE_REPO="${src}"

hdr() { printf '# shared-from: ae-lexs/ai-software-factory@%s %s\n' "$1" "$2"; }
copy() { # repo commit path -> writes the copy with its header in the right place
  local repo="$1" c="$2" p="$3" body; body="$(g -C "${src}" show "${c}:${p}")"; mkdir -p "$(dirname "${repo}/${p}")"
  if [[ "$(head -1 <<<"${body}")" == '#!'* ]]; then
    { head -1 <<<"${body}"; hdr "${c}" "${p}"; tail -n +2 <<<"${body}"; } >"${repo}/${p}"
  else
    { hdr "${c}" "${p}"; printf '%s\n' "${body}"; } >"${repo}/${p}"
  fi
}
consumer() { # name -> a fresh consumer repo with both copies pinned to c2
  local r="${T}/$1"; g init -q "${r}"; copy "${r}" "${c2}" scripts/a.sh; copy "${r}" "${c2}" scripts/b.py
  printf 'not shared\n' >"${r}/README"; g -C "${r}" add -A; g -C "${r}" commit -qm copies; echo "${r}"
}

pass=0; fail=0
check() { # name want-exit repo [want-substring]
  local out rc s
  out="$(cd "$3" && "${HERE}/shared-drift-check.sh" 2>&1)"; rc=$?
  if [[ ${rc} -eq $2 && ( -z "${4:-}" || "${out}" == *"$4"* ) ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-56s want=%s got=%s\n' "${s}" "$1" "$2" "${rc}"
  [[ ${s} == PASS ]] || sed 's/^/       /' <<<"${out}"
}

r="$(consumer ok)"
check "identical copies, header after shebang and on line 1: ok" 0 "${r}"

r="$(consumer drift)"; /usr/bin/sed -i.bak 's/echo two/echo tw0/' "${r}/scripts/a.sh"; rm -f "${r}/scripts/a.sh.bak"; g -C "${r}" commit -qam drift
check "one character changed: drift, file named" 1 "${r}" "scripts/a.sh"

r="$(consumer oldpin)"; copy "${r}" "${c1}" scripts/a.sh
/usr/bin/sed -i.bak "s/@${c1}/@${c2}/" "${r}/scripts/a.sh"; rm -f "${r}/scripts/a.sh.bak"; g -C "${r}" commit -qam oldpin
check "content of another commit than the pin: drift" 1 "${r}" "scripts/a.sh"

r="$(consumer short)"; /usr/bin/sed -i.bak "s/@${c2}/@${c2:0:7}/" "${r}/scripts/b.py"; rm -f "${r}/scripts/b.py.bak"; g -C "${r}" commit -qam short
check "header with a short commit: refuses" 2 "${r}" "scripts/b.py"

r="$(consumer nocommit)"; /usr/bin/sed -i.bak "s/@${c2}/@$(printf 'f%.0s' {1..40})/" "${r}/scripts/b.py"; rm -f "${r}/scripts/b.py.bak"; g -C "${r}" commit -qam nocommit
check "pinned commit not in the source: refuses" 2 "${r}"

r="$(consumer nopath)"; /usr/bin/sed -i.bak "s| scripts/b.py$| scripts/gone.py|" "${r}/scripts/b.py"; rm -f "${r}/scripts/b.py.bak"; g -C "${r}" commit -qam nopath
check "pinned path not in the source: refuses" 2 "${r}"

r="${T}/none"; g init -q "${r}"; printf 'x\n' >"${r}/README"; g -C "${r}" add -A; g -C "${r}" commit -qm none
check "no file carries a header: refuses (empty run is no pass)" 2 "${r}"

r="$(consumer named)"; /usr/bin/sed -i.bak 's/echo two/echo tw0/' "${r}/scripts/a.sh"; rm -f "${r}/scripts/a.sh.bak"; g -C "${r}" commit -qam drift
out="$(cd "${r}" && "${HERE}/shared-drift-check.sh" scripts/b.py 2>&1)"; rc=$?
if [[ ${rc} -eq 0 ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-56s want=0 got=%s\n' "${s}" "named file only: the other copy is not read" "${rc}"


# Review attempt 1 (factory#19).
# F1: the header must name the factory; any other repo could hold an edited copy.
r="$(consumer otherrepo)"; /usr/bin/sed -i.bak "s|ae-lexs/ai-software-factory@|someone/else@|" "${r}/scripts/b.py"; rm -f "${r}/scripts/b.py.bak"; g -C "${r}" commit -qam other
check "header naming another repo: refuses" 2 "${r}" "someone/else"
# F2: placement. Line 1 above a shebang loses the shebang; line 2 needs a shebang on line 1.
r="$(consumer above)"; { hdr "${c2}" scripts/a.sh; g -C "${src}" show "${c2}:scripts/a.sh"; } >"${r}/scripts/a.sh"; g -C "${r}" commit -qam above
check "header above the shebang: refuses" 2 "${r}" "scripts/a.sh"
r="$(consumer line2)"; { printf '# not a shebang\n'; hdr "${c2}" scripts/b.py; g -C "${src}" show "${c2}:scripts/b.py"; } >"${r}/scripts/b.py"; g -C "${r}" commit -qam line2
check "header on line 2 without a shebang: refuses" 2 "${r}" "scripts/b.py"
# F4: a pinned path that is a directory is not a source file.
r="$(consumer dirpath)"; /usr/bin/sed -i.bak "s| scripts/b.py$| scripts|" "${r}/scripts/b.py"; rm -f "${r}/scripts/b.py.bak"; g -C "${r}" commit -qam dirpath
check "pinned path is a directory: refuses" 2 "${r}"
# F6: a document quoting the header is not a copy; discovery runs from the top level.
r="$(consumer quoted)"; printf '# Notes\n\nCopies carry:\n\n# shared-from: ae-lexs/ai-software-factory@<commit> <path>\n' >"${r}/NOTES.md"; g -C "${r}" add -A; g -C "${r}" commit -qm notes
check "a doc quoting the header is ignored" 0 "${r}"
r="$(consumer subdir)"; /usr/bin/sed -i.bak 's/echo two/echo tw0/' "${r}/scripts/a.sh"; rm -f "${r}/scripts/a.sh.bak"; mkdir -p "${r}/docs"; printf 'x\n' >"${r}/docs/x"; g -C "${r}" add -A; g -C "${r}" commit -qam subdir
check "run from a subdirectory: still checks the whole repo" 1 "${r}/docs" "scripts/a.sh"
# F5: the production fetch (curl, stubbed as a tool on PATH) exiting 0 without
# writing the file is "cannot fetch" (2), not drift (1).
mkdir -p "${T}/bin"; printf '#!/usr/bin/env bash\nexit 0\n' >"${T}/bin/curl"; chmod +x "${T}/bin/curl"
r="$(consumer nofile)"
out="$(cd "${r}" && env -u SHARED_SOURCE_REPO PATH="${T}/bin:${PATH}" "${HERE}/shared-drift-check.sh" 2>&1)"; rc=$?
if [[ ${rc} -eq 2 ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-56s want=2 got=%s\n' "${s}" "fetch exits 0 but writes nothing: refuses" "${rc}"
[[ ${s} == PASS ]] || sed 's/^/       /' <<<"${out}"


# Review attempt 2 (factory#19). Production path through a curl stub (a tool on
# PATH; the check itself runs unchanged): the stub records the URL it is given
# and serves the source from the fixture repo.
cat >"${T}/bin/curl" <<'STUB'
#!/usr/bin/env bash
url=""; out=""
while [[ $# -gt 0 ]]; do case "$1" in -o) out="$2"; shift 2 ;; http*) url="$1"; shift ;; *) shift ;; esac; done
printf '%s\n' "${url}" >>"${CURL_LOG}"
rest="${url#https://raw.githubusercontent.com/ae-lexs/ai-software-factory/}"
[[ "${rest}" != "${url}" ]] || exit 22
git -C "${SHARED_FIXTURE_SRC}" cat-file blob "${rest%%/*}:${rest#*/}" >"${out}" 2>/dev/null || exit 22
STUB
chmod +x "${T}/bin/curl"
prod() { # repo -> output of the check through the stub; sets rc
  : >"${T}/curl.log"
  out="$(cd "$1" && env -u SHARED_SOURCE_REPO PATH="${T}/bin:${PATH}" CURL_LOG="${T}/curl.log" SHARED_FIXTURE_SRC="${src}" "${HERE}/shared-drift-check.sh" 2>&1)"; rc=$?
}
pcheck() { # name want-exit
  local s; if [[ ${rc} -eq $2 ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-56s want=%s got=%s\n' "${s}" "$1" "$2" "${rc}"
  [[ ${s} == PASS ]] || sed 's/^/       /' <<<"${out}"
}
r="$(consumer prod)"; prod "${r}"; pcheck "production fetch: identical copies ok" 0
if grep -qx "https://raw.githubusercontent.com/ae-lexs/ai-software-factory/${c2}/scripts/a.sh" "${T}/curl.log"; then pass=$((pass+1)); echo "PASS production fetch: the URL names the factory, pin and path"; else fail=$((fail+1)); echo "FAIL production fetch: the URL names the factory, pin and path"; sed 's/^/       /' "${T}/curl.log"; fi
# R2-1: '..' in the header path would let the URL leave the factory.
r="$(consumer dotdot)"; /usr/bin/sed -i.bak "s| scripts/a.sh$| ../../../evil/repo/abc/scripts/a.sh|" "${r}/scripts/a.sh"; rm -f "${r}/scripts/a.sh.bak"; g -C "${r}" commit -qam dotdot
prod "${r}"; pcheck "header path with '..': refuses before any fetch" 2
if [[ ! -s "${T}/curl.log" ]]; then pass=$((pass+1)); echo "PASS header path with '..': nothing fetched"; else fail=$((fail+1)); echo "FAIL header path with '..': nothing fetched"; sed 's/^/       /' "${T}/curl.log"; fi
r="$(consumer dot)"; /usr/bin/sed -i.bak "s| scripts/a.sh$| scripts/./a.sh|" "${r}/scripts/a.sh"; rm -f "${r}/scripts/a.sh.bak"; g -C "${r}" commit -qam dot
prod "${r}"; pcheck "header path with a '.' segment: refuses" 2
r="$(consumer pct)"; /usr/bin/sed -i.bak "s| scripts/a.sh$| scripts/%2e%2e/a.sh|" "${r}/scripts/a.sh"; rm -f "${r}/scripts/a.sh.bak"; g -C "${r}" commit -qam pct
prod "${r}"; pcheck "header path with '%': refuses" 2
# R2-2: git quotes non-ASCII paths; a copy there must still be checked.
r="$(consumer nonascii)"; mkdir -p "${r}/scripts/ñ"; cp "${r}/scripts/a.sh" "${r}/scripts/ñ/a.sh"; /usr/bin/sed -i.bak 's/echo two/echo tw0/' "${r}/scripts/ñ/a.sh"; rm -f "${r}/scripts/ñ/a.sh.bak"; g -C "${r}" add -A; g -C "${r}" commit -qm nonascii
check "drifted copy under a non-ASCII path: drift found" 1 "${r}" "a.sh"

# A dot-directory is a plain path (the pre-commit hook lives in .githooks/);
# only '.' and '..' segments are refused (attempt 3, found by the RMP run).
mkdir -p "${src}/.githooks"; printf '#!/usr/bin/env bash\necho hook\n' >"${src}/.githooks/pre-commit"; g -C "${src}" add -A; g -C "${src}" commit -qm c3; c3="$(g -C "${src}" rev-parse HEAD)"
r="${T}/dotdir"; g init -q "${r}"; mkdir -p "${r}/.githooks"; { printf '#!/usr/bin/env bash\n'; hdr "${c3}" .githooks/pre-commit; printf 'echo hook\n'; } >"${r}/.githooks/pre-commit"; g -C "${r}" add -A; g -C "${r}" commit -qm dotdir
check "path in a dot-directory (.githooks/): ok" 0 "${r}"

echo "shared-drift-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
