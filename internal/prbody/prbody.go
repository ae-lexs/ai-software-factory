// Package prbody checks that each claim in a pull request body links its
// evidence or gives a stated reason (#294; review lens L2, whose mechanical
// part this is). It can't tell a claim from other prose, so it asks every list
// item, table row and paragraph. Whether a link resolves, or proves the claim,
// stays with the reviewer.
package prbody

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ae-lexs/ai-software-factory/internal/config"
)

// Help is `factory pr-body --help`.
const Help = `factory pr-body: each claim in a pull request body links its evidence, or says why not (factory#294).
  factory pr-body FILE     (- reads stdin)
A claim is each list item, each table row but the header, and each paragraph,
one whose words are all in backticks too. Not read: headings, HTML comments,
code blocks, link definitions, and HTML tags with no text. A paragraph or item
that ends in a colon right before a list or a table is its introduction, not a
claim. A comment or code block that never closes is refused: GitHub hides or
frames all that follows it.
Each claim needs one of these, outside backticks, as GitHub links them:
  an http(s) URL, bare or as a link's target, with no placeholder left in it;
    a reference link ([log][1]) counts when its definition has such a URL
  an issue or pull request: #12, owner/repo#12
  a commit: 7 to 40 hex digits with a letter and a digit, or owner/repo@sha
  a stated reason: (no link: the reason)
A relative link doesn't count: GitHub doesn't resolve one in a pull request.
A nested item is a claim of its own. A body with no claim at all is refused.
It reads the text only: it opens no link, and one that proves nothing passes.
factory review-folder runs this check, so factory run launches no reviewer on
a body that fails it.
Exit 0: every claim has one. Exit 1: "line N: ..." for each that doesn't.
Exit 2: usage, or a body that can't be read or isn't UTF-8. Exit 3: the
binary's pin isn't the clone's.
`

// Problem is one claim refused, and the line it starts on (0: the whole body).
type Problem struct {
	Line int
	Why  string
	Text string // the start of the line as written, if it helps
}

// Where is the problem without the body's own text. A comment that carries the
// text can be refused by the public-artifact check, and then nobody is told.
func (p Problem) Where() string {
	if p.Line == 0 {
		return p.Why
	}
	return fmt.Sprintf("line %d: %s", p.Line, p.Why)
}

func (p Problem) String() string {
	if p.Text == "" {
		return p.Where()
	}
	return p.Where() + ": " + p.Text
}

// Result is what Check found.
type Result struct {
	Claims   int // the claims read
	Reasons  int // those with a reason in place of a link
	Problems []Problem
}

type kind int

const (
	paragraph kind = iota
	item
	row
	code // a code block: it ends an introduction, and is never a claim
)

// block is one claim: its first line, that line as written, its text with mark
// for each backticked part, and for an item the columns of its marker and of
// its text.
type block struct {
	kind    kind
	line    int
	indent  int
	content int
	shown   string
	text    string
}

// mark stands for a code span: words, so a claim, but never evidence.
const mark = "\x01"

// tags are the HTML elements a pull request body uses. Any other <word> is a
// placeholder, which is text.
const tags = `(?i:</?(?:a|b|blockquote|br|center|code|dd|del|details|div|dl|dt|em|h[1-6]|hr|i|img|ins|kbd|li|ol|p|picture|pre|q|s|samp|source|span|strike|strong|sub|summary|sup|table|tbody|td|tfoot|th|thead|tr|tt|ul|var)(?:[\s/][^<>]*)?>)`

var (
	fenceRE   = regexp.MustCompile("^[ \t]*(`{3,}|~{3,})(.*)$")
	headingRE = regexp.MustCompile(`^ {0,3}#{1,6}([ \t]|$)`)
	ruleRE    = regexp.MustCompile(`^ {0,3}(-[ \t]*){3,}$|^ {0,3}(\*[ \t]*){3,}$|^ {0,3}(_[ \t]*){3,}$|^ {0,3}=+[ \t]*$`)
	itemRE    = regexp.MustCompile(`^([ \t]*)(?:[-*+]|\d{1,9}[.)])(?:[ \t]+(.*)|)$`)
	sepRE     = regexp.MustCompile(`^[ \t]*\|?[ \t]*:?-+:?[ \t]*(\|[ \t]*:?-+:?[ \t]*)*\|?[ \t]*$`)
	quoteRE   = regexp.MustCompile(`^ {0,3}>[ \t]?`)
	tagRE     = regexp.MustCompile(tags)
	startsTag = regexp.MustCompile(`^` + tags)
	setextRE  = regexp.MustCompile(`^ {0,3}(-+|=+)[ \t]*$`)
	defRE     = regexp.MustCompile(`^ {0,3}\[([^\[\]]+)\]:[ \t]*<?([^\s<>]+)>?(?:[ \t]+["'(].*)?[ \t]*$`)
	refRE     = regexp.MustCompile(`\[([^\[\]]+)\]`)
	todoRE    = regexp.MustCompile(`(?i)^(reason|todo|tbd)\W*$`)
	reasonRE  = regexp.MustCompile(`(?i)\(no link:([^)]*)\)`)
	urlRE     = regexp.MustCompile(`https?://[^\s<>()\[\]"|]+`)
	issueRE   = regexp.MustCompile(`(?:[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)?#\d+`)
	shaRE     = regexp.MustCompile(`(?:[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+@)?[0-9a-f]{7,40}`)
)

