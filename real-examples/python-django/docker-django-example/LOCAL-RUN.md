# docker-django-example 本地启动记录

## 来源与选型

| 项 | 值 |
| --- | --- |
| 原始仓库 | <https://github.com/nickjj/docker-django-example> |
| 仓库说明 | An example Django app running in Docker（生产型 Django 示例：`src/config` + `pages` / `up` app、Celery + Redis、PostgreSQL、WhiteNoise、debug toolbar、uv.lock） |
| Stars | 1,529（2026-12-15 通过 `gh api` 查询快照） |
| License | MIT |
| 最近推送 | 2026-12-12（`pushed_at: 2026-12-12T12:50:40Z`） |
| 归档状态 | 未归档 |
| 克隆的提交 | `77bac24c106a2c6729c967ba176f5beff0345527`（"Update package dependencies"，2026-12-12） |
| 框架依赖证据 | `pyproject.toml` 锁定 `django==6.1.4`、`celery==5.7.0`、`redis==8.2.0`、`psycopg==3.3.10`、`whitenoise==6.12.0`、`django-debug-toolbar==9.0.0`、`gunicorn==27.0.1`、`setuptools==84.2.1`，附 `uv.lock` |
| Python 要求 | `requires-python = ">=3.13"`；本地用 uv 已有的 CPython 3.13.14 |

选型理由：同类生产级 Django 样板中星标与维护活跃度最高，包含健康检查（`/up/`）、签名 Cookie 会话、WhiteNoise、严格锁定的 `uv.lock` 与 bin/run 运维脚本，能代表"真实生产工程形态"；上游强依赖 PostgreSQL / Redis / Celery，需要做最小本地化改造。

## 原始工程形态

- 布局：`src/config/`（settings / urls / wsgi / asgi / gunicorn / celery）+ `src/pages/`（首页 `/`）+ `src/up/`（`/up/` 空响应探活、`/up/databases` 同时 ping Redis 与数据库）+ `src/templates/layouts/`。另有 `assets/`（Node + esbuild + Tailwind 前端源，本地不构建）、`public/`（前端构建产物目录，克隆后仅 `.keep`）、`public_collected/`（collectstatic 输出目录，仅 `.keep`）、`Dockerfile`、`compose.yaml`、`run`、`bin/`。
- 主要路由：`/`（首页，显示 Django/Python 版本与 DEBUG 状态）、`/up/`（200 空体）、`/up/databases`（Redis ping + DB 连接检查）、`/admin/`、`/admin/login/`、`/__debug__/`（debug toolbar）。
- 原始配置：PostgreSQL（`POSTGRES_*`）、Redis 缓存 `RedisCache` + Celery broker/result 均指向 `REDIS_URL`、`CompressedManifestStaticFilesStorage`、`STATICFILES_DIRS=["/public", ...]`、`STATIC_ROOT="/public_collected"`（容器内绝对路径）、`SECRET_KEY` 强制从环境变量读取、`pages.views` 读取 `PYTHON_VERSION` 环境变量用于页面展示、`from distutils.util import strtobool`（依赖 pyproject 中的 `setuptools` 提供兼容层）。
- 会话：`SESSION_ENGINE = "django.contrib.sessions.backends.signed_cookies"`，无需服务端会话存储。

## 为本地运行所做的修改

对上游源码只做了 2 个文件的小范围"环境变量开关"补丁，全部默认值保持上游原行为，不破坏 Docker 用法：

