package strategy

import (
	"context"
	"fmt"
	"notificationService/domain"
)

type EmailStrategy struct {
	config *domain.NotificationConfig
}

func NewEmailStrategy(config *domain.NotificationConfig) *EmailStrategy {
	return &EmailStrategy{config: config}
}

func (s *EmailStrategy) Send(ctx context.Context, notification *domain.Notification) error {
	fmt.Printf("Sending email notification to %s: %s\n, %s\n", notification.UserID, notification.Subject, notification.Body)
	return nil
}
