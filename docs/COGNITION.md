# 模型与聊天控制台

默认 OpenAI 兼容 Chat Completions 地址：https://apihub.agnes-ai.com/v1，模型 agnes-3.0-flash。设置 AGENTCELL_API_KEY 后即可调用；AGENTCELL_API_BASE、AGENTCELL_MODEL 可选覆盖。

PowerShell：

```powershell
$secret = Read-Host "API Key" -AsSecureString
$env:AGENTCELL_API_KEY = [System.Net.NetworkCredential]::new("", $secret).Password
try {
    .\agentcell-windows-amd64.exe chat
} finally {
    Remove-Item Env:AGENTCELL_API_KEY -ErrorAction SilentlyContinue
    $secret.Dispose()
}
```

Bash（将 agentcell 替换为实际文件路径）：

```bash
read -r -s -p "API key: " AGENTCELL_API_KEY; echo
export AGENTCELL_API_KEY
agentcell chat
unset AGENTCELL_API_KEY
```

单次调用使用 think PROMPT 或 think --stdin；chat 支持 /help、/status、/reset、/exit、/quit、EOF、Ctrl+C。每轮最多 8192 UTF-8 字节输入和回复，历史最多 12 组完整问答及 48 KiB 文本，超限删除最旧完整问答；超过 64 KiB 的输入行会结束扫描。请求失败不改变历史，不保存本地聊天记录，不支持流式输出或工具执行。每轮请求将保留的上下文送往外部提供商；/reset 不会删除服务商记录。

仅 HTTPS，验证证书，禁用代理和重定向，不自动重试。响应体上限和请求超时不是费用上限。模型不具备执行授权，不开放远程模型技能。启动节点不会调用模型，--offline 不限制另行执行的显式 think/chat 命令。密钥只在环境变量和 Authorization 头中使用，不是长期安全保险库。不要发送密钥或敏感信息，使用轮换后的密钥。真实 Agnes API 尚未在开发容器中验证，模拟 HTTPS 已通过。Responses/Messages 未实现。
