package types

import "context"

// Context contains deterministic data supplied by the host application.
// Implementations must not read wall-clock time, randomness, or external state.
type Context struct {
    Height       uint64
    StateRoot    []byte
    PreviousRoot []byte
}

// Invariant is a deterministic, versioned state predicate.
type Invariant interface {
    ID() string
    Version() uint32
    Verify(context.Context, Context) error
}
