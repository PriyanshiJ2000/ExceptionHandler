package service

import (
	"context"
	"errors"
	"exceptionClass/domain"
	"exceptionClass/repository"
	"testing"
)

func setupTestService() (ErrorService, repository.ExceptionRegistry) {
	registry := repository.NewExceptionRegistry()
	registry.RegisterConfig(context.Background(), &domain.ExceptionConfig{
		ServiceName: "test-service",
		CategoryConfig: []domain.CategoryConfig{
			{
				Category: "validation",
				CodeConfig: []domain.CodeConfig{
					{
						Code:       "INVALID_INPUT",
						Message:    "Invalid input",
						StatusCode: 400,
						Severity:   domain.SeverityLow,
						Retryable:  false,
					},
				},
			},
			{
				Category: "auth",
				CodeConfig: []domain.CodeConfig{
					{
						Code:       "UNAUTHORIZED",
						Message:    "Unauthorized access",
						StatusCode: 401,
						Severity:   domain.SeverityMedium,
						Retryable:  true,
					},
				},
			},
		},
	})
	service := NewErrorService(registry)
	return service, registry
}

func TestErrorService_RaiseException_Basic(t *testing.T) {
	service, _ := setupTestService()

	exc, err := service.RaiseException(context.Background(), "test-service", "validation", "INVALID_INPUT")
	if err != nil {
		t.Fatalf("RaiseException() error = %v", err)
	}

	if exc.ServiceName != "test-service" {
		t.Errorf("ServiceName = %q, want %q", exc.ServiceName, "test-service")
	}
	if exc.Category != "validation" {
		t.Errorf("Category = %q, want %q", exc.Category, "validation")
	}
	if exc.Code != "INVALID_INPUT" {
		t.Errorf("Code = %q, want %q", exc.Code, "INVALID_INPUT")
	}
	if exc.Message != "Invalid input" {
		t.Errorf("Message = %q, want %q", exc.Message, "Invalid input")
	}
	if exc.StatusCode != 400 {
		t.Errorf("StatusCode = %d, want %d", exc.StatusCode, 400)
	}
	if exc.ID == "" {
		t.Error("ID should not be empty")
	}
	if exc.Timestamp.IsZero() {
		t.Error("Timestamp should not be zero")
	}
}

func TestErrorService_RaiseException_WithOptions(t *testing.T) {
	service, _ := setupTestService()

	cause := errors.New("underlying cause")
	exc, err := service.RaiseException(context.Background(), "test-service", "validation", "INVALID_INPUT",
		WithMessage("Custom error message"),
		WithCause(cause),
		WithMetadata("request_id", "req-123"),
		WithMetadata("user_id", "user-456"),
	)
	if err != nil {
		t.Fatalf("RaiseException() error = %v", err)
	}

	if exc.Message != "Custom error message" {
		t.Errorf("Message = %q, want %q", exc.Message, "Custom error message")
	}
	if exc.Cause != cause {
		t.Error("Cause not set correctly")
	}
	if exc.Metadata["request_id"] != "req-123" {
		t.Errorf("Metadata[request_id] = %v, want %q", exc.Metadata["request_id"], "req-123")
	}
	if exc.Metadata["user_id"] != "user-456" {
		t.Errorf("Metadata[user_id] = %v, want %q", exc.Metadata["user_id"], "user-456")
	}
}

func TestErrorService_RaiseException_WithStackTrace(t *testing.T) {
	service, _ := setupTestService()

	exc, err := service.RaiseException(context.Background(), "test-service", "validation", "INVALID_INPUT",
		WithStackTrace(0),
	)
	if err != nil {
		t.Fatalf("RaiseException() error = %v", err)
	}

	if len(exc.StackTrace) == 0 {
		t.Error("StackTrace should not be empty when WithStackTrace is used")
	}
}

func TestErrorService_RaiseException_RetryableFromConfig(t *testing.T) {
	service, _ := setupTestService()

	// auth.UNAUTHORIZED is configured as retryable
	exc, err := service.RaiseException(context.Background(), "test-service", "auth", "UNAUTHORIZED")
	if err != nil {
		t.Fatalf("RaiseException() error = %v", err)
	}

	if !exc.IsRetryable() {
		t.Error("Exception should be retryable based on config")
	}

	// validation.INVALID_INPUT is configured as non-retryable
	exc2, err := service.RaiseException(context.Background(), "test-service", "validation", "INVALID_INPUT")
	if err != nil {
		t.Fatalf("RaiseException() error = %v", err)
	}

	if exc2.IsRetryable() {
		t.Error("Exception should not be retryable based on config")
	}
}

func TestErrorService_RaiseException_ServiceNotFound(t *testing.T) {
	service, _ := setupTestService()

	_, err := service.RaiseException(context.Background(), "unknown-service", "validation", "INVALID_INPUT")
	if err == nil {
		t.Fatal("RaiseException() should return error for unknown service")
	}

	if !errors.Is(err, domain.ErrServiceNotFound) {
		t.Errorf("Error should be ErrServiceNotFound, got %v", err)
	}
}

