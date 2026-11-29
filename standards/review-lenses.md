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

## Changelog

| Date | Change |
|---|---|
| 2026-11-29 | v0.1. Created with L1 (generic equality on crypto key types), from ae-lexs/realtime-messaging-platform#50 (Alexis: a review rubric item, or a lint check if cheap). |
