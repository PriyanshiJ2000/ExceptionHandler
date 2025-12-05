package repository

import (
	"context"
	"exceptionClass/domain"
	"sync"
)

// ExceptionDefinition holds all data for a single exception code
type ExceptionDefinition struct {
	Code       string
	Message    string
	StatusCode int
	Severity   domain.Severity
	Retryable  bool
}

// ExceptionRegistry interface for exception definitions
type ExceptionRegistry interface {
	// Configuration management
	RegisterConfig(ctx context.Context, config *domain.ExceptionConfig) error
	GetAllConfigs(ctx context.Context, serviceName string) (*domain.ExceptionConfig, error)

	// Category management
	RegisterCategory(ctx context.Context, serviceName string, categoryConfig *domain.CategoryConfig) error
	UpdateCategory(ctx context.Context, serviceName string, oldCategory string, newCategory string) error
	DeleteCategory(ctx context.Context, serviceName string, category string) error

	// Code management
	RegisterCode(ctx context.Context, serviceName string, category string, codeConfig *domain.CodeConfig) error
	UpdateCode(ctx context.Context, serviceName string, category string, oldCode string, newCodeConfig *domain.CodeConfig) error
	DeleteCode(ctx context.Context, serviceName string, category string, code string) error

	// Lookups
	GetDefinition(ctx context.Context, serviceName string, category string, code string) (*ExceptionDefinition, error)
	ServiceExists(ctx context.Context, serviceName string) bool
	CategoryExists(ctx context.Context, serviceName string, category string) bool
	CodeExists(ctx context.Context, serviceName string, category string, code string) bool
}

// exceptionRegistry is the in-memory implementation
type exceptionRegistry struct {
	mu   sync.RWMutex
	data map[string]map[string]map[string]*ExceptionDefinition // service -> category -> code -> definition
}

// NewExceptionRegistry creates a new exception registry
func NewExceptionRegistry() ExceptionRegistry {
	return &exceptionRegistry{
		data: make(map[string]map[string]map[string]*ExceptionDefinition),
	}
}

func (r *exceptionRegistry) RegisterConfig(ctx context.Context, config *domain.ExceptionConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Initialize service map if needed
	if r.data[config.ServiceName] == nil {
		r.data[config.ServiceName] = make(map[string]map[string]*ExceptionDefinition)
	}

	for _, cat := range config.CategoryConfig {
		if r.data[config.ServiceName][cat.Category] == nil {
			r.data[config.ServiceName][cat.Category] = make(map[string]*ExceptionDefinition)
		}

		for _, code := range cat.CodeConfig {
			r.data[config.ServiceName][cat.Category][code.Code] = &ExceptionDefinition{
				Code:       code.Code,
				Message:    code.Message,
				StatusCode: code.StatusCode,
				Severity:   code.Severity,
				Retryable:  code.Retryable,
			}
		}
	}

	return nil
}

func (r *exceptionRegistry) GetAllConfigs(ctx context.Context, serviceName string) (*domain.ExceptionConfig, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	serviceData, exists := r.data[serviceName]
	if !exists {
		return nil, domain.NewServiceNotFoundError(serviceName)
	}

	categoryConfigs := make([]domain.CategoryConfig, 0, len(serviceData))
	for categoryName, codes := range serviceData {
		codeConfigs := make([]domain.CodeConfig, 0, len(codes))
		for _, def := range codes {
			codeConfigs = append(codeConfigs, domain.CodeConfig{
				Code:       def.Code,
				Message:    def.Message,
				StatusCode: def.StatusCode,
				Severity:   def.Severity,
				Retryable:  def.Retryable,
			})
		}
		categoryConfigs = append(categoryConfigs, domain.CategoryConfig{
			Category:   categoryName,
			CodeConfig: codeConfigs,
		})
	}

	return &domain.ExceptionConfig{
		ServiceName:    serviceName,
		CategoryConfig: categoryConfigs,
	}, nil
}

func (r *exceptionRegistry) RegisterCategory(ctx context.Context, serviceName string, categoryConfig *domain.CategoryConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	svc, ok := r.data[serviceName]
	if !ok {
		return domain.NewServiceNotFoundError(serviceName)
	}

	if svc[categoryConfig.Category] == nil {
		svc[categoryConfig.Category] = make(map[string]*ExceptionDefinition)
	}

	for _, code := range categoryConfig.CodeConfig {
		svc[categoryConfig.Category][code.Code] = &ExceptionDefinition{
			Code:       code.Code,
			Message:    code.Message,
			StatusCode: code.StatusCode,
			Severity:   code.Severity,
			Retryable:  code.Retryable,
		}
	}

	return nil
}

