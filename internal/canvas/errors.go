package canvas

import (
	"fmt"
	"net/http"
)

// APIError represents an HTTP error response returned by the Canvas LMS API.
type APIError struct {
	StatusCode int
	Endpoint   string
	Body       string
	Message    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("canvas API error (%d) on %s: %s", e.StatusCode, e.Endpoint, e.Body)
}

func newAPIError(statusCode int, endpoint, body string) *APIError {
	var msg string

	switch statusCode {
	case http.StatusUnauthorized:
		msg = "unauthorized (401): your Canvas access token is invalid or expired; run 'lazycanvas config init --force' to update it"
	case http.StatusForbidden:
		msg = fmt.Sprintf("forbidden (403) on %s: you do not have permission to access this resource (it may be restricted or closed)", endpoint)
	case http.StatusNotFound:
		msg = fmt.Sprintf("not found (404) on %s: check that the course or assignment ID exists", endpoint)
	case http.StatusTooManyRequests:
		msg = "rate limited (429): too many requests to Canvas API; wait a moment and try again"
	default:
		if statusCode >= http.StatusInternalServerError {
			msg = fmt.Sprintf("canvas server error (%d) on %s: try again later", statusCode, endpoint)
		}
	}

	return &APIError{
		StatusCode: statusCode,
		Endpoint:   endpoint,
		Body:       body,
		Message:    msg,
	}
}
