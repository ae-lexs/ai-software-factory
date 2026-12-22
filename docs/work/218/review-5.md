---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#218
created: 2026-12-22
findings:
  - {id: F1, severity: important, kind: other, status: open}
  - {id: F2, severity: important, kind: fail-open, status: open}
  - {id: F3, severity: important, kind: fail-open, status: open}
  - {id: F4, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F5, severity: nice-to-have, kind: other, status: open}
  - {id: F6, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 218: review against the ticket

**Spec source:** issue #218. **Diff:** PR #227, `main...7523d38fc8e73f05d438c4801eb04882077690e8`. Planned PR 3 of 3: part (c), done-when 6 to 8, and the texts that PR #226's last review left open (its N1 and N3). Parts (a) and (b) are not graded.
**Reviewer:** independent Claude agent, 2026-12-22, fresh context: the handed set only. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Problem with evidence, done-when, scope and class are present; the test plan is done-when 8. No measurement plan |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | Done-when 7 leaves the reference/source distinction to this PR's design. The PR body states it |
| Definition of done: each item tagged and naming an artifact; Documents row present | Done-when 6 to 8 are testable. Not tagged, and no Documents row; the PR body's Documents table is used below |

**Grade:** usable as is for part (c).

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| The rule | `internal/prompt/source.go`, `internal/prompt/prompt.go` | yes |
| Tests and evidence | `internal/prompt/source218_test.go`, `docs/work/218/red-4.log`, `red-4b.log` | yes |
| Documents | `stages/execute.md`, `internal/runattempt/runattempt.go` (help), `internal/run/cmd.go` (help), `internal/netcall/netcall.go` (help), `scripts/tracker-gh.sh` (header), `adapters/github-issues.md` | yes |
| Pin | `factory.yaml` 0.30.0 | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `ba169bd` | `docs/work/218/red-4.log`: seven specs pass that should be refused, #149's line among them | yes, before `1b3716e` |
| `7b17123` | `docs/work/218/red-4b.log`: a list under a bare `Sources:` line passes | yes, before `7523d38` |

With the rule returning nothing, the refusal tests fail; with only the list rule removed, only its case fails.

## Claims checked against the diff

| Claim | Where it holds | Result |
|---|---|---|
| A source is refused before any launch, and the reason names the URL and the line | `Check` and `sources` (`internal/prompt`), `checkPromptText` (`internal/runattempt`). The line was the URL's in every refusal I produced | holds for the shapes seen |
| "any URL on a line labelled `Source:` or `Sources:`, or in the list right under" a bare one | `sourceLabelRE`, `itemRE` | **partly (F2, F3)** |
| "a URL that is the object of a reading instruction" | `readURLRE` | **does not hold, both ways (F1, F2)** |
| "every other link" passes as a reference | `readURLRE` | **does not hold (F1)** |
| "passes because the child can read it": the line names a path the tree holds | `copyInTree` | **does not hold: any path in the tree counts, not only a copy (F3)** |
| What it doesn't see: a source named some other way, or a list under a "Sources" heading | both pass | holds, but the list is too short (F2, F3) |
| #149's stored prompt is refused at line 39; none of 759 issue lines is refused | the prompt and the issues aren't in the handed set | not verified; #149's line itself is a test case and is refused |
| `factory run --help`: which calls a signal stops | `shEnv` (`internal/run/exec.go`) | holds, measured below |
| Exit codes at the limit and on a signal | `scripts/tracker-gh.sh`, `internal/netcall` | holds, measured below |
| Gate and native race run pass on `7523d38` | both logs in the handed set | holds |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 6 | Refuses a prompt that tells the child to read a URL it can't open; names the URL and the line | Works for the tested shapes. Common reading instructions and labelled sources pass (F2, F3) | **no** |
| 7 | A link that is only a reference still passes | A parent or decision link is refused when the line before it starts with a reading verb and has no full stop (F1) | **no** |
| 8 | Tests, red first, for #149's shape and for reference-only links | `red-4.log`, `red-4b.log`, `source218_test.go` | yes |
| D | Documents | The corrected texts match the code. Small gaps in F4 | yes, with F4 |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | claims link commits or logs; the local scan and logs carry a reason |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | no goroutine, context, error or interface change; the `//nolint` moved with its reason |

Failure classes K1 to K5 (`standards/hooks-and-checks.md`): K1 is F2 and F3, an unexpected shape read as "nothing to refuse". K2 to K5: not touched.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important | other | **Plain citations are refused, which stops the item (done-when 7).** `readURLRE` lets up to 80 characters, line breaks and list markers included, stand between the verb and the URL, and stops only at `.`, `;`, `\|`, `(` or `[`. So a verb reaches a link in the next item or paragraph, and any words in between are allowed. The verbs also match as nouns and adjectives | Through `Check`; the first case also through `checkPromptText` with the real execute overlay. Refused: **(a) across items or paragraphs:** `- Read the config` then `- Parent: URL`; the same then `- Decided in [#79](URL)`; `Read the config`, blank line, `Parent: URL`. **(b) not a verb:** `Open questions: [#79](URL)`, also in bold; `- Open concern: URL`; `Open issue: URL`; `Open since 2026-12-01: URL`; `- Follow up: URL`; `Fetch timeout, seen in [x](URL)`; `Read errors fail closed, as in URL`; `Copy changes only, per [#12](URL)`; `Clone creation is covered by [#12](URL)`; `fetch both hung, see URL` after "and". **(c) another object:** `Read the config, as decided in URL`; `Read the config as [decided](URL)`; `Follow the naming decided in [#79](URL)`; `then open a PR like URL`. **(d) what the code must do, not the child:** `The CLI should fetch URL with a limit`; `The server must open URL in the test`; `should open URL`; `must follow a redirect to URL`. **(e) provenance:** `Source: Alexis, 2026-12-21, [comment](URL)` and `Source: ` with an issue of the item's own repo; this follows from the stated design | open. Not a safety finding: it fails closed |
| F2 | important | fail-open | **Common ways to send the child to a URL pass (done-when 6).** The PR body and the help say a labelled line and the object of a reading instruction are refused, and name neither gap | Passed: **(a) reading instructions:** `Before coding, read URL`; `Always read URL`; `Also read URL`; `Carefully read URL`; `You can read URL`; `Start by reading URL`; `Read: URL`, also in bold; the task item `- [ ] Read [x](URL)`; a full stop inside the object, `Read the v1.2 handbook at URL` and `Read the handbook v1.2: [x](URL)`; `Read the handbook (URL) before you start`; `Read [x][1]` with `[1]: URL`. **(b) labelled:** `- [ ] Source: URL`; `**Source (pinned):** URL`; `_Source:_ URL`; `Source: HTTPS://...`; a table row whose label cell has no colon. **(c) wrapped lines:** `- **Source:** the handbook,` with the link on the next line; the same inside an item of a `Sources:` list; `Sources:` with the URL on the next line and no list marker. **(d) other verbs:** `See URL for the format`, `Use URL as the source`, `Implement the format described at URL`, `Review`, `Load`, `Check`, `curl`, and `git clone URL` in backticks. (d) and the bracketed form in (a) are near the stated cost of letting citations pass; the rest are not | open. Not a safety finding: a child that can't do its work costs an attempt; no data, secret or guard is involved |
| F3 | important | fail-open | **The exemptions let a real source through.** (a) `copyInTree` skips the whole line when it names in backticks any path with a slash that the tree holds, whether or not it is the copy. A `Source:` line that also says where the work goes passes. The help text calls that path "the copy the tree holds". (b) `readURLRE` gives only the first link of an instruction; when that is a file of the item's own repo, the second isn't looked at. (c) A heading that starts with Reference, Links or Related exempts everything under it, instructions and `Source:` lines included. (d) A line that opens and closes three backticks inline is read as an opening fence, and the rest of the spec is skipped | Passed: (a) ``Source: URL. The new skill goes in `skills/`.``, through `checkPromptText` with the real tree and overlay; ``Read URL, then change `<a folder in the tree>/`.`` (b) `Read [a](own file) and [b](URL)`. With two foreign links, only the first is named in the reason. (c) `## Reference implementation` then `Read [x](URL) and port it.`; `## Links to read first`; `## Related work to port`. (d) an inline triple-backtick span on its own line, then `Source: URL` | open. Not a safety finding, as F2 |
| F4 | nice-to-have | docs-code-mismatch | (a) `stages/execute.md` rule 6: the new sentences sit before "Three parts aren't held to that: the quoted spec ...". "That" now reads as the URL rule, and the quoted spec is the one part the URL rule does read. (b) `adapters/github-issues.md`'s v0.7 changelog row still says exit 1 at the limit for every call; N3 of the last review named it with the **Limit** line, and only the line changed. (c) The "Not seen, among others" list of `run-attempt --help` says nothing about sources the check misses; the PR body does | by reading; (b) also by running each operation | open |
| F5 | nice-to-have | other | **Smaller false refusals.** A file of the item's own repo linked as `/blob/<ref>/path?plain=1#L3`, a folder linked as `/tree/<ref>/path`, and the repo's name in another letter case are refused though the tree holds them. So is a `Source:` line under a subheading of `## References`, under `## 7. References`, `## See also` or a bold `**References**` line, inside a `~~~` fence or an indented code block, and one whose copy is named on the item's wrapped next line | through `Check` | open |
| F6 | nice-to-have | test-gap | No test covers a citation after an unpunctuated reading line (F1), a path on a source line that isn't its copy, a second link (F3), or a wrapped item (F2). None drives the rule through `run-attempt` or `factory run`; I did the first by hand, and it refuses with "no child was started" | `source218_test.go` | open |

Every instance I found of each kind is listed. No critical finding. Three important findings are open, F1, F2 and F3; none is a safety finding.

A smaller fix than a better grammar may do: keep the match inside one list item or paragraph, require the URL to follow the verb directly or through a short noun phrase with no comma, "as", "in" or "per", accept a full stop that isn't followed by a space, allow a task box and an adverb before the verb, and exempt a line only when its path follows a word such as "copied to" or "at".

## Read scope

Only the handed set. The Go toolchain and the standard tools came from the machine.

What I ran, on a copy of the head built as 0.30.0, with a stub `gh` only:
- `go test` on `internal/prompt`, `internal/netcall` and `cmd/factory`, and the help and prompt tests of `internal/runattempt`: ok. `go vet` on `internal/prompt`, and `gofmt` on the changed packages: clean.
- 93 specs through `Check`, in the execute prompt the PR's own tests render; five through `checkPromptText` with the repo's execute overlay.
- The rule over the head's own Markdown files, `third_party/` apart: one refusal, `docs/ADOPTING.md` line 22, a real clone instruction.
- Cost: 0.38 s on a 2.1 MB spec made of verbs with no URL, 0.11 s on 20,000 source lines. No concern.
- **Corrected texts.** SIGTERM and SIGHUP to a process waiting in `must`: a direct `gh` call ended at 1.5 s, when the signal came; a call through `tracker-gh.sh` ended at its 6 s limit. `factory timeout`: 143 for SIGINT, SIGTERM and SIGHUP; 124 at the limit; 137 for a command killed by signal 9; 127 and 2 as written. All eleven operations of `tracker-gh.sh` against a hung `gh`: exit 2 for `queue-fields` and `sub-issues`, 1 for the other nine.
- `scripts/tests/tracker-gh.test.sh`: 66 passed. `scripts/public-artifact-check.sh` on the PR body: clean with its built-in patterns (the private-name list wasn't available).

The review prompt has no quoted spec, so the rule doesn't touch it. A quoted skill's links are not read as sources.

Not run: the full suites (taken from the handed logs), a complete `factory run`, Ctrl-C at a terminal, the scan of the 256 issues, and CI on GitHub, which was still running when the set was built.

## Raise the bar (not blocking)

- The execute overlay allows `gh` and `git`, so a child could fetch some GitHub URLs. The prompt forbids reading outside the tree, so "can't open" is a rule more than a fact. The reason could say so.
- The reason could offer the third way out: reword the line when it is an instruction about the code, not the child.
- `templates/ticket.md` could tell authors how to name a source, so the refusal is met less often.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings: F1, F2 and F3 are open
- [x] Every document in the definition of done updated and matching the code, but for F4 (nice-to-have)
- [ ] Head still green after this commit

**Verdict: FAIL.** Three important findings are open: F1, F2 and F3. None is a safety finding.

## Changelog

| Date | Change |
|---|---|
| 2026-12-22 | Review attempt 1 of PR #227 against #218, part (c). |
