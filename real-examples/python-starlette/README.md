# Python Starlette 真实开源项目样例集

这里收录 1 个基于 Starlette 的开源项目模板，供后端工程形态研究、框架识别、构建与部署适配参考。

Starlette 官方定位是轻量 ASGI 框架/工具集，**没有**形成主流 boilerplate 生态。检索与核查结果（2026-12-11，`gh api` / `gh search repos`）：

| 候选 | Stars | 结论 |
| --- | ---: | --- |
| `Kludex/starlette`（原 `encode/starlette`，官方） | 12,916 | BSD-3-Clause，活跃；但仓库内只有框架本体、`docs/` 与 `tests/`，**没有可直接运行的示例应用** |
| `jordaneremieff/starlette-boilerplate` | — | 仓库已 404，不可用 |
| `nessshon/aiogram-starlette-template` | 36 | MIT，但为 Telegram Bot 模板，需 bot token，场景不符 |
| `hethon/ptb-starlette-starter` | 6 | 同上，Telegram Bot 模板 |
| `sinisaos/starlette-starter` | 4 | MIT，2023-04 停更，单文件 `app.py` + Tortoise ORM，过薄 |
| `alex-oleshkevich/starlette-template` | 1 | BSD-3，极简骨架，代表性不足 |
| **`jockerz/StarletteStarter`** | **6** | **MIT，2026-06 仍在维护，结构完整，最终选用** |

因此本组没有"高星主流 boilerplate"可选，只能选取可用模板中工程完整度最好、仍在维护的一个，并如实标注其星标很低（6 stars）。选它是为了覆盖 Starlette 的真实工程形态（应用工厂、中间件栈、async SQLAlchemy、session 认证、SQLAdmin、i18n、可选 Redis 队列），而不是因为流行度。

**本项目已在本机完成依赖安装、建表、启动与 HTTP 调用验证（含 CSRF 登录链路，详见项目内 `LOCAL-RUN.md` 的真实测试输出）。** 仓库名称中的 "Starter" 不代表本样例集对其生产可用性作出保证。

## 项目清单

星标为 2026-12-11 查询时的快照，后续可能变化。

