#!/usr/bin/env bash
# The deletion guard's command analysis (#46, standards/hooks-and-checks.md).
# Since factory#163 (H-1 of #158) the hook is `factory hook delete-guard`
# (internal/deleteguard), behind the wrapper hooks/claude-delete-guard: Go reads
# and checks the payload and the local config, and runs this file with bash,
# for a Bash tool call only, with the decoded values. It reads no JSON and no
# config itself (#158 D10). Moving this analysis to Go is H-2.
#
# Input (from internal/deleteguard, never from a person): the command on stdin;
# FACTORY_GUARD_CWD and FACTORY_GUARD_SESSION_ID, the payload's cwd and
# session_id; the config values the roots come from, FACTORY_GUARD_PROMPTS,
# _REPORTS, _NOTES_REPO, _SCRATCH_ROOT, _PROJECTS_ROOT, and the lists
# FACTORY_GUARD_ROOTS, _CLONES, _DELETE_ROOTS (one path per line; the config
# reader admits only printable ASCII); or FACTORY_GUARD_CONFIG_DENY, the reason
# every delete is denied when the config can't give roots.
#
# The guard denies a Bash command that deletes anything outside the allowed
# roots. It came from a correction: on 2026-11-29 a review subagent ran
# `rm -f "$D"/tmp.*(N)` with $D set to the system temp folder.
#
# It also denies an agent's `git push --no-verify` and `git commit --no-verify`
# (#72 D6; see no_verify_check below).
#
# Output: exit 0 allows; exit 2 denies, with the reason on stderr, which Claude
# sees; Go treats any other exit as a deny. Tools other than Bash never reach
# this file: Go allows them untouched (overwrites and the Write tool are #47).
#
# Fail closed. The trigger: each simple command's text, with quotes and
# backslashes stripped, is searched for a delete: rm, rmdir, unlink, shred,
# truncate; xargs followed by a delete or a shell (#52). find anywhere with
# -delete, -exec or -ok anywhere, and git anywhere with clean or worktree remove
# anywhere, as before #52. Quoted text counts too: taking
# the quoted data of commands that never run their arguments out of it is #61
# (it needs a real parser; #52's three reviews). A heredoc placeholder given to
# a command that runs strings (a shell, eval, ssh, a wrapper, docker) makes the
# call strict. A <<\EOF heredoc's body is skipped like any other, but only a
# ' or " delimiter makes the $(cat <<…) placeholder. With no delete, the
# command is allowed.
# With one, the command must be PLAIN for the guard to allow it:
#   - no command substitution ($( ) or backquotes), no variable or ANSI-C word
#     in command position, no brace expansion in a target;
#   - no shell running code the guard can't read (bash/sh/zsh/… with -c, fed
#     from a pipe or a redirect, or with no script), no eval, source, trap;
#   - no wrapper (sudo, env, nice, timeout, nohup, exec, command, xargs, …)
#     and no unknown command (noglob, busybox, a function name, …) in front
#     of a delete, a shell, find, or git clean; ssh, su, runuser, chroot and
#     watch given a quoted string holding a delete;
#   - docker run|exec, docker compose run|exec: a delete, or a shell whose
#     script can't be read, only when every mount source is inside the allowed
#     roots (exec: never, its mounts aren't on the command line); podman and
#     docker-compose (with a hyphen) are unknown commands, as before #52;
#   - every delete target resolves strictly inside an allowed root.
# Anything else is denied with a reason: "run the delete as a plain command
# with literal paths". Keywords (if, then, do, {, !, …) are skipped; `cd`,
# `pushd` with a literal folder move the working directory, anything else
# makes it unknown. A cd after || makes it unknown at once; a cd after &&
# from a command that isn't a cd holds only along its && chain; after an
# if/case/loop holding a cd it is unknown. Paths: ~ and relative paths
# resolved, then each component resolved physically (symlinks first, then ..).
# A glob is judged by its literal folder; `..` after a glob is denied.
#
# Threat model (Alexis, 2026-11-29): the guard CATCHES MISTAKES. It doesn't stop
# deliberate obfuscation, because it reads the command before the shell expands
# it. Known limits: a delete word built by expansion (r$'\x6d', r{m,}, $a$b, a
# line continuation, RM on a case-insensitive file system); arithmetic that puts
# the parser out of step with the shell; a zsh glob qualifier that runs code.
# OS-level enforcement against those is #51.
#
# Allowed roots, from the local config (read by Go, internal/config): the work
# roots and clones in FACTORY_REPOS, FACTORY_PROMPTS, FACTORY_REPORTS,
# FACTORY_DELETE_ROOTS (colon-separated, checked by internal/config DeleteRoots:
# a refused entry denies every delete), the session's own scratch dirs
# (FACTORY_SCRATCH_ROOT/*/<session id>/, the payload's and this process's), and
# FACTORY_PROJECTS_ROOT. Inside the notes repo (FACTORY_NOTES_REPO) only its
# work roots, prompts and reports count. A configured root itself, or any folder
# holding one (or the notes repo), is never a target. A projects root that is
# home or above it, /, the system temp folder or above it, or anything under
# /var/folders is refused. With no readable config, every delete is denied.
set -uo pipefail

deny() { echo "delete-guard: denied: $*" >&2; exit 2; }
PLAIN="run the delete as a plain command with literal paths"

cmd="$(cat)"   # as before: $( ) drops trailing newlines, as $(jq -r …) did
cwd0="${FACTORY_GUARD_CWD:-}"
sid="${FACTORY_GUARD_SESSION_ID:-}"

# A heredoc printed by cat inside $( ) with a QUOTED delimiter is data (Alexis,
# 2026-11-29, Q2 a): $(cat <<'X' … X) and $(cat <<"X" … X) become a placeholder
# before anything is checked; blanks after $( and <<- with a tab-indented
# terminator too (#52 N6). Only when nothing but blanks follows the delimiter on
# its line: anything else there is code (#52 F16). The placeholder (\002) is
# flagged by the tokenizer and can't be a target or a command word (#52 F17).
# An unquoted delimiter can expand code: kept.
cmd="$(printf '%s' "${cmd}" | awk 'BEGIN { RS = "\001"; PH = sprintf("%cHEREDOC%c", 2, 2) } {
  s = $0; out = ""
  while (match(s, /\$\([ \t]*cat[ \t]+<</)) {
    i = RSTART; L = RLENGTH
    out = out substr(s, 1, i - 1); head = substr(s, i, L); orig = substr(s, i + L); r = orig
    dash = 0; if (substr(r, 1, 1) == "-") { dash = 1; r = substr(r, 2) }
    sub(/^[ \t]*/, "", r); q = substr(r, 1, 1)
    if (q != "\047" && q != "\"") { out = out head; s = orig; continue }
    r = substr(r, 2); j = index(r, q)
    if (!j) { out = out head; s = orig; continue }
    d = substr(r, 1, j - 1); r = substr(r, j + 1); nl = index(r, "\n")
    if (!nl || d == "") { out = out head; s = orig; continue }
    if (substr(r, 1, nl - 1) !~ /^[ \t]*$/) { out = out head; s = orig; continue }
    body = substr(r, nl + 1); e = 0; pos = 1; rest = body; line = ""
    while (1) {
      k = index(rest, "\n"); line = (k ? substr(rest, 1, k - 1) : rest)
      t = line; if (dash) sub(/^\t+/, "", t)
      if (t == d) { e = pos; break }
      if (!k) break
      pos += k; rest = substr(rest, k + 1)
    }
    if (!e) { out = out head; s = orig; continue }
    after = substr(body, e + length(line))
    if (!match(after, /^[ \t\n]*\)/)) { out = out head; s = orig; continue }
    out = out PH; s = substr(after, RLENGTH + 1)
  }
  printf "%s", out s }')"

