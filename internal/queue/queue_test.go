package queue

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// stubTracker serves fixture output for the three reads (factory#141 D2).
type stubTracker struct {
	fields    string
	fieldsErr error
	states    map[string]string // "OWNER/REPO#N" -> OPEN|CLOSED; absent: error
	subs      map[int][]string
	subsErr   error
	calls     []string
}

func (s *stubTracker) QueueFields(repo string) ([]byte, error) {
	s.calls = append(s.calls, "queue-fields "+repo)
	return []byte(s.fields), s.fieldsErr
}

func (s *stubTracker) IssueState(ref string) (string, error) {
	s.calls = append(s.calls, "issue-state "+ref)
	st, ok := s.states[ref]
	if !ok {
		return "", errors.New("stub: no such issue")
	}
	return st, nil
}

func (s *stubTracker) SubIssues(repo string, n int) ([]string, error) {
	s.calls = append(s.calls, "sub-issues")
	return s.subs[n], s.subsErr
}

func TestParseFields(t *testing.T) {
	got, err := ParseFields([]byte("11\t2\t151\t0\tOPEN\n16\t2\t30.0\t3\tOPEN\n94\tLater\t\t0\tOPEN\n7\t\t\t0\tCLOSED\n86\t2\t23.5\t0\tOPEN\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]Fields{
		11: {Number: 11, Phase: "2", Order: 151, HasOrder: true, Open: true},
		16: {Number: 16, Phase: "2", Order: 30, HasOrder: true, SubIssues: 3, Open: true},
		94: {Number: 94, Phase: "Later", Open: true},
		7:  {Number: 7},
		86: {Number: 86, Phase: "2", Order: 23.5, HasOrder: true, Open: true},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d rows, want %d: %v", len(got), len(want), got)
	}
	for n, w := range want {
		if got[n] != w {
			t.Errorf("#%d: got %+v, want %+v", n, got[n], w)
		}
	}
}

// Every malformed line refuses the whole read: Go decodes the adapter's
// lines strictly (A2 a), so a broken read never becomes a short queue.
func TestParseFieldsRefuses(t *testing.T) {
	for name, in := range map[string]string{
		"empty":                  "",
		"four fields (no state)": "11\t2\t151\t0\n",
		"six fields":             "11\t2\t151\t0\tOPEN\tx\n",
		"state MERGED":           "11\t2\t151\t0\tMERGED\n",
		"state empty":            "11\t2\t151\t0\t\n",
		"state lower case":       "11\t2\t151\t0\topen\n",
		"number not a number":    "x\t2\t151\t0\tOPEN\n",
		"number zero":            "0\t2\t151\t0\tOPEN\n",
		"number negative":        "-3\t2\t151\t0\tOPEN\n",
		"number with a sign":     "+3\t2\t151\t0\tOPEN\n",
		"order not a number":     "11\t2\tsoon\t0\tOPEN\n",
		"order NaN":              "11\t2\tNaN\t0\tOPEN\n",
		"order Inf":              "11\t2\tInf\t0\tOPEN\n",
		"subs not an integer":    "11\t2\t151\t1.5\tOPEN\n",
		"subs negative":          "11\t2\t151\t-1\tOPEN\n",
		"subs empty":             "11\t2\t151\t\tOPEN\n",
		"a number twice":         "11\t2\t151\t0\tOPEN\n11\t2\t152\t0\tOPEN\n",
		"a blank line":           "11\t2\t151\t0\tOPEN\n\n12\t2\t152\t0\tOPEN\n",
		"no final newline":       "11\t2\t151\t0\tOPEN",
		"phase with a CR":        "11\t2\r\t151\t0\tOPEN\n",
		"phase escaped by tsv":   "11\t2\\t3\t151\t0\tOPEN\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseFields([]byte(in)); err == nil {
				t.Fatalf("%q: no error", in)
			}
		})
	}
}

