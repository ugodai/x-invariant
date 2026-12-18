package keeper

import (
    "errors"
    "fmt"
    "sort"
    "strings"
    "sync"

    "github.com/ugodai/x-invariant/types"
)

var (
    ErrInvalidInvariant = errors.New("invalid invariant")
    ErrDuplicateID      = errors.New("invariant ID already registered")
    ErrNotFound         = errors.New("invariant not found")
)

// Registry is an in-memory definition registry. A Cosmos SDK keeper can
// persist the definitions in the module store without changing this API.
type Registry struct {
    mu         sync.RWMutex
    invariants map[string]types.Invariant
}

func NewRegistry() *Registry {
    return &Registry{invariants: make(map[string]types.Invariant)}
}

func (r *Registry) Register(inv types.Invariant) error {
    if inv == nil || strings.TrimSpace(inv.ID()) == "" || inv.Version() == 0 {
        return ErrInvalidInvariant
    }

    r.mu.Lock()
    defer r.mu.Unlock()

    id := inv.ID()
    if _, exists := r.invariants[id]; exists {
        return fmt.Errorf("%w: %s", ErrDuplicateID, id)
    }
    r.invariants[id] = inv
    return nil
}

func (r *Registry) Resolve(id string) (types.Invariant, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    inv, ok := r.invariants[id]
    if !ok {
        return nil, fmt.Errorf("%w: %s", ErrNotFound, id)
    }
    return inv, nil
}

func (r *Registry) List() []types.Invariant {
    r.mu.RLock()
    defer r.mu.RUnlock()

    ids := make([]string, 0, len(r.invariants))
    for id := range r.invariants {
        ids = append(ids, id)
    }
    sort.Strings(ids)

    out := make([]types.Invariant, 0, len(ids))
    for _, id := range ids {
        out = append(out, r.invariants[id])
    }
    return out
}
