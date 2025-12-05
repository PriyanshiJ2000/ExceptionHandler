package service

import (
	"context"
	"errors"
	"exceptionClass/domain"
	"exceptionClass/repository"
)

// ErrorService creates and manages exceptions
type ErrorService interface {
	// Configuration management
	CreateConfig(ctx context.Context, config *domain.ExceptionConfig) error
	AddCategoryConfig(ctx context.Context, serviceName string, config *domain.CategoryConfig) error
	AddCodeConfig(ctx context.Context, serviceName string, category string, config *domain.CodeConfig) error
	UpdateCategoryConfig(ctx context.Context, serviceName string, oldCategory string, newCategory string) error
	UpdateCodeConfig(ctx context.Context, serviceName string, category string, oldCode string, config *domain.CodeConfig) error
	DeleteCategoryConfig(ctx context.Context, serviceName string, category string) error
	DeleteCodeConfig(ctx context.Context, serviceName string, category string, code string) error

	// Exception creation - Builder pattern
	RaiseException(ctx context.Context, serviceName string, category string, code string, opts ...RaiseOption) (*domain.Exception, error)
}

// RaiseOption is a functional option for customizing raised exceptions
type RaiseOption func(*domain.Exception)

// WithCause sets the underlying cause error
func WithCause(err error) RaiseOption {
	return func(e *domain.Exception) {
		e.Cause = err
	}
}

// WithMessage overrides the default message from config
func WithMessage(msg string) RaiseOption {
	return func(e *domain.Exception) {
		e.Message = msg
	}
}

// WithMetadata adds a key-value pair to the exception metadata
func WithMetadata(key string, value interface{}) RaiseOption {
	return func(e *domain.Exception) {
		if e.Metadata == nil {
			e.Metadata = make(map[string]interface{})
		}
		e.Metadata[key] = value
	}
}

// WithStackTrace captures the stack trace at the call site
// skip=0 captures from where WithStackTrace is called
func WithStackTrace(skip int) RaiseOption {
	frames := CaptureStackTrace(skip + 1) // +1 for this function
	return func(e *domain.Exception) {
		e.StackTrace = frames
	}
}

// WithErrors joins multiple errors as the cause (errors.Join pattern)
// This allows wrapping multiple related errors into a single exception
func WithErrors(errs ...error) RaiseOption {
	return func(e *domain.Exception) {
		if len(errs) == 0 {
			return
		}
		if len(errs) == 1 {
			e.Cause = errs[0]
			return
		}
		e.Cause = errors.Join(errs...)
	}
}

// WithSeverity overrides the severity from config
func WithSeverity(severity domain.Severity) RaiseOption {
	return func(e *domain.Exception) {
		e.Severity = severity
	}
}

// WithRetryable overrides the retryable flag from config
func WithRetryable(retryable bool) RaiseOption {
	return func(e *domain.Exception) {
		e.Retryable = retryable
	}
}

// errorService implementation
type errorService struct {
	registry repository.ExceptionRegistry
}

// NewErrorService creates a new error service
func NewErrorService(registry repository.ExceptionRegistry) ErrorService {
	return &errorService{
		registry: registry,
	}
}

func (s *errorService) CreateConfig(ctx context.Context, config *domain.ExceptionConfig) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if err := config.Validate(); err != nil {
		return err
	}

	return s.registry.RegisterConfig(ctx, config)
}

func (s *errorService) AddCategoryConfig(ctx context.Context, serviceName string, config *domain.CategoryConfig) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if err := config.Validate(); err != nil {
		return err
	}

	return s.registry.RegisterCategory(ctx, serviceName, config)
}

func (s *errorService) AddCodeConfig(ctx context.Context, serviceName string, category string, config *domain.CodeConfig) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if err := config.Validate(); err != nil {
		return err
	}

	return s.registry.RegisterCode(ctx, serviceName, category, config)
}

func (s *errorService) UpdateCategoryConfig(ctx context.Context, serviceName string, oldCategory string, newCategory string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	return s.registry.UpdateCategory(ctx, serviceName, oldCategory, newCategory)
}

func (s *errorService) UpdateCodeConfig(ctx context.Context, serviceName string, category string, oldCode string, config *domain.CodeConfig) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if err := config.Validate(); err != nil {
		return err
	}

	return s.registry.UpdateCode(ctx, serviceName, category, oldCode, config)
}

func (s *errorService) DeleteCategoryConfig(ctx context.Context, serviceName string, category string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	return s.registry.DeleteCategory(ctx, serviceName, category)
}

func (s *errorService) DeleteCodeConfig(ctx context.Context, serviceName string, category string, code string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	return s.registry.DeleteCode(ctx, serviceName, category, code)
}

func (s *errorService) RaiseException(ctx context.Context, serviceName string, category string, code string, opts ...RaiseOption) (*domain.Exception, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// Get exception definition from registry
	def, err := s.registry.GetDefinition(ctx, serviceName, category, code)
	if err != nil {
		return nil, err
	}

	// Build exception with defaults from definition
	builder := NewExceptionBuilder()
	exc := builder.
		WithServiceName(serviceName).
		WithCategory(category).
		WithCode(code).
		WithMessage(def.Message).
		WithStatusCode(def.StatusCode).
		WithSeverity(def.Severity).
		WithRetryable(def.Retryable).
		Build()

	// Apply options (can override defaults)
	for _, opt := range opts {
		opt(exc)
	}

	return exc, nil
}
