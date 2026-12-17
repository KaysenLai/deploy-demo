# django-locallibrary-tutorial 本地启动记录

## 来源与选型

| 项 | 值 |
| --- | --- |
| 原始仓库 | <https://github.com/mdn/django-locallibrary-tutorial> |
| 仓库说明 | MDN 官方 Django 教程应用 LocalLibrary（catalog app：模型 / Admin / 表单 / 认证 / 模板 / 测试） |
| Stars | 1,691（2026-12-15 通过 `gh api` 查询快照） |
| License | CC0-1.0 |
| 最近推送 | 2026-12-14（`pushed_at: 2026-12-14T14:43:08Z`） |
| 归档状态 | 未归档 |
| 克隆的提交 | `d7dd231d35323ea43eb0ce53f3cb2a225939ec16`（"Update contributing guide (#184)"，2026-12-14） |
| 框架依赖证据 | `requirements.txt` 锁定 `Django==6.1.1`、`dj-database-url==3.1.2`、`whitenoise==6.12.0`、`gunicorn==26.2.0`、`psycopg==3.3.6`、`python-dotenv==1.2.3` |
| Python 要求 | Django 6.1 要求 Python ≥ 3.12（README 注明）；上游 `runtime.txt` 写的是 `python-3.14.7`，本地用 uv 管理的 CPython 3.13.14 实测可运行 |

选型理由：这是 MDN 官方维护的经典 Django 工程形态（`locallibrary/` 项目包 + 单 `catalog` app，全站模板/视图/表单/Admin/认证齐全），默认数据库即 SQLite，邮件使用 console backend，没有任何 Redis/Celery/OAuth 等外部依赖，原生即可本地启动。

## 原始工程形态

- 工程布局：`locallibrary/`（settings / urls / wsgi / asgi）+ `catalog`（模型 `Author/Book/BookInstance/Genre/Language`、通用列表/详情视图、表单、Admin）+ `templates/registration/`（登录/登出/密码重置）。
- 路由：`/`（301 重定向到 `/catalog/`）、`/catalog/`（首页计数）、`/catalog/books/`、`/catalog/authors/`、`/catalog/book/<id>`、`/catalog/mybooks/`（登录后）、`/catalog/book/create/` 等 CRUD（view 权限装饰器，未登录 302 到登录页）、`/admin/`、`/accounts/login/` 等。
- 数据库：`settings.py` 默认 `django.db.backends.sqlite3`（`db.sqlite3`）；仅当设置 `DATABASE_URL` 环境变量时才通过 `dj-database-url` 覆盖。
- 静态资源：`whitenoise.storage.CompressedManifestStaticFilesStorage`，页面 `{% static %}` 依赖 `collectstatic` 生成的 manifest，必须执行 `collectstatic`。
- 邮件：Django 6.1 `MAILERS` 指向 console backend，密码重置等邮件仅打印到终端。
- 安全配置：`SECRET_KEY` 有开发占位默认值（可用 `DJANGO_SECRET_KEY` 覆盖）；`DEBUG` 默认开启（`DJANGO_DEBUG=False` 关闭）；`ALLOWED_HOSTS = ['.railway.app', '.pythonanywhere.com', '127.0.0.1']`；CSP 只允许本站 + jsDelivr 的 Bootstrap CSS CDN。

## 为本地运行与 ESA 部署所做的修改

在保留上游 `locallibrary/settings.py`、`catalog` 模型/模板、`requirements.txt`、`templates/` 等原样不动的前提下，新增/修改了以下文件：

