// Package queue is the run queue of `factory run --phase N` (factory#141 D1,
// D2), and the leaf-only rule (orchestrator, 2026-12-11): which items a run
// may claim, in which order, and why every other item of the phase is left
// out. It reads; it claims nothing and writes nothing.
//
// The manifest owns stage, owner and blocked_by; the Project owns Phase and
// Order (adapters/tracker.md, D2). The Project is read through
// `scripts/tracker-gh.sh queue-fields`, whose lines Go decodes strictly (A2 a).
// Anything that can't be read keeps its item out of the queue, with the
// reason: it never reads as "no owner" or "no blocker" (K1).
package queue

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/ae-lexs/ai-software-factory/internal/manifest"
	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

// Fields is one line of `tracker-gh.sh queue-fields`:
// NUMBER<TAB>PHASE<TAB>ORDER<TAB>SUB_ISSUES<TAB>STATE.
type Fields struct {
	Number    int
	Phase     string // "" when unset
	Order     float64
	HasOrder  bool
	SubIssues int
	Open      bool // STATE is OPEN; CLOSED is false, anything else refuses
}

var (
	numberRE = regexp.MustCompile(`^[1-9][0-9]*$`)
	countRE  = regexp.MustCompile(`^(0|[1-9][0-9]*)$`)
	refRE    = regexp.MustCompile(`^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#([1-9][0-9]*)$`)
)

// ParseFields decodes queue-fields output. Every line must be exactly five
// fields ending in a newline; STATE is OPEN or CLOSED; a number is a positive integer and appears
// once; ORDER is empty or a finite decimal; SUB_ISSUES is a count; PHASE holds
// no control character and no backslash (jq's @tsv escape of one). Any other
// line refuses the whole read, so a broken read never becomes a short queue.
func ParseFields(b []byte) (map[int]Fields, error) {
	if len(b) == 0 {
		return nil, errors.New("queue-fields printed nothing")
	}
	if b[len(b)-1] != '\n' {
		return nil, errors.New("queue-fields output does not end in a newline (cut short?)")
	}
	out := map[int]Fields{}
	for i, line := range strings.Split(string(b[:len(b)-1]), "\n") {
		f, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("queue-fields line %d: %w", i+1, err)
		}
		if _, dup := out[f.Number]; dup {
			return nil, fmt.Errorf("queue-fields line %d: issue #%d twice", i+1, f.Number)
		}
		out[f.Number] = f
	}
	return out, nil
}

func parseLine(line string) (Fields, error) {
	parts := strings.Split(line, "\t")
	if len(parts) != 5 {
		return Fields{}, fmt.Errorf("%d fields, want 5", len(parts))
	}
	switch parts[4] {
	case "OPEN", "CLOSED":
	default:
		return Fields{}, fmt.Errorf("state %q is not OPEN or CLOSED", parts[4])
	}
	if !numberRE.MatchString(parts[0]) {
		return Fields{}, fmt.Errorf("issue number %q is not a positive integer", parts[0])
	}
	n, err := strconv.Atoi(parts[0])
	if err != nil {
		return Fields{}, fmt.Errorf("issue number %q: %w", parts[0], err)
	}
	f := Fields{Number: n, Phase: parts[1], Open: parts[4] == "OPEN"}
	if strings.ContainsRune(f.Phase, '\\') || strings.IndexFunc(f.Phase, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
		return Fields{}, fmt.Errorf("the Phase %q holds a control character or a backslash", f.Phase)
	}
	if parts[2] != "" {
		o, perr := strconv.ParseFloat(parts[2], 64)
		if perr != nil || math.IsNaN(o) || math.IsInf(o, 0) {
			return Fields{}, fmt.Errorf("the Order %q is not a finite number", parts[2])
		}
		f.Order, f.HasOrder = o, true
	}
	if !countRE.MatchString(parts[3]) {
		return Fields{}, fmt.Errorf("sub-issue count %q is not a count", parts[3])
	}
	if f.SubIssues, err = strconv.Atoi(parts[3]); err != nil {
		return Fields{}, fmt.Errorf("sub-issue count %q: %w", parts[3], err)
	}
	return f, nil
}

