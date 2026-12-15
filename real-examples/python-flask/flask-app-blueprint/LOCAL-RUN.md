# LOCAL-RUN: flask-app-blueprint

Flask 3.1 全栈 starter（认证/CRUD/迁移）的本地运行验证记录。所有命令与输出均在本机（macOS arm64，uv 管理的 CPython 3.11.15）实际执行。

## 项目来源

| 项 | 值 |
| --- | --- |
| 原始仓库 | <https://github.com/jelmerdejong/flask-app-blueprint> |
| Stars | 218（2026-12-15 查询） |
| License | MIT（仓库根目录 `LICENSE`，已保留） |
| 最近 push | 2026-05-19（仓库元数据）；浅克隆 HEAD 提交时间为 2026-03-26 |
| 克隆提交 | `f152e8d715e1330907087d78c4127d66ccdd2887`（2026-03-26T14:56:42+01:00，`Merge pull request #85 from jelmerdejong/codex/remove-circleci`） |
| 获取方式 | `clone-snapshot.sh jelmerdejong/flask-app-blueprint <目标目录>`（浅克隆、移除 `.git`、保留 LICENSE/README） |
| 运行要求 | 上游 `pyproject.toml` 要求 `requires-python = ">=3.11,<3.12"`，本机 `uv venv --python 3.11` 使用 CPython 3.11.15，未改动版本约束 |

## 架构与本地化说明

- `project/__init__.py` 提供 `create_app()` 与模块级 `app`；注册 `users`（注册/登录/邮箱确认/密码重置/管理员页面）与 `items`（登录后 CRUD）两个 blueprint，并使用 Flask-Login、Flask-WTF CSRF、Flask-Bcrypt、Flask-Mail、Flask-Migrate、Flask-SQLAlchemy。
- 数据库：`config.py` 的 `_get_database_uri()` 在未设置 `DATABASE_URL` 时默认返回项目根目录下的 `sqlite:///app.db`；`run-local.sh` 显式传入 `DATABASE_URL=sqlite:///$PWD/app.db` 并执行 `flask db upgrade` 应用上游已有迁移 `783d98209305`（创建 `users`、`items` 表）。
- 邮件：上游 `Config.MAIL_SUPPRESS_SEND` 未读取环境变量（仅 `TestingConfig` 硬编码为 `True`），开发/生产配置注册时会尝试异步连接 `smtp.mandrillapp.com`。为满足“不连 SMTP”，在 `config.py` 增加一行环境变量读取，由 `run-local.sh` 设置 `MAIL_SUPPRESS_SEND=true`、`MAIL_SEND_ASYNC=false`，Flask-Mail 直接抑制发送且不启动后台线程。
- 运行服务：使用上游 `Procfile` 同款 gunicorn（`project:app`），`APP_SETTINGS=config.ProductionConfig`（`DEBUG=False`，保留 CSRF 校验），未使用 `TestingConfig`。

## 修改文件与原因

| 文件 | 改动 | 原因 |
| --- | --- | --- |
| `config.py` | 在 `Config` 中新增 `MAIL_SUPPRESS_SEND = _get_bool_env('MAIL_SUPPRESS_SEND', False)` | 原值仅 `TestingConfig` 可设为 `True`；增加环境变量开关后本地可禁用 SMTP 连接，默认行为不变（`False`） |
| `run-local.sh` | 新增 | 一键：建 3.11 venv → `uv sync --locked` → `flask db upgrade` 初始化 SQLite → `exec gunicorn`（默认 8117，支持 `PORT` 覆盖） |
| `LOCAL-RUN.md` | 新增 | 本地运行与真实验证记录 |

未修改 `project/` 下的模型、视图、表单、模板、迁移文件，以及 `pyproject.toml`、`uv.lock`、`.flaskenv`、`.env.example`、`Procfile`。

## 启动命令

```bash
cd real-examples/python-flask/flask-app-blueprint
./run-local.sh              # 默认监听 0.0.0.0:8117
PORT=9000 ./run-local.sh    # 自定义端口
```

`run-local.sh` 等价于以下手工步骤：

```bash
uv venv --python 3.11 .venv
uv sync --python .venv/bin/python --locked
export SECRET_KEY=local-dev-secret-not-for-production \
       APP_SETTINGS=config.ProductionConfig \
       FLASK_DEBUG=false \
       DATABASE_URL="sqlite:///$PWD/app.db" \
       MAIL_SUPPRESS_SEND=true \
       MAIL_SEND_ASYNC=false \
       PORT=8117
.venv/bin/flask --app project:app db upgrade
.venv/bin/gunicorn --bind "0.0.0.0:${PORT}" --workers 1 project:app
```

