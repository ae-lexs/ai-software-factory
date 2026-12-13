package sessioncheck

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// The continuation case of --attempt inside factory run (factory#141 D4, rule
// 7 b): accepted on the coordinator's record, refused one condition at a time.
const (
	ce1 = "2026-12-13T01:00:00Z" // prompt 1's execute entry
	ce2 = "2026-12-13T02:00:00Z" // prompt 2's, opened by the reopen
	cu  = "uuuu-1111"            // the executor child
	cv  = "vvvv-2222"            // the reviewer child
)

func contPrompt(session, entered, continues string) string {
	s := prompt(session, entered)
	if continues != "" {
		s = strings.Replace(s, "\n## Goal", "**Continues:** `"+continues+"`\n\n## Goal", 1)
	}
	return s
}

func row(ts, stage, text string) string { return "| " + ts + " | " + stage + " | " + text + " |\n" }

// record is a coordinator log between the two entries; each mutation drops
// or changes one part of it.
type record struct {
	execSession, revSession, revOutcome string
	reopen, spec                        bool
	iter                                string
}

func good() record {
	return record{execSession: cu, revSession: cv, revOutcome: "exit:0", reopen: true,
		iter: "k=1 stage=review head=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa predicate=fail failing=[review:open-blocking] blocking=1 kinds=[test-gap] repeated=[] moved=yes streak=0 next=retry"}
}

func (r record) log() string {
	s := "\n## Log\n\n| When (UTC) | Stage | Change |\n|---|---|---|\n"
	if r.execSession != "" {
		s += row("2026-12-13T01:00:05Z", "run (attempt)", "attempt_started=2026-12-13T01:00:05Z stage=execute session="+r.execSession+" soft=x hard=y")
		s += row("2026-12-13T01:30:00Z", "run (attempt)", "attempt_ended=2026-12-13T01:30:00Z outcome=exit:0")
	}
	s += row("2026-12-13T01:31:00Z", "execute → review", "gate")
	if r.revSession != "" {
		s += row("2026-12-13T01:32:00Z", "run (attempt)", "attempt_started=2026-12-13T01:32:00Z stage=review session="+r.revSession+" soft=x hard=y")
		s += row("2026-12-13T01:50:00Z", "run (attempt)", "attempt_ended=2026-12-13T01:50:00Z outcome="+r.revOutcome)
	}
	if r.iter != "" {
		s += row("2026-12-13T01:51:00Z", "run (iteration)", r.iter)
	}
	if r.spec {
		s += row("2026-12-13T01:52:00Z", "review ⟲ spec", "scope")
		s += row("2026-12-13T01:55:00Z", "spec → execute", "back")
	}
	if r.reopen {
		s += row(ce2, "review ⟲ execute", "finding")
	}
	return s
}

func runAttempt(t *testing.T, manifest, p1, p2 string) (int, string, string) {
	t.Helper()
	d := t.TempDir()
	write(t, d+"/manifest.md", manifest)
	write(t, d+"/prompt-execute-1.md", p1)
	write(t, d+"/prompt-execute-2.md", p2)
	var out, errb bytes.Buffer
	code := Run(context.Background(), []string{"--attempt", d + "/manifest.md", cu}, mapEnv{}, &out, &errb)
	return code, out.String(), errb.String()
}

func TestContinuationAccepted(t *testing.T) {
	m := manifestWith(exec(ce1)+"    reopened: x\n", exec(ce2)) + good().log()
	code, out, errs := runAttempt(t, m, prompt(cu, ce1), contPrompt(cu, ce2, "prompt-execute-1"))
	if code != Fresh || !strings.Contains(out, "continuation (prompt-execute-2.md continues prompt-execute-1") {
		t.Fatalf("exit %d out %q err %q", code, out, errs)
	}
}

