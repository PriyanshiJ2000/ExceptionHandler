package service

import (
	"container/heap"
	"jobScheduler/domain"
	"sync"
)

type ExecutionQueue struct {
	mu   *sync.RWMutex
	item *jobHeap
}

type jobHeap []*domain.Job

func (h jobHeap) Len() int { return len(h) }
func (h jobHeap) Less(i, j int) bool {
	if h[i].Priority == h[j].Priority {
		return h[i].NextRunTime.Before(h[j].NextRunTime)
	}
	return h[i].Priority > h[j].Priority
}
func (h jobHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *jobHeap) Push(x interface{}) {
	*h = append(*h, x.(*domain.Job))
}

func (h *jobHeap) Pop() interface{} {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[0 : n-1]
	return item
}

func NewExecutionQueue() *ExecutionQueue {
	return &ExecutionQueue{
		mu:   &sync.RWMutex{},
		item: &jobHeap{},
	}
}

func (eq *ExecutionQueue) Enqueue(job *domain.Job) {
	eq.mu.Lock()
	defer eq.mu.Unlock()
	heap.Push(eq.item, job)
}

func (eq *ExecutionQueue) Dequeue() *domain.Job {
	eq.mu.Lock()
	defer eq.mu.Unlock()
	if eq.item.Len() == 0 {
		return nil
	}
	return heap.Pop(eq.item).(*domain.Job)
}

func (eq *ExecutionQueue) Peek() *domain.Job {
	eq.mu.RLock()
	defer eq.mu.RUnlock()
	if eq.item.Len() == 0 {
		return nil
	}
	return (*eq.item)[0]
}

func (eq *ExecutionQueue) IsEmpty() bool {
	eq.mu.RLock()
	defer eq.mu.RUnlock()
	return eq.item.Len() == 0
}

func (eq *ExecutionQueue) Size() int {
	eq.mu.RLock()
	defer eq.mu.RUnlock()
	return eq.item.Len()
}

func (eq *ExecutionQueue) Remove(jobID string) bool {
	eq.mu.Lock()
	defer eq.mu.Unlock()
	for i, job := range *eq.item {
		if job.ID == jobID {
			heap.Remove(eq.item, i)
			return true
		}
	}
	return false
}
