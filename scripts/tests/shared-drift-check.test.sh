#!/usr/bin/env bash
# Tests for scripts/shared-drift-check.sh: a consuming repo's copy of a shared
# script must equal the factory source at the commit its header pins
# (factory#19). Fixture git repos; the source is read through
# SHARED_SOURCE_REPO, so no network. Usage: scripts/tests/shared-drift-check.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
T="$(mktemp -d)"; trap 'rm -rf "${T}"' EXIT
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

echo "shared-drift-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
