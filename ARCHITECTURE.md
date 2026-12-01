# Architecture

Current: CLI -> identity store -> local HTTP diagnostics. The service is loopback-only; it is deliberately not A2A.

Planned boundaries: identity, discovery, peer store, policy, A2A adapter, task runtime, skills, cognition, evolution. Keep network/lifecycle deterministic; LLM is optional. Persist task ownership and state in SQLite when the A2A runtime lands. Use a single executable per target OS/architecture. Avoid external services and dependencies until necessary.

Decisions: Go standard library bootstrap (Go 1.23 available locally); choose a supported Go version and pin SDK + dependencies during A2A integration. No mDNS custom protocol and no unauthenticated remote execution. Keep protocol specification independent of implementation language.

## Experimental A2A adapter
`internal/a2aapi` wraps the official v2.9.0 SDK. The same loopback listener serves diagnostics, Agent Card and JSON-RPC `/a2a`. Echo accepts one bounded text part and emits a direct Message. CLI `send` resolves the card and selects same-origin JSON-RPC only, with redirects and proxies disabled. No LLM, file/URL tools, LAN exposure, persistent task execution or cryptographic peer authentication. This draft moves the toolchain to Go 1.26.0; dependency lock generation and CI are release gates.

## Secure transport preview
`internal/securetransport` contains stdlib-only fingerprint permission storage, self-signed identity certificate construction and explicit mutual TLS policy. `internal/a2aapi` adapts it to the SDK; a separate optional HTTPS listener in the same process has an Echo-only method gate, authenticated card, and per-request authorization. The loopback server and discovery remain separate and unchanged. CLI trust edits local permission files, with no network trust-management endpoint.

## Network mobility
The local HTTP server remains independent of the supervised LAN generation. The supervisor polls a selected interface/address/prefix snapshot, cancels and joins the old session on change, retries on failure, and publishes the new bound HTTPS endpoint to the local status API. Every session creates a new certificate from the existing key, not a new identity. No external service or additional dependency is required.

## Native skills
`internal/skills` owns the static registry, descriptors and deterministic execution. A2A card generation and dispatch share the registry. `internal/securetransport` maintains independent extra skill grants. `agentcell call` performs bounded pre-RPC discovery/card inspection; execution remains A2A SendMessage. This is capability selection by a CLI caller, not an autonomous planner.

## Cognition preview
The optional stdlib-only internal/cognition adapter is invoked by a separate local CLI command. It does not import network, skill or trust modules. Model output may suggest a skill in text but cannot execute one. Durable tasks, structured planning and policy-checked delegation are later stages.

The local chat REPL owns one in-memory cognition Session. It shares the HTTPS client with think, retains bounded completed message pairs, and handles slash commands locally. No network-kernel or task-execution dependencies are introduced.

## Local task runtime
internal/tasks composes the existing pure skills registry with an immutable filesystem journal. CLI submit/run/get/list/cancel operate on it directly; no model, LAN API or background scheduler dependency. Hard-link publication provides exclusive claim and complete record visibility on supported local filesystems.

## 同机发现与诊断
独立回环 mTLS 监听与 LAN supervisor 并行；本地状态 API 增加 local_endpoint/local_peers，LAN 原字段不变。CLI 按能力或身份先认证本地候选，再回退 mDNS；doctor 和 interfaces 只读诊断。
