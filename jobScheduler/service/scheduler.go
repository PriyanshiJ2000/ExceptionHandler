package service

import (
	"context"
	"jobScheduler/domain"
	"jobScheduler/repository"
	"log"
	"sync"
	"time"
)

type SchedulerService interface {
	// Define methods for scheduler service here
	CreateJob(context context.Context, job *domain.Job) error
	GetJob(context context.Context, id string) (*domain.Job, error)
	UpdateJob(context context.Context, job *domain.Job) error
	DeleteJob(context context.Context, id string) error
	CancelJob(context context.Context, id string) error
	GetJobsReadyForExecution(context context.Context, from time.Time) ([]*domain.Job, error)

	// Scheduling
	ScheduleJobs()
	StopSchedulingJobs()
}

type schedulerService struct {
	jobRepository       repository.JobRepository
	executionRepository repository.ExecutionRepository
	executionQueue      *ExecutionQueue

	// Scheduler loop fields
	schedulerInterval time.Duration
	stopChan          chan struct{}
	wg                sync.WaitGroup
}

func NewSchedulerService(jobRepo repository.JobRepository, execRepo repository.ExecutionRepository, executionQueue *ExecutionQueue, schedulerInterval time.Duration) SchedulerService {
	if schedulerInterval <= 0 {
		schedulerInterval = time.Second * 10 // default interval
	}

	return &schedulerService{
		jobRepository:       jobRepo,
		executionRepository: execRepo,
		executionQueue:      executionQueue,
		schedulerInterval:   schedulerInterval,
		stopChan:            make(chan struct{}),
	}
}

// Implement service methods here
func (s *schedulerService) CreateJob(ctx context.Context, job *domain.Job) error {
	// Validate job here (e.g., check schedule format, required fields)
	if job.ID == "" || job.Name == "" || job.Schedule == nil {
		return domain.ErrInvalidJob
	}

	return s.jobRepository.Create(job)
}

func (s *schedulerService) GetJob(ctx context.Context, id string) (*domain.Job, error) {
	return s.jobRepository.GetByID(id)
}

func (s *schedulerService) UpdateJob(ctx context.Context, job *domain.Job) error {
	// Validate job here (e.g., check schedule format, required fields)
	if job.ID == "" || job.Name == "" || job.Schedule == nil {
		return domain.ErrInvalidJob
	}

	// if job status is running dont update
	existingJob, err := s.jobRepository.GetByID(job.ID)
	if err != nil {
		return err
	}
	if existingJob == nil {
		return domain.ErrJobNotFound
	}
	if existingJob.Status == domain.JobStatusRunning {
		return domain.ErrInvalidJob
	}

	//if job type is changed update that
	if existingJob.Schedule != job.Schedule {
		job.NextRunTime = job.Schedule.NextRunTime(time.Now())
		if job.NextRunTime.IsZero() && job.Status == domain.JobStatusPending {
			return domain.ErrInvalidJob
		}
	} else {
		job.NextRunTime = existingJob.NextRunTime
	}

	s.executionQueue.Remove(job.ID)

	return s.jobRepository.Update(job)
}

func (s *schedulerService) DeleteJob(ctx context.Context, id string) error {
	err := s.jobRepository.RemoveJob(id)
	if err != nil {
		return err
	}
	s.executionQueue.Remove(id)
	return nil
}

func (s *schedulerService) CancelJob(ctx context.Context, id string) error {
	job, err := s.jobRepository.GetByID(id)
	if err != nil {
		return err
	}
	if job == nil {
		return domain.ErrJobNotFound
	}
	if job.Status == domain.JobStatusRunning {
		return domain.ErrInvalidJob
	}
	job.Status = domain.JobStatusCanceled
	s.executionQueue.Remove(id)
	return s.jobRepository.Update(job)
}

func (s *schedulerService) GetJobsReadyForExecution(ctx context.Context, from time.Time) ([]*domain.Job, error) {
	return s.jobRepository.GetJobsReadyForExecution(from)
}

func (s *schedulerService) ScheduleJobs() {
	log.Println("Scheduler service started.")
	s.wg.Add(1)
	defer s.wg.Done()
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(s.schedulerInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				now := time.Now()
				jobs, err := s.jobRepository.GetJobsReadyForExecution(now)
				if err != nil {
					continue
				}
				for _, job := range jobs {
					if job.Status != domain.JobStatusPending {
						continue
					}
					s.executionQueue.Enqueue(job)
				}
			case <-s.stopChan:
				return
			}
		}
	}()
}

func (s *schedulerService) StopSchedulingJobs() {
	close(s.stopChan)
	s.wg.Wait()
	log.Println("Scheduler service stopped.")
}
