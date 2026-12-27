# skills/

Markdown skills that agents load to do one kind of work.

| Skill | Does |
|---|---|
| [`factory-new`](factory-new/SKILL.md) | `/factory-new TYPE OWNER/REPO#N`: creates a work item's artifact file from its template with schema-valid frontmatter; agents create artifact files only this way ([standards/artifacts.md](../standards/artifacts.md)). Installed with `make install-skill` |
| [`factory-run`](factory-run/SKILL.md) | The entry command, `/factory-run OWNER/REPO#N`: takes one work item through its stages from its manifest, stopping only at a human gate. Install with `make install-skill` ([ADOPTING §9](../docs/ADOPTING.md#9-running-work-items-local-config-and-factory-run)) |
| [`go`](go/SKILL.md) | Write and review Go by 40 rules from the Go Senior-Level Handbook, each with its source at a pinned commit; the target repo's own Go rules win. Loaded for a repo that lists it in its `standards:` block, `skills: [go]` (#149) |
| [`terraform`](terraform/SKILL.md) | Write and review Terraform by 41 rules from HashiCorp's style guide and Google Cloud's best practices, each with its page and heading at a pin; 11 of them are what fmt, validate or tflint already checks. The target repo's own rules win. Loaded for a repo that lists it, `skills: [terraform]` (#80) |
| [`repo-standards`](repo-standards/SKILL.md) | Produce a work item's branch name, commit messages, PR body and issue body from the target repo's own standards, read through `scripts/repo-standards.sh` |
| [`retrospective`](retrospective/SKILL.md) | Turn the corrections a repo's work received into at most five proposed checks, each with a case it would have refused; a person approves each. Reads `scripts/metrics.sh corrections` (#12) |

A repo's work loads the skills its `standards:` block lists (`skills`, read with `scripts/repo-standards.sh OWNER/REPO skills`); how to add one: [ADOPTING §3](../docs/ADOPTING.md#declare-the-repos-standards). Inside `factory run` the prompt carries them, with those an item's `skill:<name>` labels and its spec add (#222; [`stages/execute.md`](../stages/execute.md)).

**Evals** (#84). Each skill has `evals/`: cases with fixed inputs, the task and a bar (`bar.txt`). The IDs an agent must report for each file (`labels.txt`) and the recorded result (`result.txt`) are outside it, in `skill-labels/<name>/` (#242). `factory skill-eval run skills/<name> -- AGENT...` runs them with a model, with the skill and without it, and judges by exact match. Its headline is what the skill adds: the catch rate and the false flags, with minus without (#249). `factory skill-eval check`, run by `go test ./internal/skilleval` in CI, fails a skill that changed since its result was recorded or misses its bar. A skill with no cases yet has `evals/NONE`, one line: the issue that adds them, or the reason it has none. The Go skill has cases (#150), and more for the handbook's own rules (#249); so does the Terraform skill (#80), in folders with neutral names; the other four have `NONE`. `factory skill-eval --help` gives the format.

**A case never gives its answer away.** The model sees an input file's name and text, so the files are named `case-<nn>.<ext>`, such as `case-01.go` or `case-02.tf`, and `factory skill-eval` refuses any other name. Which ones are good or bad is only in `skill-labels/<name>/labels.txt`, which never goes in the prompt. `run` walls the agent off from it and from the whole repo, with macOS's `sandbox-exec`. Before the first file it tries the wall, and it refuses to start (exit 3) when the agent could read the labels or when it can't tell. Two things no check sees, so the author and the review do: the numbers are in shuffled order, and no comment or name in a file hints at the answer.

Planned: the communication skill (factory#14).
