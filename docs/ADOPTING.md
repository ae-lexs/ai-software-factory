# Adopting the factory in a new project

How to set up the AI Software Factory in a project, from zero. The worked example is the pilot, a realtime messaging platform on Google Cloud (Go services, Firestore, Terraform, GitHub). Every identifier below is a placeholder: substitute your own and never commit real project numbers, billing IDs or account emails to a public repo.

The factory has no engine yet. Adopting it means giving the target repo the labels, checks and folders the contracts expect, giving agents a read-only identity, and starting work items from the templates. Agents (Claude Code in the pilot) read the contracts and follow them.

## 1. Prerequisites

| Need | Why | Pilot |
|---|---|---|
| Docker, git, make | Everything runs in containers; the host needs nothing else | Docker Desktop; a `toolbox` Compose service with the cloud CLI, Terraform and Go |
| A GitHub repo for the project, with Issues | The tracker is the source of truth for stage and decisions | Public repo |
| The GitHub CLI (`gh`) in the toolbox or on the host | Labels, issues, PRs and check status from the agent | `gh` authenticated as the owner |
| A coding agent that can read files and run commands | It executes the stage contracts | Claude Code |
| A cloud project (optional at first) | Context and verify read live data through a read-only identity | One dev project, deployed per session and torn down after |
| A person who owns design decisions | Gates marked `needs-human-approval` wait for them | The project owner; agents never choose |

## 2. Reference the factory

Keep the factory in its own repo and **reference it; don't copy it.** The target repo keeps only its work items.

1. Clone the factory next to the project: `git clone https://github.com/ae-lexs/ai-software-factory`.
2. In the project's agent instructions (for Claude Code, `CLAUDE.md`), state that work items follow the factory: the stage contracts in `stages/`, the templates in `templates/`, and `factory.yaml` for the order and permissions.
3. Link contracts by URL in artifacts (the pilot's context packet links `stages/context.md` on the factory's `main`), so a reader can follow them without a local clone.
4. When the factory changes, the change is a commit in the factory repo. Projects pick it up on their next work item; artifacts record the template version they used (for example "Manifest template v0.3").

Copying is fine for an offline or private fork, but then the copy drifts. Say which version you copied.

## 3. Repo setup

### Issues, the stage Project and the approval label

