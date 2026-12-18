package keeper

import (
    "context"

    "github.com/ugodai/x-invariant/types"
)

// Verifier executes registered checks. Verification order is stable by ID.
type Verifier struct {
    registry *Registry
}

func NewVerifier(registry *Registry) *Verifier {
    return &Verifier{registry: registry}
}

func (v *Verifier) Verify(ctx context.Context, id string, input types.Context) (types.Result, error) {
    inv, err := v.registry.Resolve(id)
    if err != nil {
        return types.Result{}, err
    }
    return evaluate(ctx, inv, input), nil
}

func (v *Verifier) VerifyAll(ctx context.Context, input types.Context) types.Report {
    invariants := v.registry.List()
    report := types.Report{
        Height: input.Height,
        Results: make([]types.Result, 0, len(invariants)),
        Valid: true,
    }

    for _, inv := range invariants {
        result := evaluate(ctx, inv, input)
        report.Results = append(report.Results, result)
        if !result.Valid {
            report.Valid = false
        }
    }
    return report
}

func evaluate(ctx context.Context, inv types.Invariant, input types.Context) types.Result {
    result := types.Result{
        InvariantID: inv.ID(),
        Version: inv.Version(),
        Height: input.Height,
        StateRoot: append([]byte(nil), input.StateRoot...),
        Valid: true,
    }
    if err := inv.Verify(ctx, input); err != nil {
        result.Valid = false
        result.Error = err.Error()
    }
    return result
}
