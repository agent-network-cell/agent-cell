# Agent Cell A2A preview

Experimental PR build. Choose Windows (.exe), macOS (darwin), or Linux; amd64 = Intel/AMD 64-bit, arm64 = Apple Silicon or ARM64. No Go, Docker, Python or LLM required to run. Verify SHA256SUMS.txt before execution. On Linux/macOS, chmod +x the selected executable if necessary.

Windows PowerShell example (AMD64, from extracted directory):

```powershell
.\agentcell-windows-amd64.exe init --name alpha --data .\alpha
.\agentcell-windows-amd64.exe start --data .\alpha --listen 127.0.0.1:8787
```

In another PowerShell terminal in the same directory:

```powershell
.\agentcell-windows-amd64.exe send --to http://127.0.0.1:8787 'Hello, Alpha!'
```

Expected: Hello, Alpha!

For Linux/macOS substitute ./agentcell-linux-amd64 or ./agentcell-darwin-arm64 and use ./alpha. Ctrl+C stops the process. Use a distinct data directory and port for each node. Agent Card: http://127.0.0.1:8787/.well-known/agent-card.json . This is loopback-only Echo, not discovery or authenticated LAN communication. Do not expose the port through a proxy. Never copy or share identity.json; it contains the private seed.

## Discovery preview
Add `--discover` to both start commands (use distinct identities and ports). In a third terminal run `agentcell peers --from 127.0.0.1:8787`. On multicast-capable networks, the other node appears with trust=unverified and access=loopback-only. No automatic remote calls. Stop one node; its observation should expire within 30 seconds of last refresh.

## Secure Echo preview (manual IP selection)
Initialize two identities in separate directories. Inspect the full agent_id from `info` and verify out of band. On Alpha: `agentcell trust add --data ./alpha --peer <BETA_ID>`; on Beta: `agentcell trust add --data ./beta --peer <ALPHA_ID>`. Replace placeholders with complete fingerprints. Start Alpha with `agentcell start --data ./alpha --listen 127.0.0.1:8787 --secure-listen 127.0.0.1:9443`. In another terminal: `agentcell send --data ./beta --peer <ALPHA_ID> --to https://127.0.0.1:9443 "Hello Alpha"`. For two devices replace the secure listener IP and URL with the actual private IPv4 of Alpha; firewall must allow the TLS port. Never open the loopback port to LAN. On Alpha revoke Beta with `agentcell trust revoke --data ./alpha --peer <BETA_ID>`; the next send must fail. Do not copy identity.json or pair from an unverified discovery record. This version does not automatically map discoveries to secure endpoints.

## Zero-configuration preview
Run `agentcell start --data ./alpha` and `agentcell start --data ./beta` in separate terminals. No init or address required. Run `agentcell peers --data ./alpha` to see unverified neighbors; independently verify full fingerprints before `trust add` on both nodes. Send with `agentcell send --data ./alpha --peer <BETA_ID> "Hello"`. Stop with Ctrl+C. Use `--offline` when you do not want LAN advertising or listening. Automatic addressing is limited to one selected private IPv4 multicast interface, with fresh lookup on each send. Automatic startup now supervises the active LAN interface; manual fixed-address mode remains available.

## Mobility preview
Use default automatic startup. When a suitable interface disappears, loopback diagnostics remain available; when a suitable interface appears, a new LAN listener and advertisement are created. Inspect `agentcell peers --from <printed-loopback-address>` for `secure_endpoint`. A peer can then perform a fresh ID lookup without re-pairing. A request interrupted by the change may fail; retry manually only when safe. Explicit secure-listen and offline modes retain their documented behavior.

## Native skills
After pairing Alpha and Beta, grant text.upper in both directories with trust grant-skill --data DIR --peer ID --skill text.upper. Run agentcell call --data ./alpha --skill text.upper "hello"; expected HELLO. Revoke the grant on Beta and confirm a call fails; Echo remains available. No dynamic installation.

## Optional cognition
See docs/COGNITION.md for process-local API configuration. The think command is independent of node networking; no key is bundled and no model call is made at startup.
