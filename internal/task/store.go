package task

import (
	"context"
	"sync"
)

// Store persists tasks. It is implemented by Memory and is the seam a
// database-backed implementation would satisfy in place of the in-memory
// one, without any change to Service or the HTTP handlers.
type Store interface {
	Create(ctx context.Context, t Task) (Task, error)
	Get(ctx context.Context, id string) (Task, error)
	List(ctx context.Context) ([]Task, error)
	Update(ctx context.Context, t Task) (Task, error)
	Delete(ctx context.Context, id string) error
}

// Memory is a thread-safe, in-memory Store. It has no persistence beyond
// the process lifetime, which is appropriate for a reference/demo API but
// would be swapped for a database-backed Store in a production service.
type Memory struct {
	mu    sync.RWMutex
	tasks map[string]Task
}

// NewMemory returns an empty in-memory task store.
func NewMemory() *Memory {
	return &Memory{tasks: make(map[string]Task)}
}

func (m *Memory) Create(_ context.Context, t Task) (Task, error) {
	id, err := newID()
	if err != nil {
		return Task{}, err
	}
	t.ID = id

	m.mu.Lock()
	defer m.mu.Unlock()
	m.tasks[t.ID] = t
	return t, nil
}

func (m *Memory) Get(_ context.Context, id string) (Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	t, ok := m.tasks[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	return t, nil
}

func (m *Memory) List(_ context.Context) ([]Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tasks := make([]Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func (m *Memory) Update(_ context.Context, t Task) (Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.tasks[t.ID]; !ok {
		return Task{}, ErrNotFound
	}
	m.tasks[t.ID] = t
	return t, nil
}

func (m *Memory) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.tasks[id]; !ok {
		return ErrNotFound
	}
	delete(m.tasks, id)
	return nil
}
