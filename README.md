# Agent Cell — 智能体互联网的最小组成单元

Agent Cell 是一个轻量、跨平台、去中心化的 Agent 节点实验项目。每个节点具有持久化身份、自动发现、信任管理、安全通信和技能运行能力；目标是让智能体像网络设备一样自主发现、连接和协作，逐步发展出学习能力。


当前版本：`0.1.0-local-preview`（实验版，非生产级）。采用 Go 单文件可执行程序、官方 A2A 1.0 Go SDK v2.9.0、Ed25519、mDNS/DNS-SD 和 TLS 1.3 双向身份认证（mTLS）。

**安全原则：自动发现不等于自动信任；模型输出不等于执行授权。**

## 1. 下载与安装

在 [GitHub Actions](https://github.com/agent-network-cell/agent-cell/actions) 下载底部 Artifacts 中的预览包。通过本平台编译、单元测试和同机双进程验收后，独立生成 agentcell-native-windows-latest-preview、agentcell-native-macos-latest-preview 或 agentcell-native-ubuntu-latest-preview；六平台完整包仍须通过全部 CI 门禁。各包都是实验版，不是正式 Release。选择对应的可执行文件：

| 系统 | 文件 |
|---|---|
| Windows Intel/AMD 64 位 | agentcell-windows-amd64.exe |
| Windows ARM64 | agentcell-windows-arm64.exe |
| macOS Intel | agentcell-darwin-amd64 |
| macOS Apple Silicon | agentcell-darwin-arm64 |
| Linux/NAS Intel/AMD 64 位 | agentcell-linux-amd64 |
| Linux/NAS ARM64 | agentcell-linux-arm64 |

无需安装 Go、Python 或 Docker。运行网络和原生技能功能无需 API Key。Windows 下解压后在 PowerShell 进入该目录；Linux/macOS 下必要时执行 chmod +x 对应文件。

Windows 校验示例：

```powershell
Get-FileHash .\agentcell-windows-amd64.exe -Algorithm SHA256
Get-Content .\SHA256SUMS.txt
.\agentcell-windows-amd64.exe version
```

比对校验值。下文使用 Windows x64 PowerShell；其他平台替换可执行文件名和目录分隔符即可。所有示例在解压目录运行。

## 2. 零配置启动

```powershell
.\agentcell-windows-amd64.exe start
```

首次启动自动创建默认数据目录（Windows 通常为 `$HOME\.agentcell`），生成持久化 Ed25519 身份，自动选择本地监听端口和一个可用的私有 IPv4 组播网卡，在局域网发布 mDNS 服务 `_agentcell._tcp.local.`。无需先运行 init。

启动日志包含两类地址（以下地址仅为示例，实际以自己的日志为准）：

```text
cell (sha256:...) ready at http://127.0.0.1:49152 (...)
... LAN mTLS Echo online endpoint=https://192.168.1.20:49153
```

- HTTP 回环地址：仅本机诊断、Agent Card 和本地 A2A。
- HTTPS 私有 IPv4 地址：经过双向配对授权的安全 A2A。只有出现 LAN online 日志才说明自动安全监听已建立。
- 若无适合的网卡，自动模式保持本地服务并重试网络选择。默认每两秒检查网卡、IP 和子网变化，重新建立网络会话，身份和信任保持不变。
- Ctrl+C 停止节点。关闭窗口也会停止进程；身份文件不会让一个已停止的节点继续在线。

隐私模式：

```powershell
.\agentcell-windows-amd64.exe start --offline
```

不启动局域网监听和发现。也可使用 `--discover=false` 关闭发现，必要时显式设置安全监听地址。不要将本地 HTTP 端口通过代理暴露到网络。

## 3. Windows 双节点完整实验

在同一台电脑打开三个 PowerShell 窗口，都进入同一个解压目录。两台独立电脑也可以按各自节点的步骤操作，但应在同一可组播的局域网内。

### 窗口 A：启动 Node1

```powershell
.\agentcell-windows-amd64.exe start --data .\data-devnode1 --name devnode1
```

### 窗口 B：启动 Node2

```powershell
.\agentcell-windows-amd64.exe start --data .\data-devnode2 --name devnode2
```

**两个窗口保持运行。** 两个数据目录必须不同；已有身份会自动加载，--name 仅在首次创建时生效。禁止通过复制 identity.json 克隆身份。

### 窗口 C：检查身份与发现

```powershell
$n1 = .\agentcell-windows-amd64.exe info --data .\data-devnode1 | ConvertFrom-Json
$n2 = .\agentcell-windows-amd64.exe info --data .\data-devnode2 | ConvertFrom-Json
$n1.agent_id
$n2.agent_id
.\agentcell-windows-amd64.exe peers --data .\data-devnode1
.\agentcell-windows-amd64.exe peers --data .\data-devnode2
```

两个 Agent ID 应不同，完整格式为 `sha256:` 加 64 个小写十六进制字符（共 71 字符）。发现命令会扫描约四秒，排除自身 ID；返回空数组表示本次没有发现其他合格记录，而不是没有配对。

### 窗口 C：双向配对

先通过可信渠道核实两个完整指纹。对于两台电脑，分别在各自设备读取身份并核对，不要仅凭未经验证的发现结果授权。

```powershell
.\agentcell-windows-amd64.exe trust add --data .\data-devnode1 --peer $n2.agent_id
.\agentcell-windows-amd64.exe trust add --data .\data-devnode2 --peer $n1.agent_id
.\agentcell-windows-amd64.exe trust list --data .\data-devnode1
.\agentcell-windows-amd64.exe trust list --data .\data-devnode2
```

成功时显示 Echo allowed for sha256:...。配对只保存本地授权，不启动进程、不发起发现、不验证目标当前在线。两端都要配对。

### 窗口 C：只凭身份通信

```powershell
.\agentcell-windows-amd64.exe send --data .\data-devnode1 --peer $n2.agent_id "hello"
.\agentcell-windows-amd64.exe send --data .\data-devnode2 --peer $n1.agent_id "你好"
```

预期输出 hello 和 你好。自动寻址进行新的 mDNS 扫描，只选择目标 ID 对应的 mtls 私有直连地址；mTLS 再验证真实密钥与已核实指纹。发现记录从来不是身份认证。

## 4. 发现失败时的详细排查

**同机发现新增独立机制：** 默认自动启动同时登记一个仅绑定 127.0.0.1 的 mTLS 端口。登记目录由当前操作系统用户的缓存目录决定（Windows 通常为 LocalAppData\\agentcell\\local-discovery-v1）。不依赖 mDNS 或物理网卡。可显式使用 start --local-only，关闭 LAN 但保持同机发现及双向认证；--offline 和 --discover=false 不登记。显式 --secure-listen 固定模式仍需手动地址或 mDNS。

在两个终端分别运行 start --data .\\data-devnode1 --local-only 和 start --data .\\data-devnode2 --local-only，第三终端运行：

```powershell
.\\agentcell-windows-amd64.exe peers --data .\\data-devnode1 --local
.\\agentcell-windows-amd64.exe doctor --data .\\data-devnode1 --scan
.\\agentcell-windows-amd64.exe interfaces
```

同机发现记录 source=local、access=mtls、addresses=[127.0.0.1]；mDNS 记录 source=mdns。两者均 unverified。send/call 优先探测同机已授权端点的认证 Agent Card，找不到再扫描 LAN；一旦提交 RPC，不自动重放。运行节点的 peers --from 分别返回 LAN peers 和 local_peers、secure_endpoint 和 local_endpoint。doctor 展示身份、候选网卡、缓存目录、同机记录和可选 mDNS 扫描错误；--from 可附加运行节点状态。interfaces 仅列出符合条件的 IPv4 候选及当前自动选择项。

登记记录每三秒刷新，15 秒后过期，正常退出清除；异常退出可能短暂残留。记录仅为线索，不保证进程在线；最终以双向 TLS 验证为准。不同 OS 用户、容器/网络命名空间需各自缓存隔离；目录超过 1024 条时需要清理过期记录（停止节点后操作），不会自动删除他人记录。

### 4.1 常见报错

| 输出 | 含义与处理 |
|---|---|
| open ... identity.json: The system cannot find the path specified | 数据目录拼写错误或未初始化；用 Test-Path 检查，并使用正确目录 start。 |
| invalid peer fingerprint | 缺少 sha256: 前缀、长度不对或不是小写十六进制；从 info 读取完整 agent_id。 |
| Echo allowed for ... | 本地信任记录写入成功，不证明对方在线。 |
| {"enabled":true,"peers":[]} | 即时扫描未发现其他记录；enabled:true 不保证节点已启动，也不证明组播正常。 |
| no on-link mTLS endpoint discovered for peer | 当前未解析到目标的合格端点（也可能仅发现 loopback-only、目标 ID 不匹配或非直连地址）；先查运行状态，再测试手动地址。 |
| peer skill has no local permission | 本地缺少该目标的对应技能授权。 |
| model API returned HTTP 401/403 | 核对模型服务密钥与权限。 |

```powershell
Test-Path .\data-devnode1\identity.json
Test-Path .\data-devnode2\identity.json
Get-Process agentcell* -ErrorAction SilentlyContinue
```

### 4.2 区分即时扫描与运行中的邻居表

`peers --data DIR` 发起一次独立扫描，不需要本机节点已启动；如果省略 data，默认使用默认数据目录来排除自身。它的 enabled 字段代表 mDNS 扫描是否成功，local_enabled 表示本地目录扫描成功；均不代表目标在线。

`peers --from HOST:PORT` 读取一个正在运行的节点的本地邻居表，必须使用启动日志中的 **127.0.0.1 HTTP 端口**，不要填 HTTPS 端口，也不要带 http://。例如（将数字替换为日志中实际值）：

```powershell
.\agentcell-windows-amd64.exe peers --from 127.0.0.1:49152
Invoke-RestMethod http://127.0.0.1:49152/healthz
Invoke-RestMethod http://127.0.0.1:49152/v0/local/info
Invoke-RestMethod http://127.0.0.1:49152/.well-known/agent-card.json
```

自动网络模式中，运行中的状态包含 enabled、peers，在线时还包含 secure_endpoint。若 enabled 为 false 或没有 secure_endpoint，请查看启动日志中的 LAN bind failed、LAN discovery registration failed 或 mDNS scan failed。等两个节点均上线后再扫描几次。

### 4.3 绕过 mDNS：先验证安全通信

若 Node2 的启动日志显示实际安全地址为 https://192.168.1.20:49153，则在窗口 C 执行（地址必须替换为 Node2 自己的实际地址）：

```powershell
Test-NetConnection 192.168.1.20 -Port 49153
.\agentcell-windows-amd64.exe send --data .\data-devnode1 --peer $n2.agent_id --to https://192.168.1.20:49153 "hello"
```

Test-NetConnection 只验证 TCP；成功不代表 mTLS 认证通过。send 仍要求双方配对并验证对端身份。若手动通信成功、自动寻址失败，问题集中在发现或候选地址筛选；若手动也失败，再检查监听端口、防火墙、指纹及信任授权。

### 4.4 同一台电脑：完全不依赖网卡和组播的 mTLS 实验

先在窗口 A、B 按 Ctrl+C 停止之前的节点。保持原数据目录和信任，重新启动：

窗口 A：

```powershell
.\agentcell-windows-amd64.exe start --data .\data-devnode1 --listen 127.0.0.1:8787 --secure-listen 127.0.0.1:9443 --discover=false
```

窗口 B：

```powershell
.\agentcell-windows-amd64.exe start --data .\data-devnode2 --listen 127.0.0.1:8788 --secure-listen 127.0.0.1:9444 --discover=false
```

窗口 C：

```powershell
.\agentcell-windows-amd64.exe send --data .\data-devnode1 --peer $n2.agent_id --to https://127.0.0.1:9444 "hello"
.\agentcell-windows-amd64.exe send --data .\data-devnode2 --peer $n1.agent_id --to https://127.0.0.1:9443 "你好"
```

若端口被占用，换用其他空闲端口，并同步修改 send 地址。这个实验验证安全通信，不验证自动发现；关闭发现时 peers 为空是预期现象。

### 4.5 Windows 网卡与防火墙

```powershell
Get-NetIPConfiguration
Get-NetConnectionProfile
Get-NetAdapter | Format-Table Name, Status, InterfaceIndex
```

- 当前自动模式按照接口索引选择一个启用且支持组播的私有 IPv4 网卡。Hyper-V、WSL、VMware、VPN 等虚拟网卡也可能被选中，导致发布在不期望的网络。对照 LAN online 的 IP 与实际 Wi-Fi/以太网 IP。
- 若自动选择错误，可停止节点后用 `--secure-listen 实际私有IPv4:9443` 显式选择地址，保持默认发现开启；同一台电脑的两个节点需不同端口。这一固定模式不会自动重新绑定。参数使用实际 IP，不要照抄占位文字。
- 在可信私有网络上，允许 Agent Cell 程序使用 mDNS UDP 5353（IPv4 组播 224.0.0.251）与其安全 HTTPS TCP 监听端口。检查 Windows Defender 防火墙程序规则、网络配置文件及第三方防火墙；仅对需要的程序和私有网络范围授权，不关闭整个防火墙，不开放公网端口。安全 TCP 端口默认动态分配。
- 两设备应位于同一支持组播的链路，访客 Wi-Fi、客户端隔离、VLAN、VPN 可能阻断发现。ping 可达不代表 mDNS 可达。IPv6-only、公网地址、链路本地 169.254.x.x 不是当前自动安全寻址支持范围。
- Windows 编译和单元测试已通过 CI，但真实 Windows mDNS 多进程行为仍需实机验证。若持续失败，请提供两个节点的启动日志（只需本地地址、LAN 地址和错误）、info 的公开 ID、两种 peers 输出和网卡列表。不要提交 identity.json、API Key 或其他私密文件。

## 5. 技能系统与能力路由

```powershell
.\agentcell-windows-amd64.exe skills
```

| 技能 ID | 功能 |
|---|---|
| echo | 原样返回文本 |
| text.upper | Unicode 文本转大写 |
| text.sha256 | UTF-8 文本 SHA-256 哈希 |

Echo 配对不自动授予其他技能权限。以 text.upper 为例，双方管理员分别授权：

```powershell
.\agentcell-windows-amd64.exe trust grant-skill --data .\data-devnode1 --peer $n2.agent_id --skill text.upper
.\agentcell-windows-amd64.exe trust grant-skill --data .\data-devnode2 --peer $n1.agent_id --skill text.upper
.\agentcell-windows-amd64.exe send --data .\data-devnode1 --peer $n2.agent_id --skill text.upper "hello 世界"
.\agentcell-windows-amd64.exe call --data .\data-devnode1 --skill text.upper "hello"
```

预期分别返回 HELLO 世界、HELLO。call 需要自动发现可用的、已获本地授权的节点，并验证其 Agent Card；接收方再检查授权。若提交后失败不会自动重试。技能选择采用 Cell 自定义 A2A Metadata 扩展，并非 A2A 标准统一技能调用方法。

撤销某项技能或整个配对：

```powershell
.\agentcell-windows-amd64.exe trust revoke-skill --data .\data-devnode2 --peer $n1.agent_id --skill text.upper
.\agentcell-windows-amd64.exe trust revoke --data .\data-devnode2 --peer $n1.agent_id
```

重新配对不会恢复旧的额外技能权限。本地管理员应串行修改权限。所有节点目前拥有同一编译期技能集合，不支持远程安装代码。

## 6. AI 模型与连续对话

模型为可选模块。默认使用 Agnes OpenAI 兼容 Chat Completions：

| 参数 | 默认值 |
|---|---|
| AGENTCELL_API_BASE | https://apihub.agnes-ai.com/v1 |
| AGENTCELL_MODEL | agnes-3.0-flash |
| AGENTCELL_API_KEY | 无默认值，必须在当前进程环境提供 |

在 PowerShell 中安全输入轮换后的密钥：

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

单次调用可在同一环境下使用 think "你好"；chat 每输入一行并回车就发送一轮。

| 控制台命令 | 功能 |
|---|---|
| /help | 帮助 |
| /status | 保留的问答轮数 |
| /reset | 清空本地上下文 |
| /exit 或 /quit | 退出 |
| Ctrl+C | 终止 |

最多保留 12 组完整问答、48 KiB 文本在内存；错误不改变上下文，退出后不持久化。每次会把保留的上下文发送至配置的外部模型服务，可能产生费用；/reset 不会删除服务商日志。模型不能直接操作网络、执行技能或改变权限。start 不会自动调用模型。Responses、Messages 接口未实现。真实 Agnes API 在开发容器中因 DNS 限制尚未验证；本地 HTTPS 模拟测试已通过。

## 7. CLI 命令速查

| 命令 | 用途 |
|---|---|
| version | 查看版本 |
| init --name NAME --data DIR | 手动创建身份（通常不需要） |
| info --data DIR | 查看公开身份 |
| start --data DIR --name NAME | 启动节点 |
| start --offline | 仅本地运行 |
| peers --data DIR | 即时发现 |
| peers --from HOST:PORT | 查看运行中节点邻居表 |
| trust add / list / revoke | 配对管理 |
| trust grant-skill / revoke-skill | 独立技能授权 |
| send --peer ID MESSAGE | 按 ID 通信 |
| send --peer ID --to HTTPS_URL MESSAGE | 手动安全寻址 |
| send --to HTTP_LOOPBACK MESSAGE | 本地 Echo（无需配对） |
| skills | 列出内置技能 |
| call --skill SKILL MESSAGE | 按能力选择可信节点 |
| think PROMPT | 单轮模型调用 |
| chat | 多轮对话 |

flags 应放在位置参数之前。示例中的 ID、DIR、HOST:PORT 等均为占位符。

## 8. 数据与安全

每个数据目录存放独立的 identity.json（含私钥种子）及 trust/ 权限记录。不要分享 identity.json，不要通过复制数据目录创建新节点；升级时保留原目录以维持身份和信任。Windows 需要适当文件 ACL；本地文件权限是管理边界。mDNS 默认广播公开名称、身份指纹及端点，敏感网络使用 --offline。mTLS 证书基于原有密钥签发，30 天有效期；应在到期前重启以刷新证书。模型 API Key 仅从环境变量读取，不能写入代码、GitHub 或日志。

## 9. 构建、测试与路线图

源码构建需 Go 1.26+：

```sh
go mod verify
go vet -mod=readonly ./...
go test -mod=readonly ./...
go test -mod=readonly -race ./...
go build -mod=readonly -o agentcell ./cmd/agentcell
```

CI 在 Windows、macOS、Linux 运行编译、vet 和单元测试，在 Linux 运行竞态检测及隔离网络命名空间中的真实 IPv4 变更测试，并交叉构建六个平台。Linux 的真实组播与安全通信已验证；Windows/macOS 原生网卡切换、实际睡眠恢复和两台物理设备完整测试仍待补充。

当前版本已包含本地持久化任务运行时（见 [任务指南](docs/TASKS.md)），尚不包含自动任务规划、动态技能学习、多网卡同时服务或跨互联网发现。尚未进行独立安全审计。

技术文档：[协议规格](SPEC.md) · [架构](ARCHITECTURE.md) · [安全](SECURITY.md) · [路线图](ROADMAP.md) · [测试计划](TEST_PLAN.md) · [测试结果](TEST_RESULTS.md) · [模型配置](docs/COGNITION.md)

## 10. 开源许可证


本项目源码采用 [MIT License](LICENSE)。允许使用、修改、分发及商业使用，须保留原版权声明和许可证文本；软件按现状提供，不附带担保。第三方依赖仍遵循各自的许可证，MIT 不替代这些许可要求。

