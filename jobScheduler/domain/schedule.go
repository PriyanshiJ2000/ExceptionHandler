package domain

import "time"

type Schedule interface {
	NextRunTime(afterTime time.Time) time.Time
	IsRecurring() bool
}

type OneTimeSchedule struct {
	ExecuteAt time.Time
}

func (s OneTimeSchedule) NextRunTime(current time.Time) time.Time {
	if current.Before(s.ExecuteAt) {
		return s.ExecuteAt
	}

	return time.Time{}
}

func (s OneTimeSchedule) IsRecurring() bool {
	return false
}

type RecurringSchedule struct {
	Interval time.Duration
	StartAt  time.Time
}

func (s RecurringSchedule) NextRunTime(current time.Time) time.Time {
	if current.Before(s.StartAt) {
		return s.StartAt
	}

	elapsed := current.Sub(s.StartAt)
	intervalsPassed := elapsed / s.Interval
	nextRun := s.StartAt.Add((intervalsPassed + 1) * s.Interval)

	return nextRun
}

func (s RecurringSchedule) IsRecurring() bool {
	return true
}
