package repository

import (
	"context"
	"notificationService/domain"
	"sync"
)

type UserPreferenceRepository interface {
	Save(ctx context.Context, preference *domain.UserPreference) error
	Get(ctx context.Context, userID string) (*domain.UserPreference, error)
	Update(ctx context.Context, userID string, preference *domain.UserPreference) error
	Delete(ctx context.Context, userID string) error
}

type userPreferenceRepository struct {
	preferencesByUserID map[string]*domain.UserPreference
	mu                  sync.RWMutex
}

func NewUserPreferenceRepository() UserPreferenceRepository {
	return &userPreferenceRepository{
		preferencesByUserID: make(map[string]*domain.UserPreference),
	}
}

func (r *userPreferenceRepository) Save(ctx context.Context, preference *domain.UserPreference) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.preferencesByUserID[preference.UserID] = preference
	return nil
}

func (r *userPreferenceRepository) Get(ctx context.Context, userID string) (*domain.UserPreference, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	preference, exists := r.preferencesByUserID[userID]
	if !exists {
		return nil, domain.ErrUserPreferenceNotFound
	}
	return preference, nil
}

func (r *userPreferenceRepository) Update(ctx context.Context, userID string, preference *domain.UserPreference) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.preferencesByUserID[userID] = preference
	return nil
}

func (r *userPreferenceRepository) Delete(ctx context.Context, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.preferencesByUserID, userID)
	return nil
}
