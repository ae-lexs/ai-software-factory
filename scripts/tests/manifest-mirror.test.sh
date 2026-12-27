#!/usr/bin/env bash
# needs: docker
# Tests for factory#55: manifest.sh `set` quotes a value that is not a plain
# YAML scalar; `log` turns newlines into `<br>` and escapes `|`, and says "no
# ## Log table" only when there is none; advance, reopen and close-unfinished
# mirror the stage to the tracker themselves, only after the manifest write
# succeeds (D1 a), and stop at the first failure without relying on `set -e`;
# tracker-gh.sh refuses a write to an item another session owns, and its
# comment and edit-body operations run the public check first (D2 a).
# The tracker is stubbed through FACTORY_TRACKER (manifest.sh) and `gh` on
# PATH (tracker-gh.sh); neither script under test is stubbed.
# Usage: scripts/tests/manifest-mirror.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
MS="${HERE}/manifest.sh"
CHECK="${HERE}/artifact-check.sh"
pass=0; fail=0
result() { # ok name [detail]
  if [[ "$1" -eq 1 ]]; then pass=$((pass+1)); printf 'PASS %s\n' "$2"; else fail=$((fail+1)); printf 'FAIL %s %s\n' "$2" "${3:-}"; fi
}

# The tracker stub: records its arguments, exits with ${STUB}/rc (default 0).
mkdir -p "${T}/bin"
cat >"${T}/bin/tracker" <<'SH'
#!/usr/bin/env bash
echo "$*" >>"${STUB}/calls.log"
rc="$(cat "${STUB}/rc-$1-$3" 2>/dev/null || cat "${STUB}/rc-$1" 2>/dev/null || cat "${STUB}/rc" 2>/dev/null || echo 0)"
[[ "$1" == comment ]] && cp "$4" "${STUB}/body"
if [[ "$1" == close && -f "${STUB}/cut-log" ]]; then f="$(cat "${STUB}/cut-log")"; sed 's/^## Log/## Other/' "${f}" >"${f}.x"; mv "${f}.x" "${f}"; fi
[[ "${rc}" -eq 0 ]] && { [[ "$1" == set-stage ]] && echo "$4"; [[ "$1" == close ]] && echo CLOSED; }
[[ "${rc}" -eq 4 ]] && echo "tracker-gh: budget spent; nothing called (exit 4)" >&2
exit "${rc}"
SH
chmod +x "${T}/bin/tracker"
export FACTORY_TRACKER="${T}/bin/tracker"
fresh() { STUB="${T}/stub$1"; rm -rf "${STUB}"; mkdir -p "${STUB}"; : >"${STUB}/calls.log"; export STUB; }
calls() { grep -c . "${STUB}/calls.log" || true; }

mk() { # dir stage [owner]
  mkdir -p "$1"
  cat >"$1/manifest.md" <<EOF
---
type: manifest
schema_version: 1
id: 7
title: "fixture"
stage: $2
issue: https://github.com/acme/app/issues/7
pr: null
branch: null
repo: acme/app
owner: ${3:-null}
claimed_at: null
threat_class: mistakes
artifacts: []
stages:
  - name: $2
    entered: 2026-12-05T00:00:00Z
    left: null
    gate_evidence: null
updated: 2026-12-05T00:00:00Z
external_updated: 2026-12-05T00:00:00Z
---

# Work item 7

## Log

| When (UTC) | Stage | Change |
|---|---|---|
| 2026-12-05T00:00:00Z | $2 | created |
EOF
}