脚本幂等：已存在 `.venv` 时跳过创建；`uv sync --locked` 与 `flask db upgrade` 可重复执行（迁移已到 head 时无操作）；SQLite 文件保留在 `app.db`（已在上游 `.gitignore` 中忽略）。

## 环境变量

| 变量 | run-local.sh 默认值 | 说明 |
| --- | --- | --- |
| `PORT` | `8117` | gunicorn 监听端口 |
| `SECRET_KEY` | `local-dev-secret-not-for-production` | 仅本地占位值，用于 session/CSRF/令牌签名 |
| `APP_SETTINGS` | `config.ProductionConfig` | 配置类；覆盖 `.flaskenv` 中的 `DevelopmentConfig`（`DEBUG=False`） |
| `FLASK_DEBUG` | `false` | 关闭调试模式 |
| `DATABASE_URL` | `sqlite:///$PWD/app.db` | SQLite 数据库路径 |
| `MAIL_SUPPRESS_SEND` | `true` | 新增环境变量开关；为 `true` 时 Flask-Mail 不连接 SMTP |
| `MAIL_SEND_ASYNC` | `false` | 上游已支持；关闭异步邮件线程 |
| `WEB_CONCURRENCY` | `1` | gunicorn worker 数 |

上游未定义种子数据脚本，本地数据库初始为空；验证过程中的测试用户由 HTTP 注册接口写入。未生成 `.env`，`.env.example` 保留。

## 真实测试输出

冷启动（删除 `.venv` 与 `app.db` 后执行 `./run-local.sh`）约 4 秒就绪，日志关键行：

```
[run-local] creating venv with CPython 3.11
Using CPython 3.11.15
[run-local] syncing dependencies from uv.lock
Installed 26 packages in 21ms
[run-local] applying database migrations to sqlite:///<项目目录>/app.db
INFO  [alembic.runtime.migration] Context impl SQLiteImpl.
INFO  [alembic.runtime.migration] Running upgrade  -> 783d98209305, empty message
[run-local] starting gunicorn on 0.0.0.0:8117
[2026-12-15 00:13:33 +0800] [20341] [INFO] Starting gunicorn 23.0.0
[2026-12-15 00:13:33 +0800] [20341] [INFO] Listening at: http://0.0.0.0:8117 (20341)
```

基础路由：

| # | 命令 | 状态码 | 响应摘要 |
| --- | --- | ---: | --- |
| 1 | `curl -s http://127.0.0.1:8117/login` | 200 | 4230 字节；`<title>Flask App Blueprint</title>`，含登录表单与 CSRF 隐藏域 |
| 2 | `curl -s http://127.0.0.1:8117/register` | 200 | 4559 字节；注册表单页 |
| 3 | `curl -s http://127.0.0.1:8117/`（未登录） | 302 | `Location: /login?next=%2F`（`@login_required` 重定向） |
| 4 | `curl -s http://127.0.0.1:8117/user_profile`（未登录） | 302 | `Location: /login?next=%2Fuser_profile` |
| 5 | `curl -s http://127.0.0.1:8117/nope` | 404 | `<title>404</title>`，渲染上游自定义 404 模板 |
| 6 | `curl -s -X POST http://127.0.0.1:8117/`（无 CSRF） | 400 | `<title>400</title>`，CSRF 校验拦截 |
| 7 | `curl -s http://127.0.0.1:8117/logout` | 405 | `Method Not Allowed`（登出仅允许 POST） |

带会话/CSRF 的注册登录流程（curl cookie jar 提取页面中 `csrf_token` 后提交）：

| # | 请求 | 状态码 | 结果 |
| --- | --- | ---: | --- |
| 8 | `POST /register`（email=`demo@example.com`） | 302 | 重定向 `/`；SQLite 写入 `1|demo@example.com|0|user|60`（`email_confirmed=0`，密码为 60 字节 bcrypt 哈希） |
| 9 | 直接 `sqlite3 app.db "UPDATE users SET email_confirmed=1 WHERE email='demo@example.com';"`（仅测试辅助） | - | 跳过邮件确认链接，便于验证登录 |
| 10 | `POST /login`（同上账号） | 302 | 重定向 `/`，响应设置 session cookie |
| 11 | `GET /`（携带登录 cookie） | 200 | 4149 字节；页面包含 `My Items`、`No items are added yet`、`demo@example.com` |
| 12 | `GET /admin_view_users`（非管理员登录态） | 403 | `<title>403</title>`，角色校验拒绝 |
| 13 | `GET /add_item`（登录态） | 200 | 新增条目表单页（5131 字节） |

