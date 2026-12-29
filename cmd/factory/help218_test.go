package main

import (
	"bytes"
	"context"
	"regexp"
	"slices"
	"strings"
	"testing"

	runloop "github.com/ae-lexs/ai-software-factory/internal/run"
	"github.com/ae-lexs/ai-software-factory/internal/runattempt"
)

var (
	// A flag named anywhere in a text.
	flagRE = regexp.MustCompile(`(?:^|[^A-Za-z0-9_-])(--[a-z][a-z-]*)`)
	// A flag's own entry in a help text: at most two spaces, the flag, then
	// its value's name or the gap before the entry's text.
	entryRE = regexp.MustCompile(`(?m)^ {0,2}(--[a-z][a-z-]*)(?: +[A-Z]+\b| {2,})`)
)

// flagProblems is every way help disagrees with the flags its command
// accepts. The synopsis (the text before the first flag's entry) and the
// entries each name exactly those flags. Any other flag in the text belongs
// to another command and is in foreign; an entry of foreign that the text
// doesn't name, or that the command accepts, is a problem too.
func flagProblems(help string, accepted, foreign []string) []string {
	var ps []string
	names := func(re *regexp.Regexp, s string) map[string]bool {
		m := map[string]bool{}
		for _, x := range re.FindAllStringSubmatch(s, -1) {
			m[x[1]] = true
		}
		return m
	}
	synopsis := help
	if at := entryRE.FindStringIndex(help); at != nil {
		synopsis = help[:at[0]]
	}
	for where, got := range map[string]map[string]bool{"synopsis": names(flagRE, synopsis), "entries": names(entryRE, help)} {
		for _, f := range accepted {
			if !got[f] {
				ps = append(ps, "the "+where+" lacks "+f)
			}
		}
		for f := range got {
			if !slices.Contains(accepted, f) {
				ps = append(ps, "the "+where+" has "+f+", which the command refuses")
			}
		}
	}
	all := names(flagRE, help)
	for f := range all {
		if !slices.Contains(accepted, f) && !slices.Contains(foreign, f) {
			ps = append(ps, "the text names "+f+", which the command refuses and the test doesn't give to another command")
		}
	}
	for _, f := range foreign {
		if !all[f] || slices.Contains(accepted, f) {
			ps = append(ps, f+" is listed as another command's flag and isn't one in this text")
		}
	}
	slices.Sort(ps)
	return ps
}

// #218 (a): each help text names every flag its command accepts, and no
// other. The flags are the parsers' own tables, plus --help, which main reads.
func TestHelpNamesTheFlags(t *testing.T) {
	for name, c := range map[string]struct {
		flags   []string
		foreign []string
	}{
		"run": {runloop.Flags(), []string{
			"--late", "--wait", // merge-checks.sh
			"--local",                  // git clone
			"--no-session-persistence", // claude
			"--repo",                   // gate-check.sh
			"--resume",                 // run-attempt
		}},
		"run-attempt": {runattempt.Flags(), []string{
			"--attempt",  // session-check
			"--bare",     // claude, never passed
			"--deadline", // hook clock
			"--local",    // git clone
			"--no-session-persistence", "--output-format", "--permission-mode", "--permission-prompts",
			"--setting-sources", "--settings", "--strict-mcp-config", "--tools", // claude
			"--record", // shell-prefix
		}},
	} {
		t.Run(name, func(t *testing.T) {
			var out, errb bytes.Buffer
			if code := run(context.Background(), []string{name, "--help"}, mapEnv{}, strings.NewReader(""), &out, &errb); code != 0 || errb.Len() != 0 {
				t.Fatalf("--help: exit %d stderr %q", code, errb.String())
			}
			if len(c.flags) == 0 {
				t.Fatal("the parser gives no flags")
			}
			for _, p := range flagProblems(out.String(), append([]string{"--help"}, c.flags...), c.foreign) {
				t.Error(p)
			}
		})
	}
}

// The check itself: each kind of disagreement is found, and a text that
// agrees gives none.
func TestFlagProblems(t *testing.T) {
	good := "usage: x --a FILE [--b]\n--a FILE  the file\n--b       more, as y --other does\n"
	for name, c := range map[string]struct {
		help              string
		accepted, foreign []string
		want              string
	}{
		"agrees":                   {good, []string{"--a", "--b"}, []string{"--other"}, ""},
		"a flag the text lacks":    {good, []string{"--a", "--b", "--c"}, []string{"--other"}, "the entries lacks --c; the synopsis lacks --c"},
		"no entry":                 {strings.Replace(good, "--b       more", "and more", 1), []string{"--a", "--b"}, []string{"--other"}, "the entries lacks --b"},
		"a flag refused":           {good, []string{"--a"}, []string{"--b", "--other"}, "the entries has --b, which the command refuses; the synopsis has --b, which the command refuses"},
		"a flag nobody has":        {good, []string{"--a", "--b"}, nil, "the text names --other, which the command refuses and the test doesn't give to another command"},
		"a foreign flag not there": {good, []string{"--a", "--b"}, []string{"--gone", "--other"}, "--gone is listed as another command's flag and isn't one in this text"},
		"no entries at all":        {"usage: x --a FILE", []string{"--a"}, nil, "the entries lacks --a"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := strings.Join(flagProblems(c.help, c.accepted, c.foreign), "; "); got != c.want {
				t.Fatalf("got  %q\nwant %q", got, c.want)
			}
		})
	}
}
