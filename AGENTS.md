# Contributor instructions

Use small reviewable changes and Go formatting. Run `go test ./...` and `go vet ./...`. Preserve identity across upgrades. Do not log keys or secrets. Do not expose the loopback diagnostics to LAN. Prefer official A2A/MCP standards and pin dependencies; clearly label experimental protocol extensions. Never mark a feature complete without tests. No autonomous permission expansion or arbitrary shell execution. Update spec, test plan and roadmap alongside behavior changes. Use PRs; no force pushes.
