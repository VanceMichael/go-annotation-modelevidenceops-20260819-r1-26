package review

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value ReviewSignature) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusRequested:
		return next == StatusApproved
	case StatusApproved:
		return next == StatusRejected
	case StatusRejected:
		return next == StatusRevoked
	default:
		return false
	}
}

func (value ReviewSignature) Transition(next Status, now time.Time) (ReviewSignature, error) {
	if !next.Valid() {
		return ReviewSignature{}, fault.New(fault.CodeInvalid, "review.transition", "target status is invalid")
	}
	if !value.CanTransition(next) {
		return ReviewSignature{}, fault.New(fault.CodePrecondition, "review.transition", "status transition is not allowed")
	}
	if now.IsZero() || now.Before(value.UpdatedAt) {
		return ReviewSignature{}, fault.New(fault.CodeInvalid, "review.transition", "transition time is invalid")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value ReviewSignature) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "review.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "review.version", "record version changed")
	}
	return nil
}
