# Python FastAPI 真实开源项目样例集

这里收录 1 个基于 FastAPI 的开源全栈模板（`fastapi/full-stack-fastapi-template`），供后端工程形态研究、框架识别、构建与部署适配参考。

选择的依据是星标、官方维护状态、许可证与工程代表性：该仓库是 FastAPI 官方团队维护的全栈脚手架，覆盖 SQLModel + Alembic 迁移、JWT 鉴权、Pydantic 配置、`/docs` OpenAPI、React 前端与 Docker Compose 部署，是 FastAPI 生产骨架最常见的形态。其他候选（`zhanymkanov/fastapi-best-practices` 为文档仓库、`benavlabs/FastAPI-boilerplate` 依赖 PostgreSQL + Redis + ARQ）在“可低成本切换到 SQLite 并在本地独立启动”这一维度上不如本模板。

**本项目已在本机完成依赖安装、数据库迁移、应用启动与 HTTP 调用验证（详见项目内 `LOCAL-RUN.md` 的真实测试输出）。** 仓库名称中的 "template" 不代表本样例集对其生产可用性作出保证。

## 项目清单

星标为 2026-12-11 查询时的快照，后续可能变化。项目采用 MIT 许可证。

| 本地项目 | 原始 GitHub | Stars | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- |
| [full-stack-fastapi-template](full-stack-fastapi-template/) | [fastapi/full-stack-fastapi-template](https://github.com/fastapi/full-stack-fastapi-template) | 46,457 | 官方全栈应用模板（后端 API + React 前端） | FastAPI `[standard]` ≥0.141 + Uvicorn；SQLModel + Alembic 迁移；JWT（PyJWT）+ pwdlib（argon2/bcrypt）认证与超级用户；Pydantic Settings 读取 `.env`；SMTP 邮件（`emails`）、Sentry 可选；React + Vite + bun 前端；Docker Compose（PostgreSQL）部署。上游要求 Python ≥3.14，本地样例在 3.12 上运行 |

## 工程入口与验证状态

| 项目 | 入口 / 关键源码 | 本地启动 | 端口 | 验证结果 |
| --- | --- | --- | ---: | --- |
| full-stack-fastapi-template | `backend/app/main.py`（`app = FastAPI(...)`、`include_router`、`app.frontend`）；配置 `backend/app/core/config.py`；迁移 `backend/app/alembic/` | `./run-local.sh`（uv + CPython 3.12 + SQLite） | 8101 | `GET /` 200、`GET /api/v1/utils/health-check/` 200、`GET /docs` 200、无 token `GET /api/v1/users/me` 401、未知路径 404、错误方法 405；登录 200 并取得 JWT，带 token 读 `users/me` 200、`items` 读写均 200 |

## 本地改造摘要

- 数据库：PostgreSQL → SQLite（`sqlite:///./local-dev.db`），Alembic 三个迁移文件增加 SQLite 分支（重建表，保留 PostgreSQL 原逻辑）。
- 邮件：`SMTP_HOST` / `EMAILS_FROM_EMAIL` 置空，不连接任何 SMTP。
- 前端：不构建，`app.frontend` 在目录缺失时跳过，`run-local.sh` 生成占位首页。
- Python：上游使用 Python 3.14 专属能力（PEP 649 惰性注解、PEP 758 无括号多异常），改为 3.12 兼容写法后运行。
- 未引入任何真实 `.env` 或密钥；本地默认值仅为占位。

详细改动清单、启动命令、环境变量、真实测试输出与遗留问题见 [full-stack-fastapi-template/LOCAL-RUN.md](full-stack-fastapi-template/LOCAL-RUN.md)。

## 使用边界

- 前端（React）未构建，`GET /` 返回占位页；如需完整界面需执行 `bun install && bun run build`，属于生产构建，未纳入本地验证。
- `compose.yml`、`Dockerfile`、`deployment*.md` 仍是上游 PostgreSQL + Docker 形态，未修改也不能在禁用 Docker 的环境下使用。
- 邮件相关路由（密码找回、测试邮件）在本样例中不可用；Sentry 未配置。
- SQLite 分支的 Alembic 迁移只支持 `upgrade`，且不迁移历史数据；SQLite 未开启 `PRAGMA foreign_keys=ON`，级联删除行为与 PostgreSQL 不同。
- 依赖按 `pyproject.toml` 版本区间解析（非上游 `uv.lock`），版本可能与上游 CI 结果不同。
- 源码仅作研究参考；执行安装、启动或部署前应审查上游脚本、配置与示例凭据。

## 本地检出与验证说明

- 项目以普通源码快照纳入父仓库，不包含上游 `.git`，也不是 Git submodule；`LICENSE`、`README.md` 等上游文件保留。
- 使用 `git clone --depth=1` 获取 HEAD `a79cf1c`（2026-12-05），未保留上游 Git 历史。
- 已在 CPython 3.12.13 虚拟环境中安装依赖、执行 `alembic upgrade head`、创建超级用户、启动 uvicorn 并完成 curl 验证；改造细节与遗留问题见 [full-stack-fastapi-template/LOCAL-RUN.md](full-stack-fastapi-template/LOCAL-RUN.md)。
- 本文件介绍 `real-examples/python-fastapi/` 内的 FastAPI 样例；其他语言与框架分类见[上级 README](../README.md)。