整个注册与登录过程中 gunicorn 日志无 SMTP 连接/异常输出（`MAIL_SUPPRESS_SEND=true` 生效）。验证后已 `kill` gunicorn 进程并确认端口释放（`lsof -nP -iTCP:8117 -sTCP:LISTEN` 无输出）。

## 遗留问题与未覆盖项

- 邮件发送被抑制：注册/改邮箱/密码重置的确认邮件不会真正投递，因此未验证“点击邮件链接完成确认/重置”链路；登录验证通过直接更新 SQLite 的 `email_confirmed` 字段完成，属测试辅助手段。
- 管理员仪表盘与用户管理页（`/admin_dashboard`、`/admin_view_users`）仅验证了非管理员 403，未用 `role=admin` 账号验证 200 页面内容。
- `/items` 的新增/编辑/删除为 POST 表单流程，仅验证了 `GET /add_item` 页面 200，未逐项提交 CRUD 表单。
- 页面样式/脚本引用 jsDelivr CDN 上的 Bootstrap 5（`https://cdn.jsdelivr.net/...`），离线环境下无样式但 HTML 正常返回；本地未构建任何前端资源。
- 上游 `project/tests/` 的 unittest 套件未纳入本次 HTTP 运行验证；`Procfile`/Heroku、Docker/Codespaces 部署路径未覆盖。
- 上游依赖 `psycopg2-binary` 仍会安装，但本运行未配置 PostgreSQL，仅使用 SQLite。

## Mock 接口与去依赖说明

- 已移除的数据库/外部依赖连接：Flask-SQLAlchemy/SQLAlchemy（`project/extensions.py` 移除 `db`/`migrate`，删除 `project/models.py`、`migrations/`）、Flask-Migrate、Flask-Mail（删除 `project/mailers.py`）、`config.py` 中的 `SQLALCHEMY_DATABASE_URI` 与 `MAIL_*` 连接配置；`pyproject.toml`/`uv.lock` 移除 alembic、Flask-Mail、Flask-Migrate、Flask-SQLAlchemy、psycopg2-binary、SQLAlchemy。`project/users/views.py` 与 `project/items/views.py` 保留表单校验与模板 GET 路由，POST 仅本地校验/提示、不写库不发信；`run-local.sh` 不再执行 `flask db upgrade` 且不再导出 `DATABASE_URL`/`MAIL_*`；`Procfile` 去掉 `release: flask db upgrade`；`.env.example` 清理为无外部依赖说明；overlay `esa.jsonc` 去掉 `buildCommand` 中的 `db upgrade`，`wsgi.py` 仅保留 `from project import app`（不再复制 `app.db` 或设置 `DATABASE_URL`）。
- 运行时环境变量：仅 `PORT`（`run-local.sh` 默认 `8117`）、可选 `SECRET_KEY`（代码内有占位默认值）、`APP_SETTINGS`（默认 `config.DevelopmentConfig`，`run-local.sh` 默认 `config.ProductionConfig`）、`FLASK_DEBUG`、`WEB_CONCURRENCY`；不再需要 `DATABASE_URL`/`MAIL_*`。
- Mock 接口（实现于 `project/mock/views.py`，Blueprint 在 `project/__init__.py:create_app` 注册；公开 GET，不经过登录/CSRF，`asgiref==3.13.0` 已加入 `pyproject.toml`/`uv.lock` 以支持 Flask 3 原生异步视图）：
  - `GET /mock/sync` → 200 `application/json`，同步视图 `def sync_view()`，返回 `{"mock":"ok","mode":"sync","framework":"flask","items":[{"id":1,"name":"mock-item-1"},{"id":2,"name":"mock-item-2"},{"id":3,"name":"mock-item-3"}]}`。
  - `GET /mock/async` → 200 `application/json`，异步视图 `async def async_view()`（Flask 3 原生 `async def`），返回 `{"mock":"ok","mode":"async","framework":"flask","task":{"id":1,"status":"done"}}`。
  - `GET /mock/items/<int:item_id>` → 同步视图 `def item_view(item_id)`，`/mock/items/1` 返回 200 `{"mock":"ok","mode":"sync","framework":"flask","item":{"id":1,"name":"mock-item-1"}}`，`/mock/items/9` 返回 404 JSON。
- 验证方式：`uv sync --python 3.11` 后不设置 `DATABASE_URL`/`MAIL_*`/`SECRET_KEY` 直接以 gunicorn 启动 `project:app`（端口 8361）；实测 `/login` 200、`/register` 200、`/nope` 404、`/` 未登录 302 到 `/login?next=%2F`，三个 mock 接口 200/200/200 且 `/mock/items/9` 为 404，JSON 字段与值符合预期。
