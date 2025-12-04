package strategy

import (
	"context"
	"notificationService/domain"
)

type NotificationStrategy interface {
	Send(ctx context.Context, notification *domain.Notification) error
}

type NotificationStrategyFactory interface {
	CreateStrategy(config *domain.NotificationConfig) NotificationStrategy
}

type notificationStrategyFactory struct{}

func NewNotificationStrategyFactory() NotificationStrategyFactory {
	return &notificationStrategyFactory{}
}

func (f *notificationStrategyFactory) CreateStrategy(config *domain.NotificationConfig) NotificationStrategy {
	for _, channel := range config.Channels {
		switch channel.ChannelType {
		case domain.ChannelTypeEmail:
			return NewEmailStrategy(config)
		case domain.ChannelTypeSMS:
			return NewSMSStrategy(config)
		}
	}
	return nil
}
