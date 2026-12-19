package keeper

import (
    "encoding/json"
    "errors"
    "fmt"
    "sort"

    sdk "github.com/cosmos/cosmos-sdk/types"
    storetypes "github.com/cosmos/cosmos-sdk/store/types"

    "github.com/ugodai/x-invariant/types"
)

var (
    ErrDescriptorNotFound = errors.New("invariant descriptor not found")
    descriptorPrefix = []byte{0x01, 0x01}
)

// StoreKeeper persists invariant descriptors in the module's Cosmos SDK KVStore.
// The caller must provide the module's own StoreKey.
type StoreKeeper struct {
    storeKey storetypes.StoreKey
}

func NewStoreKeeper(key storetypes.StoreKey) StoreKeeper {
    if key == nil { panic("x/invariant: nil store key") }
    return StoreKeeper{storeKey: key}
}

func descriptorKey(id string) []byte {
    key := make([]byte, len(descriptorPrefix)+len(id))
    copy(key, descriptorPrefix)
    copy(key[len(descriptorPrefix):], id)
    return key
}

func (k StoreKeeper) Set(ctx sdk.Context, d types.InvariantDescriptor) error {
    if err := d.Validate(); err != nil { return err }
    bz, err := json.Marshal(d)
    if err != nil { return fmt.Errorf("marshal invariant descriptor: %w", err) }
    ctx.KVStore(k.storeKey).Set(descriptorKey(d.ID), bz)
    return nil
}

func (k StoreKeeper) Get(ctx sdk.Context, id string) (types.InvariantDescriptor, error) {
    bz := ctx.KVStore(k.storeKey).Get(descriptorKey(id))
    if bz == nil { return types.InvariantDescriptor{}, fmt.Errorf("%w: %s", ErrDescriptorNotFound, id) }
    var d types.InvariantDescriptor
    if err := json.Unmarshal(bz, &d); err != nil { return types.InvariantDescriptor{}, fmt.Errorf("unmarshal invariant descriptor %q: %w", id, err) }
    if err := d.Validate(); err != nil { return types.InvariantDescriptor{}, fmt.Errorf("stored invariant descriptor %q is invalid: %w", id, err) }
    return d, nil
}

func (k StoreKeeper) List(ctx sdk.Context) ([]types.InvariantDescriptor, error) {
    store := ctx.KVStore(k.storeKey)
    iterator := store.Iterator(descriptorPrefix, prefixEnd(descriptorPrefix))
    defer iterator.Close()

    descriptors := make([]types.InvariantDescriptor, 0)
    for ; iterator.Valid(); iterator.Next() {
        var d types.InvariantDescriptor
        if err := json.Unmarshal(iterator.Value(), &d); err != nil { return nil, fmt.Errorf("unmarshal invariant descriptor: %w", err) }
        if err := d.Validate(); err != nil { return nil, err }
        descriptors = append(descriptors, d)
    }
    sort.Slice(descriptors, func(i, j int) bool { return descriptors[i].ID < descriptors[j].ID })
    return descriptors, nil
}

func (k StoreKeeper) InitGenesis(ctx sdk.Context, genesis types.GenesisState) error {
    if err := genesis.Validate(); err != nil { return err }
    store := ctx.KVStore(k.storeKey)
    // Remove existing registry entries before importing genesis.
    iterator := store.Iterator(descriptorPrefix, prefixEnd(descriptorPrefix))
    keys := make([][]byte, 0)
    for ; iterator.Valid(); iterator.Next() { keys = append(keys, iterator.Key()) }
    iterator.Close()
    for _, key := range keys { store.Delete(key) }
    for _, d := range genesis.Invariants {
        if err := k.Set(ctx, d); err != nil { return err }
    }
    return nil
}

func (k StoreKeeper) ExportGenesis(ctx sdk.Context) (types.GenesisState, error) {
    descriptors, err := k.List(ctx)
    if err != nil { return types.GenesisState{}, err }
    return types.GenesisState{Invariants: descriptors}, nil
}

func prefixEnd(prefix []byte) []byte {
    end := append([]byte(nil), prefix...)
    for i := len(end)-1; i >= 0; i-- {
        if end[i] < 0xff { end[i]++; return end[:i+1] }
    }
    return nil
}
