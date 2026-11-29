# stages/

One contract per stage, in the order work moves through the factory. Each contract has the same sections: Purpose, Inputs, Outputs, Context loaded, Skills, Permissions, Gate, On fail, Next stage, Open questions. [`factory.yaml`](../factory.yaml) points to each one.

```
context → spec → split → execute → review → merge → verify → done
```

| Stage | Contract | Permission |
|---|---|---|
| context | [context.md](context.md) | read-only |
| spec | [spec.md](spec.md) | read-only |
| split | [split.md](split.md) | read-only |
| execute | [execute.md](execute.md) | write |
| review | [review.md](review.md) | read-only |
| verify | [verify.md](verify.md) | read-only |

"Read-only" is toward code and infrastructure. Every stage may write its own artifacts (`docs/work/<id>/`, the tracker issue, the manifest).

**Order rules:**
- Execute owns green checks; review starts only on a green head.
- Review completes, with `review.md` committed, before the merge. Alexis merges; agent merging is a planned change, not active.
- Verify happens after the merge.
- A stage is left only through its gate, with `gate_evidence` recorded in the manifest.
