# Software Factory — Design Doc

Status: Draft v0.6 (2026-11-29) · Owner: Alexis · Pilot: realtime-messaging-platform

## 1. Purpose

Build a portable, open-source software factory: a pipeline of AI agent stages, defined as code, that takes work from a ticket or an idea to a verified production change. It must be reusable across personal and work projects, agnostic to the tools behind it (issue tracker, observability, data stores), and safe with credentials.

## 2. Principles

- **Alexis owns essential design decisions.** In a decision section an agent may present options, evidence and trade-offs, and flag a missing decision. It may never choose an option or write "we decided". When the decision already exists in an ADR or the execution plan, the agent cites it and the gate passes. A new design concern is marked **needs human approval** and blocks the gate until Alexis answers. (v0.1 of this rule; to be refined.)
- **Workflow before autonomy.** Fixed stages with gates; agents are bounded inside stages (Anthropic, *Building Effective Agents*).
- **Each stage is a finished unit.** A stage ends at its gate with a committed artifact, so the pipeline is a chain of small finished units, not one long run.
- **Own the prompt and the context window.** Prompts are compiled from versioned templates, never hand-pasted (*12-Factor Agents*).
- **Every stage has a contract:** inputs, outputs, context, skills, permissions, gate.
- **Everything is human-reviewable.** Every artifact is a templated markdown note with citations.
- **Evidence over assertion.** Every claim cites a runnable query, code reference or trace.
- **Observed vs intended are separate artifacts.** Context describes the world as it is; the spec describes it as it should be.
- **External systems are the source of truth.** The vault and the repo mirror them; they never win a conflict. Exception: a work item's stage is owned by its manifest, and the tracker mirrors it (§4, Stage awareness).
- **The vault is private; what it produces is public.** Tickets, PRs, published docs and comments count as public artifacts, even in private repositories. They cite only resources their readers can open (PRs, commits, published ADRs, dashboards), never vault paths, wiki-links or internal notes. The vault links out to them; they never link back. Standard and check: `standards/public-artifacts.md`.
- **Every correction becomes a check.** Agents will make mistakes. Each correction becomes a deterministic check where possible, proven by a failing case. Where it can't, it becomes a review rubric item with the reason recorded. Each phase report lists the corrections received and what each became. Standards that came from corrections say so (for example `standards/adr-amendments.md`).
- **One session per run, and a fresh one.** A run starts only if its session is not the one that ran the previous prompt: `scripts/session-check.sh` compares the current session id with the previous prompt's `Ran in session` field, and fails closed when none is recorded. Until the manifest owner field lands, that field is the only record of a session id. (v0.5, from a correction: pilot phase 9 ran in phase 8's session.)
- **Least privilege.** Read-only until execution; write access only on the execution runner.
- **Portable.** No machine paths, vault links or credentials in the factory repo; each project keeps its own work items.

## 3. Architecture

- **Factory repo (open source):** factory definition, stage contracts, skills, templates, standards, adapters. No secrets.
- **Vault (private):** the knowledge graph — dossiers, evidence, specs, ADRs, ticket and PR mirrors. It links out to public artifacts; nothing public links into it.
- **Local runner:** read-only stages (context, spec, splitting, review).
- **Remote runner:** isolated environment with write access (execution).
- **Adapters:** a thin interface per tool type — tracker (GitHub Issues, Jira), code host, observability (Datadog, Cloud Monitoring), data (Postgres, Firestore, BigQuery), flags. The tracker contract is the first written: `adapters/tracker.md`, implemented by `adapters/github-issues.md`, with `adapters/jira.md` as a mapping stub.

## 4. Factory as code

A `factory.yaml` modelled on Warp's shape (agents, runners, repos, automations), extended with a `stages` section. Each stage declares:

- `inputs` / `outputs` (artifact types)
- `context` (which artifacts and standards it loads)
- `skills`
- `permissions` (read-only or write, per adapter)
- `gate` (checks that must pass, and who approves)
- `on_fail` (where work goes back to)

**YAML for structure, Markdown for prose.** The YAML holds stages, permissions, MCP scopes, gates and triggers, and is schema-validated. Skills, templates, standards and principles are Markdown that the YAML points to. At first the YAML is a contract Claude Code reads and follows; an engine that executes it comes only once the stage contracts are stable.

### Stage awareness

