# Python Litestar 真实开源项目样例集

这里收录 1 个基于 `litestar-org/litestar` 的开源 Python 后端项目，为 Litestar 官方维护的全栈参考应用，用于研究 Litestar 生态下的插件组合、异步 SQLAlchemy 数据层、OpenAPI 契约、会话安全与后台队列的工程形态，并验证可在本地脱离 PostgreSQL / Redis 独立启动。

筛选以 GitHub 星标、开源许可、维护活跃度和生态代表性为准：搜索 `litestar boilerplate` / `litestar template` 的候选多为 0–11 stars 的个人仓库，`litestar-org/litestar-fullstack` 以 629 stars、官方组织维护、近 3 日内有提交成为唯一满足“主流有代表性”条件的项目。

与 Go 分类不同，本目录中的项目**已在本地实际安装依赖、执行迁移、启动服务并完成 HTTP 调用验证**，真实输出见各项目 `LOCAL-RUN.md`。

## 项目清单

星标为 2026-12-11 查询时的快照，后续可能变化。

| 本地项目 | 原始 GitHub | Stars | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- |
| [litestar-fullstack](litestar-fullstack/) | [litestar-org/litestar-fullstack](https://github.com/litestar-org/litestar-fullstack) | 629 | 官方全栈参考应用 | Python ≥3.11（本地用 3.12）；Litestar 2.25 + Advanced Alchemy（SQLAlchemy 2 异步）+ Alembic；`litestar-security`（会话 / API Key / MFA / Passkey / CSRF）、`litestar-queues`（SQLAlchemy 队列后端 + ASGI 内置 worker）、`litestar-mcp`、`litestar-vite`、`litestar-email`、`litestar-granian`；React + Vite 前端；默认 PostgreSQL，可切 SQLite（异步 `aiosqlite`）；MIT |

## 典型特征覆盖

| 维度 | 覆盖情况 | 说明 |
| --- | --- | --- |
| 工程组织 | 插件化装配 | `app/server/plugins.py` 按顺序组装 11 个官方插件；`app/domain/*` 按 accounts / admin / teams / tags / system 划分 |
| 数据访问 | 异步 SQLAlchemy 2 + Repository/Service | Advanced Alchemy 的 `SQLAlchemyAsyncConfig`、`before_send_handler="autocommit"`；Alembic 迁移（24 张表） |
| 数据持久化 | PostgreSQL / SQLite | 上游默认 `postgresql+asyncpg`；本地样例切 `sqlite+aiosqlite`，代码对 sqlite 自动启用 NullPool |
| 认证与权限 | 会话 + API Key + MFA + Passkey + OAuth | `litestar-security`；`Principal` / `SecurityContext`、CSRF、role/team 权限守卫 |
| 后台任务 | 内置队列（无外部 broker） | `litestar-queues` 的 SQLAlchemy 后端；ASGI 内嵌 worker + `local` 执行后端，SSE/WebSocket 任务事件流 |
| 接口形态 | OpenAPI 3.1 + Problem Details + MCP | `/schema`（Scalar UI）、`/schema/openapi.json`；错误统一 `application/problem+json`；`/mcp` 暴露工具与资源 |
| 前端 | React + Vite（SPA） | `litestar-vite` 集成；未构建时使用内置兜底 `index.html`，API 不受影响 |
| 配置与部署 | 纯环境变量 + .env | `AppSettings` / `DatabaseSettings` / `QueueSettings` 等 dataclass 从环境变量读取；Dockerfile、Docker Compose、Granian |

## 入口与工程布局参考

路径相对 `litestar-fullstack/`。

| 关注点 | 路径 | 说明 |
| --- | --- | --- |
| 一键本地启动 | `run-local.sh` | `uv venv --python 3.12 .venv` → `uv pip install -e .` + `aiosqlite` → 生成 `.env` → Alembic 迁移 → `app run --host 0.0.0.0 --port 8105` |
| ASGI 入口 | `src/py/app/server/asgi.py` | `create_app()` → `Litestar(plugins=[ApplicationCore()])` |
| 插件装配 | `src/py/app/server/plugins.py`、`src/py/app/server/core.py` | `ApplicationCore` 实现 `InitPluginProtocol`，注入依赖、路由、中间件 |
| 配置 | `src/py/app/lib/settings.py`、`src/py/app/config.py` | 环境变量 → dataclass → 各插件 Config |
| CLI | `src/py/app/__main__.py` + `pyproject.toml [project.scripts]` | `app` 命令包装 Litestar CLI（`database upgrade`、`users create-user` 等） |
| 数据模型 / 迁移 | `src/py/app/db/models/`、`src/py/app/db/migrations/` | Alembic `35c8b934d863 initial` |
| 健康检查 | `src/py/app/domain/system/controllers/_system.py` | `GET /health`：数据库 + 队列双探针，异常返回 503 |

## 使用边界

- 本项目是**全栈参考应用**而非最小骨架：插件数量多（11 个）、依赖面广，本地启动约需 150–200 MB 虚拟环境与 20 秒冷启动。
- 本地验证只覆盖“服务可启动 + HTTP 可调用”：`GET /`、`GET /health`、`GET /schema`、`GET /schema/openapi.json`、`GET /api/config/auth` 返回 200；`GET /api/does-not-exist` 返回 404；`DELETE /health` 返回 405；`GET /api/tags` 返回 401（鉴权守卫生效）。
- 未构建前端 SPA（样例集禁止执行前端 `build`），`/static/web/*` 资源缺失，`/` 由 `litestar-vite` 兜底 `index.html`；未配置 S3、GitHub OAuth、SMTP/Resend，相关能力在运行时关闭。
- 队列以 `QUEUES_PLACEMENT=asgi` + `local` 执行后端单进程运行，不具备多实例调度语义；SQLite 不支持上游的 LISTEN/NOTIFY 唤醒（代码自动降级）。
- 源码仅作研究参考。执行安装、启动或迁移前，应审查上游脚本、配置与示例凭据。

## 本地检出与环境说明

- 使用 `git clone --depth=1` 浅克隆后以普通源码快照纳入父仓库，**不包含上游 `.git`**，也不是 Git submodule；保留上游 `LICENSE`、`README.md`、`docs/`、`.env.local.example`。
- 快照 HEAD 为 `fb494592eaf7`（2026-12-09）。
- 本地运行使用 `uv` + CPython 3.12；不使用系统 Python 3.9。
- `.env` 由 `run-local.sh` 幂等生成，仅含开发占位密钥，已被 `.gitignore`（`real-examples/**/.env`）排除；本地 SQLite 文件 `local.db` 亦在项目 `.gitignore` 中排除。
- 已实际执行：依赖安装、Alembic 迁移、Granian 启动、HTTP 调用、进程停止与端口释放确认；完整命令与响应体见 [litestar-fullstack/LOCAL-RUN.md](litestar-fullstack/LOCAL-RUN.md)。
- 本文件介绍 `real-examples/python-litestar/` 内的 Litestar 样例；其他框架分类与入口见[上级 README](../README.md)。
