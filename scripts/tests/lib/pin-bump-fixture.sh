# shellcheck shell=bash
# Fixture helpers for scripts/tests/pin-bump-check.test.sh (#167). Sourced; the
# caller sets T (its temp folder) first.
#
#   yaml VERSION        a factory.yaml holding that pin, on stdout
#   repo NAME           a fixture repo under T: main holds factory.yaml at 0.1.0
#                       and some Go, checked out on branch work; prints its path
#   commit DIR MSG      git add -A and commit in DIR
#   stage_blob DIR PATH put a one-line Go file at PATH in DIR's index only (no
#                       worktree file), so the path's case is git's, not the
#                       file system's
#   commit_staged DIR MSG  commit what is staged in DIR

yaml() { printf 'stages: {}\ntooling:\n  factory:\n    version: %s\n' "$1"; }

n=0
repo() {
  n=$((n+1)); local r="${T}/r${n}-$1"
  mkdir -p "${r}/cmd/factory" "${r}/internal/x" "${r}/scripts"
  git -C "${r}" init -q -b main
  yaml 0.1.0 >"${r}/factory.yaml"
  printf 'package main\n' >"${r}/cmd/factory/main.go"
  printf 'package x\n' >"${r}/internal/x/x.go"
  printf 'module example.invalid/f\n' >"${r}/go.mod"
  printf '\n' >"${r}/go.sum"
  printf '#!/usr/bin/env bash\n' >"${r}/scripts/a.sh"
  printf 'readme\n' >"${r}/README.md"
  git -C "${r}" add -A && git -C "${r}" commit -q -m base
  git -C "${r}" checkout -q -b work
  printf '%s' "${r}"
}
commit() { git -C "$1" add -A && git -C "$1" commit -q -m "$2"; }
stage_blob() {
  local h
  h="$(printf 'package x\n' | git -C "$1" hash-object -w --stdin)"
  git -C "$1" update-index --add --cacheinfo "100644,${h},$2"
}
commit_staged() { git -C "$1" commit -q -m "$2"; }
