# Tracker adapter: Jira (stub)

**Status: a mapping, not an implementation.** Nothing here has been run. It shows how each operation of the [tracker contract](tracker.md) would map onto the Jira Cloud REST API v3, and what is still open. Verify every call against the API reference before use.

## Mapping

| Operation | Jira Cloud REST v3 | Notes |
|---|---|---|
| **create** | `POST /rest/api/3/issue` with `fields.project`, `fields.summary`, `fields.description`, `fields.issuetype` | Returns `key` (for example `PROJ-123`) and `self`. Then `set stage` |
| **update** | `PUT /rest/api/3/issue/{key}` with `fields.summary` and/or `fields.description` | `description` is Atlassian Document Format (ADF), not Markdown |
| **comment** | `POST /rest/api/3/issue/{key}/comment` with an ADF `body` | Returns the comment `id`; its URL is built from the issue's browse URL |
| **read changes** | `GET /rest/api/3/issue/{key}?fields=updated,status,summary,description,comment` (add `&expand=changelog` for field history). Across items: `POST /rest/api/3/search/jql` with `updated >= "<since>"` | `fields.updated` is the external last-updated timestamp. Comments carry `created` and `author`; filter those after `since` |
| **set stage** | Either a workflow transition (`GET` then `POST /rest/api/3/issue/{key}/transitions`), a single-select custom field `Stage` (`PUT /rest/api/3/issue/{key}`), or `labels` | `done` maps to the workflow's done status |

## Open questions

1. **Stage as workflow status, custom field or label?** A status needs a workflow whose statuses match the factory stages, and only allowed transitions work. A custom field is free to set but invisible to boards that group by status. A label is closest to the GitHub implementation.
2. **Markdown to ADF.** The ticket and PR templates are Markdown. Convert on write (which library?), or keep a plain-text subset?
3. **The work item id.** The Jira key (`PROJ-123`) becomes `docs/work/<id>/`. Is a hyphenated key fine as a folder name everywhere the factory uses it?
4. **Authentication.** An API token with basic auth (Jira Cloud) or OAuth 2.0 (3LO), read from the environment. Jira Data Center uses a different API version and personal access tokens.
5. **The public boundary on Jira.** A private Jira is still a public artifact under the [standard](../standards/public-artifacts.md): the readers are the team, and none of them can open the vault.
6. **Rate limits and pagination** for `read changes` over many comments.

## References

- Atlassian. *Jira Cloud platform REST API v3: Issues*. https://developer.atlassian.com/cloud/jira/platform/rest/v3/api-group-issues/
- Atlassian. *Jira Cloud platform REST API v3: Issue comments*. https://developer.atlassian.com/cloud/jira/platform/rest/v3/api-group-issue-comments/
- Atlassian. *Jira Cloud platform REST API v3: Issue search*. https://developer.atlassian.com/cloud/jira/platform/rest/v3/api-group-issue-search/
- Atlassian. *Atlassian Document Format*. https://developer.atlassian.com/cloud/jira/platform/apis/document/structure/

## Changelog

| Date | Change |
|---|---|
| 2026-11-29 | v0.1. Stub: operation mapping and open questions; nothing run. |
