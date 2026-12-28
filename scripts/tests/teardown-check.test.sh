#!/usr/bin/env bash
# Tests for #280: scripts/teardown-check.sh, with a stand-in `docker` that records
# each call and, like `docker compose run -T`, reads all of its standard input.
# Usage: scripts/tests/teardown-check.test.sh
set -uo pipefail
C="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)/teardown-check.sh"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
pass=0; fail=0
is() { if [[ "$2" == "$3" ]]; then pass=$((pass+1)); echo "PASS $1"; else fail=$((fail+1)); echo "FAIL $1 (got '$2', want '$3')"; fi; }
has() { if grep -qF -- "$3" <<<"$2"; then pass=$((pass+1)); echo "PASS $1"; else fail=$((fail+1)); echo "FAIL $1 (no '$3' in: $2)"; fi; }

mkdir -p "${T}/bin" "${T}/co" "${T}/home" "${T}/a b"; : >"${T}/co/docker-compose.yaml"
# The stand-in reads its answers from files, since the script clears the environment:
# on-<words of the list> holds `rc`, `out` and `err` for that list.
cat >"${T}/bin/docker" <<EOF
#!/bin/bash
cat >/dev/null
T="${T}"
EOF
cat >>"${T}/bin/docker" <<'EOF'
echo "$PWD|$*" >>"$T/calls"; env | sed 's/=.*//' | sort | tr '\n' ' ' >"$T/env"
a="$*"; k="${a#*gcloud }"; k="${k%% list*}"; k="${k// /-}"
echo " Container $(basename "$PWD")-toolbox-run Creating" >&2
echo 'time="2026-12-27T10:00:00Z" level=warning msg="The \"X\" variable is not set. Defaulting to a blank string."' >&2
[[ "$k" == compute-networks ]] && echo default
[[ -f "$T/on-$k/err" ]] && cat "$T/on-$k/err" >&2
[[ -f "$T/on-$k/out" ]] && cat "$T/on-$k/out"
[[ -f "$T/on-$k/wait" ]] && : >"$T/waiting" && sleep 1
[[ -f "$T/on-$k/rc" ]] && exit "$(cat "$T/on-$k/rc")"
exit 0
EOF
chmod +x "${T}/bin/docker"
export PATH="${T}/bin:${PATH}"
printf '# the pilot\nPROJECT_ID=my-proj\nREGION=europe-west1\nBILLING_ACCOUNT_ID=B-1\n' >"${T}/s.env"
run() { : >"${T}/calls"; out="$(HOME="${T}/home" "${C}" "$@" 2>&1)"; rc=$?; }
on() { mkdir -p "${T}/on-$1"; printf '%s\n' "$3" >"${T}/on-$1/$2"; }   # LIST rc|out|err|wait TEXT
off() { mv "${T}/on-$1" "${T}/was-$1-$((RANDOM))-${pass}"; }

NAMES='compute networks list
container clusters list
managed-kafka clusters list
beta managed-kafka schema-registries list
redis instances list
firestore databases list
compute instances list
compute disks list
compute forwarding-rules list
compute addresses list
compute routers list
artifacts repositories list
secrets list'

# ---- clean -------------------------------------------------------------------------
FOO=leak run "${T}/s.env" "${T}/co"
is "nothing left: exit 0" "${rc}" 0
is "nothing left: 13 PASS lines" "$(grep -c '^PASS ' <<<"${out}")" 13
is "nothing left: the last line" "$(tail -1 <<<"${out}")" "teardown-check: CLEAN, 13 of 13 passed"
while IFS= read -r n; do has "named: ${n}" "${out}" "PASS ${n}"; done <<<"${NAMES}"
is "13 calls" "$(wc -l <"${T}/calls" | tr -d ' ')" 13
is "every call names the project" "$(grep -c 'CLOUDSDK_CORE_PROJECT=my-proj ' "${T}/calls")" 13
is "every call refuses a partial compute list" "$(grep -c 'CLOUDSDK_COMPUTE_ALLOW_PARTIAL_ERROR=false ' "${T}/calls")" 13
is "the region is the settings'" "$(grep -c 'europe-west1' "${T}/calls")" 4
is "every call runs in the checkout" "$(grep -c "^$(cd "${T}/co" && pwd)|" "${T}/calls")" 13
is "only the settings, HOME, PATH and USER reach it" "$(tr ' ' '\n' <"${T}/env" | awk '!/^(BILLING_ACCOUNT_ID|HOME|PATH|USER|PROJECT_ID|REGION|PWD|SHLVL|_|OLDPWD|__CF_USER_TEXT_ENCODING)?$/' | tr '\n' ' ')" ""
has "it says which project and region" "${out}" "project my-proj, region europe-west1"
# No REGION: the pilot's default. A relative path and one with a space.
printf 'PROJECT_ID=my-proj' >"${T}/a b/r.env"; ( cd "${T}" && HOME="${T}/home" "${C}" "a b/r.env" co >"${T}/o" 2>&1 ); is "a relative path, no newline at the end: exit 0" "$?" 0
has "no REGION: us-central1" "$(cat "${T}/o")" "region us-central1"

