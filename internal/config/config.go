// Package config is `factory config`: the factory's local config (where this
// machine keeps work items and clones), read as data through internal/shconfig.
// It keeps scripts/factory-config.sh's contract (ADR-001 D2): the same
// subcommands, the same output byte for byte for every config it accepts
// (printable ASCII values only; factory#134 review attempt 2 F1), and the exit codes
// 0 ok, 1 repo not configured, 2 usage or no config, 3 config present but refused.
package config

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ae-lexs/ai-software-factory/internal/shconfig"
)

// Exit codes (ADR-001 D2; factory#114 D4).
const (
	OK            = 0
	NotConfigured = 1
	Usage         = 2
	Refused       = 3
)

// The scalar keys, in `env`'s output order (factory#114 D7 appends FACTORY_HOME;
// factory#178 adds FACTORY_AGENT_ACCOUNT and factory#172 FACTORY_COMMIT_IDENTITIES
// and factory#296 FACTORY_AGENT_GH_CONFIG_DIR before it, so FACTORY_HOME stays last).
var scalars = []string{
	"PUBLIC_ARTIFACT_DENY_FILE", "FACTORY_PROMPTS", "FACTORY_REPORTS", "FACTORY_NOTES_REPO",
	"FACTORY_TRACKER_BUDGET", "FACTORY_SCRATCH_ROOT", "FACTORY_PROJECTS_ROOT", "FACTORY_DELETE_ROOTS", "FACTORY_AGENT_ACCOUNT", "FACTORY_AGENT_GH_CONFIG_DIR", "FACTORY_COMMIT_IDENTITIES", "FACTORY_HOME",
}

const reposKey = "FACTORY_REPOS"

func rules() shconfig.Rules {
	r := shconfig.Rules{Known: map[string]bool{reposKey: true}, Arrays: map[string]bool{reposKey: true}}
	for _, k := range scalars {
		r.Known[k] = true
	}
	return r
}

// Repo is one FACTORY_REPOS entry.
type Repo struct{ Name, Root, Clone string }

// Config is the read config.
type Config struct {
	Path   string
	Values map[string]string
	// File is the scalar keys the file itself sets, without what Load fills
	// from the environment.
	File     map[string]string
	Repos    []Repo
	ReposSet bool
}

// Env is the process environment the config is read under.
type Env interface{ Getenv(string) string }

// Path is the config's location: FACTORY_CONFIG, else
// ${XDG_CONFIG_HOME:-$HOME/.config}/ai-software-factory/config.
func Path(env Env) string {
	if p := env.Getenv("FACTORY_CONFIG"); p != "" {
		return p
	}
	base := env.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		base = env.Getenv("HOME") + "/.config"
	}
	return base + "/ai-software-factory/config"
}

// Error carries an exit code and the message for stderr.
type Error struct {
	Code int
	Msg  string
}

func (e *Error) Error() string { return e.Msg }

func refused(path, why string) *Error {
	return &Error{Refused, fmt.Sprintf("factory-config: REFUSED %s%s (the config is read as data; docs/ADOPTING.md §9)", path, why)}
}

var entryRE = regexp.MustCompile(`^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)\|(/[^|]*)\|(/[^|]*)$`)

