# Nextendo 项目结构

根目录的 26 个 *-main 目录为主副本。重复备用包已从仓库中排除。

建议先读 [架构](nextendo-docs-main/ARCHITECTURE.md) 和 [部署说明](nextendo-docs-main/DEPLOYMENT.md)。客户端通过 DNS 定向到服务端，部分流量经 SNI 路由。各游戏服务独立使用 NEX 公共库。

|项目|用途|入口或配置|Go 版本|NEX 依赖|
|---|---|---|---|---|
|[.github](.github-main/)|组织介绍|[profile/README.md](.github-main/profile/README.md)|—|—|
|[animal-crossing-new-horizons](animal-crossing-new-horizons-main/)|游戏服务|[main.go](animal-crossing-new-horizons-main/main.go)|1.23.0|v0.1.4|
|[arms](arms-main/)|游戏服务|[main.go](arms-main/main.go)|1.23.0|v0.1.5-0.20260813125735-967c90247487|
|[baas-jwks](baas-jwks-main/)|签名公钥集|[main.go](baas-jwks-main/main.go)|1.26.4|—|
|[citron-nextendo-ci](citron-nextendo-ci-main/)|构建与打包|[build-citron.sh](citron-nextendo-ci-main/build-citron.sh)|—|—|
|[citron-nextendo](citron-nextendo-main/)|C++ 模拟器|[CMakeLists.txt](citron-nextendo-main/CMakeLists.txt)|—|—|
|[luigis-mansion-3](luigis-mansion-3-main/)|游戏服务|[main.go](luigis-mansion-3-main/main.go)|1.23.0|v0.1.5-0.20260812171819-5bcbc1aa5d88|
|[mario-kart-8-deluxe](mario-kart-8-deluxe-main/)|游戏服务|[main.go](mario-kart-8-deluxe-main/main.go)|1.23.0|v0.1.5-0.20260813125735-967c90247487|
|[mario-strikers](mario-strikers-main/)|游戏服务|[main.go](mario-strikers-main/main.go)|1.23.0|v0.1.4|
|[mario-tennis-aces](mario-tennis-aces-main/)|游戏服务|[main.go](mario-tennis-aces-main/main.go)|1.23.0|v0.1.2|
|[minecraft](minecraft-main/)|游戏服务|[main.go](minecraft-main/main.go)|1.23.0|v0.1.4|
|[nextendo-account](nextendo-account-main/)|账号与好友、会话及在线状态|[main.go](nextendo-account-main/main.go)|1.21|—|
|[nextendo-dashboard](nextendo-dashboard-main/)|监控面板|[main.go](nextendo-dashboard-main/main.go)|1.26|—|
|[nextendo-docs](nextendo-docs-main/)|架构与部署文档|[ARCHITECTURE.md](nextendo-docs-main/ARCHITECTURE.md)|—|—|
|[nextendo-nex](nextendo-nex-main/)|NEX公共库与匹配服务|[server.go](nextendo-nex-main/server.go)|1.23.0|—|
|[nextendo-nncs](nextendo-nncs-main/)|NAT检测|[main.go](nextendo-nncs-main/main.go)|1.21|—|
|[nextendo-site](nextendo-site-main/)|静态网站|[index.html](nextendo-site-main/index.html)|—|—|
|[NextendoNetwork](NextendoNetwork-main/)|项目介绍|[README.md](NextendoNetwork-main/README.md)|—|—|
|[nx-dauth](nx-dauth-main/)|设备与应用认证|[main.go](nx-dauth-main/main.go)|1.21|—|
|[nx-scsi](nx-scsi-main/)|云存档|[main.go](nx-scsi-main/main.go)|1.23|—|
|[Prelude-Nro](Prelude-Nro-main/)|主机端工具|[Makefile](Prelude-Nro-main/Makefile)|—|—|
|[Ryujinx-Nextendo](Ryujinx-Nextendo-main/)|C# 模拟器|[Ryujinx.sln](Ryujinx-Nextendo-main/Ryujinx.sln)|—|—|
|[sni-router](sni-router-main/)|TLS流量路由|[main.go](sni-router-main/main.go)|1.21|—|
|[splatoon-2](splatoon-2-main/)|游戏服务|[main.go](splatoon-2-main/main.go)|1.23.0|v0.1.4|
|[super-mario-maker-2](super-mario-maker-2-main/)|游戏服务|[main.go](super-mario-maker-2-main/main.go)|1.23.0|v0.1.4|
|[super-smash-bros-ultimate](super-smash-bros-ultimate-main/)|游戏服务|[main.go](super-smash-bros-ultimate-main/main.go)|1.23.0|v0.1.4|

## 构建前检查

- 各 Go 模块独立声明版本。游戏服务引用多个 NEX 版本，修改本地公共库前应确认模块解析路径。
- Ryujinx 的 global.json 指定 .NET SDK 10.0.301，允许 latestFeature。
- Citron 的 .gitmodules 中有 23 个路径，其中 23 个为空或缺失。构建前请核对依赖。
- 平台发行包和本机构建产物未纳入仓库。
- 本地构建和运行状态见根目录 README。

