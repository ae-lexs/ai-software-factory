# standards/

The standards that gates check against: pull-request standards, code and test standards, and the principles they come from. 

| Standard | Gates |
|---|---|
| [adr-amendments.md](adr-amendments.md) | ADR changes: every decision-text edit is a dated, versioned amendment with reason, evidence and security flag, and the original kept visible. Checked by `scripts/adr-amendment-check.sh` at review and in CI |
| [public-artifacts.md](public-artifacts.md) | The public artifact boundary: what an issue, comment, PR or published doc may cite. Checked by `scripts/public-artifact-check.sh` at review |
| [hooks-and-checks.md](hooks-and-checks.md) | Hooks and checks are never disabled, in any copy; test them against fixtures. A rule, not a check (an agent's local git config is out of a check's sight); CI gitleaks is the server-side backstop. From a correction |
