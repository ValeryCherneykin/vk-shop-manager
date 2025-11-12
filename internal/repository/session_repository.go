package repository

import (
	"sync"

	"github.com/ValeryCherneykin/vk-shop-manager/internal/domain"
)

// SessionRepository defines the interface for session storage
type SessionRepository interface {
	// Get retrieves a session by user ID
	Get(userID int) (*domain.Session, error)

	// Save saves or updates a session
	Save(session *domain.Session) error

	// Delete removes a session
	Delete(userID int) error

	// Exists checks if a session exists
	Exists(userID int) bool

	// UpdateState updates the session state
	UpdateState(userID int, state domain.State) error
}

// InMemorySessionRepository implements SessionRepository using in-memory storage
type InMemorySessionRepository struct {
	sessions map[int]*domain.Session
	mu       sync.RWMutex
}

// NewInMemorySessionRepository creates a new in-memory session repository
func NewInMemorySessionRepository() *InMemorySessionRepository {
	return &InMemorySessionRepository{
		sessions: make(map[int]*domain.Session),
	}
}

// Get retrieves a session by user ID
func (r *InMemorySessionRepository) Get(userID int) (*domain.Session, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	session, exists := r.sessions[userID]
	if !exists {
		// Create new session if not exists
		return domain.NewSession(userID), nil
	}

	return session, nil
}

// Save saves or updates a session
func (r *InMemorySessionRepository) Save(session *domain.Session) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.sessions[session.UserID] = session
	return nil
}

// Delete removes a session
func (r *InMemorySessionRepository) Delete(userID int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.sessions, userID)
	return nil
}

// Exists checks if a session exists
func (r *InMemorySessionRepository) Exists(userID int) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.sessions[userID]
	return exists
}

// UpdateState updates the session state
func (r *InMemorySessionRepository) UpdateState(userID int, state domain.State) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	session, exists := r.sessions[userID]
	if !exists {
		session = domain.NewSession(userID)
		r.sessions[userID] = session
	}

	session.UpdateState(state)
	return nil
}
