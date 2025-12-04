package service

import (
	"context"
	"errors"
	"log"
	"notificationService/domain"
	"sync"
)

type WorkerPoolService interface {
	Start(ctx context.Context, processor JobProcessor)
	Enqueue(ctx context.Context, job *Job) error
	Stop(ctx context.Context)
}

type JobProcessor func(ctx context.Context, job *Job) error

type Job struct {
	Notification *domain.Notification
	DeliveryLog  *domain.NotificationDeliveryLog
	Channel      domain.ChannelType
}
type workerPoolService struct {
	config      *domain.NotificationConfig
	highQueue   chan *Job
	mediumQueue chan *Job
	lowQueue    chan *Job
	wg          sync.WaitGroup
	stopped     bool
	stopChan    chan struct{}
	mu          *sync.RWMutex
}

func NewWorkerPoolService(config *domain.NotificationConfig) WorkerPoolService {
	return &workerPoolService{
		config:      config,
		highQueue:   make(chan *Job, config.QueueSize[domain.PriorityHigh]),
		mediumQueue: make(chan *Job, config.QueueSize[domain.PriorityMedium]),
		lowQueue:    make(chan *Job, config.QueueSize[domain.PriorityLow]),
		mu:          &sync.RWMutex{},
		stopChan:    make(chan struct{}),
	}
}

func (s *workerPoolService) Enqueue(ctx context.Context, job *Job) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.stopped {
		return errors.New("worker pool is stopped")
	}

	// Use non-blocking send with select to avoid race condition
	switch job.Notification.Priority {
	case domain.PriorityHigh:
		select {
		case s.highQueue <- job:
			return nil
		default:
			return errors.New("high priority queue is full")
		}
	case domain.PriorityMedium:
		select {
		case s.mediumQueue <- job:
			return nil
		default:
			return errors.New("medium priority queue is full")
		}
	case domain.PriorityLow:
		select {
		case s.lowQueue <- job:
			return nil
		default:
			return errors.New("low priority queue is full")
		}
	default:
		// Default to medium priority if not specified
		select {
		case s.mediumQueue <- job:
			return nil
		default:
			return errors.New("medium priority queue is full")
		}
	}
}

func (s *workerPoolService) Start(ctx context.Context, processor JobProcessor) {
	for i := 0; i < s.config.WorkerPoolSize; i++ {
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-s.highQueue:
					if !ok {
						return
					}
					processor(ctx, job)
				default:
					select {
					case <-ctx.Done():
						return
					case job, ok := <-s.highQueue:
						if !ok {
							return
						}
						processor(ctx, job)
					case job, ok := <-s.mediumQueue:
						if !ok {
							return
						}
						processor(ctx, job)
					default:
						select {
						case <-ctx.Done():
							return
						case job, ok := <-s.highQueue:
							if !ok {
								return
							}
							processor(ctx, job)
						case job, ok := <-s.mediumQueue:
							if !ok {
								return
							}
							processor(ctx, job)
						case job, ok := <-s.lowQueue:
							if !ok {
								return
							}
							processor(ctx, job)
						}
					}
				}
			}
		}()
	}
}

func (s *workerPoolService) Stop(ctx context.Context) {
	// First mark as stopped to prevent new enqueues
	s.mu.Lock()
	s.stopped = true
	s.mu.Unlock()

	// Close channels to signal workers to exit
	close(s.highQueue)
	close(s.mediumQueue)
	close(s.lowQueue)

	// Wait for all workers to finish
	s.wg.Wait()
	log.Println("Worker pool stopped")
}
