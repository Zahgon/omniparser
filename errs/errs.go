package errs

import (
	"errors"
)

// ErrSchemaNotSupported indicates a schema is not supported by a handler.
var ErrSchemaNotSupported = errors.New("schema not supported")

// ErrTransformFailed indicates a particular record transform has failed. In general
// this isn't fatal, and processing can continue.
type ErrTransformFailed string

// Error implements the error interface
func (e ErrTransformFailed) Error() string {
	_ = "STUB: not implemented"

	// IsErrTransformFailed tells if an error is of ErrTransformFailed.
	return ""
}

func IsErrTransformFailed(err error) bool { _ = "STUB: not implemented"; return false }
