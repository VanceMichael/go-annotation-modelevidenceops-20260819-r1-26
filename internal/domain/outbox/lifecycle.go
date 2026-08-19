package outbox

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value OutboxJob) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusPending:
		return next == StatusRunning
	case StatusRunning:
		return next == StatusDelivered
	case StatusDelivered:
		return next == StatusRetry
	case StatusRetry:
		return next == StatusDead
	default:
		return false
	}
}

func (value OutboxJob) Transition(next Status, now time.Time) (OutboxJob, error) {
	if !next.Valid() {
		return OutboxJob{}, fault.New(fault.CodeInvalid, "outbox.transition", "target status is invalid")
	}
	if !value.CanTransition(next) {
		return OutboxJob{}, fault.New(fault.CodePrecondition, "outbox.transition", "status transition is not allowed")
	}
	if now.IsZero() || now.Before(value.UpdatedAt) {
		return OutboxJob{}, fault.New(fault.CodeInvalid, "outbox.transition", "transition time is invalid")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value OutboxJob) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "outbox.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "outbox.version", "record version changed")
	}
	return nil
}
