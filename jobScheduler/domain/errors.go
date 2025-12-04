package domain

import "errors"

var (
	ErrInvalidJob      = errors.New("invalid job data")
	ErrJobNotFound     = errors.New("job not found")
	ErrJobAlreadyExist = errors.New("job already exists")
)

var (
	ErrInvalidExecution      = errors.New("invalid execution data")
	ErrExecutionNotFound     = errors.New("execution not found")
	ErrExecutionAlreadyExist = errors.New("execution already exists")
)

var (
	ErrExecutionQueueFull = errors.New("execution queue is full")
)
