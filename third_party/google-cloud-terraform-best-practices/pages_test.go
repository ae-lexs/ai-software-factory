// Package bestpractices holds no code: it is the vendored copy of Google
// Cloud's best practices for Terraform (SOURCE.md), and this test keeps the
// copy byte for byte as it was when it was made (#80).
package bestpractices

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

// retrieved is the day the pages were fetched. Moving the pin changes it,
// these sums, the pages and SOURCE.md together.
const retrieved = "2026-12-25"

// pages are the vendored files and their sha256 sums. The site's HTML changes
// on every request, so these are the sums of the copy as committed: they say
// the copy hasn't moved since, not what the site serves.
var pages = map[string]string{
	"cross-config-communication.md": "9774441c8ef87e08d26fc7d6970635775bc81fb209cbb506214622d757b33ad6",
	"dependency-management.md":      "2dc4f0a0bc5a6b1608096737f07128599c43961e3d2ce06fe9be656eec4627b0",
	"general-style-structure.md":    "64e5dd81b8c3a34307ca5d32c5b3927bd94be0f9d8796e51d52dc336925d6558",
	"operations.md":                 "fb7ad555e49642dd95af9473feb2aac69f51881d8af9ddfbe4139bff6d2bbef0",
	"reusable-modules.md":           "39fe9900a98989e02cd68996ad36818068a835691ac0b9adbef1a911915639be",
	"root-modules.md":               "4db101977f539702134bf32566131074f6555b4ad5f1c680476addeeb22aa7ea",
	"security.md":                   "71c8e6cf9792de485e9771baa564c40afd27ae37820a4417acc36ecfb0cba242",
	"testing.md":                    "4b764b79b2accd3529d5fdd9ee8c391e88c8c8e2b15b4ca0edcebacfa5054488",
	"version-control.md":            "58f2c00cdbdfedb1c17c6aa6cc60ecd96faad5ef02806dfe50b1869a972e88d9",
	"working-with-resources.md":     "4747b6cafb153f5855555c91595033030a937cb0ce566dfa0717c8a79b56b021",
}

// ours are the folder's files that are not Google's pages.
var ours = []string{"SOURCE.md", "pages_test.go"}

// drift lists how the folder differs from the sums: a page that is missing or
// has other bytes, and an entry that is neither a page nor in own.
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
			out = append(out, e.Name()+": not a vendored page, no sum")
		}
	}
	slices.Sort(out)
	return out, nil
}

func TestVendoredPagesMatchTheCopy(t *testing.T) {
	got, err := drift(os.DirFS("."), pages, ours)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range got {
		t.Errorf("drift from the copy of %s: %s", retrieved, d)
	}
}

// The record names the retrieval date, the licence the copy rests on, and
// every page with its sum, so a reader can check the copy without this test.
func TestTheSourceRecordMatchesTheSums(t *testing.T) {
	b, err := os.ReadFile("SOURCE.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{
		"Retrieved | " + retrieved,
		"licensed under the [Creative Commons Attribution 4.0 License](https://creativecommons.org/licenses/by/4.0/)",
		"What changed",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("SOURCE.md doesn't say %q", want)
		}
	}
	for name, sum := range pages {
		if !strings.Contains(s, sum+"  "+name) {
			t.Errorf("SOURCE.md has no line %q", sum+"  "+name)
		}
		if !strings.Contains(s, "| `"+name+"` |") {
			t.Errorf("SOURCE.md's table has no row for %s", name)
		}
	}
}

func TestDriftIsFound(t *testing.T) {
	const body = "# A page\n"
	sum := sha256.Sum256([]byte(body))
	sums := map[string]string{"a.md": hex.EncodeToString(sum[:])}
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	for _, tc := range []struct {
		name string
		fsys fstest.MapFS
		want string // "" when there is no drift
	}{
		{"the same bytes", fstest.MapFS{"a.md": file(body), "SOURCE.md": file("x")}, ""},
		{"one byte more", fstest.MapFS{"a.md": file(body + "\n")}, "a.md: sha256"},
		{"CRLF line ends", fstest.MapFS{"a.md": file("# A page\r\n")}, "a.md: sha256"},
		{"an empty file", fstest.MapFS{"a.md": file("")}, "a.md: sha256"},
		{"a missing page", fstest.MapFS{"SOURCE.md": file("x")}, "a.md: can't be read"},
		{"a file with no sum", fstest.MapFS{"a.md": file(body), "b.md": file("x")}, "b.md: not a vendored page"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := drift(tc.fsys, sums, []string{"SOURCE.md"})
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
