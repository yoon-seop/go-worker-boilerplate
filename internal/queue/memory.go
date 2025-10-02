package queue

import (
	"context"
	"errors"
	"sync"
)

type MemoryQueue struct {
	mu   sync.Mutex
	cond *sync.Cond
	q    []Job
	stop bool
}

func NewMemoryQueue() *MemoryQueue {
	m := &MemoryQueue{}
	m.cond = sync.NewCond(&m.mu)
	return m
}

func (m *MemoryQueue) Enqueue(_ context.Context, j Job) {
	m.mu.Lock()
	m.q = append(m.q, j)
	m.mu.Unlock()
	m.cond.Broadcast()
}

func (m *MemoryQueue) Receive(ctx context.Context) (Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for len(m.q) == 0 && !m.stop {
		done := make(chan struct{})
		go func() { m.cond.Wait(); close(done) }()
		select {
		case <-ctx.Done():
			return Job{}, ctx.Err()
		case <-done:
		}
	}
	if m.stop {
		return Job{}, errors.New("stopped")
	}
	j := m.q[0]
	m.q = m.q[1:]
	j.Attempts++
	return j, nil
}

func (m *MemoryQueue) Ack(_ context.Context, _ Job) error {
	return nil
}

func (m *MemoryQueue) Nack(_ context.Context, _ Job, _ bool) error {
	return nil
}

func (m *MemoryQueue) Close(_ context.Context) error {
	m.mu.Lock()
	m.stop = true
	m.mu.Unlock()
	m.cond.Broadcast()
	return nil
}
