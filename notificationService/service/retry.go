package service

import (
	"container/heap"
	"context"
	"log"
	"math"
	"notificationService/domain"
	"sync"
	"time"
)

type RetryService interface {
	ShouldRetry(ctx context.Context, job *Job) bool
	CalculateBackoffDelay(ctx context.Context, job *Job) time.Duration
	Start(ctx context.Context)
	ScheduleRetry(ctx context.Context, job *Job)
	Stop(ctx context.Context)
}

type RetryItem struct {
	Job     *Job
	RetryAt time.Time
	index   int
}

type retryHeap []*RetryItem

func (h retryHeap) Len() int {
	return len(h)
}
func (h retryHeap) Less(i, j int) bool {
	return h[i].RetryAt.Before(h[j].RetryAt)
}
func (h retryHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index, h[j].index = j, i
}
func (h *retryHeap) Push(x interface{}) {
	item := x.(*RetryItem)
	item.index = len(*h)
	*h = append(*h, item)
}
func (h *retryHeap) Pop() interface{} {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*h = old[0 : n-1]
	return item
}

type retryService struct {
	config         *domain.RetryConfig
	heap           retryHeap
	onRetry        func(ctx context.Context, job *Job) error
	tickerInterval time.Duration
	mu             *sync.RWMutex
	wg             *sync.WaitGroup
	stopChan       chan struct{}
}

func NewRetryService(config *domain.RetryConfig, onRetry func(ctx context.Context, job *Job) error, tickerInterval time.Duration) RetryService {
	r := &retryService{
		config:         config,
		heap:           make(retryHeap, 0),
		mu:             &sync.RWMutex{},
		onRetry:        onRetry,
		tickerInterval: tickerInterval,
		wg:             &sync.WaitGroup{},
		stopChan:       make(chan struct{}),
	}
	heap.Init(&r.heap)
	return r
}

func (r *retryService) ShouldRetry(ctx context.Context, job *Job) bool {
	if r.config.MaxRetries == 0 {
		return false
	}
	return job.DeliveryLog.Attempt < r.config.MaxRetries
}

func (r *retryService) CalculateBackoffDelay(ctx context.Context, job *Job) time.Duration {
	if job.DeliveryLog.Attempt <= 0 {
		return r.config.BaseDelay
	}
	backOff := float64(r.config.BaseDelay) * math.Pow(r.config.BackoffFactor, float64(job.DeliveryLog.Attempt))
	delay := time.Duration(backOff)

	if delay > r.config.MaxDelay {
		return r.config.MaxDelay
	}
	return delay
}

func (r *retryService) Start(ctx context.Context) {
	r.wg.Add(1)
	defer r.wg.Done()
	go func() {
		defer r.wg.Done()
		ticker := time.NewTicker(r.tickerInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				r.mu.Lock()
				now := time.Now()
				for r.heap.Len() > 0 {
					item := r.heap[0]
					if item.RetryAt.After(now) {
						break
					}
					heap.Pop(&r.heap)
					r.onRetry(ctx, item.Job)
				}
				r.mu.Unlock()
			case <-ctx.Done():
				return
			case <-r.stopChan:
				return
			}
		}
	}()
	log.Println("Retry service started")
}

func (r *retryService) Stop(ctx context.Context) {
	close(r.stopChan)
	r.wg.Wait()
	log.Println("Retry service stopped")
}

func (r *retryService) ScheduleRetry(ctx context.Context, job *Job) {
	if !r.ShouldRetry(ctx, job) {
		return
	}
	retryAt := time.Now().Add(r.CalculateBackoffDelay(ctx, job))
	r.mu.Lock()
	defer r.mu.Unlock()
	heap.Push(&r.heap, &RetryItem{Job: job, RetryAt: retryAt})
}
