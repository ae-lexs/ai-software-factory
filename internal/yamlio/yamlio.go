// Package yamlio is the only package that imports the YAML library (ADR-001
// D4, "only one package (internal/yamlio, or the slice's equivalent) may
// import the library", enforced by depguard). Every other package gets typed
// values from Decode.
package yamlio

import (
	"bytes"

	"go.yaml.in/yaml/v4"
)

// Decode decodes the first YAML document in b into v. Unique keys are on by
// default in v4, so a repeated key is an error; unknown fields are ignored.
// Empty input returns io.EOF from the decoder.
func Decode(b []byte, v any) error {
	return yaml.NewDecoder(bytes.NewReader(b)).Decode(v)
}