# The trigger, on the text with quotes and backslashes stripped (r''m is rm).
bare="$(printf '%s' "${cmd}" | tr -d "'\"\\\\")"   # tr, not ${cmd//…}: bash 3.2's pattern substitution is quadratic (31 s on 9 KB)
B='(^|[^[:alnum:]_.-])'; E='([^[:alnum:]_.-]|$)'
strict=0
# The fast path, text-wide: no delete word anywhere means no delete. When this
# fires, the trigger is decided again per simple command (trigger(), below),
# which can only narrow it.
grep -qE "${B}(rm|rmdir|unlink|shred|truncate|xargs)${E}" < <(printf '%s\n' "${bare}") && strict=1
grep -qE "${B}find${E}" < <(printf '%s\n' "${bare}") && grep -qE -- '-(delete|exec|execdir|ok|okdir)' < <(printf '%s\n' "${bare}") && strict=1
grep -qE "${B}git${E}" < <(printf '%s\n' "${bare}") && grep -qE "${B}(clean|worktree[[:space:]]+remove)${E}" < <(printf '%s\n' "${bare}") && strict=1
# a heredoc placeholder hides its text: the trigger decides (#52 review N5: bash -c "$(cat <<'EOF' …)")
[[ "${cmd}" == *$'\002'* ]] && strict=1
# #72 D6 (Alexis, 2026-12-05): git with --no-verify (or a short -n) anywhere is
# checked by no_verify_check below, before the delete rules.
# #78 (Alexis, 2026-12-05): the sandbox install's test seams hide running sessions
# from it, so an agent's command never sets one: alone, before a command, after env,
# export or declare, or in a quoted script. Naming one without = is fine; naming it
# with = in a search or a message is denied too. Not caught: printf -v, read, ${X:=y}.
seam="$(grep -oE '(^|[^[:alnum:]_])CLAUDE_SANDBOX_(PS|START_PID|SESSIONS_DIR)[+]?=' < <(printf '%s\n' "${bare}") | grep -oE 'CLAUDE_[A-Z_]+' | head -1)"
[[ -z "${seam}" ]] || deny "the command sets ${seam}, a test seam of scripts/claude-sandbox.sh that can hide running sessions from its check (#78); only its test suite sets it. Run it without the variable; to search for the name or write about it, leave out the = sign."
nv=0
grep -qE "${B}git${E}" < <(printf '%s\n' "${bare}") && grep -qE -- '(^|[[:space:]])(--no-veri|-[[:alnum:]]*n)' < <(printf '%s\n' "${bare}") && nv=1
[[ ${strict} -eq 1 || ${nv} -eq 1 ]] || exit 0

