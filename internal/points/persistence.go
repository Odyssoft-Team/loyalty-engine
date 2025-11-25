package points

import "sync"

type Repository interface {
	Get(tenantID, userID string) Balance
	Save(b Balance) Balance
}

type inMemoryRepo struct {
	mu   sync.RWMutex
	data map[string]Balance
}

func NewInMemoryRepository() Repository {
	return &inMemoryRepo{
		data: make(map[string]Balance),
	}
}

func makeKey(tenantID, userID string) string {
	return tenantID + "|" + userID
}

func (r *inMemoryRepo) Get(tenantID, userID string) Balance {
	r.mu.RLock()
	defer r.mu.RUnlock()

	key := makeKey(tenantID, userID)
	if b, ok := r.data[key]; ok {
		return b
	}

	return Balance{
		TenantID: tenantID,
		UserID:   userID,
		Points:   0,
	}
}

func (r *inMemoryRepo) Save(b Balance) Balance {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := makeKey(b.TenantID, b.UserID)
	r.data[key] = b
	return b
}
