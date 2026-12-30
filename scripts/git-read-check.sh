#!/usr/bin/env bash
# A script or hook reads git's output in a form that neither a file's name nor
# a person's git settings can change (#295). git prints a name with a non-ASCII
# character, a quote or a tab in quotes, so a pattern on the name misses the
# file and a check passes on what it never read; `-z` prints it as it is.
# Settings such as color.ui, log.showSignature, status.showUntrackedFiles,
# diff.renames, diff.relative and diff.external change the rest.
#
# What each command must say, on its own command line:
#   ls-files, ls-tree        -z
#   grep, for names (-l, -L) -z --no-color
#   status                   --porcelain -z --untracked-files=<which>
#                            --ignore-submodules=none
#   diff, for names          -z --no-relative --ignore-submodules=none, and
#   (--name-only, --stat …)  --no-renames or -M
#   diff --quiet             --no-ext-diff --ignore-submodules=none
#   diff, for a patch        --no-ext-diff --no-textconv --no-color
#                            --no-relative --ignore-submodules=none
#                            --src-prefix= --dst-prefix= -U<n>, and
#                            --no-renames or -M
#   log                      --no-show-signature and --format, with --date= for
#                            %ad or %cd; for names or a patch (-p), as diff
#   show                     as log, and as a patch unless -s;
#                            `show <commit>:<path>` needs nothing
#   diff-tree, diff-index, diff-files, whatchanged, stash show: as diff, and for
#   names unless they say -p or --quiet
#
# Reads every tracked shell file (a sh or bash shebang, or a first line
# `# shellcheck shell=`) outside scripts/tests/. Comments are skipped, and a
# continued line is read with the next. A heuristic, with no baseline: it reads
# words and quotes on one line, so a message that says a command counts too
# (reword it).
# Not seen: a command name or an option held in a variable; a quote or `$(` left
# open at a line's end, before the command; an option that a later one undoes;
# settings that only order or group a diff (diff.orderFile, diff.algorithm);
# `core.excludesFile`, which hides files from status (gate-check.sh, which must
# see them, sets it); the Go code.
# Run by `make lint`. Exit 0: clean. Exit 1: findings, one `file:line: why`
# each. Exit 2: usage, the root is not a git work tree, or its files can't be
# listed.
#
# Usage: scripts/git-read-check.sh [--root DIR]
set -euo pipefail
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
if [[ $# -eq 2 && "$1" == --root ]]; then root="$2"; elif [[ $# -ne 0 ]]; then echo "usage: scripts/git-read-check.sh [--root DIR]" >&2; exit 2; fi
git -C "${root}" rev-parse --is-inside-work-tree >/dev/null 2>&1 \
  || { echo "git-read-check: ${root} is not a git work tree" >&2; exit 2; }
root="$(git -C "${root}" rev-parse --show-toplevel)"

work=""
tmp_dir work
trap 'rm -rf "${work}"' EXIT
git -C "${root}" ls-files -z >"${work}/files" || { echo "git-read-check: the files of ${root} can't be listed" >&2; exit 2; }

found=0
while IFS= read -r -d '' f; do
  [[ "${f}" != scripts/tests/* && -f "${root}/${f}" ]] || continue
  head -n 1 "${root}/${f}" | grep -qE '^#(!.*(/|env )(ba)?sh([[:space:]]|$)| shellcheck shell=)' || continue
  out="$(LC_ALL=C F="${f}" awk '
    # A shell word at p in the line s, into w: quotes gone, each $(…) or ${…} as "$".
    function skip_to(till,   c) {
      while (p <= n) {
        c = substr(s, p, 1)
        if (c == "\\") { p += 2; continue }
        if (c == till) { p++; return }
        if (c == SQ && till == ")") { p++; while (p <= n && substr(s, p, 1) != SQ) p++; p++; continue }
        if (c == "\"") { p++; quoted(); continue }
        if (c == "$" && substr(s, p + 1, 1) ~ /[({]/) { c = substr(s, p + 1, 1); p += 2; skip_to(c == "(" ? ")" : "}"); continue }
        if (c == "(" && till == ")") { p++; skip_to(")"); continue }
        p++
      }
    }
    function quoted(   c, t) {   # after an opening double quote; "\n" when it never closes
      t = ""
      while (p <= n) {
        c = substr(s, p, 1)
        if (c == "\\") { t = t substr(s, p + 1, 1); p += 2; continue }
        if (c == "\"") { p++; return t }
        if (c == "$" && substr(s, p + 1, 1) ~ /[({]/) { c = substr(s, p + 1, 1); p += 2; skip_to(c == "(" ? ")" : "}"); t = t "$"; continue }
        t = t c; p++
      }
      return "\n"
    }
    function word(   c, t, k) {
      w = ""
      while (substr(s, p, 1) ~ /^[ \t]$/) p++
      if (over || p > n || substr(s, p, 1) ~ /[|;&)`#]/) return 0
      while (p <= n) {
        c = substr(s, p, 1)
        if (c ~ /[ \t|;&)`]/) break
        if (c == "\\") { w = w substr(s, p + 1, 1); p += 2; continue }
        if (c == SQ) {
          k = index(substr(s, p + 1), SQ)
          if (!k) { over = 1; break }   # it closes a quote opened before git
          w = w substr(s, p + 1, k - 1); p += k + 1; continue
        }
        if (c == "\"") { p++; t = quoted(); if (t == "\n") { over = 1; break }; w = w t; continue }
        if (c == "$" && substr(s, p + 1, 1) ~ /[({]/) { c = substr(s, p + 1, 1); p += 2; skip_to(c == "(" ? ")" : "}"); w = w "$"; continue }
        if (c ~ /[<>]/) {
          p++; w = w c
          if (substr(s, p, 1) == "&") p++
          else if (substr(s, p, 1) == "(") { p++; skip_to(")") }
          continue
        }
        w = w c; p++
      }
      return 1
    }
    function has(re) { return opts ~ (" (" re ") ") }
    function need(re, what) { if (!has(re) && index(miss ",", what ",") == 0) miss = miss (miss == "" ? "" : ", ") what }
    function either() {
      need("--no-relative", "--no-relative"); need("--ignore-submodules=none", "--ignore-submodules=none")
      need("--no-renames|-M[0-9]*%?|--find-renames(=[^ ]*)?", "--no-renames or -M")
    }
    function names() { need("-z", "-z"); either() }
    function patch() {
      need("--no-ext-diff", "--no-ext-diff"); need("--no-textconv", "--no-textconv"); need("--no-color", "--no-color")
      either()
      need("--src-prefix=[^ ]*", "--src-prefix="); need("--dst-prefix=[^ ]*", "--dst-prefix=")
      need("-U[0-9]+|--unified=[0-9]+", "-U<n>")
    }
    function judge(cmd,   named, patched, quiet) {
      miss = ""
      named = has("--(name-only|name-status|numstat|raw|stat|compact-summary)(=[^ ]*)?")
      patched = has("-p|-u|--patch|-U[0-9]*|--unified(=[^ ]*)?|--cc")
      quiet = has("--quiet")
      if (cmd ~ /^ls-/) need("-[a-zA-Z]*z", "-z")
      else if (cmd == "grep") {
        if (!has("-[a-df-zA-Z]*[lL][a-zA-Z]*|--files-with(out)?-match(es)?|--name-only")) return
        need("-[a-df-zA-Z]*z[a-zA-Z]*|--null", "-z"); need("--no-color", "--no-color")
      } else if (cmd == "status") {
        need("--porcelain(=v[12])?", "--porcelain"); need("-z", "-z")
        need("--untracked-files=[a-z]+|-u(no|normal|all)", "--untracked-files=<which>")
        need("--ignore-submodules=none", "--ignore-submodules=none")
      } else if (cmd == "log" || cmd == "show" || cmd == "whatchanged") {
        if (cmd == "show" && first ~ /:/) return
        need("--no-show-signature", "--no-show-signature"); need("--(format|pretty)=[^ ]*", "--format")
        if (has("--(format|pretty)=[^ ]*%[ac]d[^ ]*")) need("--date=[^ ]+", "--date=")
        if (named || (cmd == "whatchanged" && !patched)) names()
        if (patched || (cmd == "show" && !named && !has("-s|--no-patch"))) patch()
      } else if (quiet) { need("--no-ext-diff", "--no-ext-diff"); need("--ignore-submodules=none", "--ignore-submodules=none") }
      else {
        if (named || (cmd != "diff" && !patched)) names()
        if (patched || (cmd == "diff" && !named)) patch()
      }
      if (miss != "") print ENVIRON["F"] ":" at ": git " cmd " without " miss
    }
    function scan(line,   from, cmd) {
      s = line; n = length(s); from = 1
      while (match(substr(s, from), /(^|[^A-Za-z0-9_.\/-]|\/bin\/)git[ \t]/)) {
        if (substr(s, 1, from + RSTART - 1) ~ (" #[^\"" SQ "]*$")) return
        from = from + RSTART + RLENGTH - 2; p = from; over = 0; cmd = ""
        while (word()) {
          if (w ~ /^(-[Cc]|--git-dir|--work-tree|--namespace|--config-env)$/) { word(); continue }
          if (w !~ /^-/) { cmd = w; break }
        }
        if (cmd == "stash") { word(); cmd = "stash " w }
        if (cmd !~ /^(diff|diff-tree|diff-index|diff-files|log|show|status|ls-files|ls-tree|grep|whatchanged|stash show)$/) continue
        opts = " "; first = ""
        while (word() && w != "--") {
          gsub(/[ \t]/, "_", w)
          if (w ~ /^-/) opts = opts w " "
          else if (first == "" && w !~ /[<>]/) first = w
        }
        judge(cmd)
      }
    }
    BEGIN { SQ = "\047" }
    part == "" && /^[ \t]*#/ { next }
    { if (part == "") at = NR
      if ($0 ~ /\\$/) { part = part substr($0, 1, length($0) - 1) " "; next }
      scan(part $0); part = "" }
    END { if (part != "") scan(part) }
  ' "${root}/${f}")"
  if [[ -n "${out}" ]]; then printf '%s\n' "${out}"; found=1; fi
done <"${work}/files"

if [[ ${found} -ne 0 ]]; then
  printf '%s\n' "git-read-check: FAILED. A file's name or a git setting can change what these read; scripts/git-read-check.sh says what each command needs (#295)" >&2
  exit 1
fi
echo "git-read-check: clean"
