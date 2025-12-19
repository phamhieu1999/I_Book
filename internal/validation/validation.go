package validation

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// ValidationErrorResponse represents a validation error response
type ValidationErrorResponse struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Errors  map[string]string `json:"errors,omitempty"`
}

// HandleValidationError converts validator errors to user-friendly messages
func HandleValidationError(err error) *ValidationErrorResponse {
	ve, ok := err.(validator.ValidationErrors)
	if !ok {
		return &ValidationErrorResponse{
			Code:    "VALIDATION_ERROR",
			Message: "Invalid request format",
			Errors:  map[string]string{"_general": err.Error()},
		}
	}

	errors := make(map[string]string)
	for _, e := range ve {
		field := strings.ToLower(e.Field())
		errors[field] = getValidationMessage(e)
	}

	return &ValidationErrorResponse{
		Code:    "VALIDATION_ERROR",
		Message: "Validation failed. Please check your input.",
		Errors:  errors,
	}
}

// getValidationMessage returns user-friendly error message for validation tag
func getValidationMessage(e validator.FieldError) string {
	field := strings.ToLower(e.Field())
	
	switch e.Tag() {
	case "required":
		return field + " is required"
	case "email":
		return field + " must be a valid email address"
	case "min":
		return field + " must be at least " + e.Param() + " characters"
	case "max":
		return field + " must be at most " + e.Param() + " characters"
	case "len":
		return field + " must be exactly " + e.Param() + " characters"
	case "gte":
		return field + " must be greater than or equal to " + e.Param()
	case "lte":
		return field + " must be less than or equal to " + e.Param()
	case "gt":
		return field + " must be greater than " + e.Param()
	case "lt":
		return field + " must be less than " + e.Param()
	case "oneof":
		return field + " must be one of: " + strings.ReplaceAll(e.Param(), " ", ", ")
	case "numeric":
		return field + " must be a number"
	case "alpha":
		return field + " must contain only letters"
	case "alphanum":
		return field + " must contain only letters and numbers"
	default:
		return field + " is invalid"
	}
}

// BindJSONWithValidation binds JSON and returns validation errors in user-friendly format
func BindJSONWithValidation(c *gin.Context, obj interface{}) error {
	if err := c.ShouldBindJSON(obj); err != nil {
		validationErr := HandleValidationError(err)
		c.JSON(http.StatusBadRequest, validationErr)
		return err
	}
	return nil
}

