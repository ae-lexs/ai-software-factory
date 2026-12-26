---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#80
created: 2026-12-26
attempt: 2
verdict: fail
safety: []
findings:
  - {id: F1, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F2, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F3, severity: important, kind: claim-without-proof, status: fixed}
  - {id: F4, severity: important, kind: docs-code-mismatch, status: fixed}
  - {id: F5, severity: important, kind: claim-without-proof, status: fixed}
  - {id: F6, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F7, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F8, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F9, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F10, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F11, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F12, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F13, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# ae-lexs/ai-software-factory#80: review against the spec, attempt 2

**Spec:** `spec.md`. **Diff:** PR #252, `main...22d9382eed68ead528a70bab61856a4693daaa56` (`diff.patch`; red `0369719`, `9ce9a4c`, `8dc4d9a`; attempt 2: red `9828e3d`, `bb57985`, `45dd65f`, `22d9382`). **Reviewer:** a fresh-context review child that read only the handed set, 2026-12-26. **Attempt:** 2. **Skills applied:** `head/skills/go/SKILL.md` (lens L4, for the Go test files). The skill under review, `head/skills/terraform/SKILL.md`, was checked against the vendored Google pages and the spec's HashiCorp excerpts.

Note on the handed spec: `spec.md` in the review folder is not byte-identical to `head/docs/work/80/spec.md`. The head copy adds two excerpts (the output order under *Outputs*, and the `5.34.0` pinning sentence under *Version pinning*) and one changelog row (F3). *Done when*, *Decision*, *Evals* and *Scope* are the same in both. The checks below use the head copy's excerpts, because the skill cites the head copy.

## Done when

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Both guides are in the repo, pinned and dated, in the form their licences allow | Google: ten pages in `head/third_party/google-cloud-terraform-best-practices/`, with `SOURCE.md` and `pages_test.go` (both pass: my Docker run, `go test ./third_party/...`, ok). HashiCorp: the excerpts in `head/docs/work/80/spec.md` § *HashiCorp excerpts*, at `9327005`, retrieved 2026-12-25. They now hold the output order (TF-OUT-2) and the exact-version example (*Where the sources differ*), which was F3. That these sentences are verbatim in `style.mdx` can't be checked from the handed set, as in attempt 1 | yes |
| 2 | `SKILL.md` has the Go skill's layout. Every rule has an ID, a kind and a source by page and heading. Checked rules appear only under *Checked by*, with the check and its config. No new tflint rule | `TestTheTerraformSkill`, `…Sections` and `…Counts` pass (gate log `checks/gate-22d9382….log`, `checks/nat80-2.log`, my Docker run). There are 30 rules and 11 *Checked by* rows (`SKILL.md:53-82`, `:90-100`). No `.tflint.hcl` and no tflint rule are added. The kinds now follow the skill's own definition for every row review 1 named (F1 fixed). But the fix moved TF-FMT-1 and TF-VAR-4 to *recommended*, although the Google heading each row cites says "must" (F8) | partly (F8) |
| 3 | A citation test fails a rule with no source, a page or heading that isn't there, a quote that isn't under its heading, a source at another pin, and a *Checked by* check the pinned tools don't have | `head/internal/skillcheck/terraform_test.go` `TestTerraformCheckRefuses`: 29 table entries (`:389-417`), one of them "the good skill", so 28 broken skills. They cover every refusal the spec lists, and the new kind refusal in both directions (`:406-407`). It passes in the gate log, in `nat80-2.log` and in my Docker run | yes |
| 4 | Evals: a pair for each judgement rule, neutral names, shuffled, labels in `skill-labels/terraform/`, `claude-opus-5-6` with and without the skill, three runs, headline = with minus without, guide rules reported apart | I recomputed all nine `run-*.result.txt` files and `skill-labels/terraform/result.txt` from their case lines, with `cases.md`'s classes (a Python script in Docker). Runs 1-3 and 7-9: with the skill 30/30 caught and 0 false flags; without it 29/30 caught (`t06/case-01.tf` missed) and 2 false flags (`t08/case-01.tf`, `t24/case-01.tf`). That is +0.0333 and −2. By class, guide is 17/17 against 16/17 and common is 13/13 against 13/13, with both flags in common. The per-file verdicts of the six finished runs are identical (same sorted case lines). Run 9 is byte-identical to `skill-labels/terraform/result.txt`. Runs 4-6 failed (`verdict fail`, `rc=1`). Run 4: 29 caught and 1 file with no verdict. Run 5: 29 and 2. Run 6: 30 and 2. All three are reported. `cases.md` agrees with `labels.txt`: 17 guide, 13 common, and the breaking file is `case-01.tf` in 15 folders. `bar.txt` is met. `factory skill-eval check` passes on the head (my Docker run). The account of why runs 4-6 failed is off (F10) | yes, with F10 on the account of the failed runs |
| 5 | RMP's `standards:` lists the skill; lens L5 walks it | `head/factory.yaml:48` `skills: [go, terraform]`; `head/standards/review-lenses.md` § L5; `scripts/tests/repo-standards.test.sh:201` | yes |
| 6 | Where RMP's standard and a guide differ, or the two guides differ, the skill records it; the repo wins | `SKILL.md` § *Where the sources differ*: 8 rows and *Not taken*. The new row, "A secret read with a data source" (`:114`), quotes both Google pages correctly (`security.md` § *Don't store secrets in state*; `version-control.md` § *Never commit secrets*, both sentences). The RMP column cites RMP's `TERRAFORM.md` at `359b3ea`, which isn't in the handed set | yes for the guides; the RMP column can't be checked here |
| D | Documents | `stages/execute.md:20` now names the Terraform skill's cases (F4). `skills/README.md` names `case-02.tf`. `standards/README.md` and `stages/review.md` include L5. The new kind refusal is missing from the lists of what the test refuses (F12) | yes, F12 aside |

