# Python FastAPI 真实开源项目样例集

这里收录 3 个基于 FastAPI 的开源项目快照，覆盖官方全栈模板、模块化后端样板与极简应用模板三种不同工程形态，供后端工程形态研究、框架识别、构建与部署适配参考。

选型以星标、官方/社区维护状态、许可证、工程代表性与本地改造成本为依据：

| 候选 | Stars | 结论 |
| --- | ---: | --- |
| `fastapi/full-stack-fastapi-template` | 46,457 | 官方全栈模板，覆盖 SQLModel + Alembic + JWT + React，已选 |
| `benavlabs/FastAPI-boilerplate` | 2,124 | MIT，2026-11 仍在维护；模块化 vertical slices、SQLAlchemy 2 async、SQLAdmin、crudauth、Taskiq，依赖已含 `aiosqlite`，已选 |
| `rednafi/fastapi-nano` | 1,030 | MIT，2026-12 仍在维护；极简 Blueprint 风格目录，无数据库，仅 JWT + 内存假用户，已选 |
| `s3rius/FastAPI-template` | 2,837 | 是 cookiecutter 生成器 CLI 而非可直接运行的应用，剔除 |
| `rafsaf/minimal-fastapi-postgres-template` | 577 | `requires-python >=3.15`（本机无稳定版 3.15），剔除 |
| `teamhide/fastapi-boilerplate` | 1,496 | 许可证缺失，优先级降低，剔除 |
| `Buuntu/fastapi-react` / `iam-abbas/FastAPI-Production-Boilerplate` | 2,586 / 617 | 2023 年停更，剔除 |
| `gaganpreet/fastapi-starter` | 523 | 依赖 React-Admin 前端，改造成本更高，未选 |

**本目录 3 个项目均已在本机完成依赖安装、数据库初始化（如有）、应用启动与 HTTP 调用验证（详见各项目 `LOCAL-RUN.md` 的真实测试输出）。** 仓库名称中的 "template" / "boilerplate" 不代表本样例集对其生产可用性作出保证。

## 项目清单

星标为 2026-12-11 / 2026-12-15 查询时的快照，后续可能变化。

