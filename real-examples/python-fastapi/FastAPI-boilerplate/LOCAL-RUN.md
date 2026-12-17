# LOCAL-RUN: FastAPI-boilerplate

Benav Labs FastAPI 模块化样板项目的本地运行验证记录（仅 backend，SQLite）。所有命令与输出均在本机（macOS arm64，uv 管理的 CPython 3.12.13）实际执行。

## 项目来源

| 项 | 值 |
| --- | --- |
| 原始仓库 | <https://github.com/benavlabs/FastAPI-boilerplate> |
| Stars | 2,124（2026-12-15 查询，`gh api`） |
| License | MIT（仓库根目录 `LICENSE.md`，已保留） |
| 是否归档 | 否（`archived=false`，最近 push 2026-11-29T08:56:13Z） |
| 检出提交 | `2d0ca1a79a09f6b4ec2c23520d6d63496536489a`（2026-10-25，`--depth=1`，Merge PR #306） |
| 获取方式 | `clone-snapshot.sh benavlabs/FastAPI-boilerplate`（浅克隆、删除 `.git`） |
| 框架依赖确认 | `backend/pyproject.toml`：`fastapi[standard]>=0.115.8`、`sqlalchemy>=2.0.37`、`aiosqlite>=0.21.0`、`asyncpg>=0.30.0`、`alembic>=1.16.4`、`crudauth[all]>=0.8.2,<0.9.0`、`sqladmin>=0.28.0`、`taskiq`、`redis`、`aiomcache` 等；根 `pyproject.toml` 是 uv workspace（`backend/` + `cli/`） |

## 选择理由

- 任务指定候选之一：2,124 stars、MIT、2026-11 仍有推送，是较完整的 FastAPI 生产型样板（垂直切片模块、SQLAlchemy 2 async、Alembic、SQLAdmin、crudauth 会话/限流、Taskiq 队列）。
- 依赖中已包含 `aiosqlite`，且数据库层使用 `DATABASE_URL` 覆盖入口与 `Base.metadata.create_all`，可用 SQLite 启动；Redis/Memcached/Taskiq 等外部服务通过配置开关（加一处小补丁）关闭。

## 目录说明（相对本目录）

```
backend/src/interfaces/main.py       # 应用入口 /health /health/ready（未修改）
backend/src/wiring/                  # 组合根：路由、生命周期、设置（未修改）
backend/src/infrastructure/          # 数据库、认证、缓存、限流、taskiq 等（仅改 taskiq 3 个文件）
backend/src/modules/                 # user/tier/role/api_keys/rate_limit（未修改）
backend/scripts/                     # 建表与种子脚本（未修改）
backend/migrations/                  # Alembic 迁移（未修改、未在本地执行）
backend/src/infrastructure/taskiq/settings.py  # 已修改：新增 TASKIQ_ENABLED
backend/src/infrastructure/taskiq/lifecycle.py # 已修改：禁用时不启动/停止 broker
backend/src/infrastructure/taskiq/health.py    # 已修改：禁用时 readiness 不探测 broker
run-local.sh                         # 新增：一键本地启动
LOCAL-RUN.md                         # 新增：本文件
cli/                                 # 上游运维 CLI（未安装、未使用）
docs/、tools/、uv.lock、README.md、LICENSE.md # 上游保留
```

## 修改文件与原因

