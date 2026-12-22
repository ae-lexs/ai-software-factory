// Package skillcheck holds no code: its test is the citation check of the Go
// skill, skills/go/SKILL.md (factory#149). Every rule cites a chapter of the
// vendored Go Senior-Level Handbook at the pinned commit, under a heading the
// chapter has, no two rules share an ID, and every linter the skill relies on
// is enabled in .golangci.yml.
package skillcheck

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"unicode"

	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

const (
	// pin is the handbook commit every source names. Moving it is a change of
	// the skill, with its own changelog row.
	pin = "010b9b9"
	// bookDir is the vendored handbook, from the repo's root.
	bookDir = "third_party/go-senior-level-handbook"
	// quickReference is the chapter that states seven rules no other does.
	quickReference = "09_QUICK_REFERENCE.md"
	quickMark      = "(quick reference only)"
)

var (
	rulesHeader   = []string{"ID", "Rule", "Kind", "Source", "Doesn't apply when"}
	checkedHeader = []string{"ID", "Rule", "Kind", "Check", "Config line", "Source", "Doesn't apply when"}

	idRE      = regexp.MustCompile(`^G-(?:PHIL|TYPE|DATA|ERR|CTX|CONC|SHUT|TEST|PKG)-[1-9][0-9]*$`)
	chapterRE = regexp.MustCompile(`^[0-9]{2}_[A-Z_]+\.md$`)
	// A citation: [`FILE#HEADING`](LINK) at `COMMIT`.
	citeRE    = regexp.MustCompile("^\\[`([^`#]+)#([^`]+)`\\]\\(([^)]+)\\) at `([0-9a-f]+)`$")
	headingRE = regexp.MustCompile(`^#{1,6} +(.+?) *$`)
	// A check: `linter`, `formatter` formatter, or `linter` rule|check `name`.
	checkRE = regexp.MustCompile("^`([a-z0-9]+)`(?:( formatter)| (?:rule|check) `([A-Za-z0-9-]+)`)?$")
	boldRE  = regexp.MustCompile(`^\*\*(.+?)\*\*`)
)

// rule is one row of either table.
type rule struct {
	id, text, kind, source, check string
}

// lintConfig is the part of .golangci.yml the skill relies on.
type lintConfig struct {
	Linters struct {
		Enable   []string `yaml:"enable"`
		Disable  []string `yaml:"disable"`
		Settings struct {
			Revive struct {
				Rules []struct {
					Name     string `yaml:"name"`
					Disabled bool   `yaml:"disabled"`
				} `yaml:"rules"`
			} `yaml:"revive"`
			Staticcheck struct {
				Checks []string `yaml:"checks"`
			} `yaml:"staticcheck"`
		} `yaml:"settings"`
	} `yaml:"linters"`
	Formatters struct {
		Enable []string `yaml:"enable"`
	} `yaml:"formatters"`
}

// headings are the headings of a Markdown text, backticks dropped; a # line
// inside a code fence is a comment, not a heading.
func headings(text string) []string {
	var out []string
	fence := false
	for l := range strings.SplitSeq(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
			continue
		}
		if m := headingRE.FindStringSubmatch(l); m != nil && !fence {
			out = append(out, strings.ReplaceAll(m[1], "`", ""))
		}
	}
	return out
}

// anchor is the fragment GitHub gives a heading.
func anchor(heading string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == ' ':
			return '-'
		case r == '-', r == '_', unicode.IsLetter(r), unicode.IsDigit(r):
			return unicode.ToLower(r)
		}
		return -1
	}, heading)
}

// section is the text under "## name", up to the next "## ".
func section(text, name string) (string, bool) {
	_, after, ok := strings.Cut("\n"+text, "\n## "+name+"\n")
	if !ok {
		return "", false
	}
	body, _, _ := strings.Cut(after, "\n## ")
	return body, true
}

