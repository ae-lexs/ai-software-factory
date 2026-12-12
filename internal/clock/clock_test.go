package clock

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const goodYAML = `stages:
  execute:
    retry_budget: 2
    clock_minutes: 90
    target_minutes: 30
  review:
    clock_minutes: 45
    target_minutes: 15
run:
  item_minutes: 240
  item_target_minutes: 90
  grace_minutes: 3
`

func writeYAML(t *testing.T, s string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "factory.yaml")
	if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadBudgets(t *testing.T) {
	b, err := ReadBudgets(writeYAML(t, goodYAML))
	if err != nil {
		t.Fatal(err)
	}
	if b.Clock["execute"] != 90 || b.Clock["review"] != 45 || b.ItemMinutes != 240 || b.Grace != 3 ||
		b.Target["execute"] != 30 || b.Target["review"] != 15 || b.ItemTarget != 90 || b.RetryBudget != 2 {
		t.Errorf("budgets = %+v", b)
	}
}

// The repo's own factory.yaml ships the D8 values.
func TestRepoBudgets(t *testing.T) {
	b, err := ReadBudgets("../../factory.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if b.Clock["execute"] != 90 || b.Clock["review"] != 45 || b.ItemMinutes != 240 || b.Grace != 3 ||
		b.Target["execute"] != 30 || b.Target["review"] != 15 || b.ItemTarget != 90 {
		t.Errorf("factory.yaml budgets = %+v, want D8's 90/45/240, grace 3, targets 30/15/90", b)
	}
}

func TestBudgetRefusals(t *testing.T) {
	for _, c := range []struct{ name, from, to, want string }{
		{"missing", "    clock_minutes: 90\n", "", "stages.execute.clock_minutes is not set"},
		{"zero", "clock_minutes: 45", "clock_minutes: 0", "stages.review.clock_minutes is 0"},
		{"negative", "grace_minutes: 3", "grace_minutes: -1", "run.grace_minutes is -1"},
		{"string", "item_minutes: 240", `item_minutes: "240"`, "run.item_minutes is 240, not a whole number"},
		{"float", "target_minutes: 30", "target_minutes: 1.5", "stages.execute.target_minutes is 1.5"},
		{"null", "item_target_minutes: 90", "item_target_minutes: ~", "run.item_target_minutes is not set"},
		{"no run block", "run:\n", "runs:\n", "run.item_minutes is not set"},
		{"over a week", "grace_minutes: 3", "grace_minutes: 10081", "run.grace_minutes is 10081, over 10080 (a week)"},
		{"repeated key", "    clock_minutes: 90\n", "    clock_minutes: 90\n    clock_minutes: 10\n", "can't be read"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := ReadBudgets(writeYAML(t, strings.Replace(goodYAML, c.from, c.to, 1)))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want %q", err, c.want)
			}
		})
	}
	if _, err := ReadBudgets(filepath.Join(t.TempDir(), "none.yaml")); err == nil {
		t.Error("a missing factory.yaml was read")
	}
}

