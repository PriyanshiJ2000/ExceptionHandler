package service

import (
	"container/heap"
	"context"
	"log"
	"notificationService/domain"
	"sync"
	"time"
)

type SchedulerService interface {
	Start(ctx context.Context)
	Schedule(ctx context.Context, notification *domain.Notification)
	Stop(ctx context.Context)
}

type schedulerService struct {
	heap           scheduledHeap
	mu             *sync.RWMutex
	onReady        func(ctx context.Context, notification *domain.Notification) error
	tickerInterval time.Duration
	wg             *sync.WaitGroup
	stopChan       chan struct{}
}

type ScheduledItem struct {
	Notification *domain.Notification
	index        int
}

type scheduledHeap []*ScheduledItem

func (s scheduledHeap) Len() int {
	return len(s)
}

func (s scheduledHeap) Less(i, j int) bool {
	return s[i].Notification.ScheduledAt.Before(*s[j].Notification.ScheduledAt)
}

func (s scheduledHeap) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
	s[i].index, s[j].index = j, i
}

func (s *scheduledHeap) Push(x interface{}) {
	item := x.(*ScheduledItem)
	item.index = len(*s)
	*s = append(*s, item)
}

func (s *scheduledHeap) Pop() interface{} {
	old := *s
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*s = old[0 : n-1]
	return item
}

func NewSchedulerService(onReady func(ctx context.Context, notification *domain.Notification) error, tickerInterval time.Duration) SchedulerService {
	if onReady == nil {
		onReady = func(ctx context.Context, notification *domain.Notification) error {
			return nil
		}
	}
	if tickerInterval <= 0 {
		tickerInterval = time.Second * 10
	}
	s := &schedulerService{
		heap:           make(scheduledHeap, 0),
		mu:             &sync.RWMutex{},
		onReady:        onReady,
		tickerInterval: tickerInterval,
		wg:             &sync.WaitGroup{},
		stopChan:       make(chan struct{}),
	}
	heap.Init(&s.heap)
	return s
}

func (s *schedulerService) Start(ctx context.Context) {
	s.wg.Add(1)
	defer s.wg.Done()
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(s.tickerInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				s.mu.Lock()
				now := time.Now()
				for s.heap.Len() > 0 {
					item := s.heap[0]
					if item.Notification.ScheduledAt.After(now) {
						break
					}
					heap.Pop(&s.heap)
					s.onReady(ctx, item.Notification)
				}
				s.mu.Unlock()
			case <-ctx.Done():
				return
			case <-s.stopChan:
				return
			}
		}
	}()
	log.Println("Scheduler service started")
}

func (s *schedulerService) Stop(ctx context.Context) {
	close(s.stopChan)
	s.wg.Wait()
	log.Println("Scheduler service stopped")
}

func (s *schedulerService) Schedule(ctx context.Context, notification *domain.Notification) {
	if notification.ScheduledAt == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	heap.Push(&s.heap, &ScheduledItem{Notification: notification})
}
