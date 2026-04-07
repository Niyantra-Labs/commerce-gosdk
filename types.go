package commerce

import "time"

// ListParams contains common pagination and filtering parameters
// shared across all list endpoints.
type ListParams struct {
	Limit  *int    `json:"limit,omitempty"`
	Offset *int    `json:"offset,omitempty"`
	Search *string `json:"search,omitempty"`
	Status *string `json:"status,omitempty"`
}

// ListResponse wraps a list of items with a total count for pagination.
type ListResponse[T any] struct {
	Data  []T `json:"data"`
	Total int `json:"total"`
}

// APIError represents an error returned by the Commerce API.
type APIError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	StatusCode int    `json:"-"`
}

func (e *APIError) Error() string {
	return e.Code + ": " + e.Message
}

// ErrorResponse is the wire format for API errors.
type ErrorResponse struct {
	Error *APIError `json:"error"`
}

// DataResponse wraps a single resource response.
type DataResponse[T any] struct {
	Data T `json:"data"`
}

// Metadata is a map of arbitrary key-value pairs attached to resources.
type Metadata map[string]any

// Address represents a billing or shipping address.
type Address map[string]any

// Timestamp helpers for JSON responses.
type Timestamp = time.Time

// --- Pointer helpers for building request params ---

// String returns a pointer to the given string value.
func String(v string) *string { return &v }

// Int returns a pointer to the given int value.
func Int(v int) *int { return &v }

// Int64 returns a pointer to the given int64 value.
func Int64(v int64) *int64 { return &v }

// Bool returns a pointer to the given bool value.
func Bool(v bool) *bool { return &v }

// Time returns a pointer to the given time.Time value.
func Time(v time.Time) *time.Time { return &v }

// Float64 returns a pointer to the given float64 value.
func Float64(v float64) *float64 { return &v }
