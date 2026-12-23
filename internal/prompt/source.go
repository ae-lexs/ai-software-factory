package prompt

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// inRepo may stand between "copied" or "a copy" and its place.
const inRepo = `(?:\s+(?:in|into|to)\s+(?:the|this|our)\s+(?:repo|tree))?`

var (
	urlRE = regexp.MustCompile(`(?i)https?://[^\s)>\]"\x60]+`)
	// What a line opens with before its text: list markers, quote marks, a
	// table's bar, a task box.
	openerRE = regexp.MustCompile(`^\s*(?:(?:[-*+]|[0-9]+[.)])\s+|>\s?|\|\s*)*(?:\[[ xX]\]\s+)?`)
	itemRE   = regexp.MustCompile(`^[\s>]*(?:[-*+]|[0-9]+[.)])\s`)
	// A block labelled as what the work is built from: "**Source:** ...", or a
	// table row whose first cell is Source.
	sourceLabelRE = regexp.MustCompile(`(?i)^_*sources?(?:\s*\([^)]*\))?_*\s*[:|]`)
	// A line labelled as something else: it ends what a Source label on a later
	// line of the block covers. Not Link, Reference or See also: under a source
	// they give its address.
	otherLabelRE = regexp.MustCompile(`(?i)^_*(?:(?:parent|related)(?:\s+(?:issues?|prs?|links?|epic))?|part\s+of|decisions?|decided|` +
		`owner|appetite|issues?|prs?|epic|context|discussion|tracked\s+in|depends\s+on|block(?:s|ed\s+by)|follow-?ups?(?:\s+(?:of|to))?)(?:\s*\([^)\n]*\))?_*\s*:`)
	bareLabelRE = regexp.MustCompile(`(?i)^_*sources?(?:\s*\([^)]*\))?_*\s*:[\s_]*$`)
	// A reading instruction, up to its verb: at the start of a sentence or a
	// clause, after the words that may come before an order to the reader.
	readRE = regexp.MustCompile(`(?i)(^|[,:]\s+|\bthen\s+|\band\s+)` +
		`(?:(?:also|always|first|next|now|then|please|finally|[a-z]+ly|and|` +
		`you\s+(?:must|should|can|may|will|need\s+to|have\s+to)|(?:the\s+)?child\s+(?:must|should|can|needs\s+to))[,\s]+)*` +
		`(?:(?:read|open|fetch|download|clone|copy|follow|consult|study|browse|visit|(?:start|begin)\s+by\s+reading)\s|read:)`)
	// The verb read as a noun or an adjective.
	notReadRE  = regexp.MustCompile(`(?i)^\s*(?:up\b|(?:questions?|findings?|follow-?ups?|risks?|gaps?|concerns?|issues?|items?|points?|decisions?|threads?|tasks?|work|prs?|pull)\b)`)
	notLineRE  = regexp.MustCompile(`(?i)^\s*(?:design\s+questions?\b|access\s*(?:for\b[^:\n]*)?:)`) // the same, on a later line only
	copyNounRE = regexp.MustCompile(`(?i)^copy(?:\s+(?:is|at|in|under)\b|:)`)                        // "Copy at `path/`", not an order
	// Someone else is the clause's subject, not the reader.
	subjectRE = regexp.MustCompile("(?i)^(?:`|(?:the|a|an|it|its|this|that|these|those|each|every|our)\\b)")
	childRE   = regexp.MustCompile(`(?i)^the\s+child\b`)
	// Words after which a link is about the sentence, not the verb's object.
	citeRE = regexp.MustCompile(`(?i)\b(?:as|decided|per|see|seen|by|which|that|because|since|before|after|when|while|so|if|until|unless|like|is|are|was|were|has|have|parent)\b`)
	textRE = regexp.MustCompile(`\[[^\]\n]*\]`) // a link's own text
	// Between a link and the path of its copy in the tree, and the reverse. Only
	// a clause that says the path is the copy counts (factory#228), the whole of
	// it, so "make a copy in" doesn't: "copied to", "a copy is in", or a plain
	// "at" right after the link; and "`path/`, a copy of", "`path/` (copied from".
	copyRE = regexp.MustCompile(`(?i)(?:^[\s)\],(*]*|[),(;:\n]\s*|\s[-–—]\s+)(?:(?:now|already|is|which\s+is)\s+)?(?:` +
		`(?:copied|vendored|mirrored|checked\s+in)(?:\s+verbatim|\s+\([^)\n]*\)|\s+with\s+its\s+license)?` + inRepo + `\s+(?:to|at|in|into|under|as)(?:\s+the\s+folder)?|` +
		`(?:with\s+)?(?:(?:an?|the|its|our|whose|local|full|pinned|vendored|verbatim)\s+){0,3}copy(?:\s+(?:is|lives))?` + inRepo + `(?:\s+(?:at|in|under|is)|\s*[:,]))\s*[\[(*]*$`)
	atRE     = regexp.MustCompile(`(?i)^[\s)\],(*]*(?:now\s+)?(?:in\s+the\s+(?:repo|tree)\s+)?at\s*[\[(*]*$`)
	copyOfRE = regexp.MustCompile(`(?i)^\*{0,2}(?:\s*[,(:]\s*|\s+[-–—]\s+|\s+(?:is|holds|has)\s+)(?:(?:an?|the|our|the\s+repo's)\s+)?(?:(?:local|full|vendored|pinned|verbatim)\s+)?` +
		`(?:copy\s+of|(?:copied|vendored)(?:\s+verbatim)?(?:\s+on\s+[0-9-]+)?\s+from)\b[^,;]*$`)
	// The copy isn't made yet, or isn't what the path is: between the two, right
	// after them, or in the verb before them.
	notCopyRE = regexp.MustCompile(`(?i)(?:\b(?:and|then|goes|be|not|never|no|will|must|should|makes?|creates?|adds?|puts?|keeps?|gets?|needs?|wants?|once|when|until|without|cannot|missing|still)\b|n't\b)`)
	noCopyRE  = regexp.MustCompile(`(?i)^[\s)\]*]*(?:(?:is|are)\s+)?(?:missing|not|to\s+be|still|once|needs|must|should|will|isn't|doesn't)\b`)
	storeRE   = regexp.MustCompile(`(?i)\b(?:clone|download|copy|fetch|vendor|mirror|put|save|store|add|make|create|write|keep|get|needs?|wants?)\s+(?:[^\s,;:]+\s+){0,3}[\[(*]*$`)
	// A second step after the reading: the list may be that step's.
	nextRE     = regexp.MustCompile(`(?i)\b(?:and|then|goes)\b`)
	sentenceRE = regexp.MustCompile(`[.;!?][)"']*\s+|\s\|\s`)
	// A heading (or a bold line) that is only a list of references.
	referenceRE = regexp.MustCompile(`(?i)^(#{1,6}\s+(?:[0-9.]+\s+)?|\*\*)(?:references?|links?|related(?:\s+(?:links?|work|issues?))?|changelog|see\s+also|further\s+reading):?(?:\*\*)?:?\s*$`)
	// A bold label, or a bold line: what is under it is its own.
	boldLabelRE = regexp.MustCompile(`^\*\*[^*]+(?::\*\*|\*\*\s*:|\*\*\s*$)`)
	// A line that ends a list in Markdown, or opens a block of HTML.
	breakRE = regexp.MustCompile(`^(?:-{3,}|\*{3,}|_{3,})\s*$|^<[/!a-zA-Z]`)
	fenceRE = regexp.MustCompile("^\\s*[>\\s]*(?:(```+)[^`]*|(~~~+).*)$")
	ownRE   = regexp.MustCompile(`(?i)^https?://github\.com/([^/]+/[^/]+)/(?:blob|tree)/[^/]+/([^?#]+)`)
)

