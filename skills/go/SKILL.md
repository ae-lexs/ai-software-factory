---
name: go
description: Write and review Go by the Go Senior-Level Handbook's rules, each with its source at a pinned commit, after the target repo's own Go sources, which win where they differ. Use at execute before writing Go code, and at review as lens L4, in a repo whose standards block lists the go skill.
---

# go

## Overview

Forty rules from the Go Senior-Level Handbook, for writing Go and for reviewing it (#149). The handbook is vendored, unmodified, in [`third_party/go-senior-level-handbook/`](../../third_party/go-senior-level-handbook/SOURCE.md) at commit `010b9b9`, and every rule names its chapter, heading and commit. 33 rules are the chapters' own invariants. Seven are stated only in the handbook's quick reference, and are marked so.

**The repo wins.** A target repo's own Go sources come first; these rules fill what they leave open. **Not rigid:** any rule can be departed from with a one-line reason at the departure. An unexplained departure is the finding.

A repo gets this skill by listing it: `skills: [go]` in its `standards:` block in `factory.yaml`, read with `scripts/repo-standards.sh OWNER/REPO skills`.

## When to use

- Execute: before writing or changing Go code, tests included.
- Review: for a diff that holds Go code, through lens L4 ([`standards/review-lenses.md`](../../standards/review-lenses.md)).
- Not for generated code, or for third-party code kept as it came.

## Process

**Execute:**

1. **Read the repo's Go sources**, from its `standards:` `sources` (`scripts/repo-standards.sh OWNER/REPO sources`). Where they differ from a rule here, the repo wins, and the work names the repo's rule.
2. **Read its `.golangci.yml`** to see which rows of *Checked by* are on. A row whose check is off in that repo is a rule like the others: walk it by hand.
3. **Write.**
4. **Walk the rules that apply to the diff.** For each departure, write `// go-skill: <ID>: <reason>` on the line above it, for example `// go-skill: G-CTX-2: <reason>`, or the same line in the PR body. The reason says why the rule doesn't fit here, in one line.
5. **Run the repo's checks.**

**Review:** each rule is a lens.

1. Read the same two things: the repo's Go sources, then its `.golangci.yml`.
2. Walk the rules over the diff. A broken **invariant** is an `important` finding. A departure from **guidance** is `nice-to-have`. The finding names the rule's ID.
3. For a recorded departure, judge the reason, not just the rule. A reason that holds is no finding. A missing reason, or one that doesn't hold, is a finding at the rule's severity.
4. Code that follows the repo's own rule where it differs from one here is no finding.

## Rules

- **Kind:** the handbook calls all forty invariants, the quick reference's seven included. *Guidance* is what it advises outside its invariants; those rows are under *Checked by*.
- **Source:** the heading that states the rule, then, after "why", the one that explains it.
- **Doesn't apply when:** "none named" means the handbook gives no exception. A departure still can, with its reason.

| ID | Rule | Kind | Source | Doesn't apply when |
|---|---|---|---|---|
| G-PHIL-1 | **Clear is better than clever.** Write for the reader, not the author. | invariant | [`01_GO_DESIGN_PHILOSOPHY.md#Invariants`](../../third_party/go-senior-level-handbook/01_GO_DESIGN_PHILOSOPHY.md#invariants) at `010b9b9`, why [`01_GO_DESIGN_PHILOSOPHY.md#Simplicity Over Cleverness`](../../third_party/go-senior-level-handbook/01_GO_DESIGN_PHILOSOPHY.md#simplicity-over-cleverness) at `010b9b9` | none named |
| G-PHIL-2 | **A little copying is better than a little dependency.** A new dependency needs more than a few dozen lines of saving. | invariant | [`01_GO_DESIGN_PHILOSOPHY.md#Invariants`](../../third_party/go-senior-level-handbook/01_GO_DESIGN_PHILOSOPHY.md#invariants) at `010b9b9`, why [`01_GO_DESIGN_PHILOSOPHY.md#A Little Copying Is Better Than a Little Dependency`](../../third_party/go-senior-level-handbook/01_GO_DESIGN_PHILOSOPHY.md#a-little-copying-is-better-than-a-little-dependency) at `010b9b9` | the functionality is complex (cryptography, compression, a database driver), needs active security maintenance, or has strong community consensus |
| G-PHIL-3 | **Make the zero value useful.** `var x T` works, or is at least safe. | invariant | [`01_GO_DESIGN_PHILOSOPHY.md#Invariants`](../../third_party/go-senior-level-handbook/01_GO_DESIGN_PHILOSOPHY.md#invariants) at `010b9b9`, why [`01_GO_DESIGN_PHILOSOPHY.md#Zero Value Usefulness`](../../third_party/go-senior-level-handbook/01_GO_DESIGN_PHILOSOPHY.md#zero-value-usefulness) at `010b9b9` | the type can't work without initialization: give it a constructor and document it (G-PHIL-4) |
| G-PHIL-4 | **Constructors are optional; invariants are not** (quick reference only). A type that requires its constructor says in its doc comment that the zero value is invalid. | invariant | [`09_QUICK_REFERENCE.md#Philosophy`](../../third_party/go-senior-level-handbook/09_QUICK_REFERENCE.md#philosophy) at `010b9b9`, why [`01_GO_DESIGN_PHILOSOPHY.md#Zero Value Usefulness`](../../third_party/go-senior-level-handbook/01_GO_DESIGN_PHILOSOPHY.md#zero-value-usefulness) at `010b9b9` | the zero value works |
| G-TYPE-1 | **The bigger the interface, the weaker the abstraction.** One or two methods, one responsibility. | invariant | [`02_TYPES_AND_COMPOSITION.md#Invariants`](../../third_party/go-senior-level-handbook/02_TYPES_AND_COMPOSITION.md#invariants) at `010b9b9`, why [`02_TYPES_AND_COMPOSITION.md#Interfaces: Implicit and Small`](../../third_party/go-senior-level-handbook/02_TYPES_AND_COMPOSITION.md#interfaces-implicit-and-small) at `010b9b9` | more methods are tightly cohesive, as in `sort.Interface` |
| G-TYPE-2 | **Don't design with interfaces, discover them.** Wait for a second implementation or a need to decouple; the consumer defines the interface. | invariant | [`02_TYPES_AND_COMPOSITION.md#Invariants`](../../third_party/go-senior-level-handbook/02_TYPES_AND_COMPOSITION.md#invariants) at `010b9b9`, why [`02_TYPES_AND_COMPOSITION.md#Accept Interfaces, Return Structs`](../../third_party/go-senior-level-handbook/02_TYPES_AND_COMPOSITION.md#accept-interfaces-return-structs) at `010b9b9` | a hard boundary (a plugin, an external API, an SDK contract) needs the interface up front |
| G-TYPE-3 | **Accept interfaces, return structs.** Accept the narrowest interface that does the job. A linter checks the "return structs" half (*Checked by*). | invariant | [`02_TYPES_AND_COMPOSITION.md#Invariants`](../../third_party/go-senior-level-handbook/02_TYPES_AND_COMPOSITION.md#invariants) at `010b9b9`, why [`02_TYPES_AND_COMPOSITION.md#Accept Interfaces, Return Structs`](../../third_party/go-senior-level-handbook/02_TYPES_AND_COMPOSITION.md#accept-interfaces-return-structs) at `010b9b9` | there is one implementation and nothing to decouple (G-TYPE-2) |
| G-DATA-1 | **Maps are reference types; copying a map copies the header, not the data** (quick reference only). To get an independent map, clone it. | invariant | [`09_QUICK_REFERENCE.md#Slices, Maps & Aliasing`](../../third_party/go-senior-level-handbook/09_QUICK_REFERENCE.md#slices-maps--aliasing) at `010b9b9` | none named |
| G-DATA-2 | **Slices alias underlying arrays; `append` may or may not reallocate** (quick reference only). Never rely on `append` either sharing or not sharing the array. | invariant | [`09_QUICK_REFERENCE.md#Slices, Maps & Aliasing`](../../third_party/go-senior-level-handbook/09_QUICK_REFERENCE.md#slices-maps--aliasing) at `010b9b9` | none named |
| G-DATA-3 | **Never expose internal slices or maps without copying** (quick reference only). Return a copy, or give an accessor. | invariant | [`09_QUICK_REFERENCE.md#Slices, Maps & Aliasing`](../../third_party/go-senior-level-handbook/09_QUICK_REFERENCE.md#slices-maps--aliasing) at `010b9b9` | none named |
| G-ERR-1 | **Handle an error or return it, never both.** Logging an error is handling it. | invariant | [`03_ERROR_PHILOSOPHY.md#Invariants`](../../third_party/go-senior-level-handbook/03_ERROR_PHILOSOPHY.md#invariants) at `010b9b9`, why [`03_ERROR_PHILOSOPHY.md#Handle or Return, Never Both`](../../third_party/go-senior-level-handbook/03_ERROR_PHILOSOPHY.md#handle-or-return-never-both) at `010b9b9` | boundary code logs an error its caller can't see: an HTTP handler logs the cause and returns a generic 500 |
| G-ERR-2 | **Errors at boundaries must be translated, not leaked.** A database or wire error never reaches an external consumer. | invariant | [`03_ERROR_PHILOSOPHY.md#Invariants`](../../third_party/go-senior-level-handbook/03_ERROR_PHILOSOPHY.md#invariants) at `010b9b9`, why [`03_ERROR_PHILOSOPHY.md#Boundary vs Core`](../../third_party/go-senior-level-handbook/03_ERROR_PHILOSOPHY.md#boundary-vs-core) at `010b9b9` | the error stays inside the core |
| G-ERR-3 | **Add context when crossing package boundaries.** Each layer adds new information, not "failed to". | invariant | [`03_ERROR_PHILOSOPHY.md#Invariants`](../../third_party/go-senior-level-handbook/03_ERROR_PHILOSOPHY.md#invariants) at `010b9b9`, why [`03_ERROR_PHILOSOPHY.md#Error Wrapping and Unwrapping`](../../third_party/go-senior-level-handbook/03_ERROR_PHILOSOPHY.md#error-wrapping-and-unwrapping) at `010b9b9` | the call stays inside one package: don't wrap at every call site |
| G-ERR-4 | **Only wrap with `%w` when you intend callers to depend on the underlying error's identity.** Otherwise keep its text and hide its identity. The handbook writes `%v` on the error; `errorlint`, where the repo runs it (the factory does), refuses that, and takes `fmt.Errorf("reading %s: %v", path, err.Error())`. | invariant | [`03_ERROR_PHILOSOPHY.md#Invariants`](../../third_party/go-senior-level-handbook/03_ERROR_PHILOSOPHY.md#invariants) at `010b9b9`, why [`03_ERROR_PHILOSOPHY.md#Error Wrapping and Unwrapping`](../../third_party/go-senior-level-handbook/03_ERROR_PHILOSOPHY.md#error-wrapping-and-unwrapping) at `010b9b9` | none named |
| G-ERR-5 | **Errors are part of your API contract** (quick reference only). Removing or changing an exported sentinel or error type is a breaking change. | invariant | [`09_QUICK_REFERENCE.md#Errors`](../../third_party/go-senior-level-handbook/09_QUICK_REFERENCE.md#errors) at `010b9b9`, why [`03_ERROR_PHILOSOPHY.md#Three Kinds of Errors`](../../third_party/go-senior-level-handbook/03_ERROR_PHILOSOPHY.md#three-kinds-of-errors) at `010b9b9` | the error is opaque: callers can only check `err != nil` |
| G-CTX-2 | **The creator of a context owns its cancellation.** `defer cancel()` right after `WithCancel`, `WithTimeout` or `WithDeadline`. | invariant | [`04_CONTEXT_AND_LIFECYCLE.md#Invariants`](../../third_party/go-senior-level-handbook/04_CONTEXT_AND_LIFECYCLE.md#invariants) at `010b9b9`, why [`04_CONTEXT_AND_LIFECYCLE.md#WithCancel: Manual Cancellation`](../../third_party/go-senior-level-handbook/04_CONTEXT_AND_LIFECYCLE.md#withcancel-manual-cancellation) at `010b9b9` | none named |
| G-CTX-3 | **Cancellation flows downstream only.** No design expects a child to cancel its parent. | invariant | [`04_CONTEXT_AND_LIFECYCLE.md#Invariants`](../../third_party/go-senior-level-handbook/04_CONTEXT_AND_LIFECYCLE.md#invariants) at `010b9b9`, why [`04_CONTEXT_AND_LIFECYCLE.md#The "Why" Behind This`](../../third_party/go-senior-level-handbook/04_CONTEXT_AND_LIFECYCLE.md#the-why-behind-this) at `010b9b9` | none named |
| G-CTX-4 | **Deadlines compose by taking the earliest.** A derived context can shorten the time left, never extend it. | invariant | [`04_CONTEXT_AND_LIFECYCLE.md#Invariants`](../../third_party/go-senior-level-handbook/04_CONTEXT_AND_LIFECYCLE.md#invariants) at `010b9b9`, why [`04_CONTEXT_AND_LIFECYCLE.md#WithTimeout and WithDeadline`](../../third_party/go-senior-level-handbook/04_CONTEXT_AND_LIFECYCLE.md#withtimeout-and-withdeadline) at `010b9b9` | none named; shutdown work that must outlive a cancelled context starts from a new root with its own timeout, as the handbook's server shutdown does |
| G-CTX-6 | **Cancellation is not rollback.** What was written before `ctx.Done()` stays written; undoing it needs a transaction or idempotency. | invariant | [`04_CONTEXT_AND_LIFECYCLE.md#Invariants`](../../third_party/go-senior-level-handbook/04_CONTEXT_AND_LIFECYCLE.md#invariants) at `010b9b9` | none named |
| G-CONC-1 | **The code that starts a goroutine must ensure it can stop.** Every `go` statement has an owner that ends it and waits for it. | invariant | [`05_CONCURRENCY_ARCHITECTURE.md#Invariants`](../../third_party/go-senior-level-handbook/05_CONCURRENCY_ARCHITECTURE.md#invariants) at `010b9b9`, why [`05_CONCURRENCY_ARCHITECTURE.md#Goroutine Lifecycle and Ownership`](../../third_party/go-senior-level-handbook/05_CONCURRENCY_ARCHITECTURE.md#goroutine-lifecycle-and-ownership) at `010b9b9` | none named |
| G-CONC-2 | **Share memory by communicating; don't communicate by sharing memory.** Channels coordinate goroutines. | invariant | [`05_CONCURRENCY_ARCHITECTURE.md#Invariants`](../../third_party/go-senior-level-handbook/05_CONCURRENCY_ARCHITECTURE.md#invariants) at `010b9b9`, why [`05_CONCURRENCY_ARCHITECTURE.md#Channels vs Mutexes: A Decision Framework`](../../third_party/go-senior-level-handbook/05_CONCURRENCY_ARCHITECTURE.md#channels-vs-mutexes-a-decision-framework) at `010b9b9` | the state sits inside one component: use a mutex (G-CONC-4) |
| G-CONC-3 | **Goroutines must have a bounded lifetime.** Each one finishes its work, or returns on a cancellation signal. | invariant | [`05_CONCURRENCY_ARCHITECTURE.md#Invariants`](../../third_party/go-senior-level-handbook/05_CONCURRENCY_ARCHITECTURE.md#invariants) at `010b9b9`, why [`05_CONCURRENCY_ARCHITECTURE.md#The For-Select Pattern`](../../third_party/go-senior-level-handbook/05_CONCURRENCY_ARCHITECTURE.md#the-for-select-pattern) at `010b9b9` | none named |
| G-CONC-4 | **Channels are for communication; mutexes are for protection.** No goroutine and channel just to guard a value. | invariant | [`05_CONCURRENCY_ARCHITECTURE.md#Invariants`](../../third_party/go-senior-level-handbook/05_CONCURRENCY_ARCHITECTURE.md#invariants) at `010b9b9`, why [`05_CONCURRENCY_ARCHITECTURE.md#Channels vs Mutexes: A Decision Framework`](../../third_party/go-senior-level-handbook/05_CONCURRENCY_ARCHITECTURE.md#channels-vs-mutexes-a-decision-framework) at `010b9b9` | either one fits, as for a rate limiter: choose the clearer code |
| G-CONC-5 | **The sender owns the channel; receivers never close.** | invariant | [`05_CONCURRENCY_ARCHITECTURE.md#Invariants`](../../third_party/go-senior-level-handbook/05_CONCURRENCY_ARCHITECTURE.md#invariants) at `010b9b9` | none named |
| G-SHUT-1 | **Every component must have a shutdown path.** What can be started can be stopped. | invariant | [`06_GRACEFUL_SHUTDOWN.md#Invariants`](../../third_party/go-senior-level-handbook/06_GRACEFUL_SHUTDOWN.md#invariants) at `010b9b9`, why [`06_GRACEFUL_SHUTDOWN.md#Component Lifecycle Interface`](../../third_party/go-senior-level-handbook/06_GRACEFUL_SHUTDOWN.md#component-lifecycle-interface) at `010b9b9` | none named |
| G-SHUT-2 | **Shutdown order is the reverse of startup order.** Stop the dependents first, and go on when one fails to stop. | invariant | [`06_GRACEFUL_SHUTDOWN.md#Invariants`](../../third_party/go-senior-level-handbook/06_GRACEFUL_SHUTDOWN.md#invariants) at `010b9b9`, why [`06_GRACEFUL_SHUTDOWN.md#Reverse-Order Shutdown`](../../third_party/go-senior-level-handbook/06_GRACEFUL_SHUTDOWN.md#reverse-order-shutdown) at `010b9b9` | none named |
| G-SHUT-3 | **Shutdown must complete within a bounded time.** The application sets the budget, not each component. | invariant | [`06_GRACEFUL_SHUTDOWN.md#Invariants`](../../third_party/go-senior-level-handbook/06_GRACEFUL_SHUTDOWN.md#invariants) at `010b9b9`, why [`06_GRACEFUL_SHUTDOWN.md#Timeout Budgets`](../../third_party/go-senior-level-handbook/06_GRACEFUL_SHUTDOWN.md#timeout-budgets) at `010b9b9` | none named |
| G-SHUT-4 | **Shutdown is triggered once; components must be idempotent to repeated close calls.** A second `Close()` neither panics nor corrupts state. | invariant | [`06_GRACEFUL_SHUTDOWN.md#Invariants`](../../third_party/go-senior-level-handbook/06_GRACEFUL_SHUTDOWN.md#invariants) at `010b9b9`, why [`06_GRACEFUL_SHUTDOWN.md#Component Lifecycle Interface`](../../third_party/go-senior-level-handbook/06_GRACEFUL_SHUTDOWN.md#component-lifecycle-interface) at `010b9b9` | none named |
| G-TEST-1 | **Assert behavioral contracts, not call order.** A refactor that keeps the behaviour keeps the tests green. | invariant | [`07_TESTING_PHILOSOPHY.md#Invariants`](../../third_party/go-senior-level-handbook/07_TESTING_PHILOSOPHY.md#invariants) at `010b9b9`, why [`07_TESTING_PHILOSOPHY.md#Fakes Over Mocks`](../../third_party/go-senior-level-handbook/07_TESTING_PHILOSOPHY.md#fakes-over-mocks) at `010b9b9` | the behaviour is a side effect with no observable state, such as a notification sent |
| G-TEST-2 | **Concurrency tests assert eventual outcomes, not timing.** Synchronize with channels or sync primitives, never `time.Sleep`; a timeout only bounds the wait. | invariant | [`07_TESTING_PHILOSOPHY.md#Invariants`](../../third_party/go-senior-level-handbook/07_TESTING_PHILOSOPHY.md#invariants) at `010b9b9`, why [`07_TESTING_PHILOSOPHY.md#Testing Concurrent Code`](../../third_party/go-senior-level-handbook/07_TESTING_PHILOSOPHY.md#testing-concurrent-code) at `010b9b9` | none named |
| G-TEST-3 | **Time is a dependency; inject it like any other.** Logic that depends on the time takes a clock or a `time.Time`. | invariant | [`07_TESTING_PHILOSOPHY.md#Invariants`](../../third_party/go-senior-level-handbook/07_TESTING_PHILOSOPHY.md#invariants) at `010b9b9` | none named |
| G-TEST-4 | **Every test must be independent and repeatable.** No reliance on test order, global state or an external service. | invariant | [`07_TESTING_PHILOSOPHY.md#Invariants`](../../third_party/go-senior-level-handbook/07_TESTING_PHILOSOPHY.md#invariants) at `010b9b9`, why [`07_TESTING_PHILOSOPHY.md#Integration Tests and Build Tags`](../../third_party/go-senior-level-handbook/07_TESTING_PHILOSOPHY.md#integration-tests-and-build-tags) at `010b9b9` | an integration test behind a build tag may use the real service |
| G-TEST-5 | **Fakes over mocks** (quick reference only). A fake is a simplified working implementation; a mock verifies calls. | invariant | [`09_QUICK_REFERENCE.md#Testing`](../../third_party/go-senior-level-handbook/09_QUICK_REFERENCE.md#testing) at `010b9b9`, why [`07_TESTING_PHILOSOPHY.md#Fakes Over Mocks`](../../third_party/go-senior-level-handbook/07_TESTING_PHILOSOPHY.md#fakes-over-mocks) at `010b9b9` | the side effect has no observable state, the failure is hard to trigger, or an external service's responses need exact control |
| G-PKG-1 | **Dependencies point inward: boundary → core, never core → boundary.** Domain code imports no HTTP handler and no database driver. | invariant | [`08_PACKAGE_AND_PROJECT_DESIGN.md#Invariants`](../../third_party/go-senior-level-handbook/08_PACKAGE_AND_PROJECT_DESIGN.md#invariants) at `010b9b9`, why [`08_PACKAGE_AND_PROJECT_DESIGN.md#Dependency Direction`](../../third_party/go-senior-level-handbook/08_PACKAGE_AND_PROJECT_DESIGN.md#dependency-direction) at `010b9b9` | the package is the composition root (`main`, or an `app` package), which wires the concrete types |
| G-PKG-2 | **`internal/` protects your right to change.** Code goes there unless it is meant for others to import. | invariant | [`08_PACKAGE_AND_PROJECT_DESIGN.md#Invariants`](../../third_party/go-senior-level-handbook/08_PACKAGE_AND_PROJECT_DESIGN.md#invariants) at `010b9b9`, why [`08_PACKAGE_AND_PROJECT_DESIGN.md#The internal/ Directory`](../../third_party/go-senior-level-handbook/08_PACKAGE_AND_PROJECT_DESIGN.md#the-internal-directory) at `010b9b9` | the package is a library for external use, or shared across a multi-module repository |
| G-PKG-4 | **A package should have a single, clear purpose.** One sentence describes it. | invariant | [`08_PACKAGE_AND_PROJECT_DESIGN.md#Invariants`](../../third_party/go-senior-level-handbook/08_PACKAGE_AND_PROJECT_DESIGN.md#invariants) at `010b9b9`, why [`08_PACKAGE_AND_PROJECT_DESIGN.md#When to Split Packages`](../../third_party/go-senior-level-handbook/08_PACKAGE_AND_PROJECT_DESIGN.md#when-to-split-packages) at `010b9b9` | none named; size alone is no reason to split a small package |
| G-PKG-5 | **Name packages by responsibility, not by type** (quick reference only). `order`, not `models`; never `utils`, `common` or `helpers`. | invariant | [`09_QUICK_REFERENCE.md#Package Design`](../../third_party/go-senior-level-handbook/09_QUICK_REFERENCE.md#package-design) at `010b9b9`, why [`08_PACKAGE_AND_PROJECT_DESIGN.md#Package Naming`](../../third_party/go-senior-level-handbook/08_PACKAGE_AND_PROJECT_DESIGN.md#package-naming) at `010b9b9` | none named |

## Checked by

A check in the factory's [`.golangci.yml`](../../.golangci.yml), or the compiler, enforces these, so they are not in the Rules table. Three of them, the rows with an ID, are of the forty. The rows marked `none` are the checked half of G-TYPE-3 and handbook guidance outside the forty. A check covers the part of a rule it can see: a breach it misses is still a finding. A departure from a linter's row is that linter's `//nolint:<linter> // <reason>`.

| ID | Rule | Kind | Check | Config line | Source | Doesn't apply when |
|---|---|---|---|---|---|---|
| G-CTX-1 | **Context is created at boundaries, propagated through core.** | invariant | `contextcheck` | `linters.enable` | [`04_CONTEXT_AND_LIFECYCLE.md#Invariants`](../../third_party/go-senior-level-handbook/04_CONTEXT_AND_LIFECYCLE.md#invariants) at `010b9b9`, why [`04_CONTEXT_AND_LIFECYCLE.md#Root Contexts: Background and TODO`](../../third_party/go-senior-level-handbook/04_CONTEXT_AND_LIFECYCLE.md#root-contexts-background-and-todo) at `010b9b9` | shutdown work must outlive the cancelled context |
| G-CTX-5 | **Never store context in structs.** | invariant | `containedctx` | `linters.enable` | [`04_CONTEXT_AND_LIFECYCLE.md#Invariants`](../../third_party/go-senior-level-handbook/04_CONTEXT_AND_LIFECYCLE.md#invariants) at `010b9b9`, why [`04_CONTEXT_AND_LIFECYCLE.md#Never Store Context in Structs`](../../third_party/go-senior-level-handbook/04_CONTEXT_AND_LIFECYCLE.md#never-store-context-in-structs) at `010b9b9` | context is retrofitted into an existing API, for backward compatibility |
| G-PKG-3 | **Packages must not form cycles.** | invariant | the compiler | none: `go build` refuses an import cycle | [`08_PACKAGE_AND_PROJECT_DESIGN.md#Invariants`](../../third_party/go-senior-level-handbook/08_PACKAGE_AND_PROJECT_DESIGN.md#invariants) at `010b9b9`, why [`08_PACKAGE_AND_PROJECT_DESIGN.md#Dependency Direction`](../../third_party/go-senior-level-handbook/08_PACKAGE_AND_PROJECT_DESIGN.md#dependency-direction) at `010b9b9` | never |
| none | Return structs: the other half of G-TYPE-3. | invariant | `ireturn` | `linters.enable` | [`02_TYPES_AND_COMPOSITION.md#Invariants`](../../third_party/go-senior-level-handbook/02_TYPES_AND_COMPOSITION.md#invariants) at `010b9b9`, why [`02_TYPES_AND_COMPOSITION.md#Accept Interfaces, Return Structs`](../../third_party/go-senior-level-handbook/02_TYPES_AND_COMPOSITION.md#accept-interfaces-return-structs) at `010b9b9` | a framework boundary must hide the implementation (a plugin system, a factory with several backends) |
| none | A context is a function's first parameter. | guidance | `revive` rule `context-as-argument` | `linters.settings.revive.rules` | [`04_CONTEXT_AND_LIFECYCLE.md#Boundary vs Core`](../../third_party/go-senior-level-handbook/04_CONTEXT_AND_LIFECYCLE.md#boundary-vs-core) at `010b9b9` | none named |
| none | A `WithValue` key is an unexported type, never a string. | guidance | `staticcheck` check `SA1029` | `linters.enable`; on by default in `staticcheck` | [`04_CONTEXT_AND_LIFECYCLE.md#Context Values: Use Sparingly`](../../third_party/go-senior-level-handbook/04_CONTEXT_AND_LIFECYCLE.md#context-values-use-sparingly) at `010b9b9` | none named |
| none | A test helper calls `t.Helper()`. | guidance | `thelper` | `linters.enable` | [`07_TESTING_PHILOSOPHY.md#Test Helpers and t.Helper()`](../../third_party/go-senior-level-handbook/07_TESTING_PHILOSOPHY.md#test-helpers-and-thelper) at `010b9b9` | none named |
| none | Code is gofmt-formatted. | guidance | `gofmt` formatter | `formatters.enable` | [`01_GO_DESIGN_PHILOSOPHY.md#Gofmt Is Everyone's Favorite`](../../third_party/go-senior-level-handbook/01_GO_DESIGN_PHILOSOPHY.md#gofmt-is-everyones-favorite) at `010b9b9` | none named |

## Common rationalizations

| Excuse | Reality |
|---|---|
| "I know these rules; I don't need the sources." | A rule from memory has no source and drifts. Cite the ID; the ID has the source. |
| "The handbook is better than the repo's rule here." | The repo wins. Follow its rule and name it; propose a change to the repo separately. |
| "The linters pass, so the Go is fine." | They cover the rows under *Checked by*, and only where the repo turns them on. The other 37 rules are yours to walk. |
| "This departure is obvious, it needs no note." | The unexplained departure is the finding. One line with the ID and the reason settles it. |
| "This goroutine is short, nobody has to stop it." | Then waiting for it is cheap: give it an owner (G-CONC-1). |
| "I'll add the interface now, we may need it." | Wait for the second implementation (G-TYPE-2). |
| "`time.Sleep` is simpler than a channel here." | It passes locally and fails on a loaded CI machine (G-TEST-2). |

## Red flags

- A `go` statement with no visible stop and no wait.
- An error that is logged and then returned.
- `context.Background()` or `context.TODO()` below the boundary.
- An interface declared beside its only implementation.
- A getter that returns an internal map or slice.
- `time.Sleep` in a test, or `time.Now()` inside logic under test.
- A package named `utils`, `common`, `helpers`, `models` or `types`.
- A `go-skill:` line with no reason, or a `//nolint` with none.
- A finding that names no rule ID, or that ignores the repo's own rule.

## Verification

- The repo's checks pass: its lint and its tests with `-race`, through its own targets.
- Every rule that applies to the diff was walked, and every departure has its `go-skill:` line.
- Where the repo's rule won, the work names it.
- For a change to this skill: `make go` passes. Its test ([`internal/skillcheck`](../../internal/skillcheck/skillcheck_test.go)) refuses a rule with no source, a source at another commit or under a heading the chapter lacks, a shared ID, and a check that isn't on in the factory's `.golangci.yml`.

**Moving the pin** is a change to this skill: every source moves to the new commit, with the vendored chapters ([SOURCE.md](../../third_party/go-senior-level-handbook/SOURCE.md#moving-the-pin)) and the test's `pin`, and gets its own changelog row.

## Further reading

Not rules here: the handbook marks these as depth or interview preparation.

- **The deep dives**, which are not vendored, in [the handbook's repo at `010b9b9`](https://github.com/ae-lexs/go-senior-level-handbook/tree/010b9b9a6121f81bb0a54f74b570b57439ff537e): the `DD_*` files, among them `DD_INTERFACE_PATTERNS.md`, `DD_TIME_AND_CLOCKS.md`, `DD_CHANNEL_PATTERNS.md`, `DD_WORKER_POOLS.md` and `DD_DEPENDENCY_INJECTION.md`.
- **Interview preparation**, in the vendored chapters: each chapter's *Interview Signals*, and in [`09_QUICK_REFERENCE.md`](../../third_party/go-senior-level-handbook/09_QUICK_REFERENCE.md) also *Defer Semantics*, *Memory & Escape Analysis*, *If They Push Deeper* and *Checklist: Before the Interview*.

## Changelog

| Date | Change |
|---|---|
| 2026-12-22 | v0.2. G-ERR-4 agrees with `errorlint`: the cause's text through `err.Error()`, not `%v` on the error (#222). |
| 2026-12-22 | v0.1. Created (#149): 40 rules from the handbook at `010b9b9`, 37 in the Rules table and three under *Checked by*; recorded departures; the review process behind lens L4. |
