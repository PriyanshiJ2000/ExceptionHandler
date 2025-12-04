package domain

import "time"

type ChannelType string

const (
	ChannelTypeEmail ChannelType = "email"
	ChannelTypeSMS   ChannelType = "sms"
)

type ChannelConfig struct {
	ChannelType      ChannelType
	Enabled          bool
	RetryConfig      *RetryConfig
	RateLimitPerUser int
	RateLimitWindow  time.Duration
	ProviderName     string
}