| 文件 | 改动 | 原因 |
| --- | --- | --- |
| `backend/src/infrastructure/taskiq/settings.py` | 新增 `TASKIQ_ENABLED: bool = config("TASKIQ_ENABLED", default=True, cast=bool)` | 上游当前版本没有关闭 Taskiq 的配置项（旧 `TASKIQ_ENABLED` 已被移除）；默认 `true` 不改变上游行为 |
| `backend/src/infrastructure/taskiq/lifecycle.py` | `start_broker` / `stop_broker` 在 `TASKIQ_ENABLED=false` 时直接返回 | 禁用 Taskiq 后不连接/不重试 Redis 或 RabbitMQ |
| `backend/src/infrastructure/taskiq/health.py` | `broker_is_reachable` 在禁用时直接返回；`broker_target` 返回 `None` | 避免 `/health/ready` 继续 ping 未启动的 Redis（原本会每 2s 一次连接失败告警） |
| `run-local.sh` | 新增 | `uv venv --python 3.12` → 从上游 `uv.lock` 导出的锁定依赖安装 → `scripts.setup_initial_data` 建表/种子 → `uvicorn src.interfaces.main:app --host 0.0.0.0 --port 8114` |
| `.gitignore` | 追加 `backend/local-dev.db` | 避免提交 SQLite 运行产物 |
| `LOCAL-RUN.md` | 新增 | 本地运行与真实验证记录 |

未修改：`backend` 的数据库引擎/会话（`infrastructure/database/session.py` 原样即可连接 `sqlite+aiosqlite://`）、全部路由/服务/模型/schema、`migrations/`、`scripts/`、`cli/`、`docs/`、`Dockerfile`、`LICENSE.md`。未创建 `.env`，所有配置通过 `run-local.sh` 导出的环境变量注入。

## 启动命令

```bash
cd real-examples/python-fastapi/FastAPI-boilerplate
./run-local.sh              # 默认监听 0.0.0.0:8114
PORT=9000 ./run-local.sh    # 自定义端口
```

`run-local.sh` 等价于以下手工步骤（需先 export 下面表格中的环境变量）：

```bash
cd backend
uv venv --python 3.12 .venv
uv export --frozen --package fastapi-boilerplate --no-dev --no-editable --no-emit-project --no-hashes -o /tmp/req.txt
uv pip install --python .venv/bin/python -r /tmp/req.txt
PYTHONPATH="$PWD:$PWD/src" .venv/bin/python -m scripts.setup_initial_data
PYTHONPATH="$PWD:$PWD/src" .venv/bin/python -m uvicorn src.interfaces.main:app --host 0.0.0.0 --port 8114
```

重复执行幂等：`setup_initial_data` 建表 `create_all` 幂等，种子步骤检测到已有 `free` tier 与 `admin` 超级用户时直接跳过（实测第二次启动日志：`Tier 'free' already exists with ID 1`、`Superuser admin already exists.`）。

## 环境变量

| 变量 | `run-local.sh` 默认值 | 说明 |
| --- | --- | --- |
| `PORT` / `HOST` | `8114` / `0.0.0.0` | 监听地址（仅脚本使用） |
| `ENVIRONMENT` | `local` | 本地环境；默认允许建表、文档开放、管理面板 cookie 非 https |
| `DATABASE_URL` | `sqlite+aiosqlite:///./local-dev.db` | 覆盖 `POSTGRES_*`，相对 `backend/` 的 SQLite 文件 |
| `CREATE_TABLES_ON_STARTUP` | `true` | 启动时 `Base.metadata.create_all()` 建表（不使用 Alembic） |
| `CACHE_ENABLED` | `false` | 关闭缓存（不连接 Redis/Memcached） |
| `RATE_LIMITER_ENABLED` | `true` | 保留 API 限流依赖，但使用内存后端 |
| `RATE_LIMITER_BACKEND` | `memory` | 进程内限流，避免 Redis |
| `SESSION_BACKEND` | `memory` | 进程内会话/CSRF 存储，避免 Redis |
| `CSRF_ENABLED` | `false` | 本地简化 curl POST（上游文档也建议开发/测试关闭） |
| `SESSION_SECURE_COOKIES` | `false` | 允许纯 HTTP 下保存会话 cookie |
| `EMAIL_BACKEND` | `console` | 邮件只写日志，不连 SMTP |
| `TASKIQ_ENABLED` | `false` | 需配合上面的 3 处 taskiq 补丁，不启动/不探测消息队列 |
| `SECRET_KEY` | `local-dev-secret-key-not-for-production-0123456789abcdef` | 会话/CSRF 签名密钥（本地占位，非真实密钥） |
| `ADMIN_ENABLED` | `true` | 挂载 SQLAdmin 管理面板 `/admin` |
| `ADMIN_NAME` / `ADMIN_EMAIL` / `ADMIN_USERNAME` / `ADMIN_PASSWORD` | `Admin User` / `admin@example.com` / `admin` / `Change-Me-Now-1!` | 种子超级用户与管理面板登录凭据（本地占位；密码满足上游策略） |
| `POSTGRES_POOL_SIZE` / `POSTGRES_MAX_OVERFLOW` | `5` / `0` | 传给 SQLAlchemy 连接池的池参数（SQLite 文件库同样接受） |

