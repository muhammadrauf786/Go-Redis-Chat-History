package history

import (
	"sync"
)

// Message represents a single chat turn.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Manager handles in-memory chat history for sessions.
type Manager struct {
	store      map[string][]Message
	maxHistory int
	mu         sync.RWMutex
}

// NewManager creates a new chat history manager.
// maxHistory defines the maximum number of messages to keep, excluding the system prompt.
func NewManager(maxHistory int) *Manager {
	return &Manager{
		store:      make(map[string][]Message),
		maxHistory: maxHistory,
	}
}

// Append adds a new message to a session's history.
func (m *Manager) Append(sessionID string, msg Message) {
	m.mu.Lock()
	defer m.mu.Unlock()

	history, exists := m.store[sessionID]
	if !exists {
		history = []Message{}
	}

	history = append(history, msg)
	m.store[sessionID] = m.truncate(history)
}

// Get retrieves the full history for a session.
func (m *Manager) Get(sessionID string) []Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	history, exists := m.store[sessionID]
	if !exists {
		return []Message{}
	}

	// Return a copy to prevent external modification
	copied := make([]Message, len(history))
	copy(copied, history)
	return copied
}

// truncate removes oldest messages if maxHistory is exceeded, preserving the system prompt if present.
func (m *Manager) truncate(history []Message) []Message {
	if len(history) <= m.maxHistory {
		return history
	}

	hasSystem := len(history) > 0 && history[0].Role == "system"

	if hasSystem {
		// If it has a system prompt, keep it (index 0) and slice from the end
		// We want to keep 1 (system) + (maxHistory - 1) messages
		if m.maxHistory <= 1 {
			return []Message{history[0]}
		}
		
		allowedRecent := m.maxHistory - 1
		truncated := make([]Message, 0, m.maxHistory)
		truncated = append(truncated, history[0])
		
		startIndex := len(history) - allowedRecent
		truncated = append(truncated, history[startIndex:]...)
		return truncated
	}

	// No system prompt, just keep the last maxHistory items
	return history[len(history)-m.maxHistory:]
}
