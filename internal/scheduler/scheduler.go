// Package scheduler
package scheduler

import "sync"

type Scheduler struct {
	Tasks map[string]*Task
	Mtx   sync.Mutex
}

func NewScheduler() *Scheduler {
	return &Scheduler{Tasks: make(map[string]*Task)}
}

func (s *Scheduler) AddTask(t *Task) {
	s.Mtx.Lock()
	defer s.Mtx.Unlock()
	s.Tasks[t.ID] = t
	t.Start()
}

func (s *Scheduler) StopTask(id string) {
	s.Mtx.Lock()
	defer s.Mtx.Unlock()
	if t, ok := s.Tasks[id]; ok {
		t.Stop()
		delete(s.Tasks, id)
	}
}

func (s *Scheduler) ListTasks() []*Task {
	s.Mtx.Lock()
	defer s.Mtx.Unlock()

	tasks := []*Task{}
	for _, t := range s.Tasks {
		tasks = append(tasks, t)
	}

	return tasks
}

func (s *Scheduler) StopAllTasks() {
	s.Mtx.Lock()
	defer s.Mtx.Unlock()

	for id, t := range s.Tasks {
		t.Stop()
		delete(s.Tasks, id)
	}
}
