# shellcheck shell=bash
# Fixture helpers for scripts/tests/pin-bump-check.test.sh (#167). Sourced; the
# caller sets T (its temp folder) first.
#
#   yaml VERSION        a factory.yaml holding that pin, on stdout
#   repo NAME           a new fixture repo at ${T}/r<n>-NAME: main holds
#                       factory.yaml at 0.1.0 and some Go, checked out on branch
#                       work. Sets r to its path; prints nothing
#   commit DIR MSG      git add -A and commit in DIR
#   stage_blob DIR PATH put a one-line Go file at PATH in DIR's index only (no
#                       worktree file), so the path's case is git's, not the
#                       file system's
#   commit_staged DIR MSG  commit what is staged in DIR
#   run CMD...          run CMD with stdout discarded; stop if it fails
#
# Every step is checked and a failed one stops the whole suite (exit 2, "fixture:
# STOPPED."), so no later step runs on a half-built fixture (K3; #167 review
# attempt 2 F1: a failed commit printed git output that a caller then used as a
# relative path, and the next commit landed in the real checkout). repo sets r
# instead of printing it, so it never runs in a $( ) subshell whose exit would
# end only the subshell. commit, stage_blob and commit_staged act only on the
# top level of a git repo under T; anything else stops the suite before git runs.
# The helpers also stop before git runs while the environment holds a GIT_*
# variable other than the author and committer identity, GIT_CONFIG_NOSYSTEM and
# GIT_CONFIG_GLOBAL=/dev/null: git follows GIT_DIR, GIT_WORK_TREE,
# GIT_INDEX_FILE, GIT_CONFIG_COUNT and the rest whatever folder `git -C` names
# (#167 review attempt 3 F1). An allow-list, so a variable this list doesn't
# know stops too (K1).

stop() { echo "fixture: STOPPED. $*" >&2; exit 2; }
run() { "$@" >/dev/null || stop "step failed: $*"; }

yaml() { printf 'stages: {}\ntooling:\n  factory:\n    version: %s\n' "$1"; }

# git_env_ok: stop while an exported GIT_* variable could point git elsewhere.
git_env_ok() {
  local names v
  names="$(compgen -e)" || stop "can't list the environment"
  while IFS= read -r v; do
    case "${v}" in
      GIT_AUTHOR_NAME|GIT_AUTHOR_EMAIL|GIT_COMMITTER_NAME|GIT_COMMITTER_EMAIL|GIT_CONFIG_NOSYSTEM) ;;
      GIT_CONFIG_GLOBAL) [[ "${GIT_CONFIG_GLOBAL}" == /dev/null ]] || stop "GIT_CONFIG_GLOBAL is not /dev/null" ;;
      GIT_*) stop "${v} is set: git would follow it out of T (unset it)" ;;
    esac
  done <<<"${names}"
}

# in_t DIR: stop unless no GIT_* variable redirects git, and DIR is absolute,
# under T (resolved) and its repo's top level.
in_t() {
  local d t top
  git_env_ok
  [[ -n "${T:-}" && "${T}" == /* && -d "${T}" ]] || stop "T is not set to a folder"
  [[ "$1" == /* ]] || stop "not an absolute path: $1"
  t="$(cd "${T}" && pwd -P)" || stop "can't resolve T"
  d="$(cd "$1" 2>/dev/null && pwd -P)" || stop "not a folder: $1"
  [[ "${d}" == "${t}"/* ]] || stop "outside T: $1"
  top="$(git -C "${d}" rev-parse --show-toplevel 2>/dev/null)" || stop "not a git repo: $1"
  top="$(cd "${top}" && pwd -P)" || stop "can't resolve the top level of $1"
  [[ "${top}" == "${d}" ]] || stop "not its repo's top level: $1 (top level ${top})"
}

n=0
repo() {
  local name="$1" f
  git_env_ok
  [[ -n "${name}" && "${name}" != */* ]] || stop "bad repo name: ${name}"
  [[ -n "${T:-}" && "${T}" == /* && -d "${T}" ]] || stop "T is not set to a folder"
  n=$((n+1)); r="${T}/r${n}-${name}"
  mkdir "${r}" || stop "can't create ${r} (exists?)"
  run mkdir -p "${r}/cmd/factory" "${r}/internal/x" "${r}/scripts"
  run git -C "${r}" init -q -b main
  in_t "${r}"
  yaml 0.1.0 >"${r}/factory.yaml" || stop "write factory.yaml in ${r}"
  for f in cmd/factory/main.go:'package main' internal/x/x.go:'package x' go.mod:'module example.invalid/f' \
    go.sum: scripts/a.sh:'#!/usr/bin/env bash' README.md:readme; do
    printf '%s\n' "${f#*:}" >"${r}/${f%%:*}" || stop "write ${f%%:*} in ${r}"
  done
  commit "${r}" base
  run git -C "${r}" checkout -q -b work
}
commit() {
  in_t "$1"
  run git -C "$1" add -A
  run git -C "$1" commit -q -m "$2"
}
stage_blob() {
  local h
  in_t "$1"
  h="$(printf 'package x\n' | git -C "$1" hash-object -w --stdin)" || stop "hash-object in $1"
  run git -C "$1" update-index --add --cacheinfo "100644,${h},$2"
}
commit_staged() {
  in_t "$1"
  run git -C "$1" commit -q -m "$2"
}