// Load reads the config at path. Keys the config leaves out are filled from
// env (factory#114 D6).
func Load(path string, env Env) (*Config, error) {
	fi, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, &Error{Usage, fmt.Sprintf("factory-config: no local config at %s (see docs/ADOPTING.md §6)", path)}
	}
	// Only "not there" is exit 2, which callers tolerate as "not set up here".
	// A config that exists but can't be read is refused (K1).
	if err != nil {
		return nil, refused(path, ": can't be read: "+err.Error())
	}
	if !fi.Mode().IsRegular() {
		return nil, refused(path, ": not a regular file")
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, refused(path, ": can't be read: "+err.Error())
	}
	as, err := shconfig.Parse(path, src, rules())
	if err != nil {
		var e *shconfig.Error
		if errors.As(err, &e) {
			return nil, refused(path, fmt.Sprintf(":%d: %s", e.Line, e.Msg))
		}
		return nil, refused(path, ": "+err.Error())
	}
	c := &Config{Path: path, Values: map[string]string{}, File: map[string]string{}}
	for _, k := range scalars {
		c.Values[k] = env.Getenv(k)
	}
	for _, a := range as {
		if !a.IsArray {
			c.Values[a.Key], c.File[a.Key] = a.Value, a.Value
			continue
		}
		c.ReposSet = true
		for i, e := range a.Array {
			m := entryRE.FindStringSubmatch(e)
			if m == nil || strings.ContainsAny(e, "\"$`\\") || shconfig.HasControl(e) {
				return nil, refused(path, fmt.Sprintf(":%d: a FACTORY_REPOS entry must be \"owner/repo|<absolute path>|<absolute path>\", with no \", $, backtick, backslash or control character (a tab included)", a.Lines[i]))
			}
			c.Repos = append(c.Repos, Repo{m[1], m[2], m[3]})
		}
	}
	// A value filled from the environment passes the same control-character
	// rule as one in the file: env prints it for callers to eval, and the
	// deletion guard and the sandbox make it a root (factory#134 review attempt 1 F1).
	for _, k := range scalars {
		v := c.Values[k]
		// Only printable ASCII, as in the file (factory#134 review attempt 2
		// F1), checked first so every refusal names the character and its
		// position, a control character and invalid UTF-8 included (review
		// attempt 3 F1). The position counts characters from 1; every one
		// before it is ASCII, so it is the byte offset plus one.
		if off, r, bad := shconfig.NonPrintable(v); bad {
			return nil, refused(path, fmt.Sprintf(": the value of %s from the environment holds a character outside printable ASCII at character %d (%s); a value holds only printable ASCII (0x20-0x7E)", k, off+1, shconfig.Describe(v, off, r)))
		}
		if shconfig.HasControl(v) {
			return nil, refused(path, fmt.Sprintf(": the value of %s from the environment holds a control character (a newline included)", k))
		}
	}
	return c, nil
}

func (c *Config) needRepos() error {
	if !c.ReposSet {
		return &Error{Refused, fmt.Sprintf("factory-config: REFUSED %s: no FACTORY_REPOS line (FACTORY_REPOS=() means no repos)", c.Path)}
	}
	return nil
}

var locateRE = regexp.MustCompile(`^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#([0-9]+)$`)

// Run runs one subcommand and returns its exit code.
func Run(args []string, env Env, stdout, stderr io.Writer) int {
	sub := ""
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "locate", "roots", "clones", "env", "delete-roots", "agent-identity":
	case "-h", "--help", "help":
		_, _ = io.WriteString(stdout, Help)
		return OK
	default:
		fmt.Fprintln(stderr, "usage: factory-config.sh locate OWNER/REPO#N | roots | clones | delete-roots | agent-identity | env")
		return Usage
	}
	var item []string // locate's OWNER/REPO and N
	if sub == "locate" && len(args) > 1 {
		item = locateRE.FindStringSubmatch(args[1])
	}
	if sub == "locate" && item == nil {
		// The shell reader read the config first; a missing config still wins (exit 2 either way).
		if _, err := Load(Path(env), env); err != nil {
			return fail(stderr, err)
		}
		fmt.Fprintln(stderr, "usage: factory-config.sh locate OWNER/REPO#N")
		return Usage
	}
	c, err := Load(Path(env), env)
	if err != nil {
		return fail(stderr, err)
	}
	switch sub {
	case "locate":
		if err := c.needRepos(); err != nil {
			return fail(stderr, err)
		}
		for _, r := range c.Repos {
			if strings.EqualFold(r.Name, item[1]) {
				fmt.Fprintf(stdout, "repo=%s\nnumber=%s\nwork_dir=%s\nmanifest=%s\nclone=%s\n",
					Quote(r.Name), Quote(item[2]), Quote(r.Root+"/"+item[2]), Quote(r.Root+"/"+item[2]+"/manifest.md"), Quote(r.Clone))
				return OK
			}
		}
		fmt.Fprintf(stderr, "factory-config: %s is not in FACTORY_REPOS (%s)\n", item[1], c.Path)
		return NotConfigured
	case "roots", "clones":
		if err := c.needRepos(); err != nil {
			return fail(stderr, err)
		}
		for _, r := range c.Repos {
			if sub == "roots" {
				fmt.Fprintln(stdout, r.Root)
			} else {
				fmt.Fprintln(stdout, r.Clone)
			}
		}
	case "env":
		for _, k := range scalars {
			fmt.Fprintf(stdout, "%s=%s\n", k, Quote(c.Values[k]))
		}
	case "agent-identity":
		name, email, err := c.AgentIdentity()
		if err != nil {
			return fail(stderr, err)
		}
		// Both are GitHub's own character sets: nothing to quote.
		fmt.Fprintf(stdout, "name=%s\nemail=%s\n", name, email)
	case "delete-roots":
		out, err := DeleteRoots(c.Values["FACTORY_DELETE_ROOTS"], env.Getenv("HOME"), c.Path)
		if err != nil {
			return fail(stderr, err)
		}
		for _, r := range out {
			fmt.Fprintln(stdout, r)
		}
	}
	return OK
}

