package splitwise

import (
	"errors"
	"sort"
	"strings"
)

var (
	// ErrInvalidToken will be returned in case of receiving 401 from the service
	ErrInvalidToken = errors.New("invalid token")

	// ErrPermissionDenied will be returned in case of receiving 403 from the service
	ErrPermissionDenied = errors.New("invalid API Request: you do not have permission to perform that action")

	// ErrRecordNotFound will be returned in case of receiving 404 from the service
	ErrRecordNotFound = errors.New("invalid API Request: record not found")

	// ErrTooManyRequests will be returned in case of receiving 429 from the service, i.e. when the rate limit is exceeded.
	// The request can be retried after a short delay.
	ErrTooManyRequests = errors.New("too many requests: rate limit exceeded")

	// ErrSplitwiseServer will be returned on 500 internal server errors
	ErrSplitwiseServer = errors.New("splitwise internal server error")
)

// baseErrorField is the key used by the API for the errors that are not related to a specific field
const baseErrorField = "base"

// ResponseError will be returned when the service reports in the response body why the operation has failed. Many
// endpoints do it in a 200 OK response and some in a 400 response. Use errors.As to access its details.
type ResponseError struct {
	// Errors contains the error messages by field name. General errors are under the "base" key. It may be empty if
	// the service gives no reason for the failure.
	Errors map[string][]string
}

func (e *ResponseError) Error() string {
	if len(e.Errors) == 0 {
		return "splitwise: operation failed"
	}

	fields := make([]string, 0, len(e.Errors))
	for field := range e.Errors {
		fields = append(fields, field)
	}
	sort.Strings(fields)

	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		message := strings.Join(e.Errors[field], ", ")
		if field != baseErrorField {
			message = field + ": " + message
		}
		parts = append(parts, message)
	}

	return "splitwise: operation failed: " + strings.Join(parts, "; ")
}
