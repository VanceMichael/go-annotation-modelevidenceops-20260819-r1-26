package examination

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value ExaminationJob) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusQueued:
		return next == StatusAssigned
	case StatusAssigned:
		return next == StatusRunning
	case StatusRunning:
		return next == StatusReview
	case StatusReview:
		return next == StatusSigned
	case StatusSigned:
		return next == StatusFailed
	default:
		return false
	}
}

func (value ExaminationJob) Transition(next Status, now time.Time) (ExaminationJob, error) {
	if !next.Valid() {
		return ExaminationJob{}, fault.New(fault.CodeInvalid, "examination.transition", "target status is invalid")
	}
	if !value.CanTransition(next) {
		return ExaminationJob{}, fault.New(fault.CodePrecondition, "examination.transition", "status transition is not allowed")
	}
	if now.IsZero() || now.Before(value.UpdatedAt) {
		return ExaminationJob{}, fault.New(fault.CodeInvalid, "examination.transition", "transition time is invalid")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value ExaminationJob) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "examination.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "examination.version", "record version changed")
	}
	return nil
}
