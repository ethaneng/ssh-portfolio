package errors

import (
	"fmt"
	"runtime"
)

// AppError represents an application-specific error
type AppError struct {
	Code    string
	Message string
	Cause   error
	File    string
	Line    int
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (caused by: %v) at %s:%d", 
			e.Code, e.Message, e.Cause, e.File, e.Line)
	}
	return fmt.Sprintf("%s: %s at %s:%d", e.Code, e.Message, e.File, e.Line)
}

// Unwrap returns the underlying cause
func (e *AppError) Unwrap() error {
	return e.Cause
}

// New creates a new application error
func New(code, message string) *AppError {
	_, file, line, _ := runtime.Caller(1)
	return &AppError{
		Code:    code,
		Message: message,
		File:    file,
		Line:    line,
	}
}

// Wrap wraps an existing error with additional context
func Wrap(err error, code, message string) *AppError {
	_, file, line, _ := runtime.Caller(1)
	return &AppError{
		Code:    code,
		Message: message,
		Cause:   err,
		File:    file,
		Line:    line,
	}
}

// Common error codes
const (
	ErrCodeConfig         = "CONFIG_ERROR"
	ErrCodeServer         = "SERVER_ERROR"
	ErrCodeSession        = "SESSION_ERROR"
	ErrCodeRateLimit      = "RATE_LIMIT_ERROR"
	ErrCodeValidation     = "VALIDATION_ERROR"
	ErrCodeNotFound       = "NOT_FOUND"
	ErrCodeUnauthorized   = "UNAUTHORIZED"
	ErrCodeInternal       = "INTERNAL_ERROR"
)

// Predefined error constructors
func ConfigError(message string) *AppError {
	return New(ErrCodeConfig, message)
}

func ServerError(message string) *AppError {
	return New(ErrCodeServer, message)
}

func SessionError(message string) *AppError {
	return New(ErrCodeSession, message)
}

func RateLimitError(message string) *AppError {
	return New(ErrCodeRateLimit, message)
}

func ValidationError(message string) *AppError {
	return New(ErrCodeValidation, message)
}

func NotFoundError(message string) *AppError {
	return New(ErrCodeNotFound, message)
}

func UnauthorizedError(message string) *AppError {
	return New(ErrCodeUnauthorized, message)
}

func InternalError(message string) *AppError {
	return New(ErrCodeInternal, message)
}