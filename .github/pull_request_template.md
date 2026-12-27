## What changed

## How tested

- [ ] `go test ./history/... -v` passes
- [ ] Edge cases considered: system prompt position, zero and negative maxHistory, unknown session, concurrent appends

## Checklist

- [ ] In-memory storage is never described as Redis or persistent without a real backend
- [ ] No real conversation data in code, tests, or examples
- [ ] Limitations stay honest in README
