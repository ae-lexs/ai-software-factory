package skillcheck

// The citation check of the Terraform skill, skills/terraform/SKILL.md
// (factory#80). A rule cites Google Cloud's vendored pages, retrieved on one
// day, or HashiCorp's style guide at one commit, whose sentences are quoted in
// #80's spec (its licence leaves a copy unclear). Every heading a rule cites is
// there, every rule's quote is under its first heading, a rule's kind is the
// one its quotes give (the stronger, when a second quote under another of its
// headings says more), and every Checked by row names a check the pinned
// tools have, with the config that turns it on.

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
)

const (
	// tfRetrieved is the day the Google pages were fetched; tfCommit is the
	// hashicorp/web-unified-docs commit of the style guide. Moving either is a
	// change of the skill, with its own changelog row.
	tfRetrieved = "2026-12-25"
	tfCommit    = "9327005"
	// googleDir is the vendored Google pages, from the repo's root; tfSpec is
	// the spec that quotes the style guide, and tfExcerpts its section.
	googleDir  = "third_party/google-cloud-terraform-best-practices"
	tfSpec     = "docs/work/80/spec.md"
	tfExcerpts = "HashiCorp excerpts"
	styleGuide = "style.mdx"
)

var (
	tfIDRE = regexp.MustCompile(`^TF-(?:NAME|VAR|OUT|FILE|ORDER|LOCAL|EXPR|PROV|VER|MOD|DEP|RES|IAM|SEC|ROOT|FMT|VALID)-[1-9][0-9]*$`)
	// A citation: [`FILE#HEADING`](LINK) at `COMMIT`, or retrieved `DATE`.
	tfCiteRE = regexp.MustCompile("^\\[`([^`#]+)#([^`]+)`\\]\\(([^)]+)\\) (at|retrieved) `([0-9a-f]+|[0-9]{4}-[0-9]{2}-[0-9]{2})`$")
	pageRE   = regexp.MustCompile(`^[a-z-]+\.md$`)
	// A check: `terraform fmt`, `terraform validate`, or `tflint` rule `name`.
	tfCheckRE = regexp.MustCompile("^`(terraform fmt|terraform validate)`$|^`tflint` rule `([a-z_]+)`$")
	// tfMustRE is the words that make a rule must, in the sentence it rests
	// on (SKILL.md, Kind); a rule whose sentence has none is recommended.
	tfMustRE = regexp.MustCompile(`(?i)\b(must|never|don't|do not|always|ensure|make sure|use only)\b`)
)

// tfKind is the kind the words of a rule's quote give it.
func tfKind(words string) string {
	if tfMustRE.MatchString(strings.ReplaceAll(words, "*", "")) {
		return "must"
	}
	return "recommended"
}

// tflintRules are the rules of tflint-ruleset-terraform v0.15.0, the ruleset
// tflint v0.63.1 builds in, and whether its recommended preset holds each:
// https://github.com/terraform-linters/tflint-ruleset-terraform/blob/v0.15.0/docs/rules/README.md
var tflintRules = map[string]bool{
	"terraform_comment_syntax":            false,
	"terraform_deprecated_index":          true,
	"terraform_deprecated_interpolation":  true,
	"terraform_deprecated_lookup":         true,
	"terraform_documented_outputs":        false,
	"terraform_documented_variables":      false,
	"terraform_empty_list_equality":       true,
	"terraform_json_syntax":               true,
	"terraform_map_duplicate_keys":        true,
	"terraform_module_pinned_source":      true,
	"terraform_module_shallow_clone":      false,
	"terraform_module_version":            true,
	"terraform_naming_convention":         false,
	"terraform_required_providers":        true,
	"terraform_required_version":          true,
	"terraform_standard_module_structure": false,
	"terraform_typed_variables":           true,
	"terraform_unused_declarations":       true,
	"terraform_unused_required_providers": false,
	"terraform_workspace_remote":          true,
}

// tfQuote is where a rule rests: a page, a heading in it, and words under
// that heading.
type tfQuote struct{ page, heading, words string }

