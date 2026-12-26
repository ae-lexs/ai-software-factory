package skilleval

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// taskList is the line of a task.txt that opens its list of rules.
const taskList = "The rules, by their IDs only:"

var ruleID = regexp.MustCompile(`\b(?:G|TF)-[A-Z]+-[0-9]+`)

// idsOnly refuses a task that says anything of a rule but its ID (#254): the
// arm without the skill gets the same task, so a subject there tells it what
// to look for. After taskList comes each rule's ID once, one a line, and
// nothing else; before it, no rule is named.
func idsOnly(task string, rules []string) error {
	before, list, ok := strings.Cut(task, "\n"+taskList+"\n\n")
	if !ok {
		return fmt.Errorf("task.txt has no line %q with an empty line after it", taskList)
	}
	if id := ruleID.FindString(before); id != "" {
		return fmt.Errorf("task.txt names %s before its list", id)
	}
	got := strings.Split(strings.TrimSuffix(list, "\n"), "\n")
	for _, l := range got {
		if !slices.Contains(rules, l) {
			return fmt.Errorf("task.txt's list has the line %q, not a rule's ID alone", l)
		}
	}
	slices.Sort(got)
	if n := len(slices.Compact(slices.Clone(got))); n != len(got) || n != len(rules) {
		return fmt.Errorf("task.txt lists %d IDs, %d of them different, want each of the %d rules once", len(got), n, len(rules))
	}
	return nil
}

func TestIDsOnly(t *testing.T) {
	rules := []string{"G-ERR-1", "G-ERR-2"}
	const intro = "Review one file.\n\n" + taskList + "\n\n"
	for name, c := range map[string]struct {
		task string
		ok   bool
	}{
		"IDs only":                {intro + "G-ERR-1\nG-ERR-2\n", true},
		"a subject":               {intro + "G-ERR-1 where an error is handled\nG-ERR-2\n", false},
		"a subject on its own":    {intro + "G-ERR-1\nwhere an error is handled\nG-ERR-2\n", false},
		"a space after an ID":     {intro + "G-ERR-1 \nG-ERR-2\n", false},
		"two IDs on a line":       {intro + "G-ERR-1 G-ERR-2\n", false},
		"a rule missing":          {intro + "G-ERR-1\n", false},
		"a rule twice":            {intro + "G-ERR-1\nG-ERR-1\nG-ERR-2\n", false},
		"a rule that isn't there": {intro + "G-ERR-1\nG-ERR-2\nG-ERR-3\n", false},
		"text after the list":     {intro + "G-ERR-1\nG-ERR-2\n\nErrors matter most.\n", false},
		"a rule before the list":  {"G-ERR-1 is about errors.\n" + intro + "G-ERR-1\nG-ERR-2\n", false},
		"no list":                 {"Review one file.\n", false},
	} {
		if err := idsOnly(c.task, rules); (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
}