// table reads the one table under "## name". Anything but the header it
// expects, a separator and rows of the same width is a problem.
func table(text, name string, header []string) (rows [][]string, problems []string) {
	body, ok := section(text, name)
	if !ok {
		return nil, []string{"no section ## " + name}
	}
	var lines [][]string
	for l := range strings.SplitSeq(body, "\n") {
		if !strings.HasPrefix(l, "|") {
			continue
		}
		cells := strings.Split(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(l), "|"), "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		lines = append(lines, cells)
	}
	if len(lines) < 3 {
		return nil, []string{"## " + name + " has no table with rows"}
	}
	if !slices.Equal(lines[0], header) {
		return nil, []string{fmt.Sprintf("## %s: the table's columns are %q, want %q", name, lines[0], header)}
	}
	for _, r := range lines[2:] {
		if len(r) != len(header) {
			problems = append(problems, fmt.Sprintf("## %s: the row %q has %d cells, want %d", name, r[0], len(r), len(header)))
			continue
		}
		rows = append(rows, r)
	}
	return rows, problems
}

// rules reads both tables.
func rules(skill string) (out []rule, problems []string) {
	rs, p := table(skill, "Rules", rulesHeader)
	problems = append(problems, p...)
	for _, r := range rs {
		out = append(out, rule{id: r[0], text: r[1], kind: r[2], source: r[3]})
	}
	cs, p := table(skill, "Checked by", checkedHeader)
	problems = append(problems, p...)
	for _, r := range cs {
		c := rule{id: r[0], text: r[1], kind: r[2], check: r[3], source: r[5]}
		if c.check == "" {
			problems = append(problems, fmt.Sprintf("%s %q: under Checked by with no check", c.id, c.text))
		}
		out = append(out, c)
	}
	return out, problems
}

// cite is why one citation is refused, or "".
func cite(c string, book fs.FS) string {
	m := citeRE.FindStringSubmatch(c)
	if m == nil {
		return fmt.Sprintf("the source %q is not [`FILE#HEADING`](LINK) at `COMMIT`", c)
	}
	file, heading, link, commit := m[1], m[2], m[3], m[4]
	if commit != pin {
		return fmt.Sprintf("the source is at %s, not at the pinned %s", commit, pin)
	}
	if !chapterRE.MatchString(file) {
		return fmt.Sprintf("the source %q is not a chapter", file)
	}
	b, err := fs.ReadFile(book, file)
	if err != nil {
		return fmt.Sprintf("the chapter can't be read: %v", err)
	}
	if !slices.Contains(headings(string(b)), heading) {
		return fmt.Sprintf("%s has no heading %q", file, heading)
	}
	if want := path.Join("../..", bookDir, file) + "#" + anchor(heading); link != want {
		return fmt.Sprintf("the source links to %s, want %s", link, want)
	}
	return ""
}

// staticcheckOn reports whether checks, staticcheck's setting, leaves name on;
// the last entry that matches decides. No setting is golangci-lint's default,
// every SA check.
func staticcheckOn(checks []string, name string) bool {
	if len(checks) == 0 {
		return strings.HasPrefix(name, "SA")
	}
	on := false
	for _, c := range checks {
		p, off := strings.CutPrefix(c, "-")
		prefix, glob := strings.CutSuffix(p, "*")
		if p == "all" || p == name || (glob && strings.HasPrefix(name, prefix)) {
			on = !off
		}
	}
	return on
}

// enabled is why the check a row names isn't on in cfg, or "".
func enabled(check string, cfg *lintConfig) string {
	if check == "the compiler" {
		return ""
	}
	m := checkRE.FindStringSubmatch(check)
	if m == nil {
		return fmt.Sprintf("the check %q is not one this test can look up", check)
	}
	name, formatter, sub := m[1], m[2] != "", m[3]
	if formatter {
		if !slices.Contains(cfg.Formatters.Enable, name) {
			return fmt.Sprintf("the formatter %s is not enabled in .golangci.yml", name)
		}
		return ""
	}
	if !slices.Contains(cfg.Linters.Enable, name) || slices.Contains(cfg.Linters.Disable, name) {
		return fmt.Sprintf("the linter %s is not enabled in .golangci.yml", name)
	}
	switch {
	case name == "revive":
		for _, r := range cfg.Linters.Settings.Revive.Rules {
			if r.Name == sub && !r.Disabled {
				return ""
			}
		}
		return fmt.Sprintf("the revive rule %q is not enabled in .golangci.yml", sub)
	case name == "staticcheck":
		if sub == "" || !staticcheckOn(cfg.Linters.Settings.Staticcheck.Checks, sub) {
			return fmt.Sprintf("the staticcheck check %q is not enabled in .golangci.yml", sub)
		}
	case sub != "":
		return fmt.Sprintf("the check %q names a rule this test can't look up", check)
	}
	return ""
}

