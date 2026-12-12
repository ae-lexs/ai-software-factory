// Package sandbox builds the Claude Code sandbox block for a child's
// settings overlay (factory#51). Red stub.
package sandbox

import "errors"

// Roots are the folders a fragment is built from.
type Roots struct {
	NotesRepo, Scratch, Clone, Workdir, ChildScratch, UserTemp, ClaudeTemp, Home string
}

// Block is the overlay's sandbox block.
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

// Error is a refusal.
type Error struct{ Msg string }

func (e *Error) Error() string { return e.Msg }

// ForRole is not built yet.
func ForRole(string, Roots) (Block, error) { return Block{}, errors.New("not built") }

func spellings(p string) []string { return []string{p} }
