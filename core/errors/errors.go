package errors

import (
	"encoding/json"
	"net/http"
)

type Error struct {
	Status     int                    `json:"status"`
	Code       string                 `json:"code"`
	Message    string                 `json:"message"`
	Details    map[string]interface{} `json:"details,omitempty"`
	Inner      error                  `json:"inner,omitempty"`
	StackTrace string                 `json:"stacktrace,omitempty"`
}

func (e Error) Error() string {
	// return fmt.Sprintf("[%s] %s", e.Code, e.Message)
	return e.Message
}

func (e Error) Unwrap() error {
	return e.Inner
}

// func NewMasked(status int, code, maskedMessage string) *Error {
// 	return &Error{
// 		Status:  status,
// 		Code:    code,
// 		Message: masking.Unmask(maskedMessage),
// 	}
// }

// Wrap another error internally
func Wrap(inner error, status int, code, m string) *Error {
	return &Error{
		Status:  status,
		Code:    code,
		Message: m,
		Inner:   inner,
	}
}

// Add details to error
func (e *Error) WithDetails(details map[string]interface{}) *Error {
	e.Details = details
	return e
}

func (e *Error) WithInner(err error) *Error {
	e.Inner = err
	return e
}

// Write JSON response
func WriteJSON(w http.ResponseWriter, err *Error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(err.Status)
	_ = json.NewEncoder(w).Encode(err)
}