// check lists everything wrong with a skill's rules, given the text of
// .golangci.yml and the vendored handbook.
func check(skill string, lint []byte, book fs.FS) []string {
	rs, problems := rules(skill)
	var cfg lintConfig
	if err := yamlio.Decode(lint, &cfg); err != nil {
		problems = append(problems, fmt.Sprintf(".golangci.yml can't be read: %v", err))
	}
	seen := map[string]bool{}
	for _, r := range rs {
		add := func(why string) {
			if why != "" {
				problems = append(problems, fmt.Sprintf("%s %q: %s", r.id, r.text, why))
			}
		}
		switch {
		case r.id == "none" && r.check != "":
			// A check for handbook guidance outside the forty rules.
		case !idRE.MatchString(r.id):
			add("the ID is not G-AREA-N")
		case seen[r.id]:
			add("two rules share the ID")
		}
		seen[r.id] = true
		if r.text == "" {
			add("the rule is empty")
		}
		if r.kind != "invariant" && r.kind != "guidance" {
			add(fmt.Sprintf("the kind is %q, want invariant or guidance", r.kind))
		}
		if r.source == "" {
			add("no source")
		} else {
			for c := range strings.SplitSeq(r.source, ", why ") {
				add(cite(c, book))
			}
		}
		if r.check != "" {
			add(enabled(r.check, &cfg))
		}
	}
	return problems
}

func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestTheGoSkill(t *testing.T) {
	book := os.DirFS(filepath.Join("..", "..", filepath.FromSlash(bookDir)))
	for _, p := range check(read(t, "skills/go/SKILL.md"), []byte(read(t, ".golangci.yml")), book) {
		t.Error(p)
	}
}

// The pin is the commit the vendored copy was taken from.
func TestThePinIsTheVendoredCommit(t *testing.T) {
	if !regexp.MustCompile("`" + pin + "[0-9a-f]{33}`").MatchString(read(t, bookDir+"/SOURCE.md")) {
		t.Errorf("SOURCE.md records another commit than %s", pin)
	}
}

func TestTheGoSkillsSections(t *testing.T) {
	skill := read(t, "skills/go/SKILL.md")
	for _, s := range []string{"Overview", "When to use", "Process", "Rules", "Checked by", "Common rationalizations", "Red flags", "Verification", "Changelog"} {
		if _, ok := section(skill, s); !ok {
			t.Errorf("no section ## %s", s)
		}
	}
}

// The rule base is the handbook's: each bullet under "## Invariants" in
// chapters 01 to 08, in the handbook's words, and seven rules only chapter 09
// states. Forty in all.
func TestTheGoSkillHasTheFortyRules(t *testing.T) {
	rs, _ := rules(read(t, "skills/go/SKILL.md"))
	byText := map[string]rule{}
	ids, quick := 0, 0
	for _, r := range rs {
		if r.id == "none" {
			continue
		}
		ids++
		m := boldRE.FindStringSubmatch(r.text)
		if m == nil {
			t.Errorf("%s: the rule doesn't open with the handbook's words in bold", r.id)
			continue
		}
		byText[m[1]] = r
		if !strings.Contains(r.source, quickReference) {
			continue
		}
		quick++
		if !strings.Contains(r.text, quickMark) {
			t.Errorf("%s: only chapter 09 states it, and the rule isn't marked %q", r.id, quickMark)
		}
		if !strings.Contains(read(t, bookDir+"/"+quickReference), "\n| "+m[1]+" |") {
			t.Errorf("%s: chapter 09 has no rule %q", r.id, m[1])
		}
	}
	if ids != 40 || quick != 7 {
		t.Errorf("%d rules, %d from chapter 09 alone; want 40 and 7", ids, quick)
	}
	chapters, err := filepath.Glob(filepath.Join("..", "..", filepath.FromSlash(bookDir), "0[1-8]_*.md"))
	if err != nil || len(chapters) != 8 {
		t.Fatalf("chapters 01 to 08: %q, %v", chapters, err)
	}
	invariants := 0
	for _, c := range chapters {
		name := filepath.Base(c)
		body, _ := section(read(t, bookDir+"/"+name), "Invariants")
		for l := range strings.SplitSeq(body, "\n") {
			m := boldRE.FindStringSubmatch(strings.TrimPrefix(l, "- "))
			if m == nil {
				continue
			}
			invariants++
			r, ok := byText[m[1]]
			if !ok {
				t.Errorf("%s: no rule for the invariant %q", name, m[1])
				continue
			}
			if r.kind != "invariant" || !strings.HasPrefix(r.source, "[`"+name+"#Invariants`]") {
				t.Errorf("%s: want an invariant whose source opens with %s#Invariants", r.id, name)
			}
		}
	}
	if invariants != 33 {
		t.Errorf("chapters 01 to 08 state %d invariants, want 33", invariants)
	}
}

