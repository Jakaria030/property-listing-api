package utils

import "fmt"

// Error structure
type APIError struct {
	StatusCode int   `json:"statusCode"`
	Err        error `json:"err"`
}

// Implements the error interface
func (e *APIError) Error() string {
	return e.Err.Error()
}

// New error create
func NewAPIError(status int, msg string) *APIError {
	return &APIError{
		StatusCode: status,
		Err:        fmt.Errorf("Error: %s", msg),
	}
}
