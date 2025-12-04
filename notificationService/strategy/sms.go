package strategy

import (
	"context"
	"fmt"
	"notificationService/domain"
)

type SMSStrategy struct {
	config *domain.NotificationConfig
}

func NewSMSStrategy(config *domain.NotificationConfig) *SMSStrategy {
	return &SMSStrategy{config: config}
}

func (s *SMSStrategy) Send(ctx context.Context, notification *domain.Notification) error {
	fmt.Printf("Sending SMS notification to %s: %s\n", notification.UserID, notification.Message)
	return nil
}
