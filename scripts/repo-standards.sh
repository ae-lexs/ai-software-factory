#!/usr/bin/env bash
# The standards adapter's reader (#76): a repo's `standards:` block in
# factory.yaml, one field at a time, and the branch name rendered from it.
# Stages read a target repo's conventions only through this script, never from
# fixed text in a contract, a skill or a script (Q1).
#
# Usage:
#   scripts/repo-standards.sh [--file F] OWNER/REPO KEY
#       KEY: sources | branch | commit | pr_template | issue_template | red_commit
#   scripts/repo-standards.sh [--file F] branch-name OWNER/REPO N TYPE TITLE
#       renders `branch`: {type} = TYPE, {issue} = N, {slug} from TITLE
#       (lower case, apostrophes dropped, every other run of non-alphanumerics
#       one hyphen, at most 40 characters, cut back to a hyphen)
#
# The block (D1): every key above, each a one-line value; `gate` and `merge`
# stay one level up, read by gate-check.sh and manifest.sh. The reader fails
# closed (D2): a repo with no block, a missing key, an unknown key, a
# multi-line value (an empty value or a | or > block) or a YAML anchor or alias
# is a refusal that names the key, exit 1. Comments after a value are dropped;
# a value in double quotes loses its quotes; single quotes, a backslash, or
# anything after the closing quote but a comment is refused, as is a key given
# twice or a second block. Usage errors exit 2.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
FILE="${HERE}/../factory.yaml"
KEYS="sources branch commit pr_template issue_template red_commit"

usage() { echo "usage: $0 [--file F] OWNER/REPO KEY | [--file F] branch-name OWNER/REPO N TYPE TITLE" >&2; exit 2; }
die() { echo "repo-standards: $*" >&2; exit 1; }

how_to_add() {
  cat >&2 <<EOF
repo-standards: add a standards: block under repos.$1 in factory.yaml, one-line values, every key:
    standards:
      sources: [CONTRIBUTING.md]
      branch: "{type}/{issue}-{slug}"
      commit: conventional
      pr_template: .github/pull_request_template.md
      issue_template: templates/ticket.md
      red_commit: allowed-on-branch
(docs/design/STANDARDS.md)
EOF
}

# Print "key<TAB>value" for every key of the repo's block, or "!reason<TAB>key"
# for a line the reader doesn't accept; "!noblock" when there is no block.
block() { # repo
  awk -v r="  $1:" '
    $0 == r { inrepo = 1; next }
    inrepo && /^ ? ?[^ ]/ && !/^[[:space:]]*#/ { inrepo = 0; instd = 0 }
    inrepo && /^    [^ ]/ { instd = ($0 ~ /^    standards:[[:space:]]*(#.*)?$/); if (instd) { if (found) print "!twice\tstandards"; found = 1 }; next }
    instd && /^[[:space:]]*(#.*)?$/ { next }
    instd && /^      [a-z_]+:/ {
      k = $0; sub(/^      /, "", k); sub(/:.*/, "", k)
      v = $0; sub(/^      [a-z_]+:[[:space:]]*/, "", v)
      if (v ~ /^\047/) { print "!quote\t" k; next }
      if (v ~ /^"/) {
        q = v; sub(/^"/, "", q)
        if (q !~ /"/) { print "!multiline\t" k; next }
        rest = q; sub(/^[^"]*"/, "", rest); sub(/"[^"]*$/, "", q)
        if (q ~ /[\\"]/ || rest !~ /^[[:space:]]*(#.*)?$/) { print "!quote\t" k; next }
        v = q; quoted = 1
      }
      else { sub(/[[:space:]]+#.*$/, "", v); sub(/[[:space:]]+$/, "", v); quoted = 0 }
      if (v == "" || (!quoted && v ~ /^[|>]/)) { print "!multiline\t" k; next }
      if (!quoted && v ~ /^[&*]/) { print "!anchor\t" k; next }
      print k "\t" v; next
    }
    instd { print "!multiline\t" $0 }
    END { if (!found) print "!noblock\t" }
  ' "${FILE}"
}

read_block() { # repo -> fills the vals file, refuses on anything unrecognised
  local repo="$1" k v seen=""
  block "${repo}" >"${T}/b"
  if grep -q '^!noblock' "${T}/b"; then how_to_add "${repo}"; die "${repo}: no standards: block in ${FILE##*/}"; fi
  while IFS=$'\t' read -r k v; do
    case "${k}" in
      '!multiline') die "${repo}: '${v}' has a multi-line value or a line the reader doesn't recognise (one-line values only)" ;;
      '!anchor') die "${repo}: '${v}' uses a YAML anchor or alias (one-line literal values only)" ;;
      '!quote') die "${repo}: '${v}' is quoted in a way the reader doesn't accept (double quotes only, no backslash, nothing after the closing quote but a comment)" ;;
      '!twice') die "${repo}: a second standards: block (one block per repo)" ;;
    esac
    [[ " ${KEYS} " == *" ${k} "* ]] || die "${repo}: unknown key '${k}' in standards: (known: ${KEYS})"
    [[ " ${seen} " != *" ${k} "* ]] || die "${repo}: '${k}' is given twice in standards:"
    seen="${seen} ${k}"
  done <"${T}/b"
  for k in ${KEYS}; do
    grep -q "^${k}"$'\t' "${T}/b" || { how_to_add "${repo}"; die "${repo}: standards: has no '${k}'"; }
  done
}

get() { awk -F'\t' -v k="$1" '$1 == k { sub(/^[^\t]*\t/, ""); print; exit }' "${T}/b"; }

slug() {
  local s
  s="$(printf '%s' "$1" | tr '[:upper:]' '[:lower:]' | tr -d "'" | sed -E 's/[^a-z0-9]+/-/g; s/^-+//; s/-+$//')"
  if [[ ${#s} -gt 40 ]]; then
    s="${s:0:41}"
    if [[ "${s}" == *- ]]; then s="${s%-}"; else s="${s%-*}"; fi
    s="${s:0:40}"; s="${s%-}"
  fi
  printf '%s' "${s}"
}

[[ "${1:-}" == --file ]] && { [[ $# -ge 2 ]] || usage; FILE="$2"; shift 2; }
[[ -r "${FILE}" ]] || die "cannot read ${FILE}"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${HERE}/lib/tmp.sh"
tmp_dir T
trap 'rm -rf "${T}"' EXIT

if [[ "${1:-}" == branch-name ]]; then
  [[ $# -eq 5 ]] || usage
  repo="$2"; n="$3"; type="$4"; title="$5"
  [[ "${n}" =~ ^[0-9]+$ ]] || { echo "repo-standards: issue '${n}' is not a number" >&2; exit 2; }
  [[ "${type}" =~ ^[a-z]+$ ]] || { echo "repo-standards: type '${type}' is not lower-case letters" >&2; exit 2; }
  s="$(slug "${title}")"
  [[ -n "${s}" ]] || { echo "repo-standards: title '${title}' has no letters or digits" >&2; exit 2; }
  read_block "${repo}"
  b="$(get branch)"; b="${b//\{type\}/${type}}"; b="${b//\{issue\}/${n}}"; b="${b//\{slug\}/${s}}"
  printf '%s\n' "${b}"
  exit 0
fi

[[ $# -eq 2 ]] || usage
[[ " ${KEYS} " == *" $2 "* ]] || usage
read_block "$1"
get "$2"
