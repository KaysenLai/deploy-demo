# Go Fiber 真实开源项目样例集

这里收录 5 个基于 Fiber 的开源后端项目与模板，包含官方最小样板、CLI 生产模板、Clean Architecture 参考实现、全栈页面模板和 REST API 样板，供后端工程形态研究、框架识别、构建与部署适配参考。

筛选兼顾 GitHub 星标、开源许可、Fiber 版本、工程入口差异和特征互补性：保留唯一的 Fiber v3 官方样板，同时覆盖无数据库／内存存储、PostgreSQL／MySQL、GORM 多数据库、Kafka 消息消费、服务端渲染页面等形态。

**以下特征已通过 README、依赖配置及关键源码核验。2026-12-11 另对 `gofiber-boilerplate` 完成了本地启动验证（内存存储、`go run app.go -port=:8112`、`GET /api/v1/users` 200）；其余 4 个项目未启动。** 仓库名称中的 "production-ready" 或 "boilerplate" 不代表本样例集对其生产可用性作出保证。

## 项目清单

星标为 2026-12-02 查询时的快照，后续可能变化。fiber-go-template 与 golang-clean-architecture 使用 Apache-2.0，其余项目均为 MIT。

| 本地项目 | 原始 GitHub | Stars | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- |
| [fiber-go-template](fiber-go-template/) | [create-go-app/fiber-go-template](https://github.com/create-go-app/fiber-go-template) | 1,120 | Create Go App CLI 生产模板 | Go 1.24；Fiber v2；`app/` 业务逻辑、`pkg/` 基础设施、`platform/` 数据库与缓存分层；PostgreSQL / MySQL（pgx、sqlx）；Redis；JWT access / refresh 与角色；Swagger、golang-migrate、优雅退出；Dockerfile 输出 scratch 镜像，构建时复制 `.env` |
| [golang-clean-architecture](golang-clean-architecture/) | [khannedy/golang-clean-architecture](https://github.com/khannedy/golang-clean-architecture) | 1,109 | Clean Architecture 双入口参考实现 | Go 1.25；Fiber v2；`cmd/web` HTTP 与 `cmd/worker` Kafka 消费者双入口；GORM + MySQL；Viper + `config.json`；validator、Logrus；`delivery` / `usecase` / `repository` / `gateway` 分层；无 Dockerfile，Web 与 Worker 分开部署 |
| [gofiber-boilerplate](gofiber-boilerplate/) | [gofiber/boilerplate](https://github.com/gofiber/boilerplate) | 502 | 官方最小 Docker 样板 | Go 1.26；唯一的 Fiber v3 样例；根目录 `app.go`；内存切片存储，无真实数据库；`/api/v1/users` 示例；`static` 静态目录；`-port`、`-prod`（prefork）启动参数；多阶段 Dockerfile + Makefile |
| [fiber-boilerplate](fiber-boilerplate/) | [thomasvvugt/fiber-boilerplate](https://github.com/thomasvvugt/fiber-boilerplate) | 284 | 全栈 Web + API 模板 | Go 1.16；Fiber v2；GORM 支持 MySQL / PostgreSQL / SQL Server 并 AutoMigrate；Session 存储可切换 Redis / MySQL / PostgreSQL / SQLite / Memcache；服务端模板 `resources/views`；Laravel Mix 编译前端资源；CSRF、cache、limiter、monitor、pprof 等中间件；Dockerfile 较旧（Go 1.15 + `go run`） |
| [go-fiber-boilerplate](go-fiber-boilerplate/) | [indravscode/go-fiber-boilerplate](https://github.com/indravscode/go-fiber-boilerplate) | 222 | REST API 生产样板 | Go 1.24；Fiber v2；`src/` 下 controller / service / model / router / validation / middleware 分层；GORM + PostgreSQL；JWT access / refresh、邮箱验证、密码重置、Google OAuth2；validator、Swagger、limiter；golang-migrate；Docker Compose（PostgreSQL + app + Adminer）与单元 / 集成测试 |

## 典型特征覆盖

| 维度 | 已覆盖的形态 | 代表项目 |
| --- | --- | --- |
| 工程定位 | 官方最小样板、CLI 生产模板、Clean Architecture 参考、全栈 Web 模板、REST API 样板 | gofiber-boilerplate、fiber-go-template、golang-clean-architecture、fiber-boilerplate、go-fiber-boilerplate |
| Fiber 版本 | v3、v2 | gofiber-boilerplate（v3），其余为 v2 |
| 数据访问 | 内存切片、sqlx（pgx / MySQL）、GORM + MySQL、GORM 多数据库、GORM + PostgreSQL | gofiber-boilerplate、fiber-go-template、golang-clean-architecture、fiber-boilerplate、go-fiber-boilerplate |
| 数据持久化 | 无数据库、PostgreSQL、MySQL、SQL Server、Redis | gofiber-boilerplate、fiber-go-template、golang-clean-architecture、fiber-boilerplate、go-fiber-boilerplate |
| 认证与权限 | JWT access / refresh、角色、邮箱验证 / 密码重置、Google OAuth2、Web Session / CSRF | fiber-go-template、go-fiber-boilerplate、fiber-boilerplate |
| 业务架构 | app / pkg / platform 分层、Clean Architecture、扁平 handlers、MVC 风格、src 分层 | fiber-go-template、golang-clean-architecture、gofiber-boilerplate、fiber-boilerplate、go-fiber-boilerplate |
| 接口形态 | REST、Swagger、OAuth 回调、Kafka 生产 / 消费 | fiber-go-template、go-fiber-boilerplate、golang-clean-architecture |
| 页面与资源 | 无页面、静态目录、服务端模板与前端资源构建 | gofiber-boilerplate、fiber-boilerplate |
| 配置方式 | .env、config.json + Viper、命令行参数 | fiber-go-template、go-fiber-boilerplate、fiber-boilerplate、golang-clean-architecture、gofiber-boilerplate |
| 部署配置 | Dockerfile、Makefile、Docker Compose、无容器配置 | fiber-go-template、gofiber-boilerplate、go-fiber-boilerplate、fiber-boilerplate、golang-clean-architecture |
| 测试与可观测性 | 单元测试、gosec / gocritic / golangci、Logrus、access log、monitor、pprof | fiber-go-template、golang-clean-architecture、gofiber-boilerplate、fiber-boilerplate、go-fiber-boilerplate |

## 入口与工程布局参考

以下路径相对各项目根目录，展示不同的入口与资源组织方式；不是经过运行验证的启动命令。

| 项目 | 入口 / 关键源码 | 识别与构建关注点 |
| --- | --- | --- |
| fiber-go-template | 根目录 `main.go` → `configs.FiberConfig()` / `routes.*`；`pkg/`、`platform/` | 端口 5000；启动前需 `.env`（`SERVER_PORT`、`DB_TYPE=pgx` 或 `mysql`、Redis）；`make docker.run` 会创建 dev-network、Postgres、Redis 并执行迁移；Dockerfile 构建时复制 `.env` |
| golang-clean-architecture | `cmd/web/main.go`（HTTP，默认 `:3000`）；`cmd/worker/main.go`（Kafka 消费者） | 配置在 `config.json`；依赖 MySQL 与 `db/migrations`；Kafka 生产者默认关闭，Worker 需要 Kafka；根目录无 Dockerfile |
| gofiber-boilerplate | 根目录 `app.go` | 默认端口 3000，可用 `-port` / `-prod` 覆盖；数据存内存，重启丢失；静态资源在 `static/public`；Dockerfile 使用 Go 1.27 构建、Alpine 运行 |
| fiber-boilerplate | 根目录 `main.go`；`routes/web.go`、`routes/api.go` | 默认 `:8080`；需 `.env`（DB driver、session provider）；模板与静态资源需与二进制一起部署；前端资源由 Laravel Mix 构建；Dockerfile 为旧式 Go 1.15 + `go run` |
| go-fiber-boilerplate | `src/main.go`；`src/router` 挂载 `/v1` | 端口 3000（`APP_PORT`）；需 `.env` + PostgreSQL；迁移在 `src/database/migrations`；Swagger 仅在非生产环境挂载于 `/v1/docs`；Compose 包含 PostgreSQL 与 Adminer |

## 使用边界

- 只有 gofiber/boilerplate 使用 Fiber v3，其余为 v2；各项目 Go 版本跨度较大（1.16 至 1.27），构建镜像时需分别确认工具链。
- gofiber/boilerplate 没有持久化，仅适合参考最小路由、静态资源与容器形态。
- golang-clean-architecture 的 Kafka 生产者默认关闭；完整消息链路需要 Kafka；Web 与 Worker 是两个独立入口，不能只部署一个二进制覆盖全部功能。
- fiber-boilerplate 最后更新于 2023-03，依赖较旧；默认数据库为 MySQL、Session 为 Redis；页面渲染与静态资源必须一并部署，Dockerfile 不适合直接用于生产。
- fiber-go-template 的 `make docker.run` 依赖 Docker 网络、Postgres、Redis、`swag` 与 `migrate` 命令；Dockerfile 在构建阶段复制 `.env`，未准备该文件会失败。
- go-fiber-boilerplate 的 Dockerfile 同样复制 `.env`；Compose 依赖 `.env` 中的数据库与应用变量及健康检查；Swagger 仅在非生产环境启用。
- 示例中的默认密码、JWT secret、OAuth / SMTP 凭据均为占位值，部署前必须替换。

## 本地检出说明

- 5 个项目以普通源码快照纳入父仓库，不包含上游 `.git`，也不是 Git submodule；无需初始化子模块。
- 最初全部使用 `--depth=1` 浅克隆；当前仅收录本地检出的工作树，不包含上游 Git 历史。
- 真实 `.env` 与本地凭据不纳入提交，示例配置及许可证保留；运行前请按上游说明补齐配置。
- 克隆后已核验远程地址、HEAD、浅克隆状态及干净工作区。`gofiber-boilerplate` 另行完成了本地启动与 `/api/v1/users` 调用；其余项目仍未做运行验证。
- 本文件介绍 `real-examples/go-fiber/` 内的 Fiber 样例；其他语言分类与入口见[上级 README](../README.md)。