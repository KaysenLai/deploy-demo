# Go net/http 真实开源项目样例集

这里收录基于 Go 标准库 `net/http`（`http.ServeMux` / 直接实现 `http.Handler`，不使用 Gin、Echo、Chi、Fiber 等第三方框架）的开源后端 Boilerplate，供后端工程形态研究、框架识别、构建与部署适配参考。

当前收录 1 个已完成**本地实跑验证**的项目：删除外部 Postgres 依赖、改为 SQLite 后，服务在本机独立启动并通过 HTTP 调用验证。具体命令、改动与测试输出见各项目内 `LOCAL-RUN.md`。

## 项目清单

星标与许可证为 2026-12-11 通过 `gh api` 查询的快照，后续可能变化。

| 本地项目 | 原始 GitHub | Stars | License | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- | --- |
| [ardanlabs-service](ardanlabs-service/) | [ardanlabs/service](https://github.com/ardanlabs/service) | 4,144 | Apache-2.0 | 生产级分层服务 starter kit（Kubernetes 教学配套） | Go 1.27；**net/http `ServeMux` 自研轻框架**（`foundation/web`）；app / business / domain / foundation 分层，store 接口化；JWT（RSA，Auth 服务 + Sales 服务拆分）、OPA 授权规则、请求中间件（日志 / 错误 / 指标 / panic 恢复 / OTel）；pgx + sqlx + darwin 迁移；OTel（Tempo）、expvar、pprof debug 端口；`api/tooling/admin` 管理 CLI；Kubernetes / Helm / Compose / Docker 全套部署资产 |

## 典型特征覆盖

| 维度 | 已覆盖的形态 | 代表项目 |
| --- | --- | --- |
| HTTP 层 | 标准库 `http.ServeMux` + 自定义 `App`（实现 `http.Handler`）、路径参数、方法路由、统一 Encoder | ardanlabs-service |
| 工程结构 | 四层架构（app/sdk + business/domain + foundation）、domain store 接口、扩展装饰器 | ardanlabs-service |
| 认证鉴权 | 独立 Auth 服务签发 JWT、Bearer/Basic 中间件、OPA 规则（admin/user 角色） | ardanlabs-service |
| 数据访问 | pgx + sqlx、事务、darwin 迁移；**本次新增 SQLite（modernc，纯 Go）实现** | ardanlabs-service |
| 可观测性 | OTel trace 中间件、expvar、`/debug/pprof/`、结构化日志 | ardanlabs-service |
| 后台任务 / 工具 | 迁移、种子、建用户、查用户、生成密钥/令牌的管理 CLI | ardanlabs-service |
| 部署形态 | Kubernetes / Helm / Compose / Dockerfile（本地验证时已绕过，免 Docker 启动） | ardanlabs-service |

## 入口与工程布局参考

路径相对项目根目录；启动方式以 `LOCAL-RUN.md` 为准（下表为源码入口）。

| 项目 | 入口 / 关键源码 | 识别与构建关注点 |
| --- | --- | --- |
| ardanlabs-service | `api/services/sales/main.go`（API，默认 :3000，debug :3010）、`api/services/auth/main.go`（JWT 签发，默认 :6000）、`api/tooling/admin/main.go`（migrate / seed / useradd） | 路由在 `api/services/sales/build/` 与 `app/domain/*/route.go`；HTTP 框架在 `foundation/web/web.go`；本次改造后用 `run-local.sh` 启动到 `0.0.0.0:8110`（debug `8111`），`run-local-auth.sh` 启动 Auth 到 `:6000` |

## 本地检出与验证说明

- 源码以普通快照纳入父仓库：`git clone --depth=1` 后删除 `.git`，**不包含上游 Git 历史，也不是 Git submodule**；同时删除上游 `vendor/`（新增 SQLite 依赖后 vendor 一致性失效），由 `go mod download` 重新拉取。
- 保留 `LICENSE`、`README.md` 与上游部署资产；未提交任何真实 `.env`、密钥文件或数据库文件（`data/` 已加入 `.gitignore`）。
- 本次与前两批样例不同：**已实际安装依赖、执行迁移、后台启动服务并逐项 curl 验证**，端口 8110，超时 90s 内就绪，验证后已停止进程并确认端口释放。真实输出见 `ardanlabs-service/LOCAL-RUN.md`。
- 验证范围是"应用可启动 + HTTP 可调用通 + SQLite 可读可写"，不代表上游测试套件全部通过；Auth 服务需单独启动才能访问受 JWT 保护的 `/v1/*` 业务接口。
- 所有源码仅作研究参考。执行安装、启动、迁移或部署前，应审查上游脚本、配置与示例凭据（种子用户密码沿用上游示例，仅为本地演示）。
