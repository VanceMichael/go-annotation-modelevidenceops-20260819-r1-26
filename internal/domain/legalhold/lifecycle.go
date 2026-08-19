package legalhold

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value LegalHold) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusDraft:
		return next == StatusActive
	case StatusActive:
		return next == StatusReleased
	case StatusReleased:
		return next == StatusExpired
	default:
		return false
	}
}

func (value LegalHold) Transition(next Status, now time.Time) (LegalHold, error) {
	if !next.Valid() {
		return LegalHold{}, fault.New(fault.CodeInvalid, "legalhold.transition", "target status is invalid")
	}
	if !value.CanTransition(next) {
		return LegalHold{}, fault.New(fault.CodePrecondition, "legalhold.transition", "status transition is not allowed")
	}
	if now.IsZero() || now.Before(value.UpdatedAt) {
		return LegalHold{}, fault.New(fault.CodeInvalid, "legalhold.transition", "transition time is invalid")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value LegalHold) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "legalhold.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "legalhold.version", "record version changed")
	}
	return nil
}