// tfQuotes are the sentences each rule rests on, under the heading its source
// names first.
var tfQuotes = map[string]tfQuote{
	"TF-NAME-1":  {styleGuide, "Resource naming", "Do not include the resource type in the resource identifier"},
	"TF-NAME-2":  {"general-style-structure.md", "Adopt a naming convention", "name the resource `main`"},
	"TF-NAME-3":  {"general-style-structure.md", "Use variables carefully", "*must* be named with units"},
	"TF-VAR-1":   {"general-style-structure.md", "Use variables carefully", "For variables that have environment-specific values (such as `project_id`), don't provide default values."},
	"TF-VAR-2":   {styleGuide, "Variables", "set the `sensitive` parameter to `true`"},
	"TF-VAR-3":   {styleGuide, "Variables", "> 1. Default (optional)\n> 1. Sensitive (optional)"},
	"TF-OUT-1":   {"general-style-structure.md", "Expose outputs", "Don't pass outputs directly through input variables"},
	"TF-OUT-2":   {styleGuide, "Outputs", "provide a `type` and `description` for each output"},
	"TF-OUT-3":   {"security.md", "Mark sensitive outputs", "When exporting sensitive values to output, make sure that the values are marked as"},
	"TF-FILE-1":  {styleGuide, "File names", "all variable blocks in alphabetical order"},
	"TF-FILE-2":  {"general-style-structure.md", "Put static files in a separate directory", "must be organized into a `files/` directory"},
	"TF-ORDER-1": {styleGuide, "Resource order", "1. If present, The `count` or `for_each` meta-argument."},
	"TF-ORDER-2": {styleGuide, "Resource order", "you should define a data source before the resource that references it"},
	"TF-LOCAL-1": {styleGuide, "Local values", "If the local value is specific to a file, define it at the top of that file."},
	"TF-EXPR-1":  {"general-style-structure.md", "Limit the complexity of expressions", "Never have more than one ternary operation in a single line."},
	"TF-PROV-1":  {"reusable-modules.md", "Don't configure providers or backends", "Shared modules [must not configure providers or backends]"},
	"TF-PROV-2":  {styleGuide, "Provider aliasing", "Always include a default provider configuration and define all of your providers in the same file."},
	"TF-VER-1":   {"root-modules.md", "Pin to minor provider versions", "pin to a *minor* version"},
	"TF-MOD-1":   {"reusable-modules.md", "Use inline submodules for complex logic", "To mitigate this behavior, use [`moved`]"},
	"TF-MOD-2":   {"reusable-modules.md", "Activate required APIs in modules", "the API activation *must* be disableable by exposing an `enable_apis` variable that defaults to `true`"},
	"TF-DEP-1":   {"dependency-management.md", "Favor implicit dependencies over explicit dependencies", "only as the last resort"},
	"TF-DEP-2":   {"dependency-management.md", "Reference output attributes from dependent resources", "make sure add a comment on why the explicit dependency is needed"},
	"TF-RES-1":   {"general-style-structure.md", "Protect stateful resources", "ensure that [deletion protection]"},
	"TF-RES-2":   {"general-style-structure.md", "Use count for conditional values", "use a separate `enable_x` variable to compute the conditional logic"},
	"TF-RES-3":   {styleGuide, "Dynamic resource count", "If the resources are almost identical, use `count`."},
	"TF-RES-4":   {"general-style-structure.md", "Limit the use of custom scripts", "Any custom scripts used must have a clearly documented reason for existing"},
	"TF-IAM-1":   {"working-with-resources.md", "Manage Identity and Access Management", "we recommend using either `google_*_iam_member` resources directly"},
	"TF-SEC-1":   {"version-control.md", "Never commit secrets", "Never commit secrets to source control, including in Terraform configuration."},
	"TF-SEC-2":   {"security.md", "Don't store secrets in state", "Where possible, avoid storing secrets in state."},
	"TF-ROOT-1":  {"root-modules.md", "Use environment directories", "*Use only the default workspace*."},
	"TF-NAME-4":  {styleGuide, "Resource naming", "separate words with underscores"},
	"TF-VAR-4":   {styleGuide, "Variables", "Define a `type` and a `description` for every variable."},
	"TF-VAR-5":   {styleGuide, "Variables", "Define a `type` and a `description` for every variable."},
	"TF-OUT-4":   {styleGuide, "Outputs", "provide a `type` and `description` for each output"},
	"TF-FILE-3":  {"general-style-structure.md", "Follow a standard module structure", "Terraform modules must follow the [standard module structure]"},
	"TF-FMT-1":   {styleGuide, "Code formatting", "Indent two spaces for each nesting level"},
	"TF-FMT-2":   {styleGuide, "Comments", "Use `#` for both single- and multi-line comments."},
	"TF-VALID-1": {styleGuide, "Code validation", "checks that your configuration is syntactically valid"},
	"TF-VER-2":   {styleGuide, "Version pinning", "set a minimum required version of the Terraform binary"},
	"TF-VER-3":   {styleGuide, "Version pinning", "Specify provider versions using the [required_providers block]"},
	"TF-VER-4":   {styleGuide, "Version pinning", "use the `version` parameter in the `module` block"},
}

