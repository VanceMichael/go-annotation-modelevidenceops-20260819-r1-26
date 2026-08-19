package artifactversion

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value ArtifactVersion) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusRegistered:
		return next == StatusVerified
	case StatusVerified:
		return next == StatusSuperseded
	case StatusSuperseded:
		return next == StatusFrozen
	default:
		return false
	}
}

func (value ArtifactVersion) Transition(next Status, now time.Time) (ArtifactVersion, error) {
	if !next.Valid() {
		return ArtifactVersion{}, fault.New(fault.CodeInvalid, "artifactversion.transition", "target status is invalid")
	}
	if !value.CanTransition(next) {
		return ArtifactVersion{}, fault.New(fault.CodePrecondition, "artifactversion.transition", "status transition is not allowed")
	}
	if now.IsZero() || now.Before(value.UpdatedAt) {
		return ArtifactVersion{}, fault.New(fault.CodeInvalid, "artifactversion.transition", "transition time is invalid")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value ArtifactVersion) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "artifactversion.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "artifactversion.version", "record version changed")
	}
	return nil
}
