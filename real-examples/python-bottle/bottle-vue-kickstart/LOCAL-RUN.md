# LOCAL-RUN: bottle-vue-kickstart

Bottle + Vue.js 全栈 kickstart 模板的本地运行验证记录。所有命令与输出均在本机（macOS arm64，uv 管理的 CPython 3.12）实际执行。

## 项目来源

| 项 | 值 |
| --- | --- |
| 原始仓库 | <https://github.com/koddr/bottle-vue-kickstart> |
| 项目性质 | 第三方 boilerplate / kickstart kit（Bottle + Vue.js + Webpack） |
| Stars | 90（2026-12-11 查询） |
| License | MIT（`LICENSE.md`，Copyright 2019 Vic Shóstak） |
| 归档状态 | 未归档；最近提交 `cc823de` 2026-01-29，`pushed_at` 2026-05-08 |
| 框架依赖确认 | 上游 `Pipfile` 依赖 `bottle = "*"`、`bottle-sqlalchemy = "*"`、`Jinja2`、`SQLAlchemy` |

## 选择理由

- `gh search repos --topic=bottle --stars=">10"` 中，它是一个仍在维护、带明确许可证、结构完整的 Bottle 应用模板（90 stars），优于官方 `bottlepy/bottle-boilerplate`（31 stars，实质只是调用 `cookiecutter` 生成工程、自身不含可运行应用）和 `avelino/cookiecutter-bottle`（29 stars，2015 年后未更新）。
- 其他高星 Bottle 项目多为库/工具（`bottle-cork`、`bottle-ssl`、`apispec-webframeworks`）或依赖外部服务：`pybites/pytip`（46 stars）需 PostgreSQL 且未声明许可证，`ncornette/Python-Markdown-Editor`（207 stars）未声明许可证。
- 本项目默认使用 **SQLite**（`articles.db`），无 Redis/邮件/OAuth/外部 HTTP 依赖，符合“应用能独立启动”的验证目标；同时覆盖了 Bottle 的经典工程形态：`bottle-sqlalchemy` 插件注入 session、Jinja2 模板、静态文件路由、REST 路由 + Vue/Axios 前端。

## 目录说明（相对本目录）

```
run.py                     # 应用入口与路由（有改动，见下）
templates/                 # Jinja2 模板（未修改）
static/assets/             # 前端源码（scss/ES6，未修改）
static/images/             # 图片资源（未修改）
_devtools/install_init_database.py  # 初始化 SQLite（未修改）
Pipfile / Pipfile.lock     # 上游 Pipenv 配置（保留原样，未使用）
package.json / webpack.config.js  # 前端构建配置（保留原样，未执行构建）
requirements.txt           # 新增：本地运行用的 pin 依赖
run-local.sh               # 新增：一键本地启动
LICENSE.md / README.md     # 上游许可证与说明（保留原样）
```

## 修改文件与原因

| 文件 | 改动 | 原因 |
| --- | --- | --- |
| `run.py` | `bottle.debug(True)` → `bottle.debug(os.environ.get('DEBUG') == '1')` | 上游强制开启 debug（含 traceback 页面、模板自动重载），本地验证改为默认关闭 |
| `run.py` | 末尾 `run(app, host='localhost', port=8080, reloader=True)` → 放入 `if __name__ == '__main__':`，读取 `HOST`/`PORT` 环境变量，`reloader` 由 `DEBUG` 控制 | 上游硬编码 `localhost:8080` 且模块导入即启动服务，无法绑定 `0.0.0.0:8107`，也无法被测试/WSGI 复用 |
| `requirements.txt` | 新增：`bottle==0.13.5`、`bottle-sqlalchemy==0.4.3`、`Jinja2==3.1.6`、`MarkupSafe==3.0.4`、`SQLAlchemy==2.0.59` | 上游仅提供 Pipfile（`bottle="*"`、`SQLAlchemy="*"`）；按 Pipfile 依赖清单固定为在本机 Python 3.12 实测通过的版本，避免解析到不兼容版本 |
| `run-local.sh` | 新增 | 统一 `uv venv --python 3.12` + 依赖安装 + 首次 seed SQLite + 绑定 `0.0.0.0:$PORT` |
| `.gitignore` | 追加 `.venv/` | 上游仅忽略 `venv/`，uv 创建的 `.venv/` 会误入版本库 |

未修改：路由与数据库模型逻辑、Jinja2 模板、静态资源、SQLite 初始化脚本。

## 启动命令

```bash
cd real-examples/python-bottle/bottle-vue-kickstart
./run-local.sh              # 默认监听 0.0.0.0:8107
PORT=9000 ./run-local.sh    # 自定义端口
DEBUG=1 ./run-local.sh      # 开启 Bottle debug（自动重载）
```

`run-local.sh` 等价于以下手工步骤：

```bash
uv venv --python 3.12 .venv
uv pip install --python .venv/bin/python -r requirements.txt
# 首次运行播种 SQLite（articles.db 不存在时）
.venv/bin/python _devtools/install_init_database.py
HOST=0.0.0.0 PORT=8107 .venv/bin/python run.py
```

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `PORT` | `8107` | HTTP 监听端口 |
| `HOST` | `0.0.0.0` | 监听地址 |
| `DEBUG` | 未设置（关闭） | 设为 `1` 开启 Bottle debug 与自动重载 |

无需数据库服务、Redis、邮件、OAuth 或外部 HTTP；SQLite 文件为项目根目录 `articles.db`。

## 真实测试输出

