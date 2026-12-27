package appetite

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type mapEnv map[string]string

func (m mapEnv) Getenv(k string) string { return m[k] }

var now = time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)

// on is a time on 1 March, given as hh:mm.
func on(hhmm string) string { return "2026-03-01T" + hhmm + ":00Z" }

func visit(name, entered, left string) string {
	if left != "null" {
		left = on(left)
	}
	return "  - name: " + name + "\n    entered: " + on(entered) + "\n    left: " + left + "\n"
}

func claim(hhmm string) string   { return "| " + on(hhmm) + " | x | Claimed by session `s`. |\n" }
func release(hhmm string) string { return "| " + on(hhmm) + " | x | Released by session `s`. |\n" }

// text is a manifest: head is the frontmatter's own lines, then stages and rows.
func text(id int, head, stages, rows string) string {
	return fmt.Sprintf("---\nid: %d\ntitle: \"SECRET TITLE\"\nrepo: o/app\nissue: https://github.com/o/app/issues/%d\n%sstages:\n%s---\n\n## Log\n\n| When (UTC) | Stage | Change |\n|---|---|---|\n%s", id, id, head, stages, rows)
}

const closed = "stage: done\nclosed_as: completed\n"

func ok(id int, appetite string, minutes int) string {
	end := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC).Add(time.Duration(minutes) * time.Minute).Format(time.RFC3339)
	return text(id, closed+"appetite: "+appetite+"\n", "  - name: execute\n    entered: "+on("08:00")+"\n    left: "+end+"\n", claim("08:00")+"| "+end+" | x | Released by session `s`. |\n")
}

type world struct {
	t   *testing.T
	dir string
}

func newWorld(t *testing.T, items map[string]string) world {
	t.Helper()
	w := world{t, t.TempDir()}
	for n, body := range items {
		w.write(filepath.Join("work", n, "manifest.md"), body)
	}
	w.write("work/README.md", "not an item\n")
	w.write("config", "FACTORY_REPOS=(\n  \"o/app|"+filepath.Join(w.dir, "work")+"|"+w.dir+"\"\n)\n")
	return w
}

func (w world) write(name, body string) {
	w.t.Helper()
	p := filepath.Join(w.dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		w.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		w.t.Fatal(err)
	}
}

func (w world) run(args ...string) (code int, stdout, stderr string) {
	w.t.Helper()
	var out, errs bytes.Buffer
	code = Run(args, mapEnv{"FACTORY_CONFIG": filepath.Join(w.dir, "config"), "HOME": w.dir}, now, &out, &errs)
	return code, out.String(), errs.String()
}

func (w world) want(code int, args []string, has ...string) {
	w.t.Helper()
	got, out, errs := w.run(args...)
	if got != code {
		w.t.Errorf("exit %d, want %d", got, code)
	}
	for _, h := range has {
		if !strings.Contains(out+errs, h) {
			w.t.Errorf("no %q", h)
		}
	}
	if w.t.Failed() {
		w.t.Fatalf("stdout:\n%s\nstderr:\n%s", out, errs)
	}
}

// Three claims over seven visits: a wait in the backlog, a gap between claims, a
// stage sent back, a claim over two stages, and one still open at the close.
func TestItemByStage(t *testing.T) {
	w := newWorld(t, map[string]string{"7": text(7, closed+"appetite: \"half day\"\npr: https://github.com/o/app/pull/8\n",
		visit("context", "00:00", "10:05")+visit("spec", "10:05", "10:10")+visit("execute", "10:10", "11:00")+
			visit("review", "11:00", "12:30")+"    reopened: \"F1\"\n"+
			visit("execute", "12:30", "13:30")+visit("review", "13:30", "14:00")+visit("verify", "14:00", "14:20"),
		claim("10:00")+release("11:10")+claim("12:20")+"| "+on("13:00")+" | x | Stale claim by `s` (since x) cleared by Alexis. |\n| "+on("13:05")+" | x | Stale claim of session s cleared, a note. |\n"+claim("13:30")+release("14:21"))})
	w.want(0, []string{"item", "o/app#7"},
		"**Appetite:** half day (4 h). **Actual:** 2 h 40 min, 67% of it.",
		"| context | 5 min |", "| spec | 5 min |", "| execute | 1 h 20 min |", "| review | 50 min |", "| verify | 20 min |",
		"From the first claim to the close: 4 h 20 min. Sent back to an earlier stage: 1 time.")
	_, out, _ := w.run("item", filepath.Join(w.dir, "work/7/manifest.md"))
	if !strings.Contains(out, "2 h 40 min") || strings.Contains(out, "SECRET") || strings.Contains(out, w.dir) {
		t.Errorf("by its path, or it shows the manifest's words:\n%s", out)
	}
}