## Red first

| Red commit | Failing output | Before its change? |
|---|---|---|
| `0369719` (tests only) | `head/docs/work/80/red-1.log`, at `0369719f57d0…`, 2026-12-26T02:17:12Z. Seven Go tests fail on missing files (`terraform_test.go:302/308/319/332`, `terraformcases_test.go:65`, `pages_test.go:75/84`), plus the repo-standards check "RMP skills, Go and Terraform". The same as review 1 found | yes: the log names the red SHA and is 3 minutes before run 1 (02:20:15Z) |
| `9828e3d` (the kind test) | `head/docs/work/80/red-2.log`, 2026-12-26T03:01:08Z. `TestTheTerraformSkill` fails at `terraform_test.go:317` on six rows: TF-DEP-2 and TF-VAR-1 (recommended, but the quote says "make sure" or "don't"), and TF-FMT-1, TF-MOD-2, TF-VALID-1 and TF-VAR-4 (must, but the quote only describes or recommends). Line 317 is the head's `t.Error(p)` in `TestTheTerraformSkill`, so the test didn't move after red. The log shows the skill's pre-fix kinds (TF-FMT-1 *must*, which is *recommended* at head), so it ran before `bb57985`. `cases-lint.log` is "at 9828e3d", 03:02:18Z, and run 4 is on `bb57985`'s fingerprint at 03:04:50Z | yes, by the timestamps and the pre-fix kinds. The log itself names no SHA (F11). `head/` has no history, so "tests only" rests on the handoff |

## Claims in the PR body, checked against the diff

