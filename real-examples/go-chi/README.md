# Go Chi 真实开源项目样例集

这里收录 5 个基于 `go-chi/chi` 的开源 Go 后端项目，包含生产级 API 样板、分层架构 starter kit、可裁剪功能模板、真实 Pastebin 应用和经典最小化骨架，供后端工程形态研究、框架识别、构建与部署适配参考。

筛选兼顾 GitHub 星标、开源许可、工程入口差异和特征互补性：既有面向 API 生产的 boilerplate，也有可直接部署的真实应用；数据库、认证方式、配置方式和部署形态均刻意错开，避免 5 个项目形态重复。

**以下特征已通过 README、`go.mod`、Dockerfile 及关键源码静态核验；未安装依赖、运行应用或验证部署。** 仓库名称中的 "boilerplate" / "template" 不代表本样例集对其生产可用性作出保证。

## 项目清单

星标为 2026-12-02 查询时的快照，后续可能变化。除 `spacebin` 使用 Apache-2.0、`go8` 未声明许可证外，其余项目均为 MIT。

| 本地项目 | 原始 GitHub | Stars | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- |
| [go-base](go-base/) | [dhax/go-base](https://github.com/dhax/go-base) | 1,692 | 生产级 REST API 样板 | Go 1.26；chi v5 + chi 中间件；Viper 配置、Cobra 子命令（`serve` / `migrate`）；Bun + PostgreSQL 与迁移；JWT（jwx）access / refresh、免密邮件登录、admin / app 路由分组；Logrus、CORS、ozzo-validation、HTML 邮件；Dockerfile + Compose（应用 + postgres:17） |
| [go8](go8/) | [gmhafiz/go8](https://github.com/gmhafiz/go8) | 499 | 分层架构 API starter kit | Go 1.27；chi v5；handler → 业务逻辑 → 数据访问分层与依赖注入；sqlx + ent 两种数据访问；PostgreSQL（默认）/ MySQL；goose 迁移、Redis 缓存；cookie session 认证；Swagger、CORS、validator；OpenTelemetry（Grafana / Prometheus / Loki / Jaeger）；Taskfile、dockertest + e2e；distroless Dockerfile 与 Compose |
| [go-rest-template](go-rest-template/) | [antoniopaya22/go-rest-template](https://github.com/antoniopaya22/go-rest-template) | 176 | 可裁剪功能模板 | Go 1.26；chi v5；内嵌 OpenAPI 3.1 契约并在运行时校验；JWT access / refresh + RBAC；pgx（PostgreSQL）与 modernc SQLite 双驱动；goose 迁移；Prometheus 指标、OpenTelemetry tracing、按 IP 限流；`tools/init` 可删除未用模块、`tools/scaffold` 生成资源；Helm、devcontainer、多阶段 distroless Dockerfile |
| [spacebin](spacebin/) | [lukewhrit/spacebin](https://github.com/lukewhrit/spacebin) | 166 | 真实 Pastebin 应用 | Go 1.26；chi v5；服务端渲染 + 内嵌模板/静态资源；SQLite（默认）/ PostgreSQL / MySQL，迁移内嵌并随启动执行；Basic Auth、账号体系与会话；按 IP 限流、CSP、安全响应头；Chroma 语法高亮、Markdown 阅读视图、加密粘贴、集合；zerolog、ozzo-validation、caarlos0/env；Dockerfile |
| [go-starter-kit](go-starter-kit/) | [qreasio/go-starter-kit](https://github.com/qreasio/go-starter-kit) | 116 | 经典最小化骨架 | Go 1.14；chi v4；遵循 golang-standards 目录布局与 SOLID 分层；MySQL + sqlx；golang-migrate 迁移、数据 seed；YAML 配置 + 环境变量；zap、validator、统一错误处理；分页与版本化路由；Makefile、Dockerfile + Compose；sqlmock 单测、testcontainers 集成测试；独立 admin CLI |

## 典型特征覆盖

| 维度 | 已覆盖的形态 | 代表项目 |
| --- | --- | --- |
| 工程规模 | 生产样板、分层 starter kit、可裁剪模板、真实应用、最小化骨架 | go-base、go8、go-rest-template、spacebin、go-starter-kit |
| 数据访问 | Bun ORM、sqlx、ent、pgx、database/sql | go-base、go8、go-rest-template、spacebin、go-starter-kit |
| 数据持久化 | PostgreSQL、MySQL、SQLite、Redis | go-base、go8、go-rest-template、spacebin、go-starter-kit |
| 认证与权限 | JWT access / refresh、免密邮件登录、cookie session、RBAC、Basic Auth | go-base、go8、go-rest-template、spacebin |
| 业务架构 | 扁平 handler + 服务分层、handler / 业务 / store 分层、Cobra CLI 嵌入、init / scaffold 工具 | go-base、go8、go-rest-template、go-starter-kit |
| 接口形态 | REST、Swagger、OpenAPI 3.1 运行时校验、服务端渲染页面 | go8、go-rest-template、spacebin |
| 配置方式 | 环境变量 + Viper、 `.env` + envconfig、YAML、纯环境变量 | go-base、go8、go-rest-template、spacebin、go-starter-kit |
| 部署配置 | Dockerfile、Docker Compose、Helm、distroless、Makefile / Taskfile | go-base、go8、go-rest-template、spacebin、go-starter-kit |
| 可观测性与测试 | OpenTelemetry、Prometheus、Jaeger / Grafana、dockertest / e2e、testcontainers、sqlmock | go8、go-rest-template、go-starter-kit |

## 入口与工程布局参考

以下路径相对各项目根目录，展示不同的入口与资源组织方式；不是经过运行验证的启动命令。

| 项目 | 入口 / 关键源码 | 识别与构建关注点 |
| --- | --- | --- |
| go-base | 根目录 `main.go` → `cmd.Execute()`；`cmd/serve.go` 注册 `serve` | 默认端口 3000；启动前需复制 `.env.example` 为 `.env` 并设置 `AUTH_JWT_SECRET`；先执行 `go run main.go migrate` 再 `go run main.go serve`；Docker Compose 需先启动 postgres 并跑迁移 |
| go8 | `cmd/go8/main.go` → `server.New()` / `Init()` / `Run()` | 默认端口 3080；配置来自环境变量或 `.env`（`env.example`）；默认 PostgreSQL，Redis / OTel 可选；任务用 `Taskfile.yml`，无 Makefile；Dockerfile 使用 distroless 静态镜像 |
| go-rest-template | `cmd/api/main.go`；迁移入口 `cmd/migrate` | 默认端口 8080，指标端口 9090；`make run` 默认使用 SQLite（`data/`），Compose 可切 PostgreSQL；`tools/init` 会改写模块路径并删除未选功能；OpenAPI 文档与迁移均内嵌进二进制；自带容器 healthcheck |
| spacebin | `cmd/spacebin/main.go` → `config.Load()` / `openDatabase()` / `server.NewServer()` | 默认端口 9000，环境变量前缀 `SPIRIT_`；`SPIRIT_CONNECTION_URI` 选择 `sqlite://...`、PostgreSQL 或 MySQL；迁移在启动时执行；页面模板与静态资源通过 `embed` 打包 |
| go-starter-kit | `cmd/main.go` → `server.Routing()` / `server.Start()`；`cmd/admin` 为独立 CLI | 默认端口 8080；配置由 `-config` 指向 YAML（默认 `./config/local.yaml`），Compose 用 `APP_DSN` 覆盖；依赖 MySQL，需先迁移与 seed；Dockerfile 名为 `dockerfile.api` |

## 使用边界

- 这 5 个样本覆盖常见 chi 工程形态，但不穷尽所有 ORM、消息队列、Serverless 或云原生部署组合。
- `gmhafiz/go8` 仓库未声明 LICENSE，代码仅可作本地研究参考；其模块路径为 `codeberg.org/gmhafiz/go8`，GitHub 为镜像仓库。其余项目许可证见各自 `LICENSE`。
- `qreasio/go-starter-kit` 最后更新于 2020-08，基于 Go 1.14 与 chi v4；保留它是为了覆盖经典 golang-standards 布局、MySQL + sqlx 和独立 admin CLI，不代表推荐生产选型。
- `dhax/go-base` 依赖 PostgreSQL，且必须配置 `AUTH_JWT_SECRET`；免密登录在未配置 SMTP 时会把登录 token 打印到终端。
- `antoniopaya22/go-rest-template` 默认使用 SQLite，可直接本地启动；切换到 PostgreSQL 需使用 Compose 或补齐连接配置；`tools/init` 属于一次性改造工具，会修改源码结构。
- `lukewhrit/spacebin` 默认 SQLite，也支持 PostgreSQL / MySQL；生产部署通常需要配置反向代理、可信代理 CIDR、限流与 CSP。
- 所有源码仅作研究参考。执行安装、启动、迁移或部署前，应审查上游脚本、配置与示例凭据。

## 本地检出说明

- 5 个项目以普通源码快照纳入父仓库，不包含上游 `.git`，也不是 Git submodule；无需初始化子模块。
- 最初全部使用 `--depth=1` 浅克隆；当前仅收录本地检出的工作树，不包含上游 Git 历史。
- 真实 `.env` 与本地凭据不纳入提交，示例配置及已有许可证保留；go8 未声明许可证，收录不代表获得再分发或商用许可。
- 克隆后已核验远程地址、HEAD、浅克隆状态及干净工作区；该核验不包含依赖解析、应用启动、接口测试或部署测试。
- 本文件介绍 `real-examples/go-chi/` 内的 chi 样例；其他语言分类与入口见[上级 README](../README.md)。