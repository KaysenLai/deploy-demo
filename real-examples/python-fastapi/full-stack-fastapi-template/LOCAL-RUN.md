# LOCAL-RUN: full-stack-fastapi-template

FastAPI 官方全栈模板的本地运行验证记录。所有命令与输出均在本机（macOS arm64，uv 管理的 CPython 3.12.13）实际执行。

## 项目来源

| 项 | 值 |
| --- | --- |
| 原始仓库 | <https://github.com/fastapi/full-stack-fastapi-template> |
| Stars | 46,457（2026-12-11 查询） |
| License | MIT（仓库根目录 `LICENSE`，已保留） |
| 是否归档 | 否（`archived=false`，最近 push 2026-12-09） |
| 检出提交 | `a79cf1cd4c4b3884b24a9361844726736ae423fb`（2026-12-05，`--depth=1`） |
| 框架依赖确认 | `backend/pyproject.toml` 声明 `fastapi[standard]>=0.141.1,<1.0.0`、`sqlmodel>=0.0.46`、`alembic>=1.19.1`、`psycopg[binary]`、`emails`、`sentry-sdk[fastapi]`、`pwdlib[argon2,bcrypt]` |

## 选择理由

- 任务优先候选，也是 FastAPI 官方维护的全栈模板（46k stars、MIT、每周仍在更新），代表“生产级 FastAPI + SQLModel + Alembic + JWT + React 前端 + Docker Compose”这一主流形态。
- 对比 `zhanymkanov/fastapi-best-practices`（18k stars，仅文档 + 片段，无可运行应用）与 `benavlabs/FastAPI-boilerplate`（2.1k stars，PostgreSQL + Redis + ARQ 队列，依赖更重），本模板的数据库抽象（SQLModel/Alembic）最容易低成本切到 SQLite。
- 上游已经用 SQLModel 抽象数据库，改造成本集中在：DATABASE_URL 类型、Alembic 里三处 PostgreSQL 专属迁移、以及 Python 3.14 专属语法。

## 目录说明（相对本目录）

```
backend/app/main.py                  # 应用组装（已修改：前端目录缺失时跳过 app.frontend）
backend/app/core/config.py           # pydantic-settings 配置（已修改：DATABASE_URL 放宽为 str）
backend/app/models.py                # SQLModel 模型（已修改：前向引用改字符串）
backend/app/api/deps.py              # 依赖注入 / JWT 解析（已修改：异常语法 + UUID 转换）
backend/app/alembic/versions/*.py    # 迁移（3 个文件新增 SQLite 分支）
backend/pyproject.toml               # requires-python 改为 >=3.12
run-local.sh                         # 新增：一键本地启动（uv + SQLite + uvicorn）
.env                                 # 本地占位配置（父仓 .gitignore 忽略 real-examples/**/.env，不会提交）
frontend/                            # React 前端源码（未构建、未参与验证）
compose.yml / Dockerfile 等           # 上游 Docker 部署配置（未修改、未使用）
```

## 修改文件与原因

