// Package sandbox builds the Claude Code sandbox block of one child's settings
// overlay (factory#51, revision 2): the OS-level read and write scope of
// every Bash command the child runs, and of everything those commands start.
//
// It is built per launch from the local config's roots; no path is stored in
// the repo. User settings are never read or written here (#51 D-A, #69).
//
// What the live probes on 2026-12-12 showed, and the block therefore does
// (factory#51 comment on the probes, p1-p7):
//   - A sandboxed command's TMPDIR is Claude Code's own temp folder,
//     /tmp/claude-<uid>, whatever the launcher sets, and Claude Code lets it
//     be written outside allowWrite. denyWrite on it closes that (p4a, p6).
//   - The child's working folder is writable whatever allowWrite says, and a
//     denyWrite beats an allowWrite under it (p4a, p4b). So the working folder
//     is itself a write root, and must not overlap a denied root (p7).
//   - With the sandbox unavailable, the child does not exit at startup: each
//     Bash command fails closed instead (exit 71, p5).
package sandbox

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Roots are the folders a reviewer's block is built from. Every one is an
// absolute path to an existing folder, except ChildScratch, whose parent must
// exist (the launcher makes it).
type Roots struct {
	NotesRepo    string // FACTORY_NOTES_REPO: denied read and write (#140 D3)
	Scratch      string // FACTORY_SCRATCH_ROOT, the coordinator scratch: denied read and write
	Clone        string // the factory clone: denied read and write (the snapshot is a separate folder)
	Workdir      string // the child's working folder (for a reviewer, its out/): a write root
	ChildScratch string // the child's own scratch, holding its tmp/: a write root
	UserTemp     string // the per-user temp folder: denied write (revision 1 D2, #69)
	ClaudeTemp   string // Claude Code's sandbox temp folder, /tmp/claude-<uid>: denied write (p4a)
	Home         string // the home folder ($HOME): never a root
	AccountHome  string // the account's home folder (from the user database): never a root (review 1 F5)
}

// Block is the overlay's `sandbox` block (Claude Code settings, "Configure
// sandboxing"). Empty lists are written as [], never null.
type Block struct {
	Enabled                  bool       `json:"enabled"`
	FailIfUnavailable        bool       `json:"failIfUnavailable"`
	AllowUnsandboxedCommands bool       `json:"allowUnsandboxedCommands"`
	ExcludedCommands         []string   `json:"excludedCommands"`
	Filesystem               Filesystem `json:"filesystem"`
	Network                  Network    `json:"network"`
}

// Filesystem is sandbox.filesystem.
type Filesystem struct {
	DenyRead   []string `json:"denyRead"`
	AllowWrite []string `json:"allowWrite"`
	DenyWrite  []string `json:"denyWrite"`
}

// Network is sandbox.network.
type Network struct {
	AllowedDomains []string `json:"allowedDomains"`
}

// Error is a refusal: the caller exits 3 (not ready), naming the root.
type Error struct{ Msg string }

func (e *Error) Error() string { return e.Msg }

func refuse(format string, a ...any) error { return &Error{fmt.Sprintf(format, a...)} }

type root struct {
	name, path string
	mayBeNew   bool // only the parent must exist
	real       string
}

