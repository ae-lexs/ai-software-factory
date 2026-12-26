#!/usr/bin/env bash
# Tests for scripts/repo-standards.sh (#76): the per-repo `standards:` block in
# factory.yaml, read through one awk reader that fails closed (D1, D2), and the
# branch name rendered from its pattern (Q2, D4). Also T5 (no fixed work/<N> in
# skills or stages) and T6 (the repo-standards skill has the required sections).
# Usage: scripts/tests/repo-standards.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
ROOT="$(cd "${HERE}/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
S="${HERE}/repo-standards.sh"

good() { # the two repos, each with a full block
  cat <<'YAML'
repos:
  acme/app:
    merge: pull-request
    standards:
      sources: [CONTRIBUTING.md, CLAUDE.md]
      branch: "{type}/{issue}-{slug}"   # Q2
      commit: conventional
      pr_template: .github/pull_request_template.md
      issue_template: templates/ticket.md
      red_commit: allowed-on-branch
      skills: [go]   # A1 (#149)
  acme/factory:
    merge: direct-push
    gate: [test, lint, scan]
    standards:
      sources: [standards/README.md]
      branch: "{type}/{issue}-{slug}"
      commit: conventional
      pr_template: templates/pr.md
      issue_template: templates/ticket.md
      red_commit: allowed-on-branch
      skills: [go, repo-standards]

automations:
YAML
}
skills() { good | sed "s|^      skills: \[go\].*|$1|"; } # good, with acme/app's skills line replaced
good >"${T}/good.yaml"
good | sed '/acme\/factory:/,$d' >"${T}/noblock.yaml"; printf '  acme/factory:\n    merge: direct-push\n' >>"${T}/noblock.yaml"
good | grep -v 'red_commit' >"${T}/nokey.yaml"
good | sed 's#^      pr_template: templates/pr.md#      pr_template: |\n        templates/pr.md#' >"${T}/multiline.yaml"
good | sed 's#^      commit: conventional$#      commit: \&c conventional#' >"${T}/anchor.yaml"
good | sed 's#^      issue_template: templates/ticket.md#      issue_template: *c#' >"${T}/alias.yaml"
good | sed 's#^      red_commit: allowed-on-branch#&\n      reviewers: [alexis]#' >"${T}/unknown.yaml"
# Review attempt 1, F2 and F3: duplicates and quoting are refused, not read past.
good | sed 's#^      red_commit: allowed-on-branch#&\n      branch: "evil/{slug}"#' >"${T}/dupkey.yaml"
good | sed 's#^      red_commit: allowed-on-branch#&\n    standards:\n      commit: other#' >"${T}/dupblock.yaml"
good | sed "s#^      branch: \"{type}/{issue}-{slug}\"   \# Q2#      branch: '{type}/{issue}-{slug}'#" >"${T}/squote.yaml"
good | sed 's#^      branch: "{type}/{issue}-{slug}"   \# Q2#      branch: "{type}/{issue}-{slug}" junk here#' >"${T}/trailing.yaml"
good | sed 's#^      commit: conventional$#      commit: "a\\"b"#' >"${T}/backslash.yaml"
# Review attempt 2, N1-N3 (attempt 3, Alexis's option (a)): inside the repo's
# entry only known lines are accepted; every other line is refused.
good | sed 's#^      red_commit: allowed-on-branch#&\n    standards: {branch: evil}#' >"${T}/n1map.yaml"
good | sed 's#^    merge: pull-request#&\n    standards: {}#' >"${T}/n1mapfirst.yaml"
good | sed 's#^    merge: pull-request#&\n    owner: someone#' >"${T}/n1key4.yaml"
good | sed 's#^    merge: pull-request#&\n      branch: "evil/{slug}"#' >"${T}/n1orphan.yaml"
good | sed 's#^      commit: conventional$#&\n        nested: x#' >"${T}/n1deep.yaml"
good | sed 's#^      commit: conventional$#&\n   odd: x#' >"${T}/n1odd.yaml"
good | sed 's#^      commit: conventional$#&\n\tcommit: x#' >"${T}/n1tab.yaml"
good | sed 's#^  acme/app:#  acme/app: {merge: pull-request}\n  acme/app2:#' >"${T}/n1flowrepo.yaml"
good | sed 's#^      red_commit: allowed-on-branch#&\n    standards:#' >"${T}/n2empty.yaml"
good | sed 's#^automations:#  "acme/app":\n    standards:\n      branch: "evil/{slug}"\n\n&#' >"${T}/n3quoted.yaml"
good | sed 's#^automations:#  acme/app:\n    merge: direct-push\n\n&#' >"${T}/n3plain.yaml"
# A1 (#149): the skills value is decoded by bin/factory; each bad one is refused.
skills '      skills: [go, nope]' >"${T}/skunknown.yaml"
skills '      skills:' >"${T}/skempty.yaml"
skills '      skills: []' >"${T}/skemptylist.yaml"
skills '      skills: go' >"${T}/skscalar.yaml"
skills '      skills: [../skills/go]' >"${T}/skpath.yaml"
skills '      skills: [go' >"${T}/skopen.yaml"
skills '      skills: \&s [go]' >"${T}/skanchor.yaml"
good | grep -v 'skills:' >"${T}/sknokey.yaml"
# Two clones of the reader: one with no bin/factory, one whose binary is older
# than the subcommand (it prints usage and exits 2). The binary is the tool the
# reader calls; the reader itself is the real one.
for c in nobin oldbin; do
  mkdir -p "${T}/${c}/scripts/lib" && cp "${S}" "${T}/${c}/scripts/" && cp "${HERE}/lib/tmp.sh" "${T}/${c}/scripts/lib/" || exit 2
