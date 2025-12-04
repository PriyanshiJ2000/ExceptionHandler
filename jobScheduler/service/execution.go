package service

import (
	"context"
	"fmt"
	"jobScheduler/domain"
	"jobScheduler/repository"
	"log"
	"sync"
	"time"
)

type executionService struct {
	executionRepository repository.ExecutionRepository
	schedulerService    SchedulerService
	ExecutionQueue      *ExecutionQueue
	retryService        RetryService
	workers             int
	workerswg           *sync.WaitGroup
	stopChan            chan struct{}
	runningJobs         map[string]context.CancelFunc
	runningMu           *sync.RWMutex
}

func NewExecutionService(execRepo repository.ExecutionRepository, schedulerSvc SchedulerService, retrySvc RetryService, executionQueue *ExecutionQueue, workers int) *executionService {
	if workers <= 0 {
		workers = 5 // default number of workers
	}

	return &executionService{
		executionRepository: execRepo,
		schedulerService:    schedulerSvc,
		retryService:        retrySvc,
		ExecutionQueue:      executionQueue,
		workers:             workers,
		workerswg:           &sync.WaitGroup{},
		stopChan:            make(chan struct{}),
		runningJobs:         make(map[string]context.CancelFunc),
		runningMu:           &sync.RWMutex{},
	}
}

// Implement execution service methods here
func (s *executionService) StartExecutionWorkers(ctx context.Context) {
	for i := 0; i < s.workers; i++ {
		s.workerswg.Add(1)
		go func(workerID int) {
			defer s.workerswg.Done()
			for {
				select {
				case <-s.stopChan:
					return
				default:
					job := s.ExecutionQueue.Dequeue()
					if job == nil {
						continue
					}
					if job.Status != domain.JobStatusPending {
						return
					}
					executionID := fmt.Sprintf("exec-", job.ID, "-", time.Now().UnixNano())
					execution := &domain.Execution{
						ID:        executionID,
						JobID:     job.ID,
						Status:    domain.JobStatusRunning,
						Attempt:   1,
						StartTime: time.Now(),
					}

					if latest, err := s.executionRepository.GetLatestByJobID(job.ID); err == nil && latest != nil {
						if latest.Status == domain.JobStatusFailed {
							execution.Attempt = latest.Attempt + 1
						}
					}
					if err := s.executionRepository.Create(execution); err != nil {
						continue
					}
					// update job status to running
					job.Status = domain.JobStatusRunning
					if err := s.schedulerService.UpdateJob(ctx, job); err != nil {
						continue
					}

					ctx, cancel := context.WithTimeout(ctx, job.Timeout)
					s.runningMu.Lock()
					s.runningJobs[job.ID] = cancel
					s.runningMu.Unlock()

					err := job.Executor.Execute(ctx, job.Payload)

					s.runningMu.Lock()
					delete(s.runningJobs, job.ID)
					s.runningMu.Unlock()

					now := time.Now()
					execution.EndTime = &now
					if err != nil {
						execution.Status = domain.JobStatusFailed
						execution.ErrorMessage = err.Error()
						if !s.retryService.ShouldRetry(execution, &job.RetryConfig) {
							if err := s.schedulerService.UpdateJob(ctx, job); err != nil {
								continue
							}
						} else {
							nextRetryTime := s.retryService.GetNextRetryTime(execution, &job.RetryConfig)
							log.Printf("Job %s failed, scheduling retry at %v", job.ID, nextRetryTime)
							job.Status = domain.JobStatusPending
							job.NextRunTime = nextRetryTime
							if err := s.schedulerService.UpdateJob(ctx, job); err != nil {
								continue
							}
						}
					} else {
						execution.Status = domain.JobStatusSucceeded
						job.Status = domain.JobStatusSucceeded
					}

					if err := s.executionRepository.Update(execution); err != nil {
						continue
					}
					if err := s.schedulerService.UpdateJob(ctx, job); err != nil {
						continue
					}
				}
			}
		}(i)
	}
}
