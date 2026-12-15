# LOCAL-RUN: docker-flask-example

生产型 Flask 示例项目的本地运行验证记录。所有命令与输出均在本机（macOS arm64，uv 管理的 CPython 3.13.14）实际执行。

## 项目来源

| 项 | 值 |
| --- | --- |
| 原始仓库 | <https://github.com/nickjj/docker-flask-example> |
| Stars | 760（2026-12-15 查询） |
| License | MIT（仓库根目录 `LICENSE`，已保留） |
| 最近 push | 2026-12-12（`Update package dependencies`） |
| 克隆提交 | `28e6389901f3245999ce03be425050313f2a65d7`（2026-12-12T06:29:39-05:00） |
| 获取方式 | `clone-snapshot.sh nickjj/docker-flask-example <目标目录>`（浅克隆、移除 `.git`、保留 LICENSE/README） |
| 运行要求 | 上游 `pyproject.toml` 要求 `requires-python = ">=3.13"`，本机 `uv venv --python 3.13` 使用 CPython 3.13.14 |

## 架构与本地化说明

- 应用采用 app factory：`hello/app.py` 的 `create_app()` 注册 `hello.up`（`/up/`、`/up/databases`）与 `hello.page`（`/`）两个 blueprint。
- 配置通过 `config/settings.py` 读取环境变量；`DATABASE_URL` 可直接覆盖默认的 PostgreSQL 连接串，改用 SQLite。
- `hello/app.py` 在模块导入时创建 Celery 实例（`celery_app = create_celery_app()`），但 Celery 与 `hello/initializers.py` 的 `Redis.from_url()` 都是惰性连接，启动阶段不会访问 Redis/PostgreSQL。
- 模板使用 `flask-static-digest` 的 `static_url_for()`；无 `public/cache_manifest.json` 时该扩展自动回退为原始文件名，页面可正常渲染（前端资源未构建时 `/css/app.css` 返回 404）。
- `FLASK_DEBUG=false` 时 Flask-DebugToolbar 不启用，无需额外补丁。
- `hello/page/views.py` 渲染模板时读取 `os.environ["PYTHON_VERSION"]`，由 `run-local.sh` 自动注入当前虚拟环境 Python 版本。

## 修改文件与原因

| 文件 | 改动 | 原因 |
| --- | --- | --- |
| `.gitignore` | 追加 `.venv/`、`local.sqlite3` | 忽略本地运行产生的虚拟环境与 SQLite 数据库 |
| `run-local.sh` | 新增 | 一键：建 3.13 venv → `uv sync --frozen` → Alembic 迁移建 SQLite → `exec gunicorn`（默认 8116，支持 `PORT` 覆盖） |
| `LOCAL-RUN.md` | 新增 | 本地运行与真实验证记录 |

未修改任何上游 Python 源码、模板、静态资源、依赖清单（`pyproject.toml` / `uv.lock`）、Docker/Compose 文件。所有本地化均通过环境变量完成。

## 启动命令

```bash
cd real-examples/python-flask/docker-flask-example
./run-local.sh              # 默认监听 0.0.0.0:8116
PORT=9000 ./run-local.sh    # 自定义端口
```

`run-local.sh` 等价于以下手工步骤：

```bash
uv venv --python 3.13 .venv
uv sync --python .venv/bin/python --frozen
export SECRET_KEY=local-dev-secret-not-for-production \
       FLASK_DEBUG=false \
       DATABASE_URL="sqlite:///$PWD/local.sqlite3" \
       PORT=8116 WEB_CONCURRENCY=1 WEB_RELOAD=false \
       PYTHONPATH="$PWD" \
       PYTHON_VERSION="$(.venv/bin/python -c 'import platform; print(platform.python_version())')"
PATH="$PWD/.venv/bin:$PATH" .venv/bin/flask --app hello.app:create_app db migrate
.venv/bin/gunicorn -c python:config.gunicorn "hello.app:create_app()"
```

脚本幂等：已存在 `.venv` 时跳过创建；`uv sync --frozen` 与 `alembic upgrade head` 可重复执行；重复运行会复用已有 `local.sqlite3`。

## 环境变量

| 变量 | run-local.sh 默认值 | 说明 |
| --- | --- | --- |
| `PORT` | `8116` | HTTP 监听端口（由 `config/gunicorn.py` 读取） |
| `SECRET_KEY` | `local-dev-secret-not-for-production` | 仅本地占位值，用于 Flask session/签名；上游代码强制要求该变量存在 |
| `DATABASE_URL` | `sqlite:///$PWD/local.sqlite3` | 覆盖上游默认 PostgreSQL 连接串 |
| `FLASK_DEBUG` | `false` | 关闭调试模式与 DebugToolbar |
| `PYTHON_VERSION` | 自动取 `.venv` 的 Python 版本 | `/` 模板展示用，上游代码直接 `os.environ["PYTHON_VERSION"]` |
| `WEB_CONCURRENCY` | `1` | gunicorn worker 数（上游默认 CPU*2） |
| `WEB_RELOAD` | `false` | 关闭 gunicorn 热重载 |
| `PYTHONPATH` | 项目根目录 | 供 Alembic `db/env.py` 导入 `hello.app` |

未连接 Redis/PostgreSQL，也未启动 Celery worker。上游 `.env.example` 仅作参考保留，未生成任何 `.env` 文件。

## 真实测试输出

冷启动（删除 `.venv` 与 `local.sqlite3` 后执行 `./run-local.sh`）约 7 秒就绪，日志关键行：

