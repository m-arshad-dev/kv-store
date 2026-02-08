package store

import (
	"sync"
	"time"
)

type Item struct {
	Value     string
	ExpiresAt time.Time
}

type Store struct {
	mu    sync.RWMutex
	Items map[string]Item
}

func NewStore() *Store {

	store := &Store{
		Items: make(map[string]Item),
	}

	// go s.cleanUpExpireKeys()
	return store
}

func (s *Store) Set(key, value string, ttlSeconds int) {

	s.mu.Lock()
	defer s.mu.Unlock()

	item := &Item{
		Value: value,
	}

	if ttlSeconds > 0 {
		item.ExpiresAt = time.Now().Add(time.Duration(ttlSeconds) * time.Second)
	}

	s.Items[key] = *item

}

func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()

	item, ok := s.Items[key]
	s.mu.RUnlock()

	if !ok {
		return "", false
	}

	if !item.ExpiresAt.IsZero() && time.Now().After(item.ExpiresAt) {
		s.mu.Lock()
		delete(s.Items, key)
		s.mu.Unlock()
		return "", false
	}
	return item.Value, true
}

func (s *Store) Delete(key string) {
	s.mu.Lock()
	delete(s.Items, key)
	s.mu.Unlock()
}

func (s *Store) cleanupExpiredKeys() {
	ticker := time.NewTicker(1 * time.Second)
	for range ticker.C {
		now := time.Now()
		s.mu.Lock()
		for k, item := range s.Items {
			if !item.ExpiresAt.IsZero() && now.After(item.ExpiresAt) {
				delete(s.Items, k)
			}
		}
		s.mu.Unlock()
	}
}
