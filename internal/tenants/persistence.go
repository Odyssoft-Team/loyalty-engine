package tenants

import "sync"

type Repository interface {
	List() []Tenant
	Create(t Tenant) Tenant
}

type inMemoryRepo struct {
	mu   sync.RWMutex
	data map[string]Tenant
}

func NewInMemoryRepository() Repository {
	return &inMemoryRepo{
		data: make(map[string]Tenant),
	}
}

func (r *inMemoryRepo) List() []Tenant {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]Tenant, 0, len(r.data))
	for _, t := range r.data {
		result = append(result, t)
	}
	return result
}

func (r *inMemoryRepo) Create(t Tenant) Tenant {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.data[t.ID] = t
	return t
}
