# Agent Cell

The smallest unit of the Agent Internet. / 智能体互联网的最小组成单元。

Agent Cell aims to provide portable, independently identified nodes that discover one another and collaborate over A2A without a mandatory central controller.

**Status: 0.1.0-dev bootstrap, not an A2A implementation yet.** The current code provides persistent Ed25519 identities, CLI and loopback diagnostics only. Discovery, remote tasks, trust, and model integration are planned. No network dependencies, LLM or database are required by this bootstrap.

## Quick start

Requires Go 1.23+ to build this bootstrap. End users need only the platform-specific executable.

```sh
go build -o agentcell ./cmd/agentcell
./agentcell init --name alpha --data ./data-alpha
./agentcell info --data ./data-alpha
./agentcell start --data ./data-alpha --listen 127.0.0.1:8787
```

In another terminal: `curl http://127.0.0.1:8787/healthz` or `curl http://127.0.0.1:8787/v0/local/info`. Stop with Ctrl+C. On Windows build `agentcell.exe` and use `.\agentcell.exe`.

Create a second identity using `--data ./data-beta --name beta`; use a different local port. Nodes do **not** discover one another yet. Do not copy identity files to clone a node. Keep data directories private (Windows requires OS ACLs).

```sh
go test ./...
go vet ./...
```

See [spec](SPEC.md), [architecture](ARCHITECTURE.md), [roadmap](ROADMAP.md), [security](SECURITY.md), and [test plan](TEST_PLAN.md).

Proposed license: Apache-2.0, pending maintainer confirmation before public publication.
