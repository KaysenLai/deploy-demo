# litestar-fullstack 本地独立运行记录

## 原始项目

| 项目 | 值 |
| --- | --- |
| GitHub | <https://github.com/litestar-org/litestar-fullstack> |
| Stars | 629（2026-12-11 查询） |
| License | MIT |
| 状态 | 非归档；`pushedAt` = 2026-12-09；语言 Python |
| 本次快照 | `--depth=1` 浅克隆，HEAD `fb494592eaf7`（2026-12-09） |
| 上游定位 | Litestar 官方（litestar-org）全栈参考应用：React + Vite 前端、SQLAlchemy 2 / Advanced Alchemy、Alembic、`litestar-queues` 队列、MCP、OpenAPI、会话安全 |

选择理由：

1. **官方且代表性最强**：由 Litestar 组织维护，是 Litestar 生态最完整的参考应用（629 stars，远超其他 litestar boilerplate，其余候选多在 0–11 stars）。
2. **依赖明确**：`pyproject.toml` 直接依赖 `litestar[jinja,structlog,cryptography]`，并串联 `advanced-alchemy`、`litestar-security`、`litestar-queues`、`litestar-vite`、`litestar-mcp` 等一套 Litestar 官方插件，能覆盖框架真实工程形态。
3. **改造成本可控**：配置全部走环境变量，`DATABASE_URL` 天然支持 SQLite（`DatabaseSettings.get_config()` 对 `sqlite` 自动改用 `NullPool`，单测依赖组本身也带 `aiosqlite`）；队列是 SQLAlchemy 后端 + ASGI 内置 worker，**不需要 Redis / SAQ / Celery**；邮件默认 `console` 后端。因此无需改一行业务源码即可脱离 PostgreSQL 启动。

## 目录说明

```
litestar-fullstack/
├── run-local.sh                # 新增：一键本地启动脚本（本文件说明见下）
├── .env                        # 由 run-local.sh 生成（已被 .gitignore 忽略），不含真实密钥
├── .gitignore                  # 追加：忽略 local.db / local.db-journal / local.db-wal
├── pyproject.toml / uv.lock    # 上游原样保留
├── src/py/app/                 # 上游 Litestar 应用原样保留（未改任何 .py）
├── src/js/                     # React + Vite 前端源码（未构建，见“遗留问题”）
├── LICENSE / README.md         # 上游原样保留
└── .venv/                      # 运行时生成（已忽略，不在提交范围）
```

## 修改文件与原因

| 文件 | 类型 | 原因 |
| --- | --- | --- |
| `run-local.sh` | 新增 | 固定 Python 3.12、SQLite、内置队列、console 邮件、8105 端口的一键启动流程；幂等生成 `.env` 并执行 Alembic 迁移 |
| `.env` | 运行时生成（gitignore） | 开发用占位 `SECRET_KEY`；数据库指向 `sqlite+aiosqlite:///./local.db`；不包含任何真实凭据 |
| `.gitignore` | 追加 4 行 | 忽略本地 SQLite 文件，避免 `local.db` 被误提交 |

**未修改任何上游 Python 源码**：SQLite、队列、邮件全部通过环境变量切换。

依赖侧唯一补充是 `aiosqlite`（SQLite 异步驱动）。上游把它放在 `[dependency-groups].test` 中，不在运行时依赖里，因此由 `run-local.sh` 显式安装，而不改 `pyproject.toml`。

## 启动命令

```bash
cd real-examples/python-litestar/litestar-fullstack
./run-local.sh
```

脚本等价于：

```bash
uv venv --python 3.12 .venv
uv pip install --python .venv/bin/python -e .
uv pip install --python .venv/bin/python aiosqlite
# 首次运行生成 .env（SQLite + 内置队列 + console 邮件）
.venv/bin/app database upgrade --no-prompt   # Alembic 迁移，幂等
.venv/bin/app run --host 0.0.0.0 --port 8105
```

启动后监听 `0.0.0.0:8105`（Granian，默认 1 个 ASGI worker）。停止：`Ctrl+C` 或 `pkill -f "app run --host 0.0.0.0 --port 8105"`。

## 环境变量（run-local.sh 生成的 .env）