// Manifest is what the queue reads from one manifest. Err, when set, says
// why the manifest can't be read; the item is then kept out.
type Manifest struct {
	Path      string
	ID        int
	Stage     string
	Owner     string
	BlockedBy []string
	Err       string
}

// ReadManifests reads ROOT/<n>/manifest.md for every folder named by a
// positive number (the work root's layout, factory-config.sh locate). A
// folder with no manifest.md is an item with no manifest yet, and is not
// returned. A manifest that can't be read, has another id or repo, or whose
// stage, owner or blocked_by is not the expected shape, is returned with Err.
// Only a work root that can't be listed is an error.
func ReadManifests(root, repo string) ([]Manifest, error) {
	ents, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("the work root %s can't be listed: %w", root, err)
	}
	var out []Manifest
	for _, e := range ents {
		if !e.IsDir() || !numberRE.MatchString(e.Name()) {
			continue
		}
		id, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		p := filepath.Join(root, e.Name(), "manifest.md")
		fi, err := os.Lstat(p)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		m := Manifest{Path: p, ID: id}
		if err != nil || !fi.Mode().IsRegular() {
			m.Err = "the manifest is not a regular file that can be read"
		} else {
			m.Err = readOne(&m, repo)
		}
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// readOne fills m from its frontmatter, or returns why it can't.
func readOne(m *Manifest, repo string) string {
	b, err := os.ReadFile(m.Path)
	if err != nil {
		return "the manifest can't be read"
	}
	fm, err := manifest.Frontmatter(m.Path, b)
	if err != nil {
		return "the frontmatter can't be read"
	}
	entries, err := yamlio.Mapping(fm)
	if err != nil {
		return "the frontmatter can't be read"
	}
	got := map[string]yamlio.Entry{}
	for _, e := range entries {
		got[e.Key] = e
	}
	if e, ok := got["id"]; !ok || e.Kind != yamlio.Scalar || e.Value != strconv.Itoa(m.ID) {
		return fmt.Sprintf("its id is not %d (the folder's name)", m.ID)
	}
	if e, ok := got["repo"]; !ok || e.Kind != yamlio.Scalar || !strings.EqualFold(e.Value, repo) {
		return "its repo is not " + repo
	}
	e, ok := got["stage"]
	if !ok || e.Kind != yamlio.Scalar || e.Value == "" {
		return "it has no stage"
	}
	m.Stage = e.Value
	switch e, ok := got["owner"]; {
	case !ok || e.Kind == yamlio.Null:
	case e.Kind == yamlio.Scalar:
		m.Owner = e.Value
	default:
		return "its owner is not a scalar"
	}
	switch e, ok := got["blocked_by"]; {
	case !ok || e.Kind == yamlio.Null:
	case e.Kind == yamlio.List:
		for _, it := range e.Items {
			m.BlockedBy = append(m.BlockedBy, it.Value)
		}
	default:
		return "its blocked_by is not a list"
	}
	return ""
}

// Tracker is the three reads the queue needs (adapters/tracker.md v0.3).
type Tracker interface {
	QueueFields(repo string) ([]byte, error)
	IssueState(ref string) (string, error) // OPEN or CLOSED
	SubIssues(repo string, n int) ([]string, error)
}

// Entry is one queued item.
type Entry struct {
	ID       int
	Path     string
	Stage    string
	Order    float64
	HasOrder bool
}

// Skip is an item of the phase left out, and why.
type Skip struct {
	ID     int
	Reason string
}

// Result is the queue for one phase: Queue in run order; Skipped, the items
// the loop may not run now (a parent, owned, blocked, unreadable); and
// NotRun, the items at a stage the loop doesn't run (D1) or with no manifest.
type Result struct {
	Queue   []Entry
	Skipped []Skip
	NotRun  []Skip
}

// loopStages are the stages the loop runs (D1).
var loopStages = map[string]bool{"execute": true, "review": true}

func parentReason(n int) string {
	return fmt.Sprintf("a parent (%d sub-issues); only leaf items run", n)
}

// Build builds the queue for phase from the manifests and the Project's
// fields. Only items whose Phase is phase are considered; done items, and
// closed issues with no manifest or a done one, are left out silently; a
// closed issue whose manifest is not done is skipped as stale. The queue is ordered by Order (unset last), then number.
func Build(_ string, phase string, ms []Manifest, fields map[int]Fields, t Tracker) Result {
	var r Result
	seen := map[int]bool{}
	for _, m := range ms {
		f, on := fields[m.ID]
		if !on || f.Phase != phase {
			continue
		}
		seen[m.ID] = true
		switch {
		case !f.Open && m.Err == "" && m.Stage == "done":
		case !f.Open:
			// A closed issue is done on the tracker: never run, whatever its
			// manifest says. A manifest not at done is stale drift; list it.
			r.Skipped = append(r.Skipped, Skip{m.ID, "closed on the tracker, but its manifest is not done (stale)"})
		case f.SubIssues > 0:
			r.Skipped = append(r.Skipped, Skip{m.ID, parentReason(f.SubIssues)})
		case m.Err != "":
			r.Skipped = append(r.Skipped, Skip{m.ID, "its manifest can't be read: " + m.Err})
		case m.Stage == "done":
		case !loopStages[m.Stage]:
			r.NotRun = append(r.NotRun, Skip{m.ID, "at stage " + m.Stage + " (the loop runs execute and review)"})
		case m.Owner != "":
			r.Skipped = append(r.Skipped, Skip{m.ID, "held by " + m.Owner})
		default:
			if why := blocked(m.BlockedBy, t); why != "" {
				r.Skipped = append(r.Skipped, Skip{m.ID, why})
				continue
			}
			r.Queue = append(r.Queue, Entry{ID: m.ID, Path: m.Path, Stage: m.Stage, Order: f.Order, HasOrder: f.HasOrder})
		}
	}
	for n, f := range fields {
		if f.Phase != phase || seen[n] || !f.Open {
			continue
		}
		if f.SubIssues > 0 {
			r.Skipped = append(r.Skipped, Skip{n, parentReason(f.SubIssues)})
			continue
		}
		r.NotRun = append(r.NotRun, Skip{n, "no manifest (not started)"})
	}
	sort.SliceStable(r.Queue, func(i, j int) bool {
		a, b := r.Queue[i], r.Queue[j]
		if a.HasOrder != b.HasOrder {
			return a.HasOrder
		}
		if a.HasOrder && a.Order != b.Order {
			return a.Order < b.Order
		}
		return a.ID < b.ID
	})
	byID := func(s []Skip) { sort.Slice(s, func(i, j int) bool { return s[i].ID < s[j].ID }) }
	byID(r.Skipped)
	byID(r.NotRun)
	return r
}

// blocked is "" when every blocker is a readable reference to a CLOSED issue.
func blocked(refs []string, t Tracker) string {
	for _, ref := range refs {
		if !refRE.MatchString(ref) {
			return fmt.Sprintf("blocker %q can't be read (not OWNER/REPO#N)", ref)
		}
		st, err := t.IssueState(ref)
		switch {
		case err != nil:
			return fmt.Sprintf("blocker %s can't be read: %v", ref, err)
		case st == "OPEN":
			return "blocked by " + ref
		case st != "CLOSED":
			return fmt.Sprintf("blocker %s can't be read (state %q)", ref, st)
		}
	}
	return ""
}

// Leaf refuses a parent: an issue with sub-issues. A read that fails refuses
// too, so a parent never reads as a leaf. The message names the children,
// those in repo as #N.
func Leaf(repo string, n int, t Tracker) error {
	kids, err := t.SubIssues(repo, n)
	if err != nil {
		return fmt.Errorf("can't tell whether %s#%d is a parent (sub-issues: %w); not run", repo, n, err)
	}
	if len(kids) == 0 {
		return nil
	}
	names := make([]string, 0, len(kids))
	for _, k := range kids {
		if r, num, ok := strings.Cut(k, "#"); ok && strings.EqualFold(r, repo) {
			k = "#" + num
		}
		names = append(names, k)
	}
	return fmt.Errorf("#%d is a parent; run one of its children: %s", n, strings.Join(names, ", "))
}
