// Package manifest is `factory manifest get`, behind `scripts/manifest.sh get`
// (factory#168, M-2 of #145; ADR-001 D7 item 2). It reads one top-level key of
// a work item's manifest frontmatter, decoded as YAML through internal/yamlio
// (ADR-001 D4), and refuses, with exit 2 and its own message, every manifest
// it can't read instead of reading it as empty (#110). `attempt` is the
// execute-attempt guard that manifest.sh's advance and reopen call (#177;
// per planned PR, factory#141). `set` and the other subcommands stay in
// scripts/manifest.sh (#145 spec D1, D12).
package manifest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

// Exit codes (scripts/manifest.sh's contract; `factory` adds 3 for a refused
// pin, ADR-001 D5).
const (
	OK    = 0
	Usage = 2
)

// Env reads the environment (the caller passes os.Getenv's equivalent).
type Env interface {
	Getenv(key string) string
}

// Help is the contract of `get`, moved here from scripts/manifest.sh by
// ADR-001 D2 (v1.1).
const Help = `factory manifest get (scripts/manifest.sh get): one top-level key of a work
item's manifest frontmatter (templates/manifest.md), decoded as YAML.

Usage: manifest.sh get MANIFEST KEY

The frontmatter is the block between a first line that is exactly --- and the
next line that is exactly ---. KEY must be a key of
schemas/manifest.schema.yaml (under properties).

Output, on stdout:
  a scalar               its decoded value (quotes removed, escapes decoded,
                         a trailing # comment dropped), then a newline
  null, ~ or empty       an empty line
  an absent key          nothing
  a list of scalars      the flow form, one line: [a, b] or []; an item is
                         double-quoted when it isn't a safe plain scalar, and
                         a null item is written null

Refused, exit 2, nothing on stdout, one "manifest: " line on stderr naming
the file (factory#168; #110):
  - the file can't be read;
  - KEY is not a manifest key, or the schema can't be read;
  - the file is empty (zero bytes, or whitespace only);
  - it has no frontmatter (the first line isn't ---, or no closing ---);
  - the frontmatter doesn't decode as YAML, is empty, or isn't one mapping of
    distinct scalar keys (a repeated key, a merge key << or a second document
    is refused);
  - KEY's value is a mapping, a list holding a mapping or a list, or an alias
    (stages, for one: it is written by manifest.sh advance, reopen and
    close-unfinished).

Exit codes: 0 read; 2 usage or refused; 3 refused pin (factory.yaml's
tooling.factory.version differs from this binary's, ADR-001 D5); 127 from
scripts/manifest.sh when bin/factory is missing (run make install).

Run it through scripts/manifest.sh, which sets FACTORY_CLONE (the schema is
read from $FACTORY_CLONE/schemas/manifest.schema.yaml).

factory manifest attempt MANIFEST is the execute-attempt guard that
manifest.sh advance and reopen call (factory manifest attempt --help).
`

// IsHelp reports whether args ask for the help text.
func IsHelp(args []string) bool {
	return len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help")
}

// ErrRefused wraps every manifest `get` refuses to read.
var ErrRefused = errors.New("refused")

// Run is `factory manifest ARGS`: `get MANIFEST KEY`, and `attempt MANIFEST`,
// the execute-attempt guard (#177; per planned PR, factory#141).
func Run(ctx context.Context, args []string, env Env, stdout, stderr io.Writer) int {
	if IsHelp(args) {
		fmt.Fprint(stdout, Help)
		return OK
	}
	if len(args) == 2 && args[0] == "attempt" && IsHelp(args[1:]) {
		fmt.Fprint(stdout, AttemptHelp)
		return Usage
	}
	if (len(args) != 3 || args[0] != "get") && (len(args) != 2 || args[0] != "attempt") {
		fmt.Fprint(stderr, "usage: manifest.sh get MANIFEST KEY | factory manifest attempt MANIFEST (factory manifest --help)\n")
		return Usage
	}
	clone := env.Getenv("FACTORY_CLONE")
	if clone == "" {
		fmt.Fprintln(stderr, "manifest: run it through scripts/manifest.sh, which sets FACTORY_CLONE")
		return Usage
	}
	if args[0] == "attempt" {
		if err := ctx.Err(); err != nil {
			fmt.Fprintf(stderr, "manifest: %v\n", err)
			return Usage
		}
		n, _, err := Attempt(clone, args[1])
		if err != nil {
			fmt.Fprintf(stderr, "manifest: %s\n", strings.TrimPrefix(err.Error(), ErrRefused.Error()+": "))
			return Usage
		}
		fmt.Fprintf(stdout, "manifest: execute attempt %d\n", n)
		return OK
	}
	out, err := Get(ctx, clone, args[1], args[2])
	if err != nil {
		fmt.Fprintf(stderr, "manifest: %s\n", strings.TrimPrefix(err.Error(), ErrRefused.Error()+": "))
		return Usage
	}
	fmt.Fprint(stdout, out)
	return OK
}