| 本地项目 | 原始 GitHub | Stars | License | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- | --- |
| [full-stack-fastapi-template](full-stack-fastapi-template/) | [fastapi/full-stack-fastapi-template](https://github.com/fastapi/full-stack-fastapi-template) | 46,457 | MIT | 官方全栈应用模板（后端 API + React 前端） | FastAPI `[standard]` + Uvicorn；SQLModel + Alembic；JWT（PyJWT）+ pwdlib；Pydantic Settings；SMTP/React/Vite/Docker Compose（PostgreSQL） |
| [FastAPI-boilerplate](FastAPI-boilerplate/) | [benavlabs/FastAPI-boilerplate](https://github.com/benavlabs/FastAPI-boilerplate) | 2,124 | MIT | 模块化后端样板（vertical slices） | FastAPI + SQLAlchemy 2 async + Alembic + SQLAdmin + crudauth；Taskiq/Redis/Memcached/RabbitMQ（本地禁用）；依赖含 `aiosqlite`；`backend/` 为可部署应用，`cli/` 为开发者工具 |
| [fastapi-nano](fastapi-nano/) | [rednafi/fastapi-nano](https://github.com/rednafi/fastapi-nano) | 1,030 | MIT | 极简 FastAPI 应用模板（Blueprint 风格） | FastAPI `[standard]` + Uvicorn；`svc/apis/api_a`、`api_b` 目录结构；pydantic-settings + pyjwt + pwdlib[argon2]；无数据库（进程内假用户），仅 `/token` 签发 JWT |

## 工程入口与验证状态

| 项目 | 入口 / 关键源码 | 本地启动 | 端口 | Python | 验证结果 |
| --- | --- | --- | ---: | --- | --- |
| full-stack-fastapi-template | `backend/app/main.py`（`app = FastAPI(...)`）；配置 `backend/app/core/config.py`；迁移 `backend/app/alembic/` | `./run-local.sh`（uv + CPython 3.12 + SQLite） | 8101 | 3.12 | `GET /` 200、`GET /api/v1/utils/health-check/` 200、`GET /docs` 200、无 token `GET /api/v1/users/me` 401、未知路径 404、错误方法 405；登录 200 并取得 JWT，带 token 读 `users/me` 200、`items` 读写均 200 |
| FastAPI-boilerplate | `backend/src/interfaces/main.py`（`uvicorn src.interfaces.main:app`）；初始化 `scripts/setup_initial_data.py`；配置 `src/wiring/settings.py` | `./run-local.sh`（uv + CPython 3.12 + SQLite `aiosqlite`） | 8114 | 3.12 | `GET /health` 200、`GET /health/ready` 200、`GET /docs` 200、`GET /openapi.json` 200、未登录 `GET /api/v1/users/me` 401、`POST /api/v1/auth/login` 200（admin 占位凭据）后带 cookie 读 `users/me` 200、`GET /api/v1/tiers/` 200、密码错误 401、未知路径 404、`POST /api/v1/users/me` 405、`GET /admin` 307、`GET /admin/login` 200 |
| fastapi-nano | `svc/main.py`（`uvicorn svc.main:app`）；路由 `svc/routes/views.py`、`svc/apis/*/mainmod.py`；配置 `svc/core/config.py` | `./run-local.sh`（uv + CPython 3.13 + uvicorn） | 8115 | 3.13 | `GET /` 200、`GET /docs` 200、`GET /openapi.json` 200、`POST /token` 200 返回 JWT、带 Bearer token `GET /api_a/5` 与 `GET /api_b/7` 200、无 token `/api_a/5` 401、密码错误 401、未知路径 404、`POST /` 405 |

## 本地改造摘要

- **full-stack-fastapi-template**：PostgreSQL → SQLite（`sqlite:///./local-dev.db`），Alembic 迁移增加 SQLite 分支；`SMTP_HOST` / `EMAILS_FROM_EMAIL` 置空；前端不构建，目录缺失时跳过并生成占位首页；将上游 Python 3.14 写法改为 3.12 兼容。
- **FastAPI-boilerplate**：仅启动 backend；SQLite（`sqlite+aiosqlite:///./local-dev.db`）替代 PostgreSQL；缓存、限流、会话改用内存/内存 backend；邮件走 console；通过新增 `TASKIQ_ENABLED=false` 开关（`taskiq/settings.py`、`lifecycle.py`、`health.py`）跳过 Taskiq broker 连接；未改业务源码与数据库层。依赖按上游 `uv.lock` 锁定（最新 fastapi 与 crudauth 0.8.2 不兼容）。未运行 Alembic（上游迁移面向 PostgreSQL），由 `scripts/setup_initial_data.py` 建表并播种超级用户。
- **fastapi-nano**：未修改 `svc/**/*.py`；将上游 `.env` 重命名为 `.env.example`，`.gitignore` 追加 `.env`；`run-local.sh` 通过 `API_*` 占位环境变量注入配置；上游要求 Python >=3.13，本地使用 uv 管理的 CPython 3.13.14。
- 三个项目均未引入真实 `.env` 或密钥，占位配置直接写在 `run-local.sh` 环境变量中。

详细改动清单、启动命令、环境变量、真实测试输出与遗留问题见各项目的 `LOCAL-RUN.md`。

## 使用边界

- 前端（React）未构建，`full-stack-fastapi-template` 的 `GET /` 返回占位页；`compose.yml`、`Dockerfile` 未使用，也不能在禁用 Docker 的环境下使用。
- 邮件相关路由（密码找回、测试邮件）在本样例中不可用；Sentry、OAuth 未配置。
- SQLite 分支的 Alembic 迁移只支持 `upgrade`，且不迁移历史数据；SQLite 未开启 `PRAGMA foreign_keys=ON`，级联删除行为与 PostgreSQL 不同。
- `FastAPI-boilerplate` 未使用 Alembic 迁移 SQLite（迁移面向 PostgreSQL），部分 PostgreSQL 专属特性（`func.timezone`、`postgresql_where` 局部索引）未在 SQLite 验证；OAuth、SMTP、Taskiq 队列、`cli/`、上游测试（依赖 PostgreSQL/testcontainers）与 `CSRF_ENABLED=true` 路径未覆盖；SQLAdmin 管理面板仅验证登录与用户列表读路径。
- `fastapi-nano` 无持久化存储，假用户与 JWT 仅在单进程内有效；未使用上游 `uv.lock`，`uv pip install -e .` 解析最新依赖（已实测兼容）；Docker、Caddy、`bin/` 脚本与 makefile 未验证。
- 源码仅作研究参考；执行安装、启动或部署前应审查上游脚本、配置与示例凭据。

## 本地检出与验证说明

- 项目均以普通源码快照纳入父仓库，不包含上游 `.git`，也不是 Git submodule；`LICENSE`、`README.md` 等上游文件保留。
- 克隆提交：`full-stack-fastapi-template` `a79cf1c`（2026-12-05）；`FastAPI-boilerplate` `2d0ca1a79a09f6b4ec2c23520d6d63496536489a`（2026-10-25）；`fastapi-nano` `376b40fe86d6bf32bcbb4d59e664b6f61524510c`。
- 均已在本地独立虚拟环境中安装依赖、初始化数据、启动服务并完成 curl 验证；改造细节与遗留问题见各项目 `LOCAL-RUN.md`。
- 本文件介绍 `real-examples/python-fastapi/` 内的 FastAPI 样例；其他语言与框架分类见[上级 README](../README.md)。
