package server

import (
	"context"
	"sync"
	"time"
)

type jobHandle struct {
	cancel context.CancelFunc
}

type jobManager struct {
	mu      sync.Mutex
	active  map[string]*jobHandle
	sem     chan struct{}
	timeout time.Duration
}

func newJobManager(timeout time.Duration) *jobManager {
	return &jobManager{
		active:  make(map[string]*jobHandle),
		sem:     make(chan struct{}, 1), // at most one bake at a time
		timeout: timeout,
	}
}

// begin cancels a previous job with the same id, then acquires the global
// single-job slot. The returned function must always be called.
func (j *jobManager) begin(parent context.Context, id string) (context.Context, func(), error) {
	j.mu.Lock()
	if prev := j.active[id]; prev != nil {
		prev.cancel()
	}
	j.mu.Unlock()

	select {
	case j.sem <- struct{}{}:
	case <-parent.Done():
		return nil, nil, parent.Err()
	}

	ctx, cancel := context.WithTimeout(parent, j.timeout)
	handle := &jobHandle{cancel: cancel}
	j.mu.Lock()
	j.active[id] = handle
	j.mu.Unlock()

	return ctx, func() {
		cancel()
		j.mu.Lock()
		if j.active[id] == handle {
			delete(j.active, id)
		}
		j.mu.Unlock()
		<-j.sem
	}, nil
}