// tfAlso are second quotes, under a heading a rule cites after its first:
// the sentence there that sets a stronger kind than the first quote's.
var tfAlso = map[string]tfQuote{
	"TF-VAR-4": {"general-style-structure.md", "Use variables carefully", "Variables must have descriptions."},
	"TF-FMT-1": {"general-style-structure.md", "Use built-in formatting", "All Terraform files must conform to the standards of `terraform fmt`."},
}

// under is the text under a heading of a Markdown text, up to the next
// heading of any level, outside code fences; ok is false when the text has no
// such heading.
func under(text, heading string) (body string, ok bool) {
	var b strings.Builder
	in, fence := false, false
	for l := range strings.SplitSeq(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
		}
		if m := headingRE.FindStringSubmatch(l); m != nil && !fence {
			if in {
				break
			}
			in = strings.ReplaceAll(m[1], "`", "") == heading
			ok = ok || in
			continue
		}
		if in {
			b.WriteString(l + "\n")
		}
	}
	return b.String(), ok
}

// tfSources are what a citation is checked against: the Google pages, and
// the spec's excerpts of the style guide.
type tfSources struct {
	google   fs.FS
	excerpts string
}

// text is the page a citation names, as the check reads it, or why it can't.
func (s tfSources) text(page string) (string, string) {
	if page == styleGuide {
		return s.excerpts, ""
	}
	if !pageRE.MatchString(page) {
		return "", fmt.Sprintf("the source %q is not a vendored page or %s", page, styleGuide)
	}
	b, err := fs.ReadFile(s.google, page)
	if err != nil {
		return "", fmt.Sprintf("the page can't be read: %v", err)
	}
	return string(b), ""
}

// tfCite is why one citation is refused, or "".
func tfCite(c string, src tfSources) string {
	m := tfCiteRE.FindStringSubmatch(c)
	if m == nil {
		return fmt.Sprintf("the source %q is not [`FILE#HEADING`](LINK) at `COMMIT` or retrieved `DATE`", c)
	}
	page, heading, link, how, pin := m[1], m[2], m[3], m[4], m[5]
	text, why := src.text(page)
	if why != "" {
		return why
	}
	want, wantHow, wantPin := path.Join("../..", googleDir, page), "retrieved", tfRetrieved
	if page == styleGuide {
		want, wantHow, wantPin = path.Join("../..", tfSpec), "at", tfCommit
	}
	if how != wantHow || pin != wantPin {
		return fmt.Sprintf("the source is %s %s, not %s the pinned %s", how, pin, wantHow, wantPin)
	}
	if _, ok := under(text, heading); !ok {
		if page == styleGuide {
			return fmt.Sprintf("the spec quotes no heading %q of %s", heading, styleGuide)
		}
		return fmt.Sprintf("%s has no heading %q", page, heading)
	}
	if want += "#" + anchor(heading); link != want {
		return fmt.Sprintf("the source links to %s, want %s", link, want)
	}
	return ""
}

