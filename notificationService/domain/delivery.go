package domain

import "time"

type NotificationDeliveryLog struct {
	ID              string
	ChannelType     ChannelType
	NotificationID  string
	Attempt         int
	LastAttemptedAt time.Time
	NextRetryAt     time.Time
	MaxRetries      int
	Status          NotificationDeliveryStatus
	Error           string
}

type NotificationDeliveryStatus string

const (
	NotificationDeliveryStatusPending   NotificationDeliveryStatus = "pending"
	NotificationDeliveryStatusAttempted NotificationDeliveryStatus = "attempted"
	NotificationDeliveryStatusSent      NotificationDeliveryStatus = "delivered"
	NotificationDeliveryStatusFailed    NotificationDeliveryStatus = "failed"
	NotificationDeliveryStatusRetrying  NotificationDeliveryStatus = "retrying"
)

func (d *NotificationDeliveryLog) ShouldRetry() bool {
	return d.Status == NotificationDeliveryStatusFailed && d.Attempt < d.MaxRetries
}
func (d *NotificationDeliveryLog) MarkAsRetrying(nextRetryAt time.Time) {
	d.Status = NotificationDeliveryStatusRetrying
	d.NextRetryAt = nextRetryAt
}
func (d *NotificationDeliveryLog) MarkAsFailed() {
	d.Status = NotificationDeliveryStatusFailed
}
func (d *NotificationDeliveryLog) MarkAsSent() {
	d.Status = NotificationDeliveryStatusSent
}
func (d *NotificationDeliveryLog) MarkAsAttempted() {
	d.Status = NotificationDeliveryStatusAttempted
}
func (d *NotificationDeliveryLog) MarkAsPending() {
	d.Status = NotificationDeliveryStatusPending
}