| 文件 | 变更 | 原因 |
| --- | --- | --- |
| `esa.jsonc` | 新增 | ESA 部署配置：`framework: django`、`assets.directory: public`、`buildCommand`（`migrate` + `collectstatic` + `seed_demo.py`）、`regionFunction.runtime: python3.13` |
| `.python-version` | 新增 | 指定本地与构建使用 Python `3.13`（上游 `runtime.txt` 保留不动） |
| `locallibrary/esa_settings.py` | 新增 | ESA 运行配置：继承 `settings.py`，`ALLOWED_HOSTS=["*"]`，并将构建期种子库 `db.sqlite3` 复制到可写的 `/tmp/db.sqlite3` |
| `seed_demo.py` | 新增 | 构建期幂等种子脚本（仅当 `Book` 表为空时创建 2 作者 / 2 书籍 / 2 副本 / 2 体裁 / 2 语言） |
| `public/static/esa-static.txt` | 新增 | CDN 静态资产验证文件，内容 `django-locallibrary static ok` |
| `catalog/views.py` | 修改 | 新增免登录 `stream` 视图：SSE 流式输出 `data: {"index":i,"total":N}` 事件 |
| `locallibrary/urls.py` | 修改 | 注册精确路由 `path('stream', catalog_views.stream, name='stream')`（不重定向到 `/stream/`） |
| `run-local.sh` | 新增 | `uv venv --python 3.13 .venv` → `uv pip install -r requirements.txt` → `manage.py migrate` → `manage.py collectstatic` → 幂等种子数据（仅当 `Book` 表为空时创建 2 作者 / 1 书籍 2 本 / 2 体裁 / 2 语言）→ `exec manage.py runserver 0.0.0.0:${PORT} --noreload`；一条命令可重复执行启动 |
| `LOCAL-RUN.md` | 新增/更新 | 本记录 |

本地运行采取的配置方式（全部走环境变量，不改 `settings.py`）：

- 数据库：设置 `DATABASE_URL=sqlite:///<项目目录>/db.sqlite3`（由上游已有的 `dj-database-url` 开关生效），无需 PostgreSQL。
- `DJANGO_SECRET_KEY` 使用本地占位值；未创建 `.env` 文件（上游 `load_dotenv` 找不到 `.env` 时静默跳过）。

## 环境变量

| 变量 | 默认（run-local.sh 内） | 说明 |
| --- | --- | --- |
| `PORT` | `8118` | 监听端口 |
| `PYTHON_VERSION` | `3.13` | 传给 `uv venv --python`（本机已有 CPython 3.13.14） |
| `DJANGO_SECRET_KEY` | `local-dev-only-not-a-real-secret` | 占位密钥 |
| `DJANGO_DEBUG` | `True` | 上游逻辑：不等于 `'False'` 即开启调试（便于本地看 404 调试页） |
| `DATABASE_URL` | `sqlite:///<目录>/db.sqlite3` | 走 SQLite；留空/不设也可，settings 默认同样是 SQLite |

## 启动

```sh
cd real-examples/python-django/django-locallibrary-tutorial
./run-local.sh                  # 默认 0.0.0.0:8118，可用 PORT=xxxx ./run-local.sh 覆盖
```

首次执行会创建 `.venv`（CPython 3.13.14）并安装 `requirements.txt`（首次下载依赖约 1 分半），随后自动 `migrate`、`collectstatic`、幂等种子数据并启动 `runserver`。第二次执行实测约 6 秒即就绪（"No migrations to apply."，种子数据不重复插入）。

## 静态文件与流式接口验证

启动服务后可用以下命令验证：

```sh
# 流式 SSE 接口（免登录）：应看到 5 条 data: 事件逐步输出（约 1 秒完成）
curl -N 'http://127.0.0.1:8118/stream?chunks=5&delay_ms=250'

# 应用侧现有静态资源（collectstatic + WhiteNoise / static() 提供）
curl http://127.0.0.1:8118/static/css/styles.css
```

流式接口行为：`GET /stream` 读取查询参数 `chunks`（默认 5，范围 1..20）与 `delay_ms`（默认 250，范围 0..1000）；非法值回退默认，越界值夹紧到边界。响应为 `text/event-stream`，带 `Cache-Control: no-cache` 与 `X-Accel-Buffering: no`，依次输出 `data: {"index":1,"total":5}` 等紧凑 JSON 事件，首块立即返回，事件间等待 `delay_ms`，总耗时约 `(N-1) * delay_ms`。

CDN 静态资产：`public/static/esa-static.txt` 在 ESA 构建后会打包进 `index.zip/assets/static/esa-static.txt`，部署到 ESA 后可通过 `http://<站点域名>/static/esa-static.txt` 访问（内容为 `django-locallibrary static ok`）；它与应用侧 `collectstatic` 产物互不影响。

