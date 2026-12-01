# Roadmap

## v0.1 — two cells meet
- [x] Bootstrap Go module, CLI, identity, local health server and unit tests.
- [ ] Verify CI on Linux/macOS/Windows.
- [ ] Integrate pinned official A2A SDK; cross-build and interoperable Echo.
- [ ] Implement DNS-SD/mDNS discovery, peer TTL and manual fallback.
- [ ] Implement persistent peer trust, TLS authentication and per-skill policy.
- [ ] Add persistent tasks, ownership checks, timeout/cancellation and bounded concurrency.
- [ ] Test two physical devices, restart, IP change, third-party A2A and 72h soak.
- [ ] Publish v0.1 only after acceptance tests pass.

Suggested eight-week sequence: bootstrap (1), task core (2), A2A (3), discovery (4), trust (5), platform testing (6), robustness (7), release (8). Re-estimate after SDK spike.

v0.2 cognition and memory; v0.3 composition; v0.4 verified skill learning; v0.5 cross-network connectivity. No fixed release dates or performance claims.

Discovery preview: opt-in mDNS hints and local peer table; actual LAN service reachability and trust not implemented yet. Issue #3 remains open until real multicast and physical device testing succeeds.

Mobility preview: one-interface supervisor with retry and stable identity/trust. Remaining release gates: physical two-device discovery/secure communication, actual network-change/suspend tests, multi-candidate routing, independent security and A2A interoperability, task persistence and bounded task runtime.

Native skills preview: bounded compiled functions, per-peer skill permissions and authenticated capability lookup. Per-node configurable registries, durable task runtime, automatic delegation, LLM and verified learning are future work.

Optional cognition preview: one explicit model reply using OpenAI-compatible HTTPS. Persistent task runtime remains the next architectural gate before autonomous tool execution/delegation. Model suggestions are not authorization.

Interactive cognition preview adds bounded in-memory multi-turn dialogue; durable tasks and permission-checked planning remain future work.

Local task preview: persisted native skill requests, exclusive claims, results and explicit lifecycle. Next: structured model plans checked against policy, task delegation, durable remote task protocol and cancellation/recovery.

同机发现与诊断优先补齐 Windows 可用性；多网卡发布、真实 Windows mDNS 验证与网络安全审计仍待完成。