| 本地项目 | 原始 GitHub | Stars | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- |
| [StarletteStarter](StarletteStarter/) | [jockerz/StarletteStarter](https://github.com/jockerz/StarletteStarter) | 6 | 完整 Web 应用模板（账号 + 后台 + i18n） | Python ≥3.10（本地用 3.12）；Starlette 1.10 + Uvicorn；SQLAlchemy 2.1 异步 + `async_scoped_session`；SQLAdmin 0.33 后台；Starlette-Login 1.0 session 认证；starlette-wtf CSRF；Authlib 1.9（GitHub / Google OAuth2，未配置则禁用）；starlette-babel i18n；arq / saq + Redis 后台任务（可选）；Jinja2 模板 + Tabler UI；默认 SQLite（`sqlite+aiosqlite`），可切 MySQL / PostgreSQL；MIT |

## 典型特征覆盖

| 维度 | 覆盖情况 | 说明 |
| --- | --- | --- |
| 工程组织 | 分层 + 应用工厂 | `main.py` → `apps/extensions/application.create_application()`；`apps/apps/*`（视图 + CRUD）、`apps/core/*`（配置 / 路由 / 中间件 / 错误处理 / admin）、`apps/extensions/*`（db / login / mail / oauth2 / saq / template） |
| 配置方式 | `.env` + `starlette.config.Config` | `apps/core/configs.py` 中 `Base/Development/Production/Testing` 继承体系，`ENV=dev` 切 `DEBUG` |
| 数据访问 | 异步 SQLAlchemy 2 + 手写 CRUD | `async_scoped_session(scope=current_task)`，每请求 `request.state.db`；`alembic.ini` 存在但无 revision 历史 |
| 数据持久化 | SQLite / MySQL / PostgreSQL | 本地用 `sqlite+aiosqlite:///./sqlite.db`；Redis 仅后台队列使用 |
| 认证与权限 | Session + OAuth2 | Starlette-Login session、passlib 哈希、CSRF（starlette-wtf）、账号注册 / 激活 / 找回密码、`is_admin` 标记 |
| 后台管理 | SQLAdmin | `/admin` 挂载 SQLAdmin，模型通过 `apps/apps/*/admin.py` 注册 |
| 异步任务 | arq / saq + Redis（可选） | `create_queue()` 惰性创建，未运行 Redis 也能启动 Web 应用 |
| 接口形态 | 服务端模板渲染 | Jinja2 + Tabler；错误统一 404 / 500 模板；i18n 通过 `locales/` + `.po` 文件 |
| 外部服务 | SMTP / Redis / OAuth2（均可禁用） | 本地样例全部留空：发信、队列、第三方登录不参与启动 |

## 入口与工程布局参考

路径相对 `StarletteStarter/`。

| 关注点 | 路径 | 说明 |
| --- | --- | --- |
| 一键本地启动 | `run-local.sh` | `uv venv --python 3.12 .venv` → 安装 `requirements/apps.txt` + `aiosqlite/bcrypt/httpx` → 建目录 → 生成 `.env` → `scripts/init_db.py` 建表 → `uvicorn main:application --host 0.0.0.0 --port 8104` |
| ASGI 入口 | `main.py` | `application = create_application(config=configs)` |
| 应用工厂 | `apps/extensions/application.py` | 组装 middleware、路由、lifespan（启动建管理员、创建 saq 队列）、SQLAdmin、错误处理、每请求 DB session 中间件 |
| 路由表 | `apps/core/routes.py` | `/`、`/login`、`/logout`、`/register`、`/activate/{code}.{secret}`、`/forgot`、`/reset/{code}.{secret}`、`/account`、`/social`、`/static`、`/media` |
| 配置 | `apps/core/configs.py`、`.env.local.example` | 环境变量清单（数据库、Redis、SMTP、OAuth2、管理员账号） |
| 建表脚本 | `scripts/init_db.py`（本组新增） | 上游无 alembic revision，直接 `Base.metadata.create_all` 建 SQLite 表 |
| 可选服务 | `workers/`、`scripts/arq.sh`、`scripts/saq.sh` | 后台任务 worker 入口，本地样例未启动 |

## 使用边界

- 星标仅 6，属"可用但不主流"的社区模板；上游依赖完全不锁版本，长期复现需自行冻结。
- 上游 `alembic/versions/` 为空且被 `.gitignore` 忽略，本地用 `scripts/init_db.py` 直接建表，不具备版本化迁移能力。
- `requirements/apps.txt` 缺少 `aiosqlite`、`bcrypt`、`httpx` 三个运行期依赖，`run-local.sh` 已补齐；其余依赖保持上游形式。
- Redis（队列）、SMTP（激活/改密邮件）、GitHub/Google OAuth2 均未接入真实服务；对应功能链路未验证。
- `.env.local.example` 中的 `SECRET_KEY` 与管理员口令是演示值，仅限本地使用，仓库不包含任何真实凭据。

## 本地检出与验证说明

- 项目以普通源码快照纳入父仓库，不包含上游 `.git`，也不是 Git submodule；浅克隆后已删除 `.git`，保留 `LICENSE`、`README.md`、`screenshots/` 与 `static/` 资源。
- 克隆的提交为 `03ed536317b298f81fc13c949e11265f03a198d7`（"update github workflow"，2026-06-08）。
- 相对上游新增 `run-local.sh`、`scripts/init_db.py`、`.env.local.example`、`LOCAL-RUN.md`，并在 `.gitignore` 追加 `.venv/`；未修改任何上游 Python 源码。
- 真实启动与接口验证输出（`GET /` 200、`GET /login` 200、`GET /register` 200、`GET /admin/` 200、静态资源 200、未知路径 404、`DELETE /` 405、无 CSRF `POST /login` 403、带 CSRF 登录 302 后 `GET /account/` 200）见 [StarletteStarter/LOCAL-RUN.md](StarletteStarter/LOCAL-RUN.md)。
