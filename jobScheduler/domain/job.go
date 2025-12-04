package domain

import (
	"context"
	"time"
)

type Job struct {
	ID              string
	Name            string
	JobType         JobType
	Schedule        Schedule
	RetryConfig     RetryConfig
	Payload         map[string]interface{}
	Executor        JobExecutor
	Timeout         time.Duration
	Priority        Priority
	CreatedAt       time.Time
	CreatorUsername string
	Status          JobStatus
	NextRunTime     time.Time
}

type JobType string

const (
	JobTypeOneTime   JobType = "one-time"
	JobTypeRecurring JobType = "recurring"
)

type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusSucceeded JobStatus = "succeeded"
	JobStatusFailed    JobStatus = "failed"
	JobStatusCanceled  JobStatus = "canceled"
)

type RetryConfig struct {
	MaxRetries int
	BaseDelay  time.Duration
}

type Priority int

const (
	PriorityLow    Priority = 1
	PriorityMedium Priority = 5
	PriorityHigh   Priority = 10
)

type JobExecutor interface {
	Execute(Context context.Context, payload map[string]interface{}) error
}
