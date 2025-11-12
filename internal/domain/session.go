package domain

import "time"

// Session represents a user session with conversation state
type Session struct {
	UserID    int       // VK peer ID or Telegram user ID
	State     State     // Current conversation state
	Data      Data      // Additional session data
	CreatedAt time.Time // Session creation time
	UpdatedAt time.Time // Last update time
}

// Data stores additional session information
type Data struct {
	SelectedItem *Item             // Currently selected item
	Metadata     map[string]string // Additional metadata
}

// Item represents a selected product/item
type Item struct {
	Title string // Item title/name
	Price string // Item price
	ID    string // Item ID (if applicable)
}

// NewSession creates a new session with initial state
func NewSession(userID int) *Session {
	now := time.Now()
	return &Session{
		UserID:    userID,
		State:     StateWaitingForGreet,
		Data:      Data{Metadata: make(map[string]string)},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// UpdateState updates the session state and timestamp
func (s *Session) UpdateState(newState State) {
	s.State = newState
	s.UpdatedAt = time.Now()
}

// SetSelectedItem sets the selected item
func (s *Session) SetSelectedItem(item *Item) {
	s.Data.SelectedItem = item
	s.UpdatedAt = time.Now()
}

// GetSelectedItem returns the selected item
func (s *Session) GetSelectedItem() *Item {
	return s.Data.SelectedItem
}

// SetMetadata sets metadata value
func (s *Session) SetMetadata(key, value string) {
	if s.Data.Metadata == nil {
		s.Data.Metadata = make(map[string]string)
	}
	s.Data.Metadata[key] = value
	s.UpdatedAt = time.Now()
}

// GetMetadata retrieves metadata value
func (s *Session) GetMetadata(key string) (string, bool) {
	val, ok := s.Data.Metadata[key]
	return val, ok
}