// tfEnabled is why a Checked by row's check or config line is wrong, or "".
func tfEnabled(check, config string) string {
	m := tfCheckRE.FindStringSubmatch(check)
	switch {
	case m == nil:
		return fmt.Sprintf("the check %q is not `terraform fmt`, `terraform validate` or `tflint` rule `NAME`", check)
	case m[1] != "":
		if !strings.Contains(config, "`"+m[1]) {
			return fmt.Sprintf("the config line doesn't name the command %s", m[1])
		}
		return ""
	}
	recommended, ok := tflintRules[m[2]]
	switch {
	case !ok:
		return fmt.Sprintf("%s is not a rule of tflint-ruleset-terraform v0.15.0", m[2])
	case recommended && config != "the `recommended` preset":
		return fmt.Sprintf("%s is in the recommended preset, so the config line is \"the `recommended` preset\"", m[2])
	case !recommended && config != fmt.Sprintf("`rule %q { enabled = true }`, not in `recommended`", m[2]):
		return fmt.Sprintf("%s is not in the recommended preset, so the config line enables it", m[2])
	}
	return ""
}

// tfCheck lists everything wrong with the Terraform skill's rules.
func tfCheck(skill string, src tfSources, quotes, also map[string]tfQuote) []string {
	rs, problems := rules(skill)
	configs := map[string]string{}
	cs, _ := table(skill, "Checked by", checkedHeader)
	for _, r := range cs {
		configs[r[0]] = r[4]
	}
	seen := map[string]bool{}
	for _, r := range rs {
		add := func(why string) {
			if why != "" {
				problems = append(problems, fmt.Sprintf("%s %q: %s", r.id, r.text, why))
			}
		}
		switch {
		case !tfIDRE.MatchString(r.id):
			add("the ID is not TF-AREA-N")
		case seen[r.id]:
			add("two rules share the ID")
		}
		seen[r.id] = true
		if !boldRE.MatchString(r.text) {
			add("the rule doesn't open in bold")
		}
		if r.kind != "must" && r.kind != "recommended" {
			add(fmt.Sprintf("the kind is %q, want must or recommended", r.kind))
		}
		var first string
		var cited []string
		if r.source == "" {
			add("no source")
		}
		for c := range strings.SplitSeq(r.source, ", why ") {
			if r.source == "" {
				break
			}
			add(tfCite(c, src))
			if m := tfCiteRE.FindStringSubmatch(c); m != nil {
				cited = append(cited, m[1]+"#"+m[2])
				if first == "" {
					first = m[1] + "#" + m[2]
				}
			}
		}
		if r.check != "" {
			add(tfEnabled(r.check, configs[r.id]))
		}
		q, ok := quotes[r.id]
		if !ok {
			add("no quote it rests on")
			continue
		}
		if first != q.page+"#"+q.heading {
			add(fmt.Sprintf("its quote is under %s#%s, not under its first source %s", q.page, q.heading, first))
			continue
		}
		text, _ := src.text(q.page)
		if body, _ := under(text, q.heading); !strings.Contains(body, q.words) {
			add(fmt.Sprintf("%s, %q doesn't say %q", q.page, q.heading, q.words))
		}
		k, why := tfKind(q.words), q.words
		if a, ok := also[r.id]; ok {
			at := a.page + "#" + a.heading
			atext, _ := src.text(a.page)
			abody, _ := under(atext, a.heading)
			switch {
			case at == first || !slices.Contains(cited, at):
				add(fmt.Sprintf("its second quote is under %s, not under another source it cites", at))
			case !strings.Contains(abody, a.words):
				add(fmt.Sprintf("%s, %q doesn't say %q", a.page, a.heading, a.words))
			case tfKind(a.words) == "must":
				k, why = "must", a.words
			}
		}
		if (r.kind == "must" || r.kind == "recommended") && r.kind != k {
			add(fmt.Sprintf("the kind is %s, but its quote %q makes it %s", r.kind, why, k))
		}
	}
	for id := range quotes {
		if !seen[id] {
			problems = append(problems, id+": a quote for no rule")
		}
	}
	for id := range also {
		if !seen[id] {
			problems = append(problems, id+": a second quote for no rule")
		}
	}
	slices.Sort(problems)
	return problems
}