// Check reads body as GitHub renders it, near enough to find its claims.
func Check(body string) Result {
	var r Result
	bs, defs, open := blocks(body)
	for i, b := range bs {
		text := strings.TrimSpace(tagRE.ReplaceAllString(b.text, " "))
		if b.kind == code || !strings.ContainsFunc(text, func(c rune) bool { return unicode.IsLetter(c) || unicode.IsDigit(c) || string(c) == mark }) {
			continue
		}
		if b.kind != row && strings.HasSuffix(strings.TrimRight(text, "*_ "), ":") && i+1 < len(bs) && introduces(b, bs[i+1]) {
			continue
		}
		r.Claims++
		switch {
		case linked(b.text) || referenced(b.text, defs):
		case reasoned(b.text):
			r.Reasons++
		default:
			r.Problems = append(r.Problems, Problem{b.line, "no evidence link and no (no link: reason)", clip(b.shown)})
		}
	}
	if open != nil {
		r.Problems = append(r.Problems, *open)
	}
	if r.Claims == 0 {
		r.Problems = append(r.Problems, Problem{Why: "the body makes no claim a reviewer could check"})
	}
	return r
}

// introduces says whether next is the list or table that b leads into.
func introduces(b, next block) bool {
	return next.kind == row || next.kind == item && (b.kind != item || next.indent > b.indent)
}

// blocks splits body into its claims and code blocks. defs are its link
// definitions whose target is evidence. open is the comment or code block that
// never closes, if there is one.
func blocks(body string) (out []block, defs map[string]bool, unclosed *Problem) {
	body = strings.TrimPrefix(body, "\ufeff")
	body = strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\r", "\n")
	var (
		open      = -1 // the block a next line continues
		last      = -1 // the item an indented paragraph after a blank line continues
		blank     = true
		fence     string
		fenceIn   int  // the text column of the item that holds the fence; 0: none does
		fenceQ    bool // a quote holds it
		openedAt  int  // the line of the open fence or comment
		inComment bool
		inTable   bool
		quoted    bool
	)
	add := func(b block) {
		out = append(out, b)
		open = len(out) - 1
	}
	defs = map[string]bool{}
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		n, shown := i+1, line
		q := quoteRE.MatchString(line)
		line = quoteRE.ReplaceAllString(line, "")
		if fence != "" && (fenceQ && !q || strings.TrimSpace(line) != "" && indentOf(line) < fenceIn) {
			// The item or quote that holds the block ends here, and the block with it.
			fence = ""
		}
		if fence != "" {
			if m := fenceRE.FindStringSubmatch(line); m != nil && m[1][0] == fence[0] && len(m[1]) >= len(fence) && strings.TrimSpace(m[2]) == "" {
				fence = ""
			}
			continue
		}
		if !inComment {
			if m := fenceRE.FindStringSubmatch(line); m != nil && (m[1][0] == '~' || !strings.Contains(m[2], "`")) {
				fence, fenceQ, fenceIn, openedAt = m[1], q, holder(out, last, indentOf(line)), n
				add(block{kind: code, line: n})
				open, inTable, blank = -1, false, false
				continue
			}
			line = uncode(line)
		}
		was, wasIn := line, inComment
		line, inComment = uncomment(line, inComment, lines[i+1:])
		if inComment && (!wasIn || strings.Contains(was, "-->")) {
			openedAt = n
		}
		if q != quoted {
			open, last, inTable, quoted = -1, -1, false, q
		}
		if strings.TrimSpace(line) == "" {
			// A line that held only a comment isn't a blank line's break.
			if strings.TrimSpace(was) == "" {
				open, inTable, blank = -1, false, true
			}
			continue
		}
		indent := indentOf(line)
		if m := defRE.FindStringSubmatch(line); m != nil && open < 0 && !inTable {
			if evidenceURL(m[2], "") {
				defs[label(m[1])] = true
			}
			blank = false
			continue
		}
		switch m := itemRE.FindStringSubmatch(line); {
		case headingRE.MatchString(line), ruleRE.MatchString(line), open >= 0 && out[open].kind == paragraph && setextRE.MatchString(line):
			if open >= 0 && open == len(out)-1 && out[open].kind == paragraph && setextRE.MatchString(line) {
				// The paragraph above is this underline's heading.
				out = out[:open]
			}
			open, last, inTable = -1, -1, false
		case inTable:
			add(block{kind: row, line: n, shown: shown, text: line})
			open = -1
		case open >= 0 && strings.Contains(line, "|") && sepRE.MatchString(line) && header(&out[open]):
			// The line above was the table's header, not a claim.
			if open == len(out)-1 && out[open].kind == paragraph && out[open].text == "" {
				out = out[:open]
			}
			open, inTable = -1, true
		case m != nil && (!blank || last >= 0 || indent < 4):
			add(block{kind: item, line: n, indent: len(m[1]), content: len(line) - len(m[2]), shown: shown, text: m[2]})
			last = open
		case open >= 0:
			out[open].text += "\n" + line
		case last >= 0 && indent > out[last].indent:
			out[last].text += "\n" + line
			open = last
		case blank && indent >= 4:
			// An indented code block.
			add(block{kind: code, line: n})
			open = -1
		default:
			add(block{kind: paragraph, line: n, shown: shown, text: line})
			last = -1
		}
		blank = false
	}
	switch {
	case fence != "":
		unclosed = &Problem{Line: openedAt, Why: "a code block that never closes"}
	case inComment:
		unclosed = &Problem{Line: openedAt, Why: "a comment that never closes"}
	}
	return out, defs, unclosed
}