// source is one URL a spec sends the child to, on a 0-based line of the spec.
type source struct {
	line int
	url  string
}

// block is one paragraph, list item or table row: its lines without their
// markers, joined by a newline each, so a match's line can be counted.
type block struct {
	start int
	item  bool
	text  string
}

// blocks splits a spec, leaving out code fences, what is under a heading that
// only lists references, its subheadings included, and the list right under a
// bold line that says the same.
func blocks(spec string) []block {
	var out []block
	fence, open := "", false                   // open: the next plain line continues the last block
	refs := 0                                  // the references heading's level, 0 outside one
	bold, inItem, after := false, false, false // under a bold references label; in an item of its list; after a blank line
	mark := byte(0)                            // the mark of that list's items: "-", or the "." of "1."
	for i, l := range strings.Split(spec, "\n") {
		if m := fenceRE.FindStringSubmatch(l); m != nil && (fence == "" || strings.HasPrefix(m[1]+m[2], fence)) {
			if fence == "" {
				bold = bold && strings.TrimLeft(l, " \t") != l // not indented: it ends the list
				fence = m[1] + m[2]                            // the whole marker: a shorter one doesn't close it
			} else {
				fence = ""
			}
			open = false
			continue
		}
		if fence != "" {
			continue
		}
		head := headingRE.MatchString(l)
		if level := len(l) - len(strings.TrimLeft(l, "#")); head && refs > 0 && level <= refs {
			refs = 0
		}
		text := strings.ReplaceAll(openerRE.ReplaceAllString(l, ""), "**", "")
		blank := strings.TrimSpace(text) == ""
		item, row := itemRE.MatchString(l), strings.HasPrefix(strings.TrimLeft(l, "> \t"), "|")
		if m := referenceRE.FindStringSubmatch(l); m != nil && refs == 0 {
			if refs = strings.Count(m[1], "#"); refs == 0 {
				bold, inItem, open, mark = true, false, false, 0
				continue
			}
		}
		if bold {
			// Its list: the items, and the lines that go on one of them. A line
			// that isn't indented ends it when it is a heading, a label, a table
			// row, a break, an instruction, or an item of another list.
			if indented := strings.TrimLeft(l, " \t") != l; item && !indented {
				m := strings.Fields(l)[0]
				inItem = mark == 0 || mark == m[len(m)-1]
				mark = m[len(m)-1]
			} else {
				ends := !indented && (head || row || after || boldLabelRE.MatchString(l) || breakRE.MatchString(l) || opensLine(text))
				inItem = item || inItem && (blank || !ends)
			}
			after = blank
			if inItem || blank {
				continue
			}
			bold = false
		}
		if refs > 0 || blank {
			open = false
			continue
		}
		if open && !item && !row && !head {
			out[len(out)-1].text += "\n" + text
			continue
		}
		out = append(out, block{i, item, text})
		open = !row && !head
	}
	return out
}