# ---- each check fails by its name, and the others still run ------------------------
while IFS= read -r n; do
  k="${n% list}"; k="${k// /-}"
  on "${k}" out "left-over"; run "${T}/s.env" "${T}/co"
  is "${n}, one left: exit 1" "${rc}" 1
  is "${n}, one left: named, 12 others pass" "$(grep -c "^FAIL ${n}.*still there: left-over" <<<"${out}") $(grep -c '^PASS ' <<<"${out}")" "1 12"
  is "${n}, one left: the last line" "$(tail -1 <<<"${out}")" "teardown-check: NOT CLEAN, 12 of 13 passed"
  off "${k}"
done <<<"${NAMES}"
on secrets rc 1; on secrets err "ERROR: (gcloud.secrets.list) PERMISSION_DENIED"; run "${T}/s.env" "${T}/co"
is "a list that fails: exit 1" "${rc}" 1
has "a list that fails: by name" "${out}" "FAIL secrets list: the list failed (exit 1)"
has "a list that fails: its message" "${out}" "PERMISSION_DENIED"
off secrets
on container-clusters err "WARNING: The following zones did not respond: us-central1-a. List results may be incomplete."; run "${T}/s.env" "${T}/co"
is "a zone that didn't answer: exit 1" "${rc}" 1
has "a zone that didn't answer: by name" "${out}" "FAIL container clusters list: the list may be incomplete"
off container-clusters
on compute-disks out default; run "${T}/s.env" "${T}/co"; has "default is allowed for networks only" "${out}" "FAIL compute disks list: still there: default"; off compute-disks
on compute-networks out "vpc-dev"; run "${T}/s.env" "${T}/co"; has "a second network is left" "${out}" "still there: vpc-dev"; off compute-networks
mv "${T}/bin/docker" "${T}/docker.off"; printf '#!/bin/bash\nexit 127\n' >"${T}/bin/docker"; chmod +x "${T}/bin/docker"
run "${T}/s.env" "${T}/co"; is "docker fails: 13 FAIL lines, exit 1" "$(grep -c '^FAIL ' <<<"${out}") ${rc}" "13 1"
mv "${T}/docker.off" "${T}/bin/docker"

# Review 1 F1: a disk that is full, so the shell can't write a here-string's file. A
# file-size limit of 0 does the same; the output goes to a pipe.
on container-clusters out prod-cluster
o="$(HOME="${T}/home" bash -c 'trap "" XFSZ; ulimit -f 0; exec "$@"' _ "${C}" "${T}/s.env" "${T}/co" 2>&1 | cat)"
is "no temp file can be written: nothing says CLEAN" "$(grep -c ': CLEAN' <<<"${o}")" 0
off container-clusters
o="$(HOME="${T}/home" bash -c 'trap "" XFSZ; ulimit -f 0; exec "$@"' _ "${C}" "${T}/s.env" "${T}/co" 2>&1 | cat)"
is "no temp file can be written and nothing is left: still not CLEAN" "$(grep -c ': CLEAN' <<<"${o}")" 0
# F2: a region under another name isn't quietly the default.
printf 'PROJECT_ID=a\nregion=europe-west1\n' >"${T}/f2"; run "${T}/f2" "${T}/co"; is "region in lower case: exit 2" "${rc}" 2; has "region in lower case: says so" "${out}" "region"
printf 'PROJECT_ID=a\n' >"${T}/f2b"; run "${T}/f2b" "${T}/co"; has "no REGION: says it is the default" "${out}" "us-central1 (the default"
# F3: the person's own gcloud settings can't hide a warning or a name.
is "gcloud's messages and output are on" "$(grep -c 'CLOUDSDK_CORE_VERBOSITY=warning .*CLOUDSDK_CORE_USER_OUTPUT_ENABLED=true ' "${T}/calls")" 13
# F4: no false FAIL from a folder's name or from impersonation.
mkdir "${T}/partial-refunds"; : >"${T}/partial-refunds/compose.yml"; run "${T}/s.env" "${T}/partial-refunds"; is "a checkout named partial-refunds: clean" "${rc}" 0
on secrets err "WARNING: This command is using service account impersonation. All API calls will be executed as [x@y.iam.gserviceaccount.com]."; run "${T}/s.env" "${T}/co"; is "an impersonation notice: clean" "${rc}" 0; off secrets
# F5: the messages say what to put right.
on secrets rc 1; on secrets out half-listed; on secrets err "ERROR: (gcloud.secrets.list) the first line$(printf '\nx%.0s' 1 2 3 4 5 6 7 8)"; run "${T}/s.env" "${T}/co"
has "a long message: its first line is shown" "${out}" "the first line"
has "a list that fails after showing a name: the name is shown" "${out}" "half-listed"
off secrets
printf 'PROJECT_ID=a\n\nexport X=1\n' >"${T}/f5"; run "${T}/f5" "${T}/co"; has "a bad settings line: its number" "${out}" "line 3"
printf 'PROJECT_ID=a\r\n' >"${T}/f5b"; run "${T}/f5b" "${T}/co"; is "Windows line ends: exit 2" "${rc}" 2; has "Windows line ends: visible" "${out}" '\r'
# F6: a checkout it can't use.
mkdir "${T}/nocompose"; run "${T}/s.env" "${T}/nocompose"; is "no compose file: exit 2, no list" "${rc} $(wc -l <"${T}/calls" | tr -d ' ')" "2 0"
run "${T}/s.env" ""; is "an empty checkout: exit 2, no list" "${rc} $(wc -l <"${T}/calls" | tr -d ' ')" "2 0"
mkdir -p "${T}/else/co"; : >"${T}/else/co/compose.yml"; ( cd "${T}" && CDPATH="${T}/else" HOME="${T}/home" "${C}" s.env co >/dev/null 2>&1 ); is "CDPATH doesn't change the checkout" "$(tail -1 "${T}/calls" | grep -c "^$(cd "${T}/co" && pwd)|")" 1