// indentOf is how many spaces and tabs line starts with.
func indentOf(line string) int { return len(line) - len(strings.TrimLeft(line, " \t")) }

// holder is the text column of the item that holds a block at indent, looking
// up from the item last; 0 when none does.
func holder(out []block, last, indent int) int {
	for ; last >= 0 && out[last].kind != paragraph; last-- {
		if b := out[last]; b.kind == item && b.content <= indent {
			return b.content
		}
	}
	return 0
}

// header takes a table's header line, the last one of b, off b's text, and
// says whether it was one.
func header(b *block) bool {
	above, line := "", b.text
	if i := strings.LastIndex(b.text, "\n"); i >= 0 {
		above, line = b.text[:i], b.text[i+1:]
	}
	if !strings.Contains(line, "|") {
		return false
	}
	b.text = above
	return true
}

// uncode replaces each code span of the line with mark.
func uncode(line string) string {
	var out strings.Builder
	for {
		i := strings.IndexByte(line, '`')
		if i < 0 {
			break
		}
		n := len(line[i:]) - len(strings.TrimLeft(line[i:], "`"))
		end := closing(line[i+n:], n)
		if end < 0 {
			// Not closed on this line: the backticks are text.
			out.WriteString(line[:i+n])
			line = line[i+n:]
			continue
		}
		out.WriteString(line[:i] + " " + mark + " ")
		line = line[i+n+end+n:]
	}
	return out.String() + line
}

// closing is where a run of exactly n backticks starts in s, or -1.
func closing(s string, n int) int {
	for i := 0; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		run := len(s[i:]) - len(strings.TrimLeft(s[i:], "`"))
		if run == n {
			return i
		}
		i += run
	}
	return -1
}

// uncomment takes the HTML comments off the line; in says whether one is open.
// One that starts inside a line is a comment only if its paragraph, which goes
// on in next, closes it; else GitHub shows it as text.
func uncomment(line string, in bool, next []string) (string, bool) {
	var out strings.Builder
	for {
		if in {
			i := strings.Index(line, "-->")
			if i < 0 {
				return out.String(), true
			}
			line, in = line[i+len("-->"):], false
		}
		i := strings.Index(line, "<!--")
		if i < 0 {
			return out.String() + line, false
		}
		out.WriteString(line[:i])
		line = line[i+len("<!--"):]
		if in = strings.TrimSpace(out.String()) == "" || closes(line, next); !in {
			out.WriteString("<!--")
		}
	}
}