func ts(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestCompute(t *testing.T) {
	b := Budgets{Clock: map[string]int{"execute": 90, "review": 45}, ItemMinutes: 240, Grace: 3}
	// Stage-bound: a fresh item.
	d := Compute(b, "execute", ts("2026-12-12T10:00:00Z"), ts("2026-12-12T10:00:00Z"), time.Minute)
	if !d.Soft.Equal(ts("2026-12-12T11:30:00Z")) || !d.Hard.Equal(ts("2026-12-12T11:33:00Z")) || d.ItemBound {
		t.Errorf("stage-bound = %+v", d)
	}
	// Item-bound: the item budget is nearly spent, so soft is the item's end.
	d = Compute(b, "review", ts("2026-12-12T13:50:00Z"), ts("2026-12-12T10:00:00Z"), time.Minute)
	if !d.Soft.Equal(ts("2026-12-12T14:00:00Z")) || !d.ItemBound {
		t.Errorf("item-bound = %+v", d)
	}
	// A target changes nothing: targets are not enforced.
	b.Target = map[string]int{"execute": 1}
	if d2 := Compute(b, "execute", ts("2026-12-12T10:00:00Z"), ts("2026-12-12T10:00:00Z"), time.Minute); !d2.Soft.Equal(ts("2026-12-12T11:30:00Z")) {
		t.Errorf("a target moved the deadline: %+v", d2)
	}
}

const logFixture = "# Work item\n\n| When (UTC) | Stage | Change |\n|---|---|---|\n" +
	"| 2026-12-11T09:00:00Z | execute | Claimed by session `old`. |\n" +
	"| 2026-12-11T09:10:00Z | run (attempt) | attempt_started=2026-12-11T09:10:00Z stage=execute session=a soft=x hard=y |\n" +
	"| 2026-12-11T10:43:00Z | run (attempt) | attempt_ended=2026-12-11T10:43:00Z outcome=killed |\n" +
	"| 2026-12-12T08:00:00Z | execute | Released by session `old`. |\n" +
	"| 2026-12-12T09:00:00Z | execute | Claimed by session `new`. |\n" +
	"| 2026-12-12T09:05:00Z | run (attempt) | attempt_started=2026-12-12T09:05:00Z stage=execute session=b soft=x hard=y |\n" +
	"| 2026-12-12T09:30:00Z | run (attempt) | attempt_started=2026-12-12T09:30:00Z stage=review session=c soft=x hard=y |\n"

func TestRowsAndItemStart(t *testing.T) {
	rows, err := Rows([]byte(logFixture))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 7 {
		t.Fatalf("%d rows, want 7", len(rows))
	}
	// D3: the item clock starts at the first claim in this run, not ever.
	got, err := ItemStarted(rows, ts("2026-12-12T08:30:00Z"))
	if err != nil || !got.Equal(ts("2026-12-12T09:00:00Z")) {
		t.Errorf("ItemStarted = %v, %v", got, err)
	}
	if _, err := ItemStarted(rows, ts("2026-12-12T10:00:00Z")); err == nil {
		t.Error("no claim after the run's start, but an item start was found")
	}
	// D8: a killed attempt counts; attempts are counted across every run.
	if n := Attempts(rows, "execute"); n != 2 {
		t.Errorf("execute attempts = %d, want 2", n)
	}
	if n := Attempts(rows, "review"); n != 1 {
		t.Errorf("review attempts = %d, want 1", n)
	}
	if _, err := Rows([]byte("| 2026-12-12T09:00:00Z | broken\n")); err == nil {
		t.Error("a broken row was skipped")
	}
}

func TestOverride(t *testing.T) {
	m := []byte("---\nid: 1\n---\nOverride: execute attempt 3, Alexis 2026-12-12, https://example.invalid/x\n")
	if !HasOverride(m, 3) || HasOverride(m, 4) {
		t.Error("override line misread")
	}
}

const (
	home = "/snap/shot"
	man  = "/notes/AI Software Factory/work/138/manifest.md"
)

func payload(tool, cmd string) string {
	return `{"tool_name":"` + tool + `","tool_input":{"command":` + quoteJSON(cmd) + `}}`
}

func quoteJSON(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\n':
			b.WriteString(`\n`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

var dl = "2026-12-12T12:00:00Z"

func hook(t *testing.T, now string, in string, args ...string) (int, string) {
	t.Helper()
	if args == nil {
		args = []string{"--deadline", dl, "--manifest", man, "--factory-home", home}
	}
	var e bytes.Buffer
	code := Hook(args, strings.NewReader(in), ts(now), &e)
	if code != 0 && code != 2 {
		t.Fatalf("exit %d: the hook must exit 0 or 2 only", code)
	}
	return code, e.String()
}

const (
	ckpt = home + "/scripts/checkpoint.sh '" + man + "' 'red committed; next: green'"
	rel  = home + "/scripts/claim.sh release '" + man + "'"
)

func TestHook(t *testing.T) {
	before, after := "2026-12-12T11:59:59Z", "2026-12-12T12:00:00Z"
	// Before the deadline: every call, every tool, passes silently.
	for _, tool := range []string{"Bash", "Edit", "Read", "Write"} {
		if code, e := hook(t, before, payload(tool, "ls")); code != 0 || e != "" {
			t.Errorf("before, %s: exit %d %q", tool, code, e)
		}
	}
	// At or after it: denied, naming the deadline.
	for _, tool := range []string{"Bash", "Edit", "Read", "Write"} {
		code, e := hook(t, after, payload(tool, "ls"))
		if code != 2 || !strings.Contains(e, dl) {
			t.Errorf("after, %s: exit %d %q", tool, code, e)
		}
	}
	// The two exact forms pass after it (D2).
	for _, c := range []string{ckpt, rel} {
		if code, e := hook(t, after, payload("Bash", c)); code != 0 {
			t.Errorf("allowed form %q denied: %s", c, e)
		}
	}
	// Each D2 deny case.
	for name, c := range map[string]string{
		"trailing ;":          rel + "; rm -rf x",
		"&&":                  rel + " && ls",
		"$(…) in the text":    home + "/scripts/checkpoint.sh '" + man + "' '$(ls)'x'",
		"newline":             rel + "\nls",
		"newline in the text": home + "/scripts/checkpoint.sh '" + man + "' 'a\nb'",
		"other manifest":      home + "/scripts/claim.sh release /other/manifest.md",
		"other factory home":  "/other/scripts/claim.sh release '" + man + "'",
		"quote in the text":   home + "/scripts/checkpoint.sh '" + man + "' 'it'\\''s'",
		"empty text":          home + "/scripts/checkpoint.sh '" + man + "' ''",
		"claim, not release":  home + "/scripts/claim.sh claim '" + man + "'",
		"bare spaced path":    home + "/scripts/claim.sh release " + man,
		"leading space":       " " + rel,
	} {
		if code, _ := hook(t, after, payload("Bash", c)); code != 2 {
			t.Errorf("%s: %q allowed", name, c)
		}
	}
	if code, _ := hook(t, after, payload("Edit", rel)); code != 2 {
		t.Error("a non-Bash tool with an allowed command passed")
	}
}

// Fail closed: every refusal is exit 2, before or after the deadline.
func TestHookFailsClosed(t *testing.T) {
	before := "2026-12-12T11:00:00Z"
	good := payload("Bash", "ls")
	for name, c := range map[string]struct {
		args []string
		in   string
	}{
		"no --deadline":      {[]string{"--manifest", man, "--factory-home", home}, good},
		"unparseable":        {[]string{"--deadline", "noon", "--manifest", man, "--factory-home", home}, good},
		"not UTC":            {[]string{"--deadline", "2026-12-12T12:00:00+01:00", "--manifest", man, "--factory-home", home}, good},
		"empty deadline":     {[]string{"--deadline", "", "--manifest", man, "--factory-home", home}, good},
		"unknown flag":       {[]string{"--deadline", dl, "--manifest", man, "--factory-home", home, "--x", "y"}, good},
		"repeated flag":      {[]string{"--deadline", dl, "--deadline", dl, "--manifest", man, "--factory-home", home}, good},
		"flag with no value": {[]string{"--deadline", dl, "--manifest", man, "--factory-home"}, good},
		"empty input":        {nil, ""},
		"not JSON":           {nil, "ls"},
		"tool_input a list":  {nil, `{"tool_name":"Bash","tool_input":[]}`},
	} {
		if code, _ := hook(t, before, c.in, c.args...); code != 2 {
			t.Errorf("%s: exit %d, want 2", name, code)
		}
	}
}

// F6 (review 1): a legacy date-only row is not a log row of the clock's;
// it is skipped, not refused.
func TestLegacyDateRowSkipped(t *testing.T) {
	rows, err := Rows([]byte("| 2026-11-29 | Created from the backlog. |\n| 2026-12-12T10:00:00Z | execute | Claimed by session `a`. |\n"))
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows %v, err %v; want one row, the legacy one skipped", rows, err)
	}
}

// F4 (review 1): the deny message names both allowed commands exactly.
func TestDenyNamesExactForms(t *testing.T) {
	var e strings.Builder
	in := `{"tool_name":"Bash","tool_input":{"command":"ls"}}`
	code := Hook([]string{"--deadline", "2026-12-12T10:00:00Z", "--manifest", "/w/m.md", "--factory-home", "/h"}, strings.NewReader(in), time.Date(2026, 12, 12, 11, 0, 0, 0, time.UTC), &e)
	if code != 2 || !strings.Contains(e.String(), "/h/scripts/claim.sh release /w/m.md") || !strings.Contains(e.String(), "/h/scripts/checkpoint.sh /w/m.md '<text>'") {
		t.Errorf("exit %d, message %q", code, e.String())
	}
}
