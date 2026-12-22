# AI Software Factory

A portable, open-source software factory: a pipeline of agent stages, defined as code, that takes work from a ticket or an idea to a verified production change. It is meant to run the same way on any machine and to be applied to any project that is designed and built as a full application. The first project it is applied to is the [Realtime Messaging Platform](https://github.com/ae-lexs/realtime-messaging-platform).

## Status

**Design phase.** This repository holds the folder layout, the six stage contracts in [`stages/`](stages/) with `factory.yaml` pointing to them, the templates for every stage's artifact in [`templates/`](templates/), an [adoption guide](docs/ADOPTING.md), and secret scanning. There is no engine: agents read the contracts and follow them. The design lives in [`docs/design/DESIGN.md`](docs/design/DESIGN.md). The first milestone is a walking skeleton: a factory file that defines only the context stage, run on one real ticket.

## Principles

These principles are drafted from the project brief. Where they differ, the [design doc](docs/design/DESIGN.md) is authoritative.

**Alexis owns essential design decisions.** In any decision section, an agent may present options, evidence and trade-offs, and may flag a missing decision. It may never choose an option or write "we decided". When the decision already exists in an ADR or the execution plan, the agent cites it and the gate passes without asking. When the agent sees a new design concern, it marks it **needs human approval**, which blocks the gate until Alexis answers. (v0.1 of this rule; it will be refined.)

**The factory is code.** YAML (`factory.yaml`) defines the structure: stages, their inputs and outputs, permissions, MCP scopes, gates and triggers. Markdown defines the skills, templates, standards and principles. Changing how the factory works means changing a file in review, so every change can be compared and measured. At first the YAML is a contract that agents read, not something an engine runs.

**State lives in artifacts, not in conversations.** Each work item has a manifest with its current stage and links to its artifacts. An entry skill reads the manifest and loads that stage's contract. The handoff between stages is always an artifact, never a chat history.

**A stage ends only when its gate passes.** The stages are context, spec, split, execute, review and verify. Each one states what "done" means for it, and the next stage starts from the artifacts the last one produced.

**Every claim cites its evidence.** Every data access leaves an evidence record: the question, the exact query, the output and what it means. A reviewer that sees only the artifacts, not the conversation, can object only to claims that cite evidence.

**Least privilege, per stage.** Each stage gets only the permissions it needs. Everything before execution is read-only. Queries have time and row limits, heavy reads stay off primary databases, and no credentials ever live in this repository.

**External systems stay the source of truth.** The code host, the ticket tracker and the cloud provider own their data. The factory syncs with them and does not keep a competing copy. One exception: a work item's **stage** belongs to its manifest, and the tracker mirrors it ([`adapters/tracker.md`](adapters/tracker.md)).

**The vault is private; what it produces is public.** Tickets, PRs, published docs and comments are public artifacts, even in private repositories. They cite only resources their readers can open (PRs, commits, published ADRs, dashboards), never vault paths, wiki-links or internal notes. The vault links out to them; they never link back. A check enforces it at review ([`standards/public-artifacts.md`](standards/public-artifacts.md)).

**Every correction becomes a check.** Agents will make mistakes. Each correction becomes a deterministic check where possible, proven by a failing case. Where it can't, it becomes a review rubric item with the reason recorded. Each phase report lists the corrections received and what each became.

**Reproducible anywhere.** Everything runs in Docker. The host needs Docker, git and make, nothing else.

## Layout

| Path | Holds |
|---|---|
| `factory.yaml` | The factory's structure: stages, their contracts, next stage and permission (other keys still stubs) |
| `stages/` | One contract per stage |
| `skills/` | Markdown skills agents load |
| `templates/` | Artifact templates: manifest, context packet, ticket, compiled prompt, PR, review, verify report |
| `standards/` | The standards gates check against |
| `adapters/` | Integrations with external systems: the tracker contract and its GitHub Issues and Jira mappings |
| `scripts/` | `gitleaks-scan.sh` (hook and `make scan`), `public-artifact-check.sh` (the public-boundary check), `adr-amendment-check.sh` (the ADR amendment check), `session-check.sh` (the fresh-session check), `hook-check.sh` (warns on a stale hook); tests in `scripts/tests/` (`make test`) |
| `docs/design/` | The design doc |
| `docs/adr/` | Architecture decision records (MADR), published from the source of record |
| `docs/ADOPTING.md` | How to set the factory up in a new project |

## Security

- **gitleaks** scans for secrets on every pull request and every push to `main` (`.github/workflows/gitleaks.yaml`). Its check is required to merge.
- **Locally**, run `make hooks` once per clone to scan staged changes before each commit and to gate each push: a push to `main` needs a `scripts/gate-check.sh` PASS log for the pushed SHA, and once it is accepted `make ci-local` is skipped; a push to any other ref runs `make ci-local` (the tests and ShellCheck, as CI does). Run `make scan` to scan the full history. Both run the same pinned gitleaks container through `scripts/gitleaks-scan.sh`, which works from a git worktree and fails closed: a gitleaks error, or a scan that read nothing when there was something to read, fails the commit. CI's gitleaks job runs the same script, so it has the same guards, plus one for a shallow clone. The hook also warns when the branch runs an older hook than `main` (`make hook-check`).
- GitHub **secret scanning** and **push protection** are enabled on this repository.
- `.gitignore` excludes environment files, gcloud and Application Default Credentials files, and logs outside `docs/`.

## Sources

1. Warp. *The Factory Stack*. https://www.warp.dev/blog/the-factory-stack
2. Warp. *Don't vibe code your software factory*. https://www.warp.dev/blog/build-production-software-factory
3. HumanLayer. *12-Factor Agents*. https://github.com/humanlayer/12-factor-agents
4. HumanLayer. *Advanced Context Engineering for Coding Agents*. https://www.humanlayer.dev/blog/advanced-context-engineering
5. Anthropic. *Building Effective Agents*. https://www.anthropic.com/engineering/building-effective-agents
6. Anthropic. *Effective Context Engineering for AI Agents*. https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents
7. GitHub. *Spec Kit*. https://github.com/github/spec-kit
8. Beck, Kent. *Tidy First? A Personal Exercise in Empirical Software Design*. O'Reilly, 2023.
9. Humble, Jez, and David Farley. *Continuous Delivery: Reliable Software Releases through Build, Test, and Deployment Automation*. Addison-Wesley, 2010.
10. Majors, Charity, Liz Fong-Jones, and George Miranda. *Observability Engineering*, 2nd ed. O'Reilly, 2026. https://www.oreilly.com/library/view/observability-engineering-2nd/9781098179915/
11. Beyer, Betsy, et al. *Site Reliability Engineering*, 2nd ed. O'Reilly, 2026. https://www.oreilly.com/library/view/site-reliability-engineering/9798341607675/
12. Kohavi, Ron, Diane Tang, and Ya Xu. *Trustworthy Online Controlled Experiments: A Practical Guide to A/B Testing*. Cambridge University Press, 2020.
13. Kleppmann, Martin, and Chris Riccomini. *Designing Data-Intensive Applications*, 2nd ed. O'Reilly, 2026. https://www.oreilly.com/library/view/designing-data-intensive/9781098119058/

## License

[Apache License 2.0](LICENSE). See [NOTICE](NOTICE). The copied handbook chapters in [`third_party/go-senior-level-handbook/`](third_party/go-senior-level-handbook/SOURCE.md) are under the MIT License.

## Changelog

| Date | Change |
|---|---|
| 2026-11-29 | v0.8. CI gitleaks runs `scripts/gitleaks-scan.sh history` (count and shallow-clone guards, 7 tests); stale-hook check (`scripts/hook-check.sh`, 7 tests); DESIGN v0.6. |
| 2026-11-29 | v0.7. Fresh-session check (`scripts/session-check.sh`, 8 tests; `Ran in session` in the compiled-prompt template v0.3); hooks-and-checks standard and execute limits 5–6; retired `stage:*` labels noted; DESIGN v0.5. |
| 2026-11-29 | v0.6. Corrections principle; ADR amendment standard and check, with tests; stage mirror is the Project `Stage` field (labels retired); report template lists corrections received. |
| 2026-11-29 | v0.5. Public artifact boundary (principle, standard, check, review gate); tracker adapter contract with GitHub Issues and a Jira stub; gitleaks works from a worktree and fails closed. |
| 2026-11-29 | v0.4. Manifest log written at every stage close; documents as a gate (ticket, context, review); five templates; adoption guide. |
| 2026-11-29 | v0.3. Stage contracts and `factory.yaml` stages; manifest records gate evidence per stage. |
| 2026-11-28 | v0.2. Ownership principle added; principles marked as drafted from the brief. |
| 2026-11-28 | v0.1. Skeleton: README, design placeholder, `factory.yaml` stub, folder READMEs, gitleaks. |