// closes says whether a comment ends in rest or in what is left of its paragraph.
func closes(rest string, next []string) bool {
	if strings.Contains(rest, "-->") {
		return true
	}
	for _, l := range next {
		if strings.TrimSpace(l) == "" || itemRE.MatchString(l) || headingRE.MatchString(l) || fenceRE.MatchString(l) || quoteRE.MatchString(l) {
			return false
		}
		if strings.Contains(l, "-->") {
			return true
		}
	}
	return false
}

// label is a link label as GitHub compares it.
func label(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

// referenced says whether text has a reference link to one of defs.
func referenced(text string, defs map[string]bool) bool {
	for _, m := range refRE.FindAllStringSubmatchIndex(text, -1) {
		if defs[label(text[m[2]:m[3]])] && !strings.HasPrefix(text[m[1]:], "(") {
			return true
		}
	}
	return false
}

// evidenceURL says whether s is a URL with a host and no placeholder in it;
// rest is what follows it.
func evidenceURL(s, rest string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && strings.Contains(u.Host, ".") &&
		!strings.ContainsAny(s, "{}$…") && !strings.Contains(s, "/.../") &&
		(!strings.HasPrefix(rest, "<") || startsTag.MatchString(rest))
}

// linked says whether text holds a link to evidence.
func linked(text string) bool {
	for _, m := range urlRE.FindAllStringIndex(text, -1) {
		if evidenceURL(text[m[0]:m[1]], text[m[1]:]) {
			return true
		}
	}
	// A URL that didn't count must not count for what is inside it.
	text = urlRE.ReplaceAllString(text, " ")
	for _, m := range issueRE.FindAllStringIndex(text, -1) {
		if apart(text, m, "/#&(") {
			return true
		}
	}
	for _, m := range shaRE.FindAllStringIndex(text, -1) {
		sha := text[m[0]:m[1]]
		sha = sha[strings.LastIndex(sha, "@")+1:]
		if strings.ContainsAny(sha, "0123456789") && strings.ContainsAny(sha, "abcdef") && apart(text, m, "/#.-@") {
			return true
		}
	}
	return false
}

// apart says whether the match m of text is a word of its own: no letter,
// digit, dash or underscore touches it, nor one of before in front.
func apart(text string, m []int, before string) bool {
	word := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }
	if r, _ := utf8.DecodeLastRuneInString(text[:m[0]]); m[0] > 0 && (word(r) || strings.ContainsRune(before, r)) {
		// "(#12)" is a reference; "](#12-x)" is an anchor.
		if r != '(' || strings.HasSuffix(text[:m[0]], "](") {
			return false
		}
	}
	r, _ := utf8.DecodeRuneInString(text[m[1]:])
	return m[1] == len(text) || !word(r) && r != '-'
}

// reasoned says whether text gives a reason in place of a link. An empty one,
// the template's own word for it, or one still to write, is none.
func reasoned(text string) bool {
	for _, m := range reasonRE.FindAllStringSubmatch(text, -1) {
		why := strings.TrimSpace(m[1])
		if strings.ContainsFunc(why, unicode.IsLetter) && !todoRE.MatchString(why) && !strings.HasPrefix(why, "<") {
			return true
		}
	}
	return false
}

func clip(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 80 {
		return string(r[:80]) + "…"
	}
	return s
}

// Run is `factory pr-body`.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if config.IsHelp(args) {
		fmt.Fprint(stdout, Help)
		return config.OK
	}
	if len(args) != 1 || args[0] == "" || (args[0] != "-" && strings.HasPrefix(args[0], "-")) {
		fmt.Fprintln(stderr, "pr-body: usage: factory pr-body FILE (- reads stdin)")
		return config.Usage
	}
	var b []byte
	var err error
	if args[0] == "-" {
		b, err = io.ReadAll(stdin)
	} else {
		b, err = os.ReadFile(args[0])
	}
	if err != nil {
		fmt.Fprintf(stderr, "pr-body: can't read the body: %v\n", err)
		return config.Usage
	}
	if !utf8.Valid(b) {
		fmt.Fprintln(stderr, "pr-body: the body isn't UTF-8")
		return config.Usage
	}
	r := Check(string(b))
	for _, p := range r.Problems {
		fmt.Fprintf(stdout, "pr-body: %s\n", p)
	}
	if len(r.Problems) > 0 {
		fmt.Fprintf(stderr, "pr-body: FAILED, %d problem(s) in %d claims; give each line named its link, or (no link: the reason) (#294)\n", len(r.Problems), r.Claims)
		return 1
	}
	fmt.Fprintf(stdout, "pr-body: clean, %d claims, %d with a reason in place of a link\n", r.Claims, r.Reasons)
	return config.OK
}
