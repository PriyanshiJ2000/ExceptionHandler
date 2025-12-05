package domain

import (
	"errors"
	"testing"
)

// ============ Exception Tests ============

func TestException_Error(t *testing.T) {
	exc := &Exception{
		Message: "test error message",
	}

	if got := exc.Error(); got != "test error message" {
		t.Errorf("Error() = %q, want %q", got, "test error message")
	}
}

func TestException_String(t *testing.T) {
	exc := &Exception{
		ID:          "test-id",
		Message:     "validation failed",
		Code:        "INVALID_INPUT",
		Category:    "validation",
		ServiceName: "user-service",
		StatusCode:  400,
		Retryable:   false,
	}

	want := "[test-id] user-service.validation.INVALID_INPUT: validation failed (status=400, retryable=false)"
	if got := exc.String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestException_Unwrap(t *testing.T) {
	cause := errors.New("underlying cause")
	exc := &Exception{
		Message: "wrapped error",
		Cause:   cause,
	}

	if got := exc.Unwrap(); got != cause {
		t.Errorf("Unwrap() = %v, want %v", got, cause)
	}
}

func TestException_Is(t *testing.T) {
	tests := []struct {
		name   string
		exc    *Exception
		target error
		want   bool
	}{
		{
			name: "same exception - should match",
			exc: &Exception{
				Code:        "NOT_FOUND",
				Category:    "resource",
				ServiceName: "user-service",
			},
			target: &Exception{
				Code:        "NOT_FOUND",
				Category:    "resource",
				ServiceName: "user-service",
			},
			want: true,
		},
		{
			name: "different code - should not match",
			exc: &Exception{
				Code:        "NOT_FOUND",
				Category:    "resource",
				ServiceName: "user-service",
			},
			target: &Exception{
				Code:        "FORBIDDEN",
				Category:    "resource",
				ServiceName: "user-service",
			},
			want: false,
		},
		{
			name: "different category - should not match",
			exc: &Exception{
				Code:        "NOT_FOUND",
				Category:    "resource",
				ServiceName: "user-service",
			},
			target: &Exception{
				Code:        "NOT_FOUND",
				Category:    "auth",
				ServiceName: "user-service",
			},
			want: false,
		},
		{
			name: "different service - should not match",
			exc: &Exception{
				Code:        "NOT_FOUND",
				Category:    "resource",
				ServiceName: "user-service",
			},
			target: &Exception{
				Code:        "NOT_FOUND",
				Category:    "resource",
				ServiceName: "order-service",
			},
			want: false,
		},
		{
			name:   "non-Exception error - should not match",
			exc:    &Exception{Code: "NOT_FOUND"},
			target: errors.New("not found"),
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.exc.Is(tt.target); got != tt.want {
				t.Errorf("Is() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Test errors.Is integration
func TestException_ErrorsIs(t *testing.T) {
	exc := &Exception{
		Code:        "NOT_FOUND",
		Category:    "resource",
		ServiceName: "user-service",
		Message:     "user not found",
	}

	target := &Exception{
		Code:        "NOT_FOUND",
		Category:    "resource",
		ServiceName: "user-service",
	}

	// Test Go's errors.Is function
	if !errors.Is(exc, target) {
		t.Error("errors.Is should return true for matching exceptions")
	}
}

// Test error chain unwrapping
func TestException_ErrorChain(t *testing.T) {
	rootCause := errors.New("database connection failed")

	dbException := &Exception{
		Code:        "DB_ERROR",
		Category:    "infrastructure",
		ServiceName: "user-service",
		Message:     "database error",
		Cause:       rootCause,
	}

	wrappedExc := &Exception{
		Code:        "USER_NOT_FOUND",
		Category:    "resource",
		ServiceName: "user-service",
		Message:     "could not find user",
		Cause:       dbException,
	}

	// Should unwrap to dbException
	if !errors.Is(wrappedExc, dbException) {
		t.Error("errors.Is should find dbException in chain")
	}
}

func TestException_IsRetryable(t *testing.T) {
	tests := []struct {
		name string
		exc  *Exception
		want bool
	}{
		{
			name: "retryable true",
			exc:  &Exception{Retryable: true},
			want: true,
		},
		{
			name: "retryable false",
			exc:  &Exception{Retryable: false},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.exc.IsRetryable(); got != tt.want {
				t.Errorf("IsRetryable() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestException_GetStackFrame(t *testing.T) {
	exc := &Exception{
		StackTrace: []StackFrame{
			{File: "test.go", Line: 10, Function: "Test"},
		},
	}

	// Should return (StackFrame{}, false) for out-of-bounds index
	_, ok := exc.GetStackFrame(5)
	if ok {
		t.Error("GetStackFrame should return ok=false on out-of-bounds index")
	}

	// Should return valid frame for in-bounds index
	frame, ok := exc.GetStackFrame(0)
	if !ok {
		t.Error("GetStackFrame(0) should return ok=true")
	}
	if frame.File != "test.go" {
		t.Errorf("GetStackFrame(0).File = %q, want %q", frame.File, "test.go")
	}
}

func TestException_WithMetadata(t *testing.T) {
	original := &Exception{
		Code:     "TEST",
		Metadata: map[string]interface{}{"key1": "value1"},
	}

	// Add metadata
	withMeta := original.WithMetadata("key2", "value2")

	// Original should be unchanged
	if _, ok := original.Metadata["key2"]; ok {
		t.Error("Original exception should not have key2")
	}

	// New exception should have both keys
	if withMeta.Metadata["key1"] != "value1" {
		t.Error("New exception should have key1")
	}
	if withMeta.Metadata["key2"] != "value2" {
		t.Error("New exception should have key2")
	}
}

func TestException_WithMetadata_NilMetadata(t *testing.T) {
	original := &Exception{
		Code:     "TEST",
		Metadata: nil,
	}

	withMeta := original.WithMetadata("key1", "value1")

	if withMeta.Metadata["key1"] != "value1" {
		t.Error("New exception should have key1")
	}
}

func TestSeverity_String(t *testing.T) {
	tests := []struct {
		severity Severity
		want     string
	}{
		{SeverityLow, "LOW"},
		{SeverityMedium, "MEDIUM"},
		{SeverityHigh, "HIGH"},
		{SeverityCritical, "CRITICAL"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.severity.String(); got != tt.want {
				t.Errorf("Severity.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseSeverity(t *testing.T) {
	tests := []struct {
		input string
		want  Severity
	}{
		{"LOW", SeverityLow},
		{"low", SeverityLow},
		{"MEDIUM", SeverityMedium},
		{"medium", SeverityMedium},
		{"HIGH", SeverityHigh},
		{"high", SeverityHigh},
		{"CRITICAL", SeverityCritical},
		{"critical", SeverityCritical},
		{"unknown", SeverityLow}, // Default
		{"", SeverityLow},        // Default
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := ParseSeverity(tt.input); got != tt.want {
				t.Errorf("ParseSeverity(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