func TestItemShapes(t *testing.T) {
	for name, x := range map[string]struct{ body, want string }{
		"still open":                   {text(7, "stage: execute\nappetite: 1 day\n", visit("execute", "20:00", "null"), claim("22:00")), "**Actual so far:** 2 h 00 min, 25% of it.\n"},
		"no appetite":                  {text(7, closed, visit("execute", "10:00", "11:00"), claim("10:00")), "**Appetite:** none was set. **Actual:** 1 h 00 min."},
		"no claim":                     {text(7, closed+"appetite: 1 day\n", visit("execute", "10:00", "11:00"), ""), "**Actual:** not known, no session's claim is on record."},
		"over":                         {ok(7, "half day", 17*60), "17 h 00 min, 425% of it; more than any appetite."},
		"exactly its size":             {ok(7, "half day", 240), "4 h 00 min, 100% of it."},
		"claimed only after it closed": {text(7, closed+"appetite: 1 day\n", visit("execute", "10:00", "11:00"), claim("12:00")+release("12:10")), "**Actual:** not known"},
		"claimed after it closed":      {text(7, closed+"appetite: 1 day\n", visit("execute", "10:00", "11:00"), claim("10:00")+release("11:00")+claim("12:00")+release("12:10")), "**Actual:** 1 h 00 min,"},
	} {
		t.Run(name, func(t *testing.T) {
			newWorld(t, map[string]string{"7": x.body}).want(0, []string{"item", "o/app#7"}, x.want)
		})
	}
}

// K1: a record of time that can't be trusted is named, never read as zero.
func TestRefusals(t *testing.T) {
	stage := visit("execute", "10:00", "11:00")
	for name, x := range map[string]struct{ body, want string }{
		"empty":                            {"", "is empty"},
		"cut":                              {ok(7, "1 day", 60)[:90], "no closing"},
		"another appetite":                 {ok(7, "3 days", 60), "isn't one of the sizes"},
		"a time that isn't one":            {strings.Replace(ok(7, "1 day", 60), "entered: "+on("08:00"), "entered: soon", 1), "soon"},
		"a stage that isn't one":           {strings.Replace(ok(7, "1 day", 60), "name: execute", "name: build", 1), "isn't one"},
		"closed, a stage open":             {text(7, closed, visit("execute", "10:00", "null"), claim("10:00")), "was never left"},
		"left before entered":              {text(7, closed, visit("execute", "11:00", "10:00"), claim("10:00")), "left before it was entered"},
		"done, not how":                    {text(7, "stage: done\n", stage, claim("10:00")), "how it closed is missing"},
		"no stages":                        {text(7, closed, "", ""), "is missing"},
		"a release with no claim":          {text(7, closed, stage, release("10:30")), "nobody held it"},
		"claimed twice":                    {text(7, closed, stage, claim("10:00")+claim("10:10")), "already held"},
		"released before":                  {text(7, closed, stage, claim("10:30")+release("10:00")), "before it was claimed"},
		"a claim before the last release":  {text(7, closed, stage, claim("10:00")+release("10:40")+claim("10:20")+release("10:50")), "before the last release"},
		"a stage before the last one left": {text(7, closed, visit("execute", "10:00", "12:00")+visit("review", "11:00", "12:00"), claim("10:00")), "before execute was left"},
		"held before the first stage":      {text(7, closed, stage, claim("08:00")), "outside every stage"},
		"held between two stages":          {text(7, closed, visit("execute", "10:00", "10:30")+visit("review", "10:45", "11:00"), claim("10:00")), "outside every stage"},
		"another folder's item":            {ok(9, "1 day", 60), "says o/app#9"},
		"closed as something else":         {strings.Replace(ok(7, "1 day", 60), "closed_as: completed", "closed_as: finished", 1), "isn't a way to close"},
		"a row that can't be read":         {text(7, closed, stage, "| 2026-13-01T10:00:00Z | x | Claimed by session `s`. |\n"), "line"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, map[string]string{"7": x.body, "8": ok(8, "1 day", 60)})
			w.want(1, []string{"item", "o/app#7"}, x.want)
			w.want(1, []string{"report"}, "not counted, o/app#7", x.want, "over 1 closed items", "   1  scored", "can't be measured, not counted: 1.")
		})
	}
}