# ---- defect 1: set quotes a value holding ': ' -------------------------------
mk "${T}/w1/7" spec
"${MS}" set "${T}/w1/7/manifest.md" title "a: b" >/dev/null 2>&1
"${CHECK}" --require-type "${T}/w1/7/manifest.md" >/dev/null 2>&1; result $(( $? == 0 )) "set title 'a: b': the manifest still validates"
result $(( $("${MS}" get "${T}/w1/7/manifest.md" title | grep -cx 'a: b') == 1 )) "get title returns 'a: b'"
"${MS}" set "${T}/w1/7/manifest.md" appetite '"1 day"' >/dev/null 2>&1
result $(( $(grep -cx 'appetite: "1 day"' "${T}/w1/7/manifest.md") == 1 )) "an already quoted value is written as given"
# Review F1: a value that starts and ends with a quote but is not one quoted
# scalar goes through yaml_scalar, so the manifest stays valid YAML.
for v in '"Foo" vs "Bar"' '"a": "b"' "'it' and 'that'"; do
  mk "${T}/w1q/7" spec
  "${MS}" set "${T}/w1q/7/manifest.md" title "${v}" >/dev/null 2>&1; rc=$?
  "${CHECK}" --require-type "${T}/w1q/7/manifest.md" >/dev/null 2>&1; result $(( rc == 0 && $? == 0 )) "set title ${v}: the manifest still validates" "rc=${rc}"
  rm -rf "${T}/w1q"
done
mk "${T}/w1q/7" spec
"${MS}" set "${T}/w1q/7/manifest.md" title "'it''s'" >/dev/null 2>&1
result $(( $(grep -cx "title: 'it''s'" "${T}/w1q/7/manifest.md") == 1 )) "a well-formed single-quoted scalar is written as given"
rm -rf "${T}/w1q"
"${MS}" set "${T}/w1/7/manifest.md" branch fix/7-x >/dev/null 2>&1
result $(( $(grep -cx 'branch: fix/7-x' "${T}/w1/7/manifest.md") == 1 )) "a plain value is written as before"
# Review attempt 2 N1 (K1): set validates the manifest it wrote and refuses
# one that is not valid, restoring the file; a validator that can't run is a
# refusal too. A pre-quoted value with an escape YAML doesn't define (\d) was
# written unchanged with exit 0.
mk "${T}/n1/7" spec; cp "${T}/n1/7/manifest.md" "${T}/n1.before"
"${MS}" set "${T}/n1/7/manifest.md" title '"Fix \d in the regex"' >/dev/null 2>&1; rc=$?
cmp -s "${T}/n1.before" "${T}/n1/7/manifest.md"; same=$(( $? == 0 ))
result $(( rc != 0 && same == 1 )) "set title with an undefined escape (\\d): refused, the file unchanged" "rc=${rc} same=${same}"
"${CHECK}" --require-type "${T}/n1/7/manifest.md" >/dev/null 2>&1; result $(( $? == 0 )) "after the refused set the manifest still validates"
ARTIFACT_SCHEMA_DIR="${T}/no-such-schemas" "${MS}" set "${T}/n1/7/manifest.md" branch fix/7-y >/dev/null 2>&1; rc=$?
cmp -s "${T}/n1.before" "${T}/n1/7/manifest.md"; same=$(( $? == 0 ))
result $(( rc != 0 && same == 1 )) "set when the validator can't run (schema dir missing): refused, the file unchanged" "rc=${rc} same=${same}"
"${MS}" set "${T}/n1/7/manifest.md" title '"a\tb"' >/dev/null 2>&1; rc=$?
result $(( rc == 0 && $(grep -cx 'title: "a\\tb"' "${T}/n1/7/manifest.md") == 1 )) "a pre-quoted value with a defined escape (\\t) still goes" "rc=${rc}"
rm -rf "${T}/n1" "${T}/n1.before"

# ---- defect 2: log text with newlines and '|' -------------------------------
mk "${T}/w2/7" spec
before="$(grep -c '^| 20' "${T}/w2/7/manifest.md")"
"${MS}" log "${T}/w2/7/manifest.md" spec "$(printf 'line one\nline two\r\nthree | four')" >/dev/null 2>&1; rc=$?
after="$(grep -c '^| 20' "${T}/w2/7/manifest.md")"
result $(( rc == 0 && after == before + 1 )) "two-line log text: exit 0, exactly one new row" "rc=${rc} rows ${before}->${after}"
row="$(grep '^| 20' "${T}/w2/7/manifest.md" | tail -n 1)"
if [[ "${row}" == *'line one<br>line two<br>three \| four |' ]]; then r=1; else r=0; fi; result "${r}" "newlines become <br>, '|' is escaped" "${row}"
"${MS}" log "${T}/w2/7/manifest.md" spec 'a back\slash \t stays' >/dev/null 2>&1
if [[ "$(grep '^| 20' "${T}/w2/7/manifest.md" | tail -n 1)" == *'a back\slash \t stays |' ]]; then r=1; else r=0; fi; result "${r}" "backslashes reach the row unchanged"
mkdir -p "${T}/w3/7"; printf -- '---\ntype: manifest\n---\n\n# no log here\n' >"${T}/w3/7/manifest.md"
out="$("${MS}" log "${T}/w3/7/manifest.md" spec "x" 2>&1)"; rc=$?
result $(( rc == 2 )) "a manifest with no Log table: exit 2" "rc=${rc}"
grep -q 'no ## Log table' <<<"${out}"; result $(( $? == 0 )) "and it says so" "${out}"

