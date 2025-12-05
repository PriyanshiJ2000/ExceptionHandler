package domain

import (
	"errors"
	"fmt"
	"time"
)

// Severity levels for exceptions
type Severity int

const (
	SeverityLow Severity = iota
	SeverityMedium
	SeverityHigh
	SeverityCritical
)

func (s Severity) String() string {
	return [...]string{"LOW", "MEDIUM", "HIGH", "CRITICAL"}[s]
}

// ParseSeverity converts string to Severity
func ParseSeverity(s string) Severity {
	switch s {
	case "LOW", "low":
		return SeverityLow
	case "MEDIUM", "medium":
		return SeverityMedium
	case "HIGH", "high":
		return SeverityHigh
	case "CRITICAL", "critical":
		return SeverityCritical
	default:
		return SeverityLow
	}
}

// StackFrame represents a single frame in the stack trace
type StackFrame struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Function string `json:"function"`
}

// Exception is the core error type for the exception system
type Exception struct {
	ID          string                 `json:"id"`
	ServiceName string                 `json:"service_name"`
	Category    string                 `json:"category"`
	Code        string                 `json:"code"`
	Message     string                 `json:"message"`
	StatusCode  int                    `json:"status_code"`
	Severity    Severity               `json:"severity"`
	Retryable   bool                   `json:"retryable"`
	Cause       error                  `json:"-"`
	StackTrace  []StackFrame           `json:"stack_trace,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	Timestamp   time.Time              `json:"timestamp"`
}

// Error implements the error interface
func (e *Exception) Error() string {
	return e.Message
}

// Unwrap returns the underlying cause for error chain support
func (e *Exception) Unwrap() error {
	return e.Cause
}

// Is checks if this exception matches the target (for errors.Is support)
func (e *Exception) Is(target error) bool {
	t, ok := target.(*Exception)
	if !ok {
		return false
	}
	// Match on identity: service + category + code
	return e.ServiceName == t.ServiceName &&
		e.Category == t.Category &&
		e.Code == t.Code
}

// String returns a human-readable representation
func (e *Exception) String() string {
	return fmt.Sprintf("[%s] %s.%s.%s: %s (status=%d, retryable=%v)",
		e.ID, e.ServiceName, e.Category, e.Code, e.Message, e.StatusCode, e.Retryable)
}

// WithMetadata returns a copy with additional metadata (immutable pattern)
func (e *Exception) WithMetadata(key string, value interface{}) *Exception {
	newExc := *e
	if newExc.Metadata == nil {
		newExc.Metadata = make(map[string]interface{})
	} else {
		// Copy existing metadata
		newMeta := make(map[string]interface{}, len(e.Metadata)+1)
		for k, v := range e.Metadata {
			newMeta[k] = v
		}
		newExc.Metadata = newMeta
	}
	newExc.Metadata[key] = value
	return &newExc
}

// IsRetryable returns whether this exception can be retried
func (e *Exception) IsRetryable() bool {
	return e.Retryable
}

// GetStackFrame returns the stack frame at the given index safely
func (e *Exception) GetStackFrame(index int) (StackFrame, bool) {
	if index < 0 || index >= len(e.StackTrace) {
		return StackFrame{}, false
	}
	return e.StackTrace[index], true
}

// GetCode returns the exception code
func (e *Exception) GetCode() string {
	return e.Code
}

// GetCategory returns the exception category
func (e *Exception) GetCategory() string {
	return e.Category
}

// GetMessage returns the exception message
func (e *Exception) GetMessage() string {
	return e.Message
}

// GetCause returns the underlying cause
func (e *Exception) GetCause() error {
	return e.Cause
}

// GetStackTrace returns the stack trace frames
func (e *Exception) GetStackTrace() []StackFrame {
	return e.StackTrace
}

// GetMetadata returns a copy of the metadata map
func (e *Exception) GetMetadata() map[string]interface{} {
	if e.Metadata == nil {
		return nil
	}
	// Return a copy to prevent mutation
	result := make(map[string]interface{}, len(e.Metadata))
	for k, v := range e.Metadata {
		result[k] = v
	}
	return result
}

// ============ Error Wrapping Support (errors.Join compatible) ============

// Wrap wraps an error with this exception, preserving the error chain
// This is compatible with fmt.Errorf("%w", err) pattern
func (e *Exception) Wrap(err error) *Exception {
	newExc := *e
	newExc.Cause = err
	// Copy metadata to prevent mutation
	if e.Metadata != nil {
		newExc.Metadata = make(map[string]interface{}, len(e.Metadata))
		for k, v := range e.Metadata {
			newExc.Metadata[k] = v
		}
	}
	return &newExc
}

// Join combines multiple errors with this exception
// Compatible with errors.Join pattern - all errors are accessible via Unwrap
func (e *Exception) Join(errs ...error) *Exception {
	if len(errs) == 0 {
		return e
	}

	newExc := *e
	// Copy metadata to prevent mutation
	if e.Metadata != nil {
		newExc.Metadata = make(map[string]interface{}, len(e.Metadata))
		for k, v := range e.Metadata {
			newExc.Metadata[k] = v
		}
	}

	// If single error, just wrap it
	if len(errs) == 1 {
		newExc.Cause = errs[0]
		return &newExc
	}

	// Multiple errors - use errors.Join
	newExc.Cause = errors.Join(errs...)
	return &newExc
}

// ============ Custom Predicates for Testing ============

// HasCode checks if the exception has the specified code
func (e *Exception) HasCode(code string) bool {
	return e.Code == code
}

// HasCategory checks if the exception has the specified category
func (e *Exception) HasCategory(category string) bool {
	return e.Category == category
}

// HasSeverity checks if the exception has the specified severity
func (e *Exception) HasSeverity(severity Severity) bool {
	return e.Severity == severity
}

// HasStatusCode checks if the exception has the specified HTTP status code
func (e *Exception) HasStatusCode(statusCode int) bool {
	return e.StatusCode == statusCode
}

// HasMetadataKey checks if the exception has the specified metadata key
func (e *Exception) HasMetadataKey(key string) bool {
	if e.Metadata == nil {
		return false
	}
	_, ok := e.Metadata[key]
	return ok
}

// GetMetadataValue returns the metadata value for the given key
func (e *Exception) GetMetadataValue(key string) (interface{}, bool) {
	if e.Metadata == nil {
		return nil, false
	}
	val, ok := e.Metadata[key]
	return val, ok
}

// ============ Severity Helpers ============

// IsLowSeverity returns true if severity is LOW
func (e *Exception) IsLowSeverity() bool {
	return e.Severity == SeverityLow
}

// IsMediumSeverity returns true if severity is MEDIUM
func (e *Exception) IsMediumSeverity() bool {
	return e.Severity == SeverityMedium
}

// IsHighSeverity returns true if severity is HIGH
func (e *Exception) IsHighSeverity() bool {
	return e.Severity == SeverityHigh
}

// IsCriticalSeverity returns true if severity is CRITICAL
func (e *Exception) IsCriticalSeverity() bool {
	return e.Severity == SeverityCritical
}

// ============ Error Chain Inspection ============

// RootCause returns the deepest error in the chain
func (e *Exception) RootCause() error {
	if e.Cause == nil {
		return e
	}

	current := e.Cause
	for {
		unwrapper, ok := current.(interface{ Unwrap() error })
		if !ok {
			return current
		}
		next := unwrapper.Unwrap()
		if next == nil {
			return current
		}
		current = next
	}
}

// ContainsError checks if the error chain contains the target error
func (e *Exception) ContainsError(target error) bool {
	return errors.Is(e, target)
}
