package reviewscope

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func gitT(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false", "-c", "init.defaultBranch=main"}, args...)...) //nolint:gosec,noctx // G204: git, a test's own arguments
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func put(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func real(t *testing.T, p string) string {
	t.Helper()
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// --- scope (D5) ---

const goodYAML = "stages:\n  review:\n    scope: [spec, pr-body, diff, head, earlier, checks]\n"

func yamlFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "factory.yaml")
	put(t, p, body)
	return p
}

func TestReadScope(t *testing.T) {
	s, err := ReadScope(yamlFile(t, goodYAML))
	if err != nil || strings.Join(s, ",") != "spec,pr-body,diff,head,earlier,checks" {
		t.Fatalf("%v %v", s, err)
	}
	bad := map[string]string{
		"unknown name":  strings.Replace(goodYAML, "checks]", "checks, notes]", 1),
		"empty":         "stages:\n  review:\n    scope: []\n",
		"missing":       "stages:\n  review:\n    exit: [x]\n",
		"not a list":    "stages:\n  review:\n    scope: spec\n",
		"a name twice":  "stages:\n  review:\n    scope: [spec, spec]\n",
		"a null item":   "stages:\n  review:\n    scope: [spec, ~]\n",
		"a mapping":     "stages:\n  review:\n    scope: [spec, {head: x}]\n",
		"a path":        "stages:\n  review:\n    scope: [spec, /notes]\n",
		"no stages key": "repos:\n",
	}
	for name, body := range bad {
		if _, err := ReadScope(yamlFile(t, body)); err == nil || !strings.Contains(err.Error(), "stages.review.scope") {
			t.Errorf("%s: err %v, want one naming stages.review.scope", name, err)
		}
	}
	if _, err := ReadScope(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Error("absent file: no error")
	}
}

func TestFactoryYAMLScope(t *testing.T) {
	s, err := ReadScope("../../factory.yaml")
	if err != nil || strings.Join(s, ",") != strings.Join(Parts, ",") {
		t.Fatalf("%v %v", s, err)
	}
}

// --- overlay (D3) ---

type overlay struct {
	Permissions struct {
		Allow       []string `json:"allow"`
		Deny        []string `json:"deny"`
		DefaultMode string   `json:"defaultMode"`
	} `json:"permissions"`
}

func TestOverlay(t *testing.T) {
	base := t.TempDir()
	notes, scratch, clone, folder := filepath.Join(base, "notes"), filepath.Join(base, "scratch"), filepath.Join(base, "clone"), filepath.Join(base, "runs", "review-7-1")
	for _, d := range []string{notes, scratch, clone, folder} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	// The notes repo reached through a symlink: both spellings are denied.
	link := filepath.Join(base, "notes-link")
	if err := os.Symlink(notes, link); err != nil {
		t.Fatal(err)
	}
	b, err := Overlay(folder, Roots{Notes: link, Scratch: scratch, Clone: clone})
	if err != nil {
		t.Fatal(err)
	}
	var o overlay
	if err := json.Unmarshal(b, &o); err != nil {
		t.Fatal(err)
	}
	rf := real(t, folder)
	wantAllow := []string{"Read", "Grep", "Glob", "Bash", "Edit(/" + rf + "/out/**)", "Write(/" + rf + "/out/**)"}
	if !slices.Equal(o.Permissions.Allow, wantAllow) {
		t.Errorf("allow %q, want %q", o.Permissions.Allow, wantAllow)
	}
	if o.Permissions.DefaultMode != "dontAsk" {
		t.Errorf("defaultMode %q", o.Permissions.DefaultMode)
	}
	for _, r := range []string{real(t, notes), link, real(t, scratch), real(t, clone)} {
		for _, tool := range []string{"Read", "Edit"} {
			want := tool + "(/" + r + "/**)"
			if !slices.Contains(o.Permissions.Deny, want) {
				t.Errorf("deny lacks %s: %q", want, o.Permissions.Deny)
			}
		}
	}
	for _, d := range o.Permissions.Deny {
		if !strings.HasPrefix(d, "Read(//") && !strings.HasPrefix(d, "Edit(//") {
			t.Errorf("deny rule %q is not an absolute (//) Read or Edit rule", d)
		}
	}
}

func TestOverlayRefusals(t *testing.T) {
	base := t.TempDir()
	notes, scratch, clone := filepath.Join(base, "notes"), filepath.Join(base, "scratch"), filepath.Join(base, "clone")
	for _, d := range []string{notes, scratch, clone, filepath.Join(notes, "runs")} {
		_ = os.MkdirAll(d, 0o750)
	}
	ok := Roots{Notes: notes, Scratch: scratch, Clone: clone}
	cases := map[string]struct {
		folder string
		r      Roots
	}{
		"notes repo unset":           {filepath.Join(base, "f"), Roots{Scratch: scratch, Clone: clone}},
		"scratch unset":              {filepath.Join(base, "f"), Roots{Notes: notes, Clone: clone}},
		"clone unset":                {filepath.Join(base, "f"), Roots{Notes: notes, Scratch: scratch}},
		"a relative root":            {filepath.Join(base, "f"), Roots{Notes: "notes", Scratch: scratch, Clone: clone}},
		"a missing root":             {filepath.Join(base, "f"), Roots{Notes: filepath.Join(base, "nope"), Scratch: scratch, Clone: clone}},
		"folder inside the notes":    {filepath.Join(notes, "runs", "f"), ok},
		"folder holding the scratch": {base, ok},
		"a relative folder":          {"f", ok},
	}
	for name, c := range cases {
		_ = os.MkdirAll(c.folder, 0o750)
		if _, err := Overlay(c.folder, c.r); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// --- build (D2) ---

type fx struct {
	base, repo, work, root, prBody, check, deny, head string
	roots                                             Roots
	t                                                 *testing.T
}

func newFx(t *testing.T) *fx {
	t.Helper()
	base := t.TempDir()
	f := &fx{t: t, base: base, repo: filepath.Join(base, "repo"), work: filepath.Join(base, "notes", "work", "7"), root: filepath.Join(base, "runs")}
	f.roots = Roots{Notes: filepath.Join(base, "notes"), Scratch: filepath.Join(base, "scratch"), Clone: filepath.Join(base, "clone")}
	for _, d := range []string{f.repo, f.work, f.root, f.roots.Scratch, f.roots.Clone} {
		_ = os.MkdirAll(d, 0o750)
	}
	gitT(t, f.repo, "init", "-q")
	put(t, filepath.Join(f.repo, "a.txt"), "base\n")
	gitT(t, f.repo, "add", "-A")
	gitT(t, f.repo, "commit", "-q", "-m", "base")
	gitT(t, f.repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	gitT(t, f.repo, "checkout", "-q", "-b", "feat")
	put(t, filepath.Join(f.repo, "a.txt"), "changed on the branch\n")
	put(t, filepath.Join(f.repo, "docs", "b.md"), "new file\n")
	// Review 1 F1: the PR's own .gitattributes must not shape head/.
	put(t, filepath.Join(f.repo, ".gitattributes"), "hidden.sh export-ignore\nsubst.txt export-subst\n")
	put(t, filepath.Join(f.repo, "hidden.sh"), "echo hidden\n")
	put(t, filepath.Join(f.repo, "subst.txt"), "$Format:%H$\n")
	// Review 1 F2 (b): a symlink in the head is skipped.
	if err := os.Symlink("../notes", filepath.Join(f.repo, "lnk")); err != nil {
		t.Fatal(err)
	}
	gitT(t, f.repo, "add", "-A")
	gitT(t, f.repo, "commit", "-q", "-m", "change")
	f.head = gitT(t, f.repo, "rev-parse", "HEAD")
	put(t, filepath.Join(f.work, "manifest.md"), "---\ntype: manifest\nschema_version: 1\nid: 7\nrepo: o/r\n---\n# m\n")
	put(t, filepath.Join(f.work, "spec.md"), "# spec 7\n")
	put(t, filepath.Join(f.work, "review-1.log"), "VERDICT: FAIL\n")
	put(t, filepath.Join(f.work, "review.md"), "---\ntype: review\n---\n")
	put(t, filepath.Join(f.work, "gate-"+f.head+".log"), "gate-check: PASS "+f.head+"\n")
	put(t, filepath.Join(f.work, "notes-private.md"), "not handed\n")
	// Review 1 F3: an earlier review that is a symlink is skipped.
	if err := os.Symlink(filepath.Join(f.work, "notes-private.md"), filepath.Join(f.work, "review-9.md")); err != nil {
		t.Fatal(err)
	}
	f.prBody = filepath.Join(base, "pr-body.md")
	put(t, f.prBody, "Refs #7\n")
	f.check = filepath.Join(base, "ci.txt")
	put(t, f.check, "merge-checks: 6 passed\n")
	f.deny = filepath.Join(base, "deny-src.txt")
	put(t, f.deny, "private-name\n")
	return f
}

func (f *fx) in() Inputs {
	return Inputs{
		Manifest: filepath.Join(f.work, "manifest.md"), Attempt: 2, Head: f.head, RepoDir: f.repo, Root: f.root,
		PRBody: f.prBody, Checks: []string{f.check}, DenyFile: f.deny, Scope: Parts, Roots: f.roots,
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestBuild(t *testing.T) {
	f := newFx(t)
	dir, err := Build(f.in())
	if err != nil {
		t.Fatal(err)
	}
	if dir != filepath.Join(real(t, f.root), "review-7-2") {
		t.Fatalf("folder %s", dir)
	}
	for p, want := range map[string]string{
		"spec.md":                        "# spec 7\n",
		"pr-body.md":                     "Refs #7\n",
		"head/a.txt":                     "changed on the branch\n",
		"head/docs/b.md":                 "new file\n",
		"head/hidden.sh":                 "echo hidden\n",
		"head/subst.txt":                 "$Format:%H$\n",
		"earlier/review-1.log":           "VERDICT: FAIL\n",
		"earlier/review.md":              "---\ntype: review\n---\n",
		"checks/gate-" + f.head + ".log": "gate-check: PASS " + f.head + "\n",
		"checks/ci.txt":                  "merge-checks: 6 passed\n",
		"deny.txt":                       "private-name\n",
	} {
		if got := read(t, filepath.Join(dir, p)); got != want {
			t.Errorf("%s = %q, want %q", p, got, want)
		}
	}
	diff := read(t, filepath.Join(dir, "diff.patch"))
	if !strings.Contains(diff, "+changed on the branch") || !strings.Contains(diff, "docs/b.md") {
		t.Errorf("diff.patch: %q", diff)
	}
	if _, serr := os.Stat(filepath.Join(dir, "head", ".git")); serr == nil {
		t.Error("head/ holds .git; it must be a plain tree, not a worktree into the clone")
	}
	for _, p := range []string{"head/lnk", "earlier/review-9.md"} {
		if _, serr := os.Lstat(filepath.Join(dir, p)); serr == nil {
			t.Errorf("%s was handed; symlinks are skipped", p)
		}
	}
	if _, serr := os.Stat(filepath.Join(dir, "earlier", "notes-private.md")); serr == nil {
		t.Error("a work-folder file that is not a review was handed")
	}
	ents, err := os.ReadDir(filepath.Join(dir, "out"))
	if err != nil || len(ents) != 0 {
		t.Errorf("out/ %v %v, want an empty folder", ents, err)
	}
	var o overlay
	if err := json.Unmarshal([]byte(read(t, filepath.Join(dir, "overlay.json"))), &o); err != nil || !slices.Contains(o.Permissions.Allow, "Write(/"+dir+"/out/**)") {
		t.Errorf("overlay.json: %+v %v", o, err)
	}
	if _, err := os.Stat(dir + ".partial"); err == nil {
		t.Error("the staging folder was left behind")
	}
}

func TestBuildScopeSubset(t *testing.T) {
	f := newFx(t)
	in := f.in()
	in.Scope, in.PRBody, in.Checks = []string{"spec", "diff"}, "", nil
	dir, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"pr-body.md", "head", "earlier", "checks"} {
		if _, err := os.Stat(filepath.Join(dir, p)); err == nil {
			t.Errorf("%s built though not in scope", p)
		}
	}
	for _, p := range []string{"spec.md", "diff.patch", "deny.txt", "out", "overlay.json"} {
		if _, err := os.Stat(filepath.Join(dir, p)); err != nil {
			t.Errorf("%s missing: %v", p, err)
		}
	}
}

// TestBuildRefusals is the fail-closed table (#140 DoD 6): each refusal
// leaves no review folder behind.
func TestBuildRefusals(t *testing.T) {
	cases := map[string]func(f *fx, in *Inputs){
		"attempt 0":                   func(f *fx, in *Inputs) { in.Attempt = 0 },
		"manifest unreadable":         func(f *fx, in *Inputs) { in.Manifest = filepath.Join(f.base, "nope.md") },
		"manifest without id":         func(f *fx, in *Inputs) { put(f.t, in.Manifest, "---\ntype: manifest\nrepo: o/r\n---\n") },
		"head not 40 hex":             func(f *fx, in *Inputs) { in.Head = "abc" },
		"head not a commit":           func(f *fx, in *Inputs) { in.Head = strings.Repeat("a", 40) },
		"no origin/main":              func(f *fx, in *Inputs) { gitT(f.t, f.repo, "update-ref", "-d", "refs/remotes/origin/main") },
		"spec.md missing":             func(f *fx, in *Inputs) { _ = os.Remove(filepath.Join(f.work, "spec.md")) },
		"pr body missing":             func(f *fx, in *Inputs) { in.PRBody = "" },
		"pr body unreadable":          func(f *fx, in *Inputs) { in.PRBody = filepath.Join(f.base, "nope") },
		"pr body with a bare claim":   func(f *fx, in *Inputs) { put(f.t, in.PRBody, "- Refs #7\n- The tests pass.\n") },
		"pr body that isn't UTF-8":    func(f *fx, in *Inputs) { put(f.t, in.PRBody, "- One \xe9 #7\n") },
		"a check that is a folder":    func(f *fx, in *Inputs) { in.Checks = []string{f.base} },
		"two checks with one name":    func(f *fx, in *Inputs) { in.Checks = []string{f.check, f.check} },
		"a check named like the gate": func(f *fx, in *Inputs) { in.Checks = []string{filepath.Join(f.work, "gate-"+f.head+".log")} },
		"deny file unreadable":        func(f *fx, in *Inputs) { in.DenyFile = filepath.Join(f.base, "nope") },
		"root relative":               func(f *fx, in *Inputs) { in.Root = "runs" },
		"root missing":                func(f *fx, in *Inputs) { in.Root = filepath.Join(f.base, "nope") },
		"root inside the notes repo":  func(f *fx, in *Inputs) { in.Root = f.work },
		"root inside the scratch":     func(f *fx, in *Inputs) { in.Root = f.roots.Scratch },
		"an unknown scope name":       func(f *fx, in *Inputs) { in.Scope = []string{"spec", "notes"} },
		"an empty scope":              func(f *fx, in *Inputs) { in.Scope = nil },
		"--check without checks":      func(f *fx, in *Inputs) { in.Scope = []string{"spec", "diff"} },
		"root holds the denied roots": func(f *fx, in *Inputs) { in.Root = f.base },
		"root inside the clone":       func(f *fx, in *Inputs) { in.Root = f.roots.Clone },
		"deny file a folder":          func(f *fx, in *Inputs) { in.DenyFile = f.base },
		"gate log a folder": func(f *fx, in *Inputs) {
			g := filepath.Join(f.work, "gate-"+f.head+".log")
			_ = os.Remove(g)
			_ = os.Mkdir(g, 0o750)
		},
		"gate log a symlink": func(f *fx, in *Inputs) {
			g := filepath.Join(f.work, "gate-"+f.head+".log")
			_ = os.Remove(g)
			if err := os.Symlink(filepath.Join(f.work, "notes-private.md"), g); err != nil {
				f.t.Fatal(err)
			}
		},
		"the folder exists already":    func(f *fx, in *Inputs) { _ = os.MkdirAll(filepath.Join(f.root, "review-7-2"), 0o750) },
		"a staging folder left behind": func(f *fx, in *Inputs) { _ = os.MkdirAll(filepath.Join(f.root, "review-7-2.partial"), 0o750) },
	}
	for name, prep := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFx(t)
			in := f.in()
			prep(f, &in)
			pre, _ := os.ReadDir(f.root)
			dir, err := Build(in)
			if err == nil {
				t.Fatalf("no error; built %s", dir)
			}
			post, _ := os.ReadDir(f.root)
			if len(post) != len(pre) && name != "a staging folder left behind" {
				// A refusal after staging started leaves only the .partial folder.
				for _, e := range post {
					if e.Name() == "review-7-2" {
						t.Fatalf("a refusal left the review folder: %v", err)
					}
				}
			}
			if _, serr := os.Stat(filepath.Join(f.root, "review-7-2", "overlay.json")); serr == nil {
				t.Fatalf("a refusal left an overlay: %v", err)
			}
			// Every input is checked before staging (review 1 F5): no
			// refusal here leaves a .partial folder it made itself.
			if name != "a staging folder left behind" {
				if _, serr := os.Stat(filepath.Join(f.root, "review-7-2.partial")); serr == nil {
					t.Fatalf("a refusal left a staging folder: %v", err)
				}
			}
		})
	}
}

// The refusal names the claim's line but not its words, which could keep the
// park comment from being posted (review 1 F3), and nothing is written (#294).
func TestABodyWithABareClaimIsRefusedBeforeAnythingIsMade(t *testing.T) {
	f := newFx(t)
	put(t, f.prBody, "- Refs #7\n- The tests pass.\n")
	pre, _ := os.ReadDir(f.root)
	_, err := Build(f.in())
	if err == nil || !strings.Contains(err.Error(), "line 2: ") || strings.Contains(err.Error(), "The tests pass.") {
		t.Errorf("err %v, want one naming line 2, without its text", err)
	}
	if post, _ := os.ReadDir(f.root); len(post) != len(pre) {
		t.Errorf("the refusal wrote something: %v", post)
	}
}

// --- Run ---

type env map[string]string

func (e env) Getenv(k string) string { return e[k] }

func TestRunUsageAndConfig(t *testing.T) {
	f := newFx(t)
	cfg := filepath.Join(f.base, "config")
	put(t, cfg, "FACTORY_REPOS=()\nPUBLIC_ARTIFACT_DENY_FILE=\""+f.deny+"\"\nFACTORY_NOTES_REPO=\""+f.roots.Notes+"\"\nFACTORY_SCRATCH_ROOT=\""+f.roots.Scratch+"\"\n")
	clone := f.roots.Clone
	put(t, filepath.Join(clone, "factory.yaml"), goodYAML)
	home := filepath.Join(f.base, "home")
	settings := filepath.Join(home, ".claude", "settings.json")
	put(t, settings, `{"permissions":{"allow":["Bash(ls)"]}}`)
	e := env{"FACTORY_CONFIG": cfg, "HOME": home}
	args := []string{filepath.Join(f.work, "manifest.md"), "--attempt", "2", "--head", f.head, "--repo-dir", f.repo, "--root", f.root, "--pr-body", f.prBody, "--check", f.check}
	run := func(a []string, en env) (int, string, string) {
		var o, er bytes.Buffer
		code := Run(a, Opts{Clone: clone, Env: en}, &o, &er)
		return code, o.String(), er.String()
	}
	for name, a := range map[string][]string{
		"no arguments":    nil,
		"unknown flag":    append(slices.Clone(args), "--force", "x"),
		"repeated --head": append(slices.Clone(args), "--head", f.head),
		"missing --root":  slices.Delete(slices.Clone(args), 7, 9),
		"--attempt not n": append([]string{args[0], "--attempt", "two"}, args[3:]...),
		"flag, no value":  append(slices.Clone(args), "--check"),
		"two manifests":   append(slices.Clone(args), "x.md"),
	} {
		if code, out, _ := run(a, e); code != 2 || out != "" {
			t.Errorf("%s: exit %d out %q, want 2 and nothing printed", name, code, out)
		}
	}
	valid := map[string]string{"FACTORY_NOTES_REPO": f.roots.Notes, "FACTORY_SCRATCH_ROOT": f.roots.Scratch, "PUBLIC_ARTIFACT_DENY_FILE": f.deny}
	for _, k := range []string{"FACTORY_NOTES_REPO", "FACTORY_SCRATCH_ROOT", "PUBLIC_ARTIFACT_DENY_FILE"} {
		bad := filepath.Join(f.base, "config-"+k)
		var kept []string
		for _, l := range strings.Split(read(t, cfg), "\n") {
			if !strings.HasPrefix(l, k+"=") {
				kept = append(kept, l)
			}
		}
		put(t, bad, strings.Join(kept, "\n"))
		// The caller's environment never fills a key the file leaves out,
		// even with a valid value (review 1 F2 a).
		if code, _, errs := run(args, env{"FACTORY_CONFIG": bad, "HOME": home, k: valid[k]}); code != 3 || !strings.Contains(errs, k+" is not set") {
			t.Errorf("config without %s: exit %d, %q", k, code, errs)
		}
	}
	before := read(t, settings)
	code, out, errs := run(args, e)
	if code != 0 || strings.TrimSpace(out) != filepath.Join(real(t, f.root), "review-7-2") {
		t.Fatalf("exit %d out %q err %q", code, out, errs)
	}
	if read(t, settings) != before {
		t.Error("the user settings changed")
	}
}