# ---- D1 a: advance, reopen, close-unfinished mirror themselves ---------------
fresh a; mk "${T}/m1/7" spec
out="$("${MS}" advance "${T}/m1/7/manifest.md" ev split "gate" 2>&1)"; rc=$?
result $(( rc == 0 )) "advance spec -> split: exit 0" "rc=${rc} ${out}"
result $(( $(grep -cx 'set-stage acme/app 7 split' "${STUB}/calls.log") == 1 )) "advance mirrored: set-stage acme/app 7 split" "$(cat "${STUB}/calls.log")"

fresh b; mk "${T}/m2/7" spec
"${MS}" advance "${T}/m2/7/manifest.md" "" split "gate" >/dev/null 2>&1; rc=$?
result $(( rc == 2 && $(calls) == 0 )) "a refused advance (no evidence): no tracker call" "rc=${rc} calls=$(calls)"
fresh b2; mk "${T}/m2b/7" spec
"${MS}" advance "${T}/m2b/7/manifest.md" ev execute "gate" >/dev/null 2>&1; rc=$?
result $(( rc == 2 && $(calls) == 0 )) "a refused advance (spec -> execute, no appetite): no tracker call" "rc=${rc} calls=$(calls)"

fresh c; mk "${T}/m3/7" spec; echo 4 >"${STUB}/rc"
out="$("${MS}" advance "${T}/m3/7/manifest.md" ev split "gate" 2>&1)"; rc=$?
result $(( rc == 4 )) "tracker exit 4: advance exits 4" "rc=${rc}"
grep -q '^stage: split$' "${T}/m3/7/manifest.md"; result $(( $? == 0 )) "tracker exit 4: the manifest is advanced"
grep -q 'mirror deferred' "${T}/m3/7/manifest.md"; result $(( $? == 0 )) "tracker exit 4: 'mirror deferred' logged"

fresh d; mk "${T}/m4/7" spec; echo 1 >"${STUB}/rc"
out="$("${MS}" advance "${T}/m4/7/manifest.md" ev split "gate" 2>&1)"; rc=$?
result $(( rc == 3 )) "tracker failure: advance exits 3 (manifest written, mirror failed)" "rc=${rc}"
grep -q 'mirror failed' "${T}/m4/7/manifest.md"; result $(( $? == 0 )) "tracker failure: 'mirror failed' logged"

fresh e; mk "${T}/m5/7" verify
"${MS}" advance "${T}/m5/7/manifest.md" ev "done" "verified" >/dev/null 2>&1; rc=$?
result $(( rc == 0 )) "advance verify -> done: exit 0" "rc=${rc}"
result $(( $(grep -cx 'set-stage acme/app 7 done' "${STUB}/calls.log") == 1 && $(grep -cx 'close acme/app 7 completed' "${STUB}/calls.log") == 1 )) "done: set-stage done, then close completed" "$(cat "${STUB}/calls.log")"
if [[ "$(head -n 1 "${STUB}/calls.log")" == "set-stage acme/app 7 done" ]]; then r=1; else r=0; fi; result "${r}" "set-stage runs before close"

