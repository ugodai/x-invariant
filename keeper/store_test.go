package keeper

import (
    "testing"

    "github.com/cosmos/cosmos-sdk/store"
    storetypes "github.com/cosmos/cosmos-sdk/store/types"
    sdk "github.com/cosmos/cosmos-sdk/types"
    dbm "github.com/cosmos/cosmos-db"

    "github.com/ugodai/x-invariant/types"
)

func newTestContext(t *testing.T) (sdk.Context, storetypes.StoreKey) {
    t.Helper()
    key := storetypes.NewKVStoreKey("invariant")
    db := dbm.NewMemDB()
    cms := store.NewCommitMultiStore(db, nil, nil)
    cms.MountStoreWithDB(key, storetypes.StoreTypeIAVL, db)
    if err := cms.LoadLatestVersion(); err != nil { t.Fatal(err) }
    ctx := sdk.NewContext(cms, sdk.Header{}, false, nil)
    return ctx, key
}

func TestStoreKeeperGenesisRoundTrip(t *testing.T) {
    ctx, key := newTestContext(t)
    keeper := NewStoreKeeper(key)

    genesis := types.GenesisState{Invariants: []types.InvariantDescriptor{
        {ID: "INV-001", Version: 1, Enabled: true},
        {ID: "INV-002", Version: 2, Enabled: false},
    }}
    if err := keeper.InitGenesis(ctx, genesis); err != nil { t.Fatal(err) }

    got, err := keeper.ExportGenesis(ctx)
    if err != nil { t.Fatal(err) }
    if len(got.Invariants) != 2 || got.Invariants[0].ID != "INV-001" || got.Invariants[1].ID != "INV-002" {
        t.Fatalf("unexpected genesis export: %+v", got)
    }

    descriptor, err := keeper.Get(ctx, "INV-002")
    if err != nil { t.Fatal(err) }
    if descriptor.Version != 2 || descriptor.Enabled { t.Fatalf("unexpected descriptor: %+v", descriptor) }
}

func TestStoreKeeperRejectsDuplicateGenesis(t *testing.T) {
    ctx, key := newTestContext(t)
    keeper := NewStoreKeeper(key)
    genesis := types.GenesisState{Invariants: []types.InvariantDescriptor{
        {ID: "INV-001", Version: 1},
        {ID: "INV-001", Version: 2},
    }}
    if err := keeper.InitGenesis(ctx, genesis); err == nil { t.Fatal("expected duplicate ID error") }
}
