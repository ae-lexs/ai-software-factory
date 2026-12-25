package skilleval

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// taught is a stub agent that needs the skill: with it in the prompt it finds
// G-1 in the file that breaks it; without it, it reports G-1 for the other one.
var taught = []string{"sh", "-c", `p="$(cat)"
case "$p" in *"Rule G-1: do the thing."*) with=1 ;; *) with=0 ;; esac
case "$p" in *"func Bad"*) bad=1 ;; *) bad=0 ;; esac
if [ "$with" = "$bad" ]; then echo "FINDING: G-1"; else echo "FINDING: none"; fi`}

// A run measures what the skill adds (#249): both arms, and with minus without
// for the catch rate and the false flags, printed and recorded.
func TestRunRecordsWhatTheSkillAdds(t *testing.T) {
	root := skillsRoot(t)
	dir := skill(t, root, "s", cases())
	r, out, err := run(t, dir, false, taught)
	if err != nil || !r.Pass || r.Recall != 1 || r.FalseFlags != 0 {
		t.Fatalf("run: %+v, %v\n%s", r, err, out)
	}
	b, err := os.ReadFile(labelFile(dir, "result.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"\nthe skill adds: catch rate +1.0000, false flags -1\n",
		"\ncase g-1/case-01.go expected none got none pass\n",
		"\ncase g-1/case-02.go expected G-1 got G-1 pass\n",
		"\nwithout case g-1/case-01.go expected none got G-1 fail\n",
		"\nwithout case g-1/case-02.go expected G-1 got none fail\n",
		"\nrecall 1.0000 false-flags 0\n",
		"\nwithout recall 0.0000 false-flags 1\n",
		"\nverdict pass\n",
	} {
		if !strings.Contains(string(b), want) {
			t.Errorf("result.txt lacks %q:\n%s", want, b)
		}
		if !strings.Contains("\n"+out, want) {
			t.Errorf("the output lacks %q:\n%s", want, out)
		}
	}
	if err := Check(root); err != nil {
		t.Errorf("Check: %v", err)
	}
}

// An agent that scores the same without the skill shows that the skill adds
// nothing, and the run still passes: the bar is for the run with the skill.
func TestASkillThatAddsNothingIsSaid(t *testing.T) {
	root := skillsRoot(t)
	dir := skill(t, root, "s", cases())
	r, out, err := run(t, dir, false, agent)
	if err != nil || !r.Pass || !strings.Contains(out, "the skill adds: catch rate +0.0000, false flags +0\n") {
		t.Errorf("run: %+v, %v\n%s", r, err, out)
	}
	if err := Check(root); err != nil {
		t.Errorf("Check: %v", err)
	}
}

// A file with no verdict in the run without the skill leaves the difference
// unknown, so the run fails, as it does with the skill (K1).
func TestNoVerdictWithoutTheSkillFails(t *testing.T) {
	root := skillsRoot(t)
	dir := skill(t, root, "s", cases())
	cmd := []string{"sh", "-c", `p="$(cat)"
case "$p" in *"Rule G-1: do the thing."*) ;; *) echo "Error: rate limited"; exit 0 ;; esac
case "$p" in *"func Bad"*) echo "FINDING: G-1" ;; *) echo "FINDING: none" ;; esac`}
	r, out, err := run(t, dir, false, cmd)
	if err != nil || r.Pass || r.Recall != 1 {
		t.Errorf("run: %+v, %v, want a failed run with recall 1\n%s", r, err, out)
	}
	if err := Check(root); err == nil {
		t.Errorf("Check passes a result whose run without the skill has no verdict\n%s", out)
	}
}

// check works the difference out again from the cases, and needs both arms.
func TestCheckRefusesADifferenceThatDoesntFollow(t *testing.T) {
	for name, edit := range map[string]func(string) string{
		"a better catch rate": func(s string) string {
			return strings.Replace(s, "catch rate +1.0000", "catch rate +2.0000", 1)
		},
		"fewer false flags": func(s string) string {
			return strings.Replace(s, "false flags -1", "false flags -9", 1)
		},
		"no difference line": func(s string) string {
			return strings.Replace(s, "the skill adds: catch rate +1.0000, false flags -1\n", "", 1)
		},
		"a file missing without the skill": func(s string) string {
			return strings.Replace(s, "without case g-1/case-02.go expected G-1 got none fail\n", "", 1)
		},
		"another answer without the skill": func(s string) string {
			return strings.Replace(s, "without case g-1/case-02.go expected G-1 got none fail", "without case g-1/case-02.go expected G-1 got G-1 pass", 1)
		},
		"a pass that isn't one": func(s string) string {
			return strings.Replace(s, "without case g-1/case-02.go expected G-1 got none fail", "without case g-1/case-02.go expected G-1 got none pass", 1)
		},
		"a second, better headline": func(s string) string {
			return strings.Replace(s, "the skill adds:", "the skill adds: catch rate +9.0000, false flags -9\nthe skill adds:", 1)
		},
		"better totals with the skill": func(s string) string {
			return strings.Replace(s, "\nrecall 1.0000 false-flags 0\n", "\nrecall 2.0000 false-flags 0\n", 1)
		},
		"worse totals without the skill": func(s string) string {
			return strings.Replace(s, "without recall 0.0000 false-flags 1", "without recall 0.0000 false-flags 7", 1)
		},
		"a line of its own": func(s string) string {
			return strings.Replace(s, "\nverdict pass\n", "\nverdict pass\nthe skill is excellent\n", 1)
		},
		"only the run with the skill": func(s string) string {
			var keep []string
			for l := range strings.SplitSeq(s, "\n") {
				if !strings.HasPrefix(l, "without ") && !strings.HasPrefix(l, "the skill adds") {
					keep = append(keep, l)
				}
			}
			return strings.Join(keep, "\n")
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := skillsRoot(t)
			dir := skill(t, root, "s", cases())
			if _, out, err := run(t, dir, false, taught); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			p := labelFile(dir, "result.txt")
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			changed := edit(string(b))
			if changed == string(b) {
				t.Fatalf("the edit changes nothing:\n%s", b)
			}
			write(t, p, changed)
			if err := Check(root); err == nil || !strings.Contains(err.Error(), "s: skill-labels/s/result.txt") {
				t.Errorf("Check = %v, want result.txt refused", err)
			}
		})
	}
}

// --jobs agents run at a time (#249 review 1 F6): each of the four waits until
// all four have started, so with fewer at a time none gets past the limit. The
// verdicts come back in the cases' order whichever ends first.
func TestJobsRunAtTheSameTime(t *testing.T) {
	together := []string{"sh", "-c", `cat >"$0/$$"
while [ "$(ls "$0" | wc -l)" -lt 4 ]; do sleep 0.05; done
if grep -q "func Bad" "$0/$$"; then echo "FINDING: G-1"; else sleep 0.3; echo "FINDING: none"; fi`}
	for jobs, want := range map[int]bool{4: true, 1: false} {
		dir := skill(t, skillsRoot(t), "s", cases())
		var out bytes.Buffer
		o := Opts{Agent: append(append([]string{}, together...), t.TempDir()), Wall: walled, Limit: 20 * time.Second, Jobs: jobs}
		if !want {
			o.Limit = 500 * time.Millisecond
		}
		r, err := Run(context.Background(), dir, o, &out)
		if err != nil || r.Pass != want {
			t.Errorf("jobs %d: %+v, %v, want pass %v\n%s", jobs, r, err, want, out.String())
		}
		if err := Check(filepath.Dir(dir)); (err == nil) != want {
			t.Errorf("jobs %d: Check = %v, want pass %v", jobs, err, want)
		}
	}
}
