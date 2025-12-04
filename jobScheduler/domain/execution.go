package domain

import "time"

type Execution struct {
	ID           string
	JobID        string
	Attempt      int
	Status       JobStatus
	StartTime    time.Time
	EndTime      *time.Time
	ErrorMessage string
}

func (e *Execution) IsTerminal() bool {
	return e.Status == JobStatusSucceeded || e.Status == JobStatusFailed || e.Status == JobStatusCanceled
}

func (e *Execution) Duration() time.Duration {
	if e.EndTime == nil {
		return 0
	}
	return e.EndTime.Sub(e.StartTime)
}