func (r *exceptionRegistry) UpdateCategory(ctx context.Context, serviceName string, oldCategory string, newCategory string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	svc, ok := r.data[serviceName]
	if !ok {
		return domain.NewServiceNotFoundError(serviceName)
	}

	codes, ok := svc[oldCategory]
	if !ok {
		return domain.NewCategoryNotFoundError(serviceName, oldCategory)
	}

	svc[newCategory] = codes
	delete(svc, oldCategory)

	return nil
}

func (r *exceptionRegistry) DeleteCategory(ctx context.Context, serviceName string, category string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	svc, ok := r.data[serviceName]
	if !ok {
		return domain.NewServiceNotFoundError(serviceName)
	}

	if _, ok := svc[category]; !ok {
		return domain.NewCategoryNotFoundError(serviceName, category)
	}

	delete(svc, category)
	return nil
}

func (r *exceptionRegistry) RegisterCode(ctx context.Context, serviceName string, category string, codeConfig *domain.CodeConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	svc, ok := r.data[serviceName]
	if !ok {
		return domain.NewServiceNotFoundError(serviceName)
	}

	cat, ok := svc[category]
	if !ok {
		return domain.NewCategoryNotFoundError(serviceName, category)
	}

	cat[codeConfig.Code] = &ExceptionDefinition{
		Code:       codeConfig.Code,
		Message:    codeConfig.Message,
		StatusCode: codeConfig.StatusCode,
		Severity:   codeConfig.Severity,
		Retryable:  codeConfig.Retryable,
	}

	return nil
}

func (r *exceptionRegistry) UpdateCode(ctx context.Context, serviceName string, category string, oldCode string, newCodeConfig *domain.CodeConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	svc, ok := r.data[serviceName]
	if !ok {
		return domain.NewServiceNotFoundError(serviceName)
	}

	cat, ok := svc[category]
	if !ok {
		return domain.NewCategoryNotFoundError(serviceName, category)
	}

	if _, ok := cat[oldCode]; !ok {
		return domain.NewCodeNotFoundError(serviceName, category, oldCode)
	}

	delete(cat, oldCode)
	cat[newCodeConfig.Code] = &ExceptionDefinition{
		Code:       newCodeConfig.Code,
		Message:    newCodeConfig.Message,
		StatusCode: newCodeConfig.StatusCode,
		Severity:   newCodeConfig.Severity,
		Retryable:  newCodeConfig.Retryable,
	}

	return nil
}

func (r *exceptionRegistry) DeleteCode(ctx context.Context, serviceName string, category string, code string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	svc, ok := r.data[serviceName]
	if !ok {
		return domain.NewServiceNotFoundError(serviceName)
	}

	cat, ok := svc[category]
	if !ok {
		return domain.NewCategoryNotFoundError(serviceName, category)
	}

	if _, ok := cat[code]; !ok {
		return domain.NewCodeNotFoundError(serviceName, category, code)
	}

	delete(cat, code)
	return nil
}

func (r *exceptionRegistry) GetDefinition(ctx context.Context, serviceName string, category string, code string) (*ExceptionDefinition, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	svc, ok := r.data[serviceName]
	if !ok {
		return nil, domain.NewServiceNotFoundError(serviceName)
	}

	cat, ok := svc[category]
	if !ok {
		return nil, domain.NewCategoryNotFoundError(serviceName, category)
	}

	def, ok := cat[code]
	if !ok {
		return nil, domain.NewCodeNotFoundError(serviceName, category, code)
	}

	// Return a copy to prevent mutation
	return &ExceptionDefinition{
		Code:       def.Code,
		Message:    def.Message,
		StatusCode: def.StatusCode,
		Severity:   def.Severity,
		Retryable:  def.Retryable,
	}, nil
}

func (r *exceptionRegistry) ServiceExists(ctx context.Context, serviceName string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.data[serviceName]
	return ok
}

func (r *exceptionRegistry) CategoryExists(ctx context.Context, serviceName string, category string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	svc, ok := r.data[serviceName]
	if !ok {
		return false
	}
	_, ok = svc[category]
	return ok
}

func (r *exceptionRegistry) CodeExists(ctx context.Context, serviceName string, category string, code string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	svc, ok := r.data[serviceName]
	if !ok {
		return false
	}
	cat, ok := svc[category]
	if !ok {
		return false
	}
	_, ok = cat[code]
	return ok
}
