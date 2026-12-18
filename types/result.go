package types

// Result records the outcome of one invariant evaluation.
type Result struct {
    InvariantID string `json:"invariant_id"`
    Version     uint32 `json:"version"`
    Height      uint64 `json:"height"`
    StateRoot   []byte `json:"state_root"`
    Valid       bool   `json:"valid"`
    Error       string `json:"error,omitempty"`
}

// Report is the deterministic output of a verification run.
type Report struct {
    Height  uint64   `json:"height"`
    Results []Result `json:"results"`
    Valid   bool     `json:"valid"`
}
