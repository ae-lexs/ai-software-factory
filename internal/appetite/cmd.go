package appetite

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/config"
)

// Help is `factory appetite --help`.
const Help = `usage: scripts/appetite.sh item OWNER/REPO#N | MANIFEST
       scripts/appetite.sh report [OWNER/REPO...]
       scripts/appetite.sh post MANIFEST

item      one item's appetite against its actual time, by stage, as Markdown.
          It holds numbers only, so it can go on a public issue.
report    how well the appetites held, over every closed item of the repos
          named, or of every configured one. Each closed item is in one row:
          scored, or not scored and why.
post      item's text as a comment on the item's issue, and on its pull request
          when it has one. manifest.sh runs it when an item goes to done.

Actual is the time a session held the item: from each claim to its release, by
the rows claim.sh writes in the manifest's log. A half day is 4 hours, 1 day 8,
2 days 16. "Right size" means that the appetite is the smallest that holds the
actual. item and report write nothing.

Exit 0: done. 1: a manifest can't be read or measured (named; report still
prints the rest). 2: usage. 3: refused: the config, a work root, or the pin.
`

var (
	refRE    = regexp.MustCompile(`^([\w.-]+/[\w.-]+)#([1-9][0-9]*)$`)
	numberRE = regexp.MustCompile(`^[1-9][0-9]*$`)
)

// Run is `factory appetite`, without post, which is the wrapper's own.
func Run(args []string, env config.Env, now time.Time, stdout, stderr io.Writer) int {
	usage := func() int {
		fmt.Fprint(stderr, Help)
		return config.Usage
	}
	if len(args) == 0 {
		return usage()
	}
	switch {
	case args[0] == "item" && len(args) == 2 && strings.HasSuffix(args[1], "/manifest.md"):
		return item(args[1], now, stdout, stderr)
	case args[0] == "item" && len(args) == 2 && refRE.MatchString(args[1]):
		m := refRE.FindStringSubmatch(args[1])
		repos, code := configured(env, []string{m[1]}, stderr)
		if code != config.OK {
			return code
		}
		return item(filepath.Join(repos[0].Root, m[2], "manifest.md"), now, stdout, stderr)
	case args[0] == "report":
		repos, code := configured(env, args[1:], stderr)
		if code != config.OK {
			return code
		}
		return report(repos, now, stdout, stderr)
	}
	return usage()
}

func configured(env config.Env, names []string, stderr io.Writer) ([]config.Repo, int) {
	refuse := func(format string, a ...any) ([]config.Repo, int) {
		fmt.Fprintf(stderr, "appetite: REFUSED "+format+"\n", a...)
		return nil, config.Refused
	}
	c, err := config.Load(config.Path(env), env)
	if err != nil {
		return refuse("%v", err)
	}
	if len(c.Repos) == 0 {
		return refuse("no repo is configured")
	}
	if len(names) == 0 {
		return c.Repos, config.OK
	}
	var out []config.Repo
	for _, n := range names {
		i := slices.IndexFunc(c.Repos, func(r config.Repo) bool { return strings.EqualFold(r.Name, n) })
		if i < 0 {
			return refuse("%s isn't in FACTORY_REPOS", n)
		}
		out = append(out, c.Repos[i])
	}
	return out, config.OK
}

func item(path string, now time.Time, stdout, stderr io.Writer) int {
	it, err := Read(path, now)
	if err != nil {
		fmt.Fprintf(stderr, "appetite: %v\n", err)
		return 1
	}
	comment(stdout, it)
	return config.OK
}

func report(repos []config.Repo, now time.Time, stdout, stderr io.Writer) int {
	r := &result{notBuilt: map[string]int{}}
	for _, repo := range repos {
		ents, err := os.ReadDir(repo.Root)
		if err != nil {
			fmt.Fprintf(stderr, "appetite: REFUSED the work root of %s can't be read: %v\n", repo.Name, err)
			return config.Refused
		}
		for _, e := range ents {
			if !numberRE.MatchString(e.Name()) {
				continue
			}
			it, err := Read(filepath.Join(repo.Root, e.Name(), "manifest.md"), now)
			if err == nil && !strings.EqualFold(it.Repo, repo.Name) {
				err = fmt.Errorf("%w: it is in the work root of %s and says %s", errManifest, repo.Name, it.Repo)
			}
			if err != nil {
				r.bad = append(r.bad, fmt.Sprintf("%s#%s: %v", repo.Name, e.Name(), err))
				continue
			}
			r.add(it)
		}
	}
	r.print(stdout)
	for _, b := range r.bad {
		fmt.Fprintf(stderr, "appetite: not counted, %s\n", b)
	}
	if len(r.bad) > 0 {
		return 1
	}
	return config.OK
}