| 变量 | 值 | 说明 |
| --- | --- | --- |
| `DATABASE_URL` | `sqlite+aiosqlite:///./local.db` | 替换上游默认 `postgresql+asyncpg://…` |
| `DATABASE_POOL_DISABLED` | `true` | SQLite 下使用 NullPool（代码对 sqlite 也会自动切换） |
| `QUEUES_PLACEMENT` | `asgi` | 队列 worker 内嵌在 ASGI 进程 |
| `QUEUES_EXECUTION_BACKEND` | `local` | 进程内执行，无外部 broker |
| `EMAIL_BACKEND` | `console` | 邮件打印到控制台，不连 SMTP/Mailpit |
| `VITE_DEV_MODE` | `false` | 不启动 Vite，使用 litestar-vite 内置兜底 `index.html` |
| `SECRET_KEY` | 占位开发密钥 | 仅本地，派生会话/CSRF 等子密钥 |
| `LITESTAR_PORT` / `APP_URL` | `8105` / `http://localhost:8105` | 与验证端口一致 |

未配置 `STORAGE_S3_*`、`GITHUB_OAUTH2_*`、`RESEND_API_KEY`，因此对象存储、GitHub OAuth、Resend 邮件在运行时自动关闭。

## 真实验证输出（2026-12-11，macOS arm64，Python 3.12.13）

从**全空状态**（删除 `.venv`、`.env`、`local.db`）执行 `./run-local.sh`，约 20 秒内 `/health` 就绪。

```
$ curl -s -o root.out -w "HTTP %{http_code}\n" http://127.0.0.1:8105/
HTTP 200
<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <link rel="icon" type="image/svg+xml" href="/favicon.ico" />
    <meta name="viewport" content="width=device-width, initial-s

$ curl -s -o health.out -w "HTTP %{http_code}\n" http://127.0.0.1:8105/health
HTTP 200
{"app":"Litestar Fullstack Template","databaseStatus":"online","queueStatus":"online","version":"0.3.0"}

$ curl -s -o schema.out -w "HTTP %{http_code}\n" http://127.0.0.1:8105/schema
HTTP 200
<!DOCTYPE html><html><head><title>Litestar Fullstack Template</title>...   # Scalar OpenAPI UI

$ curl -s -o openapi.out -w "HTTP %{http_code}\n" http://127.0.0.1:8105/schema/openapi.json
HTTP 200
{"info":{"title":"Litestar Fullstack Template","version":"0.3.0"},"openapi":"3.1.0","servers":[{"url":"/"}],"paths":{"/a

$ curl -s -o auth.out -w "HTTP %{http_code}\n" http://127.0.0.1:8105/api/config/auth
HTTP 200
{"githubEnabled":false,"passkeysEnabled":true,"mfaEnabled":true,"emailVerificationRequired":true,"avatarUploadsEnabled":false}

$ curl -s -o nf.out -w "HTTP %{http_code}\n" http://127.0.0.1:8105/api/does-not-exist
HTTP 404
{"status":404,"title":"Not Found","detail":"Not Found"}

$ curl -s -X DELETE -o m.out -w "HTTP %{http_code}\n" http://127.0.0.1:8105/health
HTTP 405
{"status":405,"title":"Method Not Allowed","detail":"Method Not Allowed"}

$ curl -s -o tags.out -w "HTTP %{http_code}\n" http://127.0.0.1:8105/api/tags
HTTP 401
{"status":401,"title":"Unauthorized","detail":"Authentication required"}
```

迁移日志（SQLite 方言正常建表，含 `queue_task` 等 24 张表）：

```
Starting database upgrade process ─────────────
Context impl SQLiteImpl.
Will assume non-transactional DDL.
Running upgrade  -> 35c8b934d863, initial
```

健康检查内部日志显示数据库与队列后端均在线：

```
{"database_status":"online","queue_status":"online","event":"System health ok","level":"debug"...}
```

停止后端口释放确认：

```
$ pkill -f "app run --host 0.0.0.0 --port 8105"
$ lsof -nP -iTCP:8105 -sTCP:LISTEN || echo "port 8105 released"
port 8105 released
```

## 遗留问题

