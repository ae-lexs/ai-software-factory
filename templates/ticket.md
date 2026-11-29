<!--
Ticket template v0.4. The spec stage fills it; review grades it in step zero.

Two parts:
1. The ISSUE BODY: the short public shape below. It is written to the tracker
   through the adapter (adapters/tracker.md). It is a public artifact
   (standards/public-artifacts.md): it cites only resources its readers can
   open (issues, PRs, commits, repo files at a commit, published ADRs,
   dashboards), never vault paths, [[wiki-links]], local paths or internal
   notes. Run scripts/public-artifact-check.sh on it before posting.
2. The SPEC: every section, kept with the work item at docs/work/<id>/spec.md,
   from templates/spec.md (v0.4 moved it there so the file carries its own
   frontmatter; create it with /factory-new). The issue links to it when its
   readers can open it.

Public repos: redact project numbers, billing IDs, IPs, tokens and personal data.
-->

# <Title: the outcome, in one line>

## Problem

<!-- Two or three sentences: what is wrong or missing, for whom, how we know. -->

## Decision

<!--
One row per design concern. Cite where it is decided; never choose for Alexis.
Open concerns carry the needs-human-approval label.
-->

| Concern | Decided in | Status |
|---|---|---|
| | <link: ADR §, issue comment, plan item> | cited / needs-human-approval |

## Status

**Stage:** <stage, mirrored from the manifest> · **PR:** <link or "none yet"> · **Next:** <one line>

## Links

<!-- Public resources only: issues, PRs, commits, repo files, published ADRs, dashboards. -->

- 
