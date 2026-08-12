package dto

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

// validate is a package-level singleton validator instance.
//
// Go concept: We initialize this once at package load time using a var block.
// go-playground/validator is designed to be reused — creating a new instance
// per request is wasteful as it builds reflection caches on initialization.
//
// Laravel equivalent: Laravel's validator is also a singleton managed by
// the service container. Same concept, explicit in Go.
var validate = validator.New()

// ValidationError represents a single field validation failure.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Validate validates any struct using go-playground/validator tags.
// It returns a slice of ValidationError (one per failed field) or nil.
//
// Go concept: interface{} (or 'any' in Go 1.18+) is Go's equivalent of
// PHP's mixed type or TypeScript's any — it accepts any value.
// We use it here so this function works with any request struct.
func Validate(s interface{}) []ValidationError {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	// Type assertion: we know the error from validate.Struct() is always
	// of type validator.ValidationErrors — a slice of field errors.
	// Go concept: Type assertions (err.(Type)) extract a concrete type from
	// an interface. This is similar to PHP's instanceof check + cast.
	var errors []ValidationError
	for _, fieldErr := range err.(validator.ValidationErrors) {
		errors = append(errors, ValidationError{
			Field:   strings.ToLower(fieldErr.Field()),
			Message: formatValidationMessage(fieldErr),
		})
	}
	return errors
}

// formatValidationMessage returns a human-readable error message for a
// validation failure. This is called per-field and generates messages
// similar to what Laravel returns by default.
func formatValidationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", strings.ToLower(fe.Field()))
	case "email":
		return "must be a valid email address"
	case "min":
		return fmt.Sprintf("must be at least %s characters", fe.Param())
	case "max":
		return fmt.Sprintf("must not exceed %s characters", fe.Param())
	case "oneof":
		return fmt.Sprintf("must be one of: %s", fe.Param())
	default:
		return fmt.Sprintf("failed validation: %s", fe.Tag())
	}
}
