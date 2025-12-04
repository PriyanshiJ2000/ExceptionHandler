package domain

import "time"

type Notification struct {
	ID          string
	UserID      string
	Priority    Priority
	ScheduledAt *time.Time

	// email
	Subject string
	Body    string

	// sms
	Message string

	// push
	Title string

	Metadata map[string]interface{}

	CreatedAt time.Time
}

// IsScheduled returns true if notification is scheduled for future delivery
func (n *Notification) IsScheduled() bool {
	return n.ScheduledAt != nil && n.ScheduledAt.After(time.Now())
}

// IsReady returns true if notification is ready to be sent
func (n *Notification) IsReady() bool {
	return n.ScheduledAt == nil || !n.ScheduledAt.After(time.Now())
}

type Priority int

const (
	PriorityLow    Priority = 1
	PriorityMedium Priority = 5
	PriorityHigh   Priority = 10
)

type NotificationRequest struct {
	UserID   string
	Channel  []ChannelType
	Data     map[string]interface{}
	Priority Priority
	Subject  string
	Body     string

	ScheduledAt time.Time
}