// sources returns the URLs the spec tells the child to work from (#218 (c)):
// every URL of a block (a paragraph, a list item, a table row) from a Source or
// Sources label on, or of the list under a label or a reading instruction that
// ends in a colon, and every URL that is the object of a reading instruction.
// The label or the instruction may open the block, a later line of it or a
// sentence (#228); a label that opens the block covers all of it, and an
// instruction all of its sentence, whatever its lines open with. Any other link
// is a reference. A URL whose copy the same sentence names, and a file of repo,
// the item's own (OWNER/REPO), that the tree holds are read in the tree.
func sources(spec, repo string, o Opts) []source {
	var out []source
	list := false // the items under a bare label or instruction
	for _, b := range blocks(spec) {
		list = list && b.item
		all := list || sourceLabelRE.MatchString(b.text)
		whole := wholeObjects(b.text)
		labelled, last := false, ""
		for _, p := range sentences(b.text) {
			s := b.text[p[0]:p[1]]
			if last = s; otherLabelRE.MatchString(s) {
				labelled = false
			} else if m := sourceLabelRE.FindString(b.text[p[0]:]); strings.HasSuffix(m, ":") {
				labelled = true
			}
			urls := urlRE.FindAllStringIndex(s, -1)
			read := objects(s, urls)
			for k, u := range urls {
				url := strings.TrimRight(s[u[0]:u[1]], ".,;:")
				if (all || labelled || slices.Contains(read, k) || slices.Contains(whole, p[0]+u[0])) && !ownFile(url, repo, o) && !hasCopy(s, urls, k, o) {
					src := source{b.start + strings.Count(b.text[:p[0]+u[0]], "\n"), url}
					if !slices.Contains(out, src) {
						out = append(out, src)
					}
				}
			}
		}
		list = list || bareLabelRE.MatchString(last) || bareRead(last) || bareRead(b.text)
	}
	return out
}

// wholeObjects returns where the URLs that a reading instruction names start in
// a block, each sentence read whole, over its lines.
func wholeObjects(text string) []int {
	var out []int
	at := 0
	for _, e := range append(sentenceRE.FindAllStringIndex(text, -1), []int{len(text), len(text)}) {
		s := text[at:e[0]]
		urls := urlRE.FindAllStringIndex(s, -1)
		for _, k := range objects(s, urls) {
			out = append(out, at+urls[k][0])
		}
		at = e[1]
	}
	return out
}

