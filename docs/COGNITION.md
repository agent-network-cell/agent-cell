# Cognition preview

## Configuration

- `AGENTCELL_API_KEY`: required only for `think`; secret supplied via current process environment.
- `AGENTCELL_API_BASE`: optional, defaults to https://apihub.agnes-ai.com/v1.
- `AGENTCELL_MODEL`: optional, defaults to agnes-3.0-flash.

The client appends /chat/completions to the base. HTTPS certificate verification is enabled, proxies and redirects are disabled, no automatic retry. No provider-specific SDK dependency. Responses API and Messages API are not implemented. No credential persistence; environment variables are not a secure long-term vault and can be visible to local privileged processes.

Bash:
```bash
read -r -s -p "API key: " AGENTCELL_API_KEY; echo
export AGENTCELL_API_KEY
agentcell think "用一句话介绍 Agent Cell"
unset AGENTCELL_API_KEY
```

PowerShell:
```powershell
$secret = Read-Host "API key" -AsSecureString
$env:AGENTCELL_API_KEY = [System.Net.NetworkCredential]::new("", $secret).Password
try { .\agentcell-windows-amd64.exe think "用一句话介绍 Agent Cell" }
finally { Remove-Item Env:AGENTCELL_API_KEY -ErrorAction SilentlyContinue; $secret.Dispose() }
```

Use a newly rotated key. Never send the key in a prompt, commit, A2A message, issue, CI log, or screenshot. No live request is made without explicitly invoking think. Prompt content is sent to the configured provider and may incur costs. Use --stdin if you need to avoid placing prompt text in shell history. The model's reply is untrusted text; it cannot execute a skill, change permissions, or access the peer network. No persistent memory, planner, task runtime or automatic learning is included.
