# Contributing

Thanks for your interest in Go Chat History Manager.

## Setup

- Go 1.20 or newer
- Clone the repo and run `go test ./history/... -v`

## Process

- Open an issue first for storage backend, truncation, or API shape changes.
- Every behaviour change needs tests, including system prompt position, zero and negative maxHistory, unknown sessions, and concurrent appends.
- Keep the naming honest: never describe the in-memory store as Redis or persistent unless a real Redis backend lands with tests.
- Standard library only unless a dependency, such as a Redis client, is clearly justified and optional.
- One focused change per pull request, with test output in the description.
