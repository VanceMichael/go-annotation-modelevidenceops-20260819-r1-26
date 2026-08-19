package courtrequest

import (
	"modelevidenceops/internal/fault"
	"time"
)

type transitionValidation struct {
	current        Status
	next           Status
	previousTime   time.Time
	transitionTime time.Time
}

func newTransitionValidation(current, next Status, previousTime, transitionTime time.Time) transitionValidation {
	return transitionValidation{current: current, next: next, previousTime: previousTime, transitionTime: transitionTime}
}
func (validation transitionValidation) Validate() error {
	if !validation.current.Valid() {
		return fault.New(fault.CodeInvalid, "courtrequest.transition", "current status is invalid")
	}
	if !validation.next.Valid() {
		return fault.New(fault.CodeInvalid, "courtrequest.transition", "target status is invalid")
	}
	if validation.transitionTime.IsZero() {
		return fault.New(fault.CodeInvalid, "courtrequest.transition", "transition time is required")
	}
	if validation.transitionTime.Before(validation.previousTime) {
		return fault.New(fault.CodeInvalid, "courtrequest.transition", "transition time precedes current record")
	}
	return nil
}
func (validation transitionValidation) Current() Status           { return validation.current }
func (validation transitionValidation) Next() Status              { return validation.next }
func (validation transitionValidation) PreviousTime() time.Time   { return validation.previousTime }
func (validation transitionValidation) TransitionTime() time.Time { return validation.transitionTime }
func (validation transitionValidation) IsReplay() bool            { return validation.current == validation.next }
