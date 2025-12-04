package domain

import "time"

type NotificationConfig struct {
	WorkerPoolSize  int
	QueueSize       map[Priority]int
	DefaultPriority Priority
	RetryConfig     *RetryConfig
	BatchSize       int
	BatchInterval   time.Duration
	Channels        map[ChannelType]*ChannelConfig
}

type RetryConfig struct {
	MaxRetries    int
	BaseDelay     time.Duration
	MaxDelay      time.Duration
	BackoffFactor float64
}

func DefaultConfig() *NotificationConfig {
	retryConfig := &RetryConfig{
		MaxRetries:    3,
		BaseDelay:     5 * time.Second,
		MaxDelay:      1 * time.Hour,
		BackoffFactor: 2.0,
	}
	return &NotificationConfig{
		WorkerPoolSize: 10,
		QueueSize: map[Priority]int{
			PriorityHigh:   100,
			PriorityMedium: 200,
			PriorityLow:    300,
		},
		DefaultPriority: PriorityMedium,
		BatchSize:       100,
		RetryConfig:     retryConfig,
		BatchInterval:   1 * time.Minute,
		Channels:        make(map[ChannelType]*ChannelConfig),
	}
}

func (c *NotificationConfig) Validate() error {
	if c.WorkerPoolSize <= 0 {
		return ErrInvalidConfig
	}
	if len(c.QueueSize) == 0 {
		return ErrInvalidConfig
	}
	if c.DefaultPriority <= 0 {
		return ErrInvalidConfig
	}
	return nil
}