func tfRealSources(t *testing.T) tfSources {
	t.Helper()
	excerpts, ok := section(read(t, tfSpec), tfExcerpts)
	if !ok {
		t.Fatalf("%s has no section ## %s", tfSpec, tfExcerpts)
	}
	return tfSources{google: os.DirFS(filepath.Join("..", "..", filepath.FromSlash(googleDir))), excerpts: excerpts}
}

func TestTheTerraformSkill(t *testing.T) {
	for _, p := range tfCheck(read(t, "skills/terraform/SKILL.md"), tfRealSources(t), tfQuotes, tfAlso) {
		t.Error(p)
	}
}

func TestTheTerraformSkillsSections(t *testing.T) {
	skill := read(t, "skills/terraform/SKILL.md")
	for _, s := range []string{"Overview", "When to use", "Process", "Rules", "Checked by", "Where the sources differ", "Common rationalizations", "Red flags", "Verification", "Changelog"} {
		if _, ok := section(skill, s); !ok {
			t.Errorf("no section ## %s", s)
		}
	}
}

// The skill's counts are the tables' counts: 30 rules that need judgement and
// 11 that a check enforces (#80).
func TestTheTerraformSkillsCounts(t *testing.T) {
	skill := read(t, "skills/terraform/SKILL.md")
	rs, _ := table(skill, "Rules", rulesHeader)
	cs, _ := table(skill, "Checked by", checkedHeader)
	if len(rs) != 30 || len(cs) != 11 {
		t.Errorf("%d rules and %d checked, want 30 and 11", len(rs), len(cs))
	}
	if !strings.Contains(skill, "Forty-one rules") || !strings.Contains(skill, "Thirty need judgement") || !strings.Contains(skill, "Eleven are") {
		t.Error("the Overview's counts aren't 41, 30 and 11")
	}
}

// The pins in the skill and in this test are the ones the sources record.
func TestTheTerraformPinsAreTheSources(t *testing.T) {
	if !strings.Contains(read(t, googleDir+"/SOURCE.md"), "Retrieved | "+tfRetrieved) {
		t.Errorf("SOURCE.md records another day than %s", tfRetrieved)
	}
	if !regexp.MustCompile("web-unified-docs` at `" + tfCommit + "`\\]\\(https://github.com/hashicorp/web-unified-docs/blob/" + tfCommit + "[0-9a-f]{33}/").MatchString(read(t, tfSpec)) {
		t.Errorf("the spec pins the style guide at another commit than %s", tfCommit)
	}
}

const (
	tfInv  = "[`a.md#Rule one`](../../third_party/google-cloud-terraform-best-practices/a.md#rule-one) retrieved `2026-12-25`"
	tfHash = "[`style.mdx#Resource naming`](../../docs/work/80/spec.md#resource-naming) at `9327005`"
	tfGood = "# terraform\n\n## Rules\n\n" +
		"| ID | Rule | Kind | Source | Doesn't apply when |\n|---|---|---|---|---|\n" +
		"| TF-NAME-1 | **One.** | must | " + tfHash + ", why " + tfInv + " | never |\n" +
		"| TF-RES-1 | **Two.** | recommended | " + tfInv + " | never |\n" +
		"\n## Checked by\n\n" +
		"| ID | Rule | Kind | Check | Config line | Source | Doesn't apply when |\n|---|---|---|---|---|---|---|\n" +
		"| TF-VAR-5 | **Three.** | recommended | `tflint` rule `terraform_typed_variables` | the `recommended` preset | " + tfInv + " | never |\n" +
		"| TF-NAME-4 | **Four.** | recommended | `tflint` rule `terraform_naming_convention` | `rule \"terraform_naming_convention\" { enabled = true }`, not in `recommended` | " + tfInv + " | never |\n" +
		"| TF-FMT-1 | **Five.** | recommended | `terraform fmt` | CI runs `terraform fmt -check` | " + tfInv + " | never |\n" +
		"\n## Changelog\n"
	tfPage     = "# A\n\n## Rule one\n\nSay one.\n\n```sh\n# Fenced\n```\n\n## Rule two\n\nSay two.\n"
	tfExcerpt  = "\n### Resource naming\n\n> Always name it.\n\n### Variables\n\n> Type it.\n"
	tfTwoQuote = "Say one."
)

