package service

import (
	"jobScheduler/domain"
	"time"
)

type RetryService interface {
	ShouldRetry(execution *domain.Execution, retryConfig *domain.RetryConfig) bool
	CalculateBackoffDelay(attempt int, retryConfig *domain.RetryConfig) time.Duration
	GetNextRetryTime(execution *domain.Execution, retryConfig *domain.RetryConfig) time.Time
}

type retryService struct{}

func NewRetryService() RetryService {
	return &retryService{}
}

func (r *retryService) ShouldRetry(execution *domain.Execution, retryConfig *domain.RetryConfig) bool {
	if retryConfig == nil {
		return false
	}
	if execution.Attempt >= retryConfig.MaxRetries {
		return false
	}
	return true
}

func (r *retryService) CalculateBackoffDelay(attempt int, retryConfig *domain.RetryConfig) time.Duration {
	delay := time.Duration(retryConfig.BaseDelay.Milliseconds()*int64(1<<uint(attempt-1))) * time.Millisecond

	maxDelay := time.Hour * 1 // 1 hour max delay
	if delay > maxDelay {
		return maxDelay
	}
	return delay
}

func (r *retryService) GetNextRetryTime(execution *domain.Execution, retryConfig *domain.RetryConfig) time.Time {
	if !r.ShouldRetry(execution, retryConfig) {
		return time.Time{}
	}
	return time.Now().Add(r.CalculateBackoffDelay(execution.Attempt+1, retryConfig))
}
