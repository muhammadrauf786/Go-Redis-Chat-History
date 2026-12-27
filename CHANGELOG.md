# Changelog

## [0.1.0] - 2026-12-27

Initial public release, published 2026-12-27.

Repository created: 2026-08-02. First commit committer date: 2026-04-13, which predates repository creation and is labelled here for honesty, not as the release date.

### Added

- In-memory Go chat history manager: session map, Append and Get with copy-on-read, sliding window truncation, system prompt pinning at index zero
- Three tests covering append and get, truncation with system prompt, and concurrent appends, read in the 2026-12-27 check, not run because Go was unavailable there
- Professional README and community files, with verified limitations including no Redis despite the name, no expiry or deletion, constructor comment and code disagreement on maxHistory, unvalidated zero and negative maximum values, and message-count rather than token-based trimming
