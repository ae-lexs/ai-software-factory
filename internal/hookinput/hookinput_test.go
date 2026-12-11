package hookinput

import (
	"strings"
	"testing"
)

// nest is {"a": [[…]]} with depth levels of nesting in all: the object and
// depth-1 arrays.
func nest(depth int) string {
	return `{"a":` + strings.Repeat("[", depth-1) + strings.Repeat("]", depth-1) + `}`
}

// Review attempt 1 F1 (#163): jq 1.7.1, which the shell hooks read the payload
// with, refuses nesting of 256 levels or more and an unpaired high surrogate
// escape; Go decoded both (a lone surrogate as U+FFFD). Both are refused
// outright here, a lone low surrogate too, each with its own reason.
func TestRefusedShapes(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"nesting of 256 levels (jq's limit)", nest(256), "nesting"},
		{"nesting of 257 levels", nest(257), "nesting"},
		{"nesting of 10,000 levels", nest(10000), "nesting"},
		{"objects nested 256 levels", strings.Repeat(`{"a":`, 256) + "1" + strings.Repeat("}", 256), "nesting"},
		{"a lone high surrogate", `{"tool_name":"Bash","tool_input":{"command":"ls \ud800 x"}}`, "surrogate"},
		{"a lone high surrogate at the end of a string", `{"tool_name":"Bash\ud800"}`, "surrogate"},
		{"a lone low surrogate", `{"tool_name":"Write","x":"\udc00"}`, "surrogate"},
		{"a high surrogate before a character", `{"x":"\ud800x"}`, "surrogate"},
		{"two high surrogates", `{"x":"\udbff\ud800"}`, "surrogate"},
		{"a high surrogate before a non-surrogate escape", `{"x":"\ud800A"}`, "surrogate"},
		{"a lone surrogate in a key", `{"\ud800":1,"tool_name":"Write"}`, "surrogate"},
		{"a lone surrogate, upper-case hex", `{"x":"\uD800"}`, "surrogate"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Read(strings.NewReader(c.in))
			if err == nil {
				t.Fatalf("accepted; want a refusal naming %q", c.want)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %q does not name %q", err, c.want)
			}
		})
	}
}

// What jq accepts stays accepted: 255 levels, a surrogate pair, an escaped
// backslash before u, brackets and \u text inside strings.
func TestAcceptedShapes(t *testing.T) {
	for _, in := range []string{
		nest(255),
		`{"x":"𐀀"}`,
		`{"x":"􏿿"}`,
		`{"x":"\\ud800"}`,
		`{"x":"\\😀"}`,
		`{"x":"` + strings.Repeat("[", 400) + `"}`,
		`{"x":"Aé"}`,
	} {
		if _, err := Read(strings.NewReader(in)); err != nil {
			t.Errorf("%.60s: refused (%v); jq accepts it", in, err)
		}
	}
}
