# Security

Bootstrap diagnostics are loopback-only; local processes can read public identity metadata. No remote execution or secret-returning routes exist. Identity seeds are stored unencrypted in owner-only files on POSIX; use private directories, OS ACLs on Windows, and secure backups. Do not expose diagnostic ports via proxies. The bootstrap does not provide key rotation, crash-atomic identity creation, or protection from hostile local users with access to the data directory. Treat a malformed identity as an error; never regenerate silently.

Before LAN tasks: implement authenticated transport, explicit pairing, per-skill permissions, replay/idempotency controls, ownership checks, limits on message size/time/concurrency, safe endpoint resolution and audit logs. Discovery does not imply trust. Remote content is untrusted; no shell, arbitrary file access or automatic skill installation by default. Capability growth never grants permissions. Use a private maintainer channel for vulnerabilities; do not post exploit details or secrets publicly.

## Loopback A2A experiment
Only literal loopback listeners and manually specified loopback destinations are permitted. Browser Origin POSTs and non-loopback Host headers are rejected for A2A; request body and concurrent HTTP requests are bounded. The CLI disables redirects and proxies and rejects off-origin interfaces. Loopback is not authentication: other local processes can call Echo. No secrets, shell, files, URLs, external tools or privileged actions are supported. Peer trust and LAN transport remain separate issues. Do not proxy the local interface.

## Discovery preview
Opt-in `--discover` publishes name, identity hint and local service port through mDNS; OS hostname and interface addresses can also be advertised by the library. It is not proof of identity. Peer entries are bounded, expiring, marked unverified, and never used to dial or grant permission. The loopback-only A2A listener remains unchanged. Do not enable on an untrusted network if these metadata are sensitive.