var loginRE = regexp.MustCompile(`^[A-Za-z0-9](?:-?[A-Za-z0-9])*$`)

// IsLogin reports whether s has the shape of a GitHub login.
func IsLogin(s string) bool { return loginRE.MatchString(s) }

// AgentIdentity is what the factory's agents commit as (factory#222): the login
// FACTORY_AGENT_ACCOUNT, and that login's GitHub noreply address, which
// FACTORY_COMMIT_IDENTITIES must list exactly once. That list also holds the
// people who push from this machine, so no other address in it is taken as the
// agent's, and a refusal prints none of them. Both keys are read from the file
// alone: an environment that sets them doesn't choose who agents commit as.
func (c *Config) AgentIdentity() (name, email string, err error) {
	ref := func(format string, a ...any) error {
		return &Error{Refused, fmt.Sprintf("factory-config: REFUSED %s: no identity for the agent account: ", c.Path) + fmt.Sprintf(format, a...)}
	}
	name = c.File["FACTORY_AGENT_ACCOUNT"]
	if name == "" {
		return "", "", ref("FACTORY_AGENT_ACCOUNT is unset or empty in the file")
	}
	if !loginRE.MatchString(name) {
		return "", "", ref("FACTORY_AGENT_ACCOUNT is %q, not a GitHub login", name)
	}
	want := regexp.MustCompile(`(?i)^(?:[0-9]+\+)?` + name + `@users\.noreply\.github\.com$`)
	n := 0
	for _, a := range strings.Fields(c.File["FACTORY_COMMIT_IDENTITIES"]) {
		if want.MatchString(a) {
			email = a
			n++
		}
	}
	switch n {
	case 1:
		return name, email, nil
	case 0:
		return "", "", ref("FACTORY_COMMIT_IDENTITIES lists no noreply address of %s; add <id>+%s@users.noreply.github.com", name, name)
	}
	return "", "", ref("FACTORY_COMMIT_IDENTITIES lists %d noreply addresses of %s; keep one", n, name)
}

// AgentGHConfigDir is the gh config folder of the agent account (factory#296),
// FACTORY_AGENT_GH_CONFIG_DIR: what a child gets as GH_CONFIG_DIR. It is read
// from the file alone, so the caller's environment never chooses whose GitHub
// account a child acts as, and it must be a folder that exists: gh reads a
// missing one as nobody logged in.
func (c *Config) AgentGHConfigDir() (string, error) {
	ref := func(format string, a ...any) error {
		return &Error{Refused, fmt.Sprintf("factory-config: REFUSED %s: no gh config folder for the agent account: ", c.Path) + fmt.Sprintf(format, a...)}
	}
	d := c.File["FACTORY_AGENT_GH_CONFIG_DIR"]
	if d == "" {
		return "", ref("FACTORY_AGENT_GH_CONFIG_DIR is unset or empty in the file")
	}
	if !filepath.IsAbs(d) {
		return "", ref("FACTORY_AGENT_GH_CONFIG_DIR is %q, not an absolute path", d)
	}
	fi, err := os.Stat(d)
	if err != nil {
		return "", ref("FACTORY_AGENT_GH_CONFIG_DIR can't be read: %v", err)
	}
	if !fi.IsDir() {
		return "", ref("FACTORY_AGENT_GH_CONFIG_DIR is %s, not a folder", d)
	}
	return d, nil
}

