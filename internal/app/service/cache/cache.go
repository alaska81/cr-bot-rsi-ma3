package cache

import (
	"sync"
	"time"
)

const defaultExpiration = 30 * time.Second

type Data[T any] struct {
	data   T
	expire time.Time
}

type Storage[T any] struct {
	cache map[string]Data[T]
	mu    sync.Mutex
}

func New[T any]() *Storage[T] {
	return &Storage[T]{
		cache: make(map[string]Data[T]),
		mu:    sync.Mutex{},
	}
}

func (s *Storage[T]) Set(key string, value T) {
	s.mu.Lock()
	s.cache[key] = Data[T]{
		data:   value,
		expire: time.Now().Add(defaultExpiration),
	}
	s.mu.Unlock()
}

func (s *Storage[T]) Get(key string) (T, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cache := s.cache[key]
	if cache.expire.Before(time.Now()) {
		delete(s.cache, key)
		return cache.data, false
	}

	return cache.data, true
}
