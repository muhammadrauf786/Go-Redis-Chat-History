# Go Custom Chat History Manager

![License](https://img.shields.io/badge/license-MIT-blue.svg)

This repository implements a concurrency-safe Chat History Manager in Go. When building a custom LLM gateway or wrapper, managing stateful session context is critical. This package acts as an in-memory data store (a mock for Redis) to save chat histories and automatically truncate context windows while protecting the system prompt.

> **White-Hat Educational Disclaimer:** This tool is for educational purposes. All code is ethical and explicitly compliant with GitHub's Terms of Service and Community Guidelines.

## Features
- **Session Management:** Stores and retrieves messages by unique `session_id`.
- **Auto-Truncation:** Enforces a rolling window of history (e.g., last 10 messages) to avoid token limit exhaustion.
- **System Prompt Pinning:** Guarantees that if a `system` prompt is at index 0, it is never deleted during auto-truncation.
- **Concurrency Safe:** Built with `sync.RWMutex` to prevent race conditions during high concurrent traffic to the same session.

## Setup & Testing
Requires Go 1.20+.

```bash
# Run unit and concurrency tests
go test ./history/... -v
```

## License
MIT License. See the `LICENSE` file for details.