| 文件 | 改动 | 原因 |
| --- | --- | --- |
| `backend/pyproject.toml` | `requires-python = ">=3.14,<4.0"` → `">=3.12,<4.0"` | 上游已要求 Python 3.14；本机按任务要求用 3.12，需放宽元数据才能 `uv pip install -e .` |
| `backend/app/models.py` | `items: list[Item]` / `owner: User \| None` 改为 `list["Item"]` / `Optional["User"]` | 上游依赖 Python 3.14 的惰性注解（PEP 649）才能前向引用；3.12 在类体创建时求值，会 `NameError: Item is not defined`。字符串注解可被 SQLModel 的 `get_relationship_to` 正确解析为 `relationship("Item")` |
| `backend/app/api/deps.py` | ①`except InvalidTokenError, ValidationError:` → 加括号；②`session.get(User, token_data.sub)` 改为先判空再 `UUID(...)` | ①上游用了 PEP 758 无括号多异常语法（3.14+），3.12 语法错误；②JWT 的 `sub` 是 `str`，主键是 `uuid.UUID`，SQLAlchemy 2.1 的 Uuid 绑定器报 `'str' object has no attribute 'hex'`（`GET /api/v1/users/me` 变 500） |
| `backend/app/core/config.py` | `DATABASE_URL: PostgresDsn` → `str`；默认密码校验只在 `postgres*://` 前缀下执行（改用 `make_url`） | `PostgresDsn` 会拒绝 `sqlite://` 连接串；`DATABASE_URL.hosts()` 仅对 Postgres DSN 有意义 |
| `backend/app/main.py` | `app.frontend("/", directory=FRONTEND_DIR)` 增加 `FRONTEND_DIR.exists()` 判断 | 上游假设前端已由 Dockerfile 构建到 `backend/app/frontend`；本地不构建前端，目录缺失时启动报错 |
| `backend/app/alembic/versions/9c0a54914c78_*.py` | SQLite 分支直接 `return` | SQLite 不支持 `ALTER COLUMN` 且不强制 VARCHAR 长度 |
| `backend/app/alembic/versions/d98dd8ec85a3_*.py` | 新增 `_sqlite_rebuild_tables()`：重建 `user` / `item`，主键改为 `CHAR(32)` UUID | 该迁移是 PostgreSQL 专属（`CREATE EXTENSION uuid-ossp`、`postgresql.UUID`、按名 `drop_constraint`）；SQLite 无法 ALTER 主键，只能重建表。本地为空库，无历史数据需迁移 |
| `backend/app/alembic/versions/1a31ce608336_*.py` | 新增 `_sqlite_rebuild_item()`：重建 `item` 并带上 `ON DELETE CASCADE` | SQLite 不能 ALTER 外键 |
| `.env` | `DATABASE_URL` 改为 `sqlite:///./local-dev.db`；注释掉 `SMTP_HOST` / `EMAILS_FROM_EMAIL` | 指向本地 SQLite；关掉邮件后 `settings.emails_enabled == False`。此文件被父仓 `.gitignore` 忽略，`run-local.sh` 会自行 export 全部必需变量 |
| `backend/.gitignore` | 追加 `local-dev.db` | 避免提交 SQLite 运行产物 |
| `run-local.sh` | 新增 | `uv venv --python 3.12` → `uv pip install -e .` → `alembic upgrade head` → `initial_data.py` → 生成占位前端首页 → `uvicorn app.main:app --host 0.0.0.0 --port 8101` |

未修改：`crud.py`、`security.py`、各路由（除 `deps.py`）、模型字段定义、React 前端、Docker/Compose 配置、测试用例。

## 启动命令

```bash
cd real-examples/python-fastapi/full-stack-fastapi-template
./run-local.sh              # 默认监听 0.0.0.0:8101
PORT=9000 ./run-local.sh    # 自定义端口
```

`run-local.sh` 等价于以下手工步骤（需在 `backend/` 下执行，且先 export `PROJECT_NAME`/`SECRET_KEY`/`FIRST_SUPERUSER`/`FIRST_SUPERUSER_PASSWORD`/`DATABASE_URL`）：

```bash
cd backend
uv venv --python 3.12 .venv
uv pip install --python .venv/bin/python -e .
.venv/bin/python -m alembic upgrade head
.venv/bin/python app/initial_data.py
.venv/bin/python -m uvicorn app.main:app --host 0.0.0.0 --port 8101
```

## 环境变量

| 变量 | `run-local.sh` 默认值 | 说明 |
| --- | --- | --- |
| `PORT` / `HOST` | `8101` / `0.0.0.0` | 监听地址（仅脚本使用） |
| `FASTAPI_ENV` | `development` | 允许 `changethis` 类默认值只告警不报错；同时挂载 `private` 路由 |
| `PROJECT_NAME` | `Full Stack FastAPI Project` | pydantic-settings 必填项 |
| `SECRET_KEY` | `local-dev-secret-key-not-for-production` | JWT 签名密钥（本地占位，非真实密钥） |
| `FIRST_SUPERUSER` / `FIRST_SUPERUSER_PASSWORD` | `admin@example.com` / `localdevpassword` | 首次启动创建的超级用户 |
| `DATABASE_URL` | `sqlite:///./local-dev.db` | 相对 `backend/` 的 SQLite 文件 |
| `FRONTEND_HOST` | `http://localhost:5173` | CORS 允许来源 |
| `SMTP_HOST` / `EMAILS_FROM_EMAIL` | 空 | 置空后 `emails_enabled=False`，不连接任何 SMTP |

## 真实测试输出

启动耗时 2–3s 就绪（轮询 `GET /docs`）。启动日志关键行：

