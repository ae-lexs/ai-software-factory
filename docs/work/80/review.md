---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#80
created: 2026-12-26
attempt: 3
verdict: pass
safety: []
findings:
  - {id: F1, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F2, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F3, severity: important, kind: claim-without-proof, status: fixed}
  - {id: F4, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F5, severity: important, kind: claim-without-proof, status: fixed}
  - {id: F6, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F7, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F8, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F9, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F10, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F11, severity: nice-to-have, kind: claim-without-proof, status: fixed}
  - {id: F12, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F13, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F14, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F15, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# ae-lexs/ai-software-factory#80: review against the spec, attempt 3

**Spec:** `spec.md` (`head/docs/work/80/spec.md` differs only by the two excerpts and the changelog row that review 1's F3 added; *Done when*, *Decision*, *Evals* and *Scope* are the same). **Diff:** PR #252, `main...aa52e2b25112b4a76c84e12a273431a524c6246b` (`diff.patch`). Commits: red `0369719`, `9ce9a4c`, `8dc4d9a`; attempt 2: red `9828e3d`, `bb57985`, `45dd65f`, `22d9382`; attempt 3: red `55ad38f`, `3a99e8f`, `aa52e2b`. **Reviewer:** a fresh-context review child that read only the handed set. **Skills applied:** `head/skills/go/SKILL.md` (lens L4, for the Go test files). The skill under review, `head/skills/terraform/SKILL.md`, was checked against the vendored Google pages and the spec's HashiCorp excerpts.

## Done when

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Both guides are in the repo, pinned and dated, in the form their licences allow | Google: ten pages in `head/third_party/google-cloud-terraform-best-practices/`, with `SOURCE.md` and `pages_test.go`. My Docker run of `go test ./third_party/...` passed. HashiCorp: the excerpts in `head/docs/work/80/spec.md` § *HashiCorp excerpts*, at `9327005`, retrieved 2026-12-25. As in reviews 1 and 2, the handed set can't show that these sentences are verbatim in `style.mdx` | yes |
| 2 | `SKILL.md` has the Go skill's layout. Every rule has an ID, a kind and a source by page and heading. Checked rules appear only under *Checked by*, with the check and its config. No new tflint rule | `TestTheTerraformSkill`, `…Sections` and `…Counts` pass (`checks/gate-aa52e2b….log`, `checks/nat80-3.log`, my Docker run). There are 30 rules and 11 *Checked by* rows (`SKILL.md:53-82`, `:90-100`). No `.tflint.hcl` and no tflint rule are added. TF-VAR-4 and TF-FMT-1 are *must* again (`SKILL.md:91,95`), so F8 is fixed. I checked every row's kind against every heading it cites (see *Independent checks*), and all 41 follow the Kind definition (`SKILL.md:47`) | yes |
| 3 | A citation test fails a rule with no source, a page or heading that isn't there, a quote that isn't under its heading, a source at another pin, and a *Checked by* check the pinned tools don't have | `head/internal/skillcheck/terraform_test.go` `TestTerraformCheckRefuses` has 32 entries (`:420-451`). One is "the good skill", so 31 are broken skills. My `go test -v` run counts 32 passing subtests. Every refusal the spec lists is covered. Two branches of attempt 3's second-quote check are never tested (F14) | yes (F14 is beyond the spec) |
| 4 | Evals: a pair for each judgement rule, neutral names, shuffled, labels in `skill-labels/terraform/`, `claude-opus-5-6` with and without the skill, three runs, headline = with minus without, guide rules reported apart | I recomputed all twelve `run-*.result.txt` files from their case lines, using `cases.md`'s classes (17 guide, 13 common), with Python in Docker. Runs 1-3 and 7-12 each give 30/30 with 0 flags with the skill, and 29/30 with 2 flags without it: +0.0333 and −2. By class, guide is 17/17 against 16/17 and common is 13/13 against 13/13, with both flags in common. The per-file verdicts of the nine finished runs are identical. Runs 4-6 fail (`verdict fail`, `rc=1` in their logs), with 1, 2 and 2 no-verdict lines. `run-12.result.txt` is byte-identical to `skill-labels/terraform/result.txt`. `factory skill-eval check` passes on the head (my Docker run), so `result.txt`'s fingerprint `97d3d8ff…` is the head's. The breaking file is `case-01.tf` in 15 folders and `case-02.tf` in 15 (`labels.txt`). Every result file expects exactly `labels.txt`. The bar (recall 0.85, false flags 2) is met. All twelve runs are reported (`results.md:5-20`) | yes |
| 5 | RMP's `standards:` lists the skill; lens L5 walks it | `head/factory.yaml:48` `skills: [go, terraform]`; `head/standards/review-lenses.md` § L5; `scripts/tests/repo-standards.test.sh` (the check fails in `red-1.log:33`, passes in the gate) | yes |
| 6 | Where RMP's standard and a guide differ, or the two guides differ, the skill records it; the repo wins | `SKILL.md` § *Where the sources differ*: 8 rows and *Not taken*. Its Google cells match the vendored pages. The RMP column cites RMP's `TERRAFORM.md` at `359b3ea`, which isn't in the handed set | yes for the guides; the RMP column can't be checked here |
| D | Documents | `skills/README.md`, `standards/README.md`, `standards/review-lenses.md` (L5), `stages/execute.md:18,61` and `stages/review.md:31,104` all name the skill. The kind refusal is now in every list of what the test refuses (F12) | yes |

## Red first

| Red commit | Failing output | Before its change? |
|---|---|---|
| `0369719` (tests only) | `head/docs/work/80/red-1.log`, at `0369719f57d0…`, 2026-12-26T02:17:12Z. Seven `--- FAIL` Go tests on missing files, plus the repo-standards check "RMP skills, Go and Terraform" (`:33`) | yes: the log names the red SHA, and it is 3 minutes before run 1 (02:20:15Z) |
| `9828e3d` (the kind test) | `head/docs/work/80/red-2.log`, now headed "on the tree of 9828e3d, the red commit", 2026-12-26T03:01:08Z. Six rows fail the kind check, and the log shows their pre-fix kinds | yes: run 4, on `bb57985`'s fingerprint, is at 03:04:50Z |
| `55ad38f` (the second-quote kind test, parent `22d9382`) | `head/docs/work/80/red-3.log`, 2026-12-26T03:41:37Z. `TestTheTerraformSkill` fails at `terraform_test.go:347` on two rows: TF-FMT-1 and TF-VAR-4 are "recommended, but its quote … makes it must". The quotes are the two `tfAlso` entries (`terraform_test.go:137-140`). Line 347 is the head's `t.Error(p)`, so the test file didn't move above that line after red. The log shows both rows still *recommended*, so it ran before `3a99e8f` | yes: by the pre-fix kinds and the times. Run 10, on the green fingerprint `97d3d8ff…`, is at 03:43:50Z. `head/` has no history, so "tests only" rests on the handoff and on the log |

## Claims in the PR body, checked against the diff

| Claim (`pr-body.md`) | Where it holds or not | Result |
|---|---|---|
| +1 catch in 30 (1.00 against 0.97, +0.03), the same in the nine runs that finished; it drops 2 flags (0 against 2) on a point Google's two pages disagree on | My recount (done-when 4). `security.md` § *Don't store secrets in state* and `version-control.md` § *Never commit secrets* | holds |
| The one catch is TF-OUT-2, an output with no `type` | `t06/case-01.tf`: caught in 12 of 12 runs with the skill, missed in 12 of 12 without | holds |
| Sources: Google CC BY 4.0, vendored with attribution, changes, method and a checksum test. HashiCorp under BUSL 1.1, not vendored, excerpts at `9327005` | `SOURCE.md`, `pages_test.go`, spec § *The licences* | holds (the LICENSE itself isn't in the handed set) |
| 30 rules and 11 *Checked by*, at tflint v0.63.1 / ruleset v0.15.0, no new tflint rule | `TestTheTerraformSkillsCounts`; `tflintRules` (`terraform_test.go:62-83`) | holds |
| One Google rule not taken | spec § *The rule not taken*; `SKILL.md:117` | holds |
| The citation test refuses … a kind that isn't the one its quotes give (the stronger, where a second source says more) … | `terraform_test.go:3-10`, `:244-334`, the table `:420-451` | holds. The second-quote branches at `:310` and `:312` are untested (F14) |
| Evals: `t01`-`t30`, breaking file first in 15, labels in `skill-labels/terraform/`, `cases.md` before the first run, `TestTerraformCases` | `labels.txt` (15/15); `TestTerraformCases` passes in my Docker run | holds |
| Wiring: L5, `skills: [go, terraform]`, `skills/README.md`, `stages/execute.md`, `stages/review.md` | the diff | holds |
| `.gitleaksignore`: one line, the TF-SEC-1 case's planted password, by fingerprint | `head/.gitleaksignore:2`. Gate: "no leaks found" | holds |
| **Pin:** 0.35.5 | `diff.patch` `factory.yaml` `version: 0.35.4` → `0.35.5`. Gate: "built bin/factory 0.35.5" | holds |
| 16 of the 17 guide rules are caught without the skill | recount: guide 16/17 without | holds |
| The two flags are TF-SEC-2 on Secret Manager reads; the skill and labels take the second page's side, and say so | `t08/case-01.tf` and `t24/case-01.tf` flagged TF-SEC-2 without the skill in 12/12 runs; `SKILL.md:81,114` | holds |
| Runs 4 to 6 have five no-verdict lines: four echo the TF-SEC-2 wording changed in `45dd65f`; the fifth, run 4's only one, is a TF-DEP-2 catch explained in prose, which nothing changes; runs 7 to 12 have none | `grep 'no verdict'`: run 4 `t16/case-02.tf` (TF-DEP-2 prose); run 5 `t08/case-01.tf`, `t08/case-02.tf`; run 6 `t08/case-01.tf`, `t24/case-01.tf` (all TF-SEC-2 "not a finding"). Runs 7-12: 0 | holds (F10 fixed) |
| The cases pass `terraform fmt -check`; tflint finds nothing with the lone-file rules (`cases-lint.log`); not run through `validate` | Review 2 reproduced both on `22d9382`. The cases and labels are byte-identical to runs 7-9 (fingerprint reconstruction, below), so it still holds | holds |
| Red `0369719`: seven Go tests and one shell check fail; cases committed in `9ce9a4c` before the first run | `red-1.log`; runs 1-3 are on `9ce9a4c` | holds |
| Attempt 2: red `9828e3d`, six rows; green `bb57985`, "the kinds and three quotes (F1)", F2-F5 | `red-2.log` (six rows); review 2 F13 counted three changed quotes | holds (F13 fixed) |
| Attempt 3: red `55ad38f`, `red-3.log`: a second quote from another cited source, the stronger sets the kind (F9); TF-VAR-4 and TF-FMT-1 fail it (F8). Green `3a99e8f`: both *must*; the kind refusal listed (F12); five no-verdict lines, four from the wording (F10); the red logs name their commits (F11). Runs 10 to 12 in `aa52e2b` | `red-3.log`; `SKILL.md:91,95,152,167`; `terraform_test.go:3-10`; `results.md:27,56`; `red-2.log:1`, `red-3.log:1`; `run-10…12.*` | holds |
| F6 stays open, nice-to-have | `SKILL.md:57,61,71,80` unchanged on that point | holds |
| Gate PASS and native macOS `go test -race` PASS on `aa52e2b` | `checks/gate-aa52e2b….log` last line "gate-check: PASS aa52e2b…"; `checks/nat80-3.log` "native-macos: PASS aa52e2b…" | holds |
| `TestTerraformCheckRefuses` (31 broken skills) | 32 entries minus "the good skill"; 32 subtests pass | holds |
| The twelve live runs, logs in `docs/work/80/` | `run-1…12.log` and `.result.txt`. Each log has the same case lines as its result file (sorted), the same fingerprint, and an `rc` that matches its verdict | holds |

## Earlier findings on this head

| # | Status | Evidence |
|---|---|---|
| F1 | fixed | Every row's kind follows the Kind definition against every heading it cites (*Independent checks*). The test enforces it (`terraform_test.go:48-57,304-320`) |
| F2 | fixed | `SKILL.md:81,114` are unchanged since review 2's check. The fingerprint reconstruction shows the only `SKILL.md` edits since `45dd65f` are the five listed below |
| F3 | fixed | `head/docs/work/80/spec.md` § *Outputs* has the output order, and § *Version pinning* has the `5.34.0` sentence |
| F4 | fixed | `head/stages/execute.md:20` names the Terraform skill's cases |
| F5 | fixed | `head/docs/work/80/cases-lint.log`, linked from `cases.md` and `results.md:49` |
| F6 | open | TF-MOD-1 "or renaming them", TF-VAR-2's state/plan sentence, TF-OUT-3's `validate` sentence and TF-SEC-1's gitleaks rule name still have no source (`SKILL.md:57,61,71,80`). No written deferral rule covers a nice-to-have here, so it stays open. Not blocking |
| F7 | fixed | PR body: "31 broken skills" (now correct for 32 entries); "seven Go tests and one shell check fail" |
| F8 | fixed | TF-VAR-4 and TF-FMT-1 are *must* (`SKILL.md:91,95`). `tfAlso` holds each to the Google sentence that says "must" (`terraform_test.go:137-140`). Both sentences are in the vendored page: `general-style-structure.md` § *Use variables carefully* ("Variables must have descriptions.") and § *Use built-in formatting* ("All Terraform files must conform to the standards of `terraform fmt`."). Both headings are the rows' "why" sources. The Kind definition says how (`SKILL.md:47`, last sentence). The skill's changelog v0.3 records it (`:167`) |
| F9 | open | Partly addressed. The test can now hold a row to a second quote under another heading it cites, and the stronger sets the kind (`terraform_test.go:304-317`). But the second quote is still picked by hand in `tfAlso`. The test never reads the rest of the cited headings, so a stronger sentence nobody listed is still not seen. My own scan of every cited heading found no row left with that problem, so no instance remains. The gap is in the mechanism, and the spec doesn't ask for a kind test. Not blocking |
| F10 | fixed | `results.md:27`: "The three runs have five such lines. Four came from that wording … The fifth, run 4's only one, is `t16/case-02.tf` … That has another cause, which no change here addresses". The PR body says the same. Both match the `no verdict` lines of `run-4…6.result.txt` |
| F11 | fixed | `red-2.log:1` "on the tree of 9828e3d, the red commit"; `red-3.log:1` "on the tree of 55ad38f, the red commit (parent 22d9382)" |
| F12 | fixed | `SKILL.md:152` ("a kind that isn't the one its quotes give"), the PR body's citation-test bullet, and the test header comment (`terraform_test.go:7-9`) |
| F13 | fixed | PR body *Red first*, attempt 2: "the kinds and three quotes (F1)" |

## Findings

| # | Severity | Kind | Finding | Evidence |
|---|---|---|---|---|
| F1 | important | docs-code-mismatch | Fixed (see above) | above |
| F2 | important | docs-code-mismatch | Fixed | above |
| F3 | important | claim-without-proof | Fixed | above |
| F4 | important | docs-code-mismatch | Fixed | above |
| F5 | important | claim-without-proof | Fixed | above |
| F6 | nice-to-have | claim-without-proof | **Some Terraform behaviour in the skill still has no source.** The same four places as reviews 1 and 2 | `head/skills/terraform/SKILL.md:57,61,71,80` |
| F7 | nice-to-have | docs-code-mismatch | Fixed | above |
| F8 | important | docs-code-mismatch | Fixed | above |
| F9 | nice-to-have | test-gap | **The kind test still reads only the quotes its author lists.** `tfAlso` adds a hand-picked second quote. A stronger sentence under a cited heading that isn't listed is still never read. No row is affected on this head | `head/internal/skillcheck/terraform_test.go:135-140,304-317` |
| F10 | important | docs-code-mismatch | Fixed | above |
| F11 | nice-to-have | claim-without-proof | Fixed | above |
| F12 | nice-to-have | docs-code-mismatch | Fixed | above |
| F13 | nice-to-have | docs-code-mismatch | Fixed | above |
| F14 | nice-to-have | test-gap | **Two refusals of attempt 3's second-quote check have no test, and breaking either leaves the suite green.** Each place: (a) `terraform_test.go:312`, `case !strings.Contains(abody, a.words)`, refuses a second quote that isn't under its heading. That is the check that stops a made-up "must" sentence from raising a rule's kind. (b) `:310`, `at == first`, refuses a second quote under the rule's first source. I made each into a mutant in a scratch copy (`case false && …` for (a); dropped `at == first ||` for (b)). `go test ./internal/skillcheck/` passed for both. The three table entries for the feature (`:439-441`) test the stronger kind, a second quote under a heading the rule doesn't cite, and a second quote for no rule. The real `tfAlso` quotes are both in their pages (my scan), so nothing is wrong on this head. Fix: two table rows, `also` with words not under `a.md#Rule one`, and `also` under the rule's first source | `head/internal/skillcheck/terraform_test.go:304-317,439-441`; my mutation runs (`golang:1.26.11`, scratch copy) |
| F15 | nice-to-have | docs-code-mismatch | **Two sentences in `results.md` say "every" where runs 4-6 make an exception.** (a) `results.md:41`: "Every other file gets the same verdict in both arms, every run". With the skill, run 4 gave no verdict on `t16/case-02.tf` and run 5 gave none on `t08/case-02.tf`. Without the skill, both were caught (TF-DEP-2, TF-OUT-3) (`run-4.result.txt`, `run-5.result.txt`). (b) `results.md:27`: "Every verdict the model did give in those runs matches its label". That holds for the arm with the skill only. Without it, runs 4-6 miss `t06/case-01.tf` and flag `t08/case-01.tf` and `t24/case-01.tf`, as in every run. Fix: "in every run that gave a verdict" in (a), "with the skill" in (b) | `head/docs/work/80/results.md:27,41`; `run-4…6.result.txt` |

## Independent checks

- **Every rule's kind against all of its sources.** For each of the 41 rows I printed the full text under every heading it cites. That covers the vendored page, or the spec's excerpts for `style.mdx`. I listed every sentence with a must word of the Kind definition (Python in Docker, the same heading rule as `under`). Every row follows the definition. Where a cited heading holds a must sentence and the row is *recommended*, the sentence states another rule's part or is a purpose clause:
  - TF-NAME-2 and TF-NAME-4: "don't repeat the resource type" is TF-NAME-1.
  - TF-VER-1: "must not configure providers" is TF-PROV-1.
  - TF-DEP-1: the must sentences describe Terraform ("Terraform must be able to understand"). The rule's own sentence is "We recommended … only as the last resort".
  - TF-RES-2: the only hit is a code comment in an example.
  - TF-VAR-5: "Give variables defined types" has no must word.
  - TF-OUT-4: "Provide meaningful descriptions for all outputs" has no must word.
  - TF-VALID-1: "To ensure that modules work correctly" is about integration testing.
  - TF-VER-2/3/4: "Pin modules to a specific major and minor version … to ensure stability" is a purpose clause about how tight a pin is. The skill records that under *Where the sources differ*, with no rule beyond TF-VER-4.

  Every *must* row has its must sentence under a heading it cites. For HashiCorp, this rests on the spec's excerpts: the full `style.mdx` isn't in the handed set.
- **Eval numbers recompute:** yes, from `run-1…12.result.txt` and `skill-labels/terraform/result.txt` (done-when 4). The PR body's and `results.md`'s figures all match: +0.0333, −2; guide +0.0588, 0; common 0, −2; 16 of 17; 12 of 12 for each file that differs.
- **Every run reported, and the account of runs 4-6:** all twelve are in `results.md:5-20`, with the skill each ran on. Within each group of three the fingerprint is the same: `2ae9afb5…`, `a25b3936…`, `634c33a5…`, `97d3d8ff…`. The account of runs 4-6 now matches their logs (F10). Two "every" sentences overreach (F15).
- **Every count in the PR body:** 10 pages, 30 + 11 rules, 31 broken skills, 15 of 30 breaking files first, 17 guide rules, 16 of them caught without the skill, 5 no-verdict lines with 4 from the wording, seven Go tests and one shell check, twelve runs, nine finished. All are right.
- **The changes since review 2 are no wider than its findings.** I rebuilt runs 7-9's fingerprint from the head. On the head's `SKILL.md` I undid exactly five edits:
  1. the last sentence of the Kind definition (`:47`);
  2. TF-VAR-4's kind;
  3. TF-FMT-1's kind;
  4. "a kind that isn't the one its quotes give, " in *Verification* (`:152`);
  5. the v0.3 changelog row.

  I then hashed it with the head's `evals/` and `labels.txt`, by `skilleval.Fingerprint`'s method. The result is `634c33a5e1fd…`, the fingerprint of runs 7-9. So, since `45dd65f`, `SKILL.md` changed by those five edits only (F8, F9, F12), and every case file and `labels.txt` is byte-identical. The other attempt-3 changes are each tied to a finding:
  - the test's header, `tfAlso` and three table rows (F8, F9, F12);
  - `results.md` (F10, runs 10-12);
  - the `red-2.log` header (F11);
  - `red-3.log`, `run-10…12`, `result.txt`, `review-2.md`;
  - the PR body (F10, F12, F13).

  The handed set has no tree for `22d9382`, so the test file and `results.md` are bounded by review 2's line references and by the head's content, not by a byte diff. Nothing beyond those findings shows.

**Lenses** (`head/standards/review-lenses.md`):

| Lens | Hit? | Where |
|---|---|---|
| L1 crypto key equality | no | no key types in the diff |
| L2 a PR claim without a link | no new hit | I read it as reviews 1 and 2 did: a bullet that names files in the diff, in a section that links its results, commits or spec, is not a hit. The attempt-3 claims link `review-2.md`, `red-3.log`, `55ad38f`, `3a99e8f` and `aa52e2b`. `Pin: 0.35.5` is the `factory.yaml` line in the diff |
| L3 reading outside the handed set | no | see *Read scope* |
| L4 Go against the Go skill | no | The attempt-3 Go is `tfAlso`, the `also` parameter and its `switch` in `tfCheck`, the two-loop check for unused quotes, and three table rows. The table is driven by `fstest.MapFS` fixtures. Each subtest copies `quotes` before changing it, and `tc.also` is only read (G-DATA-1, G-TEST-4). There is no clock, sleep, goroutine or network (G-TEST-2, G-TEST-3), and the code is plain (G-PHIL-1). `golangci-lint` is clean in the gate log. F14 is a test-coverage gap, not a Go-skill rule |
| L5 Terraform against the Terraform skill | n/a | The factory's own `standards:` lists `skills: [go]` (`head/factory.yaml:59`). The `.tf` files in the diff are eval cases, and each breaking file breaks its rule on purpose |

**Raise the bar (never blocking):**

- A test that runs `tfMustRE` over the whole of every heading a row cites would close F9 for good. It would also need a short list of the sentences exempted, each with its reason (the purpose clauses and other rules' parts above).
- skill-eval's no-verdict rule still catches ordinary prose, as in run 4's `t16` line, which `results.md:27` admits can recur. The output contract in the task is the durable place to fix it (as review 2 said).
- One `result.txt` fingerprint still covers the skill, the cases and the labels together. A second one over `evals/` and `labels.txt` alone would make "the cases never changed" readable straight from the result files, without the reconstruction above.
- `tflintRules` is still typed by hand from a URL. A committed `tflint` rule listing would pin all 20 entries.

## Read scope

The handed set only: `spec.md`, `pr-body.md`, `diff.patch`, `head/`, `earlier/review-1.md`, `earlier/review-2.md`, `checks/`. `deny.txt` and `overlay.json` were not opened. Only their names appeared in a directory listing. No issue, comment, web page, branch, manifest or notes file was read. Tools, all in Docker:

- `golang:1.26.11`, on a read-only mount of `head/`: `go test` of `internal/skillcheck`, `internal/skilleval` and `third_party/...`, a `-v` count of `TestTerraformCheckRefuses`, and `factory skill-eval check`;
- `golang:1.26.11`, on a scratch copy: the two F14 mutants;
- `python:3.12-alpine`: the kind scan over every cited heading, the eval recount, and the fingerprint reconstruction.

These are tools, not sources. The handed set can't settle the following, and nothing here rests on them:
- the verbatim text of `style.mdx`;
- RMP's `TERRAFORM.md`;
- the BUSL `LICENSE`;
- the manifest's override line for execute attempt 3 (`stages/execute.md` limit 3), which `manifest.sh` checks.

## Verdict

**PASS.** No critical or important finding is open, and there is no safety finding. Review 2's two important findings are fixed on this head:
- **F8:** TF-VAR-4 and TF-FMT-1 are *must*, held to Google's "must" sentences.
- **F10:** the account of runs 4-6 matches their logs.

Review 2's nice-to-haves F11, F12 and F13 are fixed. Four nice-to-have findings stay open, none of them blocking:
- **F6:** four Terraform facts have no source.
- **F9:** the kind test reads only the quotes its author lists.
- **F14:** two second-quote refusals are untested, and their mutants survive.
- **F15:** two "every" sentences in `results.md` overreach for runs 4-6.