| 文件 | 改动 | 原因 |
| --- | --- | --- |
| `src/config/settings.py` | 新增 `ENABLE_DEBUG_TOOLBAR`（默认 `true`），控制 debug_toolbar app/middleware 与 `INTERNAL_IPS` 块 | 本地可关闭 debug toolbar（`ENABLE_DEBUG_TOOLBAR=false`），不必卸载已安装包 |
| `src/config/settings.py` | `DATABASES` 增加 `USE_SQLITE` 开关（默认 `false` 走原 PostgreSQL）；开启后使用 `django.db.backends.sqlite3`，库路径可用 `SQLITE_DB_PATH` 指定（默认 `BASE_DIR/../db.sqlite3`） | 无 PostgreSQL 本地可启动 |
| `src/config/settings.py` | `CACHES` 增加 `USE_LOCMEM_CACHE` 开关（默认 `false` 走原 `RedisCache`）；开启后使用 `LocMemCache` | 无 Redis 本地可启动 |
| `src/config/settings.py` | `STORAGES["staticfiles"]["BACKEND"]` 改为读取 `STATICFILES_STORAGE_BACKEND`（默认仍为 `whitenoise.storage.CompressedManifestStaticFilesStorage`） | 未构建前端资源时不生成 manifest，本地改用 `StaticFilesStorage` 避免 `{% static %}` 查 manifest 报错 |
| `src/config/settings.py` | `STATICFILES_DIRS`、`STATIC_ROOT` 改为读取同名环境变量（默认仍为 `/public` 与 `/public_collected`） | 上游写死容器内绝对路径，本地改为项目目录 |
| `src/config/urls.py` | `__debug__/` 挂载条件由 `if not settings.TESTING` 改为 `if not settings.TESTING and settings.ENABLE_DEBUG_TOOLBAR` | 与 settings 开关联动关闭 debug toolbar 路由 |
| `run-local.sh` | 新增 | 一条命令可重复启动：`uv venv --python 3.13 .venv` → `uv sync --frozen --no-install-project` → `migrate` → `collectstatic` → `exec manage.py runserver 0.0.0.0:${PORT} --noreload` |
| `LOCAL-RUN.md` | 新增 | 本记录 |

未修改：`src/pages/`、`src/up/`、`templates/`、`assets/`、`pyproject.toml`、`uv.lock`、`Dockerfile`、`compose.yaml`、`bin/`、`.env.example`。未启动 Celery worker（未执行 `celery` 命令，`config/__init__.py` import 时仅构造 `Celery` 实例，不会连接 Redis）；未构建 Node 前端；未创建 `.env` 文件；`REDIS_URL` 仅设为占位 `redis://127.0.0.1:6379/0`（无服务监听）。

## 环境变量

`run-local.sh` 内置以下默认值（均可被外部环境覆盖）：

| 变量 | 默认（run-local.sh 内） | 说明 |
| --- | --- | --- |
| `PORT` | `8119` | 监听端口 |
| `PYTHON_VERSION` | `3.13` | 传给 `uv venv --python` 的目标版本（本机 CPython 3.13.14）；脚本随后会把它改写为实际 Python 版本号（如 `3.13.14`）供首页展示 |
| `SECRET_KEY` | `local-dev-only-not-a-real-secret` | 上游必填，占位值 |
| `DEBUG` | `true` | 上游默认 `false`，本地开发开启 |
| `ENABLE_DEBUG_TOOLBAR` | `false` | 新增开关，关闭 debug toolbar |
| `ALLOWED_HOSTS` | `.localhost,127.0.0.1,[::1]` | 与上游默认一致 |
| `USE_SQLITE` | `true` | 新增开关，启用 SQLite |
| `SQLITE_DB_PATH` | `<项目目录>/db.sqlite3` | SQLite 文件路径 |
| `USE_LOCMEM_CACHE` | `true` | 新增开关，启用 LocMemCache |
| `REDIS_URL` | `redis://127.0.0.1:6379/0` | 上游默认 `redis://redis:6379/0`；本地无 Redis，仅作占位供导入 |
| `STATICFILES_STORAGE_BACKEND` | `django.contrib.staticfiles.storage.StaticFilesStorage` | 新增开关，跳过 manifest 摘要 |
| `STATICFILES_DIRS` | `<项目目录>/public` | 覆盖上游容器绝对路径 `/public` |
| `STATIC_ROOT` | `<项目目录>/public_collected` | 覆盖上游容器绝对路径 `/public_collected` |

## 启动