```
[run-local] running alembic migrations (sqlite)
INFO  [alembic.runtime.migration] Context impl SQLiteImpl.
[run-local] creating initial superuser
INFO:__main__:Initial data created
INFO:     Uvicorn running on http://0.0.0.0:8101 (Press CTRL+C to quit)
```

| # | 命令 | 状态码 | 响应体（前 200 字符） |
| --- | --- | ---: | --- |
| 1 | `curl -s http://127.0.0.1:8101/` | 200 | `<!doctype html><html lang="en">  <head><meta charset="utf-8" /><title>Local placeholder</title></head>  <body>    <h1>FastAPI backend is running</h1>    <p>Frontend was not built locally. Open <a` |
| 2 | `curl -s http://127.0.0.1:8101/api/v1/utils/health-check/` | 200 | `true` |
| 3 | `curl -s http://127.0.0.1:8101/docs` | 200 | `    <!DOCTYPE html>    <html>    <head>    <meta name="viewport" content="width=device-width, initial-scale=1.0">    <link type="text/css" rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swag` |
| 4 | `curl -s http://127.0.0.1:8101/api/v1/users/me`（无 token） | 401 | `{"detail":"Not authenticated"}` |
| 5 | `curl -s http://127.0.0.1:8101/api/v1/nope-does-not-exist` | 404 | `{"detail":"Not Found"}` |
| 6 | `curl -s -X POST http://127.0.0.1:8101/api/v1/utils/health-check/` | 405 | `{"detail":"Method Not Allowed"}` |
| 7 | `curl -s -X POST http://127.0.0.1:8101/api/v1/login/access-token -H 'Content-Type: application/x-www-form-urlencoded' -d 'username=admin@example.com&password=localdevpassword'` | 200 | `{"access_token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3OTc2NTMwNDEsInN1YiI6IjA5NmM4NjExLTliY2YtNGFkNy04MGJhLTBjYTc3ZTRjZmIxNCJ9...`（SQLite 读路径） |
| 8 | `curl -s -H "Authorization: Bearer $TOKEN" http://127.0.0.1:8101/api/v1/users/me` | 200 | `{"email":"admin@example.com","is_active":true,"is_superuser":true,"full_name":null,"id":"096c8611-9bcf-4ad7-80ba-0ca77e4cfb14","created_at":"2026-12-11T04:03:59.772947Z"}` |
| 9 | `curl -s -H "Authorization: Bearer $TOKEN" http://127.0.0.1:8101/api/v1/items/` | 200 | `{"data":[],"count":0}` |
| 10 | `curl -s -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"title":"smoke-test-item","description":"created by local verify"}' http://127.0.0.1:8101/api/v1/items/` | 200 | `{"title":"smoke-test-item","description":"created by local verify","id":"f4dd395d-05b5-4d27-a536-1280fc35513b","owner_id":"096c8611-9bcf-4ad7-80ba-0ca77e4cfb14","created_at":"2026-12-11T04:04:29.80334...`（SQLite 写路径，随后 `GET /api/v1/items/` 返回 `count: 1`） |

迁移后的 SQLite 结构（`sqlite_master` 实际输出，节选）：

```sql
CREATE TABLE user (email VARCHAR(255) NOT NULL, is_active BOOLEAN NOT NULL, is_superuser BOOLEAN NOT NULL,
  full_name VARCHAR(255), id VARCHAR(32) NOT NULL, hashed_password VARCHAR NOT NULL, created_at DATETIME,
  PRIMARY KEY (id));
CREATE UNIQUE INDEX ix_user_email ON user (email);
CREATE TABLE item (description VARCHAR(255), id VARCHAR(32) NOT NULL, title VARCHAR(255) NOT NULL,
  owner_id VARCHAR(32) NOT NULL, created_at DATETIME, PRIMARY KEY (id),
  FOREIGN KEY(owner_id) REFERENCES user (id) ON DELETE CASCADE);
```

验证后已 `kill` 进程并确认 8101 端口释放（`lsof -nP -iTCP:8101 -sTCP:LISTEN` 无输出）；测试生成的 `backend/local-dev.db` 已删除，下次启动会重新建库。

## 遗留问题

