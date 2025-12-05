package service

import (
	"exceptionClass/domain"
	"time"

	"github.com/google/uuid"
)

// ExceptionBuilder provides a fluent interface for building exceptions
type ExceptionBuilder interface {
	WithID(id string) ExceptionBuilder
	WithServiceName(serviceName string) ExceptionBuilder
	WithCategory(category string) ExceptionBuilder
	WithCode(code string) ExceptionBuilder
	WithMessage(message string) ExceptionBuilder
	WithStatusCode(statusCode int) ExceptionBuilder
	WithSeverity(severity domain.Severity) ExceptionBuilder
	WithRetryable(retryable bool) ExceptionBuilder
	WithCause(cause error) ExceptionBuilder
	WithStackTrace(frames []domain.StackFrame) ExceptionBuilder
	WithMetadata(key string, value interface{}) ExceptionBuilder
	WithTimestamp(timestamp time.Time) ExceptionBuilder
	Build() *domain.Exception
}

// exceptionBuilder is the concrete implementation
type exceptionBuilder struct {
	exception *domain.Exception
}

// NewExceptionBuilder creates a new exception builder with defaults
func NewExceptionBuilder() ExceptionBuilder {
	return &exceptionBuilder{
		exception: &domain.Exception{
			ID:        uuid.New().String(),
			Timestamp: time.Now().UTC(),
			Metadata:  make(map[string]interface{}),
		},
	}
}

func (b *exceptionBuilder) WithID(id string) ExceptionBuilder {
	b.exception.ID = id
	return b
}

func (b *exceptionBuilder) WithServiceName(serviceName string) ExceptionBuilder {
	b.exception.ServiceName = serviceName
	return b
}

func (b *exceptionBuilder) WithCategory(category string) ExceptionBuilder {
	b.exception.Category = category
	return b
}

func (b *exceptionBuilder) WithCode(code string) ExceptionBuilder {
	b.exception.Code = code
	return b
}

func (b *exceptionBuilder) WithMessage(message string) ExceptionBuilder {
	b.exception.Message = message
	return b
}

func (b *exceptionBuilder) WithStatusCode(statusCode int) ExceptionBuilder {
	b.exception.StatusCode = statusCode
	return b
}

func (b *exceptionBuilder) WithSeverity(severity domain.Severity) ExceptionBuilder {
	b.exception.Severity = severity
	return b
}

func (b *exceptionBuilder) WithRetryable(retryable bool) ExceptionBuilder {
	b.exception.Retryable = retryable
	return b
}

func (b *exceptionBuilder) WithCause(cause error) ExceptionBuilder {
	b.exception.Cause = cause
	return b
}

func (b *exceptionBuilder) WithStackTrace(frames []domain.StackFrame) ExceptionBuilder {
	b.exception.StackTrace = frames
	return b
}

func (b *exceptionBuilder) WithMetadata(key string, value interface{}) ExceptionBuilder {
	if b.exception.Metadata == nil {
		b.exception.Metadata = make(map[string]interface{})
	}
	b.exception.Metadata[key] = value
	return b
}

func (b *exceptionBuilder) WithTimestamp(timestamp time.Time) ExceptionBuilder {
	b.exception.Timestamp = timestamp
	return b
}

// Build returns the constructed exception
// Note: After Build(), the builder should not be reused
func (b *exceptionBuilder) Build() *domain.Exception {
	return b.exception
}

// ============ Functional Options Pattern (Alternative) ============

// ExceptionOption is a functional option for customizing exceptions
type ExceptionOption func(*domain.Exception)

// WithCauseOpt sets the underlying cause
func WithCauseOpt(err error) ExceptionOption {
	return func(e *domain.Exception) {
		e.Cause = err
	}
}

// WithMessageOpt overrides the default message
func WithMessageOpt(msg string) ExceptionOption {
	return func(e *domain.Exception) {
		e.Message = msg
	}
}

// WithMetadataOpt adds metadata to the exception
func WithMetadataOpt(key string, value interface{}) ExceptionOption {
	return func(e *domain.Exception) {
		if e.Metadata == nil {
			e.Metadata = make(map[string]interface{})
		}
		e.Metadata[key] = value
	}
}

// WithStackTraceOpt captures stack trace (set skip to adjust where capture starts)
func WithStackTraceOpt(skip int) ExceptionOption {
	return func(e *domain.Exception) {
		e.StackTrace = CaptureStackTrace(skip + 1) // +1 for this function
	}
}

// NewException creates an exception using functional options pattern
func NewException(serviceName, category, code, message string, statusCode int, opts ...ExceptionOption) *domain.Exception {
	exc := &domain.Exception{
		ID:          uuid.New().String(),
		ServiceName: serviceName,
		Category:    category,
		Code:        code,
		Message:     message,
		StatusCode:  statusCode,
		Timestamp:   time.Now().UTC(),
		Metadata:    make(map[string]interface{}),
	}

	for _, opt := range opts {
		opt(exc)
	}

	return exc
}
