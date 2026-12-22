package prompt

import (
	"path/filepath"
	"regexp"
	"strings"
)

var (
	// A line labelled as what the work is built from: "- **Source:** ...".
	sourceLabelRE = regexp.MustCompile(`(?i)^\s*(?:(?:[-*+>|]|[0-9]+[.)])\s*)*\**sources?\**\s*:`)
	// The label alone: the list under it holds the sources.
	bareLabelRE = regexp.MustCompile(`:\**\s*$`)
	itemRE      = regexp.MustCompile(`^\s*(?:[-*+]|[0-9]+[.)])\s|^\s*$`)
	urlRE       = regexp.MustCompile(`https?://[^\s)>\]"\x60]+`)
	// An instruction whose object is the link itself: "Read [x](URL)", "then
	// open URL". A URL in brackets after something else is a citation.
	readURLRE = regexp.MustCompile(`(?im)(?:^|[.;:]\s+|\b(?:then|and|must|to|first|please|should)\s+)[\s>*+|-]*(?:[0-9]+[.)]\s+)?\**` +
		`(?:read|open|fetch|download|clone|copy|follow|consult|study|browse|visit)\**\s+` +
		`[^.;|(\[]{0,80}?(?:\[[^\]\n]*\]\()?<?(https?://[^\s)>\]"\x60]+)`)
	referenceRE = regexp.MustCompile(`(?i)^#{1,6}\s+(?:references?|links?|related|changelog)\b`)
)

// source is one URL a spec sends the child to, on a 0-based line of the spec.
type source struct {
	line int
	url  string
}

// sources returns the URLs the spec tells the child to work from (#218 (c)):
// every URL on a line labelled Source or Sources, or in the list under such a
// line that holds only the label, and the URL that is the
// object of a reading instruction. Any other link is a reference. So is a link
// under a References, Links, Related or Changelog heading, in a code fence, or
// on a line that also names, in backticks, a path the child's tree holds: the
// copy it reads instead. A file of repo, the item's own (OWNER/REPO), that the
// tree holds is read there too.
func sources(spec, repo string, o Opts) []source {
	lines := strings.Split(spec, "\n")
	skip := make([]bool, len(lines))
	fence, refs := false, false
	for i, l := range lines {
		switch {
		case strings.HasPrefix(strings.TrimSpace(l), "```"):
			fence = !fence
			skip[i] = true
		case !fence && headingRE.MatchString(l):
			refs = referenceRE.MatchString(l)
		}
		skip[i] = skip[i] || fence || refs || copyInTree(l, o)
		if skip[i] {
			lines[i] = "" // so an instruction can't run on over it
		}
	}
	var out []source
	seen := map[source]bool{}
	add := func(s source) {
		s.url = strings.TrimRight(s.url, ".,;:")
		if !seen[s] && !ownFile(s.url, repo, o) {
			seen[s] = true
			out = append(out, s)
		}
	}
	list := false // in the list under a bare label
	for i, l := range lines {
		label := sourceLabelRE.MatchString(l)
		list = label && bareLabelRE.MatchString(l) || list && itemRE.MatchString(l)
		if label || list {
			for _, u := range urlRE.FindAllString(l, -1) {
				add(source{i, u})
			}
		}
	}
	text := strings.Join(lines, "\n")
	for _, m := range readURLRE.FindAllStringSubmatchIndex(text, -1) {
		add(source{strings.Count(text[:m[2]], "\n"), text[m[2]:m[3]]})
	}
	return out
}

// ownFile reports whether url is a file of repo that the child's tree holds.
func ownFile(url, repo string, o Opts) bool {
	rest, ok := strings.CutPrefix(url, "https://github.com/"+repo+"/blob/")
	if repo == "" || !ok || len(o.Roots) == 0 {
		return false
	}
	_, p, _ := strings.Cut(rest, "/") // after the ref
	p, _, _ = strings.Cut(p, "#")
	p = filepath.Join(o.Roots[0], p)
	return p != filepath.Clean(o.Roots[0]) && inside(p, o.Roots) && o.exists(p)
}

// copyInTree reports whether a line names a path the child's tree holds.
func copyInTree(l string, o Opts) bool {
	if len(o.Roots) == 0 {
		return false
	}
	for _, m := range spanRE.FindAllStringSubmatch(l, -1) {
		p := m[1]
		if strings.Contains(p, "/") && !strings.Contains(p, "://") && !strings.ContainsAny(p, " \t") &&
			inside(filepath.Join(o.Roots[0], p), o.Roots) && o.exists(filepath.Join(o.Roots[0], p)) {
			return true
		}
	}
	return false
}
