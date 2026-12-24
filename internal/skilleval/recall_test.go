package skilleval

import (
	"math"
	"strings"
	"testing"
)

// Recall is the share of all expected IDs reported, over every case: 2 of 3
// here, one in one file and one of two in another. Each row would pass or fail
// the other way with a wrong sum, ratio or bar (#84 review 2 N2, #242).
func TestRecallIsTheShareReported(t *testing.T) {
	want := func(got ...[]string) []CaseResult {
		return []CaseResult{
			{Name: "a/case-01.go", Expected: []string{"G-1"}, Got: got[0]},
			{Name: "a/case-02.go", Expected: []string{"G-2", "G-3"}, Got: got[1]},
			{Name: "a/case-03.go", Expected: []string{}, Got: got[2]},
		}
	}
	for name, c := range map[string]struct {
		cases  []CaseResult
		bar    bar
		recall float64
		flags  int
		pass   bool
	}{
		"2 of 3, under the bar":          {want([]string{"G-1"}, []string{"G-2"}, []string{}), bar{0.9, 0}, 2.0 / 3, 0, false},
		"2 of 3, over the bar":           {want([]string{"G-1"}, []string{"G-2"}, []string{}), bar{0.6, 0}, 2.0 / 3, 0, true},
		"3 of 3, at the bar":             {want([]string{"G-1"}, []string{"G-2", "G-3"}, []string{}), bar{1, 0}, 1, 0, true},
		"0 of 3":                         {want([]string{}, []string{}, []string{}), bar{0.1, 0}, 0, 0, false},
		"0 of 3, a bar of 0":             {want([]string{}, []string{}, []string{}), bar{0, 0}, 0, 0, true},
		"a wrong ID isn't a hit":         {want([]string{"G-2"}, []string{"G-2", "G-3"}, []string{}), bar{0.6, 1}, 2.0 / 3, 1, true},
		"one false flag over the bar":    {want([]string{"G-1"}, []string{"G-2", "G-3"}, []string{"G-9"}), bar{0.9, 0}, 1, 1, false},
		"nothing expected, none missed":  {[]CaseResult{{Name: "a/case-01.go", Expected: []string{}, Got: []string{}}}, bar{1, 0}, 1, 0, true},
		"a case with no verdict is lost": {append(want([]string{"G-1"}, []string{"G-2", "G-3"}, []string{}), CaseResult{Name: "a/case-04.go", NoVerdict: "x"}), bar{0, 9}, 1, 0, false},
	} {
		t.Run(name, func(t *testing.T) {
			r := Result{Cases: c.cases}
			r.score(c.bar)
			if math.Abs(r.Recall-c.recall) > 1e-9 || r.FalseFlags != c.flags || r.Pass != c.pass {
				t.Errorf("score = recall %v, false flags %d, pass %v; want %v, %d, %v", r.Recall, r.FalseFlags, r.Pass, c.recall, c.flags, c.pass)
			}
		})
	}
}

// The same number, end to end: an agent that finds 1 of 2 is recorded at
// 0.5, passes a bar of 0.5 and fails one of 0.6.
func TestRunRecordsRecall(t *testing.T) {
	for b, pass := range map[string]bool{"0.5": true, "0.6": false} {
		files := cases()
		files["g-1/case-03.go"] = "package x\n\nfunc Worse() {}\n"
		files["labels"] += "g-1/case-03.go: G-1\n"
		files["bar.txt"] = "recall " + b + "\nfalse-flags 0\n"
		root := skillsRoot(t)
		dir := skill(t, root, "s", files)
		r, out, err := run(t, dir, false, agent)
		if err != nil || r.Pass != pass || r.Recall != 0.5 || !strings.Contains(out, "recall 0.5000 false-flags 0") {
			t.Errorf("bar %s: %+v, %v, want recall 0.5, pass %v\n%s", b, r, err, pass, out)
		}
		if err := Check(root); (err == nil) != pass {
			t.Errorf("bar %s: Check = %v, want pass %v", b, err, pass)
		}
	}
}