启动服务（后台）后在 1–2s 内就绪，日志：`Bottle v0.13.5 server starting up (using AutoServer())... Listening on http://0.0.0.0:8107/`。

| # | 命令 | 状态码 | 响应体（前 200 字符） |
| --- | --- | ---: | --- |
| 1 | `curl -s http://127.0.0.1:8107/` | 200 | `<!DOCTYPE html>` `<html lang="en">` `<head>` `<meta charset="utf-8"/>` `<title>Very basic kickstart Bottle kit – Kickstart kit</title>` `<link rel="stylesheet" href="/static/css/style.min.css"/>` |
| 2 | `curl -s http://127.0.0.1:8107/api/articles/` | 200 | `{"data": [{"title": "Hint #1", "description": "Focus on your web application!"}, {"title": "Hint #2", "description": "Just write code. This kickstart kit helps you!"}, {"title": "Hint #3", "descriptio` |
| 3 | `curl -s -o /dev/null -w "%{http_code} %{content_type}" http://127.0.0.1:8107/static/images/bottle-vue-kickstart-logo-horizontal.svg` | 200 | `image/svg+xml` |
| 4 | `curl -s http://127.0.0.1:8107/static/css/style.min.css` | 404 | 前端构建产物未生成（见“遗留问题”） |
| 5 | `curl -s http://127.0.0.1:8107/missing` | 404 | `<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">` `<html>` `<head>` `<title>Error: 404 Not Found</title>` `…` |
| 6 | `curl -s -X POST http://127.0.0.1:8107/` | 405 | `<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">` `<html>` `<head>` `<title>Error: 405 Method Not Allowed</title>` `…` |

验证后已 `kill` 进程并确认 8107 端口释放（`lsof -i tcp:8107` 无输出）。测试产生的 `articles.db` 已删除，首次启动会重新播种。

## 遗留问题

- **前端资源缺失**：`static/css/style.min.css` 与 `static/js/script.min.js` 是 webpack 产物，上游 `.gitignore` 排除了 `static/css/`、`static/js/`，需 `npm install && npm run build` 才能生成。按任务约束未执行前端构建，因此页面能返回 200 但样式缺失、Vue/Axios 演示不会挂载；`/api/articles/` 接口本身正常。
- 服务端依赖 `bottle-sqlalchemy` 0.4.3（2018 年后未更新）；在 SQLAlchemy 2.0.59 下可正常运行，`run.py` 使用 `sqlalchemy.ext.declarative.declarative_base` 会输出 `MovedIn20Warning`（仅为告警）。
- `README.md` 与 `Pipfile` 记录的 Bottle 版本为 0.12.16，本项目实际验证使用 0.13.5；`Pipfile.lock` 未使用。
- 采用 Bottle 内置 WSGI 开发服务器（`server='auto'`，实际为 wsgiref），单线程，不适合压测或生产。
- `run.py` 直接以 `sqlite:///` 连接，未处理并发写；如需多线程服务器（如 Cheroot/Waitress）应补充 `check_same_thread` 或连接池配置。

## Mock 接口与去依赖说明（补充）

- **移除的数据库/外部依赖**：删除 `bottle-sqlalchemy`、`SQLAlchemy`、SQLite 连接与 `articles.db`，删除 `_devtools/install_init_database.py` 及 `Pipfile.lock`；`requirements.txt` 仅保留 `bottle`、`Jinja2`、`MarkupSafe`，`Pipfile` 同步移除 DB 依赖。`run-local.sh` 不再初始化/播种数据库，overlay `esa.jsonc` 移除了 `buildCommand`（`python _devtools/install_init_database.py`），仅保留 `pip install -r requirements.txt` 与 `entrypoint: run.py`。文章数据改为 `run.py` 进程内 `ARTICLES` 列表（3 条原始示例 Hint），`/api/articles/` 返回同样 JSON 结构。
- **Mock 接口**（`run.py`，公开 GET，无中间件/认证）：
  - `GET /mock/sync`：Bottle 原生同步 route `/mock/sync`，返回 `{"mock":"ok","mode":"sync","framework":"bottle","items":[{"id":1,"name":"mock-item-1"},{"id":2,"name":"mock-item-2"},{"id":3,"name":"mock-item-3"}]}`。
  - `GET /mock/async`：Bottle 为 WSGI 框架无原生 async 路由，使用 `concurrent.futures.ThreadPoolExecutor` 提交任务并通过 `Future.result()` 取回结果，实现异步语义，返回 `{"mock":"ok","mode":"async","framework":"bottle","task":{"id":1,"status":"done"}}`。
  - `GET /mock/items/1`：原生路径参数路由 `/mock/items/<item_id:int>`，返回 `{"mock":"ok","mode":"sync","framework":"bottle","item":{"id":1,"name":"mock-item-1"}}`；不存在的 id（如 `/mock/items/9`）返回 404。
- **运行期环境变量**：仅 `PORT`（默认 8107）、`HOST`（默认 0.0.0.0）、`DEBUG`（可选）；无需 `DATABASE_URL` 等任何 DB/外部服务变量。
- **验证方式**（本机临时 venv，端口 8380）：`python -m py_compile run.py`、`bash -n run-local.sh` 通过；`PORT=8380 python run.py` 后 curl 验证：`/` → 200 `text/html`，`/api/articles/` → 200 `application/json`（3 条 Hint），`/mock/sync`、`/mock/async`、`/mock/items/1` → 200 `application/json` 且 JSON 字段与上一致，`/mock/items/9` → 404；验证后已 kill 进程，端口无监听。
