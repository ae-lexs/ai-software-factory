package prbody

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const evidence = "https://github.com/o/r/blob/main/a.md"

func TestEachClaimNeedsItsEvidence(t *testing.T) {
	for name, c := range map[string]struct {
		body string
		want []int // the lines refused
	}{
		"a list item with no link":             {"## Summary\n\n- The tests pass.\n", []int{3}},
		"a markdown link":                      {"- The tests pass ([log](" + evidence + ")).\n", nil},
		"a link whose text is code":            {"- [`a1b2c3d`](" + evidence + "): red.\n", nil},
		"a bare URL":                           {"- The tests pass: " + evidence + "\n", nil},
		"an autolink":                          {"- The tests pass: <" + evidence + ">\n", nil},
		"a comparison link":                    {"- See https://github.com/o/r/compare/main...x\n", nil},
		"an issue":                             {"- As decided in #12.\n", nil},
		"another repo's issue":                 {"- As decided in o/r#12.\n", nil},
		"a commit":                             {"- Red at 995ed86.\n", nil},
		"another repo's commit":                {"- Red at o/r@995ed86.\n", nil},
		"a commit in backticks":                {"- Red at `995ed86`.\n", []int{1}},
		"an issue in backticks":                {"- See `#12`.\n", []int{1}},
		"a URL in backticks":                   {"- See `" + evidence + "`.\n", []int{1}},
		"code of two backticks":                {"- See ``a ` #12``.\n", []int{1}},
		"a lone backtick":                      {"- It's ` odd, see #12.\n", nil},
		"a word of hex letters":                {"- The facade defaced it.\n", []int{1}},
		"a number":                             {"- It took 1234567 ms.\n", []int{1}},
		"part of a longer word":                {"- The id is x995ed86.\n", []int{1}},
		"an anchor":                            {"- See [below](#12-tests).\n", []int{1}},
		"a relative link":                      {"- See [the doc](docs/a.md).\n", []int{1}},
		"a placeholder target":                 {"- See [it](https://github.com/<owner>/r).\n", []int{1}},
		"a shell placeholder":                  {"- See [it](https://github.com/${R}/r).\n", []int{1}},
		"a template placeholder":               {"- See [it](https://github.com/{owner}/r).\n", []int{1}},
		"a placeholder and a link":             {"- See [it](https://github.com/<owner>/r) and #3.\n", nil},
		"no host":                              {"- See [it](https://).\n", []int{1}},
		"a reference with no link":             {"- See [the log][log].\n", []int{1}},
		"a reason":                             {"- Rollback: revert (no link: an instruction).\n", nil},
		"a reason in capitals":                 {"- Rollback: revert (No link: an instruction)\n", nil},
		"no reason":                            {"- Rollback: revert (no link: ).\n", []int{1}},
		"a reason of dots":                     {"- Rollback: revert (no link: ...).\n", []int{1}},
		"the word reason":                      {"- Rollback: revert (no link: reason).\n", []int{1}},
		"a placeholder reason":                 {"- Rollback: revert (no link: <why>).\n", []int{1}},
		"a reason in backticks":                {"- Rollback `(no link: an instruction)`.\n", []int{1}},
		"each item, not each list":             {"- One #1\n- Two\n* Three\n1. Four\n2) Five #5\n", []int{2, 3, 4}},
		"a nested item":                        {"- One #1\n  - Two\n", []int{2}},
		"a nested item's link isn't its own":   {"- One\n  - Two #2\n", []int{1}},
		"a checked box":                        {"- [x] The tests pass\n", []int{1}},
		"a link on the item's next line":       {"- The tests\n  pass: " + evidence + "\n", nil},
		"a link in the item's next paragraph":  {"- The tests pass.\n\n  See " + evidence + "\n", nil},
		"a link after the item":                {"- The tests pass.\n\nSee " + evidence + "\n", []int{1}},
		"a paragraph":                          {"The tests pass.\n", []int{1}},
		"a paragraph with a link":              {"The tests\npass: #3.\n", nil},
		"a quote":                              {"> The tests pass.\n\n> Tracked in #1.\n", []int{1}},
		"an introduction to a list":            {"What changed:\n\n- One #1\n", nil},
		"an item that introduces a list":       {"- What changed:\n  - One #1\n", nil},
		"an introduction to a table":           {"Results:\n\n| a | b |\n|---|---|\n| c | #1 |\n", nil},
		"a colon before a code block":          {"It fails:\n\n```\nFAIL\n```\n\n- One #1\n", []int{1}},
		"a colon before a paragraph":           {"It passes:\n\nSee #1.\n", []int{1}},
		"a colon at the end":                   {"- One #1\n\nIt passes:\n", []int{3}},
		"a table row":                          {"| a | b |\n|---|---|\n| tests | pass |\n| lint | #1 |\n", []int{3}},
		"a table with no outer bars":           {"a | b\n--- | ---\ntests | pass\n", []int{3}},
		"a table right after a paragraph":      {"One\n| a | b |\n|---|---|\n| c | #1 |\n", []int{1}},
		"a reason in a table row":              {"| a | b |\n|---|---|\n| tests | none (no link: no tests here) |\n", nil},
		"a code block":                         {"- One #1\n\n```\n- not a claim\n```\n", nil},
		"a code block with a longer fence":     {"- One #1\n\n````\n```\n- not a claim\n````\n- Two\n", []int{7}},
		"a tilde fence":                        {"- One #1\n~~~\n```\n~~~\n- Two\n", []int{5}},
		"a fence that isn't closed by an info": {"- One #1\n```\n``` go\n- not a claim\n```\n", nil},
		"an indented code block":               {"One #1\n\n    not a claim\n", nil},
		"a code block inside an item":          {"- One #1\n\n  ```\n  FAIL\n  ```\n- Two\n", []int{6}},
		"a link in an item's code block":       {"- One\n\n  ```\n  " + evidence + "\n  ```\n", []int{1}},
		"a comment":                            {"<!-- - not a claim -->\n- One #1\n", nil},
		"a comment of several lines":           {"<!--\n- not a claim\n-->\n- Two\n", []int{4}},
		"a link in a comment":                  {"- One <!-- #1 -->\n", []int{1}},
		"a comment's start in backticks":       {"- One `<!--` #1\n- Two\n", []int{2}},
		"a comment's start in a code block":    {"- One #1\n```\n<!--\n```\n- Two\n", []int{5}},
		"a heading":                            {"## Tests pass\n\n- One #1\n", nil},
		"a list right after a paragraph":       {"One #1\n- Two\n", []int{2}},
		"an empty item":                        {"- One #1\n- \n", nil},
		"HTML with no text":                    {"<details>\n\n- One #1\n\n</details>\n", nil},
		"HTML with text":                       {"<b>The tests pass</b>\n\n- One #1\n", []int{1}},
		"a rule":                               {"- One #1\n\n---\n", nil},
		"bold text is not a list":              {"**Gate:** passes.\n", []int{1}},
		"line ends of Windows":                 {"- One #1\r\n- Two\r\n", []int{2}},
		"a lone carriage return":               {"- One #1\r- Two\r", []int{2}},
		"a byte order mark":                    {"\ufeff- One\n", []int{1}},
		// Review 1 F1: words in backticks are words.
		"a row of code and a tick":               {"| a | b |\n|---|---|\n| `make test` | ✅ |\n", []int{3}},
		"an item all in code":                    {"- One #1\n- `make test: PASS`\n", []int{2}},
		"a paragraph all in code":                {"One #1\n\n`all 42 tests pass`\n", []int{3}},
		"an unfilled placeholder":                {"- One #1\n- <what failed>\n", []int{2}},
		"a line of code inside a paragraph":      {"It holds\n`x`\nas #1 says.\n", nil},
		"an image and nothing else":              {"- One #1\n\n<img src=\"x\">\n", nil},
		// Review 1 F2: what GitHub shows is read, whatever was left open above it.
		"a comment never closed, in a line":      {"See #1. <!-- note\n\n- Two\n- Three\n", []int{3, 4}},
		"a comment closed in its paragraph":      {"See #1. <!-- note\nto self --> done\n- Two\n", []int{3}},
		"a fence its item ends":                  {"- It fails (#1):\n  ```\n  FAIL\n- Two\n\nThree\n", []int{4, 6}},
		"a fence the outer item holds":           {"- One #1\n  - Two #2\n\n  ```\n  FAIL\n  ```\n- Three\n", []int{7}},
		"a fence its quote ends":                 {"> See #1\n> ```\n> FAIL\n\nTwo\n", []int{5}},
		"a fence never closed":                   {"- One #1\n\n```\nFAIL\n- Two\n", []int{3}},
		"a comment never closed, a line's start": {"- One #1\n\n<!-- note\n\n- Two\n", []int{3}},
		// Review 1 F5 and F6: links and labels as GitHub shows them.
		"a reference link":                       {"- Passes ([log][1]).\n\n[1]: " + evidence + "\n", nil},
		"a short reference link":                 {"- Passes ([The  Log]).\n\n[the log]: <" + evidence + "> \"t\"\n", nil},
		"a reference to a relative link":         {"- Passes ([log][1]).\n\n[1]: docs/a.md\n", []int{1}},
		"a definition is no claim":               {"- One #1\n\n[1]: docs/a.md\n", nil},
		"a URL before a line break tag":          {"| a | b |\n|---|---|\n| x | " + evidence + "<br>more |\n", nil},
		"a bold introduction":                    {"**What changed:**\n\n- One #1\n", nil},
		"an underlined heading":                  {"What changed\n------------\n\n- One #1\n", nil},
		// Review 1 F7.
		"a target with dots for its middle":      {"- See https://github.com/.../pull/12\n", []int{1}},
		"a reason still to do":                   {"- Two (no link: TODO)\n", []int{1}},
	} {
		t.Run(name, func(t *testing.T) {
			r := Check(c.body)
			var got []int
			for _, p := range r.Problems {
				got = append(got, p.Line)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("refused lines %v, want %v: %v", got, c.want, r.Problems)
			}
		})
	}
}

