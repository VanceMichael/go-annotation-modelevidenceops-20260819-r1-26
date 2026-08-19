package fault

import "errors"

type Code string

const (
	CodeInvalid      Code = "invalid"
	CodeNotFound     Code = "not_found"
	CodeConflict     Code = "conflict"
	CodePrecondition Code = "precondition"
	CodeCanceled     Code = "canceled"
	CodeInternal     Code = "internal"
)

type Error struct {
	Code               Code
	Operation, Message string
	Cause              error
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return e.Operation + ": " + e.Message + ": " + e.Cause.Error()
	}
	return e.Operation + ": " + e.Message
}
func (e *Error) Unwrap() error { return e.Cause }
func New(code Code, operation, message string) error {
	return &Error{Code: code, Operation: operation, Message: message}
}
func Wrap(code Code, operation, message string, cause error) error {
	if cause == nil {
		return nil
	}
	return &Error{Code: code, Operation: operation, Message: message, Cause: cause}
}
func CodeOf(err error) Code {
	var target *Error
	if errors.As(err, &target) {
		return target.Code
	}
	return CodeInternal
}
