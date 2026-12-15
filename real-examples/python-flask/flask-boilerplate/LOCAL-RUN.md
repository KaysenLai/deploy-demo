# LOCAL-RUN: flask-boilerplate

Real Python 官方 Flask 样板项目的本地运行验证记录。所有命令与输出均在本机（macOS arm64，uv 管理的 CPython 3.12.13）实际执行。

## 项目来源

| 项 | 值 |
| --- | --- |
| 原始仓库 | <https://github.com/realpython/flask-boilerplate> |
| Stars | 1,574（2026-12-11 查询） |
| License | Apache-2.0（仓库根目录 `LICENSE`，已保留） |
| 是否归档 | 否（`archived=false`） |
| 最近 push | 2023-11-03；源码最后一次提交 `488e336` 为 2018-01-05（README 更新） |
| 框架依赖确认 | 上游 `requirements.txt` 未直接写 `Flask`，Flask 通过 `Flask-SQLAlchemy`、`Flask-WTF`、`WTForms` 间接引入；`app.py` 中 `from flask import Flask, render_template, request` 确认是 Flask 应用 |
| 获取方式 | `git clone --depth=1`（HEAD `488e336`） |

## 选择理由

- 属任务优先候选之一（Flask 侧点名 `realpython/flask-boilerplate`），Star 数与知名度在 Flask 样板中靠前，Apache-2.0 许可明确。
- 改造成本最低：`config.py` / `models.py` 默认就是 `sqlite:///database.db`，无需换数据库；无 Redis、Celery、SMTP、OAuth、外部 HTTP 依赖（`forms.py` 只做表单校验，不发邮件）。
- 未选另外两个候选的原因：
  - `cookiecutter-flask`（4,718 stars，MIT，2025-12 有更新）是 cookiecutter **模板仓库**，本身不是可运行应用；渲染出来的项目依赖 PostgreSQL + Redis + Celery + webpack 前端构建，与“禁用生产构建”的要求冲突。
  - `hack4impact/flask-base`（3,054 stars，MIT）功能更完整，但 `requirements.txt` 全量硬 pin 在 2019 年（Flask 1.1.1 / Werkzeug 0.15.5 / psycopg2 2.8.3），在 CPython 3.12 上需要大面积升级依赖或改代码。

## 目录说明（相对本目录）

```
app.py                  # 应用与全部路由（已修改：新增 GET /stream 流式接口）
config.py               # 配置：sqlite:///database.db（未修改）
models.py               # SQLAlchemy 引擎与 Base（未修改，应用未真正接线）
forms.py                # 已修改：适配 Flask-WTF 1.x / WTForms 3.x
templates/              # Jinja2 模板（除两个 error 页外未修改）
static/                 # Bootstrap 3 静态资源（已修改：新增 esa-static.txt）
public/                 # 新增：ESA CDN 资产目录（public/static/esa-static.txt）
esa.jsonc               # 新增：ESA 部署配置（framework/assets/regionFunction）
requirements.txt        # 已重写：锁定可在 3.12 安装的运行期依赖
requirements.upstream.txt # 新增：上游原始 requirements 存档
run-local.sh            # 新增：一键本地启动
LICENSE                 # 上游 Apache-2.0（保留）
```

## 修改文件与原因

| 文件 | 改动 | 原因 |
| --- | --- | --- |
| `requirements.txt` | 重写为 `Flask==3.1.2`、`Flask-SQLAlchemy==3.1.1`、`Flask-WTF==1.2.2`、`WTForms==3.2.1`、`SQLAlchemy==2.0.44` | 上游未锁版本且包含 `Fabric`（部署工具，会拖入 paramiko/cryptography，与运行无关）。重写后只保留启动与表单所需的依赖 |
| `requirements.upstream.txt` | 新增 | 保留上游 `requirements.txt` 原文，便于对比 |
| `forms.py` | `from flask_wtf import Form` → `FlaskForm`；`TextField` → `StringField` | Flask-WTF ≥0.15 移除了 `Form`，WTForms 3 移除了 `TextField`；不改则 `/login`、`/register`、`/forgot` 全部 500 |
| `templates/errors/404.html`、`templates/errors/500.html` | `url_for('index')` → `url_for('home')` | 上游 bug：`app.py` 中首页 endpoint 名为 `home`，模板却引用 `index`，导致 404/500 页面渲染时抛 `BuildError`，404 变成 500 |
| `run-local.sh` | 新增 | 统一 `uv venv --python 3.12` → 装依赖 → 初始化 SQLite → `flask run --host 0.0.0.0 --port 8102` |
| `.gitignore` | 追加 `.venv/`、`__pycache__/`、`database.db` | 避免提交运行产物 |
| `app.py` | 新增 `GET /stream`（导入 `Response`、`stream_with_context`、`json`、`time`） | 提供可模拟 ESA 流式/SSE 行为验证的接口；现有路由与错误处理保持不变 |
| `static/esa-static.txt` | 新增 | 由 Flask 默认 `/static` 路由提供的静态文件验证 |
| `public/static/esa-static.txt` | 新增 | ESA CDN 资产目录（`assets.directory="public"`），部署后 URL 同为 `/static/esa-static.txt` |
| `esa.jsonc` | 新增 | ESA 部署描述：`framework=python`、`assets.directory=public`、`regionFunction.entrypoint=app.py`、`runtime=python3.13` |

