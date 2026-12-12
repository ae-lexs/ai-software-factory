package manifest

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

const schema = `properties:
  id:
    type: integer
  title:
    type: string
  stage:
    enum: [context, execute]
  pr:
    type: [string, "null"]
  branch:
    type: [string, "null"]
  owner:
    type: [string, "null"]
  blocked_by:
    type: array
  artifacts:
    type: array
  stages:
    type: array
`

type envMap map[string]string

func (m envMap) Getenv(k string) string { return m[k] }

// world is a clone with the fixture schema, and a folder for manifests.
func world(t *testing.T) (clone, dir string) {
	t.Helper()
	clone = t.TempDir()
	if err := os.MkdirAll(filepath.Join(clone, "schemas"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(clone, "schemas", "manifest.schema.yaml"), []byte(schema), 0o600); err != nil {
		t.Fatal(err)
	}
	return clone, t.TempDir()
}

func write(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

const good = `---
id: 168
title: "manifest.sh to Go, M-2: factory manifest get (fixes #110; #145)"
stage: execute   # a trailing comment
pr: null
branch: ~
owner:
blocked_by: [ae-lexs/ai-software-factory#167, "a b: c"]
artifacts:
  - https://github.com/ae-lexs/ai-software-factory/issues/168
  - "x, y"
stages:
  - name: context
    entered: 2026-12-11T03:53:52Z
---

# Body

title: not this one
`

// TestGetReads: every value form get prints (#145 spec Proposed 1, D4).
func TestGetReads(t *testing.T) {
	clone, dir := world(t)
	m := write(t, dir, "manifest.md", good)
	for _, c := range []struct{ key, want string }{
		{"id", "168\n"},
		{"title", "manifest.sh to Go, M-2: factory manifest get (fixes #110; #145)\n"}, // E8: read whole
		{"stage", "execute\n"},
		{"pr", "\n"},
		{"branch", "\n"},
		{"owner", "\n"},
		{"blocked_by", `[ae-lexs/ai-software-factory#167, "a b: c"]` + "\n"},
		{"artifacts", `[https://github.com/ae-lexs/ai-software-factory/issues/168, "x, y"]` + "\n"}, // a block list, in flow form
	} {
		got, err := Get(context.Background(), clone, m, c.key)
		if err != nil || got != c.want {
			t.Errorf("get %s = %q, %v; want %q", c.key, got, err, c.want)
		}
	}
	// A schema key the manifest doesn't have prints nothing (as the shell did).
	m2 := write(t, dir, "short.md", "---\nid: 1\n---\n")
	if got, err := Get(context.Background(), clone, m2, "title"); err != nil || got != "" {
		t.Errorf("absent key = %q, %v; want \"\", nil", got, err)
	}
}

// TestGetDecodes: quoted values are decoded, not merely stripped of quotes.
func TestGetDecodes(t *testing.T) {
	clone, dir := world(t)
	for _, c := range []struct{ line, want string }{
		{`title: "a \"b\" \\ c"`, `a "b" \ c`},
		{`title: 'it''s'`, `it's`},
		{`title: ""`, ``},
		{`title: plain # comment`, `plain`},
		{`blocked_by: []`, `[]`},
		{`blocked_by: [null, ~, x]`, `[null, null, x]`},
		{"blocked_by:\n  - a/b#1\n  - c/d#2", `[a/b#1, c/d#2]`},
	} {
		m := write(t, dir, "m.md", "---\n"+c.line+"\n---\n")
		key := strings.SplitN(c.line, ":", 2)[0]
		got, err := Get(context.Background(), clone, m, key)
		if err != nil || got != c.want+"\n" {
			t.Errorf("%s: got %q, %v; want %q", c.line, got, err, c.want+"\n")
		}
	}
}

// TestGetRefuses: every refusal is exit 2 with its own message (#110; #145
// spec Proposed 1 and 4; #101 rows 18 and 19).
func TestGetRefuses(t *testing.T) {
	clone, dir := world(t)
	if err := os.Mkdir(filepath.Join(dir, "adir"), 0o750); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, body, key, msg string
	}{
		{"missing file", "", "stage", "cannot read"},
		{"a directory", "", "stage", "cannot read"},
		{"row 18: empty file", "", "stage", "is empty"},
		{"whitespace only", " \n\t\n", "stage", "is empty"},
		{"row 19: no frontmatter", "hello world\n", "stage", "first line is not ---"},
		{"first line with a trailing space", "--- \nstage: x\n---\n", "stage", "first line is not ---"},
		{"CRLF first line", "---\r\nstage: x\r\n---\r\n", "stage", "first line is not ---"},
		{"a BOM", "\ufeff---\nstage: x\n---\n", "stage", "first line is not ---"},
		{"no closing line", "---\nstage: x\n", "stage", "no closing ---"},
		{"empty frontmatter", "---\n---\n", "stage", "the document is empty"},
		{"comment-only frontmatter", "---\n# c\n---\n", "stage", "the document is empty"},
		{"does not decode", "---\nstage: [a\n---\n", "stage", "can't be read"},
		{"repeated key", "---\nstage: a\nstage: b\n---\n", "stage", "stage is repeated"},
		{"repeated key, another one asked", "---\nid: 1\nid: 2\nstage: a\n---\n", "stage", "id is repeated"},
		{"merge key", "---\nx: &x {stage: done}\n<<: *x\n---\n", "stage", "merge key"},
		{"a second document", "---\nstage: a\n...\nstage: b\n---\n", "stage", "a second document"},
		{"top level is a list", "---\n- stage\n---\n", "stage", "not a mapping"},
		{"top level is a scalar", "---\nstage\n---\n", "stage", "not a mapping"},
		{"key not in the schema", good, "stag", "stag is not a manifest key"},
		{"empty key", good, "", " is not a manifest key"},
		{"mapping value", "---\npr: {a: b}\n---\n", "pr", "pr is a mapping"},
		{"list of mappings (stages)", good, "stages", "stages is a mapping"},
		{"list holding a list", "---\nblocked_by: [[a]]\n---\n", "blocked_by", "blocked_by is a mapping"},
		{"alias value", "---\ntitle: &t x\nbranch: *t\n---\n", "branch", "branch is a mapping"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := filepath.Join(dir, "nope.md")
			switch c.name {
			case "a directory":
				p = filepath.Join(dir, "adir")
			case "missing file":
			default:
				p = write(t, dir, "m.md", c.body)
			}
			var out, errb bytes.Buffer
			rc := Run(context.Background(), []string{"get", p, c.key}, envMap{"FACTORY_CLONE": clone}, &out, &errb)
			if rc != Usage || out.Len() != 0 || !strings.Contains(errb.String(), c.msg) || !strings.HasPrefix(errb.String(), "manifest: ") {
				t.Errorf("rc %d, stdout %q, stderr %q; want 2, nothing, a manifest: line with %q", rc, out.String(), errb.String(), c.msg)
			}
			if c.name != "key not in the schema" && c.name != "empty key" && !strings.Contains(errb.String(), p) {
				t.Errorf("stderr %q does not name the file %s", errb.String(), p)
			}
		})
	}
}

