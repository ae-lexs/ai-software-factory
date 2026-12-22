package skills

import (
	"regexp"
	"slices"
	"strings"
)

var (
	// A path's skills/<name>, not inside a URL or under another folder.
	pathRE = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9_./~-])(?:\./)?skills/([A-Za-z0-9_.<>-]+)`)
	// The name in backticks, bold or not, beside the word skill.
	beforeRE = regexp.MustCompile("(?i)`([A-Za-z0-9-]+)`\\**\\s+skill\\b")
	afterRE  = regexp.MustCompile("(?i)\\bskill[,:]?\\s+\\**`([A-Za-z0-9-]+)`")
	newRE    = regexp.MustCompile(`(?im)^\s*(?:[-*+]\s+)?(?:\*\*)?New skill:(.*)$`)
	tickRE   = regexp.MustCompile("`([^`\n]+)`")
)

// Named returns the skills a spec's text names, sorted (factory#222): by path
// (skills/<name>, or a file under it), or by the name in backticks beside the
// word skill. A URL names none. A skill the item itself creates is declared on
// a line "New skill: `<name>`", and isn't returned.
func Named(spec string) []string {
	made := map[string]bool{}
	for _, m := range newRE.FindAllStringSubmatch(spec, -1) {
		for _, n := range tickRE.FindAllStringSubmatch(m[1], -1) {
			made[strings.ToLower(n[1])] = true
		}
	}
	var out []string
	for _, re := range []*regexp.Regexp{pathRE, beforeRE, afterRE} {
		for _, m := range re.FindAllStringSubmatch(spec, -1) {
			n := strings.ToLower(strings.TrimRight(m[1], "."))
			if nameRE.MatchString(n) && !made[n] {
				out = append(out, n)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}
