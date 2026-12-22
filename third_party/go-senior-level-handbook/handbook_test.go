// Package handbook holds no code: it is the vendored copy of the Go
// Senior-Level Handbook's chapters (SOURCE.md), and this test keeps the copy
// byte for byte as it was at the pinned commit.
package handbook

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// commit is the handbook commit the chapters were copied from.
const commit = "010b9b9a6121f81bb0a54f74b570b57439ff537e"

// chapters are the vendored files and their sha256 sums, taken from the
// handbook's git objects at commit, not from this copy. Moving the pin changes
// commit, these sums, the files and SOURCE.md together.
var chapters = map[string]string{
	"01_GO_DESIGN_PHILOSOPHY.md":       "1fc3fb414fc7f7ce6b20717ccc74d89fe76bcb6bca333cfb9433c4d164fb59ec",
	"02_TYPES_AND_COMPOSITION.md":      "2c1ff9187ed271fc9c9c59787d8d3972e561cda5d3ddc9cc852c8689a753d967",
	"03_ERROR_PHILOSOPHY.md":           "adce25d46f66b113f506b661a48689a20d43a5e6b06a04f6f487ae3bef239c2e",
	"04_CONTEXT_AND_LIFECYCLE.md":      "9a0c5fbc4ebea1ae8a9bafb61c52588f569edd4695c2a618fd491fd73f76208e",
	"05_CONCURRENCY_ARCHITECTURE.md":   "5ef5ee65b3c11f1db280885de23408569bcf75dfdf923ea2c85f0e38f3bf8f6d",
	"06_GRACEFUL_SHUTDOWN.md":          "aaca616356d9c5959b3bab9c01beb6bbebf91fea64a9fe7be763f76ce3d2f878",
	"07_TESTING_PHILOSOPHY.md":         "68a98f1365e976f224de6ef009fc2a4d88090052be126ab8e37148d5eefa0513",
	"08_PACKAGE_AND_PROJECT_DESIGN.md": "be5bb35a6f6dd8943cecf59460acdb7092226d156601ee8034fc6e59ee13114e",
	"09_QUICK_REFERENCE.md":            "8eafc822c03d7c5cbf1a33686573633d36d139f0e9e8b38f56f9bf85ce9e1909",
}

// ours are the folder's files that don't come from the handbook at commit.
var ours = []string{"LICENSE", "SOURCE.md", "handbook_test.go"}

// drift lists how the folder differs from the sums: a chapter that is missing
// or has other bytes, and an entry that is neither a chapter nor in own.
func drift(fsys fs.FS, sums map[string]string, own []string) ([]string, error) {
	var out []string
	for name, want := range sums {
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			out = append(out, fmt.Sprintf("%s: can't be read: %v", name, err))
			continue
		}
		sum := sha256.Sum256(b)
		if got := hex.EncodeToString(sum[:]); got != want {
			out = append(out, fmt.Sprintf("%s: sha256 %s, want %s", name, got, want))
		}
	}
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if _, ok := sums[e.Name()]; !ok && !slices.Contains(own, e.Name()) {
			out = append(out, e.Name()+": not a vendored chapter, no sum")
		}
	}
	slices.Sort(out)
	return out, nil
}

func TestVendoredChaptersMatchThePin(t *testing.T) {
	got, err := drift(os.DirFS("."), chapters, ours)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range got {
		t.Errorf("drift from the handbook at %s: %s", commit[:7], d)
	}
}

// The record names the pinned commit and every chapter with its sum, so a
// reader can check the copy without reading this test.
func TestTheSourceRecordMatchesTheSums(t *testing.T) {
	b, err := os.ReadFile("SOURCE.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), commit) {
		t.Errorf("SOURCE.md doesn't name the pinned commit %s", commit)
	}
	for name, sum := range chapters {
		if !strings.Contains(string(b), sum+"  "+name) {
			t.Errorf("SOURCE.md has no line %q", sum+"  "+name)
		}
	}
}

func TestDriftIsFound(t *testing.T) {
	const body = "# A chapter\n"
	sum := sha256.Sum256([]byte(body))
	sums := map[string]string{"01_A.md": hex.EncodeToString(sum[:])}
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	for _, tc := range []struct {
		name string
		fsys fstest.MapFS
		want string // "" when there is no drift
	}{
		{"the same bytes", fstest.MapFS{"01_A.md": file(body), "LICENSE": file("x")}, ""},
		{"one byte more", fstest.MapFS{"01_A.md": file(body + "\n")}, "01_A.md: sha256"},
		{"CRLF line ends", fstest.MapFS{"01_A.md": file("# A chapter\r\n")}, "01_A.md: sha256"},
		{"an empty file", fstest.MapFS{"01_A.md": file("")}, "01_A.md: sha256"},
		{"a missing chapter", fstest.MapFS{"LICENSE": file("x")}, "01_A.md: can't be read"},
		{"a file with no sum", fstest.MapFS{"01_A.md": file(body), "DD_B.md": file("x")}, "DD_B.md: not a vendored chapter"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := drift(tc.fsys, sums, []string{"LICENSE"})
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" {
				if len(got) != 0 {
					t.Errorf("drift = %q, want none", got)
				}
				return
			}
			if len(got) != 1 || !strings.HasPrefix(got[0], tc.want) {
				t.Errorf("drift = %q, want one entry starting %q", got, tc.want)
			}
		})
	}
}
