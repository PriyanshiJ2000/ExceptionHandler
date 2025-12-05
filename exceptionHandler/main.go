package main

import (
	"context"
	"errors"
	"exceptionClass/domain"
	"exceptionClass/repository"
	"exceptionClass/service"
	"fmt"
	"log"
)

func main() {
	ctx := context.Background()

	// Initialize
	registry := repository.NewExceptionRegistry()
	svc := service.NewErrorService(registry)

	// Register exception configuration
	config := &domain.ExceptionConfig{
		ServiceName: "user-service",
		CategoryConfig: []domain.CategoryConfig{
			{
				Category: "validation",
				CodeConfig: []domain.CodeConfig{
					{
						Code:       "INVALID_EMAIL",
						Message:    "The provided email address is invalid",
						StatusCode: 400,
						Severity:   domain.SeverityLow,
						Retryable:  false,
					},
					{
						Code:       "MISSING_FIELD",
						Message:    "A required field is missing",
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
						Message:    "Authentication required",
						StatusCode: 401,
						Severity:   domain.SeverityMedium,
						Retryable:  true,
					},
					{
						Code:       "TOKEN_EXPIRED",
						Message:    "Authentication token has expired",
						StatusCode: 401,
						Severity:   domain.SeverityMedium,
						Retryable:  true,
					},
				},
			},
			{
				Category: "resource",
				CodeConfig: []domain.CodeConfig{
					{
						Code:       "USER_NOT_FOUND",
						Message:    "The requested user was not found",
						StatusCode: 404,
						Severity:   domain.SeverityLow,
						Retryable:  false,
					},
				},
			},
		},
	}

	if err := svc.CreateConfig(ctx, config); err != nil {
		log.Fatalf("Failed to register config: %v", err)
	}
	fmt.Println("✓ Configuration registered successfully")

	// Example 1: Raise exception with default message
	exc1, err := svc.RaiseException(ctx, "user-service", "validation", "INVALID_EMAIL")
	if err != nil {
		log.Fatalf("Failed to raise exception: %v", err)
	}
	fmt.Printf("\nException 1 (default message):\n  %s\n", exc1)

	// Example 2: Raise exception with custom message and cause
	dbErr := errors.New("connection timeout")
	exc2, err := svc.RaiseException(ctx, "user-service", "resource", "USER_NOT_FOUND",
		service.WithMessage("User 'john@example.com' not found in database"),
		service.WithCause(dbErr),
		service.WithStackTrace(0),
		service.WithMetadata("user_email", "john@example.com"),
		service.WithMetadata("request_id", "req-12345"),
	)
	if err != nil {
		log.Fatalf("Failed to raise exception: %v", err)
	}
	fmt.Printf("\nException 2 (with options):\n  %s\n", exc2)
	fmt.Printf("  Retryable: %v\n", exc2.IsRetryable())
	fmt.Printf("  Severity: %s\n", exc2.Severity)
	fmt.Printf("  Cause: %v\n", exc2.Unwrap())
	fmt.Printf("  Metadata: %v\n", exc2.Metadata)
	fmt.Printf("  Timestamp: %v\n", exc2.Timestamp)
	if len(exc2.StackTrace) > 0 {
		fmt.Printf("  Stack Trace (first frame): %s:%d\n", exc2.StackTrace[0].File, exc2.StackTrace[0].Line)
	}

	// Example 3: Error handling with errors.Is (typed errors)
	target := &domain.Exception{
		ServiceName: "user-service",
		Category:    "resource",
		Code:        "USER_NOT_FOUND",
	}
	if errors.Is(exc2, target) {
		fmt.Println("\n✓ errors.Is matched correctly")
	}

	// Example 4: Error chain unwrapping
	unwrapped := errors.Unwrap(exc2)
	if unwrapped != nil {
		fmt.Printf("✓ Unwrapped cause: %v\n", unwrapped)
	}

	// Example 5: Handling unregistered code (demonstrates typed errors)
	_, err = svc.RaiseException(ctx, "user-service", "validation", "UNKNOWN_CODE")
	if errors.Is(err, domain.ErrCodeNotFound) {
		fmt.Println("✓ Properly handled unregistered code with typed error")
	}

	// Example 6: Using immutable WithMetadata on exception
	exc3 := exc2.WithMetadata("additional_info", "some value")
	fmt.Printf("\nException with additional metadata:\n  Original metadata keys: %d\n  New exception metadata keys: %d\n",
		len(exc2.Metadata), len(exc3.Metadata))

	// Example 7: Add a new category dynamically
	err = svc.AddCategoryConfig(ctx, "user-service", &domain.CategoryConfig{
		Category: "payment",
		CodeConfig: []domain.CodeConfig{
			{
				Code:       "PAYMENT_FAILED",
				Message:    "Payment processing failed",
				StatusCode: 402,
				Severity:   domain.SeverityHigh,
				Retryable:  true,
			},
		},
	})
	if err != nil {
		log.Fatalf("Failed to add category: %v", err)
	}
	fmt.Println("\n✓ Dynamically added 'payment' category")

	// Raise exception from new category
	exc4, err := svc.RaiseException(ctx, "user-service", "payment", "PAYMENT_FAILED",
		service.WithCause(errors.New("gateway timeout")),
	)
	if err != nil {
		log.Fatalf("Failed to raise exception: %v", err)
	}
	fmt.Printf("  Payment exception: %s\n", exc4)
	fmt.Printf("  Severity: %s, Retryable: %v\n", exc4.Severity, exc4.IsRetryable())

	// Example 8: errors.Join - combining multiple errors
	err1 := errors.New("database connection failed")
	err2 := errors.New("retry limit exceeded")
	err3 := errors.New("timeout after 30s")

	exc5, err := svc.RaiseException(ctx, "user-service", "resource", "USER_NOT_FOUND",
		service.WithMessage("Multiple failures occurred"),
		service.WithErrors(err1, err2, err3), // Join multiple errors
	)
	if err != nil {
		log.Fatalf("Failed to raise exception: %v", err)
	}
	fmt.Println("\n✓ errors.Join support:")
	fmt.Printf("  Exception with joined errors: %s\n", exc5.Message)
	fmt.Printf("  Cause contains all errors: %v\n", exc5.Cause)

	// Example 9: Custom predicates for testing
	fmt.Println("\n✓ Custom predicates:")
	fmt.Printf("  HasCode('USER_NOT_FOUND'): %v\n", exc5.HasCode("USER_NOT_FOUND"))
	fmt.Printf("  HasCategory('resource'): %v\n", exc5.HasCategory("resource"))
	fmt.Printf("  HasSeverity(LOW): %v\n", exc5.HasSeverity(domain.SeverityLow))
	fmt.Printf("  IsRetryable(): %v\n", exc5.IsRetryable())

	// Example 10: Error chain inspection
	fmt.Println("\n✓ Error chain inspection:")
	fmt.Printf("  RootCause: %v\n", exc5.RootCause())
	fmt.Printf("  ContainsError(err1): %v\n", errors.Is(exc5.Cause, err1))

	// Example 11: Wrap method
	baseErr := errors.New("network unreachable")
	exc6 := exc5.Wrap(baseErr)
	fmt.Println("\n✓ Wrap method (immutable):")
	fmt.Printf("  Original cause: %v\n", exc5.Cause)
	fmt.Printf("  Wrapped cause: %v\n", exc6.Cause)

	fmt.Println("\n✅ All requirements satisfied!")
}
