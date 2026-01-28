package utils

import (
	"github.com/go-playground/validator/v10"
)

// APIResponse is the standard API response format
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

// APIError represents an API error
type APIError struct {
	Code    string            `json:"code,omitempty"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// SuccessResponse creates a success response
func SuccessResponse(message string, data interface{}) APIResponse {
	return APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	}
}

// ErrorResponse creates an error response from an error
func ErrorResponse(err error) APIResponse {
	return APIResponse{
		Success: false,
		Message: "An error occurred",
		Error: &APIError{
			Message: err.Error(),
		},
	}
}

// ValidationError creates an error response from validation errors
func ValidationError(err error) APIResponse {
	details := make(map[string]string)

	// Check if it's a validator error
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			field := e.Field()
			switch e.Tag() {
			case "required":
				details[field] = field + " is required"
			case "email":
				details[field] = "Invalid email format"
			case "min":
				details[field] = field + " must be at least " + e.Param() + " characters"
			case "max":
				details[field] = field + " must be at most " + e.Param() + " characters"
			case "oneof":
				details[field] = field + " must be one of: " + e.Param()
			case "gt":
				details[field] = field + " must be greater than " + e.Param()
			case "gte":
				details[field] = field + " must be greater than or equal to " + e.Param()
			default:
				details[field] = field + " is invalid"
			}
		}
	}

	return APIResponse{
		Success: false,
		Message: "Validation failed",
		Error: &APIError{
			Code:    "VALIDATION_ERROR",
			Message: "One or more fields are invalid",
			Details: details,
		},
	}
}

// NotFoundError creates a not found error response
func NotFoundError(resource string) APIResponse {
	return APIResponse{
		Success: false,
		Message: resource + " not found",
		Error: &APIError{
			Code:    "NOT_FOUND",
			Message: resource + " not found",
		},
	}
}

// UnauthorizedError creates an unauthorized error response
func UnauthorizedError() APIResponse {
	return APIResponse{
		Success: false,
		Message: "Unauthorized",
		Error: &APIError{
			Code:    "UNAUTHORIZED",
			Message: "You are not authorized to perform this action",
		},
	}
}
