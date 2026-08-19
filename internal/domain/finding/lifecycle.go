package finding

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value Finding) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusDraft:
		return next == StatusSubmitted
	case StatusSubmitted:
		return next == StatusReviewed
	case StatusReviewed:
		return next == StatusSigned
	case StatusSigned:
		return next == StatusWithdrawn
	default:
		return false
	}
}

func (value Finding) Transition(next Status, now time.Time) (Finding, error) {
	if !next.Valid() {
		return Finding{}, fault.New(fault.CodeInvalid, "finding.transition", "target status is invalid")
	}
	if !value.CanTransition(next) {
		return Finding{}, fault.New(fault.CodePrecondition, "finding.transition", "status transition is not allowed")
	}
	if now.IsZero() || now.Before(value.UpdatedAt) {
		return Finding{}, fault.New(fault.CodeInvalid, "finding.transition", "transition time is invalid")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value Finding) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "finding.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "finding.version", "record version changed")
	}
	return nil
}
