package shconfig

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

var rules = Rules{
	Known:  map[string]bool{"FACTORY_REPOS": true, "FACTORY_HOME": true, "FACTORY_PROMPTS": true, "PUBLIC_ARTIFACT_DENY_FILE": true},
	Arrays: map[string]bool{"FACTORY_REPOS": true},
}

func TestParseAccepts(t *testing.T) {
	src := "# a comment\n" +
		"FACTORY_HOME=\"/src/factory\"   # trailing\n" +
		"FACTORY_REPOS=(\n  \"acme/app|/notes/My Vault/w|/src/app\"   # entry\n  # inside\n  \"a/b|/w2|/c2\" \"a/c|/w3|/c3\"\n)\n" +
		"PUBLIC_ARTIFACT_DENY_FILE=/notes/My\\ Vault/deny\\ list.txt\n" +
		"FACTORY_PROMPTS=\n"
	got, err := Parse("cfg", []byte(src), rules)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := []Assign{
		{Key: "FACTORY_HOME", Line: 2, Value: "/src/factory"},
		{Key: "FACTORY_REPOS", Line: 3, IsArray: true, Array: []string{"acme/app|/notes/My Vault/w|/src/app", "a/b|/w2|/c2", "a/c|/w3|/c3"}, Lines: []int{4, 6, 6}},
		{Key: "PUBLIC_ARTIFACT_DENY_FILE", Line: 8, Value: "/notes/My Vault/deny list.txt"},
		{Key: "FACTORY_PROMPTS", Line: 9},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

// TestParseTildeInQuotes: a ~ inside double quotes is a literal character, as
// bash reads it (no tilde expansion inside double quotes), so main's shell
// reader accepted it unchanged (factory#134 review attempt 1 F2). A bare ~ is
// refused (TestParseRefuses "tilde").
func TestParseTildeInQuotes(t *testing.T) {
	got, err := Parse("cfg", []byte("FACTORY_HOME=\"~/x\"\nFACTORY_REPOS=( \"a/b|/w~|/c\" )\n"), rules)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got[0].Value != "~/x" || got[1].Array[0] != "a/b|/w~|/c" {
		t.Fatalf("got %+v", got)
	}
}

// TestParseNonASCIIComment: the printable-ASCII rule is for values and
// entries; a comment may hold any character except a newline (C1 and a tab
// included), while invalid UTF-8 and other C0 controls or DEL are refused on
// any line (factory#134 review attempt 3 F2).
func TestParseNonASCIIComment(t *testing.T) {
	got, err := Parse("cfg", []byte("# café \u2028\nFACTORY_HOME=/a # naïve\n"), rules)
	if err != nil || len(got) != 1 || got[0].Value != "/a" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

// TestParseCommentRule pins the comment rule as documented (factory#134 review
// attempt 3 F2): a tab and a C1 control in a comment are accepted; invalid
// UTF-8 or an escape character in a comment is refused with its column.
func TestParseCommentRule(t *testing.T) {
	for _, src := range []string{"# tab\there\nFACTORY_HOME=/a\n", "# C1 \u0085 here\nFACTORY_HOME=/a\n"} {
		if got, err := Parse("cfg", []byte(src), rules); err != nil || len(got) != 1 || got[0].Value != "/a" {
			t.Errorf("Parse(%q) = %+v, %v; want FACTORY_HOME=/a", src, got, err)
		}
	}
	for _, c := range []struct{ src, msg string }{
		{"# bad \xff\nFACTORY_HOME=/a\n", "cfg:1: column 7: the byte 0xFF (not valid UTF-8)"},
		{"FACTORY_HOME=/a # esc \x1b\n", "cfg:1: a control character on this line: column 23: U+001B (a control character)"},
	} {
		if _, err := Parse("cfg", []byte(c.src), rules); err == nil || !strings.Contains(err.Error(), c.msg) {
			t.Errorf("Parse(%q) = %v; want %q", c.src, err, c.msg)
		}
	}
}

func TestParseRefuses(t *testing.T) {
	cases := []struct {
		name, src string
		line      int
		msg       string
	}{
		{"command line", "FACTORY_HOME=/a\ntouch /tmp/x\n", 2, "not a comment or a KEY=VALUE line"},
		{"command substitution in quotes", "FACTORY_HOME=\"$(echo /x)\"\n", 1, "the value of FACTORY_HOME is neither"},
		{"command substitution bare", "FACTORY_HOME=$(echo /x)\n", 1, "the value of FACTORY_HOME is neither"},
		{"backtick", "FACTORY_HOME=\"`echo /x`\"\n", 1, "the value of FACTORY_HOME is neither"},
		{"variable", "FACTORY_HOME=$HOME/p\n", 1, "the value of FACTORY_HOME is neither"},
		{"tilde", "FACTORY_HOME=~/p\n", 1, "the value of FACTORY_HOME is neither"},
		{"single quotes", "FACTORY_HOME='/p'\n", 1, "the value of FACTORY_HOME is neither"},
		{"unterminated quote", "FACTORY_HOME=\"/p\n", 1, "the value of FACTORY_HOME is neither"},
		{"empty", "", 1, "no key is set"},
		{"comments only", "# a comment\n\n", 2, "no key is set"},
		{"unknown key", "FACTORY_HOME=/a\nFACTORY_PROMPT_DIR=/p\n", 2, "unknown key FACTORY_PROMPT_DIR"},
		{"set twice", "FACTORY_PROMPTS=/p\nFACTORY_HOME=/a\nFACTORY_PROMPTS=/q\n", 3, "FACTORY_PROMPTS is set twice (first at line 1)"},
		{"unclosed array", "FACTORY_REPOS=(\n  \"a/b|/w|/c\"\n", 2, "FACTORY_REPOS=( is never closed"},
		{"text after the array", "FACTORY_REPOS=( \"a/b|/w|/c\" ) ; touch /tmp/x\n", 1, "text after the closing"},
		{"export", "export FACTORY_HOME=/p\n", 1, "not a comment or a KEY=VALUE line"},
		{"carriage return", "FACTORY_HOME=/p\r\n", 1, "a control character"},
		{"tab in quoted value", "FACTORY_HOME=\"/a\tb\"\n", 1, "the value of FACTORY_HOME"},
		{"tab in a word", "FACTORY_HOME=/a\tb\n", 1, "FACTORY_HOME"},
		{"backslash then tab in a word", "FACTORY_HOME=/a\\\tb\n", 1, "FACTORY_HOME"},
		{"tab in an entry", "FACTORY_REPOS=( \"a/b|/w\tx|/c\" )\n", 1, "a FACTORY_REPOS entry must be"},
		{"scalar as array", "FACTORY_HOME=( \"x\" )\n", 1, "FACTORY_HOME is not an array"},
		{"array as scalar", "FACTORY_REPOS=x\n", 1, "FACTORY_REPOS must be written as"},
		{"two on a line", "FACTORY_HOME=/a FACTORY_PROMPTS=/b\n", 1, "not a comment or a KEY=VALUE line"},
		// factory#134 review attempt 1 F1: a newline inside double quotes is a
		// control character in the value, never a second line of it.
		{"newline in quoted value", "FACTORY_HOME=\"/a\n/b\"\n", 1, "a control character in the value of FACTORY_HOME"},
		{"newline in an entry", "FACTORY_REPOS=( \"a/b|/w|/c\n/injected\" )\n", 1, "a FACTORY_REPOS entry must be"},
		{"newline in an entry on a continuation line", "FACTORY_REPOS=(\n  \"a/b|/w\n/x|/c\" )\n", 2, "a FACTORY_REPOS entry must be"},
		{"backslash-newline in a word", "FACTORY_HOME=/a\\\n/b\n", 1, "FACTORY_HOME"},
		// factory#134 review attempt 2 F1 (orchestrator decision, 2026-12-10):
		// a value or an entry holds only printable ASCII (0x20-0x7E); every
		// other character is refused, naming its line and column.
		{"U+2028 in a quoted value", "FACTORY_HOME=\"/a\u2028b\"\n", 1, "column 17: U+2028, a character outside printable ASCII, in the value of FACTORY_HOME"},
		{"a noncharacter in an entry", "FACTORY_REPOS=( \"a/b|/w\ufdd0|/c\" )\n", 1, "column 24: U+FDD0, a character outside printable ASCII, in a FACTORY_REPOS entry"},
		{"a tag character in a bare word", "FACTORY_HOME=/a\U000E0041b\n", 1, "column 16: U+E0041, a character outside printable ASCII, in the value of FACTORY_HOME"},
		{"e acute in a quoted value", "FACTORY_HOME=\"/caf\u00e9\"\n", 1, "column 19: U+00E9, a character outside printable ASCII, in the value of FACTORY_HOME"},
		{"e acute in an entry on a continuation line", "FACTORY_REPOS=(\n  \"a/b|/w|/c\" \"a/c|/\u00e9|/d\"\n)\n", 2, "column 21: U+00E9, a character outside printable ASCII, in a FACTORY_REPOS entry"},
		// factory#134 review attempt 3 F1: every refused character names its
		// line and column, C0, DEL, C1 and invalid UTF-8 included; encoding and
		// control-character checks run before the structure checks.
		{"C1 in a quoted value", "FACTORY_HOME=\"/a\u0085b\"\n", 1, "column 17: U+0085 (a control character)"},
		{"C1 in a bare word", "FACTORY_HOME=/a\u0085b\n", 1, "column 16: U+0085 (a control character)"},
		{"C1 after a backslash in a bare word", "FACTORY_HOME=/a\\\u0085b\n", 1, "column 17: U+0085 (a control character)"},
		{"C1 in a quoted-then-bare word", "FACTORY_HOME=/a\"x\"\u009bb\n", 1, "column 19: U+009B (a control character)"},
		{"C1 in a one-line entry", "FACTORY_REPOS=( \"a/b|/w\u0085|/c\" )\n", 1, "column 24: U+0085 (a control character)"},
		{"C1 in an entry of a multi-line array", "FACTORY_REPOS=(\n  \"a/b|/w|/c\"\n  \"a/c|/w2|/c\u0085\"\n)\n", 3, "column 14: U+0085 (a control character)"},
		{"invalid byte 0xFF in a quoted value", "FACTORY_REPOS=()\nFACTORY_HOME=\"/a\xffb\"\n", 2, "column 17: the byte 0xFF (not valid UTF-8)"},
		{"lone continuation byte in a bare word", "FACTORY_HOME=/a\x85b\n", 1, "column 16: the byte 0x85 (not valid UTF-8)"},
		{"overlong encoding in a value", "FACTORY_HOME=\"/a\xc0\xafb\"\n", 1, "column 17: the byte 0xC0 (not valid UTF-8)"},
		{"encoded surrogate in a value", "FACTORY_HOME=\"/a\xed\xa0\x80b\"\n", 1, "column 17: the byte 0xED (not valid UTF-8)"},
		{"invalid byte in a one-line entry", "FACTORY_REPOS=( \"a/b|/w\xff|/c\" )\n", 1, "column 24: the byte 0xFF (not valid UTF-8)"},
		{"invalid byte in an entry of a multi-line array", "FACTORY_REPOS=(\n  \"a/b|/w|/c\"\n  \"a/c|/w2|/c\xff\"\n)\n", 3, "column 14: the byte 0xFF (not valid UTF-8)"},
		{"tab in a quoted value, with its column", "FACTORY_HOME=\"/a\tb\"\n", 1, "column 17: U+0009 (a control character)"},
		{"escape in a quoted value, with its column", "FACTORY_HOME=\"/a\x1bb\"\n", 1, "column 17: U+001B (a control character)"},
		{"DEL in a bare word, with its column", "FACTORY_HOME=/a\x7fb\n", 1, "column 16: U+007F (a control character)"},
		{"carriage return, with its column", "FACTORY_HOME=/p\r\n", 1, "column 16: U+000D (a control character)"},
		{"newline in a quoted value, with its column", "FACTORY_HOME=\"/a\n/b\"\n", 1, "column 17: U+000A (a control character)"},
		{"tab in an entry, with its column", "FACTORY_REPOS=( \"a/b|/w\tx|/c\" )\n", 1, "column 24: U+0009 (a control character)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Parse("cfg", []byte(c.src), rules)
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("want a refusal, got %v", err)
			}
			if e.Line != c.line || !strings.Contains(e.Msg, c.msg) {
				t.Fatalf("got %q, want line %d and %q", err, c.line, c.msg)
			}
		})
	}
}
