# shellcheck shell=bash
# Temp paths for every factory script and suite (#68, standards/hooks-and-checks.md).
# The only file that may call mktemp (scripts/mktemp-check.sh).
#
#   . "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2      (../lib/tmp.sh from scripts/tests/)
#   tmp_dir  VAR [PARENT]   a new empty folder, resolved (pwd -P, so Docker can
#                           mount it); PARENT defaults to ${TMPDIR:-/tmp} and must
#                           be under it or under /tmp
#   tmp_file VAR [PARENT]   a new empty regular file; PARENT defaults to the temp
#                           root, and may be any existing folder (D3: manifest.sh
#                           writes beside the manifest, so its mv is a rename)
#
# Each sets VAR with printf -v and never prints the path: call it as a plain
# command, never inside $( ), backticks or a pipeline (Alexis, 2026-11-29, D1),
# and set the cleanup trap only after it returns. On any failure it prints
# "tmp: FAILED CLOSED. <why>" and runs exit 2, which ends a subshell too, so a
# caller under || or if never goes on with an empty or wrong path.
#
# Why: a failed mktemp nested in cd's arguments is discarded, cd "" succeeds,
# and no shell option catches it; the path became the current folder and the
# trap deleted the factory clone (2026-11-30).

_tmp_fail() { echo "tmp: FAILED CLOSED. $*" >&2; exit 2; }

_tmp_make() { # dir|file VAR [PARENT]
  local _t_mode="$1" _t_var="$2" _t_parent="${3:-}" _t_root _t_rparent _t_out _t_here
  [[ "${_t_var}" =~ ^[A-Za-z_][A-Za-z0-9_]*$ ]] || _tmp_fail "bad variable name '${_t_var}'"
  _t_root="${TMPDIR:-/tmp}"
  [[ -n "${_t_parent}" ]] || _t_parent="${_t_root}"
  [[ -d "${_t_parent}" ]] || _tmp_fail "parent '${_t_parent}' is not a folder"   # a symlinked parent (macOS /tmp) is resolved below
  _t_rparent="$(cd "${_t_parent}" && pwd -P)" || _tmp_fail "cannot resolve parent '${_t_parent}'"
  [[ "${_t_rparent}" == /* ]] || _tmp_fail "cannot resolve parent '${_t_parent}'"
  if [[ "${_t_mode}" == dir ]]; then
    local _t_r1 _t_r2; _t_r1="$(cd "${_t_root}" 2>/dev/null && pwd -P)" || _t_r1=""; _t_r2="$(cd /tmp && pwd -P)" || _t_r2=""
    [[ ( -n "${_t_r1}" && ( "${_t_rparent}" == "${_t_r1}" || "${_t_rparent}" == "${_t_r1}"/* ) ) \
       || ( -n "${_t_r2}" && ( "${_t_rparent}" == "${_t_r2}" || "${_t_rparent}" == "${_t_r2}"/* ) ) ]] \
      || _tmp_fail "parent '${_t_rparent}' is not under the temp root"
    _t_out="$(mktemp -d "${_t_rparent}/factory.XXXXXXXX")" || _tmp_fail "mktemp -d failed in '${_t_rparent}'"
  else
    _t_out="$(mktemp "${_t_rparent}/factory.XXXXXXXX")" || _tmp_fail "mktemp failed in '${_t_rparent}'"
  fi
  [[ -n "${_t_out}" && "${_t_out}" == /* ]]       || _tmp_fail "mktemp gave '${_t_out}', not an absolute path"
  [[ ! -L "${_t_out}" ]]                        || _tmp_fail "'${_t_out}' is a symlink"
  # Compare resolved paths on both sides (a symlinked parent: macOS /tmp is
  # /private/tmp). The parent is already resolved; resolve the result's own
  # folder, the current folder and $HOME the same way.
  local _t_rdir _t_rout _t_here _t_home
  _t_rdir="$(cd "${_t_out%/*}" 2>/dev/null && pwd -P)" || _tmp_fail "cannot resolve the folder of '${_t_out}'"
  [[ -n "${_t_rdir}" ]] || _tmp_fail "cannot resolve the folder of '${_t_out}'"
  _t_rout="${_t_rdir%/}/${_t_out##*/}"
  _t_here="$(pwd -P)" || _tmp_fail "cannot resolve the current folder"
  _t_home="$(cd "${HOME:-/}" 2>/dev/null && pwd -P)" || _t_home="${HOME:-/}"
  [[ "${_t_rdir}" == "${_t_rparent}" && "${_t_out%/*}" == "${_t_rparent}" ]] || _tmp_fail "'${_t_out}' is not directly in '${_t_rparent}'"
  [[ "${_t_rout}" != / && "${_t_rout}" != "${_t_home}" && "${_t_rout}" != "${_t_here}" ]] || _tmp_fail "mktemp gave '${_t_out}' (resolved '${_t_rout}'): the root, \$HOME or the current folder"
  if [[ "${_t_mode}" == dir ]]; then
    [[ -d "${_t_out}" ]] || _tmp_fail "'${_t_out}' is not a folder"
    [[ -z "$(ls -A "${_t_out}")" ]] || _tmp_fail "'${_t_out}' is not a new empty folder"
  else
    [[ -f "${_t_out}" ]] || _tmp_fail "'${_t_out}' is not a regular file"
    [[ ! -s "${_t_out}" ]] || _tmp_fail "'${_t_out}' is not a new empty file"
  fi
  printf -v "${_t_var}" '%s' "${_t_out}"
}

tmp_dir()  { [[ $# -ge 1 && $# -le 2 ]] || _tmp_fail "usage: tmp_dir VAR [PARENT]";  _tmp_make dir "$@"; }
tmp_file() { [[ $# -ge 1 && $# -le 2 ]] || _tmp_fail "usage: tmp_file VAR [PARENT]"; _tmp_make file "$@"; }
