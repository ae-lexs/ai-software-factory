// Package hookinput reads a Claude Code hook payload (factory#163): the bytes
// on stdin go through the shared pre-parse check (shconfig.CheckText, the
// config reader's; Alexis, 2026-12-10, #102) before any decoding, then are
// decoded as exactly one JSON object with encoding/json (#158 D4). Each way
// the input can be wrong is its own Kind, so each hook gives each its own
// message (#158 D2, K1).
//
// Keys are matched exactly, as jq matches them. encoding/json's struct
// decoding matches a key to a field case-insensitively, so {"TOOL_NAME":…}
// would fill tool_name: the fuzz differential found {"tool_nAme":"0"} read as
// a tool name the shell never saw (#163). So the object is decoded into a
// map of raw values, and each field is taken by its exact name.
package hookinput

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/ae-lexs/ai-software-factory/internal/shconfig"
)

// Kind says how the input is wrong.
type Kind int

// The kinds, in the order they are checked.
const (
	Unreadable Kind = iota + 1 // stdin can't be read (closed, a folder)
	Empty                      // nothing, or only blanks
	PreParse                   // invalid UTF-8 or a control character other than tab and newline
	NotJSON                    // not one JSON object, or a field of the wrong type
)

// Error is a refused input.
type Error struct {
	Kind Kind
	Err  error
}

func (e *Error) Error() string { return e.Err.Error() }

// Object is a decoded JSON object: its keys exactly as written. A repeated
// key keeps its last value, as jq does.
type Object map[string]json.RawMessage

// Read reads r to the end and decodes it as one JSON object. Anything but an
// object, or text after it, is NotJSON.
func Read(r io.Reader) (Object, error) {
	src, err := io.ReadAll(r)
	if err != nil {
		return nil, &Error{Unreadable, err}
	}
	t := bytes.TrimSpace(src)
	if len(t) == 0 {
		return nil, &Error{Empty, errors.New("empty")}
	}
	if err := shconfig.CheckText("hook input", src); err != nil {
		return nil, &Error{PreParse, err}
	}
	if t[0] != '{' {
		return nil, &Error{NotJSON, errors.New("not a JSON object")}
	}
	var o Object
	d := json.NewDecoder(bytes.NewReader(src))
	if err := d.Decode(&o); err != nil {
		return nil, &Error{NotJSON, err}
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return nil, &Error{NotJSON, errors.New("text after the JSON object")}
	}
	return o, nil
}

// present reports whether key is set to something other than null (jq's
// `.key // …` reads null as absent).
func (o Object) present(key string) bool {
	v, ok := o[key]
	return ok && !bytes.Equal(bytes.TrimSpace(v), []byte("null"))
}

// String is the string at key, exactly that key. Absent or null: "", false.
// Any other type is NotJSON.
func (o Object) String(key string) (string, bool, error) {
	if !o.present(key) {
		return "", false, nil
	}
	var s string
	if err := json.Unmarshal(o[key], &s); err != nil {
		return "", false, &Error{NotJSON, fmt.Errorf("%s is not a string", key)}
	}
	return s, true, nil
}

// Object is the object at key, exactly that key. Absent or null: nil, false.
// Any other type is NotJSON.
func (o Object) Object(key string) (Object, bool, error) {
	if !o.present(key) {
		return nil, false, nil
	}
	var m Object
	if err := json.Unmarshal(o[key], &m); err != nil || m == nil {
		return nil, false, &Error{NotJSON, fmt.Errorf("%s is not an object", key)}
	}
	return m, true, nil
}