// A body that claims nothing gives a reviewer nothing to check.
func TestABodyWithNoClaimIsRefused(t *testing.T) {
	for _, b := range []string{"", "\n", "## Summary\n\n- \n", "<!-- to do -->\n", "```\nx #1\n```\n"} {
		if r := Check(b); len(r.Problems) != 1 || !strings.Contains(r.Problems[0].Why, "no claim") {
			t.Errorf("%q: %v", b, r.Problems)
		}
	}
}

// The refusal quotes the line as written, its backticked words too.
func TestTheRefusalQuotesTheLine(t *testing.T) {
	r := Check("- `make test` passes\n")
	if len(r.Problems) != 1 || !strings.Contains(r.Problems[0].String(), "line 1: ") || !strings.Contains(r.Problems[0].Why, "`make test` passes") {
		t.Errorf("%v", r.Problems)
	}
}

func TestReasonsAreCounted(t *testing.T) {
	r := Check("- a (no link: an instruction)\n- b #1\n- c (no link: a private log)\n")
	if r.Claims != 3 || r.Reasons != 2 || len(r.Problems) != 0 {
		t.Errorf("%+v", r)
	}
}

// The factory's own template, unfilled, is refused.
func TestTheUnfilledTemplateIsRefused(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "templates", "pr.md"))
	if err != nil {
		t.Fatal(err)
	}
	if r := Check(string(b)); len(r.Problems) == 0 {
		t.Error("the unfilled template passed")
	}
}