func TestContinuationRefused(t *testing.T) {
	iterWith := func(repl ...string) string {
		s := good().iter
		for i := 0; i < len(repl); i += 2 {
			s = strings.Replace(s, repl[i], repl[i+1], 1)
		}
		return s
	}
	cases := []struct {
		name      string
		rec       func(*record)
		continues string
		p1Session string
		want      string
	}{
		{"no Continues, a coordinator child", nil, "", cu, "has no Continues field"},
		{"Continues names another prompt", nil, "prompt-execute-7", cu, "the previous prompt is prompt-execute-1"},
		{"the previous prompt ran in another session", nil, "prompt-execute-1", "wwww-3333", "a continuation is the same session"},
		{"no execute row for the executor (trigger iv)", func(r *record) { r.execSession = "wwww-3333" }, "prompt-execute-1", cu, "trigger iv"},
		{"no review row between", func(r *record) { r.revSession = "" }, "prompt-execute-1", cu, "no run (attempt) review row"},
		{"the review ran in the executor's session", func(r *record) { r.revSession = cu }, "prompt-execute-1", cu, "the executor's own session"},
		{"the review was killed", func(r *record) { r.revOutcome = "killed" }, "prompt-execute-1", cu, `"killed", not exit:0`},
		{"the review exited 1", func(r *record) { r.revOutcome = "exit:1" }, "prompt-execute-1", cu, `not exit:0`},
		{"no reopen after the review", func(r *record) { r.reopen = false }, "prompt-execute-1", cu, "no reopen to execute"},
		{"a spec entry between (trigger ii)", func(r *record) { r.spec = true }, "prompt-execute-1", cu, "trigger ii"},
		{"repeated not empty (trigger i)", func(r *record) { r.iter = iterWith("repeated=[]", "repeated=[test-gap]") }, "prompt-execute-1", cu, "(i) an open blocking finding repeats"},
		{"kind other counts as a repeat (D5)", func(r *record) { r.iter = iterWith("kinds=[test-gap]", "kinds=[other]") }, "prompt-execute-1", cu, "kind other"},
		{"moved=no (trigger iii)", func(r *record) { r.iter = iterWith("moved=yes streak=0", "moved=no streak=1") }, "prompt-execute-1", cu, "(iii)"},
		{"no iteration row", func(r *record) { r.iter = "" }, "prompt-execute-1", cu, "no run (iteration) row"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := good()
			if c.rec != nil {
				c.rec(&r)
			}
			m := manifestWith(exec(ce1)+"    reopened: x\n", exec(ce2)) + r.log()
			code, out, errs := runAttempt(t, m, prompt(c.p1Session, ce1), contPrompt(cu, ce2, c.continues))
			if code != NotFresh || !strings.Contains(errs, c.want) {
				t.Fatalf("exit %d out %q err %q (want %q)", code, out, errs, c.want)
			}
		})
	}
}

// A hand session keeps rule 7 (a), #188: same session, no Continues, no
// coordinator row for this session: a continuation, as before.
func TestHandContinuationUnchanged(t *testing.T) {
	r := good()
	r.execSession = "wwww-3333"
	m := manifestWith(exec(ce1)+"    reopened: x\n", exec(ce2)) + r.log()
	code, out, errs := runAttempt(t, m, prompt(cu, ce1), prompt(cu, ce2))
	if code != Fresh || !strings.Contains(out, "#188") {
		t.Fatalf("exit %d out %q err %q", code, out, errs)
	}
}

// Continues on the first prompt, and a log row that can't be read, refuse.
func TestContinuationEdges(t *testing.T) {
	d := t.TempDir()
	write(t, d+"/manifest.md", manifestWith(exec(ce1)))
	write(t, d+"/prompt-execute-1.md", contPrompt(cu, ce1, "prompt-execute-0"))
	var out, errb bytes.Buffer
	if code := Run(context.Background(), []string{"--attempt", d + "/manifest.md", cu}, mapEnv{}, &out, &errb); code != NotFresh || !strings.Contains(errb.String(), "first prompt of execute") {
		t.Fatalf("Continues on the first prompt: exit %d err %q", code, errb.String())
	}
	bad := manifestWith(exec(ce1)+"    reopened: x\n", exec(ce2)) + good().log() + "| 2026-13-99T00:00:00Z | x | y |\n"
	code, _, errs := runAttempt(t, bad, prompt(cu, ce1), contPrompt(cu, ce2, "prompt-execute-1"))
	if code != Usage || !strings.Contains(errs, "log can't be read") {
		t.Fatalf("unreadable row: exit %d err %q", code, errs)
	}
	bad = manifestWith(exec(ce1)+"    reopened: x\n", exec(ce2)) + good().log() + row("2026-12-13T01:59:00Z", "run (attempt)", "attempt_started=garbled")
	code, _, errs = runAttempt(t, bad, prompt(cu, ce1), contPrompt(cu, ce2, "prompt-execute-1"))
	if code != Usage || !strings.Contains(errs, "can't be read") {
		t.Fatalf("unreadable run (attempt) row: exit %d err %q", code, errs)
	}
	code, _, errs = runAttempt(t, manifestWith(exec(ce1)+"    reopened: x\n", exec(ce2))+good().log(), prompt(cu, "not-a-time"), contPrompt(cu, ce2, "prompt-execute-1"))
	if code != NotFresh || !strings.Contains(errs, "not an RFC 3339 time") {
		t.Fatalf("bad Stage entered: exit %d err %q", code, errs)
	}
}

// Review 1 F1: a fresh child inside factory run (the previous prompt ran in
// another session) passes as a fresh attempt, although run-attempt has
// already written the child's own run (attempt) execute row.
func TestFreshChildInsideRun(t *testing.T) {
	r := good()
	r.execSession = "wwww-3333"
	m := manifestWith(exec(ce1)+"    reopened: x\n", exec(ce2)) + r.log() +
		row("2026-12-13T02:00:30Z", "run (attempt)", "attempt_started=2026-12-13T02:00:30Z stage=execute session="+cu+" soft=x hard=y")
	code, out, errs := runAttempt(t, m, prompt("wwww-3333", ce1), prompt(cu, ce2))
	if code != Fresh || !strings.Contains(out, "fresh (previous wwww-3333") {
		t.Fatalf("exit %d out %q err %q", code, out, errs)
	}
}