- 前端未构建：`GET /` 返回 `run-local.sh` 生成的占位 `index.html`，React 前端（`frontend/`，Vite + bun）需要 `bun install && bun run build`，属于生产构建，未执行。
- Docker 路径未验证：`compose.yml` / `Dockerfile` 仍指向 PostgreSQL 与前端构建镜像，未做任何修改，也不能在禁用 Docker 的环境下使用。
- 邮件能力关闭：`emails_enabled=False` 时 `POST /api/v1/password-recovery/{email}` 与 `POST /api/v1/utils/test-email/` 会因内部断言失败返回 500，未纳入验证范围。
- 依赖按 `pyproject.toml` 的版本区间解析（实测 fastapi 0.167.0、starlette 1.10.0、sqlmodel 0.0.50、SQLAlchemy 2.1.10），未使用上游 `uv.lock`（该 lock 面向 Python 3.14）。
- Alembic 的 SQLite 分支只实现了 `upgrade`，`downgrade` 为空；UUID 主键转换在 SQLite 上是“重建空表”，不迁移历史数据。PostgreSQL 原有迁移逻辑全部保留未改。
- SQLite 的外键 `ON DELETE CASCADE` 需要 `PRAGMA foreign_keys=ON` 才生效，当前引擎未开启该 PRAGMA，因此级联删除在本地不生效（PostgreSQL 下不受影响）。
- `.python-version` 文件仍是上游的 `3.14`，`run-local.sh` 通过 `uv venv --python 3.12` 显式覆盖；直接 `uv run` / `uv sync` 会按 3.14 解析。
- `SECRET_KEY` 等默认值在 `FASTAPI_ENV=development` 下仅告警，不能用于任何真实部署。

## Mock 接口与去依赖说明

- 去依赖项：移除数据库连接与初始化（`backend/app/core/db.py` 不再创建 engine，`init_db` 为空操作；`backend/app/initial_data.py` 不再连接数据库），`backend/app/api/deps.py` 的 `get_db` 不再使用 engine，数据库相关路由改为明确返回 503；`backend/app/core/config.py` 移除 `DATABASE_URL` 字段及校验，`SECRET_KEY`/`PROJECT_NAME`/`FIRST_SUPERUSER`/`FIRST_SUPERUSER_PASSWORD` 提供本地默认值，无数据库/SMTP 连接串也能加载；`.env` 已清理 SQLite 与 SMTP 配置，仅保留本地非敏感默认项；`run-local.sh` 去掉 `DATABASE_URL`/SMTP 导出、alembic 迁移与 initial_data 种子步骤，零外部依赖启动（仅 `PORT`，默认 8101 / `0.0.0.0`，及占位 `SECRET_KEY`）；`backend/scripts/prestart.sh` 不再执行迁移/种子；`alembic/env.py` 不再读取 `DATABASE_URL`；`backend/local-dev.db` 已删除。overlay `esa.jsonc` 移除 `buildCommand`（原 alembic + initial_data），仅保留 `framework=python` 与 `regionFunction(root=backend, entrypoint=app/main.py)`；overlay `.python-version` 保持 `3.12`，项目 `.python-version` 同步为 `3.12`。
- Mock 接口（公开、无需认证；实现于 `backend/app/api/routes/mock.py`，由 `backend/app/main.py` 在根路由注册；使用 FastAPI 原生 `APIRouter` + Pydantic `response_model`）：
  - `GET /mock/sync`：同步 `def` 路由（线程池执行），返回 `application/json`，含 `mock=ok`、`mode=sync`、`framework=fastapi` 与 3 条 `items`（`mock-item-1`~`mock-item-3`）。
  - `GET /mock/async`：原生 `async def` 路由（含 `await asyncio.sleep(0)`），返回 `mode=async`、`task={"id":1,"status":"done"}`。
  - `GET /mock/items/{item_id}`：同步 `def` 路由（路径参数），`/mock/items/1` 返回 `item={"id":1,"name":"mock-item-1"}`；不存在 ID（如 `/mock/items/9`）返回 404。
- 既有接口：`GET /` 仍由 `backend/app/frontend/index.html` 占位页返回（目录缺失时回退返回包含 `FastAPI` 的 JSON）；`GET /docs` 与 `GET /api/v1/utils/health-check/`（返回 `true`）不依赖数据库；无需 `DATABASE_URL`/`DB_*`/`REDIS_*`/`SMTP_*`/`EMAIL_*`/`TASKIQ_*` 等连接环境变量。
- 本地验证：`python -m py_compile` 检查改动 Python 文件；使用 `backend/.venv` 在 `PORT=8340 ./run-local.sh` 启动后 `curl` 三个 mock 接口及 `/`、`/docs`、`/api/v1/utils/health-check/`，确认状态码与响应体符合预期。
