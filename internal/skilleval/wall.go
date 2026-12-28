package skilleval

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/scratchclone"
)

// Wall gives the command prefix that runs a child unable to read any of the
// folders in hide, each a real, absolute path. An error means there is no wall
// here.
type Wall func(hide []string) (prefix []string, err error)

// ErrWall is a run that didn't start: the child could read the labels, or
// whether it could can't be told (#242).
var ErrWall = errors.New("the child isn't walled off from the labels; nothing was run")

// systemWall is macOS's sandbox-exec, which holds for the child and every
// process it starts. The profile takes the paths as parameters, so no path is
// read as profile text.
func systemWall(hide []string) ([]string, error) {
	if runtime.GOOS != "darwin" {
		return nil, fmt.Errorf("no wall on %s: only macOS's sandbox-exec is supported", runtime.GOOS)
	}
	prefix := []string{"/usr/bin/sandbox-exec"}
	rules := "(version 1)(allow default)"
	for i, p := range hide {
		prefix = append(prefix, "-D", fmt.Sprintf("HIDE%d=%s", i, p))
		rules += fmt.Sprintf(`(deny file* (subpath (param "HIDE%d")))`, i)
	}
	return append(prefix, "-p", rules), nil
}

// wallOff builds the wall around the skill, its labels and the repo they are
// in, then tries it: a child launched as the agent will be must read a control
// file and must fail to read each file that holds a label. Every other outcome
// is ErrWall.
func wallOff(ctx context.Context, dir string, o Opts) ([]string, error) {
	refuse := func(format string, a ...any) error {
		return fmt.Errorf("%w: %s", ErrWall, fmt.Sprintf(format, a...))
	}
	skill, err := realPath(dir)
	if err != nil {
		return nil, refuse("the skill's folder: %v", err)
	}
	labels, err := realPath(labelsDir(skill))
	if err != nil {
		return nil, refuse("the labels' folder: %v", err)
	}
	hide := []string{skill, labels}
	probes := []string{filepath.Join(labels, labelsFile)}
	switch _, err = os.Lstat(filepath.Join(labels, resultFile)); {
	case err == nil:
		probes = append(probes, filepath.Join(labels, resultFile))
	case !errors.Is(err, fs.ErrNotExist):
		return nil, refuse("the recorded result: %v", err)
	}
	for _, h := range o.Hide {
		p, hideErr := realPath(h)
		if hideErr != nil {
			return nil, refuse("a folder to hide: %v", hideErr)
		}
		hide = append(hide, p)
	}
	ds := []string{skill, labels}
	for i := 0; i < len(ds); i++ {
		d := ds[i]
		repo, head, repoErr := repoFolders(ctx, d)
		if repoErr != nil {
			return nil, refuse("the git data of %s: %v", d, repoErr)
		}
		hide = append(hide, repo...)
		if head != "" {
			probes = append(probes, head)
			// A scratch clone: the repo it was made from has the labels too.
			src, srcErr := scratchclone.Source(repo[0])
			if srcErr != nil {
				return nil, refuse("where the clone %s came from: %v", d, srcErr)
			}
			if src != "" && !slices.Contains(ds, src) {
				ds = append(ds, src)
			}
		}
	}
	slices.Sort(hide)
	slices.Sort(probes)
	hide, probes = slices.Compact(hide), slices.Compact(probes)

	wall := o.Wall
	if wall == nil {
		wall = systemWall
	}
	prefix, err := wall(hide)
	if err != nil {
		return nil, refuse("%v", err)
	}
	tmp, err := os.MkdirTemp("", "skilleval-")
	if err != nil {
		return nil, refuse("no folder to try it in: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	if tmp, err = realPath(tmp); err != nil {
		return nil, refuse("no folder to try it in: %v", err)
	}
	const sign = "a file the child may read\n"
	control := filepath.Join(tmp, "control")
	if err := os.WriteFile(control, []byte(sign), 0o600); err != nil {
		return nil, refuse("no control file: %v", err)
	}
	if got, err := try(ctx, prefix, tmp, control); err != nil || got != sign {
		return nil, refuse("can't tell what the child reads: it can't read the control file either (%v)", err)
	}
	for _, p := range probes {
		got, err := try(ctx, prefix, tmp, p)
		var exit *exec.ExitError
		switch {
		case err == nil || got != "":
			return nil, refuse("the child can read %s", p)
		case !errors.As(err, &exit) || exit.ExitCode() != 1:
			return nil, refuse("can't tell whether the child reads %s: %v", p, err)
		}
	}
	return prefix, nil
}

// try reads p in a child launched as the agent is. cat exits 1 for a file it
// can't read.
func try(ctx context.Context, prefix []string, tmp, p string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := child(ctx, prefix, tmp, []string{"/bin/cat", p})
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return out.String(), err
}

// child is how every process of a run starts, the probe's and the agent's:
// behind the wall, with no shell, in tmp.
func child(ctx context.Context, prefix []string, tmp string, argv []string) *exec.Cmd {
	argv = slices.Concat(prefix, argv)
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...) //nolint:gosec // G204: the wall, then the agent command the caller named
	cmd.Dir = tmp
	cmd.WaitDelay = time.Second
	return cmd
}

// repoFolders are the folders that hold the git repo dir is in: its git data
// and each of its worktrees, as the labels are in all of them. head is a file
// of the git data to try. No .git above dir is no repo; one that git can't
// read is an error.
func repoFolders(ctx context.Context, dir string) (folders []string, head string, err error) {
	for up := dir; ; up = filepath.Dir(up) {
		_, err = os.Lstat(filepath.Join(up, ".git"))
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, "", err
		}
		if up == filepath.Dir(up) {
			return nil, "", nil
		}
	}
	common, err := git(ctx, dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return nil, "", err
	}
	trees, err := git(ctx, dir, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, "", err
	}
	paths := []string{strings.TrimSuffix(common, "\n")}
	for l := range strings.SplitSeq(trees, "\x00") {
		if p, ok := strings.CutPrefix(l, "worktree "); ok {
			paths = append(paths, p)
		}
	}
	for i, p := range paths {
		r, err := realPath(p)
		if i > 0 && errors.Is(err, fs.ErrNotExist) {
			continue // a worktree whose folder is gone
		}
		if err != nil {
			return nil, "", err
		}
		folders = append(folders, r)
	}
	return folders, filepath.Join(folders[0], "HEAD"), nil
}

// git reads the repo dir is in, whoever owns it, with no repo named by the
// caller's environment.
func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "safe.directory=*", "-C", dir}, args...)...) //nolint:gosec // G204: fixed git reads of the skill's own repo
	cmd.Env = slices.DeleteFunc(os.Environ(), func(v string) bool {
		return strings.HasPrefix(v, "GIT_DIR=") || strings.HasPrefix(v, "GIT_WORK_TREE=") || strings.HasPrefix(v, "GIT_COMMON_DIR=")
	})
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, oneLine(stderr.String()))
	}
	return string(out), nil
}

// realPath is p absolute, with no link in it.
func realPath(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}