func writeManifest(t *testing.T, root string, id int, extra string) {
	t.Helper()
	dir := filepath.Join(root, strconv.Itoa(id))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	body := "---\ntype: manifest\nschema_version: 1\nid: " + strconv.Itoa(id) + "\ntitle: \"t\"\nrepo: acme/factory\n" + extra + "---\n\n# x\n"
	if err := os.WriteFile(filepath.Join(dir, "manifest.md"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestReadManifests(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, 11, "stage: execute\nowner: null\nblocked_by: [acme/factory#3]\n")
	writeManifest(t, root, 12, "stage: review\nowner: sess-x\n")
	if err := os.MkdirAll(filepath.Join(root, "notes"), 0o700); err != nil { // a folder that is not a number
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "13"), 0o700); err != nil { // no manifest yet
		t.Fatal(err)
	}
	ms, err := ReadManifests(root, "acme/factory")
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 2 {
		t.Fatalf("got %d manifests, want 2: %+v", len(ms), ms)
	}
	m := ms[0]
	if m.ID != 11 || m.Stage != "execute" || m.Owner != "" || len(m.BlockedBy) != 1 || m.BlockedBy[0] != "acme/factory#3" || m.Err != "" {
		t.Errorf("11: %+v", m)
	}
	if ms[1].ID != 12 || ms[1].Owner != "sess-x" {
		t.Errorf("12: %+v", ms[1])
	}
}

// A manifest that can't be read keeps its item out of the queue, with the
// reason; it never reads as "no owner, no blocker" (K1).
func TestReadManifestsUnreadable(t *testing.T) {
	for name, extra := range map[string]string{
		"owner a list":        "stage: execute\nowner: [a]\n",
		"blocked_by a scalar": "stage: execute\nblocked_by: acme/factory#3\n",
		"no stage":            "owner: null\n",
		"stage a list":        "stage: [execute]\n",
		"another id":          "stage: execute\n",
		"another repo":        "stage: execute\n",
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeManifest(t, root, 21, extra)
			p := filepath.Join(root, "21", "manifest.md")
			b, _ := os.ReadFile(p)
			switch name {
			case "another id":
				b = []byte(strings.Replace(string(b), "id: 21", "id: 22", 1))
			case "another repo":
				b = []byte(strings.Replace(string(b), "repo: acme/factory", "repo: acme/app", 1))
			}
			if err := os.WriteFile(p, b, 0o600); err != nil { //nolint:gosec // G703: a path under t.TempDir, made by this test
				t.Fatal(err)
			}
			ms, err := ReadManifests(root, "acme/factory")
			if err != nil {
				t.Fatal(err)
			}
			if len(ms) != 1 || ms[0].Err == "" {
				t.Fatalf("want one manifest with a reason, got %+v", ms)
			}
		})
	}
	t.Run("not a manifest file", func(t *testing.T) {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "21", "manifest.md"), 0o700); err != nil {
			t.Fatal(err)
		}
		ms, err := ReadManifests(root, "acme/factory")
		if err != nil {
			t.Fatal(err)
		}
		if len(ms) != 1 || ms[0].Err == "" {
			t.Fatalf("a manifest.md folder: want a reason, got %+v", ms)
		}
	})
	t.Run("root missing", func(t *testing.T) {
		if _, err := ReadManifests(filepath.Join(t.TempDir(), "gone"), "acme/factory"); err == nil {
			t.Fatal("a missing work root: no error")
		}
	})
}

func ids(es []Entry) []int {
	out := []int{}
	for _, e := range es {
		out = append(out, e.ID)
	}
	return out
}

func reasons(ss []Skip) map[int]string {
	out := map[int]string{}
	for _, s := range ss {
		out[s.ID] = s.Reason
	}
	return out
}