// ForRole returns the block for role. Only `reviewer` exists (#140's first
// use, #51 D1-D3): no network, no excluded command; Bash may read anything
// but the three denied roots and may write only the working folder and the
// child's scratch.
func ForRole(role string, r Roots) (Block, error) {
	if role != "reviewer" {
		return Block{}, refuse("sandbox: unknown role %q (only reviewer)", role)
	}
	deny := []*root{
		{name: "the notes repo (FACTORY_NOTES_REPO)", path: r.NotesRepo},
		{name: "the coordinator scratch (FACTORY_SCRATCH_ROOT)", path: r.Scratch},
		{name: "the factory clone", path: r.Clone},
	}
	temps := []*root{
		{name: "the per-user temp folder", path: r.UserTemp},
		{name: "Claude Code's sandbox temp folder", path: r.ClaudeTemp},
	}
	writes := []*root{
		{name: "the working folder", path: r.Workdir},
		{name: "the child's scratch", path: r.ChildScratch, mayBeNew: true},
	}
	if r.Home == "" {
		return Block{}, refuse("sandbox: the home folder is not set")
	}
	home, err := os.Stat(r.Home)
	if err != nil {
		return Block{}, refuse("sandbox: the home folder %s can't be read: %v", r.Home, err)
	}
	denied := slices.Concat(deny, temps)
	for _, x := range slices.Concat(denied, writes) {
		if x.real, err = resolve(x); err != nil {
			return Block{}, err
		}
		if fi, serr := os.Stat(x.real); serr == nil && (x.real == "/" || os.SameFile(fi, home)) {
			return Block{}, refuse("sandbox: %s %s is / or the home folder; a root that wide is refused", x.name, x.path)
		}
	}
	// A write root may not be, hold or sit inside any denied root: a denyWrite
	// silently beats an allowWrite under it (p4b), and a write root inside a
	// denied read root would let the child write what it can't read back.
	for _, w := range writes {
		for _, d := range denied {
			if overlap(w.real, d.real) {
				return Block{}, refuse("sandbox: %s %s overlaps the denied root %s %s", w.name, w.path, d.name, d.path)
			}
		}
	}
	b := Block{
		Enabled: true, FailIfUnavailable: true, AllowUnsandboxedCommands: false,
		ExcludedCommands: []string{},
		Network:          Network{AllowedDomains: []string{}},
	}
	for _, d := range deny {
		b.Filesystem.DenyRead = add(b.Filesystem.DenyRead, d.real)
	}
	for _, d := range slices.Concat(temps, deny) {
		b.Filesystem.DenyWrite = add(b.Filesystem.DenyWrite, d.real)
	}
	for _, w := range writes {
		b.Filesystem.AllowWrite = add(b.Filesystem.AllowWrite, w.real)
	}
	return b, nil
}

// resolve returns the root's real path (symlinks followed). A root must be an
// absolute path to a folder; one marked mayBeNew may be missing if its parent
// is a folder.
func resolve(x *root) (string, error) {
	if x.path == "" {
		return "", refuse("sandbox: %s is not set", x.name)
	}
	if !filepath.IsAbs(x.path) {
		return "", refuse("sandbox: %s %q is not an absolute path", x.name, x.path)
	}
	p, err := filepath.EvalSymlinks(x.path)
	if err != nil && x.mayBeNew && os.IsNotExist(err) {
		parent, perr := filepath.EvalSymlinks(filepath.Dir(x.path))
		if perr != nil {
			return "", refuse("sandbox: %s %s can't be resolved: %v", x.name, x.path, perr)
		}
		if fi, serr := os.Stat(parent); serr != nil || !fi.IsDir() {
			return "", refuse("sandbox: %s %s: its parent is not a folder", x.name, x.path)
		}
		return filepath.Join(parent, filepath.Base(x.path)), nil
	}
	if err != nil {
		return "", refuse("sandbox: %s %s can't be resolved: %v", x.name, x.path, err)
	}
	fi, err := os.Stat(p)
	if err != nil {
		return "", refuse("sandbox: %s %s can't be read: %v", x.name, x.path, err)
	}
	if !fi.IsDir() {
		return "", refuse("sandbox: %s %s is not a folder", x.name, x.path)
	}
	return p, nil
}

// overlap reports whether a is b, or one holds the other. It compares file
// identity for each existing folder on the way up, never path text, so a
// differently-cased spelling of the same folder on a case-insensitive file
// system is caught (#137 review 2 F1).
func overlap(a, b string) bool { return inside(a, b) || inside(b, a) }

// inside reports whether p is root or under it. A part of p that doesn't
// exist yet (the child's scratch) is skipped on the way up.
func inside(p, root string) bool {
	ri, err := os.Stat(root)
	if err != nil {
		return false
	}
	for q := p; ; q = filepath.Dir(q) {
		if fi, err := os.Stat(q); err == nil && os.SameFile(fi, ri) {
			return true
		}
		if filepath.Dir(q) == q {
			return false
		}
	}
}

// add appends every spelling of p not already in list.
func add(list []string, p string) []string {
	for _, s := range spellings(p) {
		if !slices.Contains(list, s) {
			list = append(list, s)
		}
	}
	return list
}

// spellings is p and, for a macOS system folder reached through /private
// (tmp, var, etc), its other spelling: the sandbox is given both, as revision
// 1 D2 did for the temp deny.
func spellings(p string) []string {
	for _, top := range []string{"tmp", "var", "etc"} {
		if p == "/private/"+top || strings.HasPrefix(p, "/private/"+top+"/") {
			return []string{p, strings.TrimPrefix(p, "/private")}
		}
		if p == "/"+top || strings.HasPrefix(p, "/"+top+"/") {
			return []string{p, "/private" + p}
		}
	}
	return []string{p}
}