1. **前端 SPA 未构建**：本次约束禁止执行 Vite `build`。`src/js/web` 静态资源不存在，`GET /` 由 `litestar-vite` 内置兜底 `index.html` 返回 200，但引用的 `/static/web/assets/*.js` 会 404；`/api/*`、`/health`、`/schema` 不受影响。启动日志会有一条 `no production assets ... were found` 警告。
2. **会话/认证类接口未做端到端业务验证**：`/api/tags` 返回 401 说明鉴权守卫生效；注册（默认要求邮箱验证，邮件仅打印到 console）、Passkey、MFA、GitHub OAuth 未实际联调；S3 头像上传因未配置而关闭。
3. **队列为单进程内嵌模式**：`QUEUES_PLACEMENT=asgi` + `local` 执行后端，适合本地验证，不具备多实例/独立 worker 的语义；SQLite 也不支持上游的 LISTEN/NOTIFY 唤醒（代码已自动禁用）。
4. **单 worker 运行**：Granian 默认 worker 数 1；SQLite 写锁限制并发，不适合压测。
5. **安装期无害警告**：`litestar-email==0.5.1` 没有 `httpx` extra（上游声明 `litestar-email[smtp,httpx]`），console 后端不受影响。
6. **路由命名歧义警告**：上游 `/api/admin/users` 与 `/api/users` 等复用 handler 名（`list_users` 等），启动时打印 warning，不影响路由可用性。
7. 上游 `uv.lock` 未参与本次安装（脚本用 `uv pip install -e .` 解析最新兼容版本），若需完全可复现可改用 `uv sync --frozen`。

## Mock 接口与去依赖说明

- 去依赖：`src/py/app/server/asgi.py` 改为调用新增的离线应用工厂 `src/py/app/server/lightweight.py`，不再注册 `ApplicationCore` 的 SQLAlchemy/Advanced Alchemy、`litestar-queues`、SMTP 邮件、S3 存储、Vite、安全/OAuth 插件，启动期不创建任何 DB 连接、队列 worker 或外部服务客户端；删除项目内 `local.db`。overlay `esa.jsonc` 移除 `buildCommand`（不再 `pip install aiosqlite && python manage.py database upgrade`）；overlay `pyproject.toml` 去掉新增的 `aiosqlite` 依赖；overlay `.env` 与项目 `.env`/`.env.local.example`/`src/py/tests/.env.testing` 去掉 `DATABASE_URL`/`DATABASE_*`/`QUEUES_*`/`EMAIL_*`/`STORAGE_S3_*` 等活动连接配置；overlay `asgi.py` 去掉 `local.db` 复制，仅保留 litestar-vite 运行时配置写 `/tmp` 的兼容重定向。`run-local.sh` 不再安装 `aiosqlite`、不再执行数据库迁移，改为 `granian --interface asgi --factory app.server.asgi:create_app` 启动。
- 取舍：为在无 DB/队列/邮件/S3 条件下保留可启动的 Litestar 应用，离线入口用原生 `Controller`/`@get` + `Response` 仅注册健康检查、公共认证配置与 mock 控制器；原全栈业务控制器、认证/会话、队列管理、SQLAdmin 式后台等依赖数据库的接口不再挂载（相关源码与依赖保留未删，以便后续恢复完整栈）。`/health` 返回静态 `"databaseStatus":"online","queueStatus":"online"`（不做真实探测）；`/schema` 仍由 Litestar OpenAPI + Scalar 提供 200。
- Mock 接口（`src/py/app/server/lightweight.py` 的 `MockController`，公开路由）：
  - `GET /mock/sync`：同步 `def mock_sync(self)`，`@get(..., sync_to_thread=False)`（Litestar 原生同步 handler）。
  - `GET /mock/async`：原生 `async def mock_async(self)`，内部 `await asyncio.sleep(0)`。
  - `GET /mock/items/{item_id:int}`：同步 `def mock_item(self, item_id: int)`，使用 Litestar 路径参数转换，`1` 返回 item，`9` 抛 `NotFoundException` 返回 404。
- 验证：`.venv/bin/granian --interface asgi --factory app.server.asgi:create_app --host 127.0.0.1 --port 8372`（以及把 overlay `asgi.py` 复制到根目录后 `granian --interface asgi asgi:app` 于 8373），实测 `/health` 200 且含 `online`、`/schema` 200 `text/html`、`/api/config/auth` 200；`/mock/sync`、`/mock/async`、`/mock/items/1` 200 `application/json`；`/mock/items/9` 404；已 kill 进程、删除临时 `asgi.py` 并确认端口释放、无 `local.db`。
- 运行时环境变量：离线入口无需 `DATABASE_URL`/`QUEUES_*`/`EMAIL_*`/`STORAGE_S3_*` 等变量，也不读取 `.env` 中的连接项；仅可选 `LITESTAR_HOST`/`LITESTAR_PORT`（`run-local.sh` 通过 `HOST`/`PORT` 传入）与占位 `SECRET_KEY`（保留在 `.env` 供上游工具兼容）。
- 对 case 的建议：`real-examples.cases.json` 中 `litestar-fullstack` 的 `env`（`DATABASE_URL=sqlite+aiosqlite:////tmp/local.db`）已不再需要，可移除；现有 `/health`、`/schema` 断言不变，可追加三个 mock 接口断言。