## 真实测试输出

说明：上游 `uv.lock` 锁定 `fastapi==0.136.1` / `crudauth==0.8.2`；最初直接 `uv pip install -e .` 解析到最新 `fastapi 0.168.0`，启动时 `crudauth` 报 `ImportError: cannot import name 'get_flat_dependant'`，因此 `run-local.sh` 按上游 Dockerfile 的做法从 `uv.lock` 导出锁定依赖安装（实测 Python 3.12.13、fastapi 0.136.1、starlette 1.10.0、pydantic 2.13.4、sqlalchemy 2.0.49、alembic 1.18.4、uvicorn 0.46.0、aiosqlite 0.22.1、crudauth 0.8.2、sqladmin 0.32.0）。

首次从干净状态（无 `.venv`、无 `local-dev.db`）执行 `./run-local.sh` 约 11s 就绪；日志关键行：

```
[run-local] creating tables and seeding initial data (sqlite)
[    INFO] __main__: Tier 'free' created successfully with ID 1
[    INFO] scripts.create_first_superuser: Superuser admin created successfully with ID 1
[run-local] starting uvicorn on 0.0.0.0:8114
INFO:     Uvicorn running on http://0.0.0.0:8114 (Press CTRL+C to quit)
```

| # | 命令 | 状态码 | 响应体 / 响应头片段 |
| --- | --- | ---: | --- |
| 1 | `curl -s http://127.0.0.1:8114/health` | 200 | `{"status":"healthy"}` |
| 2 | `curl -s http://127.0.0.1:8114/health/ready` | 200 | `{"status":"ready"}`（SQLite 数据库与 schema 检查通过；关闭 Taskiq 后无 broker 告警） |
| 3 | `curl -s http://127.0.0.1:8114/docs` | 200 | `<!DOCTYPE html><html><head><meta name="viewport" content="width=device-width, initial-scale=1.0">...`（Swagger UI） |
| 4 | `curl -s http://127.0.0.1:8114/openapi.json` | 200 | `{"openapi":"3.1.0","info":{"title":"FastAPI Boilerplate","version":"0.1.0"},"paths":{"/api/v1/users/":...` |
| 5 | `curl -s http://127.0.0.1:8114/api/v1/users/me`（未登录） | 401 | `{"detail":"Not authenticated"}` |
| 6 | `curl -s -c cookies.txt -X POST http://127.0.0.1:8114/api/v1/auth/login -H 'Content-Type: application/x-www-form-urlencoded' -d 'username=admin&password=Change-Me-Now-1!'` | 200 | `{"id":1,"username":"admin","csrf_token":""}`，并 `Set-Cookie: session_id=d195084b-...; HttpOnly; Path=/` |
| 7 | `curl -s -b cookies.txt http://127.0.0.1:8114/api/v1/users/me` | 200 | `{"tier_id":null,"id":1,"name":"Admin User","username":"admin","email":"admin@example.com","profile_image_url":"https://profileimageurl.com","is_deleted":false,"is_superuser":true,"email_verified":true,"oauth_provider":null}` |
| 8 | `curl -s -b cookies.txt http://127.0.0.1:8114/api/v1/tiers/` | 200 | `{"data":[{"id":1,"name":"free","created_at":"2026-12-14T16:13:24.695004","description":null,"is_deleted":false}],"total_count":1,"has_more":false,"page":1,"items_per_page":10}` |
| 9 | `curl -s -X POST http://127.0.0.1:8114/api/v1/auth/login -H 'Content-Type: application/x-www-form-urlencoded' -d 'username=admin&password=wrong-password'` | 401 | `{"detail":"Incorrect username or password"}`（审计日志记录 `login refused ... invalid_credentials`） |
| 10 | `curl -s http://127.0.0.1:8114/api/v1/nope` | 404 | `{"detail":"Not Found"}` |
| 11 | `curl -s -X POST http://127.0.0.1:8114/api/v1/users/me` | 405 | `{"detail":"Method Not Allowed"}` |
| 12 | `curl -s -i http://127.0.0.1:8114/admin`（未登录） | 307 | `location: http://127.0.0.1:8114/admin/`（重定向到登录页） |
| 13 | `curl -s http://127.0.0.1:8114/admin/login` | 200 | `<!DOCTYPE html><html lang="en"><head>...`（SQLAdmin 登录页） |
| 14 | `curl -s -i -c admin.txt -X POST http://127.0.0.1:8114/admin/login -H 'Content-Type: application/x-www-form-urlencoded' -d 'username=admin&password=Change-Me-Now-1!'` | 302 | `location: http://127.0.0.1:8114/admin/`，`set-cookie: admin_session=...; path=/admin; HttpOnly; SameSite=strict`；随后 `curl -s -b admin.txt http://127.0.0.1:8114/admin/user/list` 返回 200 HTML（SQLite 读路径） |