# ---- paths -------------------------------------------------------------------
real() { # absolute path -> resolved physically, component by component: a symlink is followed before a later ..
  local p="/" part t depth=0 parts=() k=0 l
  local IFS=/; read -r -a parts < <(printf '%s\n' "${1#/}"); unset IFS
  while (( k < ${#parts[@]} )); do
    part="${parts[k]}"; k=$((k+1))
    case "${part}" in
      ''|.) continue ;;
      ..) p="${p%/*}"; [[ -n "${p}" ]] || p=/; continue ;;
    esac
    t="${p%/}/${part}"
    if [[ -L "${t}" ]]; then
      depth=$((depth+1)); [[ ${depth} -le 40 ]] || { printf '%s\n' "${t}"; return; }
      l="$(readlink "${t}")"
      [[ "${l}" == /* ]] || l="${p%/}/${l}"
      # restart on the link's target plus the remaining components
      local rest=(${parts[@]:k+0}) newp=()
      local IFS=/; read -r -a newp < <(printf '%s\n' "${l#/}"); unset IFS
      parts=(${newp[@]+"${newp[@]}"} ${rest[@]+"${rest[@]}"}); k=0; p=/; continue
    fi
    if [[ -d "${t}" ]]; then p="$(cd "${t}" 2>/dev/null && pwd -P)" || p="${t}"; else p="${t}"; fi
  done
  printf '%s\n' "${p}"
}
inside() { [[ "$1" == "$2/"* ]]; }   # strictly inside

# ---- roots (loaded on first need) ----------------------------------------------
ROOTS=(); NOTE_ROOTS=(); NOTES=""; LOADED=0; PROJECTS_BAD=""
load_roots() {
  [[ ${LOADED} -eq 1 ]] && return 0
  LOADED=1
  local r d s
  # Go read the config (internal/config, no eval) and passed what the roots
  # come from. A config that can't give them denies every delete, with the
  # reason Go named (K1; factory#134 review attempt 1 F1: every place a value
  # becomes a root).
  [[ -n "${FACTORY_GUARD_CONFIG_DENY:-}" ]] && deny "${FACTORY_GUARD_CONFIG_DENY}"
  local FACTORY_PROMPTS="${FACTORY_GUARD_PROMPTS:-}" FACTORY_REPORTS="${FACTORY_GUARD_REPORTS:-}" FACTORY_NOTES_REPO="${FACTORY_GUARD_NOTES_REPO:-}"
  local FACTORY_SCRATCH_ROOT="${FACTORY_GUARD_SCRATCH_ROOT:-}" FACTORY_PROJECTS_ROOT="${FACTORY_GUARD_PROJECTS_ROOT:-}"
  addr() { [[ -n "$1" ]] && ROOTS+=("$(real "$1")"); return 0; }
  local rts="${FACTORY_GUARD_ROOTS:-}" cls="${FACTORY_GUARD_CLONES:-}" drs="${FACTORY_GUARD_DELETE_ROOTS:-}"
  while IFS= read -r r; do [[ -n "${r}" ]] || continue; addr "${r}"; NOTE_ROOTS+=("$(real "${r}")"); done < <(printf '%s\n' "${rts}")
  while IFS= read -r r; do addr "${r}"; done < <(printf '%s\n' "${cls}")
  for r in "${FACTORY_PROMPTS}" "${FACTORY_REPORTS}"; do [[ -n "${r}" ]] && { addr "${r}"; NOTE_ROOTS+=("$(real "${r}")"); }; done
  # The extra roots come checked by internal/config's DeleteRoots (factory#130).
  while IFS= read -r r; do addr "${r}"; done < <(printf '%s\n' "${drs}")
  if [[ -n "${FACTORY_SCRATCH_ROOT}" ]]; then
    for s in "${sid}" "${CLAUDE_CODE_SESSION_ID:-}"; do
      [[ -n "${s}" && "${s}" =~ ^[A-Za-z0-9_.-]+$ ]] || continue
      for d in "${FACTORY_SCRATCH_ROOT}"/*/"${s}"; do [[ -d "${d}" ]] && addr "${d}"; done
    done
  fi
  if [[ -n "${FACTORY_PROJECTS_ROOT}" ]]; then
    local pr h tmp1 tmp2; pr="$(real "${FACTORY_PROJECTS_ROOT}")"; h="$(real "${HOME}")"; tmp1="$(real /tmp)"; tmp2="$(real "${TMPDIR:-/tmp}")"
    local vf
    for vf in /var/folders /private/var/folders; do [[ "${pr}" == "${vf}" || "${pr}" == "${vf}/"* ]] || inside "${vf}" "${pr}" && tmp2="${pr}"; done
    if [[ "${pr}" == / || "${pr}" == "${h}" || "${pr}" == "${tmp1}" || "${pr}" == "${tmp2}" ]] || inside "${h}" "${pr}" || inside "${tmp1}" "${pr}" || inside "${tmp2}" "${pr}"; then
      PROJECTS_BAD="FACTORY_PROJECTS_ROOT (${pr}) is home or above it, /, or the system temp folder or above it; refused"
    else ROOTS+=("${pr}"); fi
  fi
  [[ -n "${FACTORY_NOTES_REPO}" ]] && NOTES="$(real "${FACTORY_NOTES_REPO}")"
  return 0
}

protected() { # resolved path -> 0 when it is, or holds, a configured root or the notes repo
  local p="$1" r
  for r in ${ROOTS[@]+"${ROOTS[@]}"} ${NOTE_ROOTS[@]+"${NOTE_ROOTS[@]}"} ${NOTES:+"${NOTES}"}; do
    [[ "${p}" == "${r}" ]] && return 0
    inside "${r}" "${p}" && return 0
  done
  return 1
}
allowed() { # resolved path -> 0 when strictly inside a root, and not protected
  local p="$1" r
  protected "${p}" && return 1
  if [[ -n "${NOTES}" ]] && inside "${p}" "${NOTES}"; then
    for r in ${NOTE_ROOTS[@]+"${NOTE_ROOTS[@]}"}; do inside "${p}" "${r}" && return 0; done
    return 1
  fi
  for r in ${ROOTS[@]+"${ROOTS[@]}"}; do inside "${p}" "${r}" && return 0; done
  return 1
}
why() { [[ -n "${PROJECTS_BAD}" ]] && printf '; %s' "${PROJECTS_BAD}"; return 0; }

check_target() { # word flags cwd command-name
  local w="$1" f="$2" cwd="$3" what="$4" p dir lit rest r
  load_roots
  case "${f}" in *[vc]*) deny "\`${what}\` target '$1' holds a variable or a command substitution; the guard can't prove where it points. ${PLAIN}." ;; esac
  case "${f}" in *b*) deny "\`${what}\` target '$1' uses brace expansion; ${PLAIN}." ;; esac
  case "${f}" in *h*) deny "\`${what}\` target is heredoc text the guard doesn't read; it can't prove where it points. ${PLAIN}." ;; esac
  if [[ "${w}" == "~" || "${w}" == "~/"* ]]; then w="${HOME}${w#\~}"
  elif [[ "${w}" == "~"* ]]; then deny "\`${what}\` target '$1': ~user paths aren't resolved; ${PLAIN}."; fi
  if [[ "${w}" != /* ]]; then
    [[ -n "${cwd}" ]] || deny "\`${what}\` target '$1' is relative and the working directory is unknown; ${PLAIN}."
    w="${cwd}/${w}"
  fi
  if [[ "${f}" == *g* ]]; then
    lit="${w%%[\*\?\[\(]*}"; dir="${lit%/*}"; [[ -n "${dir}" ]] || dir=/
    rest="${w:${#dir}}"
    case "${rest}/" in */../*) deny "\`${what}\` glob '$1' has .. after the glob; ${PLAIN}." ;; esac
    p="$(real "${dir}")"
    # a glob's matches are entries of ${p}: none of them may be a protected root
    for r in ${ROOTS[@]+"${ROOTS[@]}"} ${NOTE_ROOTS[@]+"${NOTE_ROOTS[@]}"} ${NOTES:+"${NOTES}"}; do
      inside "${r}" "${p}" && deny "\`${what}\` glob '$1' could match ${r}, which is protected; ${PLAIN}."
    done
    allowed "${p}/x" || deny "\`${what}\` glob '$1' lies outside the allowed roots (${p})$(why)"
    return 0
  fi
  p="$(real "${w}")"
  protected "${p}" && deny "\`${what}\` target '$1' (${p}) is, or holds, a protected root$(why)"
  allowed "${p}" || deny "\`${what}\` target '$1' (${p}) is outside the allowed roots$(why)"
}

# ---- tokenizer -------------------------------------------------------------------
# Words with flags: v (a $ or backquote outside single quotes), c (a command
# substitution: $( or a backquote), g (an unquoted glob or paren), b (an
# unquoted brace), q (a quoted part), h (the heredoc placeholder), s (a
# separator token, its text the separator), r (a redirection operator; the
# next word is its target). Comments are skipped; a heredoc body is kept out of
# the words, in HDB[<index of its << token>]. TOKERR=1 when the text ends
# inside a quote.
TOK=(); TOKF=(); HDB=(); TOKERR=0
tokenize() {
  local s="$1" n=${#1} i=0 c w="" f="" inw=0 q="" hd=() hdi=() nl
  TOK=(); TOKF=(); HDB=(); TOKERR=0
  flush() { if [[ ${inw} -eq 1 ]]; then TOK+=("${w}"); TOKF+=("${f:--}"); fi; w=""; f=""; inw=0; }
  while (( i < n )); do
    c="${s:i:1}"
    if [[ -n "${q}" ]]; then
      if [[ "${q}" == "'" ]]; then
        if [[ "${c}" == "'" ]]; then q=""; else w+="${c}"; fi
      else
        if [[ "${c}" == '"' ]]; then q=""
        elif [[ "${c}" == '\' ]]; then i=$((i+1)); w+="${s:i:1}"
        elif [[ "${c}" == '`' ]]; then f+=vc; w+="${c}"
        elif [[ "${c}" == '$' ]]; then f+=v; [[ "${s:i+1:1}" == '(' ]] && f+=c; w+="${c}"
        elif [[ "${c}" == $'\002' ]]; then f+=h; w+="${c}"
        else w+="${c}"; fi
      fi
      i=$((i+1)); continue
    fi
    case "${c}" in
      "'"|'"') q="${c}"; f+=q; inw=1 ;;
      '\') i=$((i+1)); if [[ "${s:i:1}" != $'\n' ]]; then w+="${s:i:1}"; inw=1; fi ;;
      ' '|$'\t') flush ;;
      '#') if [[ ${inw} -eq 0 ]]; then while (( i < n )) && [[ "${s:i:1}" != $'\n' ]]; do i=$((i+1)); done; continue; else w+="${c}"; fi ;;
      $'\n'|';'|'&'|'|')
        flush
        if [[ "${c}" != $'\n' && "${s:i+1:1}" == "${c}" ]]; then TOK+=("${c}${c}"); i=$((i+1)); else TOK+=("${c}"); fi; TOKF+=(s)
        if [[ "${c}" == $'\n' && ${#hd[@]} -gt 0 ]]; then
          local d line t hk=0 body; for d in "${hd[@]}"; do
            body=""
            while (( i < n )); do
              i=$((i+1)); line="${s:i}"; line="${line%%$'\n'*}"
              t="${line#"${line%%[!$'\t']*}"}"
              i=$((i+${#line}))
              [[ "${line}" == "${d}" || "${t}" == "${d}" ]] && break
              body+="${line}"$'\n'
            done
            HDB[hdi[hk]]="${body}"; hk=$((hk+1))
          done
          hd=(); hdi=()
        fi ;;
      '>'|'<')
        if [[ "${c}" == '<' && "${s:i+1:1}" == '<' && "${s:i+2:1}" != '<' ]]; then
          flush; i=$((i+2)); [[ "${s:i:1}" == '-' ]] && i=$((i+1))
          while [[ "${s:i:1}" == ' ' ]]; do i=$((i+1)); done
          local d=""; while (( i < n )); do nl="${s:i:1}"; case "${nl}" in ' '|$'\t'|$'\n'|';'|'&'|'|') break ;; "'"|'"'|"\\") ;; *) d+="${nl}" ;; esac; i=$((i+1)); done
          hd+=("${d}"); hdi+=(${#TOK[@]}); TOK+=("<<"); TOKF+=(r); TOK+=("${d}"); TOKF+=(-); continue
        fi
        if [[ ${inw} -eq 1 && "${w}" =~ ^[0-9]+$ ]]; then w=""; inw=0; f=""; fi
        flush
        local op="${c}"
        while [[ "${s:i+1:1}" == '>' || "${s:i+1:1}" == '&' || "${s:i+1:1}" == '|' || "${s:i+1:1}" == '<' ]]; do i=$((i+1)); op+="${s:i:1}"; done
        if [[ "${s:i+1:1}" == '(' ]]; then TOK+=("${op}("); TOKF+=(s); i=$((i+2)); continue; fi   # process substitution: its body is a command
        TOK+=("${op}"); TOKF+=(r) ;;
      '(' | ')') if [[ ${inw} -eq 1 && ! ( "${c}" == ')' && "${w}" != *'('* && ${#w} -gt 0 && "${s:i+1:1}" =~ [[:space:]\;] ) ]]; then f+=g; w+="${c}"; else flush; TOK+=("${c}"); TOKF+=(s); fi ;;
      '{' | '}') f+=b; w+="${c}"; inw=1 ;;
      '`') f+=vc; w+="${c}"; inw=1 ;;
      '$') f+=v; [[ "${s:i+1:1}" == '(' ]] && f+=c; w+="${c}"; inw=1 ;;
      '*'|'?'|'[') f+=g; w+="${c}"; inw=1 ;;
      $'\002') f+=h; w+="${c}"; inw=1 ;;
      *) w+="${c}"; inw=1 ;;
    esac
    i=$((i+1))
  done
  [[ -n "${q}" ]] && TOKERR=1
  flush
}

DELETES=" rm rmdir unlink shred truncate "
SHELLS=" bash sh zsh dash ksh mksh fish csh tcsh "
NEVER=" eval source . trap alias "
WRAPPERS=" sudo doas su runuser env nice ionice timeout nohup stdbuf chroot unbuffer watch exec command builtin xargs parallel setsid time "
KEYWORDS=" if then elif else fi do done while until for in case esac { } ! function select coproc [[ ]] "
# Commands the guard handles, or that only print or read their arguments (a delete word after them is data).
KNOWN=" rm rmdir unlink shred truncate find git cd pushd popd echo printf grep egrep fgrep rg ag cat ls head tail wc man which whereis type file stat diff cmp jq sort uniq cut column true false : test [ mkdir touch gh make docker tr sed awk basename dirname realpath readlink date sleep tee "
# Commands that run a string they are given (beyond the shells and wrappers): a
# quoted argument holding a delete is denied (#52 A4: ssh h 'rm …').
STRING_RUNNERS=" ssh su runuser chroot watch "
DEL_RE="${B}(rm|rmdir|unlink|shred|truncate)${E}"

cmdword() { # words[] -> index of the command word, after keywords, case patterns and assignments
  local j=0 a n=${#words[@]}
  while (( j < n )); do
    a="${words[j]}"
    if [[ "${flags[j]}" != *v* && "${KEYWORDS}" == *" ${a} "* ]]; then j=$((j+1)); continue; fi
    if [[ "${a}" == *')' && "${a}" != *'('* ]]; then j=$((j+1)); continue; fi
    if [[ "${a}" =~ ^[A-Za-z_][A-Za-z0-9_]*= ]]; then j=$((j+1)); continue; fi
    break
  done
  echo "${j}"
}
# trigger: git and find by main's whole-text rule; otherwise the delete words and
# xargs per simple command (#52 D2); sets strict=0 when nothing holds a delete.
trigger() {
  # git and find keep main's whole-text rule: git anywhere with clean or worktree remove anywhere,
  # find anywhere with -delete/-exec/-ok anywhere (#52 landed without its D3: reviews found a variable
  # or a $( ) between the words splitting the command, F12, F15)
  grep -qE "${B}git${E}" < <(printf '%s\n' "${bare}") && grep -qE "${B}(clean|worktree[[:space:]]+remove)${E}" < <(printf '%s\n' "${bare}") && return 0
  grep -qE "${B}find${E}" < <(printf '%s\n' "${bare}") && grep -qE -- '-(delete|exec|execdir|ok|okdir)' < <(printf '%s\n' "${bare}") && return 0
  tokenize "$1"
  [[ ${TOKERR} -eq 1 ]] && return 0
  local tok=(${TOK[@]+"${TOK[@]}"}) tokf=(${TOKF[@]+"${TOKF[@]}"}) total=${#TOK[@]} k=0 hds=() any=0 rw=() rf=()
  words=(); flags=()
  while (( k <= total )); do
    if (( k == total )) || [[ "${tokf[k]}" == s ]]; then
      if [[ ${#words[@]} -gt 0 || ${#hds[@]} -gt 0 || ${#rw[@]} -gt 0 ]]; then
        sc_holds_delete && { any=1; break; }
      fi
      words=(); flags=(); hds=(); rw=(); rf=(); k=$((k+1)); continue
    fi
    if [[ "${tokf[k]}" == r ]]; then
      # a heredoc's body is judged with its command; another redirection's target
      # (a here-string's text, a file name) is part of the command's text
      if [[ "${tok[k]}" == "<<" ]]; then hds+=("${k}"); else rw+=("${tok[k+1]:-}"); rf+=("${tokf[k+1]:--}"); fi
      k=$((k+2)); continue
    fi
    words+=("${tok[k]}"); flags+=("${tokf[k]}"); k=$((k+1))
  done
  [[ ${any} -eq 1 ]] || strict=0
  return 0
}
sc_holds_delete() { # words[], flags[], hds[], rw[] -> 0 when this simple command holds a delete
  local j x t="" h w
  j="$(cmdword)"
  # N5: a heredoc placeholder given to a command that runs strings (a shell, eval, ssh, a wrapper,
  # docker) makes the call strict; to anything else it is data (#52 review 2 N8)
  w="${words[j]:-}"; w="${w##*/}"
  if [[ -n "${w}" && "${SHELLS}${NEVER}${STRING_RUNNERS}${WRAPPERS} docker " == *" ${w} "* ]]; then
    for (( x=0; x<${#words[@]}; x++ )); do [[ "${flags[x]}" == *h* ]] && return 0; done
  fi
  for (( x=0; x<${#words[@]}; x++ )); do t+=" ${words[x]}"; done
  for (( x=0; x<${#rw[@]}; x++ )); do t+=" ${rw[x]}"; done
  for h in ${hds[@]+"${hds[@]}"}; do t+=" ${HDB[h]:-}"; done
  text_holds_delete "${t}"
}
text_holds_delete() { # text -> 0 when it holds a delete (quotes and backslashes stripped)
  local t; t="$(printf '%s' "$1" | tr -d "'\"\\\\")"
  grep -qE "${DEL_RE}" < <(printf '%s\n' "${t}") && return 0
  grep -qE "${B}xargs${E}.*${B}(rm|rmdir|unlink|shred|truncate|bash|sh|zsh|dash|ksh|mksh|fish|csh|tcsh)${E}" < <(printf '%s\n' "${t}") && return 0
  grep -qE "${B}find${E}" < <(printf '%s\n' "${t}") && grep -qE -- '-(delete|exec|execdir|ok|okdir)' < <(printf '%s\n' "${t}") && return 0
  grep -qE "${B}git${E}" < <(printf '%s\n' "${t}") && grep -qE "${B}(clean|worktree[[:space:]]+remove)${E}" < <(printf '%s\n' "${t}") && return 0
  return 1
}

LASTCD=0; CONDCD=0; DEPTH=0; CDIN=()
analyze() { # command-string cwd
  cwd="$2"; local k=0 words=() flags=() prev="" next="" redir_in=0 stack=() loopcd=0 x
  tokenize "$1"
  local tok=(${TOK[@]+"${TOK[@]}"}) tokf=(${TOKF[@]+"${TOKF[@]}"}) total=${#TOK[@]}
  # A loop that holds a cd: later iterations run elsewhere, so the cwd is unknown inside it.
  local hasloop=0 hascd=0
  for (( x=0; x<total; x++ )); do
    case " ${tok[x]} " in " for "|" while "|" until "|" select ") hasloop=1 ;; " cd "|" pushd "|" popd ") hascd=1 ;; esac
  done
  [[ ${hasloop} -eq 1 && ${hascd} -eq 1 ]] && loopcd=1
  while (( k <= total )); do
    if (( k == total )) || [[ "${tokf[k]}" == s ]]; then
      next="${tok[k]:-}"
      [[ ${#words[@]} -gt 0 ]] && simple
      # a cd that may not have run holds only along its && chain (#52 F18)
      if [[ ${CONDCD} -eq 1 && "${next}" != "&&" ]]; then cwd=""; CONDCD=0; fi
      case "${next}" in
        '('|'<('|'>(') stack+=("${cwd}") ;;
        ')') if [[ ${#stack[@]} -gt 0 ]]; then cwd="${stack[${#stack[@]}-1]}"; unset "stack[${#stack[@]}-1]"; stack=(${stack[@]+"${stack[@]}"}); fi ;;
      esac
      prev="${next}"; words=(); flags=(); redir_in=0; k=$((k+1)); continue
    fi
    if [[ "${tokf[k]}" == r ]]; then [[ "${tok[k]}" == "<"* ]] && redir_in=1; k=$((k+2)); continue; fi
    words+=("${tok[k]}"); flags+=("${tokf[k]}"); k=$((k+1))
  done
}

simple() { # words[], flags[], prev, redir_in; updates cwd
  local j=0 n=${#words[@]} name a x
  # a command substitution anywhere in a command that holds a delete: can't be checked
  for (( x=0; x<n; x++ )); do [[ "${flags[x]}" == *c* ]] && deny "the command holds a delete and a command substitution ('${words[x]}'); ${PLAIN}."; done
  local wascd=${LASTCD}; LASTCD=0
  while (( j < n )); do
    a="${words[j]}"
    if [[ "${flags[j]}" != *v* && "${KEYWORDS}" == *" ${a} "* ]]; then
      [[ ${loopcd} -eq 1 && " for while until select " == *" ${a} "* ]] && cwd=""
      # a cd inside if/case/a loop may not have run: unknown after the compound (#52 F18)
      case " ${a} " in
        " if "|" case "|" for "|" while "|" until "|" select ") DEPTH=$((DEPTH+1)); CDIN[DEPTH]=0 ;;
        " fi "|" esac "|" done ") if (( DEPTH > 0 )); then [[ "${CDIN[DEPTH]:-0}" == 1 ]] && { cwd=""; (( DEPTH > 1 )) && CDIN[DEPTH-1]=1; }; DEPTH=$((DEPTH-1)); fi ;;
      esac
      j=$((j+1)); continue; fi
    if [[ "${a}" == *')' && "${a}" != *'('* ]]; then j=$((j+1)); continue; fi   # a case pattern
    if [[ "${a}" =~ ^[A-Za-z_][A-Za-z0-9_]*= ]]; then j=$((j+1)); continue; fi
    break
  done
  (( j < n )) || return 0
  [[ "${flags[j]}" == *v* ]] && deny "the command word '${words[j]}' is a variable; the guard can't tell what runs. ${PLAIN}."
  [[ "${flags[j]}" == *b* ]] && deny "the command word '${words[j]}' uses braces; ${PLAIN}."
  [[ "${flags[j]}" == *h* ]] && deny "the command word is heredoc text the guard doesn't read; ${PLAIN}."
  name="${words[j]##*/}"
  [[ "${words[j]}" == -* || "${words[j]}" == =* ]] && deny "the command word '${words[j]}' expands to a command the guard can't name; ${PLAIN}."
  if [[ "${NEVER}" == *" ${name} "* ]]; then deny "\`${name}\` runs code the guard can't read, in a command that holds a delete; ${PLAIN}."; fi
  if [[ "${SHELLS}" == *" ${name} "* ]]; then
    local script=""; for (( x=j+1; x<n; x++ )); do
      case "${words[x]}" in --) continue ;; -*c*) deny "\`${name} ${words[x]}\` runs code the guard can't read, in a command that holds a delete; ${PLAIN}." ;; -*) continue ;; *) script="${words[x]}"; break ;; esac
    done
    [[ -n "${script}" && "${prev}" != '|' && ${redir_in} -eq 0 ]] || deny "\`${name}\` reads code from its input, in a command that holds a delete; ${PLAIN}."
    return 0
  fi
  if [[ "${WRAPPERS}" == *" ${name} "* ]]; then
    for (( x=j+1; x<n; x++ )); do
      [[ "${DELETES}${SHELLS}${NEVER} find git " == *" ${words[x]##*/} "* ]] && deny "\`${name}\` wraps a delete or a shell (${words[x]}); ${PLAIN}."
      [[ "${STRING_RUNNERS}" == *" ${name} "* && "${flags[x]}" == *q* ]] && grep -qE "${DEL_RE}" < <(printf '%s\n' "${words[x]}") && deny "\`${name}\` runs a command string holding a delete ('${words[x]}'); ${PLAIN}."
    done
    return 0
  fi
  # A package manager's own remove subcommand, or a test runner's -k pattern, is data (#52 D7, #46 N8).
  case "${name}" in
    npm|pnpm) [[ " rm remove uninstall un r unlink " == *" ${words[j+1]:-none} "* ]] && return 0 ;;
    yarn|uv|poetry) [[ "${words[j+1]:-}" == remove ]] && return 0 ;;
    pytest) return 0 ;;
  esac
  # An unknown command in front of a delete word (noglob, busybox, ssh, flock, a function name, …):
  # it may run the delete, so it is denied (Alexis, 2026-11-29: catch mistakes). Also in front of
  # git clean / git worktree remove, or of a quoted command string holding a delete (#52 N7, ssh h 'rm …').
  if [[ "${KNOWN}" != *" ${name} "* ]]; then
    for (( x=j+1; x<n; x++ )); do
      [[ "${flags[x]}" == *v* ]] && continue
      [[ "${DELETES}${SHELLS} find " == *" ${words[x]##*/} "* ]] && deny "\`${name}\` stands in front of \`${words[x]}\`, and the guard can't tell whether it runs it; ${PLAIN}."
      if [[ "${words[x]##*/}" == git ]]; then
        for (( y=x+1; y<n; y++ )); do
          [[ "${words[y]}" == clean || ( "${words[y]}" == worktree && "${words[y+1]:-}" == remove ) ]] && deny "\`${name}\` stands in front of \`git ${words[y]}\`, and the guard can't tell whether it runs it; ${PLAIN}."
        done
      fi
      [[ "${STRING_RUNNERS}" == *" ${name} "* && "${flags[x]}" == *q* ]] && grep -qE "${DEL_RE}" < <(printf '%s\n' "${words[x]}") && deny "\`${name}\` runs a command string holding a delete ('${words[x]}'); ${PLAIN}."
    done
    return 0
  fi
  case "${name}" in
    cd|pushd)
      x=$((j+1)); while (( x < n )) && [[ "${words[x]}" == -[LPe@]* ]]; do x=$((x+1)); done
      (( x < n )) && [[ "${words[x]}" == -- ]] && x=$((x+1))
      if (( x < n )); then
        if [[ "${flags[x]}" == *[vcb]* || "${words[x]}" == - || "${words[x]}" == +* || ( "${words[x]}" == "~"* && "${words[x]}" != "~" && "${words[x]}" != "~/"* ) ]]; then cwd=""
        else local t="${words[x]}"; [[ "${t}" == "~"* ]] && t="${HOME}${t#\~}"
          if [[ "${t}" == /* ]]; then cwd="$(real "${t}")"; elif [[ -n "${cwd}" ]]; then cwd="$(real "${cwd}/${t}")"; else cwd=""; fi; fi
      elif [[ "${name}" == cd ]]; then cwd="${HOME}"; else cwd=""; fi
      # a cd to a missing folder fails; a cd in a pipe or a background job doesn't move this shell
      [[ -n "${cwd}" && ! -d "${cwd}" ]] && cwd=""
      [[ "${prev}" == '|' || "${next}" == '|' || "${next}" == '&' ]] && cwd=""
      # a cd that may not run: after ||, or after && from a command that didn't move the cwd (#52 F18)
      if [[ "${prev}" == '||' ]]; then cwd=""
      elif [[ "${prev}" == '&&' && ${wascd} -ne 1 ]]; then CONDCD=1; fi
      (( DEPTH > 0 )) && CDIN[DEPTH]=1
      [[ -n "${cwd}" ]] && LASTCD=1 ;;
    popd) cwd="" ;;
    docker) docker_check ;;
    rm|rmdir|unlink|shred)
      local dd=0; for (( x=j+1; x<n; x++ )); do
        if [[ ${dd} -eq 0 && "${words[x]}" == -- ]]; then dd=1; continue; fi
        if [[ ${dd} -eq 0 && "${words[x]}" == -* && "${flags[x]}" != *[vc]* ]]; then
          [[ "${name}" == shred && ( "${words[x]}" == -n || "${words[x]}" == -s || "${words[x]}" == --iterations || "${words[x]}" == --size ) ]] && x=$((x+1))
          continue; fi
        check_target "${words[x]}" "${flags[x]}" "${cwd}" "${name}"
      done ;;
    truncate)
      for (( x=j+1; x<n; x++ )); do
        case "${words[x]}" in -s|-r|--size|--reference) x=$((x+1)); continue ;; -*) continue ;; esac
        check_target "${words[x]}" "${flags[x]}" "${cwd}" truncate
      done ;;
    find)
      local paths=() pf=() del=0 seen=0 extra=() ef=() e y
      x=$((j+1))
      while (( x < n )); do   # leading options: -H -L -P (POSIX), -E -X -d -s -x (BSD), -f path (BSD), -D … -O… (GNU)
        case "${words[x]}" in
          -H|-L|-P|-E|-X|-d|-s|-x|-O*) x=$((x+1)) ;;
          -f) paths+=("${words[x+1]:-}"); pf+=("${flags[x+1]:--}"); x=$((x+2)) ;;
          -D) x=$((x+2)) ;;
          *) break ;;
        esac
      done
      for (( ; x<n; x++ )); do
        a="${words[x]}"
        if [[ ${seen} -eq 0 && "${a}" != -* && "${a}" != '!' && "${a}" != '(' ]]; then paths+=("${a}"); pf+=("${flags[x]}"); continue; fi
        seen=1
        case "${a}" in
          -delete) del=1 ;;
          -exec|-execdir|-ok|-okdir)
            e="${words[x+1]:-}"; e="${e##*/}"
            [[ "${SHELLS}${NEVER}${WRAPPERS}" == *" ${e} "* ]] && deny "\`find ${a} ${e}\` runs a shell or a wrapper, in a command that holds a delete; ${PLAIN}."
            if [[ "${KNOWN}" != *" ${e} "* ]]; then
              for (( y=x+2; y<n; y++ )); do
                case "${words[y]}" in ';'|'+') break ;; esac
                [[ "${DELETES}${SHELLS}" == *" ${words[y]##*/} "* ]] && deny "\`find ${a} ${e}\` stands in front of \`${words[y]}\`, and the guard can't tell whether it runs it; ${PLAIN}."
              done
            fi
            if [[ "${DELETES}" == *" ${e} "* ]]; then
              del=1
              for (( y=x+2; y<n; y++ )); do
                case "${words[y]}" in ';'|'+') break ;; '{}') continue ;; -*) continue ;; esac
                extra+=("${words[y]}"); ef+=("${flags[y]}")
              done
            fi ;;
        esac
      done
      if [[ ${del} -eq 1 ]]; then
        [[ ${#paths[@]} -gt 0 ]] || { paths=(.); pf=(-); }
        for (( x=0; x<${#paths[@]}; x++ )); do check_target "${paths[x]}" "${pf[x]}" "${cwd}" find; done
        for (( x=0; x<${#extra[@]}; x++ )); do check_target "${extra[x]}" "${ef[x]}" "${cwd}" "find -exec"; done
      fi ;;
    git)
      local dir="${cwd}" sub="" sf="-" gp
      for (( x=j+1; x<n; x++ )); do
        case "${words[x]}" in
          -C) [[ "${flags[x+1]:-}" == *[vcb]* ]] && sf=v; dir="${words[x+1]:-}"; [[ "${dir}" == /* ]] || dir="${cwd:+${cwd}/}${dir}"; x=$((x+1)) ;;
          -c) x=$((x+1)) ;;
          -*) ;;
          *) sub="${words[x]}"; break ;;
        esac
      done
      if [[ "${sub}" == clean ]]; then
        [[ -n "${dir}" ]] || deny "\`git clean\` in an unknown directory; ${PLAIN}."
        [[ "${sf}" == v ]] && deny "\`git clean\` in a folder given by a variable; ${PLAIN}."
        load_roots; gp="$(real "${dir}")"
        allowed "${gp}/x" || deny "\`git clean\` in ${gp}, outside the allowed roots$(why)"
      elif [[ "${sub}" == worktree && "${words[x+1]:-}" == remove ]]; then
        for (( y=x+2; y<n; y++ )); do [[ "${words[y]}" == -* ]] && continue; check_target "${words[y]}" "${flags[y]}" "${dir}" "git worktree remove"; done
      fi ;;
  esac
}

# ---- docker: a delete in a container, judged by its mounts (#52 D4; podman stays an unknown command) ----
MSRC=(); MUNRES=0
mount_src() { # source flags -> adds a resolved host path to MSRC, or sets MUNRES
  local v="$1" f="$2"
  [[ "${f}" == *[vch]* ]] && { MUNRES=1; return; }
  [[ -n "${v}" ]] || return 0
  # shellcheck disable=SC2088  # these patterns match a literal ~ in a mount source, expanded by hand
  case "${v}" in
    /*) ;;
    "~"|"~/"*) v="${HOME}${v#\~}" ;;
    .|./*|..|../*) [[ -n "${cwd}" ]] || { MUNRES=1; return; }; v="${cwd}/${v}" ;;
    *) return 0 ;;   # a named volume: not a host path
  esac
  MSRC+=("$(real "${v}")")
}
mount_v() { case "$1" in *:*) mount_src "${1%%:*}" "$2" ;; esac; }   # no colon: an anonymous volume
mount_m() { # --mount type=bind,source=…,target=…
  local IFS=, kv typ="volume" src=""
  for kv in $1; do case "${kv}" in type=*) typ="${kv#type=}" ;; source=*|src=*) src="${kv#*=}" ;; esac; done
  [[ "${typ}" == bind ]] && mount_src "${src}" "$2"
  return 0
}
mount_ok() { # resolved path -> 0 when it is an allowed root, or inside one
  local p="$1" r
  for r in ${ROOTS[@]+"${ROOTS[@]}"}; do [[ "${p}" == "${r}" ]] && return 0; done
  allowed "${p}"
}
docker_check() { # words[], flags[], j, name, n, cwd
  local x=$((j+1)) sub="" compose=0 svc="" y w hit=0 cargs=() pdir=""
  MSRC=(); MUNRES=0
  if (( compose == 0 )); then
    while (( x < n )); do case "${words[x]}" in --context|-c|--host|-H|--config|--log-level|-l|--tlscacert|--tlscert|--tlskey) x=$((x+2)) ;; -*) x=$((x+1)) ;; *) break ;; esac; done
    sub="${words[x]:-}"; x=$((x+1))
    if [[ "${sub}" == compose ]]; then compose=1; elif [[ "${sub}" == container ]]; then sub="${words[x]:-}"; x=$((x+1)); fi
  fi
  if (( compose == 1 )); then
    while (( x < n )); do case "${words[x]}" in
      -f|--file|--project-directory|-p|--project-name|--env-file|--profile|--ansi|--progress|--parallel)
        [[ "${flags[x+1]:-}" == *[vch]* ]] && MUNRES=1
        [[ "${words[x]}" == --project-directory ]] && pdir="${words[x+1]:-}"
        cargs+=("${words[x]}" "${words[x+1]:-}"); x=$((x+2)) ;;
      --*=*) [[ "${flags[x]}" == *[vch]* ]] && MUNRES=1; [[ "${words[x]}" == --project-directory=* ]] && pdir="${words[x]#*=}"; cargs+=("${words[x]}"); x=$((x+1)) ;;
      -*) cargs+=("${words[x]}"); x=$((x+1)) ;;
      *) break ;; esac; done
    sub="${words[x]:-}"; x=$((x+1))
  fi
  case "${sub}" in run|exec) ;; *) return 0 ;; esac   # rm, ps, build, …: no command runs in a container
  local from=${x}
  # Mounts, from anywhere among the arguments: an option the guard doesn't know can't hide one (#52 review F2).
  while (( x < n )); do
    w="${words[x]}"
    case "${w}" in
      -v|--volume) mount_v "${words[x+1]:-}" "${flags[x+1]:-}"; x=$((x+2)); continue ;;
      --volume=*) mount_v "${w#--volume=}" "${flags[x]}"; x=$((x+1)); continue ;;
      --mount) mount_m "${words[x+1]:-}" "${flags[x+1]:-}"; x=$((x+2)); continue ;;
      --mount=*) mount_m "${w#--mount=}" "${flags[x]}"; x=$((x+1)); continue ;;
      --volumes-from|--volumes-from=*) MUNRES=1 ;;
      -[A-Za-z]*v) mount_v "${words[x+1]:-}" "${flags[x+1]:-}"; x=$((x+2)); continue ;;   # a cluster ending in v (-itv)
      -v?*) mount_v "${w#-v}" "${flags[x]}" ;;
    esac
    x=$((x+1))
  done
  # The compose service: the first word after run's options (a misread fails closed: no such service).
  if (( compose == 1 )); then
    for (( x=from; x<n; x++ )); do
      case "${words[x]}" in
        -e|--env|-v|--volume|-w|--workdir|--entrypoint|--name|-u|--user|-p|--publish|-l|--label|--env-from-file|--pull|--cap-add|--cap-drop|--index) x=$((x+1)) ;;
        -*) ;;
        *) svc="${words[x]}"; break ;;
      esac
    done
  fi
  # Does the container command delete, or run a shell whose script the guard can't read? (#52 review F3)
  text_holds_delete "${words[*]:from}" && hit=1
  for (( y=from; y<n; y++ )); do
    w="${words[y]##*/}"
    if [[ "${SHELLS}" == *" ${w} "* ]]; then
      local sc="" z; for (( z=y+1; z<n; z++ )); do case "${words[z]}" in -*c*) sc="${words[z+1]:-}"; break ;; -*) ;; *) break ;; esac; done
      if [[ -z "${sc}" ]]; then hit=1; else text_holds_delete "${sc}" && hit=1; fi
    fi
  done
  (( hit )) || return 0
  [[ "${sub}" == exec ]] && deny "\`${name} exec\` runs a delete or a shell in a running container, whose mounts aren't on the command line; ${PLAIN}."
  if (( compose == 1 )); then
    local dir="${pdir:-${cwd}}" js
    [[ -n "${dir}" && -n "${svc}" ]] || deny "\`${name} compose run\` with a delete: the project folder or the service is unknown, so its mounts can't be resolved; ${PLAIN}."
    [[ "${dir}" == /* ]] || dir="${cwd}/${dir}"
    js="$(cd "${dir}" 2>/dev/null && docker compose ${cargs[@]+"${cargs[@]}"} config --format json 2>/dev/null)" || deny "\`docker compose run ${svc}\` with a delete: its mounts can't be read (docker compose config failed); ${PLAIN}."
    jq -e --arg s "${svc}" '.services[$s]' < <(printf '%s\n' "${js}") >/dev/null 2>&1 || deny "\`docker compose run ${svc}\` with a delete: no service ${svc} in the project, so its mounts can't be resolved; ${PLAIN}."
    local src; while IFS= read -r src; do [[ -n "${src}" ]] && mount_src "${src}" -; done < <(jq -r --arg s "${svc}" '.services[$s].volumes // [] | .[] | select(.type == "bind") | .source' < <(printf '%s\n' "${js}"))
  fi
  [[ ${MUNRES} -eq 1 ]] && deny "\`${name} ${sub}\` with a delete or a shell: a mount source can't be resolved; ${PLAIN}."
  load_roots
  for w in ${MSRC[@]+"${MSRC[@]}"}; do
    mount_ok "${w}" || deny "\`${name} ${sub}\` with a delete or a shell mounts ${w}, outside the allowed roots$(why)"
  done
  return 0
}

# ---- git hooks are never skipped (#72 D6) -------------------------------------
# An agent's `git push --no-verify` or `git commit --no-verify` (or `-n`, alone
# or in a bundle such as -anm) is denied: standards/hooks-and-checks.md forbids
# skipping a hook. Long options are matched by unique prefix as git does
# (--no-veri). git is found as the command word, or after a wrapper (env, nice,
# timeout, …). Global options (-C dir, -c k=v, …) are skipped; for commit, the
# value of -m/-F/-c/-C/-t (attached or the next word) and of the long options
# that take one is never read as a flag. A person can still bypass client
# hooks; server-side enforcement stays off by design (the standard says so).
# Same threat model as the deletes: it catches mistakes, not obfuscation.
NV_WRAPPERS=" env nice nohup command exec time timeout sudo stdbuf ionice caffeinate xargs "
nv_deny() { deny "\`git $1 --no-verify\` (or -n) skips the git hooks; an agent never bypasses a hook or a check (standards/hooks-and-checks.md, #72). Run it without the flag and fix what the hook reports."; }
nv_simple() { # words[], flags[] -> deny on git push|commit with --no-verify
  local n=${#words[@]} j g=-1 i a sub c
  j="$(cmdword)"
  (( j < n )) || return 0
  if [[ "${words[j]##*/}" == git ]]; then g=${j}
  elif [[ "${NV_WRAPPERS}" == *" ${words[j]##*/} "* ]]; then
    for (( i=j+1; i<n; i++ )); do [[ "${words[i]##*/}" == git ]] && { g=${i}; break; }; done
  fi
  (( g >= 0 )) || return 0
  i=$((g+1))
  while (( i < n )); do
    case "${words[i]}" in
      -C|-c|--git-dir|--work-tree|--namespace|--exec-path|--config-env|--super-prefix) i=$((i+2)) ;;
      -*) i=$((i+1)) ;;
      *) break ;;
    esac
  done
  sub="${words[i]:-}"
  case "${sub}" in push|commit) ;; *) return 0 ;; esac
  for (( i=i+1; i<n; i++ )); do
    a="${words[i]}"
    while [[ "${a}" == *')' ]]; do a="${a%)}"; done   # the tokenizer keeps a closing ) on the word (#72 review F1)
    [[ "${a}" == -- ]] && break
    if [[ "${a}" == --no-veri* && "--no-verify" == "${a}"* ]]; then nv_deny "${sub}"; fi
    [[ "${sub}" == commit ]] || continue
    case "${a}" in
      --message|--file|--author|--date|--reuse-message|--reedit-message|--fixup|--squash|--template|--cleanup|--trailer|--pathspec-from-file) i=$((i+1)) ;;
      --*) ;;
      -?*)
        for (( c=1; c<${#a}; c++ )); do
          case "${a:c:1}" in
            n) nv_deny commit ;;
            m|F|c|C|t) (( c + 1 == ${#a} )) && i=$((i+1)); break ;;   # the value: attached, or the next word
            S|u) break ;;                                              # an optional attached value
          esac
        done ;;
    esac
  done
  return 0
}
no_verify_check() { # command-string
  tokenize "$1"
  [[ ${TOKERR} -eq 1 ]] && return 0   # the shell can't parse it either
  local tok=(${TOK[@]+"${TOK[@]}"}) tokf=(${TOKF[@]+"${TOKF[@]}"}) total=${#TOK[@]} k=0 words=() flags=()
  while (( k <= total )); do
    if (( k == total )) || [[ "${tokf[k]}" == s ]]; then
      [[ ${#words[@]} -gt 0 ]] && nv_simple
      words=(); flags=(); k=$((k+1)); continue
    fi
    if [[ "${tokf[k]}" == r ]]; then k=$((k+2)); continue; fi
    words+=("${tok[k]}"); flags+=("${tokf[k]}"); k=$((k+1))
  done
}
[[ ${nv} -eq 1 ]] && no_verify_check "${cmd}"
[[ ${strict} -eq 1 ]] || exit 0

cwd=""; c0=""; [[ -n "${cwd0}" ]] && c0="$(real "${cwd0}")"
# The trigger again (#52): it can only narrow the fast path.
trigger "${cmd}"
[[ ${strict} -eq 1 ]] || exit 0
analyze "${cmd}" "${c0}"
exit 0
