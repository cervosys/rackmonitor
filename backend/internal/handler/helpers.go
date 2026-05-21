package handler

import (
	"racktempmonitor/internal/model"

	"github.com/go-playground/validator/v10"
)

// buildValidationError converts a Gin/validator binding error into the API
// ValidationError response shape.
func buildValidationError(err error) model.ValidationError {
	var issues []model.ValidationIssue

	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range ve {
			issues = append(issues, model.ValidationIssue{
				Path:    fe.Field(),
				Message: fe.Tag() + " constraint violated",
			})
		}
	} else {
		issues = append(issues, model.ValidationIssue{
			Path:    "body",
			Message: err.Error(),
		})
	}

	return model.ValidationError{
		Error:  "VALIDATION_ERROR",
		Issues: issues,
	}
}
