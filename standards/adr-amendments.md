# Standard: ADR amendments

An accepted ADR is a record of what was decided and when. It may change, but never silently. Every change to its decision text is an **amendment**: dated, versioned, explained, backed by evidence, flagged for security, and with the original text left visible.

Checked by [`scripts/adr-amendment-check.sh`](../scripts/adr-amendment-check.sh). This standard exists because of a correction: an ADR's decision text and the code it governed disagreed, and the fix had to be an amendment that showed what changed and why.

## What counts as decision text

Everything in the ADR except:

- the bookkeeping lines `- **Amended**:` and `- **Published**:` in the header;
- the `## Changelog` section.

`Status`, `Date` and `Supersedes` lines **are** decision text. A typo fix in the body is an amendment too. That is deliberate: the check can't tell a typo from a decision, and a one-line entry is cheap.

A new ADR is not an amendment. Deleting an ADR fails; supersede it instead.

## The amendment

| Rule | Requirement |
|---|---|
| R1 | A new Changelog row: `\| vX.Y \| YYYY-MM-DD \| … \|` |
| R2 | The row states **Reason:** (plainly, why), **Evidence:** (a URL, `#number` or commit SHA) and **Security change:** `yes` or `no` |
| R3 | Its version is higher than every earlier Changelog version |
| R4 | The new version is in the header's `- **Amended**:` line |
| R5 | The body marks the amended text with `(vX.Y` |
| R6 | No original text disappears. Replaced text stays, struck through with `~~`, next to the new text |

Example (ADR-006 v1.3 in the pilot):

```markdown
~~Reconstruction also runs under the caller's *current* read authorization. …~~ **(v1.3, amended: security change; see the Changelog.)**

**Replay authorization (v1.3).** A replay is authorized against current state, …

| v1.3 | 2026-11-29 | … **Reason:** the v1.2 text allowed a replay to return a result to a caller whose role had changed … **Evidence:** PR #41, `55771b0`; issue #40, decision D5. **Security change:** yes. |
```

## Source of record

When ADRs are written in a private vault and published into the repo, the repo copy is byte-identical to the vault copy. It says so in a `- **Published**:` header line with its version and date, and it names no vault path ([public artifacts](public-artifacts.md)). Amend in the vault first, then publish.

## Where it gates

- **Review**: the check passes on the PR's diff ([`stages/review.md`](../stages/review.md)).
- **CI**: the target repo runs it on every pull request (in the pilot, the `adr-amendment` job).
- **Tests**: `make test` runs [`scripts/tests/adr-amendment-check.test.sh`](../scripts/tests/adr-amendment-check.test.sh): 12 failing cases, each on a named rule, and 4 passing cases.

## Changelog

| Date | Change |
|---|---|
| 2026-11-29 | v0.1. Created: decision text, R1–R6, source of record, gates. |