// IsHelp reports whether args ask for the help text, which needs no config
// and no pin check.
func IsHelp(args []string) bool {
	return len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help")
}

// Help is `factory config --help`: the contract scripts/factory-config.sh
// documented in its header before factory#134.
const Help = `factory config (scripts/factory-config.sh): where this machine keeps work items
and clones. Nothing here is committed. The factory repo names no operator path;
every location comes from the local config file:
  ${FACTORY_CONFIG:-${XDG_CONFIG_HOME:-$HOME/.config}/ai-software-factory/config}
a file in shell assignment syntax, read as data and never run: only plain
assignments of literal values and comments (no command, expansion, $(...),
backtick, unquoted ~ or single quote; a ~ inside double quotes is a literal
character); FACTORY_REPOS is the only array; an unknown or repeated key, or a
control character (a newline included) in a value or an entry, is refused
(exit 3). A value or an entry holds only printable ASCII (0x20-0x7E): any
other character, all non-ASCII included, is refused (exit 3, naming its line
and column). Invalid UTF-8, and a control character other than tab or
newline, are refused on any line, comments included (exit 3, naming the line
and column); otherwise a comment may hold any character except a newline,
which ends it. A key the config leaves out is filled from the environment, under
the same rules (exit 3 naming the key and the character's position). env and
locate print values byte-identical to bash 5's printf %q (a leading ~ as \~);
that holds over the accepted set, printable ASCII.
Keys (example: docs/ADOPTING.md §6):
  FACTORY_REPOS=( "owner/repo|<work root>|<clone>" ... )  one entry per repo;
      a work item's manifest is <work root>/<issue number>/manifest.md
  PUBLIC_ARTIFACT_DENY_FILE=<file>    private-name patterns (required by the
      public-artifact check)
  FACTORY_PROMPTS=<dir>               optional: where compiled prompts are stored
  FACTORY_REPORTS=<dir>               optional: where phase reports are stored
  FACTORY_NOTES_REPO=<dir>            optional: the notes repo that holds the work
      roots; make install-notes-hook links the artifact hook into it
  FACTORY_TRACKER_BUDGET=<points>     optional: GraphQL points a session may spend per
      hour through scripts/tracker-gh.sh (default 1000)
  FACTORY_SCRATCH_ROOT=<dir>          the deletion guard (hooks/claude-delete-guard): the
      folder holding agents' scratch dirs, <root>/<project>/<session id>/
  FACTORY_PROJECTS_ROOT=<dir>         the deletion guard: the folder holding the operator's
      projects (never home itself, nor an ancestor of it)
  FACTORY_DELETE_ROOTS=<dir>:<dir>    the deletion guard: extra allowed folders; each an
      absolute path, never ~, $HOME or another variable, .., /, home or a parent of home
      (read them through delete-roots, which checks them; factory#130)
  FACTORY_AGENT_ACCOUNT=<login>       the gh account agents work as; factory preflight
      (scripts/preflight.sh) refuses another one (factory#178)
  FACTORY_AGENT_GH_CONFIG_DIR=<dir>   the gh config folder where that login is logged
      in: every run-attempt child's GH_CONFIG_DIR. From the file only, never the
      environment; without it factory run and run-attempt refuse (factory#296)
  FACTORY_COMMIT_IDENTITIES="<email> <email>"  the author and committer emails
      .githooks/pre-push lets through; unset or empty refuses every push (factory#172).
      It lists everyone who may push from this machine. The agent account's own
      address in it, <id>+<login>@users.noreply.github.com, is what agents commit
      as (agent-identity, factory#222)
  FACTORY_HOME=<dir>                  the factory clone (printed by env); factory
      preflight refuses a clone other than its own (factory#178)

Usage:
  factory-config.sh locate OWNER/REPO#N   -> repo, number, work_dir, manifest, clone
                                             (KEY=VALUE lines, shell-quoted:
                                             eval "$(... locate ...)")
  factory-config.sh roots                 -> every work root, one per line
  factory-config.sh clones                -> every clone, one per line
  factory-config.sh delete-roots          -> every FACTORY_DELETE_ROOTS entry, checked,
                                             one per line (exit 3 naming a refused entry)
  factory-config.sh agent-identity        -> name=<login> and email=<address>, what the
                                             factory's agents commit as (factory#222):
                                             FACTORY_AGENT_ACCOUNT, and the one address of
                                             FACTORY_COMMIT_IDENTITIES that is that login's
                                             GitHub noreply address, with or without its
                                             <id>+; both keys from the file, never the
                                             environment; exit 3 when there is none, or several
  factory-config.sh env                   -> every key above but FACTORY_REPOS, shell-quoted
Exit 0: ok. Exit 1: the repo is not configured (locate). Exit 2: usage, or no
config at the path. Exit 3: the config is present but refused (a directory or
other non-regular file included), or, through the wrapper, the clone's pin
(factory.yaml tooling.factory.version) differs from this binary's or can't be
read. Exit 127: the wrapper found no bin/factory (run make install).

The wrapper finds the binary relative to the factory clone, bin/factory as
built by make install, never by PATH; it resolves its own real path first, so a
symlink to it or bash factory-config.sh from scripts/ still finds the clone
(factory#134 Q2, Q3; ADR-001 v1.1).
`