The work item, not the agent, remembers where it is. Each work item has a **manifest** (frontmatter) in the target repo under `docs/work/<id>/`: `type`, `schema_version`, `id`, `title`, `stage`, `issue`, `pr`, `branch`, `repo`, `owner` and `claimed_at` (the claim), `artifacts`, `stages` (one entry per stage entered: `name`, `entered`, `left`, `gate_evidence`, and `reopened` instead of gate evidence when `manifest.sh reopen` sent the item back), `updated`, `external_updated`, `closed_as` once `done` (`completed`, `duplicate`, `merged` or `wont-do`) with `superseded_by` for the two that point at another item, and optionally the backlog fields `backlog_order`, `appetite`, `blocked_by`. Every artifact type has a schema in `schemas/` and a template in `templates/`. Artifact files are created only through `/factory-new`, and `scripts/artifact-check.sh` validates them at every gate and before every commit of the notes repo ([standards/artifacts.md](../../standards/artifacts.md)).

`scripts/manifest.sh get`, the reader that `claim.sh`, `checkpoint.sh`, `resume.sh`, `sync-check.sh` and `tracker-gh.sh` use, runs `factory manifest get` (factory#168). `manifest.sh`'s own subcommands (`advance`, `reopen`, `close-unfinished`) keep their internal shell reader until a later slice, and `factory preflight` and the one-off `artifact-migrate.sh` read the lines they need directly. It decodes the frontmatter as YAML and **refuses what it can't read**, with exit 2 and its own message: an unreadable or empty file, one with no frontmatter, a frontmatter that doesn't decode or repeats a key, a key the schema lacks, and a value that is a mapping (such as `stages`). Before #168 the shell read each of these as empty, with exit 0 (#110). A list of scalars prints in flow form, `[a, b]` (`factory manifest --help`).

1. An entry skill reads the manifest and `factory.yaml`, and loads the stage contract: inputs, output template, skills, permissions, gate, next stage.
2. A stage ends only through its gate; the agent writes the output, runs the gate, then advances the manifest.
3. The handoff is the artifact, never the conversation. A fresh session can resume from the manifest alone.
4. A compiled execution prompt is an artifact with its own id; the executor writes back a run report linked to it.
5. The tracker carries the stage too, so status is visible outside the repo. The manifest owns the stage and the tracker mirrors it, through the adapter's `set stage` operation (`adapters/tracker.md`). Everything else on the tracker (body, comments, an answered decision) is the tracker's own data: sync it before acting.

Later: a per-terminal-tab status line (project, stage, current artifact) generated from the manifest, and a fixed, low-noise output format per stage (tables, diagrams).

## 5. Stages

### 5.1 Context ("grow the elephant")

Two flavours, one output. Input: a ticket, or an idea. Work: code genealogy on latest main, data queries, observability. Output: a context packet plus evidence records; dossier created or updated when the feature warrants it. Backward edge: a findings artifact when evidence contradicts the ticket. Gate: the agent states checkable predictions that hold against main and live data; every claim is cited; unknowns are listed.

### 5.2 Spec

Output: problem, proposed solution, test plan, measurement plan, definition of done. Escalates to an ADR (MADR format) past a written threshold: new components, schema changes, cross-team contracts. Measurement items are runnable queries, each with a baseline from 5.1, an expected value, an observation window and the environment where it is verified. Every section is present for every change; low-risk changes may say "none" with a reason. Goldfish review runs here.

### 5.3 Split

Tickets of one to two days. Gates: each ticket's definition of done names an artifact whose state changes; independently deployable and revertible; one kind of change per ticket (structure vs behaviour); breaking changes split into expand, migrate, contract; flag wherever behaviour changes.

### 5.4 Execute

Prompt compiled from template + ticket + spec. TDD with proof: failing test output and commit recorded before the green commit. Smell review (Refactoring Guru). Verifies pre-merge items of the definition of done. Output: PR from template. Inside `factory run` (factory#141) each attempt is a coordinator child: the coordinator claims the item for the child's session before the launch and releases it after, runs the gate and `factory iteration` itself, and after a review FAIL continues the same executor (`run-attempt --resume`) or starts a fresh one, as `internal/continuation` decides (rule 7 b).

### 5.5 Review

Step zero grades the spec source (ticket or PR description); a missing definition of done is a finding. Diff stat, then full diff, candidate verification loop, rollout safety, data validation. Findings: critical / important / nice-to-have, with "raise the bar" kept as a separate list. Own PRs are reviewed in a fresh session given the spec, the diff and the PR body (#125). Inside `factory run` the reviewer is always a new child with no session persistence, given the handed set (`factory review-folder`); the coordinator commits its `review.md` on the reviewed head (refused when the branch moved during the review) and runs `factory iteration`; an agent merge takes only that review commit on the reviewed head (factory#201). The local branch moves by fast-forward only, never when checked out.

### 5.6 Verify (test, then production)

Triggered by the deploy event, not by memory. Runs the measurement plan for that environment. Outcomes: pass, fail, inconclusive. Rollback criteria are written before production. Results go out through the communication layer.

## 6. Cross-cutting layers

- **Evidence records:** question, exact query, raw output, meaning. Required for every data access.
- **Goldfish gate:** no context by design; may only object by pointing at a cited claim; at most three objections, ranked; triaged (critical, high, low) before anything returns to the context agent; acceptance rate tracked.
- **Communication:** every sentence states a sourced fact, a decision or an ask; the audience is named; the draft is checked against the thread.
- **Sync:** vault notes store the external "updated" timestamp; agents sync before acting; writes go to the external system first, then are pulled back.

**Review lenses.** Book knowledge enters review as specific questions Alexis distils himself, never as an agent's summary of a book. Example lens from *Designing Data-Intensive Applications*: what happens on retry; is the write idempotent; what is the ordering guarantee; what if two writers race; which store is the source of truth. The shared "not worth raising" filter (pre-existing and untouched, style without correctness impact, speculation not confirmed against the code) applies to both the goldfish and PR review.

**PR review additions.** Step zero grades the spec source (ticket, or PR description for teammates' work). "Raise the bar" is a separate list from blocking findings. Own PRs: full-context review against the spec, plus a short fresh-session check for critical findings.

## 7. Security

- **No secrets in any repo.** Adapters read credentials from the environment or a secret manager. gitleaks runs as a versioned pre-commit hook and a required CI check; GitHub secret scanning and push protection are on.
- **Read-only by credential, not by promise.** The context stage uses a dedicated viewer service account through impersonation, with no key files; a script that only behaves read-only is not enough.
- **Query budgets.** Statement timeout on every agent connection (5 minutes, then stop and optimise or hand to a human); `EXPLAIN` before large scans; row limits on exploratory queries.
- **Polite tenant in shared environments.** Dedicated role and connection limits for agents; heavy agent and analytics reads go to replicas or the warehouse. This does not change application read routing.
- **MCPs as declared dependencies.** Each MCP is listed with name, version, scope and read/write; a stage gets only the MCPs its contract names.
- **Redaction is a gate.** Evidence records, issues and PR text pass redaction (project numbers, billing IDs, IPs, tokens, personal data) before they are committed, because the repos are public. They also pass the public-boundary check (`scripts/public-artifact-check.sh`): no vault paths, wiki-links, local file paths or vault note names.
- **Hooks and checks are never disabled, in any copy.** Not in a worktree or a throwaway test repo either; checks are tested against fixtures. CI's gitleaks scan is the server-side backstop: it runs the same `scripts/gitleaks-scan.sh history` as `make scan`, so it fails on fewer commits scanned than exist and on a shallow clone (v0.6). A rule, not a check, because an agent's local git config is out of a check's sight. Standard: `standards/hooks-and-checks.md`. (v0.5, from a correction.)
- **A fresh child gets an explicit allowlist and nothing else.** `factory run-attempt` (factory#137, #82 D1, D2, D4, D10) runs one attempt as one headless `claude -p` child.
- **An attempt has a wall-clock limit; an item has one too.** With `--stage`, `--manifest` and `--run-started`, `factory run-attempt` (factory#138, #82 D6, spec D1-D8) adds a soft limit and a hard one. Soft is the earlier of the stage's `clock_minutes` from launch (execute 90, review 45) and `run.item_minutes` (240) from the item's first claim in the run; there a PreToolUse hook (`factory hook clock`, behind a wrapper file in the attempt's snapshot, in the attempt's own `OUT/overlay.json`, never the user settings) denies every call but a claim release or a checkpoint. Hard is soft plus `run.grace_minutes` (3); there the coordinator's watchdog sends SIGTERM to the child's process group, then SIGKILL after 10 s. Claude Code starts every Bash and hook command as the leader of a new session, outside that group, so a process a command backgrounds would outlive the kill: the child runs each command through a shell prefix (`CLAUDE_CODE_SHELL_PREFIX`, the path of a wrapper in the snapshot that runs `factory shell-prefix`) that records the command's session, and the coordinator signals the processes of a recorded session with the group, and again at the end of every attempt (factory#192). A session id is a pid and can come back as an unrelated session once the session's last process exits, so the coordinator reads the records and the process list once a second while the child runs, and signals only a process that started while its session was the child's: from the record until no process was seen in the session, or its id was seen reused (review 1 F1). A job left in the background keeps the session, so what it starts long after its command returned is signalled too (factory#209). Two cases are taken for the child's and aren't, both accepted by Alexis: the last process exits, and before the next read, about a second later, the id goes to an unrelated session whose own leader has exited by then ([decision](https://github.com/ae-lexs/ai-software-factory/issues/209#issuecomment-7998321871)), or whose leader started within 5 seconds of the record ([decision](https://github.com/ae-lexs/ai-software-factory/issues/209#issuecomment-7999293868)). Every session of the child runs a SessionStart hook (`true`) through the prefix, so an attempt that ends with no record had no prefix in effect. A sweep that fails, a failed read while the child ran, or an accepted child with no record refuses the attempt. The coordinator logs `run (attempt)` rows from its own clock, releases a claim the child left, parks the item at the item limit, and refuses an attempt past `retry_budget` without Alexis's override line (an attempt stopped at its limit counts). The hook binary fails closed: every failure it sees, a refused pin included, exits 2. A hook Claude Code can't run (a timeout, an exec failure, a signal) lets the call through; the watchdog is the backstop. So before it starts a child, run-attempt runs the prefix and every hook of the user settings and the attempt's overlay with a canary input, as Claude Code would, and refuses, naming the command, when one can't run or doesn't give the expected answer: #192's first prefix was a command line, which Claude Code 2.1.353 ran as one file name, so every hook exited 127 and the deletion guard was skipped (factory#210). It also refuses when the deletion guard is not in those settings under PreToolUse with a matcher that covers Bash, since a guard that is missing or never matches gives no wrong answer to catch; it runs the hooks with the settings' `env` and the guard from a second folder too; and it copies the guard into the attempt's overlay, because Claude Code silently drops every hook of a settings file that holds one invalid value (factory#212). A row or a claim release that can't be written stops the attempt (no launch row, no child) or leaves it unrecorded, and says so. A signal to the coordinator stops the child's whole group; a SIGKILL of the coordinator can't be caught, and macOS has no parent-death signal. Targets (`target_minutes`, `run.item_target_minutes`) are not enforced; they feed metrics/flow.csv's over_target columns.
  - **Session.** The coordinator picks the session id, writes it into the prompt's `Ran in session` field, and refuses the result unless the child reports that id.
  - **Clone and snapshot.** It starts only from a clone that is on `main`, clean, and level with `origin/main`. The child's `FACTORY_HOME` is a read-only detached snapshot of that commit.
  - **Permissions.** Prompts are denied, never answered (`dontAsk`), and never `bypassPermissions`. Only the tools that the stage overlay's allow rules name are available (`--tools`). Settings files in the worktree are not loaded.
  - **Environment.** The child's environment is an allowlist that carries `PUBLIC_ARTIFACT_DENY_FILE` and no API key.
  - **Known limit.** Claude Code approves a read-only Bash command, such as `echo`, without a rule whenever Bash is available. The sandbox overlay (#51) confines Bash.
  - **Sandbox** (`--sandbox reviewer`, factory#51). The launcher adds an OS sandbox block, built from the config file's roots, to a copy of the stage overlay. Bash and every process it starts can't read or write the notes repo, the coordinator scratch or the clone, and can write only the working folder (for a reviewer, its `out/`) and the child's own scratch. There is no network and no excluded command. User settings are never written. `standards/hooks-and-checks.md` gives the scope and what the live run showed.
- **A reviewer reads only what it is handed.** `factory review-folder` (factory#140, #82 D7) builds one folder per review attempt holding the parts `stages.review.scope` names (spec, PR body, diff, the head's tree, earlier reviews, the coordinator's check results) and a copy of the public deny file, plus an overlay that denies Read and Edit on the notes repo, the coordinator scratch and the factory clone and allows writes only in its `out/`. The child runs under `run-attempt --sandbox reviewer --deny-file`, so the same roots hold for Bash. Every root comes from the local config file; none is stored in the repo. What the rules can't name, such as a tracker page, is lens L3: the review lists it and a verdict resting on it is an important finding.
- **An iteration's exit and progress come from the checks, not the agent.** `factory iteration MANIFEST --stage S --head SHA --run-started T --repo-dir DIR` (factory#139, #82 D6) evaluates the stage's exit predicate, a list of names in `factory.yaml` (`stages.execute.exit: [gate-pass, ci-green]`, `stages.review.exit: [review-on-head, no-open-blocking]`) from a fixed set implemented in Go: nothing in the file runs, and an unknown or empty list refuses. `gate-pass` is the gate log's own check (`gate_log_check`), `ci-green` one read of `merge-checks.sh` (at execute with `--late` for each name in `stages.execute.late_checks`, which may finish after execute, never after the merge, #207), and the review predicates read `docs/work/<id>/review.md` on the head and its frontmatter `findings` list, whose `kind` comes from the fixed list in `stages/review.md`. It appends one `run (iteration)` row and prints `next=done|retry|stop`. An iteration **moved** when the head changed, the failing set shrank to a strict subset or the count of open critical and important findings went down, and no open blocking finding repeats a kind reported earlier (IDs restart each round, so counts are compared, not IDs). Two failures in a row that did not move stop the item (N = 2), and so does the attempt cap (`retry_budget`, with Alexis's override line). A check it can't read refuses (exit 3) with no row and no `next`.
- **A stale hook warns.** A branch cut from an old `main` runs that `main`'s hook; `scripts/hook-check.sh` warns at every commit when `main`'s hook files changed after the fork. (v0.6, from a correction.)
- **Cost guard.** A budget alert at 1,000 MXN per month; cost is estimated before every deploy; no always-on infrastructure for learning projects.

## 8. Self-improvement (to define)

Instances are reached by link; patterns are promoted into standards (for example, golden-signals dashboards for every service). A periodic retrospective proposes promotions to standards, skills or gate rules; a human approves each one. Gate metrics drive revisions.

## 9. Pilot plan

Pilot on realtime-messaging-platform (RMP), with GitHub Issues as the tracker.

1. **Phase 1, done:** public `ae-lexs/ai-software-factory` repo, Apache-2.0, gitleaks required on `main`, skeleton PR.
2. **Phase 2, guardrails:** Issues and stage labels on RMP, required CI checks, gitleaks on RMP, `factory-readonly` service account via impersonation, budget alert, ticket and manifest templates.
3. **Phase 3, first work item:** close RMP PR #32 (ListChats per-caller membership fields). The code exists, so this exercises spec, review and verify. M1.4 (Idempotency-Key) follows as the first full run from context.

**Pilot adaptations.** RMP has one dev environment and manual deploy and teardown, with no CD. So verify runs as the last step of a session's deploy, before teardown, and "test then production" collapses to that one environment. Live context reads either pay for a deploy or use committed evidence.

## 10. Sources

Warp, *The Factory Stack* and *Don't vibe code your software factory* · HumanLayer, *12-Factor Agents* and *Advanced Context Engineering for Coding Agents* · Anthropic, *Building Effective Agents* and *Effective Context Engineering for AI Agents* · GitHub Spec Kit · Beck, *Tidy First?* · Humble and Farley, *Continuous Delivery* · *Observability Engineering*, 2nd ed. · *Site Reliability Engineering*, 2nd ed. · Kohavi et al., *Trustworthy Online Controlled Experiments*.

Also: Kleppmann and Riccomini, *Designing Data-Intensive Applications*, 2nd ed. (2026); Nygard ADR format and MADR.

## 11. Open questions

- Severity definitions for goldfish triage, with real examples.
- The ADR threshold, written precisely.
- The adapter interface for each tool type. Tracker: written (`adapters/tracker.md`); the code host, observability, data and flags are still open.
- How the retrospective is scheduled and scored.
- The written PR review standard, committed to the factory repo.
- The per-stage output formats and the terminal status line.
- Refinement of the ownership rule after the pilot.
- The manifest owner field (one owner per work item, claimed per stage), which replaces the prompt's `Ran in session` field as the session record.