func TestErrorService_RaiseException_CategoryNotFound(t *testing.T) {
	service, _ := setupTestService()

	_, err := service.RaiseException(context.Background(), "test-service", "unknown-category", "INVALID_INPUT")
	if err == nil {
		t.Fatal("RaiseException() should return error for unknown category")
	}

	if !errors.Is(err, domain.ErrCategoryNotFound) {
		t.Errorf("Error should be ErrCategoryNotFound, got %v", err)
	}
}

func TestErrorService_RaiseException_CodeNotFound(t *testing.T) {
	service, _ := setupTestService()

	_, err := service.RaiseException(context.Background(), "test-service", "validation", "UNKNOWN_CODE")
	if err == nil {
		t.Fatal("RaiseException() should return error for unknown code")
	}

	if !errors.Is(err, domain.ErrCodeNotFound) {
		t.Errorf("Error should be ErrCodeNotFound, got %v", err)
	}
}

func TestErrorService_RaiseException_ContextCanceled(t *testing.T) {
	service, _ := setupTestService()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := service.RaiseException(ctx, "test-service", "validation", "INVALID_INPUT")
	if err != context.Canceled {
		t.Errorf("Error should be context.Canceled, got %v", err)
	}
}

func TestErrorService_CreateConfig(t *testing.T) {
	registry := repository.NewExceptionRegistry()
	service := NewErrorService(registry)

	config := &domain.ExceptionConfig{
		ServiceName: "new-service",
		CategoryConfig: []domain.CategoryConfig{
			{
				Category: "errors",
				CodeConfig: []domain.CodeConfig{
					{
						Code:       "GENERIC_ERROR",
						Message:    "Something went wrong",
						StatusCode: 500,
						Severity:   domain.SeverityHigh,
						Retryable:  false,
					},
				},
			},
		},
	}

	err := service.CreateConfig(context.Background(), config)
	if err != nil {
		t.Fatalf("CreateConfig() error = %v", err)
	}

	// Verify we can raise exception from new config
	exc, err := service.RaiseException(context.Background(), "new-service", "errors", "GENERIC_ERROR")
	if err != nil {
		t.Fatalf("RaiseException() error = %v", err)
	}

	if exc.Message != "Something went wrong" {
		t.Errorf("Message = %q, want %q", exc.Message, "Something went wrong")
	}
}

func TestErrorService_CreateConfig_ValidationError(t *testing.T) {
	registry := repository.NewExceptionRegistry()
	service := NewErrorService(registry)

	config := &domain.ExceptionConfig{
		ServiceName: "", // Invalid: empty service name
		CategoryConfig: []domain.CategoryConfig{
			{
				Category: "errors",
				CodeConfig: []domain.CodeConfig{
					{Code: "ERR", Message: "Error", StatusCode: 500},
				},
			},
		},
	}

	err := service.CreateConfig(context.Background(), config)
	if err == nil {
		t.Fatal("CreateConfig() should return error for invalid config")
	}
}

func TestErrorService_AddCategoryConfig(t *testing.T) {
	service, _ := setupTestService()

	err := service.AddCategoryConfig(context.Background(), "test-service", &domain.CategoryConfig{
		Category: "new-category",
		CodeConfig: []domain.CodeConfig{
			{
				Code:       "NEW_ERROR",
				Message:    "New error",
				StatusCode: 400,
				Severity:   domain.SeverityLow,
				Retryable:  false,
			},
		},
	})
	if err != nil {
		t.Fatalf("AddCategoryConfig() error = %v", err)
	}

	// Verify we can raise exception from new category
	exc, err := service.RaiseException(context.Background(), "test-service", "new-category", "NEW_ERROR")
	if err != nil {
		t.Fatalf("RaiseException() error = %v", err)
	}

	if exc.Message != "New error" {
		t.Errorf("Message = %q, want %q", exc.Message, "New error")
	}
}

func TestErrorService_DeleteCodeConfig(t *testing.T) {
	service, _ := setupTestService()

	// First verify the code exists
	_, err := service.RaiseException(context.Background(), "test-service", "validation", "INVALID_INPUT")
	if err != nil {
		t.Fatalf("Code should exist before deletion")
	}

	// Delete the code
	err = service.DeleteCodeConfig(context.Background(), "test-service", "validation", "INVALID_INPUT")
	if err != nil {
		t.Fatalf("DeleteCodeConfig() error = %v", err)
	}

	// Verify the code no longer exists
	_, err = service.RaiseException(context.Background(), "test-service", "validation", "INVALID_INPUT")
	if !errors.Is(err, domain.ErrCodeNotFound) {
		t.Errorf("Code should not exist after deletion, got error: %v", err)
	}
}
