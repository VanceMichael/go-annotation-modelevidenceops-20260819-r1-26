package retention

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value RetentionPolicy) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusDraft:
		return next == StatusActive
	case StatusActive:
		return next == StatusSuperseded
	case StatusSuperseded:
		return next == StatusRetired
	default:
		return false
	}
}

func (value RetentionPolicy) Transition(next Status, now time.Time) (RetentionPolicy, error) {
	if !next.Valid() {
		return RetentionPolicy{}, fault.New(fault.CodeInvalid, "retention.transition", "target status is invalid")
	}
	if !value.CanTransition(next) {
		return RetentionPolicy{}, fault.New(fault.CodePrecondition, "retention.transition", "status transition is not allowed")
	}
	if now.IsZero() || now.Before(value.UpdatedAt) {
		return RetentionPolicy{}, fault.New(fault.CodeInvalid, "retention.transition", "transition time is invalid")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value RetentionPolicy) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "retention.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "retention.version", "record version changed")
	}
	return nil
}