func fail(stderr io.Writer, err error) int {
	var e *Error
	if errors.As(err, &e) {
		fmt.Fprintln(stderr, e.Msg)
		return e.Code
	}
	fmt.Fprintln(stderr, "factory-config: "+err.Error())
	return Refused
}

// Quote is bash 5's `printf %q`, byte for byte, over the values the reader
// accepts, which are printable ASCII (0x20-0x7E) only (factory#134 review
// attempt 2 F1; pinned against bash 5 in tests over a corpus, and by a
// property test that generates values across all of Unicode and wants each
// refused with exit 3 or quoted as bash 5 does): two single quotes for the empty string;
// otherwise a backslash before each character bash escapes, before a # that
// starts the string, and before a ~ at the start or after : or =, so a caller
// that evals the output never turns it into home. bash 3.2 leaves that ~
// unescaped; bash 5 is the reference. Outside the accepted set Quote is not
// promised to match bash: it writes $'...' (ANSI-C quoting) for a control
// character or invalid UTF-8, and other non-ASCII as itself, where bash quotes
// a character it counts non-printable (U+2028, a noncharacter, a tag or an
// unassigned code point) as $'\ooo'.
func Quote(s string) string {
	if s == "" {
		return "''"
	}
	if shconfig.HasControl(s) {
		return ansiC(s)
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if strings.IndexByte(" !\"$&'()*,;<>?[\\]^`{|}", c) >= 0 || (c == '#' && i == 0) ||
			(c == '~' && (i == 0 || s[i-1] == ':' || s[i-1] == '=')) {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	return b.String()
}

// ansiC is bash's ansic_quote: $'...' with \E, \a, \b, \f, \n, \r, \t, \v,
// \\ and \', a printable character as itself, and any other byte (a control
// character, a byte of an invalid or non-printable UTF-8 sequence) as \ooo.
func ansiC(s string) string {
	esc := map[byte]byte{0x1b: 'E', '\a': 'a', '\b': 'b', '\f': 'f', '\n': 'n', '\r': 'r', '\t': 't', '\v': 'v', '\\': '\\', '\'': '\''}
	var b strings.Builder
	b.WriteString("$'")
	for i := 0; i < len(s); {
		c := s[i]
		if e, ok := esc[c]; ok {
			b.WriteByte('\\')
			b.WriteByte(e)
			i++
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		if (r == utf8.RuneError && n == 1) || unicode.IsControl(r) {
			fmt.Fprintf(&b, "\\%03o", c)
			i++
			continue
		}
		b.WriteString(s[i : i+n])
		i += n
	}
	b.WriteByte('\'')
	return b.String()
}

// DeleteRoots checks every FACTORY_DELETE_ROOTS entry (factory#130): each is a
// literal absolute path, never ~, $, a top-level dot folder, a .. component,
// /, home or a parent of home (by string and, for paths that exist, by inode
// along home's chain of parents, the macOS /System/Volumes/Data firmlink
// included). Nothing is returned unless every entry passes.
func DeleteRoots(value, home, cfg string) ([]string, error) {
	ref := func(r, why string) error {
		return &Error{Refused, fmt.Sprintf("factory-config: the FACTORY_DELETE_ROOTS entry '%s' %s; refused. Write each entry as a literal absolute path (%s)", r, why, cfg)}
	}
	if !strings.HasPrefix(home, "/") {
		return nil, &Error{Refused, fmt.Sprintf("factory-config: HOME ('%s') isn't an absolute path, so FACTORY_DELETE_ROOTS can't be checked against it; refused (%s)", home, cfg)}
	}
	hn := norm(home)
	hp := ""
	if p, err := filepath.EvalSymlinks(home); err == nil {
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			hp = p
		}
	}
	if hp == "" && strings.ReplaceAll(value, ":", "") != "" {
		return nil, &Error{Refused, fmt.Sprintf("factory-config: HOME (%s) isn't a folder, so the FACTORY_DELETE_ROOTS entries can't be checked against it; refused (%s)", home, cfg)}
	}
	var out []string
	for _, r := range strings.Split(value, ":") {
		if r == "" {
			continue
		}
		bad := ""
		switch {
		case strings.ContainsFunc(r, func(c rune) bool { return c < 0x20 || c == 0x7f }):
			bad = "holds a control character"
		case strings.Contains(r, "~"):
			bad = "holds ~, which a caller that evals the config may expand to home"
		case strings.Contains(r, "$"):
			bad = "holds $, an unexpanded variable"
		case strings.HasPrefix(r, "/."):
			bad = "is under a top-level dot folder: macOS's /.nofollow, /.resolve and /.vol reach home by another path (PR #131 review attempt 2)"
		case !strings.HasPrefix(r, "/"):
			bad = "isn't an absolute path"
		case strings.Contains(r+"/", "/../"):
			bad = "has a .. component"
		}
		if bad == "" {
			n := norm(r)
			if covers(n, hn) || (hp != "" && covers(n, hp)) {
				bad = fmt.Sprintf("is /, home (%s) or a parent of home", home)
			} else if ri, err := os.Stat(r); err == nil {
			chains:
				for _, a := range []string{hp, "/System/Volumes/Data" + hp} {
					if !sameFile(a, hp) {
						continue
					}
					for {
						if ai, err := os.Stat(a); err == nil && os.SameFile(ri, ai) {
							bad = fmt.Sprintf("is the same folder as %s: /, home (%s) or a parent of home", a, home)
							break chains
						}
						if a == "/" {
							break
						}
						a = a[:strings.LastIndex(a, "/")]
						if a == "" {
							a = "/"
						}
					}
				}
			}
		}
		if bad != "" {
			return nil, ref(r, bad)
		}
		out = append(out, r)
	}
	return out, nil
}

func sameFile(a, b string) bool {
	ai, err1 := os.Stat(a)
	bi, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(ai, bi)
}

// norm collapses //, drops /./ and a trailing / ("/" stays "/").
func norm(p string) string {
	for strings.Contains(p, "//") {
		p = strings.ReplaceAll(p, "//", "/")
	}
	for strings.Contains(p, "/./") {
		p = strings.ReplaceAll(p, "/./", "/")
	}
	p = strings.TrimSuffix(p, "/.")
	p = strings.TrimSuffix(p, "/")
	if p == "" {
		return "/"
	}
	return p
}

// covers is true when a is /, b, or a parent of b.
func covers(a, b string) bool { return a == "/" || a == b || strings.HasPrefix(b, a+"/") }
