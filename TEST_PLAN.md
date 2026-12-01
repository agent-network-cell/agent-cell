# Test plan

Bootstrap: distinct identities, reload persistence, refuse overwrite, invalid identity rejection, POSIX file mode, no seed in diagnostic responses, deny public binds, graceful shutdown, CLI smoke and cross-compilation. CI targets Linux, macOS and Windows; build is not proof of runtime compatibility.

v0.1 release gate: A2A official compatibility tests; third-party A2A client/server; two physical devices discover each other without fixed IP; authorized Echo succeeds; unknown caller denied; spoofed advertisement does not grant trust; IP change and restart preserve identity; expiry/offline and manual fallback; task cancellation and ownership; 72h soak. Proposed targets: discovery P95 <=5s on controlled LAN, offline <=60s, RSS <=50MB and binary <=30MB (not measured yet). Record platform, test method and actual results.

## Loopback A2A gate
SDK-based round-trip for ASCII and Unicode; independent use of official SDK resolver/client without Cell CLI; verify advertised skill and protocol; reject non-text, oversized input, external URLs, redirects and browser-originated requests. Run gofmt, go vet, go test, go test -race and cross-platform builds on Go 1.26. Dependency lock must be committed before merge. Third-party implementation/TCK tests remain outstanding.

## Discovery preview tests
Validate self filtering, malformed records, duplicate TXT, address deduplication, refresh, expiration, snapshot isolation and capacity. On a multicast-capable LAN launch two distinct cells with --discover, confirm reciprocal observations, stop one and confirm expiry within 30 seconds of last observation. Verify disabled discovery by default. Real LAN and authenticated A2A remain separate gates.

## Secure Echo preview tests
Real TLS unit tests: paired clients, unknown caller, wrong target fingerprint, local trust requirement, revocation on existing connection/new handshake, re-pair, invalid trust records/addresses. SDK integration test: TLS Echo with Unicode; unknown and wrong pin rejection; local diagnostics unavailable on HTTPS; non-Echo methods denied; revocation. Native smoke: two independent identities and real private IPv4 listeners, verify reciprocal Echo, persistence/restart, unpaired and revoked rejection. No third-party security review or physical two-device validation yet.

## Zero-config preview
Test first start without init, restart preserving identity, corrupt identity fail-closed, default discovery and actual private bound TLS port, offline mode, secure-record filtering and on-link candidate selection. Launch two fresh distinct data directories without supplying addresses/ports; inspect peer IDs; verify unpaired send is denied, pair both explicitly, send by ID in both directions, restart target with changed ephemeral port and resolve again. Physical-device and network-change rebinding tests remain separate gates.

## Mobility gates
Test the supervisor with injected interface snapshots and real TCP listeners: change, disappearance, recovery, failed start retry, unexpected exit, old socket closed, no overlap, cancellation. Clear the peer table on generation change. Regression: zero-config dual-process real multicast and pinned ID-only Echo, offline mode, identity persistence. Physical/isolated network namespace validation must additionally change a live interface address, remove and restore network, verify local diagnostics remain available, observe new advertisements and successful ID-only Echo without restarting, and test actual OS suspend/resume. Do not equate injected network snapshots with physical NIC changes.

## Native skills tests
Unit: registry immutability, Unicode uppercase, known SHA-256 vector, malformed selectors/input, cancellation, grant isolation/revocation. Integration: authenticated cards, explicit two-sided grants, one-sided rejection, successful remote skill, revocation without breaking Echo. Existing network namespace and Echo regression gates remain. Capability routing CLI smoke must verify provider choice from authenticated card, no local permission bypass, one submitted RPC. No physical device claim.

## Cognition verification
Local trusted test TLS server validates POST path, bearer test credential, model and messages; invalid config, missing key, redirects, provider error body suppression, oversized and malformed responses, credential echo, tool calls and cancellation. CI must use dummy credentials only. A real user-authorized minimal request is a separate gate; DNS/TLS/provider failure is not a successful live test.

## Chat console tests
Mock HTTPS: second request includes completed first pair, failed/unsafe reply leaves history unchanged, reset starts a new context, invalid and credential-bearing input never sent, old complete pairs pruned under both limits. Console commands, blank lines, error recovery and EOF without provider call. Real executable smoke and live provider remain separate verification gates.

## Local task tests
Verify submission idempotency and conflicts, persisted output across Store reopen, concurrent run claims, cancel/run race, pending cancellation, timeout, owner mismatch, invalid IDs, corrupt records and interrupted claim refusal. Native CLI smoke across separate processes; existing network/skill/chat gates retained. Actual power-loss durability and remote A2A Tasks remain outside this preview.

## 同机发现
验证租约登记、自身过滤、过期、正常清理、非法记录、mDNS 不能导入回环地址。每个平台 CI 真实启动两个 --local-only 进程，验证自动发现、双向授权、ID-only Echo、能力路由、撤销和 doctor。网络命名空间测试用独立缓存，确保继续验证真实 LAN。