```sh
cd real-examples/python-django/docker-django-example
./run-local.sh                  # 默认 0.0.0.0:8119，可用 PORT=xxxx ./run-local.sh 覆盖
```

首次执行创建 `.venv`（CPython 3.13.14）并用 `uv sync --frozen` 按 `uv.lock` 安装 25 个包（首次下载约 1 分多钟；本机因 `uv.lock` 含 `psycopg` 等纯 Python/二进制包无需编译），随后 `migrate`、`collectstatic` 并启动 `runserver`。第二次执行实测约 6 秒就绪（"No migrations to apply."）。

## 真实验证记录

测试环境：macOS arm64，CPython 3.13.14（uv 管理），`./run-local.sh` 后台启动，轮询 `GET /up/` 就绪后逐条 curl。日志时间戳 2026-12-14 16:12 UTC。

```
$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8119/
200 3289
$ curl -s http://127.0.0.1:8119/ | grep -oE 'Django [0-9.]+ and Python [0-9.]+|DEBUG = [A-Za-z]+|<title>[^<]+</title>'
<title>Docker + Django</title>
Django 6.1.4 and Python 3.13.14
DEBUG = True

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8119/up/
200 0
（/up/ 返回空响应体）

$ curl -s -o /dev/null -w '%{http_code} redirect=%{redirect_url}\n' http://127.0.0.1:8119/admin/
302 redirect=http://127.0.0.1:8119/admin/login/?next=/admin/
$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8119/admin/login/
200 4294

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8119/no-such-page
404 2675

# debug toolbar 已关闭（ENABLE_DEBUG_TOOLBAR=false）
$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8119/__debug__/
404 2669

# 方法/CSRF 校验
$ curl -s -o /dev/null -w '%{http_code}\n' -X DELETE http://127.0.0.1:8119/
403

# 未构建前端导致静态资源缺失（预期 404）
$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8119/static/css/app.css
404 1900

# 依赖 Redis 的探活路由（本次未启动 Redis，预期失败）
$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8119/up/databases
500 133732
# 服务端日志尾部：
# redis.exceptions.ConnectionError: Error 61 connecting to 127.0.0.1:6379. Connection refused.
# [14/Dec/2026 16:12:09] "GET /up/databases HTTP/1.1" 500 133732

$ curl -sI http://127.0.0.1:8119/ | head -6
HTTP/1.1 200 OK
Date: Mon, 14 Dec 2026 16:12:09 GMT
Server: WSGIServer/0.2 CPython/3.13.14
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Content-Length: 3289
```

有效配置核对（使用 run-local.sh 同等环境变量在 `src/` 下执行）：

```
DB: django.db.backends.sqlite3 /Users/.../docker-django-example/src/../db.sqlite3
CACHE: django.core.cache.backends.locmem.LocMemCache
DEBUG_TOOLBAR: False
STORAGE: django.contrib.staticfiles.storage.StaticFilesStorage
APPS_HAS_TOOLBAR: False
```

启动日志片段：

```
Using CPython 3.13.14
Creating virtual environment at: .venv
Installed 25 packages in 75ms
Applying sessions.0001_initial... OK
Starting docker-django-example on http://127.0.0.1:8119/ (python 3.13.14)
[14/Dec/2026 16:12:06] "GET /up/ HTTP/1.1" 200 0
[14/Dec/2026 16:12:09] "GET / HTTP/1.1" 200 3289
[14/Dec/2026 16:12:09] "GET /up/databases HTTP/1.1" 500 133732
```

验证结束后 `pkill -f "manage.py runserver 0.0.0.0:8119"`，`lsof -nP -iTCP:8119 -sTCP:LISTEN` 无输出，端口已释放；`.venv/`、`db.sqlite3`、`public_collected/` 下新增的 `admin/` 目录、`__pycache__` 均已清理（保留上游跟踪的 `.keep`）。

## 边界与未覆盖项

