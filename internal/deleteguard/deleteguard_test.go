package deleteguard

import (
	"bytes"
	"context"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"
)

type mapEnv map[string]string

func (m mapEnv) Getenv(k string) string { return m[k] }

// The fail-closed rows (factory#101 rows 117-119) and #158 D2: each bad
// payload is a deny (2) with its own message. None of them reaches the
// analysis, so no clone is needed.
func TestBadPayload(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name string
		in   func() io.Reader
		want *regexp.Regexp
	}{
		{"row 117 stdin can't be read", func() io.Reader { f, _ := os.Open(dir); return f }, regexp.MustCompile(`denied: cannot read hook input`)},
		{"row 118 empty", func() io.Reader { return strings.NewReader("") }, regexp.MustCompile(`denied: empty hook input`)},
		{"blank only", func() io.Reader { return strings.NewReader("\n") }, regexp.MustCompile(`denied: empty hook input`)},
		{"row 119 not JSON", func() io.Reader { return strings.NewReader("garbage\n") }, regexp.MustCompile(`denied: hook input is not JSON`)},
		{"two values", func() io.Reader { return strings.NewReader(`{"tool_name":"Bash"} {}`) }, regexp.MustCompile(`denied: hook input is not JSON`)},
		{"not an object", func() io.Reader { return strings.NewReader(`["Bash"]`) }, regexp.MustCompile(`denied: hook input is not JSON`)},
		{"tool_name wrong type", func() io.Reader { return strings.NewReader(`{"tool_name":5}`) }, regexp.MustCompile(`denied: hook input is not JSON`)},
		{"command wrong type", func() io.Reader { return strings.NewReader(`{"tool_name":"Bash","tool_input":{"command":["rm"]}}`) }, regexp.MustCompile(`denied: hook input is not JSON`)},
		{"no tool_name", func() io.Reader { return strings.NewReader(`{"cwd":"/tmp"}`) }, regexp.MustCompile(`denied: no tool_name in hook input`)},
		{"null tool_name", func() io.Reader { return strings.NewReader(`{"tool_name":null}`) }, regexp.MustCompile(`denied: no tool_name in hook input`)},
		{"pre-parse: control character", func() io.Reader { return strings.NewReader("{\"tool_name\":\"Bash\"}\x01") }, regexp.MustCompile(`denied: hook input .*control character`)},
		{"pre-parse: invalid UTF-8", func() io.Reader { return strings.NewReader("{\"tool_name\":\"Write\",\"x\":\"\xff\"}") }, regexp.MustCompile(`denied: hook input .*UTF-8`)},
		{"NUL as the tool_name (#163 fuzz)", func() io.Reader { return strings.NewReader(`{"tool_name":"\u0000"}`) }, regexp.MustCompile(`denied: .*tool_name holds a NUL`)},
		{"NUL inside Bash (#163 fuzz)", func() io.Reader {
			return strings.NewReader(`{"tool_name":"Ba\u0000sh","tool_input":{"command":"rm -rf /etc"}}`)
		}, regexp.MustCompile(`denied: .*tool_name holds a NUL`)},
		{"a newline as the tool_name (#163 fuzz)", func() io.Reader { return strings.NewReader(`{"tool_name":"\n"}`) }, regexp.MustCompile(`denied: no tool_name`)},
		{"Bash with a trailing newline is Bash (#163 fuzz)", func() io.Reader {
			return strings.NewReader(`{"tool_name":"Bash\n\n","tool_input":{"command":"rm -rf /etc"}}`)
		}, regexp.MustCompile(`denied: FACTORY_CLONE`)},
		{"NUL in the command", func() io.Reader {
			return strings.NewReader(`{"tool_name":"Bash","tool_input":{"command":"ls\u0000rm -rf /etc"}}`)
		}, regexp.MustCompile(`denied: .*NUL`)},
		// Review attempt 1 F1: jq refused these, Go read them (#163).
		{"Write with a field nested 300 levels", func() io.Reader {
			return strings.NewReader(`{"tool_name":"Write","x":` + strings.Repeat("[", 299) + strings.Repeat("]", 299) + `}`)
		}, regexp.MustCompile(`denied: hook input .*nesting`)},
		{"Bash ls with a field nested 256 levels", func() io.Reader {
			return strings.NewReader(`{"tool_name":"Bash","tool_input":{"command":"ls"},"x":` + strings.Repeat("[", 255) + strings.Repeat("]", 255) + `}`)
		}, regexp.MustCompile(`denied: hook input .*nesting`)},
		{"a lone surrogate in the command", func() io.Reader {
			return strings.NewReader(`{"tool_name":"Bash","tool_input":{"command":"ls \ud800 x"}}`)
		}, regexp.MustCompile(`denied: hook input .*surrogate`)},
		{"a lone surrogate in tool_name", func() io.Reader { return strings.NewReader(`{"tool_name":"Bash\ud800"}`) }, regexp.MustCompile(`denied: hook input .*surrogate`)},
		{"a lone low surrogate in another field", func() io.Reader {
			return strings.NewReader(`{"tool_name":"Write","x":"\udc00"}`)
		}, regexp.MustCompile(`denied: hook input .*surrogate`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var stderr bytes.Buffer
			if got := Run(context.Background(), c.in(), mapEnv{}, &stderr); got != 2 {
				t.Fatalf("exit %d, want 2; stderr %q", got, stderr.String())
			}
			if !c.want.MatchString(stderr.String()) {
				t.Fatalf("stderr %q does not match %s", stderr.String(), c.want)
			}
		})
	}
}

