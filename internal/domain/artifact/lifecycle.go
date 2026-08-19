package artifact

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value ModelArtifact) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusReceived:
		return next == StatusHashed
	case StatusHashed:
		return next == StatusSealed
	case StatusSealed:
		return next == StatusQuarantined
	case StatusQuarantined:
		return next == StatusReleased
	default:
		return false
	}
}

func (value ModelArtifact) Transition(next Status, now time.Time) (ModelArtifact, error) {
	if !next.Valid() {
		return ModelArtifact{}, fault.New(fault.CodeInvalid, "artifact.transition", "target status is invalid")
	}
	if !value.CanTransition(next) {
		return ModelArtifact{}, fault.New(fault.CodePrecondition, "artifact.transition", "status transition is not allowed")
	}
	if now.IsZero() || now.Before(value.UpdatedAt) {
		return ModelArtifact{}, fault.New(fault.CodeInvalid, "artifact.transition", "transition time is invalid")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value ModelArtifact) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "artifact.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "artifact.version", "record version changed")
	}
	return nil
}