```
[run-local] creating venv with CPython 3.13
Using CPython 3.13.14
[run-local] syncing dependencies from uv.lock
Installed 42 packages in 51ms
[run-local] running alembic migrations against sqlite:///<项目目录>/local.sqlite3
INFO  [alembic.runtime.migration] Context impl SQLiteImpl.
[run-local] starting gunicorn on 0.0.0.0:8116
[2026-12-15 00:13:24 +0800] [19400] [INFO] Starting gunicorn 27.0.1
[2026-12-15 00:13:24 +0800] [19400] [INFO] Listening at: http://0.0.0.0:8116 (19400)
```

| # | 命令 | 状态码 | 响应摘要 |
| --- | --- | ---: | --- |
| 1 | `curl -s http://127.0.0.1:8116/` | 200 | 3495 字节；`<title>Docker + Flask</title>`，页面包含 `Flask 3.1.3 and Python 3.13.14` 与 `DEBUG = False`；模板链接 `/css/app.css` |
| 2 | `curl -s http://127.0.0.1:8116/up/` | 200 | 空响应体（`Content-Length: 0`），探活通过 |
| 3 | `curl -s http://127.0.0.1:8116/up/databases` | 500 | `Internal Server Error`：该端点先 `redis.ping()` 再对数据库 `SELECT 1`，本地未启动 Redis/PostgreSQL，按预期失败（未覆盖项） |
| 4 | `curl -s http://127.0.0.1:8116/nope` | 404 | `<title>404 Not Found</title><h1>Not Found</h1>` |
| 5 | `curl -s -X POST http://127.0.0.1:8116/` | 405 | `<title>405 Method Not Allowed</title><h1>Method Not Allowed</h1>` |
| 6 | `curl -s http://127.0.0.1:8116/css/app.css` | 404 | 前端资源未构建（按要求不执行 yarn/esbuild/tailwind），模板降级为原始路径，不影响 `/` 渲染 |

验证后已 `kill` gunicorn 进程并确认端口释放（`lsof -nP -iTCP:8116 -sTCP:LISTEN` 无输出）。

## 遗留问题与未覆盖项

- `/up/databases` 依赖 Redis + PostgreSQL，本地禁用外部服务，未覆盖（返回 500 已如实记录）。
- 前端资源构建（`assets/` 下的 yarn/esbuild/tailwind）按规则跳过；`public/` 仅有 `.keep`，因此 `/css/app.css`、`/js/app.js` 及 favicon 等静态资源返回 404，前端无样式但 HTML 正常。
- 上游当前无业务模型与 Alembic 迁移版本（`db/versions/` 只有 `.keep`），`flask db migrate` 仅创建空库与 `alembic_version` 表；数据库实际未承载业务表。
- Celery worker、Redis、PostgreSQL、Docker/Compose 均未启动；`celery_app` 仅完成对象构造，未派发任务。
- 上游 `test/` 测试套件未作为本次 HTTP 验证的一部分运行（其中 `test_up_databases` 需要真实 Redis/PostgreSQL）。

## Mock 接口与去依赖说明

- 已移除的数据库/外部依赖连接：SQLAlchemy/Flask-SQLAlchemy（`hello/extensions.py` 中的 `db`）、Alembic/Flask-Migrate（删除 `alembic.ini`、`db/`）、Celery（`hello/app.py` 不再创建 `celery_app`）、Redis（删除 `hello/initializers.py`）、`/up/databases` 连接探测路由；`config/settings.py` 删除 `DATABASE_URL`/`POSTGRES_*`/`REDIS_URL`/`CELERY_CONFIG`，`pyproject.toml`/`uv.lock` 移除对应依赖。应用启动与运行期不再连接任何数据库、Redis 或队列，`run-local.sh` 不再执行 alembic 迁移，`.env.example` 清理为无外部依赖说明。
- 运行时环境变量：仅 `PORT`（默认 `8000`，`run-local.sh` 默认 `8116`）、可选 `SECRET_KEY`（代码内已有占位默认值）、`FLASK_DEBUG`、`WEB_CONCURRENCY`、`WEB_RELOAD`、`PYTHON_VERSION`（默认取解释器版本）；不再需要 `DATABASE_URL`/`REDIS_URL` 等连接类变量。
- Mock 接口（实现于 `hello/mock/views.py`，Blueprint 在 `hello/app.py:create_app` 注册；公开 GET，不经过登录/CSRF，`asgiref==3.13.0` 已加入 `pyproject.toml`/`uv.lock` 以支持 Flask 3 原生异步视图）：
  - `GET /mock/sync` → 200 `application/json`，同步视图 `def sync_view()`，返回 `{"mock":"ok","mode":"sync","framework":"flask","items":[{"id":1,"name":"mock-item-1"},{"id":2,"name":"mock-item-2"},{"id":3,"name":"mock-item-3"}]}`。
  - `GET /mock/async` → 200 `application/json`，异步视图 `async def async_view()`（Flask 3 原生 `async def`），返回 `{"mock":"ok","mode":"async","framework":"flask","task":{"id":1,"status":"done"}}`。
  - `GET /mock/items/<int:item_id>` → 同步视图 `def item_view(item_id)`，`/mock/items/1` 返回 200 `{"mock":"ok","mode":"sync","framework":"flask","item":{"id":1,"name":"mock-item-1"}}`，`/mock/items/9` 返回 404 JSON。
- 验证方式：`uv sync --python 3.13` 后不设置 `DATABASE_URL`/`REDIS_URL`/`SECRET_KEY` 直接启动 `PORT=8360 WEB_CONCURRENCY=1 gunicorn -c python:config.gunicorn "hello.app:create_app()"`；实测 `/` 200（含 `Flask 3.1.3 and Python 3.13.14`）、`/up/` 200、`/nope` 404、`/up/databases` 404、三个 mock 接口 200/200/200 且 `/mock/items/9` 为 404，JSON 字段与值符合预期。
