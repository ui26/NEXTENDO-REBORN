# NEXTENDO REBORN

**在 Windows 上构建 Ryujinx 客户端，运行本地账号服务，并调试游戏联机请求。**

仓库汇集了 Nextendo 的 26 个子项目，包含模拟器、网站、账号系统、NEX 协议库和 10 个游戏服务。默认启动方案面向 Windows x64 单机开发，网站、账号 API 和游戏服务都使用本机回环地址。

[快速开始](#快速开始) · [日常操作](#日常操作) · [服务与端口](#服务与端口) · [故障排查](#故障排查) · [源码索引](PROJECT_STRUCTURE.md)

> [!WARNING]
> **请勿为本项目添加 Nintendo Switch 2（NS2）支持。** 为降低收到 DMCA 下架通知的风险，本项目不接受引入 NS2 支持的合并请求。维护分支或衍生版本时，也请遵循这一原则。

> [!IMPORTANT]
> **当前验证范围**　已在 Windows 上构建并启动 Ryujinx，确认客户端能从本机读取配置。账号注册接口、游戏服务 TLS 握手和 UDP 探测已分别测试。完整的游戏登录、匹配、跨设备联机仍待验证。

## 快速开始

在 PowerShell 中执行以下命令。建议以普通用户身份运行。首次构建需要联网下载依赖。

| 工具 | 已测试版本 | 用途 |
| --- | --- | --- |
| Git | Windows 版 | 获取源码 |
| Python | 3.12 | 本地启动器及证书生成 |
| Go | 1.26.4 | 编译后端与游戏服务 |
| .NET SDK | 10.0.301 | 仅构建 Ryujinx 时需要，版本见 [global.json](Ryujinx-Nextendo-main/global.json) |

### 1. 获取源码并启动服务

~~~powershell
git clone https://github.com/ui26/NEXTENDO-REBORN.git
cd NEXTENDO-REBORN
python -m pip install cryptography
python local/build.py
.\Start-Nextendo.cmd --services-only
~~~

构建脚本将 Go 项目复制到 local 目录，调整监听地址，并让游戏服务使用仓库中的 NEX 库。首次启动会在本机生成密钥和自签名证书。

### 2. 验证服务并创建账号

~~~powershell
Invoke-RestMethod http://127.0.0.1:18080/api/health
Invoke-RestMethod http://127.0.0.1:18090/healthz
~~~

账号接口应返回 **ok = True**，监控面板应返回 **ok**。打开[本地注册页](http://127.0.0.1:18080/register)创建账号，再访问[监控面板](http://127.0.0.1:18090/)查看已接入的游戏服务。

### 3. 构建并启动 Ryujinx（可选）

只开发网站或后端时可以跳过此步。以下命令从仓库根目录执行。

~~~powershell
.\Ryujinx-Nextendo-main\build-local.ps1
.\Ryujinx-local\Ryujinx.exe
~~~

本地版将网站、账号 API 和 OAuth 指向同一地址 http://127.0.0.1:18080，并使用独立的本地登录凭据。用刚创建的账号登录即可。启动日志中应出现以下记录。

~~~text
Local Nextendo endpoint: http://127.0.0.1:18080
~~~

发布目录包含 .NET 运行时及原生依赖。移动程序时请保留整个 Ryujinx-local 目录。

## 日常操作

| 操作 | 在仓库根目录执行 | 行为 |
| --- | --- | --- |
| 启动完整环境 | `.\Start-Nextendo.cmd` | 启动服务，检查端口和健康接口，打开网站及已构建的 Ryujinx |
| 只启动后端 | `.\Start-Nextendo.cmd --services-only` | 保持浏览器和模拟器关闭 |
| 查看构建产物 | `.\Start-Nextendo.cmd --check` | 显示服务程序数量及模拟器是否存在，不启动进程 |
| 停止后台服务 | `.\Stop-Nextendo.cmd` | 按进程编号和可执行文件路径停止服务，模拟器需另行退出 |

修改 Go 源码后，先停服，再运行 `python local/build.py` 并重新启动。请在根目录对应的 `*-main` 源码目录中修改，local 下的工作副本会在构建时更新。

## 服务与端口

| 组件 | 本地端口 | 职责 |
| --- | --- | --- |
| [网站](nextendo-site-main/) 与 [账号服务](nextendo-account-main/) | TCP 18080 | 静态页面、账号、OAuth、好友与会话 |
| [监控面板](nextendo-dashboard-main/) | TCP 18090 | 汇总已接入服务的状态 |
| 游戏统计接口 | TCP 18100–18109 | 各游戏的独立统计数据 |
| [SNI 路由](sni-router-main/) | TCP 443 | 根据 TLS 主机名选择认证服务 |
| 游戏认证与会话 | TCP 18440–18449、60003–60012 | 各游戏分别监听认证端口和会话端口 |
| NAT 探测 | UDP 10025、10125 | 默认由路易吉洋馆 3 进程提供，避免重复绑定 |
| [超级马里奥制造 2](super-mario-maker-2-main/) | TCP 60078 | 关卡存储接口 |

以[集合啦！动物森友会](animal-crossing-new-horizons-main/)为例，客户端先连接 443，路由将对应的认证请求转发到 18443。认证成功后，客户端再连接 60006。排查时可沿这条路径逐段检查。

**默认启动范围**　[设备认证](nx-dauth-main/)、[云存档](nx-scsi-main/)和 [BAAS 公钥服务](baas-jwks-main/)需要单独配置。当前 SNI 路由将未识别的域名默认转发到动森认证端口，其他协议的请求可能因此失败。

## 故障排查

| 现象 | 优先检查 |
| --- | --- |
| 启动器提示端口不可用 | 查看对应服务的 `local/<服务名>/run.log`。用 `Get-NetTCPConnection -LocalPort 443` 检查端口归属 |
| 注册或登录仍跳转到原站 | 确认运行的是 Ryujinx-local 目录中的程序，并核对启动日志中的地址。先退出已运行的其他 Ryujinx 实例 |
| 官网正常，游戏认证失败 | 先查 `local/sni-router/run.log` 中的域名和转发目标，再查游戏服务日志。另行核对证书信任与账号绑定 |
| 监控面板没有显示全部游戏 | 默认面板只接入部分统计接口，完整的服务顺序和端口分配见 [start.py](local/start.py) |
| 修改服务端代码后没有生效 | 停服并重新构建，检查 [build.py](local/build.py) 是否成功生成对应的 server.exe |

## 开发与部署

- **模拟器**　[Ryujinx](Ryujinx-Nextendo-main/) 为当前验证过的客户端。[Citron](citron-nextendo-main/) 原始快照缺少 23 个子模块内容，构建前需补齐依赖。
- **联机服务**　从 [NEX 公共库](nextendo-nex-main/) 和[项目结构](PROJECT_STRUCTURE.md)查找协议实现与游戏入口。ACNHRecomp 仅提供[启动辅助脚本](local/ACNHRecomp-Local.cmd)，需自行提供客户端并设置 `ACNH_RECOMP_DIR`。
- **多机部署**　参阅[架构说明](nextendo-docs-main/ARCHITECTURE.md)和[部署指南](nextendo-docs-main/DEPLOYMENT.md)。单机回环测试无法验证真实网络中的 NAT 穿透。

> [!WARNING]
> 本机注册和登录页在回环地址下跳过 Turnstile。请勿直接将开发服务暴露到公网。切换部署环境前请重新配置域名、证书、访问控制和密钥。不要提交 local 目录中的私钥、账号数据、令牌或日志。

## 来源与许可

**源码来源**　本仓库以 [@\_\_nyoka 在 X 上分享的 Nextendo 源码](https://x.com/__nyoka/status/2131106426215178589) 为基础，整理了各子项目，并加入本地构建脚本和客户端适配。

各子项目保留原有署名和许可条款。修改、使用或再分发前，请查阅对应目录中的许可证。部分组件采用 PolyForm Shield，详见[网站许可](nextendo-site-main/LICENSE.md)。

本仓库的源码整理、部分本地适配和中文文档使用了 AI 辅助。游戏、系统固件与个人密钥需由使用者自行准备。

## ACNH 本地联机测试记录

本机测试使用《集合啦！动物森友会》3.0.3。账号登录、开岛、密码搜岛和 UDP 打洞均有成功记录。**跨客户端和双 Ryujinx 测试仍出现 2618-0502，尚未验证成功登岛。**

- 使用仓库的本地构建流程更新服务端，确保动森服务引用同一份 nextendo-nex 源码。更新前请先关岛并备份存档。
- ACNH-Recomp 启动器目录可通过环境变量 `ACNH_RECOMP_DIR` 指定。安装 Python 的 `cryptography` 包并启动本地服务后，运行 `local\ACNHRecomp-Local.cmd --check` 检查 TLS、公钥、账号服务和启动器路径。
- 同机测试可在 `local/acnh-peer.local` 中填写本机实际网卡的私有 IPv4 地址。该文件仅供本机使用，修改后需重启动森后端。
- Ryujinx 诊断选项默认关闭。按进程设置 `NEXTENDO_UDP_TRACE=1` 可记录 UDP 端口和包长，`NEXTENDO_ACNH_POLL_TEST=1` 可试用短轮询调整。仅在独立测试实例中使用这些选项。
- 双实例请分别指定独立的 `--root-data-dir` 目录，使用不同的联机账号。不要同时打开同一份存档。
