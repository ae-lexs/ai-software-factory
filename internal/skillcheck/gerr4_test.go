package skillcheck

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

// hide is what G-ERR-4 says to write when callers shouldn't depend on the
// cause: make go-lint reads this file, so the form passes errorlint, which
// refuses %v or %s on the error itself (factory#222).
func hide(path string, err error) error {
	return fmt.Errorf("reading %s: %v", path, err.Error())
}

var errorfRE = regexp.MustCompile("`(fmt\\.Errorf\\([^`]*\\))`")

// Rule G-ERR-4 gives the form hide uses, word for word, and names the linter
// that asks for it, which .golangci.yml enables.
func TestTheErrorHidingRuleAgreesWithTheLint(t *testing.T) {
	root := filepath.Join("..", "..")
	b, err := os.ReadFile(filepath.Join(root, "skills", "go", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	row := ""
	for l := range strings.SplitSeq(string(b), "\n") {
		if strings.HasPrefix(l, "| G-ERR-4 |") {
			row = l
		}
	}
	src, err := os.ReadFile("gerr4_test.go")
	if err != nil {
		t.Fatal(err)
	}
	m := errorfRE.FindStringSubmatch(row)
	if m == nil {
		t.Fatalf("G-ERR-4 gives no fmt.Errorf form for hiding the cause: %s", row)
	}
	if !strings.Contains(string(src), "\treturn "+m[1]+"\n") {
		t.Errorf("G-ERR-4's form %s isn't the one the lint reads here, in hide", m[1])
	}
	if !strings.Contains(row, "`errorlint`") {
		t.Error("G-ERR-4 doesn't name errorlint, which refuses the verb on the error itself")
	}
	var c lintConfig
	if b, err = os.ReadFile(filepath.Join(root, ".golangci.yml")); err != nil {
		t.Fatal(err)
	}
	if err = yamlio.Decode(b, &c); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(c.Linters.Enable, "errorlint") {
		t.Error(".golangci.yml doesn't enable errorlint")
	}
}

// The form does what the rule asks: the cause's text stays, its identity goes.
func TestTheErrorHidingFormHidesTheIdentity(t *testing.T) {
	err := hide("config", fs.ErrNotExist)
	if errors.Is(err, fs.ErrNotExist) {
		t.Error("callers can still match the cause")
	}
	if !strings.Contains(err.Error(), fs.ErrNotExist.Error()) {
		t.Errorf("the cause's text is lost: %v", err)
	}
}