| Claim (`pr-body.md`) | Where it holds or not | Result |
|---|---|---|
| +1 catch in 30 (1.00 against 0.97, +0.03), the same in the six runs that finished. It drops 2 flags, on a point the two Google pages disagree on | Recomputed (done-when 4). The flags are now described as a contested reading, in `results.md` § *The files that differ* too | holds |
| The one catch is TF-OUT-2 | `t06/case-01.tf`: caught 9 of 9 with the skill (runs 4-6 included) and missed 9 of 9 without | holds |
| Sources: Google CC BY 4.0, vendored with attribution, changes, method and a checksum test. HashiCorp under BUSL 1.1, not vendored, excerpts at `9327005` | `SOURCE.md`, `pages_test.go`, spec § *The licences* | holds (the LICENSE details aren't in the handed set) |
| 30 rules plus 11 *Checked by*, configs at tflint v0.63.1 / ruleset v0.15.0, no new tflint rule | `TestTheTerraformSkillsCounts`; `tflint --version` in my Docker run prints "ruleset.terraform (0.15.0-bundled)" | holds |
| The citation test refuses … (the list) | `terraform_test.go:389-417` covers each item. The list leaves out the new kind refusal (F12) | holds; incomplete (F12) |
| `TestTerraformCases` checks the pairs, the shuffle, the hints, and that `cases.md` agrees with the labels | passes; my recount agrees | holds |
| Wiring: L5, RMP `skills: [go, terraform]`, `skills/README.md`, `stages/execute.md`, `stages/review.md` | the diff | holds |
| `.gitleaksignore`: one line, the TF-SEC-1 case's planted password, by its fingerprint | `head/.gitleaksignore`: `skills/terraform/evals/t24/case-02.tf:hashicorp-tf-password:10`. Line 10 is `database_password = "Larch-Copper-2291"`. Gate: "no leaks found" | holds |
| The two flags without the skill are TF-SEC-2 on data-source reads; the two Google pages differ; the skill and labels take the second side, and say so | `SKILL.md:81` (rule and *Doesn't apply when*), `:114`; `security.md` and `version-control.md` § as quoted | holds |
| **Runs 4 to 6 failed on format: a TF-SEC-2 wording made the model write "…is not a finding" beside a rule ID. Changed in `45dd65f`; runs 7 to 9 pass** | Runs 5 and 6 hold (4 no-verdict lines, all on the Secret Manager read). Run 4's only no-verdict line is `t16/case-02.tf`, a TF-DEP-2 catch written in prose ("TF-DEP-2 is a must rule, so this is an `important` finding"). It has nothing to do with TF-SEC-2, and `45dd65f` doesn't touch it | **does not hold for run 4 (F10)** |
| The cases pass `terraform fmt -check`, and tflint finds nothing with the *Checked by* rules a lone file can be held to, link `cases-lint.log` | Reproduced: `hashicorp/terraform:1.15.8 fmt -check -recursive` rc=0. `tflint` v0.63.1 with the log's config on each of the 60 files alone gives 0 with findings | holds (F5 fixed) |
| Red `0369719`: seven Go tests and one shell check fail | `red-1.log` | holds (F7 fixed) |
| Attempt 2: red `9828e3d`, six rows failed. Green `bb57985`: "the kinds and two quotes (F1)", TF-SEC-2 (F2), two spec sentences (F3), `stages/execute.md` (F4), the lint log (F5) | Six rows: `red-2.log`. F2-F5: done. But three `tfQuotes` entries changed, not two (F13) | holds except the count (F13) |
| F6 stays open, nice-to-have | `SKILL.md:57,61,71,80` unchanged on that point | holds |
| Gate PASS and native macOS `go test -race` PASS on `22d9382` | `checks/gate-22d9382….log` last line "gate-check: PASS 22d9382…"; `checks/nat80-2.log` "native-macos: PASS 22d9382…" | holds |
| `TestTerraformCheckRefuses` (28 broken skills) | 29 entries minus "the good skill" | holds |

## Review 1's findings on this head

| # | Status | Evidence |
|---|---|---|
| F1 | fixed | All three of review 1's *recommended*-to-*must* rows are now *must*: TF-VAR-1, TF-FILE-2 and TF-PROV-2 (`SKILL.md:56,63,69`). For the other direction, the definition is widened to "ensure, make sure or use only" (`:47`), which covers TF-RES-1, TF-OUT-3 and TF-ROOT-1. TF-VALID-1 is *recommended* (`:97`). The test now enforces the definition against each row's quote (`terraform_test.go:46,50-55,293-295`). The fix brought two new departures from the definition, F8 |
| F2 | fixed | TF-SEC-2 names data sources and `google_client_config`, and puts the Secret Manager read outside the rule in both the rule and *Doesn't apply when* (`SKILL.md:81`). It has its own row under *Where the sources differ* (`:114`). `results.md` and the PR body call the two flags a contested reading and quote both pages, including "might still end up in the state file" |
| F3 | fixed | `head/docs/work/80/spec.md` § *Outputs* now has "We recommend that you use the following order for your output parameters: Type, Description, Value, Sensitive (optional)". § *Version pinning* has "pins the version of the `hashicorp/aws` provider to version `5.34.0`" |
| F4 | fixed | `head/stages/execute.md:20`: "The Go skill has cases (#150), and so does the Terraform skill (#80); the other three have `NONE`", which matches `ls skills/*/evals/NONE` (three) |
| F5 | fixed | `cases.md` and `results.md` now name which rules a lone file is held to, and link `head/docs/work/80/cases-lint.log` (config, fmt rc=0, 60 files 0 with findings, plus a probe that does fire). I reproduced the log in Docker |
| F6 | open | TF-MOD-1 "or renaming them", TF-VAR-2's state/plan sentence, TF-OUT-3's `validate` sentence and TF-SEC-1's gitleaks rule name still have no source (`SKILL.md:57,61,71,80`). No written deferral rule is cited, so this stays open (nice-to-have, not blocking) |
| F7 | fixed | PR body: "28 broken skills", and "seven Go tests and one shell check fail" |

## Findings

| # | Severity | Kind | Finding | Evidence |
|---|---|---|---|---|
| F1 | important | docs-code-mismatch | Fixed. See above | above |
| F2 | important | docs-code-mismatch | Fixed. See above | above |
| F3 | important | claim-without-proof | Fixed. See above | above |
| F4 | important | docs-code-mismatch | Fixed. See above | above |
| F5 | important | claim-without-proof | Fixed. See above | above |
| F6 | nice-to-have | claim-without-proof | **Some Terraform behaviour in the skill still has no source.** The same four places as review 1 | `head/skills/terraform/SKILL.md:57,61,71,80` |
| F7 | nice-to-have | docs-code-mismatch | Fixed. See above | above |
| F8 | important | docs-code-mismatch | **The F1 fix made two rules *recommended* although the Google heading the same row cites says "must". That breaks the skill's own Kind definition, and under L5 a breach of either rule now drops from important to nice-to-have.** The definition (`SKILL.md:47`) says a rule is *must* where its sentence says must, and that "a rule whose source mixes the two quotes the stronger sentence when the rule states that part". Both instances: (a) **TF-FMT-1**, "The code is as `terraform fmt` writes it", is now *recommended* (`:95`). It cites, as its "why", `general-style-structure.md#Use built-in formatting`, whose entire text is "All Terraform files **must** conform to the standards of `terraform fmt`" (`general-style-structure.md:182`). That sentence states the rule itself. The quote the test holds the row to is HashiCorp's "Indent two spaces for each nesting level" (`terraform_test.go:125`). (b) **TF-VAR-4**, "Every variable has a `description`", is now *recommended* (`:91`). It cites `general-style-structure.md#Use variables carefully`, which says "Variables **must** have descriptions" (`:83`). The test quotes HashiCorp's "Define a `type` and a `description` for every variable" (`terraform_test.go:121`). Both rows were *must* before `bb57985` (`red-2.log` lists them as must), and review 1 didn't ask for either change. The two rows were handled differently from TF-MOD-2: in the same commit, TF-MOD-2's quote was lengthened to its "*must*" sentence to keep it *must* (`red-2.log` against `terraform_test.go:109`). Both are *Checked by* rows, so this bites where the repo doesn't run the check, which the skill's Process step 2 says to walk by hand. Fix: make both *must*, putting the Google source first or quoting the stronger sentence, or say in the definition that a "why" source never sets the kind, and explain why these two are exceptions | `head/skills/terraform/SKILL.md:47,91,95`; `head/third_party/google-cloud-terraform-best-practices/general-style-structure.md:83,182`; `head/internal/skillcheck/terraform_test.go:109,121,125`; `head/docs/work/80/red-2.log` |
| F9 | nice-to-have | test-gap | **The kind test holds each row to one quote that the test's author picks from the row's first source, not to the row's sources.** `tfCheck` takes the kind only from `tfQuotes[id].words` (`terraform_test.go:293`), and the quote must sit under the first citation (`:285`). A stronger sentence under the row's "why" citation, or elsewhere under the same heading, is never read, so choosing the quote chooses the kind. That is how F8's two rows pass. The spec doesn't ask for a kind test (done-when 3), so this doesn't block. One possible fix: also scan every cited heading's text for the must words where the rule restates it, or list the rows exempted, with their reasons | `head/internal/skillcheck/terraform_test.go:280-295`; F8's instances TF-FMT-1 and TF-VAR-4 |
| F10 | important | docs-code-mismatch | **The account of why runs 4 to 6 failed doesn't match the logs.** (a) `results.md` § *Why the skill changed twice*: "Five of the six such lines came from that wording. The sixth, `t16/case-02.tf` in run 4, explained a catch in prose." The logs have **five** no-verdict lines, not six, and **four** come from the TF-SEC-2 wording: run 5 has `t08/case-01.tf` and `t08/case-02.tf`, run 6 has `t08/case-01.tf` and `t24/case-01.tf`, and run 4 has only `t16/case-02.tf` (`grep -c 'no verdict'`: 1, 2, 2). (b) The PR body (§ *What the numbers don't say*) gives the TF-SEC-2 wording as the reason all of runs 4 to 6 failed, and says `45dd65f` fixed it. Run 4's only failure is `t16/case-02.tf`: "TF-DEP-2 is a must rule, so this is an `important` finding", in prose. That has no link to TF-SEC-2, and if anything follows from TF-DEP-2's new *must* kind. `45dd65f` doesn't touch it, so runs 7 to 9 passing doesn't show that cause is gone. The runs are all reported, as the spec asks. Their stated cause is wrong for one of the three. Fix: "four of the five" in `results.md`, and in the PR body say run 4 failed on a different line, which the wording change doesn't address | `head/docs/work/80/run-4.result.txt`, `run-5.result.txt`, `run-6.result.txt` (the `no verdict` lines); `run-4.log` … `run-6.log`; `head/docs/work/80/results.md:24`; `pr-body.md:23` |
| F11 | nice-to-have | claim-without-proof | **`red-2.log` names no commit.** Its header says "at the red commit's tree". `red-1.log` gives the full SHA. The tie to `9828e3d` rests on the PR body, the timestamps and `cases-lint.log`'s "at 9828e3d". Fix: put the SHA in the header, as `red-1.log` does | `head/docs/work/80/red-2.log:1`; `head/docs/work/80/red-1.log:1` |
| F12 | nice-to-have | docs-code-mismatch | **The new kind refusal is left out of the places that list what the citation test refuses.** Every instance: `SKILL.md` § *Verification* ("refuses a rule with no source, … a shared ID, and a *Checked by* row …"), the PR body's "The citation test" bullet, and the test file's header comment. `SKILL.md:47` and the PR body's *Red first* section do say it | `head/skills/terraform/SKILL.md:152`; `pr-body.md:10`; `head/internal/skillcheck/terraform_test.go:3-8` |
| F13 | nice-to-have | docs-code-mismatch | **"the kinds and two quotes": three `tfQuotes` entries changed in `bb57985`.** TF-MOD-2's change shows directly: `red-2.log` quotes "exposing an `enable_apis` variable…", and the head quotes "the API activation *must* be disableable by exposing…" (`terraform_test.go:109`). TF-FILE-2 and TF-PROV-2 were *recommended* at red (the v0.2 changelog moves them to *must*), and `red-2.log` doesn't flag them, so their quotes then had no must word. At the head they quote "must be organized…" and "Always include…" (`:100`, `:106`), so those quotes changed too | `pr-body.md:30`; `head/docs/work/80/red-2.log`; `head/internal/skillcheck/terraform_test.go:100,106,109`; `head/skills/terraform/SKILL.md:167` |

**Independent checks the brief asked for:**

- **Eval numbers recompute:** yes. Every figure in `results.md`'s table and in the PR body follows from the case lines of `run-1…9.result.txt` and `skill-labels/terraform/result.txt`. Each run's log agrees with its result file (same case lines, same fingerprint, `rc` matching the verdict).
- **Every run reported, failed runs included:** yes, runs 1 to 9. The account of the failures is F10.
- **Cases and labels unchanged after `9ce9a4c`:** as far as the handed set can show, yes. The diff adds each case and `labels.txt` once, as a new file. I reproduced the fingerprint in Python (`SKILL.md`, `evals/`, `labels.txt`, per `skilleval.Fingerprint`). It gives `634c33a5…` on the head, the fingerprint of runs 7 to 9, so the head's cases and labels are those of runs 7 to 9. All ten result files expect the same label for every file, the same as `labels.txt`. But the fingerprint also hashes `SKILL.md`, which changed between the groups (`2ae9afb5…`, `a25b3936…`, `634c33a5…`). Without the earlier `SKILL.md` texts, the handed set can't prove that a case file's bytes were the same at `9ce9a4c` and at `45dd65f`. (I tried to rebuild `bb57985`'s `SKILL.md` from the wording `results.md` describes, and didn't match `a25b3936…`.) `cases-lint.log` says "cases unchanged since 9ce9a4c", and `cases.md`'s changelog says "No case, label or class changed".
- **Skill changes after review 1 not tuned to the cases:** none that I found. The kind changes don't enter the scoring, which matches IDs only. The TF-SEC-2 exemption is what F2 asked for, and it keeps the reading the labels had since `9ce9a4c`, where 0 flags with the skill were already measured in runs 1 to 3. `45dd65f` rewords that exemption so the scorer can parse the model's reply. It doesn't change any verdict: runs 7 to 9 match runs 1 to 3 file for file. Two things go further than review 1's example (see *Raise the bar*): the exemption covers every Secret Manager read, and the kinds of TF-FMT-1 and TF-VAR-4 changed (F8).
- **The kind test holds the rows to their sources:** it holds them to their chosen quote (F9). Each of the 41 rows passes against its quote. Two rows contradict a cited source (F8).

**Lenses** (`head/standards/review-lenses.md`):

| Lens | Hit? | Where |
|---|---|---|
| L1 crypto key equality | no | no key types in the diff |
| L2 a PR claim without a link | no new hit | Under the same reading as review 1: a bullet that names files in the diff, with results or the spec linked in its section, isn't a finding on its own. The attempt-2 claims link `results.md`, `review-1.md`, `red-2.log`, `cases-lint.log` and the commit SHAs. The *Runs 4 to 6* bullet has a SHA but a wrong account (F10, not L2) |
| L3 reading outside the handed set | no | see *Read scope*. Nothing outside the handed set was relied on |
| L4 Go against the Go skill | no | The attempt-2 Go code is `tfMustRE`, `tfKind`, the kind check in `tfCheck` and two table rows. It is table-driven on `fstest.MapFS` fixtures, with no clock, sleep, goroutine or network (G-TEST-1…4), and `t.Helper()` is in the helpers. It is clear code (G-PHIL-1). `golangci-lint` reports 0 issues in the gate log (A8). The test gap F9 is about scope, not a Go-skill rule |
| L5 Terraform against the Terraform skill | n/a | The factory's own `standards:` lists `skills: [go]` (`head/factory.yaml:59`). The `.tf` files in the diff are eval cases, and each breaking file breaks its rule on purpose |

**Raise the bar (never blocking):**

- TF-SEC-2's head says "where the configuration can do without the value". Its exemption then covers every Secret Manager read with a data source, `t08/case-01.tf` included: a shared module that re-exports the secret, where review 1 noted a route without the value (`t16`'s `secret_key_ref`). Review 1's example exemption was narrower ("where nothing can take its ID instead"). The broad reading is disclosed, and the labels predate it. Narrowing it later would mean relabelling `t08/case-01.tf`.
- skill-eval's no-verdict rule (a line that names a rule beside "finding") catches ordinary prose, as in run 4's `t16` line, and rewording the skill only removes one trigger. The task text or the output contract is the more durable place to fix it.
- `result.txt` has one fingerprint over the skill, the cases and the labels together. A second fingerprint over `evals/` and `labels.txt` alone would make "the cases never changed" checkable from the result files.
- Still from review 1: `tflintRules` is typed by hand from a URL. A committed `tflint` listing would pin all 20 entries.

