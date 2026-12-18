# x-invariant

Minimal Proof-of-Invariant (PoI) module core for UGODAI.

This first patch establishes a deterministic invariant registry and verification
engine. It intentionally keeps the core independent of Cosmos SDK APIs so the
same checks can be unit-tested without spinning up an application. A thin
Cosmos SDK keeper/module adapter is the next integration step.

## Scope

- Register invariant implementations by stable ID and version.
- Reject duplicate IDs and invalid definitions.
- Verify one invariant or all registered invariants in stable ID order.
- Return structured results with block height and state commitment.
- No custom consensus, CometBFT fork, or ABCI override.

## Run

```sh
go test ./...
```

## Initial boundary

A successful invariant check is only as strong as its implementation and input
context. A state hash/commitment does not, by itself, prove semantic correctness
of an arbitrary state transition.
