package history

import (
	"sync"
	"testing"
)

func TestManager_AppendAndGet(t *testing.T) {
	m := NewManager(10)
	sessionID := "session_1"

	m.Append(sessionID, Message{Role: "user", Content: "Hello"})
	history := m.Get(sessionID)

	if len(history) != 1 {
		t.Fatalf("Expected 1 message, got %d", len(history))
	}
	if history[0].Content != "Hello" {
		t.Errorf("Expected 'Hello', got '%s'", history[0].Content)
	}
}

func TestManager_TruncationWithSystem(t *testing.T) {
	// Max history is 3 messages
	m := NewManager(3)
	sessionID := "test_trunc"

	m.Append(sessionID, Message{Role: "system", Content: "You are an AI"})
	m.Append(sessionID, Message{Role: "user", Content: "Msg 1"})
	m.Append(sessionID, Message{Role: "assistant", Content: "Reply 1"})
	
	// Should truncate now
	m.Append(sessionID, Message{Role: "user", Content: "Msg 2"})

	history := m.Get(sessionID)

	if len(history) != 3 {
		t.Fatalf("Expected history length 3, got %d", len(history))
	}

	// Index 0 must be system
	if history[0].Role != "system" {
		t.Errorf("System prompt lost! Got: %v", history[0])
	}
	// Last messages should be Reply 1 and Msg 2
	if history[1].Content != "Reply 1" || history[2].Content != "Msg 2" {
		t.Errorf("Incorrect truncation. Got: %v", history)
	}
}

func TestManager_Concurrency(t *testing.T) {
	m := NewManager(100)
	sessionID := "concurrent_test"
	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			m.Append(sessionID, Message{Role: "user", Content: "Msg"})
		}(i)
	}

	wg.Wait()
	
	history := m.Get(sessionID)
	if len(history) != 50 {
		t.Errorf("Expected 50 messages, got %d", len(history))
	}
}