const (
	goodSkill = "# go\n\n## Rules\n\n" +
		"| ID | Rule | Kind | Source | Doesn't apply when |\n|---|---|---|---|---|\n" +
		"| G-ERR-1 | **One.** | invariant | [`01_A.md#Invariants`](../../third_party/go-senior-level-handbook/01_A.md#invariants) at `010b9b9`, why [`01_A.md#Maps & t.Helper()`](../../third_party/go-senior-level-handbook/01_A.md#maps--thelper) at `010b9b9` | never |\n" +
		"| G-ERR-2 | **Two.** | guidance | [`01_A.md#Invariants`](../../third_party/go-senior-level-handbook/01_A.md#invariants) at `010b9b9` | never |\n" +
		"\n## Checked by\n\n" +
		"| ID | Rule | Kind | Check | Config line | Source | Doesn't apply when |\n|---|---|---|---|---|---|---|\n" +
		"| G-CTX-1 | **Three.** | invariant | `containedctx` | x | [`01_A.md#Invariants`](../../third_party/go-senior-level-handbook/01_A.md#invariants) at `010b9b9` | never |\n" +
		"| none | Four. | guidance | `revive` rule `context-as-argument` | x | [`01_A.md#Invariants`](../../third_party/go-senior-level-handbook/01_A.md#invariants) at `010b9b9` | never |\n" +
		"| none | Five. | guidance | `staticcheck` check `SA1029` | x | [`01_A.md#Invariants`](../../third_party/go-senior-level-handbook/01_A.md#invariants) at `010b9b9` | never |\n" +
		"| none | Six. | guidance | `gofmt` formatter | x | [`01_A.md#Invariants`](../../third_party/go-senior-level-handbook/01_A.md#invariants) at `010b9b9` | never |\n" +
		"| G-PKG-1 | **Seven.** | invariant | the compiler | none | [`01_A.md#Invariants`](../../third_party/go-senior-level-handbook/01_A.md#invariants) at `010b9b9` | never |\n" +
		"\n## Changelog\n"
	goodLint = `
formatters:
  enable:
    - gofmt
linters:
  default: none
  enable:
    - containedctx
    - revive
    - staticcheck
  settings:
    revive:
      rules:
        - name: context-as-argument
`
	chapter = "# A\n\n## Invariants\n\n```sh\n# Fenced\n```\n\n### Maps & `t.Helper()`\n"
)

