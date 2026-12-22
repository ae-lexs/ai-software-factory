# standards/

The standards that gates check against: pull-request standards, code and test standards, and the principles they come from. 

| Standard | Gates |
|---|---|
| [CONTRIBUTING.md](../CONTRIBUTING.md) | The factory's own conventions: commit types and scopes, the branch pattern, the pull-request flow (no longer direct-push, #105), red commits, checks as make targets, hooks. Each rule names what enforces it or says "enforced by nothing". First in the factory's `standards.sources` (#77) |
| [adr-amendments.md](adr-amendments.md) | ADR changes: every decision-text edit is a dated, versioned amendment with reason, evidence and security flag, and the original kept visible. Checked by `scripts/adr-amendment-check.sh` at review and in CI |
| [public-artifacts.md](public-artifacts.md) | The public artifact boundary: what an issue, comment, PR or published doc may cite. Checked by `scripts/public-artifact-check.sh` at review |
| [artifacts.md](artifacts.md) | Artifact types: a schema and template per type, files created only through `/factory-new`, unknown keys fail. Checked by `scripts/artifact-check.sh` at every gate (`manifest.sh advance`) and before every notes-repo commit (`hooks/notes-pre-commit`) |
| [review-lenses.md](review-lenses.md) | Questions the review stage asks of every diff, each from a defect the factory met: L1, generic equality on crypto key types (from realtime-messaging-platform#50); L2, a PR claim without a link to its source (#76); L3, reading outside the handed set (#140); L4, Go that breaks a rule of the [Go skill](../skills/go/SKILL.md) (#149). A rule applied at review, not yet a check; each lens names its promotion path |
| Standards adapter ([docs/design/STANDARDS.md](../docs/design/STANDARDS.md), skill [repo-standards](../skills/repo-standards/SKILL.md)) | A target repo's own standards win: each repo's `standards:` block in `factory.yaml` names its sources, branch pattern, commit style, PR and issue templates, red-commit rule and the factory skills its work loads (#149). Read only through `scripts/repo-standards.sh`, which refuses a missing block or key, an unknown key, a multi-line value or an anchor (#76) |
| [hooks-and-checks.md](hooks-and-checks.md) | Hooks and checks are never disabled, in any copy; test them against fixtures. Its Known failure classes (K1-K5) are read by every execute before it writes code (#96). A rule, not a check (an agent's local git config is out of a check's sight); CI gitleaks is the server-side backstop. From a correction |