// Every closed item is in exactly one row.
func TestReport(t *testing.T) {
	unbuilt := func(id int, as string) string {
		return text(id, "stage: done\nclosed_as: "+as+"\nappetite: 1 day\n", visit("context", "10:00", "11:00"), claim("10:00"))
	}
	w := newWorld(t, map[string]string{
		"1": ok(1, "half day", 60), "2": ok(2, "half day", 5*60), "3": ok(3, "1 day", 120), "4": ok(4, "1 day", 6*60),
		"5": ok(5, "2 days", 20*60), "6": ok(6, "half day", 30),
		"10": unbuilt(10, "wont-do"), "11": unbuilt(11, "duplicate"), "12": unbuilt(12, "merged"), "13": unbuilt(13, "wont-do"),
		"14": text(14, closed, visit("execute", "10:00", "11:00"), claim("10:00")),
		"15": text(15, closed+"appetite: 1 day\n", visit("execute", "10:00", "11:00"), ""),
		"16": text(16, "stage: execute\nappetite: 1 day\n", visit("execute", "10:00", "null"), claim("10:00")),
	})
	w.want(0, []string{"report", "O/App"},
		"over 12 closed items", "   6  scored", "   4  not scored: closed without being built (wont-do 2, duplicate 1, merged into another 1)",
		"   1  not scored: no appetite was set  o/app#14", "   1  not scored: no claim is on record  o/app#15", "Open items, not counted: 1. Manifests that can't be measured, not counted: 0.",
		"Within the appetite: 4 of 6 (67%). The right size: 3 of 6 (50%).",
		"| half day (4 h) | 3 | 1 h 00 min | 5 h 00 min | 2 of 3 (67%) | 2 | 1 | 0 | 0 | 1 h 00 min |",
		"| 1 day (8 h) | 2 | 4 h 00 min | 6 h 00 min | 2 of 2 (100%) | 1 | 1 | 0 | 0 |",
		"| 2 days (16 h) | 1 | 20 h 00 min | 20 h 00 min | 0 of 1 (0%) | 0 | 0 | 0 | 1 |",
		"| execute | 6 | 3 h 30 min | 20 h 00 min | 100% |")
	w.want(0, []string{"report", "o/app", "O/APP"}, "over 12 closed items")
	newWorld(t, map[string]string{"16": text(16, "stage: execute\n", visit("execute", "10:00", "null"), "")}).want(0, []string{"report"}, "over 0 closed items")
}

// The size and the time printed beside it agree: both are whole minutes.
func TestSecondsDontChangeTheSize(t *testing.T) {
	body := strings.ReplaceAll(ok(7, "half day", 240), "T12:00:00Z", "T12:00:40Z")
	newWorld(t, map[string]string{"7": body}).want(0, []string{"item", "o/app#7"}, "4 h 00 min, 100% of it.\n")
}

func TestItemInItsOwnFolder(t *testing.T) {
	w := newWorld(t, map[string]string{"7": ok(7, "1 day", 60)})
	t.Chdir(filepath.Join(w.dir, "work/7"))
	w.want(0, []string{"item", "manifest.md"}, "1 h 00 min")
}

func TestUsageAndConfig(t *testing.T) {
	w := newWorld(t, map[string]string{"7": ok(7, "1 day", 60), "8": strings.Replace(ok(8, "1 day", 60), "repo: o/app", "repo: o/other", 1)})
	for _, args := range [][]string{nil, {"item"}, {"item", "7"}, {"item", "o/app#07"}, {"item", "o/app#7", "x"}, {"post", "x"}} {
		w.want(2, args, "usage:")
	}
	w.want(3, []string{"item", "o/none#7"}, "isn't in FACTORY_REPOS")
	w.want(1, []string{"item", "o/app#9"}, "can't be measured")
	w.want(1, []string{"report"}, "o/app#8", "says o/other")
	w.write("config", "FACTORY_REPOS=(\n  \"o/app|"+w.dir+"/gone|"+w.dir+"\"\n)\n")
	w.want(3, []string{"report"}, "can't be read")
	w.write("config", "echo x\n")
	w.want(3, []string{"report"}, "REFUSED")
}

func TestMedianAndP90(t *testing.T) {
	var ds []time.Duration
	for _, x := range []struct{ median, p90 time.Duration }{{1, 1}, {1, 2}, {2, 3}, {2, 4}, {3, 5}, {3, 6}, {4, 7}, {4, 8}, {5, 9}, {5, 9}, {6, 10}} {
		ds = append([]time.Duration{time.Duration(len(ds) + 1)}, ds...)
		if m, p := median(ds), p90(ds); m != x.median || p != x.p90 {
			t.Errorf("of 1 to %d: median %d and p90 %d, want %d and %d", len(ds), m, p, x.median, x.p90)
		}
	}
}
