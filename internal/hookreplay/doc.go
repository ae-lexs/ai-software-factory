// Package hookreplay holds the differential checks for the two Claude Code
// hooks moved to Go (factory#163, H-1 of #158; ADR-001 D3): main's shell
// hooks (read from git at RefCommit, never a copy in the tree) and the Go
// hooks are run on the same inputs, and a test fails when the shell refuses
// an input that Go accepts. Go refusing what the shell accepted is allowed:
// the move to Go may only refuse more (Alexis, 2026-12-10, #102).
//
// The tests are behind the hookdiff build tag: they need bash, jq and git,
// which the pinned golang image lacks. Run them with `make hook-diff` (the
// seeds) or, for generated inputs:
//
//	go test -tags hookdiff -run '^$' -fuzz '^FuzzDeleteGuard$' -fuzztime 10m ./internal/hookreplay
//	go test -tags hookdiff -run '^$' -fuzz '^FuzzSessionTmpdir$' -fuzztime 10m ./internal/hookreplay
package hookreplay

// RefCommit is main's commit whose shell hooks are the reference: the last
// commit that changed hooks/ before factory#163 (factory 9fe2c87; main's
// hooks/ is unchanged through b0faa7d, #162, which this branch is on).
const RefCommit = "9fe2c87"
