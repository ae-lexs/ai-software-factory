# Standard: review lenses

A **lens** is one question the review stage asks of every diff, beyond the ticket's own claims. Each lens names what to look for, why it matters, what a reviewer accepts instead, and the severity of a hit. A lens comes from a defect the factory actually met: its case is linked, and it is promoted to a lint or test check once one is cheap enough (each lens says which).

The review stage ([`stages/review.md`](../stages/review.md)) applies every lens to the diff and records each hit as a finding in `review.md` ([template](../templates/review.md), section *Lenses*).

## L1. Generic equality on crypto key types

**Look for:** a key value compared by a generic, structural equality:
- `assert.Equal` or `require.Equal` (testify);
- `reflect.DeepEqual`;
- `cmp.Equal` without an option for the type;
- `==` on key structs.

The key type it is proven for is `*rsa.PrivateKey`. `*ecdsa` and `*ecdh` keys also have an `Equal` method, and the same comparison applies to them as a precaution; whether they hide state is not verified here. `ed25519` keys are plain byte slices, so structural equality on them is correct. This applies in tests as well as in code.

**Why:** a key value carries more than the key. Go's `*rsa.PrivateKey` holds precomputed values, and since Go 1.24 also a hidden FIPS key whose `dP` and `dQ` are big-endian byte slices. The same key built by `rsa.GenerateKey` and parsed back from PEM can store one of those with a leading zero byte, so a structural comparison of two equal keys sometimes fails. In ae-lexs/realtime-messaging-platform#50, three tests failed 4, 7 and 8 times per 1,000 runs this way, and `Unit Tests` failed once in CI with no code change.

**Accept instead:** the type's own `Equal` method, which compares the key material. For `*rsa.PrivateKey`, Go documents that `Equal` "ignores Precomputed values" ([source](https://github.com/golang/go/blob/go1.26.5/src/crypto/rsa/rsa.go#L126-L145)). In testify: `assert.True(t, want.Equal(got), "<which key>")`.

**Severity:** important. A comparison that is only sometimes right is a flaky test now, and a wrong answer in code.

**Promotion to a check:** not yet. The cheapest is a `gocritic` `ruleguard` rule matching `assert.Equal`, `require.Equal` and `reflect.DeepEqual` on these types. It needs the `go-ruleguard` DSL as a module dependency, a build-tagged rules file and a lint-config change, which is a dependency decision for the repo's owner (tracked in the target repo).

## L2. A PR claim without a link to its source

**Look for:** a sentence in the PR body that asserts something checkable (a test passes, a number was measured, a decision was made, a check is green, a file says X) with no link to where a reader can check it: a markdown link, a URL, an issue or PR reference (`#N`, `owner/repo#N`), or a commit SHA.

