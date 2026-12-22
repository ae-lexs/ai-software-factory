package skills

import (
	"regexp"
	"slices"
	"strings"
)

const (
	// A name in backticks, bold or not, maybe as a command: `/factory-new`.
	nameTick = "\\**`/?[A-Za-z0-9-]+`\\**"
	// Names in a row: `a`, `b` and the `c`; a Markdown list's items too.
	nameList = nameTick + "(?:[\\s,;&/+*-]*(?:(?:and|or|then|plus)\\s+)?(?:the\\s+)?" + nameTick + ")*"
	// Between a name and the word after it: marks and spaces, on one line or
	// over one line's end. A blank line ends it.
	gap = "[ \t(*-]*(?:\n[ \t>]*)?[ \t(*-]*"
)

var (
	// A path's skills/<name>, from the tree's top or the factory's folder; not
	// inside another URL or under another folder.
	pathRE = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9_./~-])(?:(?:\.{1,2}/)+|/|(?:ae-lexs/)?ai-software-factory/)?skills/([A-Za-z0-9_.<>-]+)`)
	// The same in the factory's own URLs.
	urlRE = regexp.MustCompile(`(?i)(?:github\.com/ae-lexs/ai-software-factory/(?:blob|tree)|raw\.githubusercontent\.com/ae-lexs/ai-software-factory)/[^\s/)]+/skills/([A-Za-z0-9_.<>-]+)`)
	// The names beside the word skill or skills.
	beforeRE = regexp.MustCompile("(?i)(" + nameList + ")" + gap + `skills?\b`)
	afterRE  = regexp.MustCompile(`(?i)\bskills?\b(?:\s+(?:named|called)\b)?[\s,:(*+-]*(` + nameList + ")")
	// The names that open a "New skill:" line, in a list, a quote or a table too;
	// they end at the line's end (factory#228).
	newRE = regexp.MustCompile(`(?im)^[ \t]*(?:(?:[-*+>|]|[0-9]+[.)])[ \t]*)*New skills?:[ \t*]*(` +
		nameTick + "(?:[ \t,;&/+*-]*(?:(?:and|or|then|plus)[ \t]+)?(?:the[ \t]+)?" + nameTick + ")*)")
	tickRE = regexp.MustCompile("`/?([^`\n]+)`")
)

// Named returns the skills a spec's text names, sorted (factory#222): by path
// (skills/<name>, or a file under it; in the factory's own URLs too), or by
// names in backticks, one or a list, beside the word skill or skills. Another
// URL names none. A skill the item itself creates is declared on a line
// "New skill: `<name>`", and isn't returned; only the names that open that
// line, and stand on it, are declared.
func Named(spec string) []string {
	made := map[string]bool{}
	for _, m := range newRE.FindAllStringSubmatch(spec, -1) {
		for _, n := range ticked(m[1]) {
			made[n] = true
		}
	}
	// Without the declarations, so that no list of names starts in one and runs
	// on into the next paragraph.
	spec = newRE.ReplaceAllString(spec, "New:")
	var found []string
	for _, re := range []*regexp.Regexp{pathRE, urlRE} {
		for _, m := range re.FindAllStringSubmatch(spec, -1) {
			found = append(found, strings.ToLower(strings.TrimRight(m[1], ".")))
		}
	}
	for _, re := range []*regexp.Regexp{beforeRE, afterRE} {
		for _, m := range re.FindAllStringSubmatch(spec, -1) {
			found = append(found, ticked(m[1])...)
		}
	}
	var out []string
	for _, n := range found {
		if nameRE.MatchString(n) && !made[n] {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// ticked is the names in backticks in a list of them.
func ticked(list string) []string {
	var out []string
	for _, m := range tickRE.FindAllStringSubmatch(list, -1) {
		out = append(out, strings.ToLower(m[1]))
	}
	return out
}