func TestTerraformCheckRefuses(t *testing.T) {
	quotes := map[string]tfQuote{
		"TF-NAME-1": {styleGuide, "Resource naming", "Always name it."},
		"TF-RES-1":  {"a.md", "Rule one", tfTwoQuote},
		"TF-VAR-5":  {"a.md", "Rule one", tfTwoQuote},
		"TF-NAME-4": {"a.md", "Rule one", tfTwoQuote},
		"TF-FMT-1":  {"a.md", "Rule one", tfTwoQuote},
	}
	two := "| TF-RES-1 | **Two.** | recommended | " + tfInv + " |"
	three := "| `tflint` rule `terraform_typed_variables` | the `recommended` preset |"
	for _, tc := range []struct {
		name     string
		old, new string // the change to tfGood
		quote    string // a rule whose quote changes, to words
		words    string
		also     map[string]tfQuote // second quotes
		want     string             // "" when the skill passes
	}{
		{name: "the good skill"},
		{name: "a rule with no source", old: two, new: "| TF-RES-1 | **Two.** | recommended | |", want: "no source"},
		{name: "a source with no pin", old: two, new: strings.Replace(two, " retrieved `2026-12-25`", "", 1), want: "is not [`FILE#HEADING`](LINK)"},
		{name: "a page retrieved another day", old: two, new: strings.Replace(two, "2026-12-25", "2026-11-01", 1), want: "retrieved 2026-11-01, not retrieved the pinned 2026-12-25"},
		{name: "a page cited at a commit", old: two, new: strings.Replace(two, "retrieved `2026-12-25`", "at `9327005`", 1), want: "not retrieved the pinned"},
		{name: "the style guide at another commit", old: tfHash, new: strings.Replace(tfHash, "9327005", "1234567", 1), want: "at 1234567, not at the pinned 9327005"},
		{name: "a heading the page lacks", old: two, new: strings.NewReplacer("#Rule one", "#Rule six", "#rule-one", "#rule-six").Replace(two), want: `a.md has no heading "Rule six"`},
		{name: "a heading that is a comment in a fence", old: two, new: strings.NewReplacer("#Rule one", "#Fenced", "#rule-one", "#fenced").Replace(two), want: `a.md has no heading "Fenced"`},
		{name: "a style guide heading the spec doesn't quote", old: tfHash, new: strings.NewReplacer("#Resource naming", "#Outputs", "#resource-naming", "#outputs").Replace(tfHash), want: `the spec quotes no heading "Outputs"`},
		{name: "a page that isn't there", old: two, new: strings.ReplaceAll(two, "a.md", "b.md"), want: "the page can't be read"},
		{name: "a source outside the pages", old: two, new: strings.ReplaceAll(two, "a.md", "SOURCE.md"), want: "is not a vendored page"},
		{name: "a link to another place", old: two, new: strings.Replace(two, "#rule-one", "#rule-two", 1), want: "the source links to"},
		{name: "a style guide link to the site", old: tfHash, new: strings.Replace(tfHash, "../../docs/work/80/spec.md", "https://developer.hashicorp.com/terraform/language/style", 1), want: "the source links to"},
		{name: "a duplicate ID", old: "TF-RES-1", new: "TF-NAME-1", want: "two rules share the ID"},
		{name: "a duplicate ID across the tables", old: "| TF-VAR-5 |", new: "| TF-NAME-1 |", want: "two rules share the ID"},
		{name: "an ID of another shape", old: "TF-RES-1", new: "G-RES-1", want: "the ID is not TF-AREA-N"},
		{name: "another kind", old: "| recommended | " + tfInv + " | never |\n\n", new: "| invariant | " + tfInv + " | never |\n\n", want: `the kind is "invariant"`},
		{name: "a must rule whose quote only recommends", old: two, new: strings.Replace(two, "| recommended |", "| must |", 1), want: `the kind is must, but its quote "Say one." makes it recommended`},
		{name: "a recommended rule whose quote says always", old: "| **One.** | must |", new: "| **One.** | recommended |", want: `the kind is recommended, but its quote "Always name it." makes it must`},
		{name: "a recommended rule whose second quote says always", old: two, new: "| TF-RES-1 | **Two.** | recommended | " + tfInv + ", why " + tfHash + " |", also: map[string]tfQuote{"TF-RES-1": {styleGuide, "Resource naming", "Always name it."}}, want: `the kind is recommended, but its quote "Always name it." makes it must`},
		{name: "a second quote under a source the rule doesn't cite", also: map[string]tfQuote{"TF-RES-1": {styleGuide, "Resource naming", "Always name it."}}, want: "its second quote is under style.mdx#Resource naming, not under another source it cites"},
		{name: "a second quote for no rule", also: map[string]tfQuote{"TF-OUT-9": {"a.md", "Rule one", tfTwoQuote}}, want: "TF-OUT-9: a second quote for no rule"},
		{name: "a rule not in bold", old: "**Two.**", new: "Two.", want: "doesn't open in bold"},
		{name: "a quote that isn't under its heading", quote: "TF-RES-1", words: "Say two.", want: `doesn't say "Say two."`},
		{name: "a quote under another heading than the first source", old: tfHash + ", why " + tfInv, new: tfInv + ", why " + tfHash, want: "not under its first source"},
		{name: "a rule with no quote", quote: "TF-RES-1", want: "no quote it rests on"},
		{name: "a check it can't look up", old: three, new: "| trivy | x |", want: "is not `terraform fmt`"},
		{name: "a tflint rule that isn't in the ruleset", old: "terraform_typed_variables", new: "terraform_typed_outputs", want: "is not a rule of tflint-ruleset-terraform v0.15.0"},
		{name: "a recommended rule said to need enabling", old: three, new: "| `tflint` rule `terraform_typed_variables` | `rule \"terraform_typed_variables\" { enabled = true }`, not in `recommended` |", want: "is in the recommended preset"},
		{name: "a rule outside the preset said to be in it", old: "`rule \"terraform_naming_convention\" { enabled = true }`, not in `recommended`", new: "the `recommended` preset", want: "is not in the recommended preset"},
		{name: "a command the config line doesn't name", old: "CI runs `terraform fmt -check`", new: "CI runs it", want: "doesn't name the command terraform fmt"},
		{name: "no Checked by section", old: "## Checked by", new: "## Checks", want: "no section ## Checked by"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			skill := strings.Replace(tfGood, tc.old, tc.new, 1)
			q := map[string]tfQuote{}
			for id, v := range quotes {
				q[id] = v
			}
			if tc.quote != "" {
				if tc.words == "" {
					delete(q, tc.quote)
				} else {
					v := q[tc.quote]
					v.words = tc.words
					q[tc.quote] = v
				}
			}
			if tc.want != "" && skill == tfGood && tc.quote == "" && tc.also == nil {
				t.Fatal("the fixture is the good skill unchanged")
			}
			src := tfSources{google: fstest.MapFS{"a.md": {Data: []byte(tfPage)}}, excerpts: tfExcerpt}
			got := tfCheck(skill, src, q, tc.also)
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
