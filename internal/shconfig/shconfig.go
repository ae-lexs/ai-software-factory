// Package shconfig reads the factory's local config, a shell-format file, as
// data: it parses the file with mvdan.cc/sh/v3/syntax and accepts only plain
// assignments of literal values (ADR-001 D4 (b); factory#114 D1-D3; factory#134
// D4a). Nothing in the file is run or expanded: this package never imports the
// interp or expand packages, and a value holding an expansion, a command
// substitution, a backtick, a bare tilde or a single-quoted string is refused,
// and so is a control character (a newline included) anywhere in a value or an
// entry. A value or an entry holds only printable ASCII (0x20-0x7E): every
// other character, all non-ASCII included, is refused naming its line and
// column (factory#134 review attempt 2 F1), so every accepted value is one
// that bash 5's printf %q writes in its backslash form. A comment may hold any
// character but a control character. A ~ inside double quotes is a literal
// character, as bash reads it.
//
// Accepted forms (factory#114 D1 (a)):
//   - `# comment` lines and trailing comments;
//   - KEY="text" with no $, backtick, backslash or control character inside
//     the quotes (a ~ there is literal);
//   - KEY=word, a bare word whose backslash escapes are decoded (the form
//     printf %q writes, e.g. /My\ Vault);
//   - KEY= (empty);
//   - ARRAY=( "entry" ... ), on one line or several, for the keys the caller
//     names as arrays.
//
// Every refusal is an *Error naming the file and line.
package shconfig

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"mvdan.cc/sh/v3/syntax"
)

// Assign is one accepted assignment.
type Assign struct {
	Key     string
	Line    int
	Value   string   // a scalar's decoded value
	Array   []string // an array's decoded entries
	Lines   []int    // the line of each array entry
	IsArray bool
}

// Error is a refusal, printed as "<name>:<line>: <msg>".
type Error struct {
	Name string
	Line int
	Msg  string
}

func (e *Error) Error() string { return fmt.Sprintf("%s:%d: %s", e.Name, e.Line, e.Msg) }

// Rules says which keys exist and which of them are arrays.
type Rules struct {
	Known  map[string]bool // every accepted key
	Arrays map[string]bool // the keys written as KEY=( ... )
}

const badValue = "the value of %s is neither a double-quoted string without $, backtick or backslash, nor a plain word; write the literal path"

// Parse reads src (named name in messages) under rules.
func Parse(name string, src []byte, rules Rules) ([]Assign, error) {
	refuse := func(line int, format string, a ...any) error {
		return &Error{Name: name, Line: line, Msg: fmt.Sprintf(format, a...)}
	}
	// A control character other than newline or tab is refused on any line
	// before parsing. A newline or a tab is allowed only between words, which
	// the value checks below enforce: a value or an entry holding one, or
	// spanning lines, is refused (factory#114 F1, I1; factory#134 review
	// attempt 1 F1: a newline inside double quotes added a root).
	for i, ln := range bytes.Split(src, []byte("\n")) {
		for _, c := range ln {
			if (c < 0x20 && c != '\t') || c == 0x7f {
				return nil, refuse(i+1, "a control character on this line")
			}
		}
	}
	f, err := syntax.NewParser(syntax.KeepComments(true), syntax.Variant(syntax.LangBash)).Parse(bytes.NewReader(src), name)
	if err != nil {
		return nil, parseError(name, src, err, rules)
	}
	var out []Assign
	first := map[string]int{}
	lastLine := 0
	for _, st := range f.Stmts {
		line := int(st.Pos().Line())
		if line == lastLine {
			return nil, refuse(line, "text after the closing ) or the value: one assignment per line")
		}
		lastLine = int(st.End().Line())
		call, ok := st.Cmd.(*syntax.CallExpr)
		if !ok || st.Negated || st.Background || st.Coprocess || len(st.Redirs) > 0 || len(call.Assigns) != 1 {
			return nil, refuse(line, "not a comment or a KEY=VALUE line")
		}
		as := call.Assigns[0]
		key := as.Name.Value
		if len(call.Args) > 0 {
			return nil, refuse(line, "text after the value of %s", key)
		}
		if as.Append || as.Naked || as.Index != nil {
			return nil, refuse(line, "not a comment or a KEY=VALUE line")
		}
		if !rules.Known[key] {
			return nil, refuse(line, "unknown key %s", key)
		}
		if l, dup := first[key]; dup {
			return nil, refuse(line, "%s is set twice (first at line %d)", key, l)
		}
		first[key] = line
		a := Assign{Key: key, Line: line}
		switch {
		case rules.Arrays[key]:
			if as.Array == nil {
				return nil, refuse(line, "%s must be written as %s=( \"entry\" ... )", key, key)
			}
			a.IsArray = true
			for _, el := range as.Array.Elems {
				if el.Index != nil || el.Value == nil {
					return nil, refuse(int(el.Pos().Line()), "a %s entry must be a double-quoted string", key)
				}
				v, ok := literal(el.Value)
				if !ok || HasControl(v) || el.Value.Pos().Line() != el.Value.End().Line() {
					return nil, refuse(int(el.Pos().Line()), "a %s entry must be a double-quoted string without $, backtick, backslash or control character", key)
				}
				if err := printable(name, src, el.Value, "a "+key+" entry"); err != nil {
					return nil, err
				}
				a.Array = append(a.Array, v)
				a.Lines = append(a.Lines, int(el.Pos().Line()))
			}
		case as.Array != nil:
			return nil, refuse(line, "%s is not an array", key)
		default:
			if as.Value != nil {
				v, ok := literal(as.Value)
				if !ok {
					raw := string(src[as.Value.Pos().Offset():as.Value.End().Offset()])
					return nil, refuse(line, badValue+" (got %s)", key, raw)
				}
				if HasControl(v) || as.Value.Pos().Line() != as.Value.End().Line() {
					return nil, refuse(line, "a control character in the value of %s (a newline or a line continuation included)", key)
				}
				if err := printable(name, src, as.Value, "the value of "+key); err != nil {
					return nil, err
				}
				a.Value = v
			}
		}
		out = append(out, a)
	}
	if len(out) == 0 {
		n := bytes.Count(src, []byte("\n"))
		if len(src) > 0 && src[len(src)-1] != '\n' {
			n++
		}
		if n < 1 {
			n = 1
		}
		return nil, refuse(n, "no key is set")
	}
	return out, nil
}