# #11: the closing comment, appetite against actual, after the close.
grep -q '^comment acme/app 7 ' "${STUB}/calls.log"; result $(( $? == 0 )) "done: the closing comment goes on the issue" "$(cat "${STUB}/calls.log")"
if [[ "$(sed -n 3p "${STUB}/calls.log")" == "comment acme/app 7 "* && $(calls) -eq 3 ]]; then r=1; else r=0; fi; result "${r}" "after the close, and once: no pull request" "$(cat "${STUB}/calls.log")"
grep -q 'none was set.*not known' "${STUB}/body" 2>/dev/null; result $(( $? == 0 )) "it is the item's own text" "$(cat "${STUB}/body" 2>/dev/null)"
echo some-private-word >"${T}/deny11"; PUBLIC_ARTIFACT_DENY_FILE="${T}/deny11" "${HERE}/public-artifact-check.sh" "${STUB}/body" >/dev/null 2>&1; result $(( $? == 0 )) "it passes the public-artifact check"
fresh e2; mk "${T}/m5b/7" verify; "${MS}" set "${T}/m5b/7/manifest.md" pr https://github.com/acme/app/pull/12 >/dev/null
"${MS}" advance "${T}/m5b/7/manifest.md" ev "done" "verified" >/dev/null 2>&1; rc=$?
result $(( rc == 0 && $(grep -c '^comment acme/app 12 ' "${STUB}/calls.log") == 1 )) "with a pull request: the comment goes there too" "rc=${rc} $(cat "${STUB}/calls.log")"
fresh e3; mk "${T}/m5c/7" verify; echo 1 >"${STUB}/rc-comment"
out="$("${MS}" advance "${T}/m5c/7/manifest.md" ev "done" "verified" 2>&1)"; rc=$?
result $(( rc == 0 && $(grep -cx 'close acme/app 7 completed' "${STUB}/calls.log") == 1 )) "a comment that fails: the close stands, exit 0" "rc=${rc}"
grep -q 'closing comment not posted: issue (exit 1);.*appetite.sh post MANIFEST issue' "${T}/m5c/7/manifest.md" && grep -q 'appetite.sh post .* issue$' <<<"${out}"; result $(( $? == 0 )) "it is logged, and says what to run" "${out}"
"${CHECK}" --require-type "${T}/m5c/7/manifest.md" >/dev/null 2>&1; result $(( $? == 0 )) "the manifest still validates"
fresh e4; mk "${T}/m5d/7" verify; "${MS}" set "${T}/m5d/7/manifest.md" pr https://github.com/other/app/pull/12 >/dev/null
"${MS}" advance "${T}/m5d/7/manifest.md" ev "done" "verified" >/dev/null 2>&1; rc=$?
result $(( rc == 0 && $(grep -c '^comment' "${STUB}/calls.log") == 1 )) "a pull request of another repo: no comment there, the close stands" "rc=${rc} $(cat "${STUB}/calls.log")"
# Only the pull request's comment fails: the log names that one, and posting it leaves the issue alone.
fresh e5; mk "${T}/m5e/7" verify; "${MS}" set "${T}/m5e/7/manifest.md" pr https://github.com/acme/app/pull/12 >/dev/null; echo 1 >"${STUB}/rc-comment-12"
"${MS}" advance "${T}/m5e/7/manifest.md" ev "done" "verified" >/dev/null 2>&1; rc=$?
result $(( rc == 0 && $(grep -c 'closing comment not posted: pr (exit 1);.*post MANIFEST pr ' "${T}/m5e/7/manifest.md") == 1 )) "only the pull request's comment fails: the log names it alone" "rc=${rc}"
echo 0 >"${STUB}/rc-comment-12"; "${HERE}/appetite.sh" post "${T}/m5e/7/manifest.md" pr >/dev/null 2>&1; rc=$?
result $(( rc == 0 && $(grep -c '^comment acme/app 7 ' "${STUB}/calls.log") == 1 && $(grep -c '^comment acme/app 12 ' "${STUB}/calls.log") == 2 )) "posted again: there, and not on the issue" "rc=${rc} $(cat "${STUB}/calls.log")"
"${HERE}/appetite.sh" post "${T}/m5e/7/manifest.md" >/dev/null 2>&1; result $(( $? == 2 )) "post without where: usage"
# A mirror that is deferred or fails: the comment is owed, and the log says so.
for x in "set-stage 4 4" "close 4 4" "close 1 3"; do read -r step code want <<<"${x}"
  fresh "e6${step}${code}"; mk "${T}/m5f-${step}${code}/7" verify; echo "${code}" >"${STUB}/rc-${step}"
  out="$("${MS}" advance "${T}/m5f-${step}${code}/7/manifest.md" ev "done" "verified" 2>&1)"; rc=$?
  result $(( rc == want && $(grep -c '^comment' "${STUB}/calls.log") == 0 )) "${step} exit ${code}: exit ${want}, no comment yet" "rc=${rc}"
  grep -q 'mirror .*closing comment.*appetite.sh post' "${T}/m5f-${step}${code}/7/manifest.md" && grep -q 'closing comment.*appetite.sh post' <<<"${out}"; result $(( $? == 0 )) "${step} exit ${code}: the owed comment is logged and told" "${out}"
