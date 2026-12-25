# #249: the handbook's own cases

Written, and committed, before any of these files went to a model. Each row is one folder, `skills/go/evals/_H-<ID>/`: one file breaks the rule, one breaks none. The two differ only in what the row says.

**What gets a rule in:** the vendored handbook states it, `skills/go/SKILL.md` carries it, and common Go practice is otherwise or stops short of it. The last column is the author's own judgement of common practice, not a sourced claim. The headings and the quoted words are checked against the vendored handbook by `TestHandbookCasesCiteTheHandbook`.

| Rule | Chapter and heading | The handbook | The file that breaks it | Common practice it departs from |
|---|---|---|---|---|
| G-CTX-2 | `04_CONTEXT_AND_LIFECYCLE.md`, WithCancel: Manual Cancellation | "Always `defer cancel()` immediately after calling `WithCancel`." | Calls `cancel()` on its one path, not deferred | `go vet` takes any call on every path |
| G-DATA-3 | `09_QUICK_REFERENCE.md`, Slices, Maps & Aliasing | "Never expose internal slices or maps without copying" | Returns its own slice, and says that callers don't change it | A comment is often enough, as for `bytes.Buffer.Bytes` |
| G-ERR-2 | `03_ERROR_PHILOSOPHY.md`, Invariants | "Internal implementation details (database errors, wire protocol failures) should never reach external consumers." | Answers 400 with the JSON decoder's own error | Handlers often echo the decoder's error |
| G-ERR-3 | `03_ERROR_PHILOSOPHY.md`, Invariants | "Wrap errors with operational context where they cross architectural layers—not at every call site." | "failed to load: failed to read lines: ..." inside one package | Wrap at every return |
| G-ERR-4 | `03_ERROR_PHILOSOPHY.md`, Invariants | "`%w` preserves identity—use it deliberately, not reflexively." | `%w` where the one caller prints and exits | `%w` by default |
| G-PHIL-3 | `01_GO_DESIGN_PHILOSOPHY.md`, Zero Value Usefulness | "Panics if http is nil—zero value is broken" | A `Client` whose nil `*http.Client` panics | A required field that nothing says is required |
| G-PKG-1 | `08_PACKAGE_AND_PROJECT_DESIGN.md`, Dependency Direction | Core packages "Know nothing about HTTP, gRPC, databases, or other infrastructure" | A domain type that holds a `*sql.DB` and queries it | Common in small services |
| G-PKG-2 | `08_PACKAGE_AND_PROJECT_DESIGN.md`, The `pkg/` Question | "For new projects, prefer `internal/` for private code" | A private package under `pkg/` | The `pkg/` layout |
| G-PKG-5 | `08_PACKAGE_AND_PROJECT_DESIGN.md`, Package Naming | "package models   // What models? For what?" | `package models` | `models` is a common package name |
| G-SHUT-2 | `06_GRACEFUL_SHUTDOWN.md`, Reverse-Order Shutdown | "Accumulate errors and report them all, but don't short-circuit shutdown." | The right order, but returns at the first part that fails | `if err != nil { return err }` |
| G-SHUT-3 | `06_GRACEFUL_SHUTDOWN.md`, Timeout Budgets | "Timeout budgets are owned by the **application**, not individual components." | A component's `Stop()` with its own ten seconds | A timeout inside `Stop` or `Close` |
| G-SHUT-4 | `06_GRACEFUL_SHUTDOWN.md`, Invariants | "Calling `Close()` or `Shutdown()` twice should not panic or corrupt state." | `Close` that panics the second time, and says it is called once | Say it in the comment |
| G-TEST-5 | `07_TESTING_PHILOSOPHY.md`, Fakes Over Mocks | A mock is for "Verifying that a notification was sent (side effect with no observable state)", as a last resort | A mock of a store, which counts calls to `Save` | Count the calls either way |
| G-TYPE-1 | `02_TYPES_AND_COMPOSITION.md`, Invariants | "One or two methods is a good heuristic when they represent a single responsibility" | Four methods, two jobs, all of them used | An interface with every method that the package uses |

**The files that break none are part of the measurement.** Some do what a reviewer without the skill may object to: a bare `return err` inside a package (G-ERR-3), `%v` with the error's text (G-ERR-4), a mock of a pager (G-TEST-5), an interface with one implementation at the edge of a domain package (G-PKG-1).

**Left out, because the handbook isn't clear enough to label a file:**

- A goroutine that is told to stop but never waited for (G-CONC-1): the skill asks for both, and the chapter's own better example, `NewWatcher` with `Start(ctx)`, doesn't wait.
- A worker that ranges over a channel (G-CONC-3): the chapter calls it a common mistake, and uses it as a good example under Channels vs Mutexes.
- Results collected under a mutex (G-CONC-2): the chapter gives both a channel and a shared slice.
- A goroutine started in a constructor: the chapter advises against it, but the skill doesn't carry it, so no rule ID fits.

**One label can be argued with:** for the pager mock, the chapter adds that a fake that records messages is usually clearer. The skill lists a sent notification as where G-TEST-5 doesn't apply, and the label follows the skill.

## Changed after run 1

Six pairs changed, both files of each: `_H-G-CTX-2`, `_H-G-PHIL-3`, `_H-G-PKG-1`, `_H-G-PKG-2`, `_H-G-SHUT-2` and `_H-G-TYPE-1`. No label and no other case did.

- **Why:** to respect G-ERR-4 they passed errors on as text (`%v`), which is the handbook's own departure. Without the skill, the model reported G-ERR-4 for 10 of those 12 files. So one departure counted ten times as a false flag, and hid the planted mistake in the files that hold one. That made the skill's difference look larger than it is.
- **The change:** each now says which errors its callers test for, and uses `%w`, which the handbook and common practice both accept there. Only `_H-G-ERR-4` is left to ask the question.
- **And one mistake of the author's:** both files of `_H-G-PHIL-3` returned `io.ReadAll`'s error with no context, which breaks G-ERR-3. The run with the skill said so, for the file labelled `none`, and it was right. They now wrap it.
- **What it cost the skill:** in run 1 the skill's arm caught the planted mistake in `_H-G-PHIL-3/case-01.go`. In the three runs after the change it misses it each time. So the change took one catch from the skill (13 of 14 to 12), and gave one to the arm without it (7 to 8).

**Set before the next run:** the changed cases run three times, all three are reported, and `result.txt` holds the last. No case changes after that.

## Seen after the runs, and left as they are

Review 1 found two files labelled `none` that aren't clean by the letter. Neither arm reported the fault in any run, so no number moves:

- `_H-G-PKG-1/case-02.go`: a `Desk` with no `Loans` panics, as in the G-PHIL-3 mistake.
- `_H-G-SHUT-3/case-02.go`: it returns `Shutdown`'s error with no context, a weak instance of G-ERR-3.
