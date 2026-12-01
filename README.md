# Agent Cell

The smallest unit of the Agent Internet. / 智能体互联网的最小组成单元。

**Current branch: 0.1.0-tasks-preview (experimental).** Official A2A 1.0 Go SDK v2.9.0; persistent Ed25519 identity; mDNS/DNS-SD local discovery; explicitly paired TLS 1.3 Echo; zero-config startup and ID-based routing; automatic single-interface LAN session supervision. Optional local model client; local persistent task preview; no automatic trust or stable release yet.

## Quick start

Download the six-platform `agentcell-tasks-preview` artifact from successful [CI runs](https://github.com/agent-network-cell/agent-cell/actions), or build with Go 1.26+:

```sh
go build -mod=readonly -o agentcell ./cmd/agentcell
./agentcell start
```

First start creates `~/.agentcell` and a persistent identity. The OS assigns ports. Default discovery publishes public name, identity fingerprint and mTLS endpoint on one eligible private IPv4 interface. **Use `--offline` to disable LAN listening and advertisement.** Local diagnostics stay on loopback; the address is printed at startup. `--discover=false` disables automatic LAN startup; explicit `--secure-listen` remains available for manual fixed endpoints. Keep identity directories private, including Windows ACLs; never copy identity.json to clone a node.

## Try two cells

Run in two terminals (on different devices, or separate directories on one host):

```sh
./agentcell start --data ./alpha --name alpha
./agentcell start --data ./beta --name beta
```

`agentcell peers --data ./alpha` lists unverified observations. Independently confirm both full IDs with `agentcell info --data DIR`. After verifying fingerprints through a trusted channel, authorize Echo in both directories (replace placeholders):

```sh
./agentcell trust add --data ./alpha --peer BETA_ID
./agentcell trust add --data ./beta --peer ALPHA_ID
./agentcell send --data ./alpha --peer BETA_ID 'Hello, Beta!'
```

No network address is required; the reply should echo the text. `trust list` and `trust revoke` manage permissions. `send --to https://PRIVATE_IP:PORT --peer ID --data DIR MESSAGE` is manual fallback. Discovery is not authentication; spoofed advertisements cannot grant permissions.

## Mobility preview

Automatic mode supervises the selected interface/index, private IPv4 and prefix every two seconds, stopping and replacing the LAN listener and discovery session when the network changes. Identity, trust and loopback diagnostics stay intact. No eligible interface means local-only until one returns. A long wall-clock gap triggers best-effort rebind; same-address Wi-Fi changes and actual suspend/resume need further testing. In-flight RPCs may fail and are not replayed. `peers --from PRINTED_LOOPBACK_ADDRESS` reports `secure_endpoint` while online. Explicit fixed listeners do not rebind. Multiple simultaneous interfaces, failover between advertised candidates, cross-subnet discovery and persistent tasks remain future work.

## Verification

```sh
go test -mod=readonly ./...
go vet -mod=readonly ./...
go test -mod=readonly -race ./...
```

CI includes an isolated Linux network namespace test of actual IPv4 removal and reassignment (requires root only on a disposable test runner). Native Windows/macOS interface changes and physical devices still need verification.

See [test guide](docs/TRY-A2A.md), [spec](SPEC.md), [architecture](ARCHITECTURE.md), [security](SECURITY.md), [roadmap](ROADMAP.md), [test plan](TEST_PLAN.md) and [results](TEST_RESULTS.md). Proposed Apache-2.0 license remains pending maintainer confirmation.

## Native skills preview
`agentcell skills` lists built-in Echo, Unicode uppercase and SHA-256. All are deterministic bounded text functions with no tools or external I/O. Existing pairings permit Echo only. To call an additional skill, both local administrators must grant that skill to the respective peer: `agentcell trust grant-skill --data DIR --peer ID --skill text.upper`. `trust revoke-skill` removes just that skill; revoking pairing also removes extra grants. Serialize local administrative trust changes. `send --peer ID --skill text.upper "hello"` calls a specific provider. `call --skill text.upper "hello"` uses fresh discovery, filters by local grants, authenticates candidate cards and chooses the first advertising provider. The receiver independently enforces permission; no automatic retry after submitting an RPC. All nodes currently have the same compiled native skills. Skill selection uses a Cell-specific A2A message metadata key, not a standardized A2A skill invocation method. No dynamic code, durable tasks or automatic learning yet.

## Optional cognition client

The local CLI `agentcell think "Explain Agent Cell in one sentence"` invokes a single non-streaming OpenAI-compatible Chat Completions request, with no tool execution or automatic delegation. Default base: `https://apihub.agnes-ai.com/v1`; default model: `agnes-3.0-flash`. Set `AGENTCELL_API_KEY` in the current process environment; optional `AGENTCELL_API_BASE` and `AGENTCELL_MODEL` override defaults. Use a rotated key and enter it via a secure prompt, not a command argument or source file. `think --stdin` reads a bounded prompt from standard input. Requests send the supplied prompt to the configured external provider; review sensitive content and cost before invoking. No API credentials are included in source, artifacts, CI, peer advertisements or task responses. Normal node startup does not invoke the model. `--offline` affects the node listener only; `think` is a separate explicit outbound command. See [cognition configuration](docs/COGNITION.md). Live provider compatibility has not been verified in the development container (DNS blocked); local HTTPS mock tests are not a live API test.

## Interactive chat
Set AGENTCELL_API_KEY once in the current terminal and run `agentcell chat`. Each line is a user turn; completed user/assistant pairs are kept in RAM (up to 12 pairs and 48 KiB of text, older pairs dropped). /reset clears context, /status shows retained turn count, /help lists commands, /exit or /quit exits. EOF and Ctrl+C also exit. Each turn sends retained context to the configured provider, so token usage may grow. Failed requests do not change history. No streaming, persistent memory, automatic tools or peer access. See docs/COGNITION.md.

## Local task runtime
Explicit `tasks submit`, `run`, `get`, `list`, `cancel` commands provide a persistent local native-skill journal with idempotent submission and exclusive claims. See [task guide](docs/TASKS.md). No background worker, remote task API or model-driven execution yet.
