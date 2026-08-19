package custody

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value CustodyTransfer) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusPrepared:
		return next == StatusAccepted
	case StatusAccepted:
		return next == StatusRejected
	case StatusRejected:
		return next == StatusReturned
	default:
		return false
	}
}

func (value CustodyTransfer) Transition(next Status, now time.Time) (CustodyTransfer, error) {
	if !next.Valid() {
		return CustodyTransfer{}, fault.New(fault.CodeInvalid, "custody.transition", "target status is invalid")
	}
	if !value.CanTransition(next) {
		return CustodyTransfer{}, fault.New(fault.CodePrecondition, "custody.transition", "status transition is not allowed")
	}
	if now.IsZero() || now.Before(value.UpdatedAt) {
		return CustodyTransfer{}, fault.New(fault.CodeInvalid, "custody.transition", "transition time is invalid")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value CustodyTransfer) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "custody.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "custody.version", "record version changed")
	}
	return nil
}
