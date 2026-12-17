# Go Echo 真实开源项目样例集

这里收录 1 个基于 `labstack/echo` 的开源 Go 后端项目，作为 Echo 框架的分层 REST API 工程样本，供框架识别、构建与云函数运行时适配参考。

与 `go-chi/`、`go-fiber/` 两个分类不同，本目录的项目**已完成本地改造与实际启动验证**：MySQL 改为 SQLite、Google OIDC 改为可禁用桩，并通过真实 HTTP 请求验证了健康检查、Swagger 文档、注册 / 登录、JWT 鉴权与 posts CRUD。

## 项目清单

星标为 2026-12-11 查询时的快照，后续可能变化。

| 本地项目 | 原始 GitHub | Stars | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- |
| [golang-echo-boilerplate](golang-echo-boilerplate/) | [nix-united/golang-echo-boilerplate](https://github.com/nix-united/golang-echo-boilerplate) | 337 | 生产型 Echo API 骨架 | Echo v4.13.4；分层结构（handlers → services → repositories → models）；GORM 1.31 + MySQL（本地改 SQLite）；goose 迁移；注册 / 登录 / refresh JWT（echo-jwt）；ozzo-validation；Swagger UI（echo-swagger）；Google OIDC 登录（本地禁用）；slog + trace 中间件；环境变量配置；Dockerfile + Compose |

## 典型特征覆盖

| 维度 | 已覆盖的形态 | 代表项目 |
| --- | --- | --- |
| 工程规模 | 中型分层工程（`cmd` / `internal/{config,db,models,repositories,requests,responses,services,server}`） | golang-echo-boilerplate |
| 数据访问 | GORM v2 + repository 层封装 | golang-echo-boilerplate |
| 数据持久化 | MySQL（上游）/ SQLite（本地改造）；goose 迁移（上游） | golang-echo-boilerplate |
| 认证与权限 | JWT access / refresh、Bearer 中间件、OIDC 第三方登录 | golang-echo-boilerplate |
| 接口形态 | REST、Swagger、结构化错误响应、参数校验 | golang-echo-boilerplate |
| 配置方式 | 纯环境变量（`caarlos0/env`）+ 可选 `.env` | golang-echo-boilerplate |
| 可观测性 | `log/slog` 请求日志、trace ID、请求体调试中间件 | golang-echo-boilerplate |
| 部署配置 | Dockerfile、Compose、GitHub Actions、Makefile | golang-echo-boilerplate |

## 入口与工程布局

路径相对项目根目录；启动命令已在本地验证。

| 项目 | 入口 / 关键源码 | 识别与构建关注点 |
| --- | --- | --- |
| golang-echo-boilerplate | `cmd/service/main.go` → `config` → `db.NewGormDB` → `routes.ConfigureRoutes` → `server.Start` | 默认端口 7788（本地脚本用 8109）；配置全部来自环境变量；SQLite 下由 `AutoMigrate` 建表；未配置 `OPEN_ID_CLIENT_ID` 时跳过 OIDC 联网发现；未匹配路由会先经过 JWT 兜底中间件，未带 token 时返回 401 而非 404 |

## 使用边界

- 上游 `.gitignore` 忽略 `docs/` 但 `main.go` 直接 `import` 该包，仓库原样无法编译；本地提供手写最小 Swagger 桩，`paths` 为空，UI 可打开但无接口列表，需要完整文档请执行 `swag init`。
- goose 迁移脚本是 MySQL 专用 DDL，SQLite 下改用 GORM `AutoMigrate`，两者 schema 存在差异（时间戳默认值、外键级联）。
- 为减小依赖体积，本地移除了 `go.mod` 的 `tool` 段（golangci-lint / goose / mockgen），`make lint` 不可用；`tests/integration` 依赖 testcontainers + Docker，未运行。
- Google OAuth 路由存在但本地恒返回 400；恢复需要设置 `OPEN_ID_CLIENT_ID` 并能访问 `accounts.google.com`。
- 详细改造清单、环境变量与真实测试输出见 [golang-echo-boilerplate/LOCAL-RUN.md](golang-echo-boilerplate/LOCAL-RUN.md)。

## 本地检出说明

- 以普通源码快照纳入父仓库，不包含上游 `.git`，也不是 Git submodule；最初使用 `--depth=1` 浅克隆。
- 真实 `.env` 不纳入提交；JWT 密钥由 `run-local.sh` 以本地默认值注入，不可用于任何共享环境。
- `runtime/echo.db` 为运行期产物，已在项目内 `.gitignore` 中忽略。
- 本文件介绍 `real-examples/go-echo/` 内的 Echo 样例；其他框架分类见[上级 README](../README.md)。
