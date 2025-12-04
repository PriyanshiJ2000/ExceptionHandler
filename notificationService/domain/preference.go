package domain

import "time"

type UserPreference struct {
	UserID          string
	ChannelSettings map[ChannelType]ChannelPreference
	OptOut          bool
	QuietHoursStart time.Time
	QuietHoursEnd   time.Time
	Timezone        string
}

type ChannelPreference struct {
	Enabled    bool
	Frequency  Frequency
	Categories []string
}

type Frequency string

const (
	FrequencyDaily    Frequency = "daily"
	FrequencyWeekly   Frequency = "weekly"
	FrequencyMonthly  Frequency = "monthly"
	FrequencyRealTime Frequency = "real-time"
)
