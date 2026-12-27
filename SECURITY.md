# Security Policy

Supported version: v0.1.0, the initial public release.

Chat history is sensitive data. This package stores it in process memory with no encryption, no expiry, and no ownership check: anyone who can present a session ID through your application can read that history, so session IDs must be unguessable and bound to authenticated users in your own layer. Never log full histories or commit real conversation data in issues or tests. Report security concerns privately through https://muhammadrauf.com/ai-solutions/ with a minimal reproduction and no real user messages.
