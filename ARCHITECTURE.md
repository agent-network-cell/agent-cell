# Architecture

Current: CLI -> identity store -> local HTTP diagnostics. The service is loopback-only; it is deliberately not A2A.

Planned boundaries: identity, discovery, peer store, policy, A2A adapter, task runtime, skills, cognition, evolution. Keep network/lifecycle deterministic; LLM is optional. Persist task ownership and state in SQLite when the A2A runtime lands. Use a single executable per target OS/architecture. Avoid external services and dependencies until necessary.

Decisions: Go standard library bootstrap (Go 1.23 available locally); choose a supported Go version and pin SDK + dependencies during A2A integration. No mDNS custom protocol and no unauthenticated remote execution. Keep protocol specification independent of implementation language.