// Review 1 F4: each placeholder filled as it asks, in the template's own shape.
func TestTheFilledTemplatePasses(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "templates", "pr.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := regexp.MustCompile(`(?s)<!--.*?-->`).ReplaceAllString(string(b), "")
	s = strings.ReplaceAll(s, "<id>", "12")
	s = regexp.MustCompile(`<sha[^<>]*>`).ReplaceAllString(s, "995ed86")
	s = regexp.MustCompile(`<link[^<>]*>`).ReplaceAllString(s, evidence)
	for in := regexp.MustCompile(`<[^<>]*>`); in.MatchString(s); {
		s = in.ReplaceAllString(s, "words")
	}
	if r := Check(s); len(r.Problems) != 0 || r.Claims < 7 {
		t.Errorf("%d claims, refused %v in:\n%s", r.Claims, r.Problems, s)
	}
}

// Review 1 F3: the place alone, for a comment that must not carry the text.
func TestTheProblemWithoutItsText(t *testing.T) {
	r := Check("- One #1\n- the [[ x ]] test\n")
	if len(r.Problems) != 1 || r.Problems[0].Where() != "line 2: no evidence link and no (no link: reason)" {
		t.Errorf("%v", r.Problems)
	}
}

func TestRun(t *testing.T) {
	d := t.TempDir()
	file := func(name, s string) string {
		t.Helper()
		p := filepath.Join(d, name)
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	good, bad := file("good", "- One #1\n- Two (no link: an instruction)\n"), file("bad", "- One #1\n- Two\n")
	for name, c := range map[string]struct {
		args     []string
		in       string
		code     int
		out, err string
	}{
		"clean":       {[]string{good}, "", 0, "2 claims, 1 with a reason in place of a link", ""},
		"unlinked":    {[]string{bad}, "", 1, "line 2: ", "FAILED"},
		"stdin":       {[]string{"-"}, "- Two\n", 1, "line 1: ", "FAILED"},
		"help":        {[]string{"--help"}, "", 0, "factory pr-body", ""},
		"no file":     {[]string{filepath.Join(d, "none")}, "", 2, "", "can't read"},
		"a folder":    {[]string{d}, "", 2, "", "can't read"},
		"no argument": {nil, "", 2, "", "usage"},
		"two":         {[]string{good, bad}, "", 2, "", "usage"},
		"a flag":      {[]string{"--x"}, "", 2, "", "usage"},
		"not UTF-8":   {[]string{file("latin", "- One \xe9 #1\n")}, "", 2, "", "UTF-8"},
	} {
		t.Run(name, func(t *testing.T) {
			var out, errb bytes.Buffer
			code := Run(c.args, strings.NewReader(c.in), &out, &errb)
			if code != c.code || !strings.Contains(out.String(), c.out) || !strings.Contains(errb.String(), c.err) {
				t.Errorf("exit %d, want %d; out %q; err %q", code, c.code, out.String(), errb.String())
			}
		})
	}
}
