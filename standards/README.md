# standards/

The standards that gates check against: pull-request standards, code and test standards, and the principles they come from. 

| Standard | Gates |
|---|---|
| [adr-amendments.md](adr-amendments.md) | ADR changes: every decision-text edit is a dated, versioned amendment with reason, evidence and security flag, and the original kept visible. Checked by `scripts/adr-amendment-check.sh` at review and in CI |
| [public-artifacts.md](public-artifacts.md) | The public artifact boundary: what an issue, comment, PR or published doc may cite. Checked by `scripts/public-artifact-check.sh` at review |