// TestSchemaRefuses: the schema is read, never assumed.
func TestSchemaRefuses(t *testing.T) {
	_, dir := world(t)
	m := write(t, dir, "m.md", good)
	none := t.TempDir()
	if _, err := Get(context.Background(), none, m, "stage"); !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), "no schema at") {
		t.Errorf("missing schema: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(none, "schemas"), 0o750); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"", "title: x\n", "properties: [\n", "properties: {}\n"} {
		write(t, filepath.Join(none, "schemas"), "manifest.schema.yaml", body)
		if _, err := Get(context.Background(), none, m, "stage"); !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), "no properties") {
			t.Errorf("schema %q: %v", body, err)
		}
	}
}

// TestRunUsage: arguments, help and FACTORY_CLONE.
func TestRunUsage(t *testing.T) {
	clone, dir := world(t)
	m := write(t, dir, "m.md", good)
	for _, c := range []struct {
		args []string
		env  envMap
		rc   int
		msg  string
	}{
		{nil, envMap{"FACTORY_CLONE": clone}, Usage, "usage:"},
		{[]string{"get", m}, envMap{"FACTORY_CLONE": clone}, Usage, "usage:"},
		{[]string{"get", m, "stage", "x"}, envMap{"FACTORY_CLONE": clone}, Usage, "usage:"},
		{[]string{"set", m, "stage", "x"}, envMap{"FACTORY_CLONE": clone}, Usage, "usage:"},
		{[]string{"get", m, "stage"}, envMap{}, Usage, "run it through scripts/manifest.sh"},
		{[]string{"--help"}, envMap{}, OK, ""},
		{[]string{"get", m, "stage"}, envMap{"FACTORY_CLONE": clone}, OK, ""},
	} {
		var out, errb bytes.Buffer
		rc := Run(context.Background(), c.args, c.env, &out, &errb)
		if rc != c.rc || !strings.Contains(errb.String(), c.msg) {
			t.Errorf("%v: rc %d stderr %q; want %d with %q", c.args, rc, errb.String(), c.rc, c.msg)
		}
	}
}

// roundTrip decodes `k: <Flow(items)>` and reports whether it gives items back.
func roundTrip(items []yamlio.Item) (string, bool) {
	line := Flow(items)
	es, err := yamlio.Mapping([]byte("k: " + line + "\n"))
	if err != nil || len(es) != 1 || es[0].Kind != yamlio.List || len(es[0].Items) != len(items) {
		return line, false
	}
	for i := range items {
		if es[0].Items[i] != items[i] {
			return line, false
		}
	}
	return line, true
}

var flowSeeds = []string{
	"", " ", "a", "a b", "a,b", "[a]", "{a}", "a: b", "a #b", "a#b", "#a", "-a", "- a", "a:", ":a", "?a", "'a", "\"a",
	"a\"b", `a\b`, "a\nb", "a\tb", "\x01", "null", "~", "Null", "true", "1", "0x1", "&a", "*a", "!a", "|a", ">a", "%a",
	"@a", "`a", "a ", " a", "...", "---", "--- a", "é", "\u2028", "\u00a0", "a/b#1", "https://x/y?z=1&w=2", "a: ", "a\r",
}

// TestFlowRoundTrip: the flow form reads back as the same items.
func TestFlowRoundTrip(t *testing.T) {
	for _, s := range flowSeeds {
		if line, ok := roundTrip([]yamlio.Item{{Value: s}, {Null: true}}); !ok {
			t.Errorf("%q: %s does not read back", s, line)
		}
	}
	if line, ok := roundTrip(nil); !ok || line != "[]" {
		t.Errorf("empty list: %s", line)
	}
}

// FuzzFlowRoundTrip: generated items (go test -fuzz FuzzFlowRoundTrip ./internal/manifest).
func FuzzFlowRoundTrip(f *testing.F) {
	for _, s := range flowSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		// Only strings YAML can hold: decode a double-quoted form of s first.
		es, err := yamlio.Mapping([]byte("k: [" + quote(s) + "]\n"))
		if err != nil || len(es) != 1 || len(es[0].Items) != 1 || es[0].Items[0].Value != s {
			t.Skip()
		}
		if line, ok := roundTrip([]yamlio.Item{{Value: s}}); !ok {
			t.Errorf("%q: %s does not read back", s, line)
		}
	})
}
