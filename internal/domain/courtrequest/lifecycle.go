package courtrequest

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value CourtRequest) CanTransition(next Status) bool { return next.Valid() }

func (value CourtRequest) Transition(next Status, now time.Time) (CourtRequest, error) {
	if !next.Valid() {
		return CourtRequest{}, fault.New(fault.CodeInvalid, "courtrequest.transition", "target status is invalid")
	}
	if !value.CanTransition(next) {
		return CourtRequest{}, fault.New(fault.CodePrecondition, "courtrequest.transition", "status transition is not allowed")
	}
	if now.IsZero() || now.Before(value.UpdatedAt) {
		return CourtRequest{}, fault.New(fault.CodeInvalid, "courtrequest.transition", "transition time is invalid")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value CourtRequest) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "courtrequest.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "courtrequest.version", "record version changed")
	}
	return nil
}
