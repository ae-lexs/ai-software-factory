# Standard: the public artifact boundary

**The vault is private; what it produces is public.** The factory's working notes (dossiers, briefs, reports, the operator's knowledge base, here called the vault) are private. Everything the factory writes into a shared system is a **public artifact**, even in a private repository: tracker issues and comments, PR titles, bodies and review comments, and published documents.

## The rule

1. A public artifact cites only resources its readers can open: issues, PRs, commits, files in the repository at a commit, published ADRs, dashboards, primary sources.
2. It never cites the vault: no vault paths, no `[[wiki-links]]`, no local file paths, no vault note names, no "see the phase N report".
3. The vault links out to public artifacts. Public artifacts never link back.
4. Detail that only the operator needs stays in the vault. The public artifact carries a short summary and links.

**Why.** A reader who cannot open a reference cannot check the claim it supports, and the factory's rule is that every claim cites evidence a reviewer can see. A private path can also leak names, structure and context that were never meant to be shared.

## The check

`scripts/public-artifact-check.sh FILE...` fails on:

| Pattern | Catches |
|---|---|
| `[[` | Obsidian wiki-links |
| `obsidian://`, `.obsidian/`, `file://` | vault URIs and local file URLs |
| `/Users/…`, `/home/…`, `/private/tmp/`, `/var/folders/`, `~/`, `C:\Users\` | local file paths |
| Each line of `PUBLIC_ARTIFACT_DENY_FILE` | private names: the vault's folder name, its note names, internal labels |

The private-name list lives **outside** the repository (for example, in the vault), because listing those names here would publish them. **The check fails closed without it:** when `PUBLIC_ARTIFACT_DENY_FILE` is unset, empty, not a regular file, or unreadable, it exits 2 and reports nothing clean (Alexis, 2026-11-29). Without the private names it can't tell a clean text from one that names a private note, and a pass would say otherwise. A project with no private names points the variable at a file with no patterns, an explicit choice. **Every input is checked, or none is reported clean** (factory#20): each `FILE` must be a regular, readable file; stdin (`-`, at most once) is read once and every pattern runs on that copy; a grep error, such as an invalid pattern in the deny file, exits 2 instead of counting as no match. Tests: `scripts/tests/public-artifact-check.test.sh`.

It prints the file, line and pattern, never the matched text. A private-name pattern is itself a private name, so its output belongs in the operator's terminal, never in a public artifact.

## Where it is a gate

- **Every stage that writes to the tracker or the code host** runs the check on the text before posting it: an issue body, a comment, a PR body.
- **Review** runs it on the PR body and on every tracker comment written for the work item, and a failure is an important finding ([`stages/review.md`](../stages/review.md)).
- It is part of the **redaction gate** ([DESIGN.md §7](../docs/design/DESIGN.md#7-security)), next to the existing rule for project numbers, billing IDs, IPs, tokens and personal data.

## Shape

[`templates/ticket.md`](../templates/ticket.md) (the issue body) and [`templates/pr.md`](../templates/pr.md) use a short public shape: problem, decision, status, links.

## Changelog

| Date | Change |
|---|---|
| 2026-11-29 | v0.3. Every input is checked or the check exits 2: inputs validated first, stdin read once, grep errors fail closed (factory#20). |
| 2026-11-29 | v0.2. The check fails closed without the deny file (unset, empty, not a regular file, or unreadable: exit 2); a last line without a newline loads; fixture tests; the output note corrected. |
| 2026-11-29 | v0.1. Created: the boundary, the check and where it gates. |
