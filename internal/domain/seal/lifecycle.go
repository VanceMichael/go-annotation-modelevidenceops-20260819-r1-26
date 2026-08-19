package seal

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value EvidenceSeal) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusDraft:
		return next == StatusActive
	case StatusActive:
		return next == StatusBroken
	case StatusBroken:
		return next == StatusReplaced
	default:
		return false
	}
}

func (value EvidenceSeal) Transition(next Status, now time.Time) (EvidenceSeal, error) {
	if !next.Valid() {
		return EvidenceSeal{}, fault.New(fault.CodeInvalid, "seal.transition", "target status is invalid")
	}
	if !value.CanTransition(next) {
		return EvidenceSeal{}, fault.New(fault.CodePrecondition, "seal.transition", "status transition is not allowed")
	}
	if now.IsZero() || now.Before(value.UpdatedAt) {
		return EvidenceSeal{}, fault.New(fault.CodeInvalid, "seal.transition", "transition time is invalid")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value EvidenceSeal) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "seal.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "seal.version", "record version changed")
	}
	return nil
}
