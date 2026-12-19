# ADR 0001: Cosmos SDK module integration strategy

- Status: Accepted
- Date: 2026-12-19
- Project: `ugodai/x-invariant`

## Context

The PoI MVP needs to integrate with a Cosmos SDK application while keeping the
verification engine independently testable and minimizing changes to the
underlying consensus stack.

The MVP must distinguish invariant observation from consensus-critical
validation. A failed observational check must not silently alter CometBFT
consensus decisions.

## Decision

1. Implement `x/invariant` as a regular Cosmos SDK application module.
2. Keep the Verification Engine framework-independent. It must not depend on
   Cosmos SDK or CometBFT types.
3. Use the Cosmos SDK KVStore for the persistent invariant registry and
   verification records.
4. Do not fork or modify CometBFT for the MVP.
5. Integrate the module through standard application/module wiring.
6. Start with observational verification. Checks record their outcomes, but a
   failed check does not independently reject a block or change consensus.
7. Defer ABCI++ integration and consensus-critical verification to a later
   design decision.

## Determinism requirements

Invariant checks intended for deterministic execution must not depend on:

- wall-clock time;
- randomness;
- network calls or external mutable services;
- nondeterministic map or collection iteration;
- environment-specific state.

Iteration and result ordering must be explicitly deterministic.

## State commitment semantics

The implementation must distinguish:

- `ObservedAppHash`: the application-state commitment being checked;
- `VerificationResult`: the outcome of running an invariant;
- `ResultCommitment`: a commitment to the verification result, if/when one
  is defined by the protocol.

A verification result must not be written into the exact state snapshot whose
application hash it claims to verify. Doing so would introduce a
self-reference. Result persistence must therefore be designed with a clear
height/snapshot boundary.

## Consequences

- The verification engine can be unit-tested without an application or
  consensus node.
- The Cosmos SDK module owns persistence and application integration.
- The MVP can be developed without maintaining a CometBFT fork.
- Observational results provide evidence but do not constitute a consensus
  validity rule.
- A future consensus-critical mode requires a separate specification covering
  deterministic execution, failure semantics, validator compatibility, and
  the precise ABCI++ integration points.

## Next step

Implement the persistent invariant registry on the Cosmos SDK KVStore, pin the
SDK dependency version explicitly, and add tests against that version. The
SDK version is intentionally not fixed by this ADR.
