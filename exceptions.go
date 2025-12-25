package polymarket

import (
	"encoding/json"
	"fmt"
)

// PolyException represents a general PolyMarket exception
type PolyException struct {
	Msg string
}

// Error returns the error message
func (e *PolyException) Error() string {
	return e.Msg
}

// NewPolyException creates a new PolyException
func NewPolyException(msg string) *PolyException {
	return &PolyException{Msg: msg}
}

// PolyApiException represents an API exception with status code
type PolyApiException struct {
	StatusCode int
	ErrorMessage interface{}
}

// Error returns the error message
func (e *PolyApiException) Error() string {
	return fmt.Sprintf("PolyApiException[status_code=%d, error_message=%v]", e.StatusCode, e.ErrorMessage)
}

// NewPolyApiException creates a new PolyApiException from a response
func NewPolyApiException(statusCode int, body []byte) *PolyApiException {
	var errMsg interface{}
	if err := json.Unmarshal(body, &errMsg); err != nil {
		errMsg = string(body)
	}
	return &PolyApiException{
		StatusCode:  statusCode,
		ErrorMessage: errMsg,
	}
}

// NewPolyApiExceptionFromError creates a new PolyApiException from an error message
func NewPolyApiExceptionFromError(errorMsg string) *PolyApiException {
	return &PolyApiException{
		StatusCode:  0,
		ErrorMessage: errorMsg,
	}
}
