package keeper

import (
    "context"
    "errors"
    "testing"

    "github.com/ugodai/x-invariant/types"
)

type testInvariant struct {
    id string
    version uint32
    err error
}

func (i testInvariant) ID() string { return i.id }
func (i testInvariant) Version() uint32 { return i.version }
func (i testInvariant) Verify(context.Context, types.Context) error { return i.err }

func TestRegisterResolveAndDuplicate(t *testing.T) {
    registry := NewRegistry()
    inv := testInvariant{id: "INV-001", version: 1}
    if err := registry.Register(inv); err != nil { t.Fatal(err) }
    if _, err := registry.Resolve("INV-001"); err != nil { t.Fatal(err) }
    if err := registry.Register(inv); !errors.Is(err, ErrDuplicateID) {
        t.Fatalf("expected ErrDuplicateID, got %v", err)
    }
}

func TestVerifyAllStableOrderAndFailure(t *testing.T) {
    registry := NewRegistry()
    _ = registry.Register(testInvariant{id: "INV-002", version: 1})
    _ = registry.Register(testInvariant{id: "INV-001", version: 1, err: errors.New("broken")})

    report := NewVerifier(registry).VerifyAll(context.Background(), types.Context{
        Height: 7, StateRoot: []byte{1, 2, 3},
    })

    if report.Valid { t.Fatal("expected invalid report") }
    if len(report.Results) != 2 { t.Fatalf("expected 2 results, got %d", len(report.Results)) }
    if report.Results[0].InvariantID != "INV-001" || report.Results[1].InvariantID != "INV-002" {
        t.Fatalf("results are not in stable ID order: %+v", report.Results)
    }
    if report.Results[0].Valid || !report.Results[1].Valid {
        t.Fatalf("unexpected result validity: %+v", report.Results)
    }
}
