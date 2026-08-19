package examiner

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value Examiner) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusPending:
		return next == StatusActive
	case StatusActive:
		return next == StatusSuspended
	case StatusSuspended:
		return next == StatusRetired
	default:
		return false
	}
}

func (value Examiner) Transition(next Status, now time.Time) (Examiner, error) {
	if !next.Valid() {
		return Examiner{}, fault.New(fault.CodeInvalid, "examiner.transition", "target status is invalid")
	}
	if !value.CanTransition(next) {
		return Examiner{}, fault.New(fault.CodePrecondition, "examiner.transition", "status transition is not allowed")
	}
	if now.IsZero() || now.Before(value.UpdatedAt) {
		return Examiner{}, fault.New(fault.CodeInvalid, "examiner.transition", "transition time is invalid")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value Examiner) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "examiner.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "examiner.version", "record version changed")
	}
	return nil
}
