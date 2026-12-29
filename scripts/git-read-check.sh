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
#   status                   --porcelain -z --untracked-files=<which>
#   diff, for names          -z --no-relative, and --no-renames or -M
#   (--name-only, --name-status, --numstat, --raw)
#   diff --quiet             --no-ext-diff
#   diff, for a patch        --no-ext-diff --no-textconv --no-color
#                            --no-relative, and --no-renames or -M
#   log                      --no-show-signature and --format; for names, as diff
#   show                     as log; `show <commit>:<path>` needs nothing
#
# Reads every tracked shell file (a sh or bash shebang, or a first line
# `# shellcheck shell=`) outside scripts/tests/. Comment lines are skipped, and
# a continued line is read with the next. A heuristic, with no baseline: it
# looks for the command's words, so a message that says them counts too (reword
# it), and a command name or an option held in a variable isn't seen. The Go
# code isn't read.
# Run by `make lint`. Exit 0: clean. Exit 1: findings, one `file:line: why`
# each. Exit 2: usage, or the root is not a git work tree.
#
# Usage: scripts/git-read-check.sh [--root DIR]
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
if [[ $# -eq 2 && "$1" == --root ]]; then root="$2"; elif [[ $# -ne 0 ]]; then echo "usage: scripts/git-read-check.sh [--root DIR]" >&2; exit 2; fi
git -C "${root}" rev-parse --is-inside-work-tree >/dev/null 2>&1 \
  || { echo "git-read-check: ${root} is not a git work tree" >&2; exit 2; }
root="$(git -C "${root}" rev-parse --show-toplevel)"

found=0
while IFS= read -r -d '' f; do
  [[ "${f}" != scripts/tests/* && -f "${root}/${f}" ]] || continue
  head -n 1 "${root}/${f}" | grep -qE '^#(!.*(/|env )(ba)?sh([[:space:]]|$)| shellcheck shell=)' || continue
  out="$(LC_ALL=C F="${f}" awk '
    function has(re) { return opts ~ ("(^|[ \t])" re "([ \t]|$)") }
    function need(ok, what) { if (!ok) miss = miss (miss == "" ? "" : ", ") what }
    function names() {
      need(has("-z"), "-z"); need(has("--no-relative"), "--no-relative")
      need(has("(--no-renames|-M)"), "--no-renames or -M")
    }
    function judge(cmd) {
      miss = ""; named = has("--(name-only|name-status|numstat|raw)")
      if (cmd == "ls-files" || cmd == "ls-tree") need(has("-z"), "-z")
      else if (cmd == "status") {
        need(has("--porcelain(=v[12])?"), "--porcelain"); need(has("-z"), "-z")
        need(has("--untracked-files=[a-z]+"), "--untracked-files=<which>")
      } else if (cmd == "diff") {
        if (named) names()
        else {
          need(has("--no-ext-diff"), "--no-ext-diff")
          if (!has("--quiet")) {
            need(has("--no-textconv"), "--no-textconv"); need(has("--no-color"), "--no-color")
            need(has("--no-relative"), "--no-relative"); need(has("(--no-renames|-M)"), "--no-renames or -M")
          }
        }
      } else {
        if (cmd == "show" && opts ~ /^[ \t]*"?[^ \t-][^ \t]*:/) return
        need(has("--no-show-signature"), "--no-show-signature")
        need(opts ~ /(^|[ \t])--(format|pretty)=/, "--format")
        if (named) names()
      }
      if (miss != "") print ENVIRON["F"] ":" at ": git " cmd " without " miss
    }
    function scan(line,   rest, m, cmd, end) {
      rest = line
      while (match(rest, /(^|[^A-Za-z0-9_.\/-])git([ \t]+(-[Cc][ \t]+("[^"]*"|[^ \t]+)|--[a-z-]+(=[^ \t]+)?))*[ \t]+(diff|log|show|status|ls-files|ls-tree)([^A-Za-z0-9_:.\/=-]|$)/)) {
        m = substr(rest, RSTART, RLENGTH); rest = substr(rest, RSTART + RLENGTH - 1)
        match(m, /(diff|log|show|status|ls-files|ls-tree)[^A-Za-z0-9_-]?$/)
        cmd = substr(m, RSTART); sub(/[^A-Za-z0-9_-]$/, "", cmd)
        opts = rest
        # The options stand before the first pipe, list or closing bracket.
        if (match(opts, /[|;&)]/)) opts = substr(opts, 1, RSTART - 1)
        judge(cmd)
      }
    }
    part == "" && /^[ \t]*#/ { next }
    { if (part == "") at = NR
      if ($0 ~ /\\$/) { part = part substr($0, 1, length($0) - 1) " "; next }
      scan(part $0); part = "" }
    END { if (part != "") scan(part) }
  ' "${root}/${f}")"
  if [[ -n "${out}" ]]; then printf '%s\n' "${out}"; found=1; fi
done < <(git -C "${root}" ls-files -z)

if [[ ${found} -ne 0 ]]; then
  printf '%s\n' "git-read-check: FAILED. A file's name or a git setting can change what these read; scripts/git-read-check.sh says what each command needs (#295)" >&2
  exit 1
fi
echo "git-read-check: clean"
