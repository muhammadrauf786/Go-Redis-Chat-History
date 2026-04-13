# Product Requirements Document (PRD)

**Project Title:** Go Custom Chat History Manager
**Category:** Python & Go - Advanced AI & Custom Engines
**Target Audience:** Backend Engineers.

## 1. Executive Summary & Objective
LLMs are stateless. To build a conversational AI, the backend must maintain chat history. This project implements a custom Go Chat History Manager using an in-memory data store (mocking Redis for this implementation) to store, retrieve, and automatically truncate conversation histories for different session IDs.

## 2. Core Features & Capabilities
- **Session Management:** Stores messages tied to a unique `session_id`.
- **Append & Retrieve:** Add new messages (`user` or `assistant`) and fetch the full history.
- **Auto-Truncation:** Enforces a maximum token or message limit by sliding the context window (removing oldest messages while keeping the system prompt).
- **Concurrency Safe:** Safe for multiple concurrent requests writing to the same session.

## 3. Technical Specifications & Architecture
- **Language:** Go 1.20+
- **Key Packages:** `sync`, `time`, `testing`

### 3.1 Required Directory Structure
```text
Go_Redis_Chat_History/
├── Go_Redis_Chat_History_PRD.md
├── README.md
├── go.mod
├── .gitignore
├── LICENSE
├── history/
│   └── manager.go
└── history/
    └── manager_test.go
```

## 4. Organic Git & Anti-Bot Strategy
- **README Style:** Go Backend Data Management.
- **Commit Strategy:** 
  - `init Go chat history manager`
  - `add thread-safe append and retrieval logic`
  - `implement auto-truncation for max context window`

## 5. Security & Edge Cases
- **Non-existent Sessions:** Returns empty list without error.
- **Race Conditions:** `sync.RWMutex` used to prevent race conditions on shared state.
- **System Prompt Preservation:** Truncation must never delete the initial system prompt (index 0).
