package dtos

type SuccessResponse struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Success bool   `json:"success"`
	// Stable key for clients (e.g. next-intl); optional when empty.
	Code 	string `json:"code,omitempty"`
	// Human-readable message in the locale derived from the request (Accept-Language / X-Locale).
	Error 	string `json:"error"`
}

type IDResponse struct {
	ID string `json:"id"`
}