// HasControl reports whether s holds a control character (C0, DEL or C1; a tab
// and a newline included) or is not valid UTF-8. No such value is accepted:
// a newline would split a root in two for every caller that reads roots line
// by line (factory#134 review attempt 1 F1).
func HasControl(s string) bool {
	if !utf8.ValidString(s) {
		return true
	}
	return strings.ContainsFunc(s, unicode.IsControl)
}

// NonPrintable returns the byte offset of the first byte of s outside
// printable ASCII (0x20-0x7E) and the character there (utf8.RuneError for a
// byte that starts no valid UTF-8 sequence), or ok false when s holds only
// printable ASCII (factory#134 review attempt 2 F1).
func NonPrintable(s string) (off int, r rune, ok bool) {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c < 0x20 || c > 0x7e {
			r, _ := utf8.DecodeRuneInString(s[i:])
			return i, r, true
		}
	}
	return 0, 0, false
}

// Describe names a character NonPrintable found: U+XXXX, or the byte when it
// starts no valid UTF-8 sequence.
func Describe(s string, off int, r rune) string {
	if r == utf8.RuneError {
		return fmt.Sprintf("the byte 0x%02X (not valid UTF-8)", s[off])
	}
	return fmt.Sprintf("U+%04X", r)
}

// printable refuses a word whose source text holds a character outside
// printable ASCII, naming its line and column (counted in characters from the
// start of the line). The source text is checked, not the decoded value, so a
// backslash-escaped character in a bare word is caught too.
func printable(name string, src []byte, w *syntax.Word, what string) error {
	raw := string(src[w.Pos().Offset():w.End().Offset()])
	off, r, bad := NonPrintable(raw)
	if !bad {
		return nil
	}
	at := int(w.Pos().Offset()) + off
	start := bytes.LastIndexByte(src[:at], '\n') + 1
	col := utf8.RuneCount(src[start:at]) + 1
	line := bytes.Count(src[:at], []byte("\n")) + 1
	return &Error{Name: name, Line: line, Msg: fmt.Sprintf("column %d: %s, a character outside printable ASCII, in %s; a value holds only printable ASCII (0x20-0x7E)", col, Describe(raw, off, r), what)}
}

// literal decodes a word made only of literal text: a double-quoted string
// with no $, backtick or backslash, or a bare word whose backslash escapes are
// decoded. Anything else (single quotes, expansions, substitutions, a bare
// tilde, a control character in a bare word) is false. A control character
// inside double quotes is returned for the caller to refuse with its message.
func literal(w *syntax.Word) (string, bool) {
	var b strings.Builder
	for _, p := range w.Parts {
		switch p := p.(type) {
		case *syntax.Lit:
			s, ok := unescapeBare(p.Value)
			if !ok {
				return "", false
			}
			b.WriteString(s)
		case *syntax.DblQuoted:
			if p.Dollar {
				return "", false
			}
			for _, q := range p.Parts {
				l, ok := q.(*syntax.Lit)
				if !ok || strings.ContainsAny(l.Value, "\\$`") {
					return "", false
				}
				b.WriteString(l.Value)
			}
		default:
			return "", false
		}
	}
	return b.String(), true
}

// unescapeBare decodes a bare word's backslash escapes. A tilde, a tab or a
// control character (escaped or not) refuses.
func unescapeBare(s string) (string, bool) {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '~' || c == '\t' || c < 0x20 || c == 0x7f:
			return "", false
		case c == '\\':
			if i+1 >= len(s) {
				return "", false
			}
			i++
			if n := s[i]; n == '\t' || n < 0x20 || n == 0x7f || n == '\n' {
				return "", false
			}
			b.WriteByte(s[i])
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), true
}

// parseError turns a parse failure into a refusal on the line it names: an
// unclosed array, or an assignment whose value the parser can't read.
func parseError(name string, src []byte, err error, rules Rules) error {
	line := 1
	var pe syntax.ParseError
	if errors.As(err, &pe) {
		line = int(pe.Pos.Line())
	}
	lines := strings.Split(string(src), "\n")
	// An array opened and never closed: name the last non-empty line.
	for i, l := range lines {
		t := strings.TrimSpace(l)
		for key := range rules.Arrays {
			if strings.HasPrefix(t, key+"=(") && !strings.Contains(t, ")") {
				last := i + 1
				for j := len(lines) - 1; j > i; j-- {
					if strings.TrimSpace(lines[j]) != "" {
						last = j + 1
						break
					}
				}
				return &Error{Name: name, Line: last, Msg: key + "=( is never closed"}
			}
		}
	}
	if line >= 1 && line <= len(lines) {
		if k, _, ok := strings.Cut(strings.TrimSpace(lines[line-1]), "="); ok && rules.Known[k] {
			return &Error{Name: name, Line: line, Msg: fmt.Sprintf(badValue, k)}
		}
	}
	return &Error{Name: name, Line: line, Msg: "not a comment or a KEY=VALUE line (" + err.Error() + ")"}
}