// Get returns what `get` prints for key in the manifest at path: the value
// and a newline, or the empty string for an absent key. Every refusal wraps
// ErrRefused.
func Get(ctx context.Context, clone, path, key string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	b, err := os.ReadFile(path) //nolint:gosec // G304: the manifest the caller names, read on purpose
	if err != nil {
		return "", fmt.Errorf("%w: cannot read %s", ErrRefused, path)
	}
	keys, err := SchemaKeys(clone)
	if err != nil {
		return "", err
	}
	if !keys[key] {
		return "", fmt.Errorf("%w: %s: %s is not a manifest key (schemas/manifest.schema.yaml)", ErrRefused, path, key)
	}
	fm, err := Frontmatter(path, b)
	if err != nil {
		return "", err
	}
	entries, err := yamlio.Mapping(fm)
	if err != nil {
		return "", fmt.Errorf("%w: %s: the frontmatter can't be read: %w", ErrRefused, path, err)
	}
	for _, e := range entries {
		if e.Key != key {
			continue
		}
		switch e.Kind {
		case yamlio.Scalar:
			return e.Value + "\n", nil
		case yamlio.Null:
			return "\n", nil
		case yamlio.List:
			return Flow(e.Items) + "\n", nil
		default:
			return "", fmt.Errorf("%w: %s: %s is a mapping, a list holding a mapping or a list, or an alias; get reads a scalar or a list of scalars", ErrRefused, path, key)
		}
	}
	return "", nil
}

// Frontmatter returns the lines between a first line that is exactly --- and
// the next line that is exactly ---, refusing an empty file and one without
// frontmatter, each with its own message (#110).
func Frontmatter(path string, b []byte) ([]byte, error) {
	if strings.TrimSpace(string(b)) == "" {
		return nil, fmt.Errorf("%w: %s is empty", ErrRefused, path)
	}
	lines := strings.SplitAfter(string(b), "\n")
	if strings.TrimSuffix(lines[0], "\n") != "---" {
		return nil, fmt.Errorf("%w: %s has no frontmatter (its first line is not ---)", ErrRefused, path)
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimSuffix(lines[i], "\n") == "---" {
			return []byte(strings.Join(lines[1:i], "")), nil
		}
	}
	return nil, fmt.Errorf("%w: %s has no frontmatter (no closing --- line)", ErrRefused, path)
}

// SchemaKeys reads the keys under `properties` in
// <clone>/schemas/manifest.schema.yaml.
func SchemaKeys(clone string) (map[string]bool, error) {
	p := filepath.Join(clone, "schemas", "manifest.schema.yaml")
	b, err := os.ReadFile(p) //nolint:gosec // G304: the clone's schema, a fixed path under FACTORY_CLONE
	if err != nil {
		return nil, fmt.Errorf("%w: no schema at %s", ErrRefused, p)
	}
	var s struct {
		Properties map[string]any `yaml:"properties"`
	}
	if err := yamlio.Decode(b, &s); err != nil || len(s.Properties) == 0 {
		return nil, fmt.Errorf("%w: the schema at %s has no properties to read keys from", ErrRefused, p)
	}
	keys := make(map[string]bool, len(s.Properties))
	for k := range s.Properties {
		keys[k] = true
	}
	return keys, nil
}

// Flow writes items as a one-line YAML flow sequence, [a, b] or [], each item
// as a plain scalar when that reads back as the same string, else
// double-quoted; a null item is written null.
func Flow(items []yamlio.Item) string {
	parts := make([]string, len(items))
	for i, it := range items {
		if it.Null {
			parts[i] = "null"
			continue
		}
		parts[i] = flowScalar(it.Value)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// flowScalar is scripts/manifest.sh's yaml_scalar rule (plain unless it holds
// ': ', ' #', a leading indicator, a trailing ':' or an edge space), widened
// for a flow sequence: also quoted when empty, when it holds a flow indicator
// (, [ ] { }) or a control character, or when a plain scalar would read as
// null.
func flowScalar(v string) string {
	if v == "" || strings.Contains(v, ": ") || strings.Contains(v, " #") ||
		strings.HasSuffix(v, ":") || strings.ContainsAny(v[:1], "-?:,[]{}#&*!|>'\"%@` \t") ||
		strings.HasSuffix(v, " ") || strings.HasSuffix(v, "\t") || strings.ContainsAny(v, ",[]{}") ||
		hasControl(v) || isNullWord(v) {
		return quote(v)
	}
	return v
}

func isNullWord(v string) bool {
	switch v {
	case "~", "null", "Null", "NULL":
		return true
	}
	return false
}

func hasControl(v string) bool {
	for _, r := range v {
		if r < 0x20 || r == 0x7f || r == 0x85 || r == 0xa0 || r == 0x2028 || r == 0x2029 || r == 0xfeff {
			return true
		}
	}
	return false
}

// quote double-quotes v with YAML's escapes for \, " and control characters.
func quote(v string) string {
	var sb strings.Builder
	sb.WriteByte('"')
	for _, r := range v {
		switch {
		case r == '\\':
			sb.WriteString(`\\`)
		case r == '"':
			sb.WriteString(`\"`)
		case r == '\n':
			sb.WriteString(`\n`)
		case r == '\t':
			sb.WriteString(`\t`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&sb, `\x%02x`, r)
		case r == 0x85 || r == 0xa0 || r == 0x2028 || r == 0x2029 || r == 0xfeff:
			fmt.Fprintf(&sb, `\u%04x`, r)
		default:
			sb.WriteRune(r)
		}
	}
	sb.WriteByte('"')
	return sb.String()
}