done
fresh e7; mk "${T}/m5g/7" execute; echo 4 >"${STUB}/rc-set-stage"; "${MS}" advance "${T}/m5g/7/manifest.md" ev review "x" >/dev/null 2>&1
result $(( $(grep -c 'closing comment' "${T}/m5g/7/manifest.md") == 0 )) "a deferred mirror before done: no comment is owed"
# The log can't be written: the close's own exit code stands.
fresh e8; mk "${T}/m5h/7" verify; echo 1 >"${STUB}/rc-comment"; echo "${T}/m5h/7/manifest.md" >"${STUB}/cut-log"
out="$("${MS}" advance "${T}/m5h/7/manifest.md" ev "done" "verified" 2>&1)"; rc=$?
result $(( rc == 0 )) "a comment that fails and can't be logged: still exit 0" "rc=${rc} ${out}"
grep -q 'could not be logged' <<<"${out}"; result $(( $? == 0 )) "and it says so" "${out}"

fresh f; mk "${T}/m6/7" verify; echo 1 >"${STUB}/rc"
"${MS}" advance "${T}/m6/7/manifest.md" ev "done" "verified" >/dev/null 2>&1
result $(( $(grep -c '^close' "${STUB}/calls.log") == 0 )) "a failed set-stage: close is never called" "$(cat "${STUB}/calls.log")"

fresh g; mk "${T}/m7/7" review
"${MS}" reopen "${T}/m7/7/manifest.md" execute "finding I1" >/dev/null 2>&1; rc=$?
result $(( rc == 0 && $(grep -cx 'set-stage acme/app 7 execute' "${STUB}/calls.log") == 1 )) "reopen review -> execute mirrors set-stage execute" "rc=${rc} $(cat "${STUB}/calls.log")"
fresh g2; mk "${T}/m7b/7" spec
"${MS}" reopen "${T}/m7b/7/manifest.md" execute "x" >/dev/null 2>&1; rc=$?
result $(( rc == 2 && $(calls) == 0 )) "a refused reopen: no tracker call" "rc=${rc} calls=$(calls)"

fresh h; mk "${T}/m8/7" spec
"${MS}" close-unfinished "${T}/m8/7/manifest.md" wont-do https://github.com/acme/app/issues/7#issuecomment-1 "no" >/dev/null 2>&1; rc=$?
result $(( rc == 0 && $(grep -cx 'set-stage acme/app 7 done' "${STUB}/calls.log") == 1 && $(grep -cx 'close acme/app 7 not planned' "${STUB}/calls.log") == 1 )) "close-unfinished wont-do: set-stage done, close 'not planned'" "rc=${rc} $(cat "${STUB}/calls.log")"
fresh h2; mk "${T}/m8b/7" spec
"${MS}" close-unfinished "${T}/m8b/7/manifest.md" merged acme/app#3 "into #3" >/dev/null 2>&1
result $(( $(grep -cx 'close acme/app 7 duplicate' "${STUB}/calls.log") == 1 )) "close-unfinished merged: close duplicate" "$(cat "${STUB}/calls.log")"
result $(( $(grep -c '^comment' "${STUB}/calls.log") == 0 )) "closed without being built: no appetite comment" "$(cat "${STUB}/calls.log")"

