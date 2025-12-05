package domain

import "fmt"

// ExceptionConfig defines exception configurations for a service
type ExceptionConfig struct {
	ServiceName    string           `json:"service_name"`
	CategoryConfig []CategoryConfig `json:"categories"`
}

// CategoryConfig defines a category of exceptions
type CategoryConfig struct {
	Category   string       `json:"category"`
	CodeConfig []CodeConfig `json:"codes"`
}

// CodeConfig defines a specific exception code
type CodeConfig struct {
	Code       string   `json:"code"`
	Message    string   `json:"message"`
	StatusCode int      `json:"status_code"`
	Severity   Severity `json:"severity"`
	Retryable  bool     `json:"retryable"`
}

// Validate validates the exception configuration
func (c *ExceptionConfig) Validate() error {
	if c.ServiceName == "" {
		return NewValidationError("service_name", "is required")
	}
	if len(c.CategoryConfig) == 0 {
		return NewValidationError("categories", "at least one category is required")
	}
	for i, cat := range c.CategoryConfig {
		if err := cat.Validate(); err != nil {
			return &ValidationError{
				Field:   fmt.Sprintf("categories[%d]", i),
				Message: err.Error(),
			}
		}
	}
	return nil
}

// Validate validates a category configuration
func (c *CategoryConfig) Validate() error {
	if c.Category == "" {
		return NewValidationError("category", "is required")
	}
	if len(c.CodeConfig) == 0 {
		return NewValidationError("codes", "at least one code is required")
	}
	for i, code := range c.CodeConfig {
		if err := code.Validate(); err != nil {
			return &ValidationError{
				Field:   fmt.Sprintf("codes[%d]", i),
				Message: err.Error(),
			}
		}
	}
	return nil
}

// Validate validates a code configuration
func (c *CodeConfig) Validate() error {
	if c.Code == "" {
		return NewValidationError("code", "is required")
	}
	if c.StatusCode < 100 || c.StatusCode > 599 {
		return NewValidationError("status_code", "must be a valid HTTP status code (100-599)")
	}
	return nil
}

// ValidateExceptionConfig validates the exception configuration (legacy function for compatibility)
func ValidateExceptionConfig(config *ExceptionConfig) error {
	return config.Validate()
}

// ValidateCategoryConfig validates a category configuration (legacy function for compatibility)
func ValidateCategoryConfig(config *CategoryConfig) error {
	return config.Validate()
}

// ValidateCodeConfig validates a code configuration (legacy function for compatibility)
func ValidateCodeConfig(config *CodeConfig) error {
	return config.Validate()
}