// The queue (D1, D2) and the leaf-only rule (orchestrator, 2026-12-11).
func TestBuild(t *testing.T) {
	ms := []Manifest{
		{ID: 30, Stage: "execute"},                                          // Order 30
		{ID: 31, Stage: "review"},                                           // Order 21: first
		{ID: 32, Stage: "execute"},                                          // no Order: last
		{ID: 33, Stage: "execute"},                                          // Order 30, ties with 30, after it
		{ID: 40, Stage: "execute", Owner: "sess-x"},                         // owned
		{ID: 41, Stage: "execute", BlockedBy: []string{"acme/factory#3"}},   // open blocker
		{ID: 42, Stage: "execute", BlockedBy: []string{"acme/factory#4"}},   // closed blocker: in
		{ID: 43, Stage: "execute", BlockedBy: []string{"acme/factory#999"}}, // unreadable blocker
		{ID: 44, Stage: "execute", BlockedBy: []string{"not a ref"}},        // malformed blocker
		{ID: 45, Stage: "spec"},                                             // other stage: listed, not run
		{ID: 16, Stage: "execute"},                                          // a parent at execute
		{ID: 82, Stage: "context"},                                          // a parent at context
		{ID: 50, Stage: "execute"},                                          // Phase 4: not this phase
		{ID: 51, Stage: "done"},                                             // done: ignored
		{ID: 52, Stage: "execute"},                                          // not on the board
		{ID: 53, Stage: "execute", Err: "the frontmatter can't be read"},
		{ID: 54, Stage: "execute", BlockedBy: []string{"acme/factory#5"}}, // blocker state neither OPEN nor CLOSED
		{ID: 66, Stage: "execute"},                                        // closed on the tracker, manifest stale: kept out, listed
		{ID: 67, Stage: "done"},                                           // closed and done: not listed
	}
	fields := map[int]Fields{
		30: {Number: 30, Phase: "2", Order: 30, HasOrder: true, Open: true},
		31: {Number: 31, Phase: "2", Order: 21, HasOrder: true, Open: true},
		32: {Number: 32, Phase: "2", Open: true},
		33: {Number: 33, Phase: "2", Order: 30, HasOrder: true, Open: true},
		40: {Number: 40, Phase: "2", Order: 1, HasOrder: true, Open: true},
		41: {Number: 41, Phase: "2", Order: 1, HasOrder: true, Open: true},
		42: {Number: 42, Phase: "2", Order: 50, HasOrder: true, Open: true},
		43: {Number: 43, Phase: "2", Order: 1, HasOrder: true, Open: true},
		44: {Number: 44, Phase: "2", Order: 1, HasOrder: true, Open: true},
		45: {Number: 45, Phase: "2", Order: 1, HasOrder: true, Open: true},
		16: {Number: 16, Phase: "2", Order: 30, HasOrder: true, SubIssues: 3, Open: true},
		82: {Number: 82, Phase: "2", Order: 8, HasOrder: true, SubIssues: 5, Open: true},
		50: {Number: 50, Phase: "4", Order: 1, HasOrder: true, Open: true},
		51: {Number: 51, Phase: "2", Order: 1, HasOrder: true, Open: true},
		53: {Number: 53, Phase: "2", Order: 1, HasOrder: true, Open: true},
		54: {Number: 54, Phase: "2", Order: 1, HasOrder: true, Open: true},
		60: {Number: 60, Phase: "2", Order: 1, HasOrder: true, Open: true},   // on the board, no manifest
		66: {Number: 66, Phase: "2", Order: 1, HasOrder: true},               // closed
		67: {Number: 67, Phase: "2", Order: 1, HasOrder: true},               // closed
		68: {Number: 68, Phase: "2", Order: 1, HasOrder: true},               // closed, no manifest: not listed
		69: {Number: 69, Phase: "2", Order: 1, HasOrder: true, SubIssues: 2}, // a closed parent: not listed
	}
	tr := &stubTracker{states: map[string]string{"acme/factory#3": "OPEN", "acme/factory#4": "CLOSED", "acme/factory#5": "MERGED"}}
	r := Build("acme/factory", "2", ms, fields, tr)
	if got, want := ids(r.Queue), []int{31, 30, 33, 42, 32}; !equal(got, want) {
		t.Errorf("queue: got %v, want %v", got, want)
	}
	sk := reasons(r.Skipped)
	for id, frag := range map[int]string{
		40: "held by sess-x", 41: "blocked by acme/factory#3", 43: "can't be read", 44: "can't be read",
		16: "parent", 82: "parent", 53: "can't be read", 54: "can't be read", 66: "closed on the tracker",
	} {
		if !strings.Contains(sk[id], frag) {
			t.Errorf("skipped #%d: got %q, want it to say %q", id, sk[id], frag)
		}
	}
	nr := reasons(r.NotRun)
	if !strings.Contains(nr[45], "spec") || !strings.Contains(nr[60], "no manifest") {
		t.Errorf("not run by the loop: %v", nr)
	}
	for _, id := range []int{50, 51, 52, 67, 68, 69} {
		if _, in := sk[id]; in {
			t.Errorf("#%d is outside phase 2 or done: not listed, got %q", id, sk[id])
		}
		if _, in := nr[id]; in {
			t.Errorf("#%d is outside phase 2 or done: not listed, got %q", id, nr[id])
		}
	}
	if len(r.Skipped)+len(r.NotRun)+len(r.Queue) != 16 {
		t.Errorf("every phase-2 item is listed once: %d queued, %d skipped, %d not run", len(r.Queue), len(r.Skipped), len(r.NotRun))
	}
}

// A parent is never queued, whatever its stage, owner or Order: the test
// the requirement names (a parent with Phase 2 and an Order in range).
func TestBuildNeverQueuesAParent(t *testing.T) {
	// An open parent (review 1 F1: the fixture must be open, or the closed
	// rule hides the parent rule), at each stage the loop runs.
	for _, stage := range []string{"execute", "review"} {
		r := Build("acme/factory", "2", []Manifest{{ID: 16, Stage: stage}},
			map[int]Fields{16: {Number: 16, Phase: "2", Order: 30, HasOrder: true, SubIssues: 1, Open: true}}, &stubTracker{})
		if len(r.Queue) != 0 {
			t.Errorf("stage %s: a parent was queued: %+v", stage, r.Queue)
		}
		if len(r.Skipped) != 1 || !strings.Contains(r.Skipped[0].Reason, "a parent") {
			t.Errorf("stage %s: want it skipped as a parent, got %+v", stage, r.Skipped)
		}
	}
}

func TestLeaf(t *testing.T) {
	tr := &stubTracker{subs: map[int][]string{16: {"acme/factory#104", "acme/factory#24", "acme/other#9"}}}
	err := Leaf("acme/factory", 16, tr)
	if err == nil {
		t.Fatal("a parent: no refusal")
	}
	if got := err.Error(); !strings.Contains(got, "#16 is a parent; run one of its children: #104, #24, acme/other#9") {
		t.Errorf("message: %q", got)
	}
	if err := Leaf("acme/factory", 141, tr); err != nil {
		t.Errorf("a leaf: %v", err)
	}
	tr.subsErr = errors.New("exit 2")
	if err := Leaf("acme/factory", 141, tr); err == nil {
		t.Error("a sub-issues read that fails: no refusal (it must not read as a leaf)")
	}
}

func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
