# x-invariant

## Persistent registry (v0.2 patch)

The `keeper.StoreKeeper` stores `InvariantDescriptor` metadata in the module's
Cosmos SDK KVStore. Executable `types.Invariant` implementations remain
runtime Go objects and are not serialized into chain state.

`InitGenesis` imports a validated, ID-sorted `GenesisState`; `ExportGenesis`
returns descriptors in deterministic ID order. This patch targets Cosmos SDK
v0.50.13 and uses the SDK `sdk.Context` / `StoreKey` KVStore API.

Apply and test:

```sh
git am 0002-persistent-invariant-registry.patch
go test ./...
```

The app must mount a dedicated KVStore key named `invariant` and pass that key
to `keeper.NewStoreKeeper`. This patch does not yet add application-specific
module-manager wiring, message/query services, or consensus-critical checks.
