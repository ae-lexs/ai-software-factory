// Package yamlio is the only package that imports the YAML library (ADR-001
// D4, "only one package (internal/yamlio, or the slice's equivalent) may
// import the library", enforced by depguard). Every other package gets typed
// values from Decode or Mapping; nothing outside this package sees a YAML node.
package yamlio

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"go.yaml.in/yaml/v4"
)

// Decode decodes the first YAML document in b into v. Unique keys are on by
// default in v4, so a repeated key is an error; unknown fields are ignored.
// Empty input returns io.EOF from the decoder.
func Decode(b []byte, v any) error {
	return yaml.NewDecoder(bytes.NewReader(b)).Decode(v)
}

// Kind is what a top-level value is, for a reader of scalars and lists of
// scalars (factory#168).
type Kind int

// The kinds an Entry can have.
const (
	// Scalar is a scalar that is not null: Entry.Value holds it, decoded.
	Scalar Kind = iota + 1
	// Null is null, ~ or an empty value.
	Null
	// List is a sequence whose items are all scalars: Entry.Items holds them.
	List
	// Other is anything else: a mapping, a list holding a mapping or a list,
	// or an alias.
	Other
)

// Entry is one top-level key of a mapping and its value.
type Entry struct {
	Key   string
	Kind  Kind
	Value string // Scalar: the decoded value
	Items []Item // List: the items, in order
}

// Item is one item of a List.
type Item struct {
	Value string // the decoded value ('' for a null item)
	Null  bool   // null, ~ or empty
}

// ErrEmpty is returned by Mapping for a document with no content (only
// whitespace or comments).
var ErrEmpty = errors.New("the document is empty")

// ErrNotMapping is returned by Mapping when the input is not one mapping with
// scalar keys, each key once, and no merge key.
var ErrNotMapping = errors.New("not one mapping of distinct scalar keys")

// Mapping decodes b, one YAML document, as a mapping and returns its top-level
// entries in order. Input that doesn't decode is the library's error; an empty
// document is ErrEmpty; anything that isn't one mapping (a second document
// included), a key that isn't a scalar, a key twice, or a merge key (<<, whose
// entries would hide where a key really is) wraps ErrNotMapping.
func Mapping(b []byte) ([]Entry, error) {
	dec := yaml.NewDecoder(bytes.NewReader(b))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, ErrEmpty
		}
		return nil, err
	}
	var more yaml.Node
	if err := dec.Decode(&more); !errors.Is(err, io.EOF) {
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("%w: a second document follows the first", ErrNotMapping)
	}
	if len(doc.Content) == 0 {
		return nil, ErrEmpty
	}
	m := doc.Content[0]
	if m.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%w: its top level is not a mapping", ErrNotMapping)
	}
	seen := make(map[string]bool, len(m.Content)/2)
	out := make([]Entry, 0, len(m.Content)/2)
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], m.Content[i+1]
		if k.Kind != yaml.ScalarNode {
			return nil, fmt.Errorf("%w: the key on line %d is not a scalar", ErrNotMapping, k.Line)
		}
		if k.ShortTag() == "!!merge" {
			return nil, fmt.Errorf("%w: a merge key (<<) on line %d", ErrNotMapping, k.Line)
		}
		if seen[k.Value] {
			return nil, fmt.Errorf("%w: %s is repeated on line %d", ErrNotMapping, k.Value, k.Line)
		}
		seen[k.Value] = true
		out = append(out, entry(k.Value, v))
	}
	return out, nil
}

func isNull(n *yaml.Node) bool { return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!null" }

func entry(key string, v *yaml.Node) Entry {
	e := Entry{Key: key, Kind: Other}
	switch {
	case isNull(v):
		e.Kind = Null
	case v.Kind == yaml.ScalarNode:
		e.Kind, e.Value = Scalar, v.Value
	case v.Kind == yaml.SequenceNode:
		items := make([]Item, 0, len(v.Content))
		for _, it := range v.Content {
			if it.Kind != yaml.ScalarNode {
				return e
			}
			if isNull(it) {
				items = append(items, Item{Null: true})
				continue
			}
			items = append(items, Item{Value: it.Value})
		}
		e.Kind, e.Items = List, items
	}
	return e
}
