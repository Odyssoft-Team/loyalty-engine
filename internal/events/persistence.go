package events

import "sync"

type Repository interface {
	List() []Event
	Create(e Event) Event
}

type inMemoryRepo struct {
	mu   sync.RWMutex
	data []Event
}

func NewInMemoryRepository() Repository {
	return &inMemoryRepo{
		data: make([]Event, 0),
	}
}

func (r *inMemoryRepo) List() []Event {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]Event, len(r.data))
	copy(out, r.data)
	return out
}

func (r *inMemoryRepo) Create(e Event) Event {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.data = append(r.data, e)
	return e
}