未修改：`config.py`、`models.py`、页面模板、其余静态资源、`LICENSE`。

## 启动命令

```bash
cd real-examples/python-flask/flask-boilerplate
./run-local.sh              # 默认监听 0.0.0.0:8102
PORT=9000 ./run-local.sh    # 自定义端口
```

`run-local.sh` 等价于以下手工步骤：

```bash
uv venv --python 3.12 .venv
uv pip install --python .venv/bin/python -r requirements.txt
.venv/bin/python -c "import models"     # 生成空的 database.db（models.py 内 create_all）
.venv/bin/python -m flask --app app run --host 0.0.0.0 --port 8102 --no-reload
```

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `PORT` | `8102` | HTTP 监听端口 |
| `HOST` | `0.0.0.0` | 监听地址 |

无数据库、Redis、SMTP、OAuth 等外部依赖。`config.py` 中的 `SECRET_KEY = 'my precious'` 是上游硬编码占位值（仅用于 CSRF/session），不是真实密钥，也未新增任何 `.env`。

## 真实测试输出

后台启动后 1s 内就绪，Werkzeug 日志：`Running on all addresses (0.0.0.0)` / `Running on http://127.0.0.1:8102`。

| # | 命令 | 状态码 | 响应体（前 200 字符） |
| --- | --- | ---: | --- |
| 1 | `curl -s http://127.0.0.1:8102/` | 200 | `<!doctype html><head><meta charset="utf-8"><title>Home</title><!-- meta --><meta name="description" content=""><meta name="author" content=""><meta name="viewport" content="width=device-width,` |
| 2 | `curl -s http://127.0.0.1:8102/login` | 200 | `<!doctype html><head><meta charset="utf-8"><title>Login</title><!-- meta --><meta name="description" content=""><meta name="author" content=""><meta name="viewport" content="width=device-width` |
| 3 | `curl -s http://127.0.0.1:8102/about` | 200 | `<!doctype html><head><meta charset="utf-8"><title>About</title><!-- meta --><meta name="description" content=""><meta name="author" content=""><meta name="viewport" content="width=device-width` |
| 4 | `curl -s http://127.0.0.1:8102/static/css/main.css` | 200 | `/** * @file * Main stylesheet file. *//***************************************************************************** * Main elements ****...` |
| 5 | `curl -s http://127.0.0.1:8102/nope-404` | 404 | `<!doctype html><head><meta charset="utf-8"><title></title><!-- meta --><meta name="description" content=""><meta name="author" content=""><meta name="viewport" content="width=device-width,init`（渲染的是 `errors/404.html`） |
| 6 | `curl -s -X POST http://127.0.0.1:8102/login` | 405 | `<!doctype html><html lang=en><title>405 Method Not Allowed</title><h1>Method Not Allowed</h1><p>The method is not allowed for the requested URL.</p>` |

验证后已 `kill` 进程并确认 8102 端口释放（`lsof -nP -iTCP:8102 -sTCP:LISTEN` 无输出）。

## 静态文件与流式接口验证

为配合 ESA 构建/部署模拟（`esa-python-go/sim/run-real-cases.mjs`），在样例中新增了流式接口、静态文件与 `esa.jsonc` 部署配置。

| 文件 | 说明 |
| --- | --- |
| `app.py` | 新增 `GET /stream`：查询参数 `chunks`（默认 5，范围 1..20）与 `delay_ms`（默认 250，范围 0..1000），非法/越界时回退默认或夹紧；返回 `text/event-stream`，逐条输出 `data: {"index":<i>,"total":<N>}\n\n`，事件间休眠 `delay_ms/1000` 秒，最后一条后不再休眠，总耗时约 `(N-1)*delay_ms` |
| `static/esa-static.txt` | Flask 默认 `/static` 路由提供，内容一行 `flask-boilerplate static ok` |
| `public/static/esa-static.txt` | ESA CDN 资产（`assets.directory="public"`），内容同上 |
| `esa.jsonc` | `framework=python`、`assets.directory=public`、`regionFunction.entrypoint=app.py`、`runtime=python3.13` |