Enable Issues. The tracker mirrors each work item's stage in a GitHub Project's `Stage` field, whose options must match `factory.yaml` `stages` plus `done`: set it up as in [`adapters/github-issues.md`](../adapters/github-issues.md#setup-once-per-repo), and make the Project public if the repo is. Then create the approval label (a flag, not a stage); it is the one label every repo needs. A `skill:<name>` label is optional: it adds a factory skill to one item's `factory run` prompts ([below](#declare-the-repos-standards)).

```sh
gh label create needs-human-approval --color b60205 \
  --description "A design concern no ADR covers; blocks the gate until the owner answers"
```

### Work-item folder

Work items live at `docs/work/<issue number>/` in the target repo: the manifest, the context packet, red-run logs, the review and the verify report. Nothing else is needed up front; the first work item creates the folder.

### Declare the repo's standards

The repo's own conventions win over the factory's (#76). Add a `standards:` block under the repo in `factory.yaml`, one-line values, every key:

```yaml
    standards:
      sources: [CONTRIBUTING.md]            # where the repo's rules live
      branch: "{type}/{issue}-{slug}"        # rendered by scripts/repo-standards.sh branch-name
      commit: conventional
      pr_template: .github/pull_request_template.md
      issue_template: templates/ticket.md
      red_commit: allowed-on-branch          # or anything else: execute then commits green only
      skills: [go]                           # the factory skills its work loads, each a skills/<name>/ in the factory
```

Stages read it only through `scripts/repo-standards.sh`, which refuses a repo with no block, a missing or unknown key, a multi-line value and a YAML anchor or alias. The process that uses it is the [`repo-standards`](../skills/repo-standards/SKILL.md) skill; the design is [docs/design/STANDARDS.md](design/STANDARDS.md).

**Add a skill to the repo** (#149). Execute and review load every skill that `skills` lists, on top of the repo's own rules, which still win.

1. Pick the skills from [`skills/`](../skills/README.md): `go` for a repo with Go code. A repo that needs no language skill lists `[repo-standards]`, which every execute uses anyway; an empty list is refused.
2. List them in the block, on one line: `skills: [go]`.
3. Check it: `scripts/repo-standards.sh OWNER/REPO skills` prints one name a line. It needs `bin/factory` (`make install`), which decodes the value. It refuses a missing key, an empty value, a value that isn't a list of distinct names, and a name with no `skills/<name>/SKILL.md`, each with its own message.

One item can add a skill of the factory's to its `factory run` prompts (#222): with a `skill:<name>` label on its issue (create the label first), or by naming the skill in its spec ([`stages/execute.md`](../stages/execute.md)).

### Required checks and branch protection

Protect `main` and require every CI check, **including gitleaks**. Execute owns green checks, and review starts on a head green except the late checks (`stages.execute.late_checks`, `test-macos`), which may still be pending; the merge waits for every required check, and for no other (#289), so the required list is the factory's definition of "green" (#207).

- Pilot: 11 required checks (substrate boundary, proto lint and breaking, Go lint, unit tests, build, four Docker builds, Terraform validate, gitleaks).
- Set them in the repo's branch protection settings, then confirm what is required:

```sh
gh api repos/<owner>/<repo>/branches/main/protection/required_status_checks --jq '.contexts'
```

Changes to the project go through pull requests. The owner merges, or an agent does in a run the owner allows, under the agent-merge policy (see `stages/review.md`, Agent merge).

### Secret scanning

1. Add a gitleaks workflow that runs on every pull request and push to `main`, and make it a required check. The factory's own `.github/workflows/gitleaks.yaml` is a working example.
2. Add a local pre-commit hook that runs the same pinned gitleaks container on staged changes (the factory's `make hooks`, `.githooks/pre-commit` and `scripts/gitleaks-scan.sh`). The factory's `make hooks` also enables `.githooks/pre-push`: a push to `main` needs a `scripts/gate-check.sh` PASS log for the pushed SHA, found in `factory/gate/` under `git rev-parse --git-common-dir` and checked by `scripts/lib/gate-log.sh`; any other ref runs `make ci-local` (#72). Copy `scripts/lib/gate-log.sh` and `scripts/gate-check.sh` with the hook. Copy the script, not just the hook: it mounts the common git directory, so the hook works from a worktree, and it fails when the scan read nothing. Copies carry a `# shared-from:` header and are checked in CI by `scripts/shared-drift-check.sh` ([shared scripts](../standards/hooks-and-checks.md#shared-scripts)).
3. Enable GitHub secret scanning and push protection on the repo.
4. Never add an allowlist entry to make a check pass. That counts as weakening a check and needs the owner's approval (`stages/execute.md`). In the pilot, test constants that tripped the hook were renamed instead.

## 4. Read-only cloud identity

Context and verify are read-only **by credential, not by promise**. Create a service account with viewer roles only, no keys, used by impersonation. Create it outside the project's per-session Terraform, so teardown doesn't destroy it.

Pilot (Google Cloud), run inside the toolbox. IDs come from the CLI at run time and are never written down:

```sh
P=$(gcloud config get-value project)
A=$(gcloud config get-value account)
SA="factory-readonly@${P}.iam.gserviceaccount.com"

gcloud iam service-accounts create factory-readonly --project "$P" \
  --display-name "AI Software Factory read-only" \
  --description "Read-only identity for factory context and verify stages. Impersonation only; no keys."

for r in roles/datastore.viewer roles/monitoring.viewer roles/cloudtrace.user roles/logging.viewer; do
  gcloud projects add-iam-policy-binding "$P" --member "serviceAccount:$SA" --role "$r" --condition=None
done

# The owner may mint tokens for this account only (granted on the account, not the project).
gcloud iam service-accounts add-iam-policy-binding "$SA" --project "$P" \
  --member "user:$A" --role roles/iam.serviceAccountTokenCreator
```

Choose roles for your data stores; the pilot reads Firestore, logs, metrics and traces.

**Verify it** before relying on it:

- writes are denied (for example, a log write returns 403 `PERMISSION_DENIED`);
- reads work;
- `gcloud iam service-accounts keys list --iam-account "$SA" --managed-by=user` is empty.

Traps from the pilot: project bindings can fail on concurrent policy edits, so re-run and check. The first impersonation can be denied for about 30 seconds while IAM propagates.

## 5. Budget alert

Agents can start paid work, so set a budget alert before the first deploy. A budget alerts; it does not cap spend.

```sh
BA=$(gcloud billing projects describe "$P" --format="value(billingAccountName)" | sed "s#billingAccounts/##")
gcloud billing budgets create --billing-account="$BA" --billing-project="$P" \
  --display-name="Monthly cost guard" --budget-amount=<amount><currency> --calendar-period=month \
  --threshold-rule=percent=0.5 --threshold-rule=percent=0.9 --threshold-rule=percent=1.0
```

Briefs also state the expected cost of any paid step before it runs. "No deploy, no cost" is the default.

## 6. The first work item

Pick something small that already has a governing ADR or plan item, so most decisions can be cited and not asked.

1. **Issue.** Open an issue, add it to the Project with `Stage` = `context`, and create `docs/work/<n>/manifest.md` with `scripts/factory-new.sh manifest <owner>/<repo>#<n> title=...` (it fills in the first stage entry and its `entered` time). Every artifact file below is created the same way, never by hand ([standards/artifacts.md](../standards/artifacts.md)). Open a draft PR from a branch off `main` to hold the work files.
2. **Context.** Fill `docs/work/<n>/context.md` (`factory-new.sh context-packet`): governing text, code genealogy, evidence records, current metrics, predictions, documentation gaps, unknowns. Close the stage: set `left` and `gate_evidence` (the committed packet), and append a log row in the same commit.
3. **Spec.** Write the issue body from `templates/ticket.md` and the spec in `docs/work/<n>/spec.md` (`factory-new.sh spec`, from `templates/spec.md`), including the Documents row in the definition of done. Concerns an ADR already settles are cited. New ones are marked `needs-human-approval`, and the gate waits for the owner's answers in the issue.
4. **Execute.** Red first: commit failing tests for the predictions and record the failing output (`red-<n>.log`) in the manifest before any implementation commit. Then green, then refactor (structure and behaviour in separate commits), then documents. The PR description follows `templates/pr.md`. The gate is every required check green on the PR head.
5. **Review.** A fresh session given the spec, the diff and the PR body fills `templates/review.md` and commits it to the PR head. Important findings send the work back to execute.
6. **Merge.** The owner merges, or an agent under the agent-merge policy (`stages/review.md`).
7. **Verify.** After the deploy, fill `templates/verify-report.md` from the ticket's measurement plan. Then set `Stage` to `done` and close the issue.

Mirror the manifest's `stage` to the Project's `Stage` field at every transition (`set stage` in [`adapters/tracker.md`](../adapters/tracker.md)).

## 7. Reports

Each phase or run ends with a report that someone who wasn't in the session can act on.

- **On screen:** a short status view, one aligned row per item (✓ done, ✗ failed or not done, ⚠ caveat, → next), under about 25 lines.
- **In full:** a Markdown report saved where the team keeps them (the pilot uses a notes vault) and handed over (the pilot copies it to the clipboard). It contains:
  - an item · link or path · state table;
  - gate evidence per stage;
  - checks and retry attempts;
  - findings;
  - decisions for the owner;
  - anything failed or skipped.
- **Decisions for the owner** use one table: Question · Options · Evidence for each · Recommendation · What changes if yes.
- **Assemble the report from the manifest log**, not from memory. Every stage close writes its log row, so an interrupted session can still produce the report.

## 8. Checklist

- [ ] Factory cloned and referenced from the project's agent instructions
- [ ] Issues on; a Project with a `Stage` field (public if the repo is); the `needs-human-approval` label created
- [ ] `main` protected; all CI checks required, gitleaks among them
- [ ] gitleaks in CI and as a local hook; secret scanning and push protection on
- [ ] Read-only identity created, writes verified denied, no keys
- [ ] Budget alert set
- [ ] First work item opened with a manifest at `stage: context`

## 9. Running work items: local config and /factory-run

**Local config.** Nothing in this repo names a path on the operator's machine. Each machine has one file, `${XDG_CONFIG_HOME:-~/.config}/ai-software-factory/config` (override with `FACTORY_CONFIG`), written in shell assignment syntax and read as data, never run, by `factory config` through [`scripts/factory-config.sh`](../scripts/factory-config.sh). Only plain assignments of literal values and comments are accepted; a command, an expansion, `$(…)`, a backtick, an unquoted `~` or a single quote, an unknown or repeated key, or a control character (a newline included) in a value, a `FACTORY_REPOS` entry or a value taken from the environment is refused with exit 3. A value, an entry and a value from the environment hold only printable ASCII (0x20-0x7E): any other character, all non-ASCII included, a control character and invalid UTF-8 among them, is refused with exit 3, naming its line and column, or the key and the character's position. Invalid UTF-8, and a control character other than tab or newline, are refused on any line, comments included, naming the line and column, before any other check; otherwise a comment may hold any character except a newline, which ends it. A `~` inside double quotes is a literal character, as bash reads it; `env` and `locate` print every value byte-identical to bash 5's `printf %q`, which holds over the accepted set, printable ASCII, so a caller that `eval`s them gets that `~` back, never home. `scripts/factory-config.sh --help` prints the full contract (factory#134):

```sh
FACTORY_HOME="<this repo's clone>"                     # factory preflight refuses another clone
FACTORY_AGENT_ACCOUNT="<the gh login agents work as>"   # factory preflight refuses another account
FACTORY_AGENT_GH_CONFIG_DIR="<that login's gh config folder>"   # every child's GH_CONFIG_DIR; run-attempt refuses a child whose gh is another account
FACTORY_COMMIT_IDENTITIES="<email> <email>"              # .githooks/pre-push refuses a commit by anyone else; one of them is the agent account's <id>+<login>@users.noreply.github.com
FACTORY_REPOS=(
  "<owner>/<repo>|<work root>|<clone>"   # manifest: <work root>/<issue number>/manifest.md
)
PUBLIC_ARTIFACT_DENY_FILE="<file of private-name patterns>"   # required by the public-artifact check
FACTORY_PROMPTS="<where compiled prompts are stored>"         # optional
FACTORY_REPORTS="<where phase reports are stored>"            # optional
FACTORY_NOTES_REPO="<the git repo holding the work roots>"    # optional: make install-notes-hook
FACTORY_TRACKER_BUDGET=1000   # optional: GraphQL points per session per hour for scripts/tracker-gh.sh
FACTORY_SCRATCH_ROOT="<the folder holding agents' scratch dirs>"   # the deletion guard: <root>/<project>/<session id>/
FACTORY_PROJECTS_ROOT="<the folder holding your projects>"       # the deletion guard: never home itself
FACTORY_DELETE_ROOTS="<dir>:<dir>"                               # optional: more folders the guard allows
```

Each `FACTORY_DELETE_ROOTS` entry is a literal absolute path. An entry with `~`, `$HOME` or another variable, a relative path, a `..` component, `/`, home itself or a parent of home (also through a link) is refused: `scripts/factory-config.sh delete-roots` exits 3 naming it, the deletion guard then denies every delete, and the sandbox install stops (#130).

The work root can be the repo's own `docs/work/` or a private notes folder; the scripts only need the path.

**The factory binary.** The config is read by `factory` (Go, [ADR-001](adr/ADR-001.md)). Run `make install` once per clone, and again after every pull that changes the Go code: it builds `bin/factory` in the clone (git-ignored) in a pinned `golang` container, cross-built for this machine, so the host needs only Docker. The binary is stamped with the pin in [`factory.yaml`](../factory.yaml), `tooling.factory.version`; `bin/factory version` prints it. It is also stamped with the git commit it was built from, which `bin/factory commit` prints, followed by `-dirty` when the Go code had uncommitted changes. The scripts find the binary relative to the clone, never on `PATH`, and through a symlink too. When the clone's pin differs from the binary's, or can't be read, every call exits 3 naming both versions until you run `make install` again; a missing binary exits 127, and the callers refuse it. A binary built before a subcommand existed doesn't read the pin at all: it prints usage and exits 2, so bumping the pin can't catch it. The deletion guard's wrapper keeps only an allow (0) and the guard's own deny (2 with a `delete-guard: denied:` line) and turns anything else, usage included, into a deny; the TMPDIR hook's wrapper turns any exit but 0 and 1 into 1; each says to run `make install` (factory#163). `FACTORY_BUILD=host make install` builds with the host's Go instead and refuses any version but the pinned one (CI's macOS job, which has no Docker). A change to the Go code (`cmd/`, `internal/`, `go.mod`, `go.sum`) bumps the pin in the same pull request, and CI's `pin-bump` job fails one that doesn't (#167). Two pull requests can still take the same pin, and then an older binary passes the pin check. So `preflight` and `factory run` also compare commits: they refuse to start when `main` has a change to the Go code that the binary's commit doesn't contain, naming both commits (#263). On a push to `main` the `pin-bump` job reports such a collision, as an annotation and in its summary, without failing.

**Preflight.** `scripts/preflight.sh` (`factory preflight`, #178) checks a session's setup before a run, in order: the `gh` account is `FACTORY_AGENT_ACCOUNT`; the config's `FACTORY_HOME` is this clone; the clone is on a clean `main`, level with `origin/main` after a fetch; `bin/factory` matches the clone's pin and isn't older than `main`'s last change to the Go code; `PUBLIC_ARTIFACT_DENY_FILE` is a readable file; this session holds no claim under the work roots; in an agent profile, its settings don't loosen the sandbox (#146) and `scripts/claude-sandbox.sh status` prints `check.sandbox=ok` (#285). A session on the personal folder has no sandbox to check, and `preflight` says so by naming that folder. Ready, it also prints the Claude Code config folder in use. Not ready exits 3 with one line naming the first failure. Its wrapper also turns a missing binary, one built before `preflight` existed (it prints usage) and a crash into "run make install in <clone>". `scripts/resume.sh` and `/factory-run` refuse to start when it fails. `preflight.sh --help` prints the contract.

**Who agents commit as** (#222). Every child `run-attempt` starts, and the review commit `factory run` makes, has the agent account as author and committer: the login `FACTORY_AGENT_ACCOUNT`, and that login's GitHub noreply address in `FACTORY_COMMIT_IDENTITIES` (`scripts/factory-config.sh agent-identity` prints both). It is set in each child's environment; no git config file is written, so your own commits from the same clone stay yours. `gate-check.sh` and `merge-checks.sh` refuse a branch with any other commit, a person's included: merge such a branch yourself, on GitHub. Without the login and the noreply address in the config file (the environment doesn't count), the run, the gate and the merge checks all refuse.

**Whose GitHub account agents use** (#296). Every child `run-attempt` starts gets `GH_CONFIG_DIR` from the config file's `FACTORY_AGENT_GH_CONFIG_DIR`, never from your shell. Make the folder once, with the agent account logged in: `GH_CONFIG_DIR=<folder> gh auth login`, then `GH_CONFIG_DIR=<folder> gh api user --jq .login` prints the login. Before each launch `run-attempt` runs that second command as the child would, and starts no child unless it prints `FACTORY_AGENT_ACCOUNT`. Pushes over HTTPS follow the same account only when git's credential helper for github.com is `gh` (`gh auth setup-git`); with another helper or an SSH remote they don't, and nothing checks that. The check doesn't see a `gh` alias or function in your shell profile either, and the child's Bash would use it: don't wrap `gh` there. `factory run`'s own calls (the review commit's push, park comments, the merge) use the account of the shell you start it from; `scripts/preflight.sh` checks that one. **Order matters.** Run the `make install` that brings 0.44.0 first, then add the key: an older binary refuses a config that holds a key it doesn't know, the deletion guard's binary included, so every delete is denied until the install. To go back to an older version, remove the key first. Without the key a 0.44.0 binary starts no child.

**Who pull requests are assigned to** (#301). Set `owner` in your [`factory.yaml`](../factory.yaml) to the GitHub login of the person who owns the work. Each child assigns its pull request to it by name; `factory run` refuses to start without it, or when it is `FACTORY_AGENT_ACCOUNT`. That person needs access to the target repo, or GitHub refuses the assignment.

**The deletion guard.** Set `FACTORY_SCRATCH_ROOT` and `FACTORY_PROJECTS_ROOT`, run `make install` (the hook is `bin/factory hook delete-guard` behind its wrapper; with no binary, one stamped with another pin, or one older than the `hook` subcommand (0.1.0, which prints usage), the wrapper denies every Bash call that reaches it with "run make install", factory#163; run it from a terminal, since every Bash call is denied meanwhile), then run `make install-claude-hook` once per machine: it adds `hooks/claude-delete-guard` as a PreToolUse hook to the user's Claude Code settings, covering every project and subagent ([standards/hooks-and-checks.md](../standards/hooks-and-checks.md#claude-code-hooks-the-deletion-guard)). `resume.sh` warns while it isn't installed.

**The agent profile** (#146). Agent sessions run with a Claude Code config folder of their own, `~/.claude-agent`, so nothing in your personal config (permissions, plugins, hooks, model) reaches them, and nothing the factory needs reaches your own sessions. A person installs it, never an agent. First define the alias in `.zshrc`, on one line and in quotes: `alias claude-agent='GH_CONFIG_DIR=$HOME/.config/gh-agents claude'`, with whatever else your agents' environment needs as `NAME=value` before `claude`. The install refuses an alias with more than one command, since the profile would reach only the first. It also refuses when `~/.claude`, `~/.claude.json` or an earlier profile is a link, or the clone's path holds a space. Then, **from a plain terminal with no Claude Code process running**:

```
scripts/install-agent-profile.sh --dry-run    # prints every change, makes none; works while sessions are open
scripts/install-agent-profile.sh              # prints the backup's path, then installs
scripts/rollback-agent-profile.sh BACKUP      # undoes it; also takes --dry-run
```

It refuses while any Claude Code process runs, and names each. It copies `~/.claude`, `~/.claude.json`, `.zshrc` and an earlier profile to `~/claude-agent-backup-<date>-<time>/`, and compares the copy with the source before it changes anything. Before that it tests the deletion guard with a planted folder: a delete of it must be denied, and a harmless command allowed. Then it writes the profile: the deletion guard, the `TMPDIR` hook, a short allow list and the maintainer's auto mode deny rules (both in [profile/settings.json](../profile/settings.json); change the rules to fit your own clusters), the sandbox, and links to the skills `factory-run` and `factory-new`. It adds `CLAUDE_CONFIG_DIR` to the alias. Last, it opens a new login shell and runs `claude-agent` there, with a stand-in for `claude`, so no session starts. It prints `Installed` only when `claude` gets the profile's folder (`check.claude_agent=ok`), and `check.delete_guard=ok` and `check.sandbox=ok` hold there. Otherwise, say because `.zshrc` also has an alias or function named `claude`, it fails, names what that shell has, and prints the rollback command. An alias or function that runs `claude` by its full path fails too, since the check can't see what it gets. `~/.claude` is never changed. The first `claude-agent` after it asks for a sign-in, once.

**Known limit: a wrapper script named `claude`** ([review 3 of #146](work/146/review.md), P1; accepted, [decision](https://github.com/ae-lexs/ai-software-factory/issues/146#issuecomment-8136957135)). When the `claude` on the PATH is itself a script that sets another `CLAUDE_CONFIG_DIR`, the install still prints `Installed`, and `claude-agent` runs without the profile, so without its sandbox and hooks. The stand-in takes that script's place, so the install never sees it. So check once from inside the first `claude-agent` session: `scripts/claude-sandbox.sh status` must print `check.sandbox=ok`. It reads the config folder that session really has. `preflight` alone can miss this: when the script sets the personal folder, `~/.claude`, it doesn't look for a sandbox, is ready, and only prints that folder with `(personal)`. For any other folder it runs the same status check (#285).

Every path in the local config must be absolute; the install and `check.sandbox` name one that isn't. The profile doesn't hold or share your auto-memory notes.

The sandbox is strict (no unsandboxed retry): its write scope is the work roots, clones, prompts, reports, scratch root, `FACTORY_DELETE_ROOTS`, and what a real work item was measured to need ([standards/hooks-and-checks.md](../standards/hooks-and-checks.md#claude-codes-sandbox-the-os-level-write-scope)). Run the install again after a change to the local config's roots, to the sandbox's rules or to `profile/settings.json`. Until then `preflight` is not ready in `claude-agent` when a root, a rule of the sandbox or a telemetry variable is missing, and names it. It doesn't compare the rest of `profile/settings.json`, such as the allow list. `FACTORY_NOTES_REPO`, when set, must be the top folder of the notes repo's main checkout, the one that holds `.git`: the install refuses another. `preflight` prints the config folder in use, and refuses a profile that sets `CLAUDE_CODE_TMPDIR` or allows `WebFetch`. It also refuses a session that has `CLAUDE_CODE_TMPDIR`, with one exception: Claude Code itself sets it to the sandbox's own temp folder, `/tmp/claude-<uid>`, for a sandboxed command, and that exact value passes there (#287). `resume.sh` warns while the sandbox is off or loosened. Use HTTPS git remotes: SSH can fail inside the macOS sandbox. Start `factory run`, `factory train` and `run-attempt` from a terminal, not from a sandboxed session: they start children with a sandbox of their own, and one can't be applied inside another.

**Child sessions** (#285). `claude -p` works from a `claude-agent` session: it signs in with that profile's Keychain entry, and `api.anthropic.com` is allowed. Give it `--no-session-persistence`, since it can't write its transcript. A child that needs Bash also needs `--settings '{"sandbox":{"enabled":false}}'`: it can't start a second sandbox, and refuses its own Bash calls without that. The session's sandbox still holds for the child and everything it starts. Never use that setting outside a sandboxed session. Telemetry and error reports are off in the profile (`DISABLE_TELEMETRY`, `DISABLE_ERROR_REPORTING`), which also turns off the Claude Code features [that need feature flags](https://code.claude.com/docs/en/env-vars#features-that-need-feature-flag-fetching).

**Known limit: the factory's own gate** (#285). Four suites of `make test` can't pass inside the sandbox: `agent-profile` and `claude-sandbox` run the real `ps`, `skill-eval-wall` applies a sandbox of its own, and `tmp` writes straight into `/tmp`. So run `scripts/gate-check.sh`, and a push of a factory branch (its pre-push hook runs the same suites), outside `claude-agent`. The other 43 suites, `make lint`, `make scan`, `make go` and `make install` pass inside.

**The notes-repo hook.** When the work roots live in a notes repo, set `FACTORY_NOTES_REPO` and run `make install-notes-hook` once per machine. It links `hooks/notes-pre-commit` as that repo's `pre-commit` (a local link, not committed; it refuses to replace another hook), so every commit there runs `scripts/artifact-check.sh` on the staged artifacts. `resume.sh` warns while it isn't installed. Existing artifacts written before the schemas are migrated once with `scripts/artifact-migrate.sh`, committed on their own ([standards/artifacts.md](../standards/artifacts.md#migration-once)).

**The entry command.** [`skills/factory-run/SKILL.md`](../skills/factory-run/SKILL.md) is a Claude Code skill. Install it once per machine with `make install-skill` (a symlink into `~/.claude/skills/`), then, in a fresh session:

```
/factory-run <owner>/<repo>#<issue>
```

It locates the manifest, runs the session check, resumes from the last checkpoint, runs the sync check, claims the item, loads the current stage's contract, does the stage, runs its gate, logs, and either advances or stops at a gate that needs the owner with a decision table. Two sessions can run two items at once when the items touch different files: each holds its own claim, and each works in its own worktree, in every repo.

**The scripts it uses:**

| Script | Does | Tests |
|---|---|---|
| `scripts/tracker-gh.sh` | Project item lookup by repo **and** number (a narrow GraphQL read); `set-stage` with read-back, never closing; `close`; a per-session budget (`FACTORY_TRACKER_BUDGET`) and bounded back-off, exit 4 when deferred | `scripts/tests/tracker-gh.test.sh` |
| `scripts/sync-check.sh` | Manifest stage against the Project, the PR and the issue state | `scripts/tests/sync-check.test.sh` |
| `scripts/factory-config.sh`, `bin/factory` (`cmd/`, `internal/`) | The local config, read as data by `factory config`; the version pin and the commit (`scripts/build-commit.sh`); `make install` builds it, `make go` tests and lints it | `scripts/tests/factory-config.test.sh`, `scripts/tests/build-commit.test.sh`, `go test ./...` |
| `scripts/claim.sh` | Owner field: claim, release, refuse a held item, one item per session | `scripts/tests/claim.test.sh` |
| `scripts/checkpoint.sh`, `scripts/resume.sh` | Mid-stage checkpoints; resume reads them and re-checks `gh`, the remote and Docker | `scripts/tests/claim.test.sh` |
| `scripts/manifest.sh` | Read and write manifest frontmatter and log rows; `set` refuses a key the schema lacks; `advance` validates the work dir first | `scripts/tests/claim.test.sh`, `scripts/tests/artifact-check.test.sh` |
| `scripts/merge-eligible.sh` | The one check an agent merge needs (#104): the pull request is open and at the head named, every check `main` requires is green there and no other has failed (one that isn't required may be pending; `--wait` polls for the required ones, #289), the branch is current with `main`, the head commit writes the item's `review.md`, that review passes or meets the landing condition (#231), and the item's review rounds, counted from the manifest and from every pull request linked to the item (#256), are within `retry_budget` or each round past it has Alexis's override line in the manifest, which `--manifest` names (#253). The pull request has to be linked to the item: its description, or a comment on it, names the issue. An input it can't read refuses. A `main` with no required check never passes, so protect `main` first (§3) | `scripts/tests/merge-eligible.test.sh`, `internal/mergeeligible` |
| `scripts/merge-checks.sh` | Verify's check on a merge commit: every check run (every attempt) and status green; waits with the gate's backoff, 10-minute cap; a flaky re-run passes only when accepted citing its tracking issue; `--late NAME` lets execute's wait pass with NAME still pending (#207); `--required-only` lets every check that no `--require` names stay pending, unless an earlier attempt of it failed, for the agent merge (#289). A run cancelled before it started doesn't count when a newer run of the same workflow and job passed (#301). A commit since `main` that isn't the agent account's fails it (#222) | `scripts/tests/merge-checks.test.sh` |
| `scripts/mutation-report.sh` | Verify's mutation report (#83): the changes to a merge's Go lines that no test fails on. A section for the verify report; no threshold. gremlins, one release pinned by SHA-256 (upgrading is its own pull request), only in a container without network, 10-minute limit. It needs Docker and a `go.mod` at the repo's root, whose tests pass on linux in the factory's Go image | `scripts/tests/mutation-report.test.sh`, `go test ./internal/mutationreport` |
| `factory skill-eval` | Skill evals (#84). `run SKILL_DIR -- AGENT...` puts each case of `skills/<name>/evals/` to an agent command, with the skill and without it, and judges its `FINDING: <ID>` lines by exact match against `skill-labels/<name>/labels.txt`, then writes `result.txt` beside it with the skill's fingerprint. Its headline is what the skill adds: the catch rate and the false flags, with minus without (#249). It needs a model, so it runs off CI. The agent runs behind macOS's `sandbox-exec`, unable to read the labels or the repo; `run` tries that first and exits 3, with nothing run, when the agent could read them or it can't tell (#242). `check` fails a skill whose `SKILL.md`, cases or labels changed since its result was recorded, or whose result misses `evals/bar.txt` or states a difference that doesn't follow from its cases; a skill with no cases has `evals/NONE`. `factory skill-eval --help` gives the format | `go test ./internal/skilleval`, which also checks the repo's own `skills/` in the `go` check; `scripts/tests/skill-eval-wall.test.sh`, the wall live |
| `scripts/teardown-check.sh` | After a teardown by hand on a repo without list commands: 13 `gcloud` lists, each `PASS` or `FAIL` by name; clean only at 13 of 13 (#280) | `scripts/tests/teardown-check.test.sh` |
| `scripts/train.sh` | `factory train pending OWNER/REPO` (#266): what is merged and not deployed, by path, and the live checks owed. `open`, `status`, `join`, `record`, `close` (#267, [ADR-002](adr/ADR-002.md)): a paid window, its teardown armed before the deploy and run by `launchd` at the limit with no session alive. `open` costs money. It also needs the commands and limits in `deploys.yaml`, and the settings file `--help` names (mode 600). The deploy must put the label it gets in `DEPLOY_WINDOW` on everything it creates, and the `live` list must print `resource<TAB>ID<TAB>LABEL`, with `-` for none: the teardown destroys only what is in the window's record and carries its label. Needs the repo in `deploys.yaml`, its environment manifest and the deploy events file (`standards/artifacts.md`) | `internal/train` |
| `scripts/appetite.sh` | Appetite against actual time (#11). `item OWNER/REPO#N`: one item, by stage. `report`: over every closed item, how many held to their appetite and how many had the right size; an item it can't score is counted, with the reason. `post MANIFEST issue\|pr`: `item`'s text on the issue or the pull request; `manifest.sh advance … done` runs both, and logs one it couldn't post. Actual is the time a session held the item, by the rows `claim.sh` writes; a day is 8 hours | `internal/appetite`, `scripts/tests/manifest-mirror.test.sh` |
| `scripts/metrics.sh` | How each repo delivers (#12), over the last 28 days or `--days N`; it only reads. `dora`: the four [DORA](https://dora.dev/guides/dora-metrics-four-keys/) keys (deployment frequency, lead time for changes, change failure rate, time to restore), rework and gate precision, one repo at a time. A repo in `deploys.yaml` is measured by its deploys; any other by its merges to `main`. It needs `gh` and the repo's clone. A change failure is counted only when an item's manifest says `repairs: OWNER/REPO#PR`. `corrections`: why items were sent back, and the findings by kind; private text, read by [`skills/retrospective`](../skills/retrospective/SKILL.md). `--help` defines each number | `internal/metrics`, `scripts/tests/metrics.test.sh` |
| `scripts/factory-new.sh` | `/factory-new`: render a template into the work dir, validated, never overwriting | `scripts/tests/artifact-check.test.sh` |
| `scripts/artifact-check.sh` | Validate artifacts against `schemas/` (gate, notes hook, by hand) | `scripts/tests/artifact-check.test.sh` |
| `scripts/notes-hook.sh`, `hooks/notes-pre-commit` | Install and run the notes-repo artifact hook | `scripts/tests/artifact-check.test.sh` |
| `scripts/run-tests.sh` | `make test`: every suite; a `# needs: docker` suite is skipped without Docker only where `FACTORY_EXPECT_SKIPS` names it; a folder that is missing, not a folder, unreadable or holds no `*.test.sh` is refused with exit 2 (#113) | `scripts/tests/run-tests.test.sh` |
| `scripts/shellcheck-baseline.sh`, `.shellcheck-baseline` | `make lint`: ShellCheck v0.11.0 against the committed baseline; `make lint-baseline` rewrites it | `scripts/tests/shellcheck-baseline.test.sh` |
| `scripts/macos-native.sh`, `scripts/macos-native-status.sh` | The factory's own native Mac check: the Go tests on macOS as a gate target, and the commit status `macos-native` from the committed gate log (#289) | `scripts/tests/macos-native.test.sh`, `scripts/tests/macos-native-status.test.sh` |
| `.githooks/pre-push`, `scripts/lib/gate-log.sh`, `.github/workflows/ci.yaml` | every pushed commit's author and committer are in `FACTORY_COMMIT_IDENTITIES` (#172); a push to `main` needs a `gate-check.sh` PASS log for the pushed SHA; other refs run `make ci-local`; CI runs the same targets on Linux and macOS | `scripts/tests/pre-push.test.sh` |
| `hooks/claude-delete-guard`, `scripts/claude-hook.sh` | The deletion guard: a Claude Code hook that denies deletes outside the allowed roots; `make install-claude-hook` adds it to the user settings | `scripts/tests/claude-delete-guard.test.sh` |

**`factory run`** (factory#141). `scripts/run.sh --phase N --minutes M [--agent-merge] OWNER/REPO` runs one phase's queue serially: execute and review only, each attempt a coordinator child, parked at every human gate, stopped by the clock, an empty queue or a stop-the-line event; the report goes to `FACTORY_REPORTS/<date>-run-phase-<N>.md`. It needs `FACTORY_SCRATCH_ROOT` and `FACTORY_REPORTS` set, and the repo's clone in `FACTORY_REPOS`. `--dry-run` lists what it would pick, in order, and writes nothing. Sessions started by hand with `/factory-run` keep execute rule 7 (a). The run moves your clone's local branch of an item only by fast-forward: a branch you have checked out (unless it is already at the new head), one a worktree is rebasing or bisecting, or one holding a commit you haven't pushed, is never moved, and the item parks with a message naming it (factory#201). In a pull-request repo with no `gate` targets (RMP, the fixture) the run runs no gate-check, execute's gate-pass holds on CI alone, and the manifest's evidence for execute is the link to the head's checks, the rule `manifest.sh advance` applies (`manifest.sh needs-gate-log`, factory#204). `scripts/run.sh --help` is the contract.

### Repairing a damaged window file by hand

An open window is written in up to three places. When one is damaged, the timer usually refuses, so **the environment stays up, and costs, until a person repairs the file**. Nothing is destroyed meanwhile. No command does the repair ([#271](https://github.com/ae-lexs/ai-software-factory/issues/271)). It is the one case in which a person edits an open window's records.

| What | Where | When |
|---|---|---|
| The manifest's `window:` block | `<work root>/../env/<environment>.md`, in the frontmatter | Always; `window: null` when none is open |
| Its copy | `<state>/window.yaml`: the same block and nothing else | While a window is open |
| The note | `<state>/deploying.json` | From the deploy's start until it is recorded |

`<state>` is `${XDG_STATE_HOME:-~/.local/state}/ai-software-factory/train/<owner>__<repo>.<environment>`. Owner and repo are in lower case there, and in the name of the timer's file.

1. **Let a running `factory train` finish. Copy all three files somewhere else**, the good ones too.
2. **Find which window is open:** `grep -A1 -e '--window' "$HOME"/Library/LaunchAgents/com.github.ae-lexs.ai-software-factory.train.<owner>.<repo>.<environment>.plist` shows its id. **No such file: nothing will tear it down, or it is closed already.** Read both lists (*Tearing down by hand*, 1 to 4, leaving out `DEPLOY_WINDOW`, which you don't know yet).
   - Nothing there in both: don't restore the window; go to 6 there.
   - Something in `live`: the last field of its `resource` line is the window's label, the id in lower case without `-` and `:`. Repair as in 3, then run `close`.
   - Something in `remaining` only, after a teardown that was cut: `close` doesn't destroy that. Tear down by hand.
3. **Repair the damaged file.** A block is good when it has that id **and** every field, from `id` to `resources`. A file cut halfway can still show the right id, so check this even when a message says which file to use.

   | Damaged | Repair |
   |---|---|
   | The manifest's block | Replace it, or `window: null`, with the whole text of `window.yaml` |
   | The rest of the manifest, or all of it | Take the file from the notes repo's git history, then put in the block from `window.yaml` |
   | `window.yaml` | Write the manifest's block to it, from `window:` to the last resource |
   | Both blocks | Take a manifest text with a good block from the git history, then write `window.yaml` from it. Riders who joined after that text have to join again |
   | `deploying.json`, damaged | Write one line: `{"window":"<id>","began":"<the window's started>","outcome":"stopped"}`. Use `success` or `failed` only when the output of `open` says so. Don't delete it: the deploy would get no row in the events file |

4. **Check it.** Before the window's `deadline`, all of these have to hold:
   - `scripts/train.sh record OWNER/REPO` exits 0. It also adds what an older text lacked: anything live that carries the window's label.
   - `scripts/train.sh status OWNER/REPO` exits 0 and shows the id of step 2. Alone it isn't enough: it doesn't compare the id with the timer's.
   - `deploying.json` is gone, and the events file has a row for that id with the outcome `success`, `failed` or `stopped`. A mistyped one is corrected there; left, it stops the next `open`.

   **After the deadline**, or when `status` says that the teardown is NOT armed, run `scripts/train.sh close OWNER/REPO` instead: it tears down now, with the timer's own checks. If it says that no window is open, the timer was first: `status` then says "none open". **Then check the third point above too:** `close` passes with a mistyped `deploying.json`. If that file is still there, its id was wrong, and the deploy may have no row: look in the events file, then move it away.

**Tearing down by hand.** Only when no good block is left, or when `remaining` lists something and `live` doesn't. Otherwise `close` does the same with every check. When `close` refuses because something isn't the window's, that is no reason to do it by hand: find out whose it is first. **The repo's teardown destroys what is in the project, whoever made it**, and here no check of `factory train` stands in front of it. So look first. Run the repo's commands from `deploys.yaml` in `<state>/checkout`, with the window's settings and label and nothing else of your shell's, `<settings>` being the full path of `deploy/<owner>__<repo>.<environment>.env` beside the local config:

```bash
cd <state>/checkout || echo "STOP: no checkout"
run() { grep -q '^PROJECT_ID=.' <settings> && env -i HOME="$HOME" PATH="$PATH" USER="$USER" $(grep -v '^#' <settings>) DEPLOY_WINDOW=<the id in lower case, without - and :> "$@"; }
```

When no text of the block is left and `live` shows nothing, there is no label to be had: leave `DEPLOY_WINDOW` out of `run` here too, in the teardown as well.

1. **Nothing may still be running:** `lsof <state>/running` names no process. A deploy whose session died can go on, and would make resources after your teardown. If it names one, wait for it to end, or stop it with all it started (`ps -o pgid= -p <pid>`, then `kill -- -<that number>`). Then look again. `lsof` doesn't see containers: `docker ps` has to show none that this deploy started either.
2. Read `<settings>`: is it the project you mean? `run` does nothing when the file isn't there or names no project. Where a text of the block is left, its `settings` value is what `shasum -a 256 <settings> | cut -c1-16` prints. If not, the file changed since the window was opened: put it back as it was.
3. `git rev-parse HEAD` is the window's `commit`, in any text of the block you still have. If it isn't, `git checkout --detach <commit>`. With no text of the block left, leave it where it is: that is where the last command put it. `git status --porcelain` prints nothing: a changed checkout runs a changed teardown.
4. `run <the live command>` and `run <the remaining command>`. Read each list like this:
   - It exits 0 and has **exactly one `project` line**, which names the project in `<settings>`, by its id or as `PROJECT_ID`. No such line, a second one or another project: **stop**. An empty output is a failed read, not an empty project.
   - In `live`, every `resource` line ends in the window's label. **If one doesn't, stop:** find out whose it is before anything is destroyed. `remaining` has no labels, so find out what a line is when `live` doesn't show it.
   - **"Nothing there" is the `project` line alone.** When both lists say so, go to 6. One of them isn't enough: a teardown that was cut can leave something that costs and that `live` doesn't show.
5. If the teardown uses `kubectl`, check its current context first (below). `run <the down command>`. It has to exit 0. Then do 4 again. Anything still there: find out why, and don't go to 6.
6. Only now set the manifest to `window: null` and move `window.yaml` and `deploying.json` away. A timer that is still there removes itself at its next tick. If `deploying.json` was there, the deploy may have no row in the events file: look before you add one.

**A repo whose `main` doesn't have the list commands.** The pilot is one until [its #159](https://github.com/ae-lexs/realtime-messaging-platform/issues/159) lands. `factory train open` refuses there, so a person opens its window with `make deploy`. Then there is no timer, no `<state>` and no record except what you write in the manifest. Nothing tears it down but you:

1. **Nothing may still be running:** no `make deploy` in any terminal, and `docker ps` shows no container that one started. A deploy that goes on makes resources after your teardown.
2. Work in a clean checkout of the deployed commit, with `run` as above but without `DEPLOY_WINDOW`. `<settings>` has to name what `make deploy` was given: the project, and the region and state bucket if they weren't the defaults (`us-central1`, and the project's id with `-tf-state` after it).
3. `run docker compose run --rm -T toolbox kubectl config current-context` has to name this environment's cluster. **The pilot's teardown deletes the `messaging` namespace in whatever cluster that is**, and goes on when it can't. Another cluster: `run docker compose run --rm -T toolbox gcloud container clusters get-credentials <cluster> --region <region> --project <project>`, then look again. If this environment's cluster doesn't exist, use `kubectl config unset current-context` in its place.
4. `run make teardown`. It has to exit 0. If it doesn't, read its last lines, put right what stopped it and run it again: it can be run twice. It doesn't check that nothing billable is left. This does, from the factory clone:

   ```bash
   scripts/teardown-check.sh <settings> <the checkout>
   ```

   It runs 13 lists of what costs, in the project that `<settings>` names, and prints `PASS` or `FAIL` for each with its name. **Clean is one last line only: `teardown-check: CLEAN, 13 of 13 passed`.** A list that fails, warns that it may be incomplete, or shows a name is a `FAIL`. A run that was cut has no such last line, so it isn't clean either. Use your own login: the read-only account can't list most of these.

   **A `FAIL` that shows a name:** that is still there, and may cost. Find out whose it is. If it is this environment's, look at the cluster again (3) and run the teardown again; if it stays, delete it by its name in the console. If it isn't, leave it, write its name and owner in the closing, and count that list as looked at: the check can't be clean while it is there. **A `FAIL` with no name** tells you nothing about the project: put right what its message says. Then run the check again, until it is clean or every name left has an owner in the closing.
5. Only then write the closing in the manifest, and the deploy's row in the events file if it has none.

**Never write a window from memory.** The teardown destroys what the record lists.

## References

- Factory stage contracts: [`stages/`](../stages/), order and permissions in [`factory.yaml`](../factory.yaml)
- Templates: [`templates/`](../templates/); schemas: [`schemas/`](../schemas/) ([standards/artifacts.md](../standards/artifacts.md))
- GitHub. *About protected branches*. https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches
- GitHub. *About secret scanning*. https://docs.github.com/en/code-security/secret-scanning/introduction/about-secret-scanning
- GitHub CLI. *gh label create*. https://cli.github.com/manual/gh_label_create
- gitleaks. https://github.com/gitleaks/gitleaks
- Google Cloud. *Service account impersonation*. https://cloud.google.com/iam/docs/service-account-impersonation
- Google Cloud. *gcloud billing budgets create*. https://cloud.google.com/sdk/gcloud/reference/billing/budgets/create
- Google Cloud. *IAM access change propagation*. https://cloud.google.com/iam/docs/access-change-propagation

## Changelog

| Date | Change |
|---|---|
| 2026-12-30 | §9: `owner` in `factory.yaml`, who pull requests are assigned to; `scripts/merge-checks.sh` and a run cancelled before it started (#301). |
| 2026-12-28 | §3, §9: the merge waits for the required checks only; the factory's status `macos-native` (#289). |
| 2026-12-27 | The agent profile: a known limit, a wrapper script named `claude`, and the check that catches it (#146). |
| 2026-12-27 | §9: the check after a teardown by hand is a script, `scripts/teardown-check.sh`, with a result for each list; a deploy still running, a teardown that fails, and no label to be had (#280). |
| 2026-12-27 | §9: the teardown by hand reads the lists as the commands print them, looks at `remaining` before it closes the records, and says what to do on a repo without the lists (#276). |
| 2026-12-27 | §9: repairing a damaged window file by hand (factory#274). |
| 2026-12-27 | §9: `scripts/metrics.sh`, the four DORA keys and the corrections (factory#12). |
| 2026-12-27 | §9: `scripts/appetite.sh`, and the closing comment (factory#11). |
| 2026-12-26 | §9: a paid window with `scripts/train.sh`, and its settings file (factory#267). |
| 2026-12-26 | §9: `scripts/train.sh` and `deploys.yaml` (factory#266). |
| 2026-12-26 | §9: `make install` stamps the git commit; `preflight` and `factory run` refuse a binary older than `main`'s last Go change (#263). |
| 2026-12-26 | §9: `scripts/merge-eligible.sh` counts review rounds across every pull request linked to the item (#256). |
| 2026-12-26 | §9: `scripts/merge-eligible.sh` takes `--manifest` and counts review rounds against the attempt cap (#253). |
| 2026-12-25 | §9: `factory skill-eval run` runs both arms and records what the skill adds (#249). |
| 2026-12-24 | §9: `factory skill-eval`: the labels outside the skill, and the wall (#242). |
| 2026-12-23 | §9: `factory skill-eval`, skill evals and their check in CI (#84). |
| 2026-12-23 | §9: `scripts/mutation-report.sh`, the mutation report in verify (#83). |
| 2026-12-22 | §9: `scripts/merge-eligible.sh` reads the review's verdict (#231). |
| 2026-12-22 | §9: `scripts/merge-eligible.sh`, the check an agent merge needs (#104). |
| 2026-12-22 | §3: the optional `skill:<name>` label, and a skill for one item (#222). |
| 2026-12-22 | §9: who agents commit as, and the gate's and the merge checks' refusal of any other commit (#222). |
| 2026-12-22 | §3: the `skills` key of the `standards:` block, and adding a skill to a repo (factory#149). |
| 2026-12-20 | §9: the manifest's evidence for execute is the link to the head's checks in a pull-request repo with no `gate` targets (factory#204 review 1 F1). |
| 2026-12-19 | Line 1 is the H1 again; the `--late` note moved into the merge-checks row; required checks: review starts on a head green except the late checks (#207 review 1 F1, F2). |
| 2026-12-14 | §9: no gate-check and gate-pass on CI in a pull-request repo with no `gate` targets (factory#204). |
| 2026-12-14 | Scripts: merge-checks `--late NAME`, for execute's CI wait (factory#207). |
| 2026-12-14 | §9: the run's branch moves are fast-forward only, never a checked-out branch (factory#201). |
| 2026-12-13 | §9: `factory run` (the loop, its config keys, `--dry-run`, the report), factory#141 D13. |
| 2026-12-29 | v0.21. §9: whose GitHub account agents use, and the config key `FACTORY_AGENT_GH_CONFIG_DIR` (#296). |
| 2026-12-28 | v0.20. §9: `preflight` accepts the sandbox's own temp folder in a sandboxed session (#287). |
| 2026-12-27 | v0.19. §9: child sessions in `claude-agent`, telemetry off, the factory's own gate runs outside it; preflight needs the sandbox's status to be ok (#285). |
| 2026-12-27 | v0.18. §9: the agent profile, its install, with a check in a new login shell, and rollback, in place of `make install-claude-sandbox`; preflight names the config folder in use (#146). |
| 2026-12-11 | v0.17.1. §9: the config key `FACTORY_COMMIT_IDENTITIES`, read by `.githooks/pre-push` (#172). |
| 2026-12-11 | v0.17. §9: Preflight, `scripts/preflight.sh` (`factory preflight`), and the config key `FACTORY_AGENT_ACCOUNT` (#178). |
| 2026-12-11 | v0.16.6. §9: a binary older than the `hook` subcommand (0.1.0, usage, exit 2) never reads the pin; the guard's wrapper keeps exit 2 only with its deny line, so that binary is denied with "run make install" (factory#163 review attempt 1 F2). |
| 2026-12-11 | v0.16.5. §9: `make install` before the deletion guard; both hooks run `bin/factory hook` behind wrappers that map an unexpected exit to the hook's fail-closed code (factory#163, A1). |
| 2026-12-11 | v0.16.4. §9: a Go change bumps the pin, and CI's `pin-bump` job checks it (#167). |
| 2026-12-11 | v0.16.3. §9: every refused character names its line and column (or the key and position), a control character and invalid UTF-8 included; encoding and control-character checks run first; a comment may hold any character except a newline, the file-wide checks aside (#134 review attempt 3 F1, F2). |
| 2026-12-11 | v0.16.2. §9: a value, an entry and a value from the environment hold only printable ASCII (0x20-0x7E); any other character is refused naming its position; byte-identical to bash 5's `printf %q` holds over that accepted set (#134 review attempt 2 F1). |
| 2026-12-10 | v0.16.1. §9: a control character (a newline included) in a value, an entry or a value from the environment is refused; a `~` inside double quotes is literal, and `env`/`locate` quote as bash 5's `printf %q` (#134 review attempt 1 F1, F2). |
| 2026-12-10 | v0.16. §9: the config is read as data by `factory config` (exit 3 on a refused line, `--help` for the contract); the factory binary, `make install` and the pin (factory#134). |
| 2026-12-06 | v0.15. §9: every repo, not only a direct-push one, works in a worktree per item (#123 review N3). |
| 2026-12-06 | v0.14. The owner merges, or an agent under the agent-merge policy; a review gets the spec, the diff and the PR body (#125). |
| 2026-12-06 | v0.13. §9: `FACTORY_DELETE_ROOTS` entries must be literal absolute paths, never `~`, a variable, `/`, home or above it (#130). |
| 2026-12-06 | v0.12. Checks table: `run-tests.sh` refuses a folder it can't test (#113). |
| 2026-12-05 | v0.11. §3: declare the repo's standards (`standards:` block, `scripts/repo-standards.sh`, #76). |
| 2026-12-05 | v0.10. §9: the sandbox install runs from a plain terminal with every Claude Code session closed; it refuses otherwise (#70). |
| 2026-12-05 | v0.9. §9 and the hooks table: the pre-push hook needs a `gate-check.sh` log for a push to `main` (#72). |
| 2026-11-29 | v0.8. §9: `make test`'s runner, `make lint` and its baseline, the pre-push hook and CI (factory#57). |
| 2026-11-29 | v0.7. §9: the sandbox install, `make install-claude-sandbox`; HTTPS remotes (factory#51). |
| 2026-11-29 | v0.6. §9: the deletion guard and its settings (`FACTORY_SCRATCH_ROOT`, `FACTORY_PROJECTS_ROOT`, `FACTORY_DELETE_ROOTS`), `make install-claude-hook` (factory#46). |
| 2026-11-29 | v0.5. §9: `FACTORY_TRACKER_BUDGET`; `tracker-gh.sh` reads narrowly, budgets, backs off and closes explicitly (factory#26); `merge-checks.sh` (factory#34). |
| 2026-11-29 | v0.4. §6, §9: artifacts through `/factory-new`; `FACTORY_REPORTS`, `FACTORY_NOTES_REPO` and the notes-repo hook; the artifact scripts (factory#21). |
| 2026-11-29 | v0.3. §3 Secret scanning: copies carry a `# shared-from:` header, checked by `scripts/shared-drift-check.sh` (factory#19). |
| 2026-11-29 | v0.2. §9: local config, the `/factory-run` entry command, and the scripts it uses. |
| 2026-11-29 | v0.1. Created from the pilot's phases 2 to 6. |
