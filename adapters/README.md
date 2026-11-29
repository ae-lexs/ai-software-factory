# adapters/

Integrations with the external systems that stay the source of truth: the code host, the ticket tracker, the cloud provider, the observability backends. Each adapter states what it reads and what, if anything, it may write. `factory.yaml` `adapters` names the contract and the implementation in use.

| File | What it is |
|---|---|
| [tracker.md](tracker.md) | The tracker contract: ownership, write preconditions, five operations |
| [github-issues.md](github-issues.md) | Tracker implementation with `gh`: GitHub Issues plus a GitHub Project for the stage |
| [jira.md](jira.md) | Tracker mapping stub for Jira Cloud; nothing run |
