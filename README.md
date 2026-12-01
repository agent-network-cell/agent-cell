# Agent Cell

The smallest unit of the Agent Internet. / 智能体互联网的最小组成单元。

Agent Cell aims to provide portable, independently identified nodes that discover one another and collaborate over A2A without a mandatory central controller.

**Status: 0.1.0-dev, experimental loopback A2A Echo.** Uses official A2A Go SDK v2.9.0 (protocol 1.0). No LAN execution, discovery, trusted peer identity, persistent tasks, LLM or database yet. Local processes can access Echo.

## Quick start

Requires Go 1.26+ to build. End users need only the platform-specific executable.

```sh
go build -mod=readonly -o agentcell ./cmd/agentcell
./agentcell init --name alpha --data ./data-alpha
./agentcell info --data ./data-alpha
./agentcell start --data ./data-alpha --listen 127.0.0.1:8787
```

In another terminal, try `./agentcell send --to http://127.0.0.1:8787 'Hello, Cell!'`. Expected output is the same text. Fetch the standard card at `http://127.0.0.1:8787/.well-known/agent-card.json`. This is a direct Message response, not a persistent Task. For diagnostics: `curl http://127.0.0.1:8787/healthz` or `curl http://127.0.0.1:8787/v0/local/info`. Stop with Ctrl+C. On Windows build `agentcell.exe` and use `.\agentcell.exe`.

Create a second identity using `--data ./data-beta --name beta`; use a different local port. Nodes do **not** discover one another yet. Do not copy identity files to clone a node. Keep data directories private (Windows requires OS ACLs).

```sh
go test ./...
go vet ./...
```

See [spec](SPEC.md), [architecture](ARCHITECTURE.md), [roadmap](ROADMAP.md), [security](SECURITY.md), and [test plan](TEST_PLAN.md).

Proposed license: Apache-2.0, pending maintainer confirmation before public publication.

## Preview executables

Successful CI runs publish an `agentcell-a2a-preview` artifact for six OS/architecture targets. See [test guide](docs/TRY-A2A.md). These are experimental builds, not a stable release.

## Experimental discovery (opt-in)

`agentcell start --data ./alpha --listen 127.0.0.1:8787 --discover` and `agentcell start --data ./beta --listen 127.0.0.1:8788 --discover` advertise public identity hints on the local link. Use `agentcell peers --from 127.0.0.1:8787` to inspect observations. Discovery is off by default. Names, IDs, host addresses and ports become visible to LAN participants when enabled. Every observation is unverified and marked loopback-only; do not connect to advertised IP addresses. A2A still binds loopback; no LAN task execution. Peer table is in-memory and expires after at most 30 seconds without refresh. mDNS can be blocked by firewalls or network isolation.

## Secure Echo preview (explicit pairing)
A separate optional TLS 1.3 listener uses the same persistent Ed25519 key as the node. Exchange full Agent IDs through a trusted channel, then authorize Echo in both data directories with `agentcell trust add --data DIR --peer sha256:...`. Start with `--secure-listen 192.168.1.10:9443` (use a real private IPv4 assigned to the host) and send with `agentcell send --data DIR --peer sha256:... --to https://192.168.1.10:9443 "Hello"`. `trust list` and `trust revoke` manage permissions. The old loopback listener stays local; the secure listener exposes only the authenticated card and bounded Echo. mDNS remains untrusted and does not automatically pair or select a secure endpoint. See [SECURITY.md](SECURITY.md).

## Zero-configuration preview
`agentcell start` now loads or creates the default identity, chooses a loopback port and one private IPv4 multicast interface, and publishes the actual mTLS port chosen by the OS. Discovery is ON by default; use `--offline` to prevent LAN advertisement/listening, or `--discover=false` to disable discovery (explicit secure listener still permitted). Use distinct `--data` directories for multiple nodes on the same host. `--name` applies only at first start. `agentcell peers` performs a fresh scan, or `--from HOST:PORT` reads a running node's table. After verifying and explicitly pairing full fingerprints in both directories, `agentcell send --peer ID MESSAGE` discovers a candidate private on-link address and authenticates it via pinned mTLS. `--data` defaults to ~/.agentcell; `--to` remains manual fallback. Discovery never grants trust. Without a suitable interface, start continues local-only. This preview uses one eligible interface at a time. In automatic mode it polls for interface, IPv4 and prefix changes every two seconds, replacing the LAN listener and advertisement while preserving identity, trust and local diagnostics. Multiple-candidate send failover is not yet implemented.

## Network mobility preview
The default automatic LAN session is supervised independently of local diagnostics. If no eligible network is present, local services continue; the supervisor tries again on later ticks. A long wall-clock gap also triggers a best-effort rebind after resume. Old LAN sockets and discovery observations are released before new ones are installed. The running node's `/v0/local/peers` status (or `peers --from`) includes the current `secure_endpoint` when active. Explicit `--secure-listen` remains fixed/manual; `--offline` never starts a LAN supervisor. No claim of seamless in-flight RPC migration, same-IP Wi-Fi change detection or multi-interface simultaneous serving.
