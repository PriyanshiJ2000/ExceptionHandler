package repository

import (
	"context"
	"errors"
	"notificationService/domain"
	"sync"
	"time"
)

type NotificationRepository interface {
	Save(ctx context.Context, notification *domain.Notification) error
	Get(ctx context.Context, id string) (*domain.Notification, error)
	SaveDeliveryLog(ctx context.Context, log *domain.NotificationDeliveryLog) error
	GetDeliveryLog(ctx context.Context, notificationID string) (*domain.NotificationDeliveryLog, error)
	GetDeliveryLogsByNotificationID(ctx context.Context, notificationID string) ([]*domain.NotificationDeliveryLog, error)
	GetByUserID(ctx context.Context, userID string) ([]*domain.Notification, error)
	GetPending(ctx context.Context) ([]*domain.Notification, error)
	GetPendingRetries(ctx context.Context, before time.Time) ([]*domain.Notification, error)
	GetScheduled(ctx context.Context, before time.Time, limit int) ([]*domain.Notification, error)
	UpdateDeliveryStatus(ctx context.Context, notificationID string, channel domain.ChannelType, status domain.NotificationDeliveryStatus) error
	Delete(ctx context.Context, id string) error
}

type notificationRepository struct {
	notificationsByID            map[string]*domain.Notification
	notificationsByUserID        map[string][]*domain.Notification
	deliveryLogsByNotificationID map[string][]*domain.NotificationDeliveryLog
	deliveryLogsByID             map[string]*domain.NotificationDeliveryLog
	mu                           sync.RWMutex
}

func NewNotificationRepository() NotificationRepository {
	return &notificationRepository{
		notificationsByID:            make(map[string]*domain.Notification),
		notificationsByUserID:        make(map[string][]*domain.Notification),
		deliveryLogsByNotificationID: make(map[string][]*domain.NotificationDeliveryLog),
		deliveryLogsByID:             make(map[string]*domain.NotificationDeliveryLog),
	}
}

func (r *notificationRepository) Save(ctx context.Context, notification *domain.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.notificationsByID[notification.ID] = notification
	r.notificationsByUserID[notification.UserID] = append(r.notificationsByUserID[notification.UserID], notification)
	return nil
}

func (r *notificationRepository) Get(ctx context.Context, id string) (*domain.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	notification, exists := r.notificationsByID[id]
	if !exists {
		return nil, domain.ErrNotificationNotFound
	}
	return notification, nil
}

func (r *notificationRepository) GetByUserID(ctx context.Context, userID string) ([]*domain.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	notifications, exists := r.notificationsByUserID[userID]
	if !exists {
		return nil, domain.ErrNotificationNotFound
	}
	return notifications, nil
}

func (r *notificationRepository) GetPending(ctx context.Context) ([]*domain.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	notifications := make([]*domain.Notification, 0)
	for _, log := range r.deliveryLogsByID {
		if log.Status == domain.NotificationDeliveryStatusPending {
			notifications = append(notifications, r.notificationsByID[log.NotificationID])
		}
	}
	return notifications, nil
}

func (r *notificationRepository) GetPendingRetries(ctx context.Context, before time.Time) ([]*domain.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	notifications := make([]*domain.Notification, 0)
	for _, log := range r.deliveryLogsByID {
		if log.Status == domain.NotificationDeliveryStatusRetrying && log.NextRetryAt.Before(time.Now()) {
			notifications = append(notifications, r.notificationsByID[log.NotificationID])
		}
	}
	return notifications, nil
}

func (r *notificationRepository) GetScheduled(ctx context.Context, before time.Time, limit int) ([]*domain.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	notifications := make([]*domain.Notification, 0)
	for _, notification := range r.notificationsByID {
		if notification.ScheduledAt != nil && notification.ScheduledAt.Before(before) {
			notifications = append(notifications, notification)
		}
	}
	if limit > 0 && len(notifications) > limit {
		return notifications[:limit], nil
	}
	return notifications, nil
}

func (r *notificationRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.notificationsByID, id)
	delete(r.notificationsByUserID, id)
	delete(r.deliveryLogsByNotificationID, id)
	delete(r.deliveryLogsByID, id)
	return nil
}

func (r *notificationRepository) UpdateDeliveryStatus(ctx context.Context, notificationID string, channel domain.ChannelType, status domain.NotificationDeliveryStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, log := range r.deliveryLogsByNotificationID[notificationID] {
		if log.ChannelType == channel {
			log.Status = status
			break
		}
	}
	return nil
}

func (r *notificationRepository) SaveDeliveryLog(ctx context.Context, log *domain.NotificationDeliveryLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deliveryLogsByID[log.ID] = log
	r.deliveryLogsByNotificationID[log.NotificationID] = append(
		r.deliveryLogsByNotificationID[log.NotificationID], log)
	return nil
}

func (r *notificationRepository) GetDeliveryLog(ctx context.Context, notificationID string) (*domain.NotificationDeliveryLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	// Return the first delivery log for this notification
	logs, exists := r.deliveryLogsByNotificationID[notificationID]
	if !exists || len(logs) == 0 {
		return nil, errors.New("notification delivery log not found")
	}
	return logs[0], nil
}

func (r *notificationRepository) GetDeliveryLogsByNotificationID(ctx context.Context, notificationID string) ([]*domain.NotificationDeliveryLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	logs, exists := r.deliveryLogsByNotificationID[notificationID]
	if !exists {
		return nil, errors.New("notification delivery logs not found")
	}
	return logs, nil
}

