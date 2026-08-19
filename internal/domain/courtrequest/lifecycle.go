package courtrequest

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value CourtRequest) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusReceived:
		return next == StatusValidated
	case StatusValidated:
		return next == StatusFulfilled
	case StatusFulfilled:
		return next == StatusRejected
	case StatusRejected:
		return next == StatusWithdrawn
	default:
		return false
	}
}

func (value CourtRequest) Transition(next Status, now time.Time) (CourtRequest, error) {
	validation := newTransitionValidation(value.Status, next, value.UpdatedAt, now)
	if err := validation.Validate(); err != nil {
		return CourtRequest{}, err
	}
	if !value.CanTransition(next) {
		return CourtRequest{}, fault.New(fault.CodePrecondition, "courtrequest.transition", "status transition skips a required evidence stage")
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
