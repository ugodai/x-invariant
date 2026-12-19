package types

import (
    "errors"
    "strings"
)

// InvariantDescriptor is the persistable metadata for an invariant.
// Executable Go implementations are registered separately at runtime.
type InvariantDescriptor struct {
    ID      string `json:"id"`
    Version uint32 `json:"version"`
    Enabled bool   `json:"enabled"`
}

func (d InvariantDescriptor) Validate() error {
    if strings.TrimSpace(d.ID) == "" || d.Version == 0 {
        return errors.New("invalid invariant descriptor")
    }
    return nil
}

// GenesisState contains descriptors in deterministic ID order.
type GenesisState struct {
    Invariants []InvariantDescriptor `json:"invariants"`
}

func (g GenesisState) Validate() error {
    seen := make(map[string]struct{}, len(g.Invariants))
    previous := ""
    for i, d := range g.Invariants {
        if err := d.Validate(); err != nil { return err }
        if _, ok := seen[d.ID]; ok { return errors.New("duplicate invariant ID: " + d.ID) }
        seen[d.ID] = struct{}{}
        if i > 0 && d.ID <= previous { return errors.New("genesis invariants must be sorted by ID") }
        previous = d.ID
    }
    return nil
}
