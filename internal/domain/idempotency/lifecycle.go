package idempotency

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value IdempotencyKey) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusReserved:
		return next == StatusCompleted
	case StatusCompleted:
		return next == StatusExpired
	default:
		return false
	}
}

func (value IdempotencyKey) Transition(next Status, now time.Time) (IdempotencyKey, error) {
	if !next.Valid() {
		return IdempotencyKey{}, fault.New(fault.CodeInvalid, "idempotency.transition", "target status is invalid")
	}
	if !value.CanTransition(next) {
		return IdempotencyKey{}, fault.New(fault.CodePrecondition, "idempotency.transition", "status transition is not allowed")
	}
	if now.IsZero() || now.Before(value.UpdatedAt) {
		return IdempotencyKey{}, fault.New(fault.CodeInvalid, "idempotency.transition", "transition time is invalid")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value IdempotencyKey) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "idempotency.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "idempotency.version", "record version changed")
	}
	return nil
}
