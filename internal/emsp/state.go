package emsp

import (
	"sync"

	"example.com/ocpi-poc/internal/models"
)

// below struct safely sharing registration results between the startup registration goroutine and echo request handlers
type RuntimeState struct {
	mu    sync.RWMutex
	value models.EMSPKnownEndpoints
}

// creating synchronized runtime view of discovered cpo endpoints
func NewRuntimeState(initial models.EMSPKnownEndpoints) *RuntimeState {
	return &RuntimeState{value: initial}
}

// Get gives value copy of the current registration metadata. Callers should treat any nested slices in the copied Credentials object as readonly
func (s *RuntimeState) Get() models.EMSPKnownEndpoints {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.value
}

// setting atomically publises registration data to request handlers
func (s *RuntimeState) Set(value models.EMSPKnownEndpoints) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.value = value
}
