package disclosure

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value DisclosurePackage) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusDraft:
		return next == StatusReview
	case StatusReview:
		return next == StatusApproved
	case StatusApproved:
		return next == StatusReleased
	case StatusReleased:
		return next == StatusRecalled
	default:
		return false
	}
}

func (value DisclosurePackage) Transition(next Status, now time.Time) (DisclosurePackage, error) {
	if !next.Valid() {
		return DisclosurePackage{}, fault.New(fault.CodeInvalid, "disclosure.transition", "target status is invalid")
	}
	if !value.CanTransition(next) {
		return DisclosurePackage{}, fault.New(fault.CodePrecondition, "disclosure.transition", "status transition is not allowed")
	}
	if now.IsZero() || now.Before(value.UpdatedAt) {
		return DisclosurePackage{}, fault.New(fault.CodeInvalid, "disclosure.transition", "transition time is invalid")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value DisclosurePackage) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "disclosure.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "disclosure.version", "record version changed")
	}
	return nil
}
