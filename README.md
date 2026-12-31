# NEXTENDO REBORN
很明显因为我懒而且iq不高，readme和所有的东西全靠gpt6.3搞，想骂就骂吧LOL
这是一个以 Windows 本机开发为主的 Nextendo 源码合集。你可以从同一份仓库构建 Ryujinx 客户端，启动本地网站和账号服务，再通过监控面板观察游戏服务。当前已经验证客户端能读取本机配置接口。完整的游戏登录、匹配和跨设备联机仍在调试。

## 从哪里开始

| 想做的事 | 入口 |
| --- | --- |
| 启动官网和游戏服务 | [本地脚本](local/) |
| 修改模拟器、账号登录或 DNS | [Ryujinx Nextendo](Ryujinx-Nextendo-main/) |
| 修改注册、登录和个人资料页面 | [静态网站](nextendo-site-main/) |
| 调试账号、好友、会话和 OAuth | [账号服务](nextendo-account-main/) |
| 调试联机协议和匹配 | [NEX 公共库](nextendo-nex-main/) · [动森服务](animal-crossing-new-horizons-main/) |
| 查看全部 26 个项目 | [项目结构](PROJECT_STRUCTURE.md) · [架构说明](nextendo-docs-main/ARCHITECTURE.md) |

## 在 Windows 上运行

在 PowerShell 中执行以下命令。建议使用普通用户权限。构建服务端需要 Python 3.12、Go 1.26.4 和 Python 的 cryptography 包。构建模拟器另需 .NET 10 SDK，已测试版本为 10.0.301。首次构建需要联网下载依赖。

~~~powershell
git clone https://github.com/ui26/NEXTENDO-REBORN.git
cd NEXTENDO-REBORN
python -m pip install cryptography
python local/build.py
python local/start.py
~~~

构建脚本会在 local 目录生成 Go 项目的工作副本，将游戏服务指向仓库中的 nextendo-nex，并为本地监听调整地址。启动脚本会生成本机专用密钥和自签名证书。请保留这些文件，不要公开或提交它们。

| 服务 | 本地地址 | 用途 |
| --- | --- | --- |
| 官网 | [127.0.0.1:18080](http://127.0.0.1:18080/) | 注册本地账号。回环地址下不加载 Turnstile |
| 健康检查 | [API](http://127.0.0.1:18080/api/health) | 正常时返回 {"ok":true} |
| 监控面板 | [127.0.0.1:18090](http://127.0.0.1:18090/) | 查看已接入面板的游戏服务 |
| SNI 路由 | TCP 443 | 按域名转发到游戏认证服务 |
| 游戏服务 | TCP 18440–18449、60003–60012 | 认证与游戏会话 |
| NAT 检测 | UDP 10025、10125 | 本机由路易吉洋馆 3 进程提供 |

启动前请检查端口占用。脚本会跳过部分已占用的端口。遇到连接问题时，先查 local/sni-router/run.log 和对应游戏目录的 run.log。停止本地服务请在仓库根目录执行以下命令。

~~~powershell
./local/stop.ps1
~~~

## 构建本地版 Ryujinx

~~~powershell
./Ryujinx-Nextendo-main/build-local.ps1
./Ryujinx-local/Ryujinx.exe
~~~

本地版将网站、账号 API 和 OAuth 指向 http://127.0.0.1:18080，游戏和 NAT 地址默认使用 127.0.0.1。登录凭据和服务器设置使用独立文件。首次启动请使用本地账号登录。管理员权限启动会记录警告并继续运行。发布目录包含运行时，请保留整个目录。

## 游戏服务和配套项目

仓库包含集合啦！动物森友会、马里奥赛车 8 豪华版、喷射战士 2、任天堂明星大乱斗、Minecraft、ARMS、路易吉洋馆 3、马里奥激战前锋、马里奥网球和超级马里奥制造 2 的服务源码。各目录的 main.go 是排查入口。服务启动成功不代表游戏所有功能可用。

- 设备认证、云存档和公钥服务分别见 [nx-dauth](nx-dauth-main/)、[nx-scsi](nx-scsi-main/) 和 [baas-jwks](baas-jwks-main/)。本地脚本未启动这三项。部分认证域名可能落入动森默认路由，仍需适配。
- [Citron](citron-nextendo-main/) 的原始源码包缺少 23 个子模块内容。另附 [构建脚本](citron-nextendo-ci-main/) 和 [Prelude 主机端工具](Prelude-Nro-main/)。
- ACNHRecomp 只有本地启动辅助脚本，客户端需自行提供。可通过 ACNH_RECOMP_DIR 指定其安装目录。
- 单机回环环境无法验证跨网络 NAT 穿透。多机部署前请阅读[部署说明](nextendo-docs-main/DEPLOYMENT.md)，另行配置地址、证书与访问控制。

## 源码与许可

各子项目保留各自的许可证和署名。使用、修改或再分发前，请查看对应目录的 LICENSE 或 LICENSE.md。部分组件采用 PolyForm Shield 许可，详见[网站许可](nextendo-site-main/LICENSE.md)。

仓库不包含游戏、主机固件、个人密钥、账号数据或玩家存档。SDK、运行日志、重复下载包和本机构建输出也不纳入版本控制。