- `/up/databases` 未跑通：该路由按上游设计会 `redis.ping()` 并 `connection.ensure_connection()`，本地未启动 Redis，返回 500 `redis.exceptions.ConnectionError: Error 61 connecting to 127.0.0.1:6379`；这是未覆盖的外部依赖路由，非本地改造失败。SQLite 连接本身可用（migrate 已通过）。
- 未启动 Celery worker 与 Redis broker；仓库内目前没有业务 task 定义（仅 `config/celery.py` 装配），`config/__init__.py` 导入 `celery_app` 不会建立连接，已验证不影响启动与页面访问。
- 未构建 `assets/` 前端（esbuild/Tailwind），`public/` 仅有 `.keep`，因此 `collectstatic` 只产出了 admin 静态资源；首页引用的 `/static/css/app.css`、`/static/js/app.js` 等为 404（预期），HTML 本身 200 正常渲染。
- 未验证 admin 登录后的写操作、`/__debug__/`（已关闭）；未运行上游 `tests.py`（`up.tests.test_up_databases` 依赖 Redis，预期失败）。
- `from distutils.util import strtobool` 依赖 `setuptools` 的兼容层（上游 `pyproject.toml` 已锁定 `setuptools==84.2.1`），若未来移除 setuptools 需改写该导入。
- `DEBUG=true`、占位 `SECRET_KEY`、SQLite、LocMemCache、无 manifest 静态均只适合本地演示；生产仍应按上游 `.env.example` / `Dockerfile` / `compose.yaml` 使用 PostgreSQL、Redis、manifest 存储与 gunicorn。

## Mock 接口与去依赖说明

- 移除的 DB/外部依赖：原 PostgreSQL/SQLite 切换逻辑全部移除，`DATABASES` 固定为 `django.db.backends.dummy`；CACHES 固定为 LocMemCache，删除 `REDIS_URL`/`CELERY_*` 配置与 `config/celery.py`（`config/__init__.py` 不再导入 Celery）；`/up/views.py` 移除 Redis 客户端与数据库连接检查（`/up/databases` 直接返回 200 `ok`）；会话/消息走签名 Cookie，邮件走 console backend（无 SMTP）；移除 `django-debug-toolbar` 的运行期接入。`run-local.sh` 不再执行 `migrate`，`.env.example` 已移除 PostgreSQL/Redis/Celery 连接串。ESA overlay 的 `src/config/esa_settings.py` 仅保留 `ALLOWED_HOSTS=["*"]`，`esa.jsonc` buildCommand 仅保留 `collectstatic`。
- 新增公开 GET mock 接口（`src/config/mock_views.py`，路由注册在 `src/config/urls.py`，无需登录、不查数据库）：
  - `GET /mock/sync`：同步函数视图 `def mock_sync(request)` + `JsonResponse`，返回 `{"mock":"ok","mode":"sync","framework":"django","items":[...]}`。
  - `GET /mock/async`：Django 原生异步视图 `async def mock_async(request)`（`await asyncio.sleep(0)`）+ `JsonResponse`，返回 `{"mock":"ok","mode":"async","framework":"django","task":{"id":1,"status":"done"}}`。
  - `GET /mock/items/1`：路径参数路由 `/mock/items/<int:pk>`，同步函数视图 `def mock_item(request, pk)`，返回 `{"mock":"ok","mode":"sync","framework":"django","item":{"id":1,"name":"mock-item-1"}}`；未知 id（如 `/mock/items/9`）返回 404 JSON。
- 验证方式：本地 `./run-local.sh`（无需任何 DB/Redis 环境变量，仅可选 `PORT`）或 `cd src && python manage.py runserver 0.0.0.0:8351`（先 `collectstatic`），然后 `curl /mock/sync`、`/mock/async`、`/mock/items/1`、`/`、`/up/`、`/admin/login/`、`/no-such-page`。运行时仅需可选的 `SECRET_KEY` 占位值、`DEBUG`、`ALLOWED_HOSTS`、`STATIC_ROOT` 与端口，不再需要 `USE_SQLITE`/`SQLITE_DB_PATH`/`USE_LOCMEM_CACHE`/`REDIS_URL`/`POSTGRES_*` 等连接变量。