done
mkdir -p "${T}/oldbin/bin" || exit 2
printf '#!/bin/sh\necho "usage: factory version" >&2\nexit 2\n' >"${T}/oldbin/bin/factory" || exit 2
chmod +x "${T}/oldbin/bin/factory" || exit 2

pass=0; fail=0
check() { # name want-exit want-stdout(or '' to skip) cmd...
  local name="$1" want="$2" wout="$3"; shift 3
  out="$("$@" 2>"${T}/err")"; rc=$?
  if [[ ${rc} -eq ${want} && ( -z "${wout}" || "${out}" == "${wout}" ) ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-64s want=%s got=%s\n' "${s}" "${name}" "${want}" "${rc}"
  [[ ${s} == PASS ]] || { printf '       out: %s\n' "${out}"; sed 's/^/       err: /' "${T}/err"; }
}
check_err() { # name pattern: the last command's stderr matches
  if grep -E -- "$2" "${T}/err" >/dev/null; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-64s\n' "${s}" "$1"
  [[ ${s} == PASS ]] || sed 's/^/       err: /' "${T}/err"
}
F=(--file "${T}/good.yaml")

# T1: each field, for both repos.
check "T1 app branch"          0 '{type}/{issue}-{slug}'               "${S}" "${F[@]}" acme/app branch
check "T1 app pr_template"     0 '.github/pull_request_template.md'    "${S}" "${F[@]}" acme/app pr_template
check "T1 app sources"         0 '[CONTRIBUTING.md, CLAUDE.md]'        "${S}" "${F[@]}" acme/app sources
check "T1 app red_commit"      0 'allowed-on-branch'                   "${S}" "${F[@]}" acme/app red_commit
check "T1 factory pr_template" 0 'templates/pr.md'                     "${S}" "${F[@]}" acme/factory pr_template
check "T1 factory commit"      0 'conventional'                        "${S}" "${F[@]}" acme/factory commit
check "T1 factory issue_template" 0 'templates/ticket.md'              "${S}" "${F[@]}" acme/factory issue_template
check "T1 a key that isn't a standards key: usage" 2 ''               "${S}" "${F[@]}" acme/app merge

# T2: fail closed, with the fix in the message (D1).
check "T2 repo with no block refuses"     1 '' "${S}" --file "${T}/noblock.yaml" acme/factory branch
check_err "T2 message shows how to add the block" 'standards:'
check "T2 repo not listed refuses"        1 '' "${S}" "${F[@]}" acme/other branch
check "T2 block missing a key refuses"    1 '' "${S}" --file "${T}/nokey.yaml" acme/app branch
check_err "T2 message names the missing key" 'red_commit'

# T2b: anything the reader doesn't recognise is refused (D2).
check "T2b multi-line value refuses"      1 '' "${S}" --file "${T}/multiline.yaml" acme/factory branch
check_err "T2b message names the key" 'pr_template'
check "T2b YAML anchor refuses"           1 '' "${S}" --file "${T}/anchor.yaml" acme/app branch
check "T2b YAML alias refuses"            1 '' "${S}" --file "${T}/alias.yaml" acme/app branch
check "T2b unknown key refuses"           1 '' "${S}" --file "${T}/unknown.yaml" acme/app branch
check_err "T2b message names the unknown key" 'reviewers'
check "F2 a key given twice refuses"       1 '' "${S}" --file "${T}/dupkey.yaml" acme/app branch
check_err "F2 message names the key" 'branch'
check "F2 a second standards: block refuses" 1 '' "${S}" --file "${T}/dupblock.yaml" acme/app commit
check "F3 a single-quoted value refuses"  1 '' "${S}" --file "${T}/squote.yaml" acme/app branch
check "F3 text after the closing quote refuses" 1 '' "${S}" --file "${T}/trailing.yaml" acme/app branch
check "F3 a backslash in a quoted value refuses" 1 '' "${S}" --file "${T}/backslash.yaml" acme/app commit
check "N1 a second standards: as a one-line map refuses" 1 '' "${S}" --file "${T}/n1map.yaml" acme/app branch
check_err "N1 message names the line" 'line [0-9]+'
check "N1 a one-line-map standards: before the block refuses" 1 '' "${S}" --file "${T}/n1mapfirst.yaml" acme/app branch
check "N1 an unknown 4-space key in the repo entry refuses" 1 '' "${S}" --file "${T}/n1key4.yaml" acme/app branch
check "N1 a 6-space key outside standards: refuses" 1 '' "${S}" --file "${T}/n1orphan.yaml" acme/app branch
check "N1 an 8-space line under standards: refuses" 1 '' "${S}" --file "${T}/n1deep.yaml" acme/app branch
check "N1 a 3-space line in the repo entry refuses" 1 '' "${S}" --file "${T}/n1odd.yaml" acme/app branch
check "N1 a tab-indented line in the repo entry refuses" 1 '' "${S}" --file "${T}/n1tab.yaml" acme/app branch
check "N1 the repo as a one-line map refuses" 1 '' "${S}" --file "${T}/n1flowrepo.yaml" acme/app branch
check "N1 the other repo's entry still reads" 0 'templates/pr.md' "${S}" --file "${T}/n1key4.yaml" acme/factory pr_template
check "N2 a second, empty standards: block refuses" 1 '' "${S}" --file "${T}/n2empty.yaml" acme/app commit
check_err "N2 message is the second-block one" 'second standards: block'
check "N3 the repo key again, in quotes, refuses" 1 '' "${S}" --file "${T}/n3quoted.yaml" acme/app branch
check "N3 the repo key again, plain, refuses" 1 '' "${S}" --file "${T}/n3plain.yaml" acme/app branch
check_err "N3 message says the repo is listed twice" 'listed twice'

# A1 (#149): the skills key, one name a line; a bad value prints nothing.
none() { # name: the last command printed nothing on stdout
  if [[ -z "${out}" ]]; then pass=$((pass+1)); echo "PASS $1"; else fail=$((fail+1)); echo "FAIL $1: ${out}"; fi
}
check "A1 skills: [go] reads back as go"   0 'go'                      "${S}" "${F[@]}" acme/app skills
check "A1 two skills, one a line"          0 $'go\nrepo-standards'     "${S}" "${F[@]}" acme/factory skills
check "A1 an unknown name refuses"         1 '' "${S}" --file "${T}/skunknown.yaml" acme/app skills
check_err "A1 message names the unknown skill" 'no skill "nope"'
none "A1 the known name beside it isn't printed"
check "A1 an empty value refuses"          1 '' "${S}" --file "${T}/skempty.yaml" acme/app skills
check_err "A1 message says it is empty" 'skills is empty'
check "A1 an empty list refuses"           1 '' "${S}" --file "${T}/skemptylist.yaml" acme/app skills
check_err "A1 message says the list is empty" 'skills is empty'
check "A1 a malformed value (no list) refuses" 1 '' "${S}" --file "${T}/skscalar.yaml" acme/app skills
check_err "A1 message says it is malformed" 'skills is malformed'
check "A1 a malformed name (a path) refuses" 1 '' "${S}" --file "${T}/skpath.yaml" acme/app skills
check_err "A1 message says the name is malformed" 'skills is malformed'
check "A1 a list that isn't closed refuses" 1 '' "${S}" --file "${T}/skopen.yaml" acme/app skills
check_err "A1 message says the file can't be read" "can't be read"
check "A1 an anchor before the list refuses" 1 '' "${S}" --file "${T}/skanchor.yaml" acme/app skills
check_err "A1 message says anchor" 'anchor or alias'
none "A1 the anchored list isn't printed"
check "A1 a block with no skills key refuses skills" 1 '' "${S}" --file "${T}/sknokey.yaml" acme/app skills
check_err "A1 message says there is no skills key" 'no skills key'
check "A1 a block with no skills key refuses every key" 1 '' "${S}" --file "${T}/sknokey.yaml" acme/app branch
check_err "A1 message names skills" "has no 'skills'"
check "A1 a repo with no block refuses skills" 1 '' "${S}" --file "${T}/noblock.yaml" acme/factory skills
check_err "A1 message says there is no block" 'no standards: block'
check "A1 no bin/factory refuses"          1 '' "${T}/nobin/scripts/repo-standards.sh" "${F[@]}" acme/app skills
check_err "A1 message says make install" 'make install'
check "A1 a binary older than the subcommand refuses" 1 '' "${T}/oldbin/scripts/repo-standards.sh" "${F[@]}" acme/app skills
check_err "A1 message says make install again" 'make install'
check "A1 the other keys need no binary"   0 'conventional'            "${T}/nobin/scripts/repo-standards.sh" "${F[@]}" acme/app commit

# T3: the branch name is rendered, not typed (Q2).
check "T3 RMP#84 example" 0 'feat/84-pull-request-template' "${S}" "${F[@]}" branch-name acme/app 84 feat "Pull request template"
check "T3 punctuation collapses to one hyphen" 0 'fix/7-session-check-subagent-route' "${S}" "${F[@]}" branch-name acme/factory 7 fix "Session check: --subagent route!"
check "T3 slug cut to 40 chars at a hyphen" 0 'docs/76-standards-adapter-the-target-repos' "${S}" "${F[@]}" branch-name acme/factory 76 docs "Standards adapter: the target repo's standards win, always"
check "F1 one long word is cut to 40 chars" 0 "feat/1-$(printf 'a%.0s' {1..40})" "${S}" "${F[@]}" branch-name acme/app 1 feat "$(printf 'a%.0s' {1..60})"
check "F1 a 45-char word then more is cut to 40" 0 "feat/1-$(printf 'b%.0s' {1..40})" "${S}" "${F[@]}" branch-name acme/app 1 feat "$(printf 'b%.0s' {1..45}) tail"
check "T3 a type that isn't lower-case letters refuses" 2 '' "${S}" "${F[@]}" branch-name acme/app 84 "Feat!" "x"
check "T3 a non-numeric issue refuses"    2 '' "${S}" "${F[@]}" branch-name acme/app 8a feat "x"
check "T3 a title with no letters or digits refuses" 2 '' "${S}" "${F[@]}" branch-name acme/app 84 feat "!!"

# The real factory.yaml declares both repos' blocks.
check "real factory.yaml: factory branch" 0 '{type}/{issue}-{slug}' "${S}" ae-lexs/ai-software-factory branch
check "real factory.yaml: RMP pr_template" 0 '.github/pull_request_template.md' "${S}" ae-lexs/realtime-messaging-platform pr_template
check "real factory.yaml: factory sources, CONTRIBUTING.md first (#77 review F2)" 0 '[CONTRIBUTING.md, standards/README.md]' "${S}" ae-lexs/ai-software-factory sources
check "real factory.yaml: factory skills (#149)" 0 'go' "${S}" ae-lexs/ai-software-factory skills
check "real factory.yaml: RMP skills, Go and Terraform (#149, #80)" 0 $'go\nterraform' "${S}" ae-lexs/realtime-messaging-platform skills
check "real factory.yaml: the fixture's skills, not a Go repo (#149)" 0 'repo-standards' "${S}" ae-lexs/factory-fixture skills

# T5: no fixed work/<N> branch left in skills or stages.
if git -C "${ROOT}" grep -n 'work/<N>' -- skills stages >"${T}/t5"; then fail=$((fail+1)); echo "FAIL T5 work/<N> in skills or stages"; sed 's/^/       /' "${T}/t5"; else pass=$((pass+1)); echo "PASS T5 no work/<N> in skills or stages"; fi

# T6: the skill is a process, not prose.
SK="${ROOT}/skills/repo-standards/SKILL.md"
for h in Overview "When to use" Process "Common rationalizations" "Red flags" Verification; do
  if [[ -r "${SK}" ]] && grep -E "^## ${h}\$" "${SK}" >/dev/null; then pass=$((pass+1)); echo "PASS T6 skill has ## ${h}"; else fail=$((fail+1)); echo "FAIL T6 skill has ## ${h}"; fi
done

echo "repo-standards: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
