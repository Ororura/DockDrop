package share

import (
	"context"
	"sync"

	"share-qr/internal/domain"
)

type MemoryStore struct {
	mu    sync.RWMutex
	items map[string]domain.Share
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		items: make(map[string]domain.Share),
	}
}

func (s *MemoryStore) Save(ctx context.Context, share domain.Share) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.items[share.Token]; exists {
		return domain.ErrConflict
	}
	s.items[share.Token] = share
	return nil
}

func (s *MemoryStore) Get(ctx context.Context, token string) (domain.Share, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	share, ok := s.items[token]
	if !ok {
		return domain.Share{}, domain.ErrNotFound
	}
	return share, nil
}

func (s *MemoryStore) Delete(ctx context.Context, token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.items, token)
	return nil
}
