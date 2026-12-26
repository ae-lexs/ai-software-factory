---
type: environment       # schemas/environment.schema.yaml (standards/artifacts.md)
schema_version: 1
project: <owner/name>
environment: <environment>
events: <the deploy events file, relative to this file>
window: null            # the open window, or null
next_window: null       # YYYY-MM-DD, or null: not scheduled
---

# <owner/name>, environment <environment>

<!--
Environment manifest v0.1 (#24 D6, #266). One file per environment, at
<work root>/../env/<environment>.md. The frontmatter is the present: who is using
the environment now. The body is the audit trail: one section per window,
appended, never rewritten. IDs, IPs, tokens and phone numbers are never written
here. `factory train pending` reads the frontmatter.
-->

## Windows
