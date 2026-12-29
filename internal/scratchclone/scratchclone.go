// Package scratchclone makes and removes the working copies of an attempt: a
// local clone in the scratch folder, never a git worktree (#290). A sandboxed
// session can't write a clone's .git/worktrees, so a worktree can't be made
// there; a clone has a git folder of its own. The objects are copied, not
// hard-linked: git in the clone touches the files of objects it already has,
// and through a link that writes in the source's git folder.
package scratchclone

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// hooksDir is where the factory and its target repos keep their hooks, in
// their tree (`make hooks` points core.hooksPath at it).
const hooksDir = ".githooks"

// marker is a file in the clone's git folder that holds the clone's own path
// and, on a second line, its source's. Remove takes a clone only with it, so a
// clone made by hand, moved or copied is never removed.
const marker = "factory-clone"

// built is the binary make install puts in a factory clone. git ignores it, and
// it is made from the clone's commit, so Remove doesn't keep a clone for it.
const built = "bin/factory"

// New clones the repo at src to dir, which must not be there yet, and checks
// out rev, detached. The clone fetches from and pushes to src's own origin (GitHub),
// has the origin/* branches src last fetched, and no local branch. It runs the
// hooks in its tree's .githooks folder, whether or not src has them enabled; a repo
// without that folder keeps the hooks src runs. src is only read. A clone that
// can't be finished is removed.
func New(ctx context.Context, src, dir, rev string) (err error) {
	if _, serr := os.Lstat(dir); !errors.Is(serr, os.ErrNotExist) {
		return fmt.Errorf("%s is there already", dir)
	}
	url, err := git(ctx, src, "config", "--get", "remote.origin.url")
	if err != nil {
		return fmt.Errorf("%s has no origin: %w", src, err)
	}
	hooks, err := hooksPath(ctx, src, rev)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(dir), 0o750); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(dir)
		}
	}()
	if _, err = git(ctx, src, "clone", "--quiet", "--local", "--no-hardlinks", "--no-tags", "--no-checkout", src, dir); err != nil {
		return err
	}
	// The clone took src for its origin, and src's local branches for origin/*.
	// Both are replaced: the branches first, while origin is still src.
	for _, a := range [][]string{
		{"remote", "set-head", "origin", "--delete"},
		{"fetch", "--quiet", "--prune", "--no-tags", src, "+refs/remotes/origin/*:refs/remotes/origin/*", "^refs/remotes/origin/HEAD"},
		{"config", "remote.origin.url", url},
		{"config", "core.hooksPath", hooks},
		{"checkout", "--quiet", "--detach", rev},
	} {
		if _, err = git(ctx, dir, a...); err != nil {
			return err
		}
	}
	bs, err := git(ctx, dir, "for-each-ref", "--format=%(refname:lstrip=2)", "refs/heads")
	if err != nil {
		return err
	}
	for _, b := range strings.Fields(bs) {
		if _, err = git(ctx, dir, "branch", "--quiet", "-D", b); err != nil {
			return err
		}
	}
	// The reflog starts here: what Remove finds in it was made in this clone.
	if _, err = git(ctx, dir, "reflog", "expire", "--expire=now", "--all"); err != nil {
		return err
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	if src, err = filepath.Abs(src); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, ".git", marker), []byte(real+"\n"+src+"\n"), 0o600)
}

// Source is the repo that the clone with the git folder gitDir was made from,
// or "" when New didn't make it.
func Source(gitDir string) (string, error) {
	b, err := os.ReadFile(filepath.Join(gitDir, marker)) //nolint:gosec // G304: the clone's own marker
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	_, rest, _ := strings.Cut(string(b), "\n")
	src := strings.TrimSuffix(rest, "\n")
	if !filepath.IsAbs(src) {
		return "", fmt.Errorf("%s in %s names no source", marker, gitDir)
	}
	return src, nil
}

// Make is New, and Clear is Remove, for a caller that has no context: factory
// run, as with netcall.Bounded. They run local git commands only.
//
// go-skill: G-CTX-1: the run loop that calls them has no context to pass on.
func Make(src, dir, rev string) error { return New(context.Background(), src, dir, rev) }

// Clear is Remove without a context (Make).
//
// go-skill: G-CTX-1: as Make.
func Clear(scratch, dir string) error { return Remove(context.Background(), scratch, dir) }

// hooksPath is the clone's core.hooksPath.
func hooksPath(ctx context.Context, src, rev string) (string, error) {
	tree, err := git(ctx, src, "ls-tree", "--name-only", rev, hooksDir+"/")
	if err != nil {
		return "", err
	}
	if tree != "" {
		return hooksDir, nil
	}
	return git(ctx, src, "rev-parse", "--path-format=absolute", "--git-path", "hooks")
}

// Remove deletes the clone at dir. It refuses, and deletes nothing, unless
// New made it, it is inside the folder scratch, and nothing in it would be
// lost: no uncommitted or untracked file, none that git ignores but the binary
// that make install builds (a log or a local settings file is nowhere else), and
// every commit made in it, a stash or an abandoned one included, on origin as
// the clone last saw it.
func Remove(ctx context.Context, scratch, dir string) error {
	root, err := filepath.EvalSymlinks(scratch)
	if err != nil {
		return err
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	if rel, rerr := filepath.Rel(root, real); rerr != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("%s is not in the scratch folder %s", dir, scratch)
	}
	b, err := os.ReadFile(filepath.Join(real, ".git", marker)) //nolint:gosec // G304: the clone's own marker
	if own, _, _ := strings.Cut(string(b), "\n"); err != nil || own != real {
		return fmt.Errorf("the factory didn't make the clone %s", dir)
	}
	st, err := git(ctx, real, "status", "--porcelain", "--untracked-files=normal")
	if err != nil {
		return err
	}
	if st != "" {
		return fmt.Errorf("%s has uncommitted files", dir)
	}
	ign, err := git(ctx, real, "status", "--porcelain", "--untracked-files=all", "--ignored=traditional", "--", ":/", ":(top,exclude)"+built)
	if err != nil {
		return err
	}
	if ign != "" {
		first, _, _ := strings.Cut(ign, "\n")
		return fmt.Errorf("%s has files that git ignores (%s)", dir, strings.TrimPrefix(first, "!! "))
	}
	left, err := git(ctx, real, "rev-list", "--max-count=1", "--all", "--reflog", "HEAD", "--not", "--remotes=origin")
	if err != nil {
		return err
	}
	if left != "" {
		return fmt.Errorf("%s has a commit that is not on origin (%s)", dir, left)
	}
	return os.RemoveAll(real)
}

// git runs git in dir without the caller's GIT_* variables: an exported
// GIT_DIR would point it at another repo.
func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...) //nolint:gosec // G204: git, with arguments this file fixes
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}
