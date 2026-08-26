package configuro

import (
	"fmt"

	"github.com/go-playground/validator/v10"
	"go.uber.org/multierr"
)

// MultiValidationError is an error holding multiple validation errors.
type MultiValidationError struct {
	error
}

// ValidationTagError is returned when validation failed by a tag.
type ValidationTagError struct {
	field   string
	message string
	err     error
	tag     string
}

// ValidationFuncError is returned when validation failed by the Validatable interface.
type ValidationFuncError struct {
	field string
	err   error
}

func newErrFieldTagValidation(field validator.FieldError, message string) *ValidationTagError {
	// validator.FieldError embeds error, so this holds for every real implementation.
	var fieldErr error
	if asErr, isErr := field.(error); isErr {
		fieldErr = asErr
	}

	return &ValidationTagError{
		field:   field.Namespace(),
		message: message,
		err:     fieldErr,
		tag:     field.Tag(),
	}
}

func newErrValidate(field string, err error) *ValidationFuncError {
	// TODO Get field name for extra context (need to update the recursive validate function to supply the path of the err)
	return &ValidationFuncError{
		field: field,
		err:   err,
	}
}

func (e *ValidationTagError) Error() string {
	return fmt.Sprintf(`%s: %s`, e.field, e.message)
}

func (e *ValidationFuncError) Error() string {
	return fmt.Sprintf(`%s`, e.err)
}

// Errors returns the list of errors held inside MultiValidationError.
func (e *MultiValidationError) Errors() []error {
	return multierr.Errors(e.error)
}

// Unwrap to support errors IS|AS
func (e *ValidationTagError) Unwrap() error {
	return e.err
}

// Unwrap to support errors IS|AS
func (e *ValidationFuncError) Unwrap() error {
	return e.err
}

// Unwrap to support errors IS|AS
func (e *MultiValidationError) Unwrap() error {
	return e.error
}
