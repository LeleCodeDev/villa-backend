package scheduler

import (
	"context"
	"log"
	"sync"
	"time"
)

type taskStatus int

const (
	StatusNew taskStatus = iota
	StatusStarted
	StatusRunning
)

type Task struct {
	ID        string
	Interval  time.Duration
	Status    taskStatus
	Cancel    context.CancelFunc
	Ticker    *time.Ticker
	StartTime time.Time
	LastRun   *time.Time
	Fn        func(ctx context.Context) error
	Mtx       sync.Mutex
}

func (t *Task) run(ctx context.Context) {
	t.Mtx.Lock()
	t.Status = StatusRunning
	t.Mtx.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Printf("Task panicked: %v", r)
		}
	}()

	err := t.Fn(ctx)
	if err != nil {
		log.Printf("Task error: %v", err)
	}

	now := time.Now()
	t.Mtx.Lock()
	t.LastRun = &now
	t.Status = StatusStarted
	t.Mtx.Unlock()
}

func (t *Task) Start() {
	t.Mtx.Lock()
	if t.Status >= StatusStarted {
		t.Mtx.Unlock()
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	t.Cancel = cancel
	t.Ticker = time.NewTicker(t.Interval)
	t.Status = StatusStarted
	t.Mtx.Unlock()

	go func() {
		for {
			select {
			case <-ctx.Done():
				t.Ticker.Stop()
				t.Mtx.Lock()
				t.Status = StatusNew
				t.Mtx.Unlock()
				return
			case <-t.Ticker.C:
				t.run(ctx)
			}
		}
	}()
}

func (t *Task) Stop() {
	t.Mtx.Lock()
	defer t.Mtx.Unlock()

	if t.Cancel != nil {
		t.Cancel()
	}
	if t.Ticker != nil {
		t.Ticker.Stop()
	}

	t.Status = StatusNew
}

func (t *Task) RunNow() {
	go t.run(context.Background())
}