## Read scope

The handed set: `spec.md`, `pr-body.md`, `diff.patch`, `head/`, `earlier/review-1.md`, `checks/`. I also printed `deny.txt` and `overlay.json` in the review folder with my first `cat`, which wasn't needed. They are the coordinator's private-name pattern list and the reviewer's permission overlay, not sources about the change, and no finding or the verdict rests on them. No issue, comment, web page, branch or notes file was read. In Docker, on read-only mounts of `head/` and on copies in my scratch dir, I ran: `golang:1.26.11` (`go test` of `internal/skillcheck`, `internal/skilleval` and `third_party/...`, and `factory skill-eval check`), `python:3.12-alpine` (the eval recount and the fingerprint), `hashicorp/terraform:1.15.8` (`fmt -check -recursive`) and `ghcr.io/terraform-linters/tflint:v0.63.1` (the cases one by one, with `cases-lint.log`'s config). These are tools, not sources. What the handed set can't settle is marked as such: the verbatim text of `style.mdx`, RMP's `TERRAFORM.md`, the BUSL `LICENSE`, and the case bytes before `45dd65f`.

## Verdict

**FAIL.** Two important findings are open. F8: TF-FMT-1 and TF-VAR-4 became *recommended* against the Google "must" their own rows cite. F10: the account of why runs 4 to 6 failed miscounts the no-verdict lines and wrongly blames run 4 on the TF-SEC-2 wording. Five nice-to-have findings are open: F6, F9, F11, F12 and F13. F1 to F5 and F7 of review 1 are fixed on this head. No safety finding.