验证后已 `kill` 进程并确认 8114 端口释放（`lsof -nP -iTCP:8114 -sTCP:LISTEN` 无输出）；`backend/.venv`、`backend/local-dev.db`、`*.egg-info`、`__pycache__` 已清理，`sanitize-scan.sh` 结果 `PASS`。

## 遗留问题 / 边界与未覆盖项

- 外部服务全部关闭/桩化：`CACHE_ENABLED=false`、`SESSION_BACKEND=memory`、`RATE_LIMITER_BACKEND=memory`、`TASKIQ_ENABLED=false`（小补丁）、`EMAIL_BACKEND=console`；未启动 PostgreSQL、Redis、Memcached、RabbitMQ、SMTP。crudauth 启动时会告警内存后端仅单进程有效，多 worker 部署不适用。
- 数据库本地用 SQLite（`create_all` 建表），未运行 Alembic 迁移；上游 `migrations/` 面向 PostgreSQL，SQLite 上的 `alembic upgrade head` 未验证。
- 部分 PostgreSQL 专属 SQL 未在 SQLite 上验证：`modules/api_keys/service.py` 的统计接口使用 `func.timezone("UTC", ...)`；`modules/rate_limit/models.py` 的 `Index(..., postgresql_where=...)` 在 SQLite 上会被忽略（局部唯一索引未生效，`create_all` 正常通过）。API Key 统计/使用量等路由未纳入本轮验证。
- 邮件相关流程（注册通知/找回密码）未验证：`EMAIL_BACKEND=console` 只写日志；`TASKIQ_ENABLED=false` 时 `QueuedSender` 的回退投递路径未做端到端测试。
- OAuth（Google/GitHub）未配置凭据，对应路由未挂载、未验证；CSRF 已关闭（登录响应 `csrf_token` 为空字符串），`CSRF_ENABLED=true` 与 HTTPS `SESSION_SECURE_COOKIES=true` 路径未验证。
- 管理面板仅验证了未登录重定向、登录页、登录成功（302 + cookie）和用户列表页 200，未验证 CRUD 写操作；`ENVIRONMENT=production` 的生产安全校验未验证。
- 未安装/未验证 `cli/`（`bp` 运维 CLI）；未运行 `backend/tests`（集成测试依赖 testcontainers + PostgreSQL）。
- 上游 `uv.lock` 与最新 PyPI `fastapi` 存在兼容窗口（crudauth 0.8.2 需要 `fastapi<某个版本` 的 `get_flat_dependant`），`run-local.sh` 固定使用 `uv export --frozen` 从 `uv.lock` 导出依赖以确保启动。

