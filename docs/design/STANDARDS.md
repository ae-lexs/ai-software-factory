# Standards: the target repo's rules win

**Status:** v1.6, committed by #76; §2.2 F1, F2 and §4.2 amended by #77, §4.1 by #149. Q1–Q6 decided by Alexis on 2026-12-05 (§5); the adapter's fields and reader as built are in §4.1 (#76, D1–D5). The rest of §4 is a proposal, tracked on the RMP side as realtime-messaging-platform#81. Read on 2026-12-04 at RMP `main` `d4266a8` and factory `main` (`origin/main` as fetched). Line numbers refer to those commits.

**Trigger.** Agent branches are named `work/<N>`, which ignores the branch names RMP has used since PR #1. Looking closer, the factory replaces or bypasses several RMP standards, and RMP itself claims enforcement that CI does not run. This should be fixed before PR #79 merges.

## 1. Principle (proposed)

1. **The target repo's standards win.** When the factory and a target repo disagree on branch names, commit messages, PR shape, code style or checks, the target repo's rule applies. The factory only adds rules for things the repo doesn't cover (gates, artifacts, public-artifact boundary), and it never replaces a repo rule.
2. **The factory loads the repo's standards through an adapter.** Each repo in `factory.yaml` declares a `standards:` adapter: where its rules live and which command checks each one. Stages read the rules through that adapter, never from text hardcoded in a contract, a skill or a script.
3. **Enforcement order (pstack `/correct`):** architecture first, then types, then a lint or CI check whose error names the fix, then a test, and **docs or agent rules last, only for judgment calls**, because "nothing fails when an agent skips them" ([pstack correct, SKILL.md L17–22](https://github.com/cursor/plugins/blob/a0ddd1a6e4d568ff68fd6a7c3612192808f19c8e/pstack/skills/correct/SKILL.md#L17-L22)). The brief's order left out types; for Go it matters (value objects already do this in RMP).
4. **A skill is a process, not prose.** A rule that can't be a check becomes a skill, written as steps with a verification step and an anti-rationalization table ([agent-skills README: "Process, not prose"](https://github.com/addyosmani/agent-skills); anatomy Overview → When to Use → Process → Common Rationalizations → Red Flags → Verification, [AGENTS.md](https://raw.githubusercontent.com/addyosmani/agent-skills/main/AGENTS.md)).
5. **Written but not enforced is a finding.** Keep a table of each rule and what enforces it ([pstack correct L28–30](https://github.com/cursor/plugins/blob/a0ddd1a6e4d568ff68fd6a7c3612192808f19c8e/pstack/skills/correct/SKILL.md#L28-L30)). A rule whose enforcement column says "CI" when CI doesn't run it is a defect in the rule's document.

## 2. Inventory: every standard, where it lives, what enforces it

Legend: **check** = CI, hook or linter fails the change; **written** = text only; **claimed** = text says CI enforces it, but no CI job runs it.

### 2.1 realtime-messaging-platform

| # | Standard | Source (file:line) | Enforced by | Status | Factory override |
|---|---|---|---|---|---|
| R1 | **Branch names** `<type>/<slug>` (`feat/m1.3-chat-store`, `docs/…`, `fix/…`, `ci/…`, `chore/…`) | **Nowhere.** Practice only: PRs #1–#45 ([PR list](https://github.com/ae-lexs/realtime-messaging-platform/pulls?q=is%3Apr)); `docs/EXECUTION_PLAN.md:125` and `docs/features/chat-list.md:140` cite `feat/` branches | nothing | unwritten | `skills/factory-run/SKILL.md:45` hardcodes `git worktree add -b work/<N>`; `:47` "pushes the `work/<N>` branch"; `factory.yaml:15` "a work/<id> branch" |
| R2 | Conventional Commits, types `feat fix refactor docs test chore perf`, scope = service or component | `CONTRIBUTING.md:364-402` | nothing (no commitlint, no hook) | written | none; agents follow it. But `ci` and `ci(shared)` are used and aren't in the type table (`CONTRIBUTING.md:378-386`) |
| R3 | Squash-merge; the squash message is Conventional Commits | `CONTRIBUTING.md:425-429` | repo setting `squash_merge_commit_title = COMMIT_OR_PR_TITLE` makes the PR title the main commit; nothing checks the title. **Rebase merge is also allowed** in the repo settings | written; settings contradict it | none |
| R4 | Every commit ships working code: compiles, lints, **tests pass** | `CLAUDE.md:27`, `CLAUDE.md:35-37` | nothing per commit; CI checks only the PR head | written | **Direct conflict:** `stages/execute.md:10` requires a committed failing test ("TDD proof … recorded before the green commit"). `CONTRIBUTING.md:425` allows informal branch commits under squash, so the two RMP files disagree with each other too |
| R5 | PR description template: What / Why / How Tested / Trade-offs | `CONTRIBUTING.md:315-329` | nothing (no `.github/pull_request_template.md`) | written | **Replaced:** `stages/execute.md:11` uses the factory's `templates/pr.md` (Summary / Red first / Documents / Verification) |
| R6 | Self-review checklist (Go and Terraform items) | `CONTRIBUTING.md:287-305` | nothing | written | not loaded by any stage contract |
| R7 | Issue template | **none** in RMP (`.github/` holds only `workflows/`) | n/a | absent | the factory's `templates/ticket.md` is the only shape |
| R8 | Clean Architecture layers: domain ← app ← port/adapter | `CONTRIBUTING.md:140-154`, `arch-go.yml`, `docs/standards/GO.md:175` | **claimed** "go-arch-lint + depguard in CI" (`CONTRIBUTING.md:150-154`, `:266`; `GO.md:175`, `:227`). `.github/workflows/ci.yaml` has no arch step; `make lint-arch` (`Makefile:44-46`) isn't in `ci-local` (`Makefile:110`). `depguard` is not enabled in `.golangci.yml:17-39` | **claimed, not enforced** | none |
| R9 | `arch-go.yml` config itself | `arch-go.yml:1-16` | the header says "go-arch-lint configuration" and uses its `components:`/`rules:` schema, but the toolbox installs a different tool, `arch-go` (`docker/dev.Dockerfile:25-26`). Not run in this exploration, so **whether it checks anything is unverified** | suspect | none |
| R10 | SDK isolation: franz-go only in `internal/kafka`, go-redis only in `internal/redis`, Firestore SDK only in `internal/firestore`, Secret Manager only in `internal/secrets` | `CONTRIBUTING.md:158-159`, `:173` | check: `ci.yaml:31` (Firestore). Kafka/redis "CI-enforced" claim rests on depguard, which isn't enabled | partly claimed | none |
| R11 | GCP substrate boundary (no AWS) | `CONTRIBUTING.md:155` | check: `scripts/check-no-aws.sh`, `ci.yaml:20-27` (required) | check | none |
| R12 | `context.Context` first, never stored | `CONTRIBUTING.md:38`, `GO.md:96-115`, `GO.md:265` | check partly: revive `context-as-argument` (`.golangci.yml:60`), `noctx`. **`contextcheck` is claimed** (`GO.md:115`, `:189`, `:222`, `:265`) **but not enabled** (0 matches in `.golangci.yml`) | partly claimed | none |
| R13 | Errors: errcheck, errorlint, wrap with `%w` | `GO.md:71-92`, `:263` | check: `.golangci.yml:20`, `:29` (Go Lint, required); wrapping is review only | check + written | none |
| R14 | gofmt / goimports | `GO.md:245` | check: `.golangci.yml:107-109` | check | none |
| R15 | Go handbook invariants (goroutine ownership, fakes over mocks, no `time.Sleep` in tests) | `CONTRIBUTING.md:256-264`, `GO.md:54-175` | written; review | written | the factory's `standards/review-lenses.md` has one lens (L1); none of these |
| R16 | Proto lint and breaking | `CONTRIBUTING.md:454` | check: `ci.yaml:40-62` (required) | check | none |
| R17 | Integration tests in CI | `CONTRIBUTING.md:458` ("`go test -tags=integration`") | **claimed**: no integration step in `ci.yaml` | claimed, not enforced | none |
| R18 | Terraform: fmt, tflint (naming, documented/typed vars and outputs, module structure), trivy, validate, terraform-docs | `TERRAFORM.md:9-20`, `:298-318`; `terraform/.tflint.hcl:9-37` | check: `ci.yaml:205-268` (Terraform Validate, required; runs only when Terraform files change) | check | none |
| R19 | Providers only in `environments/` | `TERRAFORM.md`, `CONTRIBUTING.md:443` | review only (stated as such) | written | none |
| R20 | Secrets: gitleaks | `CONTRIBUTING.md:465`, `.githooks/pre-commit` | check: hook + `gitleaks.yaml` (required) | check | shared from the factory (header on the hook); consistent |
| R21 | ADR amendments | `CONTRIBUTING.md:494-500`; factory `standards/adr-amendments.md` | check: `adr-amendment.yaml` (required) | check | factory standard, adopted by RMP |
| R22 | Agent bootstrapping: read CONTRIBUTING, GO, TERRAFORM, EXECUTION_PLAN first | `CLAUDE.md:7-14` | nothing | written | the compiled prompt names the spec and packet; whether it names these four files isn't required by any contract |

### 2.2 ai-software-factory

| # | Standard | Source | Enforced by | Status |
|---|---|---|---|---|
| F1 | Conventional Commits, types `feat fix refactor docs test chore perf` (RMP's table), scope = a factory component | `CONTRIBUTING.md` §1 (#77; v1.3 and earlier: not written, `templates/pr.md:10` for PR titles only) | nothing (#77 D1: no commit check); every commit since 2026-11-28 complies anyway | written |
| F2 | Branch `{type}/{issue}-{slug}` (#76 D4; v1.3 and earlier said `work/<N>`) | `CONTRIBUTING.md` §2; `factory.yaml` `standards.branch`, rendered by `scripts/repo-standards.sh branch-name` | the factory computes the name; `scripts/gate-check.sh` and the pre-push hook check the SHA, not the name | written |
| F3 | Shell: ShellCheck against a baseline; mktemp rule | `Makefile:41-43` | check: CI `lint` (required) | check |
| F4 | Tests of the deterministic checks | `Makefile:36-37` | check: CI `test-linux`, `test-macos` (required) | check |
| F5 | Artifacts only through `/factory-new`; schema-valid | `standards/artifacts.md` | check: `scripts/artifact-check.sh` at `advance` and `hooks/notes-pre-commit` | check |
| F6 | Public-artifact boundary | `standards/public-artifacts.md` | check, but run by the agent (`scripts/public-artifact-check.sh`); no CI job on PR bodies or issues | agent-run check |
| F7 | Hooks never disabled | `standards/hooks-and-checks.md` | written ("a rule, not a check") | written |
| F8 | Review lenses | `standards/review-lenses.md` (L1) | rubric at review | rubric |
| F9 | Branch protection | GitHub settings | factory: required checks, **admin enforcement off** | setting |

## 3. Violations in agent work since 2026-11-28

| # | Standard | Violation | Link |
|---|---|---|---|
| V1 | R1 branch names | `work/<N>` on every factory PR: #49 `work/19`, #53 `work/51`, #54 `work/37`, #58 `work/50`, #61 `work/48`, #66 `work/60`, #68 `work/47-evidence`, #69 `work/40-plan-done`, #72 `work/70`, #79 `work/73` | [#72](https://github.com/ae-lexs/realtime-messaging-platform/pull/72), [#79](https://github.com/ae-lexs/realtime-messaging-platform/pull/79) |
| V2 | R1 type in branch | #41 is a `feat(chatmgmt)` PR on branch `docs/work-40-m1.4` | [#41](https://github.com/ae-lexs/realtime-messaging-platform/pull/41) |
| V3 | R2 type definitions | #79 is titled `docs:` ("documentation only", `CONTRIBUTING.md:383`) but adds `internal/errmap/catalogue_test.go`. Under squash this becomes the main commit's type | [#79](https://github.com/ae-lexs/realtime-messaging-platform/pull/79) |
| V4 | R2 scope | `docs(work)` commits on work/73 (`9ea2555`, `8d2e4d4`, the second written in this session); `work` is a factory folder, not a service or component (`CONTRIBUTING.md:390`) | [9ea2555](https://github.com/ae-lexs/realtime-messaging-platform/commit/9ea2555), [8d2e4d4](https://github.com/ae-lexs/realtime-messaging-platform/commit/8d2e4d4) |
| V5 | R2 type table | `ci:` / `ci(shared)` / `ci(gitleaks)` titles (#43, #45, #49) use a type the table doesn't list. Minor: amend the table or use `chore(ci)` as its own example does (`CONTRIBUTING.md:398`) | [#49](https://github.com/ae-lexs/realtime-messaging-platform/pull/49) |
| V6 | R3 squash title | The issue number in the PR title doubles the squash suffix: `… (#70) (#72)` on `d4266a8` | [d4266a8](https://github.com/ae-lexs/realtime-messaging-platform/commit/d4266a8) |
| V7 | R4 every commit green | Red commits fail tests on purpose: `4a49824` (#73), and `21f25fc` on #72 (the test commit before the fix). Also `docs(work)` scope on #72's `e46e051` (V4) | [4a49824](https://github.com/ae-lexs/realtime-messaging-platform/commit/4a49824), [21f25fc](https://github.com/ae-lexs/realtime-messaging-platform/commit/21f25fc) |
| V8 | R5 PR template | #79 body: Summary / Red first / Documents / Verification; no What / Why / How Tested / Trade-offs. #72 is closer (What / Why this shape / Tests / Not in this PR) but no Trade-offs | [#79](https://github.com/ae-lexs/realtime-messaging-platform/pull/79), [#72](https://github.com/ae-lexs/realtime-messaging-platform/pull/72) |
| V9 | R6 checklist | No PR since 2026-11-28 shows the self-review checklist | as V8 |
| V10 | Issue bodies | No RMP rule to violate (R7). They follow the factory's `ticket.md`. Not scanned further in this pass | e.g. [#80](https://github.com/ae-lexs/realtime-messaging-platform/issues/80) |

Not agent violations, but found on the way: R8, R9, R12, R17 (claimed but not enforced) and R3's rebase setting. These pre-date the factory and would let an agent pass CI while breaking a rule the docs call "CI-enforced".

## 4. Proposal

### 4.1 The standards adapter (per repo, in `factory.yaml`)

```yaml
repos:
  ae-lexs/realtime-messaging-platform:
    merge: pull-request
    standards:
      sources: [CONTRIBUTING.md, CLAUDE.md, docs/standards/GO.md, docs/standards/TERRAFORM.md]
      branch: "{type}/{issue}-{slug}"  # decided (Q2): {type} from the commit types, {issue} the work item, {slug} from the title
      commit: conventional             # types and scopes read from CONTRIBUTING.md#commit-conventions
      pr_template: .github/pull_request_template.md   # D3: RMP's five headings (realtime-messaging-platform#84); factory evidence under How Tested; every claim links its source
      issue_template: templates/ticket.md   # the repo has none, so the factory's applies
      red_commit: allowed-on-branch    # decided (Q3): squash-only keeps it off main
      skills: [go]                     # the factory skills the repo's work loads (#149)
```

Stages read rules only through this block. `skills/factory-run/SKILL.md:45-47`, `factory.yaml:15` and `stages/execute.md:10-11` change from fixed text to "the repo's `branch` / `pr_template` / `red_commit`". **As built (#76).** `scripts/repo-standards.sh OWNER/REPO KEY` prints one field; `branch-name OWNER/REPO N TYPE TITLE` renders the pattern. The keys are exactly `sources`, `branch`, `commit`, `pr_template`, `issue_template`, `red_commit` (D1; `gate` and `merge` stay one level up) and, since #149, `skills`. A repo with no block, or a block missing a key, is a refusal whose message shows how to add the block (D1). Values are one line; a multi-line value, a YAML anchor or alias, or an unknown key is refused (D2). The reader is a line allowlist, not a YAML parser (review attempt 3, Alexis's option (a)): inside the repo's entry it knows blank and comment lines, a 4-space `merge:` or `gate:`, a plain 4-space `standards:` and 6-space `key: value` lines under it. Every other line is refused with its line number, among them a one-line-map `standards: {...}`, an unknown key, a line at another indentation and a tab-indented line followed by another of the repo's lines (a tab-indented line after the repo's last line ends `repos:` for the reader and is ignored, not refused; a YAML parser rejects the file anyway; to refuse it is a follow-up); so are a second `standards:` block, a key given twice, a value quoted any way but plain double quotes, and the repo key listed twice under `repos:`, quoted or plain. The factory repo uses the same branch pattern (D4). The per-section link count in PR bodies is RMP's PR-body check (realtime-messaging-platform#84); the factory keeps review lens L2 (D5).

**The `skills` key (#149).** A one-line list of the factory skills the repo's execute and review load, for example `skills: [go]`; `repo-standards.sh OWNER/REPO skills` prints one name a line. Like the other keys it is required. The shell doesn't parse its value: `bin/factory skills FACTORY_YAML OWNER/REPO SKILLS_DIR` decodes it with the YAML library (`internal/skills`, through `internal/yamlio`, ADR-001 D4), and the shell prints the result only after its own line allowlist has passed too. Each of these is a refusal with its own message: a missing key, an empty value or list, a value that isn't a list of distinct names, and a name with no `skills/<name>/SKILL.md`. Reading `skills` needs `bin/factory`; a missing binary, or one older than the subcommand, is a refusal that says `make install`. The other keys need no binary. A skill adds to the repo's rules and never replaces one: where the repo's `sources` differ from a skill's rule, the repo wins (principle 1).

### 4.2 Each standard: check, skill or rubric

Order: architecture → types → lint/CI → test → docs last.

| Standard | Best level | Mechanism | Where |
|---|---|---|---|
| Branch name | architecture | the factory computes the name from the adapter (`scripts/repo-standards.sh branch-name <repo> <N> <type> <title>`, as built in #76); there is no free-text place to type a fixed name | factory |
| Branch name (backstop) | CI | a ruleset or a job that fails a PR whose head ref doesn't match `^(feat|fix|refactor|docs|test|chore|perf|ci)/` | RMP |
| PR title = squash message | CI | a PR-title job (Conventional Commits, type table, scope list); error names the allowed types | RMP |
| Commit messages on branches | none needed (squash-merge repos); written rule (direct-push repos) | under squash they are removed and CONTRIBUTING says they may be informal. ~~In a direct-push repo (the factory) every branch commit lands on `main` as written, so the factory's CONTRIBUTING.md §1 asks for Conventional Commits on every commit; no check reads them (#77 D1)~~ (2026-12-06, #125) The factory is squash-merged too, so its PR title is the commit on `main`; CONTRIBUTING.md §1 asks for Conventional Commits on the PR title and on branch commits; no check reads them | RMP: n/a; factory: `CONTRIBUTING.md` |
| Squash only | setting | turn off rebase merge in RMP | RMP settings |
| Red commit vs "every commit green" | docs (judgment) | resolve the CLAUDE.md conflict in writing (Q3) | RMP CLAUDE.md |
| Layers (R8) | architecture + lint | make `arch-go` / `go-arch-lint` actually run in CI, with a config for the installed tool; enable `depguard` for the SDK rules | RMP |
| `contextcheck` (R12) | lint | enable it, or delete the claim | RMP |
| Integration tests (R17) | CI | add the job, or delete the claim | RMP |
| PR body shape | skill | skill `repo-standards` (#76): render the repo's template with its headings unchanged; the factory's evidence goes under How Tested and Rollout and verification (Q4), not in appended sections | factory |
| Issue body | template | keep `ticket.md`; offer it to RMP as `.github/ISSUE_TEMPLATE` only if Alexis wants humans to use it | factory |
| Go invariants not lintable | rubric | review lenses L2…: goroutine owner, fakes over mocks, no `time.Sleep`, errors handled-or-returned | factory review |
| Terraform | CI | already checked (R18); providers-only-in-environments stays review | RMP |

### 4.3 The skill set

Most of the trigger list should be **checks, not skills**: branch name, PR title, merge strategy, Go lint, Terraform. Skills are only for what a check can't judge.

| Proposed | One skill or several | Why |
|---|---|---|
| `repo-standards` (one skill) | one | Reads the adapter and produces branch name, commit type, PR body and issue body for the repo. One process with a verification step ("run the repo's checks; diff the PR body against the template's headings"). Branch naming, PR and issue are steps in it, not separate skills |
| `go-review` | separate | Judgment rules from GO.md that no linter covers; used at review as a rubric, and its rationalization table is long enough to stand alone |
| `terraform-review` | probably not needed | CI covers almost all of TERRAFORM.md; the remaining rule (providers in environments only) fits as a lens |

Anti-rationalization rows for `repo-standards`, written in advance:

| Excuse | Rebuttal |
|---|---|
| "The factory's own convention is clearer." | The target repo's rule wins (principle 1). Propose a change to the repo instead. |
| "The PR body template doesn't fit a docs PR." | Fill each heading in one line; "None" needs a reason. |
| "Branch names don't matter, squash removes them." | They appear in the PR list, in every manifest and in the docs (`EXECUTION_PLAN.md:125`). |
| "The red commit breaks 'every commit green', but TDD needs it." | That is a recorded exception (Q3), not a judgment made per PR. |
| "CI passed, so it meets the standards." | Check the rule table: R8, R12 and R17 say CI and aren't run. |

### 4.4 How another organization plugs in its own standards

1. Add the repo under `repos:` with a `standards:` block naming its source files, branch pattern, commit convention, PR and issue templates, and the one local command that equals its CI.
2. Run a one-off `standards` inventory (this document's §2 as a template): each rule, its file and line, and what enforces it. Gaps ("claimed", "written") go to the org as issues, not into factory text.
3. The factory refuses to start execute for a repo with no `standards:` block (D1, as built in #76). The block has no `checks` key: the repo's `gate` targets, one level up, are what the factory runs.
4. Factory-only rules (gates, artifacts, public-artifact boundary) stay in the factory's `standards/` and apply on top. When one conflicts with a repo rule, it is a decision for the org's owner, recorded in the adapter (like Q3), never a silent override.

## 5. Decisions

### 5.1 Decided (Alexis, 2026-12-05)

| # | Decision | Recorded consequence |
|---|---|---|
| Q1 | **a.** The target repo's standards win, loaded through a per-repo `standards:` adapter in `factory.yaml` | Factory item: adapter, `repo-standards` skill with an anti-rationalization table, hardcoded `work/<N>` removed |
| Q2 | **a.** Branch pattern `<type>/<issue>-<slug>`, written into RMP's CONTRIBUTING.md and checked | RMP children: branch-name check; branch rule in CONTRIBUTING.md |
| Q3 | **a.** Red commits are allowed on PR branches only; squash-only keeps them off `main` | RMP settings, by Alexis: rebase merge off; squash title = PR title; squash message = PR body |
| Q4 | **a, modified.** RMP's template (What / Why / How Tested / Trade-offs); the factory's evidence (spec link, gate log, review.md) goes under How Tested, not in separate sections. **Added the same day:** a fifth heading, **Rollout and verification** (definition of done, measurement plan, flag, rollback criteria, each linked to the spec), and every claim in a PR links to its source | RMP child (RMP #84): `.github/pull_request_template.md` with five headings plus a heading check. First applied to PR #79 (four headings) |
| Q5 | **Mixed.** Make real checks of depguard, contextcheck, arch-go (first establish whether it checks anything) and the Secret Manager boundary in CI; correct the docs for the pinned-lint and integration-test claims | RMP children, one each |
| Q6 | **a.** Merge #79 as is, title `test(errmap): add the error catalogue and its errmap test`, body in RMP's template | Done 2026-12-05; #79 waits for Alexis to merge |

**Also decided:** every check runs as a make target, called by the local hook, `gate-check` and CI alike, so the three can't drift. The factory gets its own CONTRIBUTING.md.

### 5.2 The questions as asked

| Question | Options | Evidence (links) | Recommendation | What changes if yes |
|---|---|---|---|---|
| **Q1. Principle.** The factory writes its own conventions into skills and contracts, and they replace RMP's where they differ. The question is which side wins on a conflict. **Do the target repo's standards win, loaded through a per-repo `standards:` adapter?** | **a.** Repo wins, through the adapter. **b.** Factory wins, documented. **c.** Case by case | §2.1 overrides on R1, R4, R5; [pstack correct](https://github.com/cursor/plugins/blob/a0ddd1a6e4d568ff68fd6a7c3612192808f19c8e/pstack/skills/correct/SKILL.md) | **a** | `factory.yaml` gains `standards:` per repo; SKILL.md:45-47, `factory.yaml:15`, `stages/execute.md:10-11` read from it; this file is committed as `docs/design/STANDARDS.md` |
| **Q2. Branch name.** RMP's branches were `<type>/<slug>` until the factory switched to `work/<N>` on 2026-11-29. RMP never wrote the rule down. **Which pattern, and is it written into RMP?** | **a.** `<type>/<N>-<slug>` (keeps the issue number for scripts), written in CONTRIBUTING and checked in CI. **b.** `<type>/<slug>` exactly as before. **c.** Keep `work/<N>` and write that into RMP | PRs [#1–#45](https://github.com/ae-lexs/realtime-messaging-platform/pulls?q=is%3Apr) vs #49–#79 | **a** | RMP CONTRIBUTING gains a Branches section; a CI or ruleset check; the factory computes names. PR #79's branch: rename before merge (new PR) or accept as the last `work/` branch (see Q6) |
| **Q3. Red commits.** RMP's CLAUDE.md says every commit passes tests; the factory's execute gate requires a committed failing test first. Under squash-merge the red commit never reaches `main`. **Is a red commit on a PR branch an allowed exception?** | **a.** Yes, on branches only; write it into RMP CLAUDE.md and turn off rebase merge so it can't reach `main`. **b.** No; red proof as a log only, not a commit. **c.** Leave the conflict | `CLAUDE.md:27,35-37`; `CONTRIBUTING.md:425`; `stages/execute.md:10`; repo allows rebase merge | **a** | RMP CLAUDE.md and repo settings change; adapter `red_commit: allowed-on-branch` |
| **Q4. PR body.** RMP's template is What / Why / How Tested / Trade-offs; the factory replaced it with its own. **Whose headings?** | **a.** RMP's four headings first, factory sections (Red first, Documents) after. **b.** Factory template only. **c.** Add RMP's template as `.github/pull_request_template.md` and the factory fills it | `CONTRIBUTING.md:315-329`; `templates/pr.md`; [#79](https://github.com/ae-lexs/realtime-messaging-platform/pull/79) | **a** (c as a follow-up) | `templates/pr.md` becomes an appendix; review checks headings against the adapter's template |
| **Q5. Claimed-but-unenforced checks.** RMP docs say arch-go/go-arch-lint, depguard, contextcheck and integration tests block CI; none runs there, and `arch-go.yml` may not match the installed tool. An agent reads "CI-enforced" and trusts a green head. **Fix the checks, or fix the docs?** | **a.** Make them real checks (one issue each, highest level first). **b.** Correct the docs to say "review". **c.** Mixed: arch + depguard real, the others corrected | R8, R9, R12, R17 in §2.1 | **a** for layers and depguard, **b** for integration until infra exists in CI | New RMP issues; GO.md and CONTRIBUTING claims become true |
| **Q6. PR #79 timing.** The brief says fix this before #79 merges. #79 is docs and a test, green, approved at review. **Does #79 wait for Q1–Q4?** | **a.** Merge #79 as is, with a squash title fixed to `test(errmap): …` (V3); standards work is a separate factory item. **b.** Hold #79, reopen it on a renamed branch with RMP's PR template. **c.** Hold until all of §4 lands | V1, V3, V8 | **a**: renaming a branch means a new PR and a second review for no code change; fix the title, which is what lands on `main` | #79 merges; a factory issue "standards adapter" is filed; RMP issues for Q2/Q3/Q5 |

## References

- pstack `correct` skill, cursor/plugins at `a0ddd1a`: https://github.com/cursor/plugins/blob/a0ddd1a6e4d568ff68fd6a7c3612192808f19c8e/pstack/skills/correct/SKILL.md
- Flavio Copes, *A deep dive into pstack* (authorship: Lauren Tan, @poteto): https://flaviocopes.com/pstack
- Addy Osmani, agent-skills README ("Process, not prose"; anti-rationalization tables): https://github.com/addyosmani/agent-skills
- agent-skills AGENTS.md (SKILL.md anatomy): https://raw.githubusercontent.com/addyosmani/agent-skills/main/AGENTS.md
- Conventional Commits 1.0.0: https://www.conventionalcommits.org/en/v1.0.0/
- GitHub Docs, *About rulesets* (branch name patterns): https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets
- GitHub Docs, *Creating a pull request template*: https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/creating-a-pull-request-template-for-your-repository
- RMP `CONTRIBUTING.md`, `CLAUDE.md`, `docs/standards/GO.md`, `docs/standards/TERRAFORM.md`, `.golangci.yml`, `arch-go.yml`, `.github/workflows/ci.yaml`, `Makefile` at `d4266a8d09c2b210451c41b9779ab1719e7e9dcf`
- Factory `factory.yaml`, `skills/factory-run/SKILL.md`, `stages/execute.md`, `templates/pr.md`, `standards/README.md` at `origin/main`

## Changelog

| Date | Change |
|---|---|
| 2026-12-04 | Draft v0.1: inventory of both repos, overrides, violations since 2026-11-28, proposal, six decisions. Not committed. |
| 2026-12-05 | v0.2: Q1–Q6 recorded as decided by Alexis (§5.1); adapter fields updated to the decisions; one make target per check, shared by hook, gate-check and CI. |
| 2026-12-05 | v0.3: Q4 addition (Alexis): a fifth PR heading, Rollout and verification, and every claim in a PR links to its source (factory#76 comment 7431482170). |
| 2026-12-05 | v1.0: committed by #76 as docs/design/STANDARDS.md. §4.1 matches the adapter as built: no `checks` key (`gate` stays), `pr_template` is `.github/pull_request_template.md` (D3), `issue_template` is a path, a missing block is a refusal (D1), the reader's limits (D2), the factory's own pattern (D4), lens L2 (D5). |
| 2026-12-05 | v1.1: §4.2 and §4.4 match the adapter as built: `repo-standards.sh branch-name`, PR evidence under the repo's headings (Q4), no `checks` key (#76 review F5). |
| 2026-12-05 | v1.2: §4.1: the reader accepts only the lines it knows in a repo's entry and refuses the rest, with the line number (#76 review N1-N3). |
| 2026-12-05 | v1.4: §2.2 F1 and F2 point to the factory's new CONTRIBUTING.md and the `{type}/{issue}-{slug}` pattern; §4.2's branch-commit row is qualified for direct-push repos (#77). Earlier text kept in the rows. |
| 2026-12-05 | v1.3: §4.1 says what the reader does with a tab-indented line after the repo's last line today: it is ignored, not refused (#76 limited verification V2). |
| 2026-12-22 | v1.6: §4.1: the `skills` key, decoded by the Go binary (#149). |
| 2026-12-06 | v1.5: §4.2's branch-commit row: the factory is squash-merged too (#125; Alexis, 2026-12-06). Earlier text struck through in the row. |
