package configuro

import (
	"fmt"

	"github.com/go-playground/validator/v10"
	"go.uber.org/multierr"
)

// ErrValidationErrors Error that hold multiple errors.
type ErrValidationErrors struct {
	error
}

// ErrValidationTag Error if validation failed by a tag
type ErrValidationTag struct {
	field   string
	message string
	err     error
	tag     string
}

// ErrValidationFunc Error if validation failed by Validatable Interface.
type ErrValidationFunc struct {
	field string
	err   error
}

func newErrFieldTagValidation(field validator.FieldError, message string) *ErrValidationTag {
	// validator.FieldError embeds error, so this holds for every real implementation.
	var fieldErr error
	if asErr, isErr := field.(error); isErr {
		fieldErr = asErr
	}

	return &ErrValidationTag{
		field:   field.Namespace(),
		message: message,
		err:     fieldErr,
		tag:     field.Tag(),
	}
}

func newErrValidate(field string, err error) *ErrValidationFunc {
	// TODO Get field name for extra context (need to update the recursive validate function to supply the path of the err)
	return &ErrValidationFunc{
		field: field,
		err:   err,
	}
}

func (e *ErrValidationTag) Error() string {
	return fmt.Sprintf(`%s: %s`, e.field, e.message)
}

func (e *ErrValidationFunc) Error() string {
	return fmt.Sprintf(`%s`, e.err)
}

// Errors Return a list of Errors held inside ErrValidationErrors.
func (e *ErrValidationErrors) Errors() []error {
	return multierr.Errors(e.error)
}

// Unwrap to support errors IS|AS
func (e *ErrValidationTag) Unwrap() error {
	return e.err
}

// Unwrap to support errors IS|AS
func (e *ErrValidationFunc) Unwrap() error {
	return e.err
}

// Unwrap to support errors IS|AS
func (e *ErrValidationErrors) Unwrap() error {
	return e.error
}