// Keys match exactly, as jq matches them (the #163 fuzz finding: Go's struct
// decoding matched "tool_nAme" to tool_name, and a later "TOOL_NAME":"Write"
// would have overridden "tool_name":"Bash").
func TestExactKeys(t *testing.T) {
	var stderr bytes.Buffer
	if got := Run(context.Background(), strings.NewReader(`{"tool_nAme":"0","0000":{}}`), mapEnv{}, &stderr); got != 2 || !strings.Contains(stderr.String(), "no tool_name") {
		t.Fatalf("tool_nAme: exit %d, stderr %q; want 2, no tool_name", got, stderr.String())
	}
	stderr.Reset()
	// tool_name Bash with a TOOL_NAME Write after it: Bash, so it reaches the
	// analysis; with no FACTORY_CLONE that is a deny, never the Write allow.
	if got := Run(context.Background(), strings.NewReader(`{"tool_name":"Bash","TOOL_NAME":"Write","tool_input":{"command":"rm -rf /etc"}}`), mapEnv{}, &stderr); got != 2 {
		t.Fatalf("TOOL_NAME override: exit %d, want 2; stderr %q", got, stderr.String())
	}
	stderr.Reset()
	if got := Run(context.Background(), strings.NewReader(`{"tool_name":"Bash","tool_input":{"Command":"x","command":5}}`), mapEnv{}, &stderr); got != 2 {
		t.Fatalf("command of the wrong type beside Command: exit %d, want 2", got)
	}
}

// A tool other than Bash is allowed untouched, with no config and no clone.
func TestOtherTool(t *testing.T) {
	if got := Run(context.Background(), strings.NewReader(`{"tool_name":"Write","tool_input":{"file_path":"/etc/x"}}`), mapEnv{}, io.Discard); got != 0 {
		t.Fatalf("exit %d, want 0", got)
	}
}

// Bash with no FACTORY_CLONE: the analysis can't be found, so it denies.
func TestNoClone(t *testing.T) {
	var stderr bytes.Buffer
	if got := Run(context.Background(), strings.NewReader(`{"tool_name":"Bash","tool_input":{"command":"ls"}}`), mapEnv{}, &stderr); got != 2 {
		t.Fatalf("exit %d, want 2; stderr %q", got, stderr.String())
	}
}
