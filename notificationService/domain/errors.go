package domain

import "errors"

var (
	ErrNotificationNotFound   = errors.New("notification not found")
	ErrTemplateNotFound       = errors.New("template not found")
	ErrInvalidChannel         = errors.New("invalid channel")
	ErrInvalidConfig          = errors.New("invalid configuration")
	ErrUserOptedOut           = errors.New("user has opted out of notifications")
	ErrChannelDisabled        = errors.New("channel is disabled for user")
	ErrRateLimitExceeded      = errors.New("rate limit exceeded for channel")
	ErrProviderNotConfigured  = errors.New("provider not configured for channel")
	ErrTemplateRenderFailed   = errors.New("failed to render template")
	ErrQuietHours             = errors.New("notification blocked during quiet hours")
	ErrNotificationExpired    = errors.New("notification has expired")
	ErrMaxRetriesExceeded     = errors.New("max retries exceeded")
	ErrUserPreferenceNotFound = errors.New("user preference not found")
)
