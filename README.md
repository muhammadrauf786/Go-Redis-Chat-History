# Go Chat History Manager: In-Memory LLM Session Context with Sliding Window

A small Go package that stores chat messages per session ID in an in-memory map, truncates history to a maximum message count, and pins a system prompt at index zero so it survives truncation. Despite the repository name, there is no Redis client or persistence: this is a single-process mock of a Redis session store, useful for learning and prototyping.

Full write-up: https://muhammadrauf.com/go-chat-history-manager-llm-session-context/

## Features

- Session management: messages stored by session ID as role and content pairs with JSON tags
- Sliding window truncation: oldest messages dropped once the maximum count is exceeded
- System prompt pinning: a system message at index zero is kept, with the most recent messages filling the rest of the window
- Concurrency safe: one sync.RWMutex guards the map, Get returns a copy so callers cannot mutate stored history
- Unknown sessions return an empty slice with no error
- Zero external dependencies, Go 1.20

## Installation

```bash
git clone https://github.com/muhammadrauf786/Go-Redis-Chat-History.git
cd Go-Redis-Chat-History
go test ./history/... -v
```

The module path in go.mod is the local name chat_history_manager, so the package is not go-gettable as published. Use it inside this module or copy the history package into your project.

## Usage

```go
package main

import (
    "fmt"

    "chat_history_manager/history"
)

func main() {
    manager := history.NewManager(10)
    sessionID := "session_1"

    manager.Append(sessionID, history.Message{Role: "system", Content: "You are a helpful assistant."})
    manager.Append(sessionID, history.Message{Role: "user", Content: "Hello"})
    manager.Append(sessionID, history.Message{Role: "assistant", Content: "Hi, how can I help?"})

    for _, msg := range manager.Get(sessionID) {
        fmt.Printf("%s: %s\n", msg.Role, msg.Content)
    }
}
```

Note: the maximum counts the system prompt. NewManager(10) with a system prompt keeps the system prompt plus nine recent messages, even though the constructor comment says excluding the system prompt. The code and tests follow the including behaviour.

## Testing

```bash
go test ./history/... -v
```

Three tests cover append and get, truncation with a system prompt at maximum 3, and fifty concurrent appends to one session. They were read, not run, in the 2026-12-27 check because Go was unavailable in that environment.

## Limitations

- No Redis despite the name: in-memory only, restart loses all history, separate instances do not share sessions
- No expiry, deletion, or eviction: every session ID stays in the map for the life of the process, unbounded memory growth
- maxHistory is not validated: zero empties non-system history, a negative value panics without a system prompt
- Pinning only applies to exact lowercase system at index zero, later system messages are not protected
- Truncation counts messages, not tokens, and can split a user question from its assistant reply
- No validation of session ID, role, or content size, and no ownership check on session IDs
- One global mutex for all sessions, correct but a contention point under heavy concurrent traffic
- No timestamps, message IDs, summarisation, or history search

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Constructor validation for maxHistory and a real Redis-backed store behind the same Append and Get shape are clean first contributions.

## License

MIT License. See the `LICENSE` file for details. Copyright holder Shahzad Sial as stated in that file.

Maintainer: Muhammad Rauf. Related LLM and AI automation work: https://muhammadrauf.com/ai-solutions/
