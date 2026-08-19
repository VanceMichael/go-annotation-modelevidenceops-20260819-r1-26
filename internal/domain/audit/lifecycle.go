package audit

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value AuditEvent) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusRecorded:
		return next == StatusExported
	case StatusExported:
		return next == StatusArchived
	default:
		return false
	}
}

func (value AuditEvent) Transition(next Status, now time.Time) (AuditEvent, error) {
	if !next.Valid() {
		return AuditEvent{}, fault.New(fault.CodeInvalid, "audit.transition", "target status is invalid")
	}
	if !value.CanTransition(next) {
		return AuditEvent{}, fault.New(fault.CodePrecondition, "audit.transition", "status transition is not allowed")
	}
	if now.IsZero() || now.Before(value.UpdatedAt) {
		return AuditEvent{}, fault.New(fault.CodeInvalid, "audit.transition", "transition time is invalid")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value AuditEvent) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "audit.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "audit.version", "record version changed")
	}
	return nil
}
