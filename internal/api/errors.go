package api

import "fmt"

// ApiError represents an error returned by an LLM provider API.
type ApiError struct {
	StatusCode int
	Type       string `json:"type"`
	Message    string `json:"error"`
}

func (e *ApiError) Error() string {
	return fmt.Sprintf("API error %d (%s): %s", e.StatusCode, e.Type, e.Message)
}

// IsRateLimitError returns true if the error is a rate-limit (429) response.
func (e *ApiError) IsRateLimitError() bool {
	return e.StatusCode == 429
}

// IsAuthError returns true if the error is an authentication failure.
func (e *ApiError) IsAuthError() bool {
	return e.StatusCode == 401 || e.StatusCode == 403
}