// sentences returns where each sentence of a block starts and ends. A line that
// opens with a label, or with a reading instruction in a capital, starts one
// too; a verb in lower case goes on the line above ("The CLI must\nfetch URL").
func sentences(text string) [][2]int {
	var out [][2]int
	at := 0
	end := func(to, next int) {
		out = append(out, [2]int{at, to})
		at = next
	}
	lines := func(to int) {
		for p := at; p < to; p++ {
			if text[p] == '\n' && opensLine(text[p+1:]) {
				end(p, p+1)
			}
		}
	}
	for _, e := range sentenceRE.FindAllStringIndex(text, -1) {
		lines(e[0])
		end(e[0], e[1])
	}
	lines(len(text))
	end(len(text), len(text))
	return out
}

// opensLine reports whether a line starts a sentence of its own.
func opensLine(l string) bool {
	if n := strings.IndexByte(l, '\n'); n >= 0 {
		l = l[:n+1] // its end is the space after a verb
	}
	if sourceLabelRE.MatchString(l) || otherLabelRE.MatchString(l) {
		return true
	}
	m := readRE.FindStringIndex(l)
	return m != nil && !copyNounRE.MatchString(l) && m[0] == 0 && l[0] >= 'A' && l[0] <= 'Z' && !notReadRE.MatchString(l[m[1]:]) && !notLineRE.MatchString(l[m[1]:])
}

// verbs returns where each reading instruction's object starts in a sentence.
func verbs(s string) []int {
	var out []int
	for _, m := range readRE.FindAllStringSubmatchIndex(s, -1) {
		other := m[0] > 0 && subjectRE.MatchString(s) && !childRE.MatchString(s)
		if !other && !notReadRE.MatchString(s[m[1]:]) {
			out = append(out, m[1])
		}
	}
	return out
}

// objects returns which of a sentence's URLs a reading instruction names: the
// ones after its verb, up to a word that makes the next one a citation.
func objects(s string, urls [][]int) []int {
	var out []int
	for _, at := range verbs(s) {
		for k, u := range urls {
			if u[0] < at {
				continue
			}
			if citeRE.MatchString(textRE.ReplaceAllString(s[at:u[0]], "")) {
				break
			}
			out, at = append(out, k), u[1]
		}
	}
	return out
}

// bareRead reports whether a block is a reading instruction whose object is
// the list under it: "Read these first:".
func bareRead(text string) bool {
	text = strings.TrimSpace(text)
	if !strings.HasSuffix(text, ":") || urlRE.MatchString(text) || sentenceRE.MatchString(text) {
		return false
	}
	at := verbs(text)
	return len(at) > 0 && !citeRE.MatchString(text[at[0]:]) && !nextRE.MatchString(text[at[0]:])
}

// hasCopy reports whether a sentence names, in backticks, the copy of its URL
// k that the child's tree holds: after it ("URL, copied to `path/`"), or before
// it ("`path/`, a copy of URL"), with no other URL between.
func hasCopy(s string, urls [][]int, k int, o Opts) bool {
	from, to := 0, len(s)
	if k > 0 {
		from = urls[k-1][1]
	}
	if k+1 < len(urls) {
		to = urls[k+1][0]
	}
	for _, m := range spanRE.FindAllStringSubmatchIndex(s, -1) {
		if m[0] < from || m[1] > to || !inTree(s[m[2]:m[3]], o) {
			continue
		}
		if m[0] >= urls[k][1] {
			gap := s[urls[k][1]:m[0]]
			says := copyRE.MatchString(gap) || atRE.MatchString(gap) && !storeRE.MatchString(s[from:urls[k][0]])
			if says && !notCopyRE.MatchString(gap) && !noCopyRE.MatchString(s[m[1]:]) {
				return true
			}
			continue
		}
		gap := textRE.ReplaceAllString(s[m[1]:urls[k][0]], "")
		if copyOfRE.MatchString(gap) && !notCopyRE.MatchString(gap) && !storeRE.MatchString(s[from:m[0]]) && !noCopyRE.MatchString(s[urls[k][1]:]) {
			return true
		}
	}
	return false
}

// ownFile reports whether url is a file or folder of repo that the child's
// tree holds.
func ownFile(url, repo string, o Opts) bool {
	m := ownRE.FindStringSubmatch(url)
	return m != nil && strings.EqualFold(m[1], repo) && inTree("./"+m[2], o)
}

// inTree reports whether p is a relative path, with a slash, that the child's
// tree holds.
func inTree(p string, o Opts) bool {
	if len(o.Roots) == 0 || !strings.Contains(p, "/") || strings.Contains(p, "://") || strings.ContainsAny(p, " \t\n") {
		return false
	}
	abs := filepath.Join(o.Roots[0], p)
	return abs != filepath.Clean(o.Roots[0]) && inside(abs, o.Roots) && o.exists(abs)
}
