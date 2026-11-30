package errs

import "net/http"

type App struct {
	Message    string
	StatusCode int
}

// Error ทำให้ App ใช้เป็น error ได้ (service คืน errs.ErrNotFound ฯลฯ ได้ตรง ๆ และเทียบด้วย errors.Is)
func (e App) Error() string { return e.Message }

var (
	// 5xx - Server Errors
	ErrInternalServer     = App{"Internal Server Error", http.StatusInternalServerError}
	ErrServiceUnavailable = App{"Service Unavailable", http.StatusServiceUnavailable}
	ErrDatabase           = App{"Database Error", http.StatusInternalServerError}

	// 4xx - Client Errors
	ErrBadRequest   = App{"Bad Request", http.StatusBadRequest}
	ErrUnauthorized = App{"Unauthorized", http.StatusUnauthorized}
	ErrForbidden    = App{"Forbidden", http.StatusForbidden}
	ErrNotFound     = App{"Not Found", http.StatusNotFound}
	ErrConflict     = App{"Conflict", http.StatusConflict}

	// Validation
	ErrInvalidInput     = App{"Invalid Input", http.StatusBadRequest}
	ErrMissingQuery     = App{"Missing Required Query string", http.StatusBadRequest}
	ErrMissingParams    = App{"Missing Required Param string", http.StatusBadRequest}
	ErrValidationFailed = App{"Validation Failed", http.StatusUnprocessableEntity}

	// Auth
	ErrTokenExpired = App{"Token Expired", http.StatusUnauthorized}
	ErrInvalidToken = App{"Invalid Token", http.StatusUnauthorized}

	// File
	ErrFileTooLarge = App{"File Too Large", http.StatusRequestEntityTooLarge}
	ErrUploadFailed = App{"File Upload Failed", http.StatusInternalServerError}
)
