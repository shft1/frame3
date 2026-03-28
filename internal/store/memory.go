package store

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Item struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type MemoryStore struct {
	mu      sync.RWMutex
	seq     uint64
	byID    map[string]Item
	ordered []string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		byID: make(map[string]Item),
	}
}

func (s *MemoryStore) List() []Item {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Item, 0, len(s.ordered))
	for _, id := range s.ordered {
		result = append(result, s.byID[id])
	}
	return result
}

func (s *MemoryStore) Get(id string) (Item, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.byID[id]
	return item, ok
}

func (s *MemoryStore) Create(name string, price float64) Item {
	id := fmt.Sprintf("item-%d", atomic.AddUint64(&s.seq, 1))
	item := Item{
		ID:    id,
		Name:  name,
		Price: price,
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.byID[id] = item
	s.ordered = append(s.ordered, id)
	return item
}
