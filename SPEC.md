# Agent Cell specification — draft 0.1

Normative keywords describe the proposed profile, not current implemented features.

## Identity (implemented bootstrap)
An identity consists of an Ed25519 key pair. ID = `sha256:` followed by 64 lowercase hex characters of SHA-256 over the raw 32-byte public key. Identity survives process restarts. Names are display labels, not identifiers. The local JSON record stores a version, name and base64 seed; public outputs never include the seed. Local storage is not a portable interchange standard.

## Discovery (planned)
Advertise `_agentcell._tcp.local.` via DNS-SD/mDNS; SRV carries endpoint host/port, TXT carries `cell_version`, `agent_id`, and `card_path`. TXT is untrusted. Never advertise secrets or private task data. Cache records with expiry; verify peer identity and explicitly authorize before remote execution. Support manual address configuration when multicast fails. No assumption of discovery beyond a local link.

## Communication (planned)
Adopt the official A2A Go SDK and a pinned protocol version after compatibility tests. Serve the standard Agent Card and A2A operations, not a bespoke lookalike. Discovery records are only hints; authenticated endpoint identity and agent card must agree. Public card reads and authenticated task operations need a defined trust bootstrap; prefer TLS with verified public key pinning and mutual authentication for Cell peers. Document how third-party A2A clients authenticate separately. No plaintext remote task execution.

## Composition (future)
Each node may act as requester and provider; delegate with bounded depth, deadlines, idempotency and authorization. Skills advertised by cards are not necessarily downloadable packages. Learning requires provenance, isolation, independent verification and rollback.

## Experimental implementation note
The loopback profile uses A2A 1.0 JSON-RPC via official Go SDK v2.9.0. `GET /.well-known/agent-card.json` advertises Echo and `/a2a` accepts protocol requests. Echo returns a direct Message, not a durable Task. Only one nonempty text part up to 8192 bytes is accepted. No claims of full A2A conformance or peer authentication are made. Network discovery and authenticated LAN execution remain future gates.

## Discovery preview
DNS-SD service `_agentcell._tcp.local.` uses TXT `cell_version=0.1`, `agent_id`, `name`, `access=loopback-only`. The announced SRV port belongs to the local-only service; it is a hint, NOT a callable LAN endpoint. No automatic card fetch or trust. Only observations with resolved unicast addresses are recorded; each scan refreshes entries, TTL is capped at 30 seconds, and max 256 peer IDs are kept in memory. An unauthenticated advertisement can be spoofed. Opt-in until authenticated transport is available.

## Cell secure Echo profile (experimental)
A separately configured literal private IPv4 HTTPS endpoint requires TLS 1.3 mutual authentication with a self-signed Ed25519 leaf using the existing Cell identity. Fingerprints are exactly the existing Agent ID algorithm. The initiator pins the expected peer; both peers must have explicit local Echo permission. The secure card declares the mTLS scheme. Only standalone A2A 1.0 SendMessage Echo is authorized; the secure listener never exposes local diagnostics. No automatic trust from discovery. Manual secure endpoint selection precedes authenticated discovery in this preview.

## Zero-configuration preview profile
A new TXT value `access=mtls` denotes a candidate authenticated HTTPS service; SRV carries the actual bound TLS port and the advertised A address corresponds to the bound private interface. Legacy loopback-only observations remain visible but are never dialed automatically. Lookup by full Agent ID performs a fresh DNS-SD scan, restricts candidates to private IPv4 on attached subnets and uses existing explicit trust plus pinned mTLS before sending a standalone Echo. No automatic retry of an uncertain RPC. Default discovery can be disabled. This is a local-link preview, not global discovery or automatic trust.

## Network mobility preview
Automatic startup supervises one eligible private IPv4 interface. A changed selected interface index, address or prefix, disappearance, unexpected LAN service exit, or wall-clock gap exceeding three polling intervals causes the previous LAN session to stop. The supervisor retries on subsequent polls (two-second interval), preserving identity and trust; local loopback services remain independent. Discovery observations are cleared on session teardown. The replacement advertises the actual newly bound TLS port. Wall-clock gaps are a best-effort resume heuristic, not a guarantee of OS suspend detection. Explicit fixed listeners do not rebind. In-flight RPCs may fail and are not transparently replayed.

## Native skill profile (experimental)
A2A SendMessage with one text part selects a skill via message.metadata key `https://github.com/agent-network-cell/agent-cell/skills/selector/v1` (string skill ID). Absent key means legacy Echo. Explicit invalid values are rejected. Non-Echo responses repeat the selector. Agent Card advertises registry descriptors; this extension is Cell-specific. The existing pinned mTLS pairing is necessary but not sufficient for extra skills: both sender and receiver enforce separately granted peer/skill permissions. Capability routing reads authenticated cards only, with bounded candidates and a single submitted RPC. All built-ins accept at most 8192 UTF-8 input bytes and return at most 8192 output bytes. No external actions.

## Local cognition preview
An explicitly invoked local think command sends a single HTTPS OpenAI-compatible Chat Completions request. The model is optional and is never invoked by discovery, peer calls or node startup. Its output is text only, not a native skill selector or execution authorization. Provider configuration is local process environment, not part of the network protocol. No automatic replay, memory or delegation.

## Interactive cognition session
Local chat constructs system/user/assistant messages in RAM, retaining completed pairs only. At most 12 completed pairs and 48 KiB of retained/request conversation text excluding the fixed system prompt; old whole pairs are discarded. Reset is local only. Each turn makes one non-streaming request with the current context. No execution rights, network protocol or persistent task changes.

## Local task journal
Local CLI task records are distinct from A2A protocol Tasks. Each is bound to the local identity fingerprint, with immutable request, exclusive run/cancel claim, and optional terminal result. Same ID and identical input/skill/timeout is idempotent; different payload fails. Claimed without result is running_or_interrupted and is never replayed automatically. Native skills only.

## 同机发现预览
默认自动模式增加独立 127.0.0.1 TLS 监听及当前 OS 用户缓存目录短租约记录。记录只有 ID、name、port；本地扫描赋予 source=local，mDNS 不能生成该来源。记录过期 15 秒，刷新 3 秒。仅本地来源可选 127.0.0.1 端点。按 ID 或技能调用优先认证本地 Agent Card，再尝试 LAN，提交 RPC 后不重试。--local-only 禁用 LAN，--offline 不登记。固定监听模式不变。
