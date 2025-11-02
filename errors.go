package vectorlite

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// APIError represents an error returned by the VectorLite API
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error (status %d): %s", e.StatusCode, e.Message)
}

// parseErrorResponse attempts to parse an error response from the API
func parseErrorResponse(resp *http.Response) *APIError {
	var errResp ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    resp.Status,
		}
	}
	return &APIError{
		StatusCode: resp.StatusCode,
		Message:    errResp.Message,
	}
}

// checkHTTPError checks if the HTTP response indicates an error and returns an appropriate error
func checkHTTPError(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	return parseErrorResponse(resp)
}