## Mock 接口与去依赖说明

- 去依赖项：移除 PostgreSQL/SQLite 启动连接、建表与种子逻辑（`lifespan_factory` 不再调用 `close_database`/`create_tables`，`DatabaseSettings` 默认连接项清空、`CREATE_TABLES_ON_STARTUP=false`、`DATABASE_URL` 恒返回空串；`database/session.py` 不再创建 engine，`async_session`/`local_session` 返回占位 `DisabledAsyncSession`，任何真实数据库访问才抛出 `DatabaseDisabledError`；`/health/ready` 不再执行 database/schema 检查）；Redis/Memcached/Taskiq/SMTP 默认关闭或内存化（`CACHE_ENABLED=false`、`CACHE_BACKEND=memory`、`SESSION_BACKEND=memory`、`RATE_LIMITER_BACKEND=memory`、`TASKIQ_ENABLED=false`、`EMAIL_BACKEND=console`，Redis 客户端仅在显式选择 redis 后端时才构建，Taskiq 生命周期与 broker 不再进入启动链，`wiring/email.py` 改为 `ConsoleSender` 不再导入 `taskiq.email`）；SQLAdmin 不再挂载（`wiring/app.py` 移除 `admin_install`，`interfaces/admin/initialize.py` 直接跳过）；`backend/.env.example` 重写为无任何 DB/Redis/Taskiq/SMTP 连接串或连接默认值的本地配置；`run-local.sh` 删除 `DATABASE_URL`/建表/种子/管理面板等导出与 `scripts.setup_initial_data` 命令，仅保留 `PORT`/`HOST`（默认 8114 / `0.0.0.0`）与 `ENVIRONMENT=local`、占位 `SECRET_KEY`；overlay `esa.jsonc` 保持 `framework=python`、`regionFunction.root=backend`、`entrypoint=src/interfaces/main.py`，无 `buildCommand`。
- Mock 接口（公开、无需认证；实现于 `backend/src/interfaces/mock.py`，在 `backend/src/interfaces/main.py` 以 `APIRouter` 直接挂到根路径；使用 FastAPI 原生 `APIRouter` + Pydantic `response_model`）：
  - `GET /mock/sync`：同步 `def` 路由（线程池执行），返回 `application/json`，含 `mock=ok`、`mode=sync`、`framework=fastapi` 与 3 条 `items`（`mock-item-1`~`mock-item-3`）。
  - `GET /mock/async`：原生 `async def` 路由（含 `await asyncio.sleep(0)`），返回 `mode=async`、`task={"id":1,"status":"done"}`。
  - `GET /mock/items/{item_id}`：同步 `def` 路由（路径参数），`/mock/items/1` 返回 `item={"id":1,"name":"mock-item-1"}`；不存在 ID（如 `/mock/items/9`）返回 404。
- 既有接口：`GET /health` 返回 200 `{"status":"healthy"}`；`GET /health/ready` 在内存 limiter/session 检查下返回 200 `{"status":"ready"}`；未登录 `GET /api/v1/users/me` 返回 401；`/api/v1/nope` 返回 404。无需任何 `DATABASE_URL`/`DB_*`/`REDIS_*`/`SMTP_*`/`EMAIL_*`/`TASKIQ_*` 连接环境变量即可启动。
- 本地验证：使用 Python 3.12 对改动文件执行 `python -m py_compile`；用 `PYTHONPATH="$PWD:$PWD/src"` 启动 uvicorn（端口 8340-8349 范围内）后 `curl` 三个 mock 接口以及 `/health`、`/health/ready`、`/api/v1/users/me`、`/api/v1/nope`，确认状态码与响应体符合预期。