# The close-item.sh checks, now in advance: an evidence file named in the work
# folder must be non-empty; a comment URL must be on this item's issue.
fresh i; mk "${T}/m9/7" verify; : >"${T}/m9/7/run.log"
"${MS}" advance "${T}/m9/7/manifest.md" run.log "done" "x" >/dev/null 2>&1; rc=$?
result $(( rc == 2 && $(calls) == 0 )) "evidence file empty: refused, no tracker call" "rc=${rc}"
grep -q '^stage: verify$' "${T}/m9/7/manifest.md"; result $(( $? == 0 )) "evidence file empty: stage unchanged"
fresh j; mk "${T}/m10/7" verify
"${MS}" advance "${T}/m10/7/manifest.md" https://github.com/acme/app/issues/8#issuecomment-5 "done" "x" >/dev/null 2>&1; rc=$?
result $(( rc == 2 && $(calls) == 0 )) "comment URL on another issue: refused, no tracker call" "rc=${rc}"
fresh k; mk "${T}/m11/7" verify
"${MS}" advance "${T}/m11/7/manifest.md" https://github.com/acme/app/issues/7#issuecomment-5 "done" "x" >/dev/null 2>&1; rc=$?
result $(( rc == 0 )) "comment URL on this issue: accepted" "rc=${rc}"