# ---- cut short, it never reads as clean --------------------------------------------
on redis-instances wait 1; : >"${T}/calls"
HOME="${T}/home" "${C}" "${T}/s.env" "${T}/co" >"${T}/o" 2>&1 & p=$!
for _ in $(seq 100); do [[ -e "${T}/waiting" ]] && break; sleep 0.1; done
kill -TERM "${p}"; wait "${p}"; rc=$?; out="$(cat "${T}/o")"
is "stopped at the fifth list: exit 1" "${rc}" 1
is "stopped at the fifth list: no list after it" "$(wc -l <"${T}/calls" | tr -d ' ')" 5
has "stopped: the last line says so" "$(tail -1 <<<"${out}")" "NOT CLEAN, cut after"
off redis-instances

# ---- pasted: the lines after it still run, and all 13 checks do --------------------
# A shell that reads the block from its standard input is what a paste is, without
# the terminal's paste marks (#276 N1). bash here is macOS's 3.2.
printf '%s\n' "'${C}' '${T}/s.env' '${T}/co'" 'echo "the line after ran"' >"${T}/block"
for sh in "bash -s" "bash" "zsh -s"; do
  command -v "${sh%% *}" >/dev/null || { echo "SKIP ${sh}: not here"; continue; }
  # shellcheck disable=SC2086  # a command and its flag
  o="$(HOME="${T}/home" ${sh} <"${T}/block" 2>&1)"
  is "a block read by ${sh}: 13 results, then the next line" "$(grep -c '^PASS ' <<<"${o}") $(tail -1 <<<"${o}")" "13 the line after ran"
done

# ---- settings and checkout it can't use --------------------------------------------
bad() { run "$2" "${3:-${T}/co}"; is "$1: exit 2" "${rc}" 2; is "$1: no list ran" "$(wc -l <"${T}/calls" | tr -d ' ')" 0; is "$1: nothing says clean" "$(grep -c ' CLEAN' <<<"${out}")" 0; }
bad "no settings file" "${T}/none.env"
printf 'REGION=x\n' >"${T}/b1"; bad "no PROJECT_ID" "${T}/b1"
printf 'PROJECT_ID=\n' >"${T}/b2"; bad "an empty PROJECT_ID" "${T}/b2"
printf 'PROJECT_ID=a\nPROJECT_ID=b\n' >"${T}/b3"; bad "two PROJECT_IDs" "${T}/b3"
printf 'PROJECT_ID="a"\n' >"${T}/b4"; bad "a quoted PROJECT_ID" "${T}/b4"
printf 'PROJECT_ID=a\nexport X=1\n' >"${T}/b5"; bad "a line that isn't KEY=VALUE" "${T}/b5"
printf 'PROJECT_ID=a\nREGION=a b\n' >"${T}/b6"; bad "an odd REGION" "${T}/b6"
bad "no checkout" "${T}/s.env" "${T}/nowhere"
run; is "no arguments: usage (2)" "${rc}" 2
run "${T}/s.env"; is "one argument: usage (2)" "${rc}" 2

echo "teardown-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