启动应用后（默认 `127.0.0.1:8102`）可用以下命令验证：

```bash
# 流式接口：应看到 5 条 data: 事件逐步输出（非一次性返回），每条间隔约 250ms
curl -N 'http://127.0.0.1:8102/stream?chunks=5&delay_ms=250'

# Flask 本地静态文件
curl http://127.0.0.1:8102/static/esa-static.txt
```

说明：`public/static/esa-static.txt` 会作为 CDN 资产打包到 `index.zip/assets/static/esa-static.txt`，部署到 ESA 后与本地访问同一 URL `/static/esa-static.txt`。

## 遗留问题

- 上游已基本停更：源码最后一次提交为 2018-01-05，页面全部是占位页（`placeholder.home.html` 等），没有真实业务逻辑、没有健康检查端点、没有 `/docs`。
- `app.py`、`config.py`、`models.py` 各自独立：`models.py` 会建 SQLAlchemy `Base` 与空的 `database.db`，但 `app.py` 中没有接线 ORM（`db = SQLAlchemy(app)` 被注释掉），因此数据库实际未被使用，本地验证只覆盖页面渲染与静态资源。
- `fabfile.py`、`Procfile`、`Procfile.dev`、`Dockerfile` 属于部署路径；本地 `requirements.txt` 已移除 `Fabric`，因此 `fab` 相关命令不可用（未纳入验证范围）。
- 表单只做字段校验（GET 渲染），POST 提交在模板中被 `disabled` 的提交按钮阻挡，上游也未实现登录/注册的写入逻辑。
- `models.py` 使用 `sqlalchemy.ext.declarative.declarative_base`（SQLAlchemy 2.0 已弃用，计划在 2.1 移除），升级到 SQLAlchemy 2.1 前需要改为 `sqlalchemy.orm.declarative_base`。
- 固定旧版 Flask 生态（Flask 3.1.x）而非最新版，仅为保证与本仓储存代码兼容；如需升级 WTForms/Flask 大版本需回归表单页。

## Mock 接口与去依赖说明

- 已移除的数据库/外部依赖连接：`models.py` 不再创建 SQLAlchemy `engine`/`scoped_session`/建表（仅保留无依赖说明），`config.py` 移除 `SQLALCHEMY_DATABASE_URI`，删除遗留运行时文件 `database.db`；`app.py` 移除 `sqlite3` 连接与 `/api/items` SQLite CRUD 及导入时 `_init_db()`；`requirements.txt` 移除 `Flask-SQLAlchemy`/`SQLAlchemy` 并新增 `asgiref==3.13.0`；`run-local.sh` 不再执行 `import models` 建库，成为零外部依赖启动（仅 `PORT`/`HOST`）。
- Mock 接口（实现于 `app.py`，Flask 原生 `@app.get` 路由，公开 GET，不受登录/CSRF 拦截，依赖 `asgiref` 支持 Flask 3 原生异步视图）：
  - `GET /mock/sync` → 200 `application/json`，同步视图 `def mock_sync()`，返回 `{"mock":"ok","mode":"sync","framework":"flask","items":[{"id":1,"name":"mock-item-1"},{"id":2,"name":"mock-item-2"},{"id":3,"name":"mock-item-3"}]}`。
  - `GET /mock/async` → 200 `application/json`，异步视图 `async def mock_async()`（Flask 3 原生 `async def`），返回 `{"mock":"ok","mode":"async","framework":"flask","task":{"id":1,"status":"done"}}`。
  - `GET /mock/items/<int:item_id>` → 同步视图 `def mock_item(item_id)`，`/mock/items/1` 返回 200 `{"mock":"ok","mode":"sync","framework":"flask","item":{"id":1,"name":"mock-item-1"}}`，`/mock/items/9` 返回 404 JSON。
- 验证方式：在现有 `.venv`（Python 3.12）安装 `asgiref==3.13.0` 后执行 `.venv/bin/python -m flask --app app run --host 0.0.0.0 --port 8362 --no-reload`；实测 `/` 200 `text/html`、`/login` 200、`/static/esa-static.txt` 200 且含 `flask-boilerplate static ok`、`/nope-404` 404；`/stream?chunks=5&delay_ms=250` 返回 200 `text/event-stream`，5 条 `data:` 事件（含 `data: {"index":5,"total":5}`），首块约 1ms、总耗时约 1.03s；三个 mock 接口 200/200/200 且 `/mock/items/9` 为 404；启动后未生成 `database.db`。`app.py` 直接运行时监听 `PORT`（默认 `3000`）并绑定 `0.0.0.0`。
