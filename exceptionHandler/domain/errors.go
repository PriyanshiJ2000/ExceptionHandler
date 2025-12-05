package domain

import "fmt"

// Sentinel errors for type checking with errors.Is
var (
	ErrServiceNotFound  = &RegistryError{Kind: "service_not_found"}
	ErrCategoryNotFound = &RegistryError{Kind: "category_not_found"}
	ErrCodeNotFound     = &RegistryError{Kind: "code_not_found"}
	ErrAlreadyExists    = &RegistryError{Kind: "already_exists"}
)

// RegistryError represents registry-related errors
type RegistryError struct {
	Kind     string
	Service  string
	Category string
	Code     string
}

func (e *RegistryError) Error() string {
	switch e.Kind {
	case "service_not_found":
		return fmt.Sprintf("service '%s' not found", e.Service)
	case "category_not_found":
		return fmt.Sprintf("category '%s' not found in service '%s'", e.Category, e.Service)
	case "code_not_found":
		return fmt.Sprintf("code '%s' not found in category '%s' of service '%s'", e.Code, e.Category, e.Service)
	case "already_exists":
		return fmt.Sprintf("code '%s' already exists in category '%s' of service '%s'", e.Code, e.Category, e.Service)
	default:
		return "unknown registry error"
	}
}

// Is implements errors.Is interface for comparing error types
func (e *RegistryError) Is(target error) bool {
	t, ok := target.(*RegistryError)
	if !ok {
		return false
	}
	return e.Kind == t.Kind
}

// NewServiceNotFoundError creates a service not found error
func NewServiceNotFoundError(service string) error {
	return &RegistryError{Kind: "service_not_found", Service: service}
}

// NewCategoryNotFoundError creates a category not found error
func NewCategoryNotFoundError(service, category string) error {
	return &RegistryError{Kind: "category_not_found", Service: service, Category: category}
}

// NewCodeNotFoundError creates a code not found error
func NewCodeNotFoundError(service, category, code string) error {
	return &RegistryError{Kind: "code_not_found", Service: service, Category: category, Code: code}
}

// NewAlreadyExistsError creates an already exists error
func NewAlreadyExistsError(service, category, code string) error {
	return &RegistryError{Kind: "already_exists", Service: service, Category: category, Code: code}
}

// ValidationError represents configuration validation failures
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("validation error: %s - %s", e.Field, e.Message)
	}
	return fmt.Sprintf("validation error: %s", e.Message)
}

// NewValidationError creates a new validation error
func NewValidationError(field, message string) error {
	return &ValidationError{Field: field, Message: message}
}