# Not relying on set -e: a copy of the scripts with errexit removed refuses the same way.
NE="${T}/noerrexit"; mkdir -p "${NE}"
cp -R "${HERE}/../scripts" "${HERE}/../schemas" "${HERE}/../bin" "${NE}/"; cp "${HERE}/../factory.yaml" "${NE}/"
for s in "${NE}"/scripts/*.sh; do sed -i.bak 's/^set -euo pipefail$/set -uo pipefail/' "${s}"; rm -f "${s}.bak"; done
grep -q '^set -euo pipefail$' "${NE}/scripts/manifest.sh"; result $(( $? != 0 )) "the copy has no errexit"
fresh n1; mk "${T}/n1/7" spec
"${NE}/scripts/manifest.sh" advance "${T}/n1/7/manifest.md" "" split "gate" >/dev/null 2>&1; rc=$?
result $(( rc == 2 && $(calls) == 0 )) "no errexit: refused advance, no tracker call" "rc=${rc} calls=$(calls)"
fresh n2; mk "${T}/n2/7" verify; echo 1 >"${STUB}/rc"
"${NE}/scripts/manifest.sh" advance "${T}/n2/7/manifest.md" ev "done" "x" >/dev/null 2>&1; rc=$?
result $(( rc == 3 && $(grep -c '^close' "${STUB}/calls.log") == 0 )) "no errexit: failed set-stage, close never called, exit 3" "rc=${rc} $(cat "${STUB}/calls.log")"
fresh n3; mk "${T}/n3/7" verify; : >"${T}/n3/7/run.log"
"${NE}/scripts/manifest.sh" advance "${T}/n3/7/manifest.md" run.log "done" "x" >/dev/null 2>&1; rc=$?
result $(( rc == 2 && $(calls) == 0 )) "no errexit: empty evidence refused, no tracker call" "rc=${rc}"
# Review F2 (K3): a failed manifest write stops before the mirror, without
# errexit. A shim on PATH makes the Nth call of `mv` (or `cp`) fail and runs
# the real tool otherwise, for manifest.sh only: each write step in turn.
for tc in mv:1 mv:2 mv:3 cp:1; do
  tool="${tc%%:*}"; nth="${tc##*:}"; real="$(command -v "${tool}")"
  SH="${T}/shim-${tool}-${nth}"; mkdir -p "${SH}"; : >"${SH}/count"
  cat >"${SH}/${tool}" <<SHIM
#!/usr/bin/env bash
echo x >>"${SH}/count"
if [[ \$(grep -c . "${SH}/count") -eq ${nth} ]]; then echo "shim: ${tool} call ${nth} fails" >&2; exit 1; fi
exec "${real}" "\$@"
SHIM
  chmod +x "${SH}/${tool}"
  fresh "f2${tool}${nth}"; mk "${T}/f2${tool}${nth}/7" spec
  PATH="${SH}:${PATH}" "${NE}/scripts/manifest.sh" advance "${T}/f2${tool}${nth}/7/manifest.md" ev split "gate" >/dev/null 2>&1; rc=$?
  st="$("${MS}" get "${T}/f2${tool}${nth}/7/manifest.md" stage)"
  result $(( rc != 0 && $(calls) == 0 )) "no errexit: ${tool} call ${nth} fails: advance refused, no tracker call" "rc=${rc} calls=$(calls)"
  result $(( $(grep -cx spec <<<"${st}") == 1 )) "no errexit: ${tool} call ${nth} fails: stage stays spec" "stage=${st}"
done

# ---- D2 a: tracker-gh.sh owner check; comment and edit-body ------------------
unset FACTORY_TRACKER
B="${T}/gh"; mkdir -p "${B}/bin"
cat >"${B}/bin/gh" <<'SH'
#!/usr/bin/env bash
echo "$*" >>"${STUB}/calls.log"
case "$1 $2" in
  "issue comment") echo "https://github.com/acme/app/issues/7#issuecomment-99" ;;
  "issue edit") echo "https://github.com/acme/app/issues/7" ;;
  "issue close") : ;;
  "issue view") echo CLOSED ;;
  *) echo "stub: unexpected gh $*" >&2; exit 9 ;;
esac
SH
chmod +x "${B}/bin/gh"
W="${T}/work"; mk "${W}/7" execute other-session
printf 'FACTORY_REPOS=( "acme/app|%s|%s" )\n' "${W}" "${T}" >"${T}/cfg"
deny="${T}/deny.txt"; printf 'private-vault-name\n' >"${deny}"
G() { PATH="${B}/bin:${PATH}" FACTORY_CONFIG="${T}/cfg" FACTORY_SESSION_ID=sess-me TRACKER_CACHE_DIR="${T}/cache" PUBLIC_ARTIFACT_DENY_FILE="${deny}" "${HERE}/tracker-gh.sh" "$@"; }
printf 'A clean comment.\n' >"${T}/clean.md"
printf 'See [[private-vault-name]].\n' >"${T}/dirty.md"

fresh o1; out="$(G comment acme/app 7 "${T}/clean.md" 2>&1)"; rc=$?
result $(( rc == 1 && $(calls) == 0 )) "comment on an item another session owns: refused, gh not called" "rc=${rc} ${out}"
grep -q 'other-session' <<<"${out}"; result $(( $? == 0 )) "the refusal names the holder" "${out}"
fresh o2; G close acme/app 7 >/dev/null 2>&1; rc=$?
result $(( rc == 1 && $(calls) == 0 )) "close of an item another session owns: refused" "rc=${rc}"
fresh o3; G set-stage acme/app 7 review >/dev/null 2>&1; rc=$?
result $(( rc == 1 && $(calls) == 0 )) "set-stage of an item another session owns: refused" "rc=${rc}"
fresh o4; G edit-body acme/app 7 "${T}/clean.md" >/dev/null 2>&1; rc=$?
result $(( rc == 1 && $(calls) == 0 )) "edit-body of an item another session owns: refused" "rc=${rc}"

"${MS}" set "${W}/7/manifest.md" owner sess-me >/dev/null
fresh o5; out="$(G comment acme/app 7 "${T}/clean.md" 2>&1)"; rc=$?
result $(( rc == 0 && $(grep -c '^issue comment 7 --repo acme/app' "${STUB}/calls.log") == 1 )) "own session: comment posted" "rc=${rc} ${out} $(cat "${STUB}/calls.log")"
grep -q 'issuecomment-99' <<<"${out}"; result $(( $? == 0 )) "comment prints the comment URL" "${out}"
fresh o6; G comment acme/app 7 "${T}/dirty.md" >/dev/null 2>&1; rc=$?
result $(( rc == 1 && $(calls) == 0 )) "a comment failing the public check: refused, gh not called" "rc=${rc}"
fresh o7; G edit-body acme/app 7 "${T}/dirty.md" >/dev/null 2>&1; rc=$?
result $(( rc == 1 && $(calls) == 0 )) "an issue body failing the public check: refused" "rc=${rc}"
fresh o8; G edit-body acme/app 7 "${T}/clean.md" >/dev/null 2>&1; rc=$?
result $(( rc == 0 && $(grep -c '^issue edit 7 --repo acme/app' "${STUB}/calls.log") == 1 )) "own session: body edited" "rc=${rc} $(cat "${STUB}/calls.log")"
"${MS}" set "${W}/7/manifest.md" owner null >/dev/null
fresh o9; G close acme/app 7 >/dev/null 2>&1; rc=$?
result $(( rc == 0 )) "no owner: close goes" "rc=${rc}"
fresh o10; G comment acme/app 8 "${T}/clean.md" >/dev/null 2>&1; rc=$?
result $(( rc == 0 )) "no manifest for the item: comment goes" "rc=${rc}"
# Review F3 (K1): the owner can't be checked when the config can't be read;
# that refuses, nothing sent. A repo the config doesn't list (locate exit 1) goes.
fresh o11; out="$(PATH="${B}/bin:${PATH}" FACTORY_CONFIG="${T}/no-such-config" FACTORY_SESSION_ID=sess-me TRACKER_CACHE_DIR="${T}/cache" PUBLIC_ARTIFACT_DENY_FILE="${deny}" "${HERE}/tracker-gh.sh" comment acme/app 7 "${T}/clean.md" 2>&1)"; rc=$?
result $(( rc == 1 && $(calls) == 0 )) "config missing: comment refused, gh not called" "rc=${rc} ${out}"
grep -q 'cannot check the owner' <<<"${out}"; result $(( $? == 0 )) "the refusal says the owner could not be checked" "${out}"
fresh o12; PATH="${B}/bin:${PATH}" FACTORY_CONFIG="${T}/no-such-config" FACTORY_SESSION_ID=sess-me TRACKER_CACHE_DIR="${T}/cache" "${HERE}/tracker-gh.sh" close acme/app 7 >/dev/null 2>&1; rc=$?
result $(( rc == 1 && $(calls) == 0 )) "config missing: close refused, gh not called" "rc=${rc}"
fresh o13; G comment acme/other 7 "${T}/clean.md" >/dev/null 2>&1; rc=$?
result $(( rc == 0 )) "a repo the config does not list: comment goes" "rc=${rc}"
# Review attempt 2 N2 (K1): "no manifest yet" only when the work root exists,
# is a directory and can be read. A root that is missing, a file or unreadable
# means the owner can't be checked: refused, nothing sent.
GR() { # root, then tracker-gh arguments
  local root="$1"; shift
  printf 'FACTORY_REPOS=( "acme/app|%s|%s" )\n' "${root}" "${T}" >"${T}/cfg-n2"
  PATH="${B}/bin:${PATH}" FACTORY_CONFIG="${T}/cfg-n2" FACTORY_SESSION_ID=sess-me TRACKER_CACHE_DIR="${T}/cache" PUBLIC_ARTIFACT_DENY_FILE="${deny}" "${HERE}/tracker-gh.sh" "$@"
}
printf 'not a directory\n' >"${T}/root-file"
mkdir -p "${T}/root-unreadable/7"; chmod 000 "${T}/root-unreadable"
for c in "missing:${T}/no-such-root" "a file:${T}/root-file" "unreadable:${T}/root-unreadable"; do
  name="${c%%:*}"; root="${c#*:}"
  if [[ "${name}" == unreadable && -r "${root}" ]]; then result 1 "work root unreadable: skipped (running as root)"; continue; fi
  fresh "n2c${name// /}"; out="$(GR "${root}" comment acme/app 7 "${T}/clean.md" 2>&1)"; rc=$?
  result $(( rc == 1 && $(calls) == 0 )) "work root ${name}: comment refused, gh not called" "rc=${rc} ${out}"
  grep -q 'cannot check the owner' <<<"${out}"; result $(( $? == 0 )) "work root ${name}: the refusal says the owner could not be checked" "${out}"
  fresh "n2x${name// /}"; GR "${root}" close acme/app 7 >/dev/null 2>&1; rc=$?
  result $(( rc == 1 && $(calls) == 0 )) "work root ${name}: close refused, gh not called" "rc=${rc}"
done
chmod 700 "${T}/root-unreadable"

echo "manifest-mirror: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
