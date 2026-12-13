package run

import (
	"fmt"
	"io"
	"strings"
	"time"
)

// Name is the report's file name, <date>-run-phase-<N>.md (D11).
func (r Report) Name() string {
	return fmt.Sprintf("%s-run-phase-%s.md", r.Started.UTC().Format("2006-01-02"), r.Phase)
}

func cell(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, "|", `\|`), "\n", " ") }

// Write renders the report (D11): the items run with their children and
// outcome, the items parked, the items skipped and not run by the loop, and
// why the run stopped. It is stored under FACTORY_REPORTS, never posted.
func (r Report) Write(w io.Writer) error {
	b := &strings.Builder{}
	fmt.Fprintf(b, "---\ntype: report\nschema_version: 1\nphase: %q\ncreated: %q\n---\n\n", "factory run --phase "+r.Phase, r.Started.UTC().Format("2006-01-02"))
	fmt.Fprintf(b, "# factory run, phase %s (%s)\n\n", r.Phase, r.Started.UTC().Format(time.RFC3339))
	fmt.Fprintf(b, "- **Started:** %s · **Ended:** %s · **Agent merge:** %v\n", r.Started.UTC().Format(time.RFC3339), r.Ended.UTC().Format(time.RFC3339), r.AgentMerge)
	fmt.Fprintf(b, "- **Stopped:** %s\n", r.Stop)
	if r.FreshOnly != "" {
		fmt.Fprintf(b, "- **Continuation off (D6 fallback):** %s\n", r.FreshOnly)
	}
	b.WriteString("\n## Items run\n\n")
	if len(r.Items) == 0 {
		b.WriteString("None.\n")
	} else {
		b.WriteString("| Item | Stage at start | Result | Why | Children |\n|---|---|---|---|---|\n")
		for _, o := range r.Items {
			fmt.Fprintf(b, "| #%d | %s | %s | %s | %s |\n", o.Item.ID, o.Item.Stage, o.Result, cell(o.Why), cell(strings.Join(o.Attempts, "; ")))
		}
	}
	b.WriteString("\n## Parked\n\n")
	n := 0
	for _, o := range r.Items {
		if o.Result == "parked" || o.Result == "merged" {
			fmt.Fprintf(b, "- #%d: %s\n", o.Item.ID, o.Why)
			n++
		}
	}
	if n == 0 {
		b.WriteString("None.\n")
	}
	b.WriteString("\n## Skipped\n\n")
	if len(r.Skipped) == 0 {
		b.WriteString("None.\n")
	}
	for _, s := range r.Skipped {
		fmt.Fprintf(b, "- #%d: %s\n", s.ID, s.Reason)
	}
	b.WriteString("\n## Not run by the loop\n\n")
	if len(r.NotRun) == 0 {
		b.WriteString("None.\n")
	}
	for _, s := range r.NotRun {
		fmt.Fprintf(b, "- #%d: %s\n", s.ID, s.Reason)
	}
	b.WriteString("\n## Changelog\n\n| Date | Change |\n|---|---|\n")
	fmt.Fprintf(b, "| %s | Written by factory run at the end of the run. |\n", r.Ended.UTC().Format("2006-01-02"))
	_, err := io.WriteString(w, b.String())
	return err
}
