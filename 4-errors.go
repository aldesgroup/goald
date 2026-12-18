package goald

import (
	"fmt"
	"runtime/debug"

	"github.com/aldesgroup/goald/v2/features/logging"
)

// ------------------------------------------------------------------------------------------------
// Goald Error type
// ------------------------------------------------------------------------------------------------

type Error interface {
	Error() string
	IsTechnical() bool
}

type errorImpl struct {
	err         error
	isTechnical bool
}

// type check
var _ Error = (*errorImpl)(nil)

func (e *errorImpl) Error() string {
	return e.err.Error()
}

func (e *errorImpl) IsTechnical() bool {
	return e.isTechnical
}

// ------------------------------------------------------------------------------------------------
// Easier error wrapping
// ------------------------------------------------------------------------------------------------

// New functional error
func FuncError(msg string, params ...any) Error {
	return &errorImpl{err: fmt.Errorf(msg, params...), isTechnical: false}
}

// New technical error
func TechError(msg string, params ...any) Error {
	return &errorImpl{err: fmt.Errorf(msg, params...), isTechnical: true}
}

// New technical error with a technical cause
func TechErrorC(cause error, msg string, params ...any) Error {
	if cause == nil {
		return nil
	}
	return &errorImpl{err: fmt.Errorf(fmt.Sprintf(msg, params...)+" --==|| Cause: %w", cause), isTechnical: true}
}

// Simple wrapper around a technical error
func TechErr(err error) Error {
	if err == nil {
		return nil
	}

	return &errorImpl{err: err, isTechnical: true}
}

// New error with a cause, either functional or technical depending on the cause
func NewErrorC(cause Error, msg string, params ...any) Error {
	if cause == nil {
		return nil
	}
	if cause.IsTechnical() {
		return TechErrorC(cause.(error), msg, params...)
	}
	return funcErrorC(cause.(error), msg, params...)
}

// New technical error with a technical cause
func funcErrorC(cause error, msg string, params ...any) Error {
	return &errorImpl{err: fmt.Errorf(fmt.Sprintf(msg, params...)+" --==|| Cause: %w", cause), isTechnical: false}
}

// ------------------------------------------------------------------------------------------------
// Recovering
// ------------------------------------------------------------------------------------------------

// RecoverError recovers from a panic and logs the error along with the stack trace using the provided logger.
// How to use: defer RecoverError(logger, "An error occurred while doing %s", "stuff")
func RecoverError(logger logging.ILogger, msg string, params ...any) {
	if err := recover(); err != nil {
		// TODO change
		logger.Error(false, fmt.Sprintf(msg+". Cause: %v. Stack: \n%s", append(params, err, string(debug.Stack()))...))
	}
}