**Why:** a PR body is what a reader trusts without opening the work. On realtime-messaging-platform, Alexis decided every claim links its source (ae-lexs/ai-software-factory#76, Q4). The repo's PR-body check (realtime-messaging-platform#84) counts links per section and allows a counted `(no link: reason)` escape, but it can't tell a claim from prose.

**Accept instead:** the link; or `(no link: reason)` where the claim truly has no public source, with the reason a reader can judge.

**Severity:** important.

**Promotion to a check:** partly done. `scripts/pr-body-check.sh` refuses a body in which a list item, table row or paragraph has neither a link nor a stated reason, before review 1 (ae-lexs/ai-software-factory#294). It can't open a link. So the lens keeps what needs judgement: does the link show what the claim says, does the reason hold, and does one link cover every claim of a long paragraph.

## L3. Reading outside the handed set

**Look for:** a source the reviewer read that is not in the review folder (`spec.md`, `pr-body.md`, `diff.patch`, `head/`, `earlier/`, `checks/`): an issue comment, a notes file, another branch, a web page. `review.md` lists each in its **Read scope** section.

**Why:** the next reviewer, and the coordinator that acts on the verdict, see only the handed set. A verdict that rests on something outside it can't be checked by them, and the notes repo can hold what the review must not see (ae-lexs/ai-software-factory#140, #82 D7). The review overlay and the reviewer sandbox deny the notes repo, the coordinator scratch and the factory clone; this lens covers what they can't name, such as a tracker page.

**Accept instead:** the source added to the handed set by the coordinator for the next attempt, or the finding restated so it rests only on the handed set.

**Severity:** important when a finding or the verdict rests on the source; nice-to-have when it is listed but not relied on.

**Promotion to a check:** partly done. The deny rules and the sandbox are the structural part (`factory review-folder`, `run-attempt --sandbox reviewer`); what was relied on needs judgement, so this part stays a lens.

## L4. Go that breaks a rule of the Go skill

**Look for:** in a diff that holds Go code, in a repo whose `standards:` block lists the `go` skill, a broken rule of [`skills/go/SKILL.md`](../skills/go/SKILL.md). Follow the skill's review process: the repo's own Go sources first, then its `.golangci.yml`, then each rule as a lens.

**Why:** agents applied the Go handbook from memory, and nothing recorded where a rule came from (ae-lexs/ai-software-factory#149). Each rule now has an ID and a source at a pinned commit, so a finding can be checked by whoever reads it.

**Accept instead:** code that follows the rule; code that follows the repo's own rule where the two differ; or a recorded departure, `// go-skill: <ID>: <reason>` in the code or the same line in the PR body, whose reason holds. The review judges the reason, not just the rule. An unexplained departure is the finding.

**Severity:** a broken invariant is important; a departure from guidance is nice-to-have. The skill's tables give each rule's kind. The finding names the rule's ID.

**Promotion to a check:** partly done. The rules a linter or the compiler can check are under the skill's *Checked by*, with the config line. The rest need judgement, so they stay a lens.

## L5. Terraform that breaks a rule of the Terraform skill

**Look for:** in a diff that holds Terraform, in a repo whose `standards:` block lists the `terraform` skill, a broken rule of [`skills/terraform/SKILL.md`](../skills/terraform/SKILL.md). Follow the skill's review process: the repo's own Terraform sources first, then its `.tflint.hcl` and CI, then each rule as a lens.

**Why:** agents applied HashiCorp's style guide and Google Cloud's best practices from memory, and nothing recorded which guide a rule came from, or which of them fmt, tflint, trivy and validate already enforce (ae-lexs/ai-software-factory#80). Each rule now has an ID and a source by page and heading, at a pin, so a finding can be checked by whoever reads it.

**Accept instead:** code that follows the rule; code that follows the repo's own rule where the two differ (the skill's *Where the sources differ* lists the known ones for RMP); or a recorded departure, `# terraform-skill: <ID>: <reason>` above it or the same line in the PR body, whose reason holds. The review judges the reason, not just the rule. An unexplained departure is the finding.

**Severity:** a broken *must* rule is important; a departure from a *recommended* one is nice-to-have. The skill's tables give each rule's kind. The finding names the rule's ID.

**Promotion to a check:** partly done. The rules `terraform fmt`, `terraform validate` or a tflint rule can check are under the skill's *Checked by*, with the config that turns each on. No new tflint rule (Q8 on #80). The rest need judgement, so they stay a lens.

## Changelog

| Date | Change |
|---|---|
| 2026-12-29 | v0.6. L2: the link itself is checked before review 1; what is left to the reviewer (ae-lexs/ai-software-factory#294). |
| 2026-12-26 | v0.5. L5: Terraform that breaks a rule of the Terraform skill (ae-lexs/ai-software-factory#80). |
| 2026-12-22 | v0.4. L4: Go that breaks a rule of the Go skill (ae-lexs/ai-software-factory#149). |
| 2026-11-29 | v0.1. Created with L1 (generic equality on crypto key types), from ae-lexs/realtime-messaging-platform#50 (Alexis: a review rubric item, or a lint check if cheap). |
| 2026-12-05 | v0.2. L2: a PR claim without a link to its source (ae-lexs/ai-software-factory#76, D5; the link count itself is realtime-messaging-platform#84). |
| 2026-12-12 | v0.3. L3: reading outside the handed set (ae-lexs/ai-software-factory#140, D4). |
