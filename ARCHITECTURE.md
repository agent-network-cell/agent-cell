# Architecture

Current: CLI -> identity store -> local HTTP diagnostics. The service is loopback-only; it is deliberately not A2A.

Planned boundaries: identity, discovery, peer store, policy, A2A adapter, task runtime, skills, cognition, evolution. Keep network/lifecycle deterministic; LLM is optional. Persist task ownership and state in SQLite when the A2A runtime lands. Use a single executable per target OS/architecture. Avoid external services and dependencies until necessary.

Decisions: Go standard library bootstrap (Go 1.23 available locally); choose a supported Go version and pin SDK + dependencies during A2A integration. No mDNS custom protocol and no unauthenticated remote execution. Keep protocol specification independent of implementation language.

## Experimental A2A adapter
`internal/a2aapi` wraps the official v2.9.0 SDK. The same loopback listener serves diagnostics, Agent Card and JSON-RPC `/a2a`. Echo accepts one bounded text part and emits a direct Message. CLI `send` resolves the card and selects same-origin JSON-RPC only, with redirects and proxies disabled. No LLM, file/URL tools, LAN exposure, persistent task execution or cryptographic peer authentication. This draft moves the toolchain to Go 1.26.0; dependency lock generation and CI are release gates.