func TestCheckRefuses(t *testing.T) {
	const inv = "[`01_A.md#Invariants`](../../third_party/go-senior-level-handbook/01_A.md#invariants) at `010b9b9`"
	two := "| G-ERR-2 | **Two.** | guidance | " + inv + " |"
	three := "| `containedctx` | x |"
	for _, tc := range []struct {
		name     string
		old, new string // the change to goodSkill
		lold     string // the change to goodLint
		lnew     string
		want     string // "" when the skill passes
	}{
		{name: "the good skill"},
		{name: "a rule with no source", old: two, new: "| G-ERR-2 | **Two.** | guidance | |", want: "no source"},
		{name: "a checked rule with no source", old: three + " " + inv, new: three, want: "no source"},
		{name: "a source with no commit", old: two, new: strings.Replace(two, " at `010b9b9`", "", 1), want: "is not [`FILE#HEADING`](LINK) at `COMMIT`"},
		{name: "a source at another commit", old: two, new: strings.Replace(two, "010b9b9", "0fd589e", 1), want: "at 0fd589e, not at the pinned 010b9b9"},
		{name: "a second citation at another commit", old: "#maps--thelper) at `010b9b9`", new: "#maps--thelper) at `0fd589e`", want: "at 0fd589e, not at the pinned 010b9b9"},
		{name: "a duplicate ID", old: "G-ERR-2", new: "G-ERR-1", want: "two rules share the ID"},
		{name: "a duplicate ID across the tables", old: "G-CTX-1", new: "G-ERR-1", want: "two rules share the ID"},
		{name: "an ID of another shape", old: "G-ERR-2", new: "G-FOO-2", want: "the ID is not G-AREA-N"},
		{name: "a rule with no ID", old: "G-ERR-2", new: "none", want: "the ID is not G-AREA-N"},
		{name: "a heading the chapter lacks", old: two, new: strings.NewReplacer("#Invariants", "#Variants", "#invariants", "#variants").Replace(two), want: `01_A.md has no heading "Variants"`},
		{name: "a heading that is a comment in a fence", old: two, new: strings.NewReplacer("#Invariants", "#Fenced", "#invariants", "#fenced").Replace(two), want: `01_A.md has no heading "Fenced"`},
		{name: "a chapter that isn't there", old: two, new: strings.ReplaceAll(two, "01_A.md", "02_B.md"), want: "the chapter can't be read"},
		{name: "a source outside the chapters", old: two, new: strings.ReplaceAll(two, "01_A.md", "SOURCE.md"), want: "is not a chapter"},
		{name: "a link to another place", old: two, new: strings.Replace(two, "#invariants", "#maps", 1), want: "the source links to"},
		{name: "another kind", old: "guidance | [", new: "advice | [", want: `the kind is "advice"`},
		{name: "a row with a cell missing", old: two + " never |", new: "| G-ERR-2 | **Two.** |", want: "has 2 cells, want 5"},
		{name: "no Rules section", old: "## Rules", new: "## Rule", want: "no section ## Rules"},
		{name: "other columns", old: "| ID | Rule | Kind | Source |", new: "| ID | Rule | Kind | From |", want: "the table's columns are"},
		{name: "no Checked by section", old: "## Checked by", new: "## Checks", want: "no section ## Checked by"},
		{name: "a checked rule with no check", old: three, new: "| | x |", want: "with no check"},
		{name: "a check it can't look up", old: three, new: "| review | x |", want: "is not one this test can look up"},
		{name: "a rule of a linter it can't look into", old: three, new: "| `containedctx` rule `x` | x |", want: "names a rule this test can't look up"},
		{name: "revive with no rule", old: "`revive` rule `context-as-argument`", new: "`revive`", want: `the revive rule "" is not enabled`},
		{name: "a linter that isn't enabled", lold: "    - containedctx\n", want: "the linter containedctx is not enabled"},
		{name: "a linter that is disabled", lold: "  default: none\n", lnew: "  disable: [containedctx]\n", want: "the linter containedctx is not enabled"},
		{name: "a revive rule that isn't listed", lold: "name: context-as-argument", lnew: "name: exported", want: `the revive rule "context-as-argument" is not enabled`},
		{name: "a revive rule that is disabled", lold: "name: context-as-argument", lnew: "name: context-as-argument\n          disabled: true", want: `the revive rule "context-as-argument" is not enabled`},
		{name: "a staticcheck check turned off", lold: "    revive:\n", lnew: "    staticcheck:\n      checks: [all, -SA1029]\n    revive:\n", want: `the staticcheck check "SA1029" is not enabled`},
		{name: "staticcheck checks that hold it", lold: "    revive:\n", lnew: "    staticcheck:\n      checks: [\"SA*\", -SA1000]\n    revive:\n"},
		{name: "a formatter that isn't enabled", lold: "    - gofmt\n", lnew: "    - goimports\n", want: "the formatter gofmt is not enabled"},
		{name: "a config that isn't YAML", lold: "linters:", lnew: "linters: [", want: ".golangci.yml can't be read"},
		{name: "an empty config", lold: goodLint, want: ".golangci.yml can't be read"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			skill := strings.Replace(goodSkill, tc.old, tc.new, 1)
			lint := strings.Replace(goodLint, tc.lold, tc.lnew, 1)
			if tc.want != "" && skill == goodSkill && lint == goodLint {
				t.Fatal("the fixture is the good skill unchanged")
			}
			got := check(skill, []byte(lint), fstest.MapFS{"01_A.md": {Data: []byte(chapter)}})
			if tc.want == "" {
				if len(got) != 0 {
					t.Errorf("refused: %q", got)
				}
				return
			}
			if !slices.ContainsFunc(got, func(p string) bool { return strings.Contains(p, tc.want) }) {
				t.Errorf("problems %q, want one with %q", got, tc.want)
			}
		})
	}
}
