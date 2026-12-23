package emsp

import (
	"sync"

	"example.com/ocpi-poc/internal/models"
)

// RuntimeState safely shares registration results between the startup
// registration goroutine and the Echo request handlers.
type RuntimeState struct {
	mu    sync.RWMutex
	value models.EMSPKnownEndpoints
}

func NewRuntimeState(initial models.EMSPKnownEndpoints) *RuntimeState {
	return &RuntimeState{value: initial}
}

func (s *RuntimeState) Get() models.EMSPKnownEndpoints {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.value
}

func (s *RuntimeState) Set(value models.EMSPKnownEndpoints) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.value = value
}
