#!/usr/bin/env bash
# After a teardown by hand: is anything that costs still there? (factory#280,
# docs/ADOPTING.md §9). For a repo whose main has no list commands, this is the
# only proof. It runs 13 gcloud lists in the repo's toolbox container, changes
# nothing, and prints one line for each, PASS or FAIL, with its name.
#
# Usage: scripts/teardown-check.sh SETTINGS CHECKOUT
#   SETTINGS   deploy/<owner>__<repo>.<environment>.env: KEY=VALUE lines, with
#              PROJECT_ID, and REGION when it isn't us-central1
#   CHECKOUT   the repo's checkout, with a compose file that has the service `toolbox`
#
# A check passes only when its list ran, exited 0, warned of nothing left out and
# showed no name (compute networks may show `default`, which costs nothing). A
# failure prints why, and the command's own messages under its line. The lists see SETTINGS, HOME, PATH and USER,
# and nothing else of your shell's; the project is the one in SETTINGS, not
# gcloud's active one. Use your own login: the read-only account can't list most.
#
# The last line is the result. Clean is "teardown-check: CLEAN, 13 of 13 passed",
# and nothing else is: a run that is cut ends in NOT CLEAN, or with no such line.
# Exit 0: clean. 1: not clean, or cut. 2: usage, or SETTINGS or CHECKOUT can't be used.
set -uo pipefail
# shellcheck source=scripts/lib/tmp.sh
. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2
die() { echo "teardown-check: $*" >&2; exit 2; }
[[ $# -eq 2 && "$1" != -* ]] || { sed -n '/^# Usage:/,/^# Exit/p' "$0" | sed 's/^# \{0,1\}//' >&2; exit 2; }

TOTAL=13; ran=0; passed=0; ended=0; errf=""
settings="$1"; checkout="$2"
unset CDPATH
[[ -f "${settings}" && -r "${settings}" ]] || die "the settings ${settings} can't be read"
[[ -n "${checkout}" ]] || die "the checkout is empty"
[[ "${settings}" == /* ]] || settings="${PWD}/${settings}"
cd -- "${checkout}" 2>/dev/null || die "the checkout ${checkout} isn't a folder"
[[ -f compose.yaml || -f compose.yml || -f docker-compose.yaml || -f docker-compose.yml ]] || die "the checkout ${checkout} has no compose file"

vars=(); ln=0
while IFS= read -r l || [[ -n "${l}" ]]; do
  ln=$((ln+1))
  [[ -n "${l}" && "${l}" != \#* ]] || continue
  [[ "${l}" =~ ^[A-Za-z_][A-Za-z0-9_]*= ]] || die "line ${ln} of ${settings} isn't KEY=VALUE"
  vars+=("${l}")
done <"${settings}"
value() { # KEY: its one value in the settings; empty when it isn't there
  local v="" n=0 x
  for x in ${vars[@]+"${vars[@]}"}; do [[ "${x}" == "$1="* ]] && { v="${x#*=}"; n=$((n+1)); }; done
  [[ ${n} -le 1 ]] || return 1
  printf '%s' "${v}"
}
project="$(value PROJECT_ID)" || die "${settings} names PROJECT_ID more than once"
region="$(value REGION)" || die "${settings} names REGION more than once"
note=""
if [[ -z "${region}" ]]; then
  for l in ${vars[@]+"${vars[@]}"}; do
    case "${l%%=*}" in *[Rr][Ee][Gg][Ii][Oo][Nn]*) die "${settings} has ${l%%=*} and no REGION; name the region as REGION" ;; esac
  done
  region=us-central1; note=" (the default: the settings have no REGION)"   # the pilot's deploy and teardown use it too
fi
[[ "${project}" =~ ^[a-z0-9.:-]+$ ]] || die "${settings} has no usable PROJECT_ID ($(printf '%q' "${project}"))"
[[ "${region}" =~ ^[a-z0-9-]+$ ]] || die "${settings} has no usable REGION ($(printf '%q' "${region}"))"

tmp_file errf
# Cut short (Ctrl-C, a closed terminal, an error here), it never ends as clean.
# shellcheck disable=SC2329  # the EXIT trap calls it
finish() {
  local rc=$?
  rm -f "${errf}"
  [[ ${ended} -eq 1 ]] && exit "${rc}"
  echo "teardown-check: NOT CLEAN, cut after ${ran} of ${TOTAL} checks"; exit 1
}
trap finish EXIT
trap 'exit 1' INT TERM HUP

# No here-strings below: bash 3.2 writes each to a temp file, and on a full disk the
# text would be lost and the check would pass. For the same reason the messages end
# with a mark, and a list whose mark is missing fails.
MARK="teardown-check: end of messages"
check() { # ALLOWED gcloud-args...
  local allowed="$1" out rc shown="" names="" why="" l warned=0 marked=0; shift
  # </dev/null: `docker compose run -T` reads standard input, so in a pasted block
  # it would take the lines after it (#276 N1).
  out="$(env -i HOME="${HOME:-}" PATH="${PATH}" USER="${USER:-}" ${vars[@]+"${vars[@]}"} \
    docker compose run --rm -T -e CLOUDSDK_CORE_PROJECT="${project}" -e CLOUDSDK_COMPUTE_ALLOW_PARTIAL_ERROR=false \
    -e CLOUDSDK_CORE_VERBOSITY=warning -e CLOUDSDK_CORE_USER_OUTPUT_ENABLED=true \
    toolbox gcloud "$@" --format='value(name)' 2>"${errf}" </dev/null)"; rc=$?
  printf '\n%s\n' "${MARK}" >>"${errf}" 2>/dev/null
  while IFS= read -r l; do
    [[ -z "${l//[[:space:]]/}" || "${l}" == "${allowed}" ]] || names+="${names:+, }${l}"
  done < <(printf '%s\n' "${out}")
  shopt -s nocasematch
  while IFS= read -r l; do
    [[ "${l}" == "${MARK}" ]] && { marked=1; break; }
    [[ -n "${l}" ]] && shown+="     ${l}"$'\n'
    # Compose's own lines name the checkout's folder; the notice about impersonation is no gap.
    [[ "${l}" =~ ^[[:space:]]*(container|network|volume|time=) || "${l}" =~ ^warning:.*service\ account\ impersonation ]] && continue
    [[ "${l}" =~ ^[[:space:]]*warning: || "${l}" =~ did\ not\ respond|incomplete|partial ]] && warned=1
  done <"${errf}"
  shopt -u nocasematch
  if [[ ${rc} -ne 0 ]]; then why="the list failed (exit ${rc}), so it says nothing${names:+ but it did show: ${names}}"
  elif [[ -n "${names}" ]]; then why="still there: ${names}"
  elif [[ ${marked} -ne 1 ]]; then why="its messages couldn't be kept (is the disk full?), so it says nothing"
  elif [[ ${warned} -ne 0 ]]; then why="the list may be incomplete"; fi
  ran=$((ran+1))
  if [[ -z "${why}" ]]; then passed=$((passed+1)); echo "PASS $*"; return; fi
  echo "FAIL $*: ${why}"
  printf '%s' "${shown}"
}

echo "teardown-check: project ${project}, region ${region}${note}"
check default compute networks list
check "" container clusters list
check "" managed-kafka clusters list --location="${region}"
check "" beta managed-kafka schema-registries list --location="${region}"
check "" redis instances list --region="${region}"
check "" firestore databases list
check "" compute instances list
check "" compute disks list
check "" compute forwarding-rules list
check "" compute addresses list
check "" compute routers list
check "" artifacts repositories list --location="${region}"
check "" secrets list
ended=1
if [[ ${ran} -eq ${TOTAL} && ${passed} -eq ${TOTAL} ]]; then echo "teardown-check: CLEAN, ${TOTAL} of ${TOTAL} passed"; exit 0; fi
echo "teardown-check: NOT CLEAN, ${passed} of ${TOTAL} passed"; exit 1