## 真实验证记录

测试环境：macOS arm64，CPython 3.13.14（uv 管理），`./run-local.sh` 后台启动，轮询 `GET /catalog/` 就绪后逐条 curl。日志时间戳 2026-12-14 16:10 UTC。

```
$ curl -s -o /dev/null -w '%{http_code} redirect=%{redirect_url} size=%{size_download}\n' http://127.0.0.1:8118/
301 redirect=http://127.0.0.1:8118/catalog/ size=0

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8118/catalog/
200 2103
$ curl -s http://127.0.0.1:8118/catalog/ | grep -oE '<li><strong>[^<]+</strong> [0-9]+</li>|You have visited this page [0-9]+'
<li><strong>Books:</strong> 2</li>
<li><strong>Copies:</strong> 2</li>
<li><strong>Copies available:</strong> 1</li>
<li><strong>Authors:</strong> 2</li>
You have visited this page 1

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8118/catalog/books/
200 1431
$ curl -s http://127.0.0.1:8118/catalog/books/ | grep -oE '<a href="/catalog/book/[0-9]+">[^<]+</a>'
<a href="/catalog/book/2">Les Miserables</a>
<a href="/catalog/book/1">The Time Machine</a>

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8118/catalog/authors/
200 1430

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8118/catalog/book/1
200 1803
（<title>Local Library</title>，详情页正常渲染）

$ curl -s -o /dev/null -w '%{http_code} redirect=%{redirect_url}\n' http://127.0.0.1:8118/admin/
302 redirect=http://127.0.0.1:8118/admin/login/?next=/admin/
$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8118/admin/login/
200 4294

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8118/accounts/login/
200 1900

# 未授权路径（需要登录）
$ curl -s -o /dev/null -w '%{http_code} redirect=%{redirect_url}\n' http://127.0.0.1:8118/catalog/mybooks/
302 redirect=http://127.0.0.1:8118/accounts/login/?next=/catalog/mybooks/
$ curl -s -o /dev/null -w '%{http_code} redirect=%{redirect_url}\n' http://127.0.0.1:8118/catalog/book/create/
302 redirect=http://127.0.0.1:8118/accounts/login/?next=/catalog/book/create/

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8118/static/css/styles.css
200 166
$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8118/static/images/local_library_model_uml.png
200 29633

# 不存在路径
$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8118/no-such-page
404 2905
$ curl -s http://127.0.0.1:8118/no-such-page | head -c 120
<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <title>Page not found at /no-such-page</title>

# 方法/CSRF 校验
$ curl -s -o /dev/null -w '%{http_code}\n' -X DELETE http://127.0.0.1:8118/catalog/
403

$ curl -sI http://127.0.0.1:8118/catalog/ | head -6
HTTP/1.1 200 OK
Date: Mon, 14 Dec 2026 16:10:21 GMT
Server: WSGIServer/0.2 CPython/3.13.14
Content-Type: text/html; charset=utf-8
Content-Security-Policy: default-src 'self'; style-src 'self' https://cdn.jsdelivr.net
X-Frame-Options: DENY
```

启动日志片段：

```
Using CPython 3.13.14
Creating virtual environment at: .venv
Applying catalog.0029_alter_genre_options_alter_language_options... OK
Applying sessions.0001_initial... OK
seeded demo catalog data
Starting django-locallibrary-tutorial on http://127.0.0.1:8118/ (python 3.13)
[14/Dec/2026 16:10:17] "GET /catalog/ HTTP/1.1" 200 2103
[14/Dec/2026 16:10:20] "GET /admin/ HTTP/1.1" 302 0
[14/Dec/2026 16:10:21] "GET /no-such-page HTTP/1.1" 404 2905
Forbidden (CSRF cookie not set.): /catalog/
[14/Dec/2026 16:10:21] "DELETE /catalog/ HTTP/1.1" 403 2938
```

验证结束后 `pkill -f "manage.py runserver 0.0.0.0:8118"`，`lsof -nP -iTCP:8118 -sTCP:LISTEN` 无输出，端口已释放；`.venv/`、`db.sqlite3`、`staticfiles/`、`__pycache__` 均已清理。

## 边界与未覆盖项

- 未验证登录后的写操作链路（借书、续借、新增/编辑/删除书籍与作者、密码重置）；本次只确认路由可达与鉴权重定向，未创建管理员账号。
- `/catalog/book/<id>`、`/catalog/author/<id>` 等详情页依赖种子数据自增主键（种子后 id=1/2）；数据库为空时这些路径会 404，属正常行为。
- `ALLOWED_HOSTS` 上游写死为 `['.railway.app', '.pythonanywhere.com', '127.0.0.1']`：`localhost` 不在允许列表（Django 返回 400），验证与访问请使用 `127.0.0.1`。
- 页面引用的 Bootstrap 5.3.8 CSS 来自 jsDelivr CDN（CSP 已放行），离线环境下页面样式会缺失，但不影响 HTML/HTTP 状态。
- 邮件走 console backend，仅输出到终端；未配置 SMTP。
- `DEBUG` 默认开启、`SECRET_KEY` 为占位值，仅用于本地演示；生产应通过 `DJANGO_DEBUG=False`、`DJANGO_SECRET_KEY`、`DATABASE_URL`（如 PostgreSQL）、`gunicorn` 启动（上游 `Procfile` 已给出 `migrate && collectstatic && gunicorn`）。
- 种子数据通过 `run-local.sh` 内联 `manage.py shell -c` 幂等写入（`Book.objects.exists()` 时跳过）；ESA 构建期则由 `seed_demo.py` 幂等写入，均不属于上游原有源码。

## Mock 接口与去依赖说明

- 移除的 DB/外部依赖：`DATABASES` 改为 `django.db.backends.dummy`（不连接 SQLite/PostgreSQL）；移除 `dj_database_url`/`DATABASE_URL` 配置；`SESSION_ENGINE` 改为签名 Cookie，`MESSAGE_STORAGE` 改为 Cookie 存储，登录/管理页面不再访问数据库；邮件仍走 console backend，无 SMTP。已删除 `seed_demo.py`，项目与 ESA overlay 的 `esa.jsonc` buildCommand 仅保留 `collectstatic`，不再执行 `migrate`/`seed`，overlay 的 `locallibrary/esa_settings.py` 仅保留 `ALLOWED_HOSTS=["*"]`，不再复制 `db.sqlite3` 或配置 SQLite。catalog 列表/详情页（`/catalog/`、`/catalog/books/`、作者/类型/语言/副本等只读页）使用 `catalog/mock_data.py` 内存数据渲染；SSE `/stream` 与静态文件行为保持不变。
- 新增公开 GET mock 接口（`locallibrary/mock_views.py`，路由注册在 `locallibrary/urls.py`，无需登录、不查数据库）：
  - `GET /mock/sync`：同步函数视图 `def mock_sync(request)` + `JsonResponse`，返回 `{"mock":"ok","mode":"sync","framework":"django","items":[...]}`。
  - `GET /mock/async`：Django 原生异步视图 `async def mock_async(request)`（`await asyncio.sleep(0)`）+ `JsonResponse`，返回 `{"mock":"ok","mode":"async","framework":"django","task":{"id":1,"status":"done"}}`。
  - `GET /mock/items/1`：路径参数路由 `/mock/items/<int:pk>`，同步函数视图 `def mock_item(request, pk)`，返回 `{"mock":"ok","mode":"sync","framework":"django","item":{"id":1,"name":"mock-item-1"}}`；未知 id（如 `/mock/items/9`）返回 404 JSON。
- 验证方式：本地 `./run-local.sh`（无数据库/Redis 等环境变量，仅可选 `PORT`）或 `python manage.py runserver 0.0.0.0:8350`（先 `python manage.py collectstatic --noinput`）后 `curl /mock/sync`、`/mock/async`、`/mock/items/1`、`/catalog/`、`/catalog/books/`、`/accounts/login/`、`/static/css/styles.css`、`/stream?chunks=2&delay_ms=10`；运行时仅需 `DJANGO_SECRET_KEY`（可选占位值）与端口，不需要任何 DB/Redis 连接串。
