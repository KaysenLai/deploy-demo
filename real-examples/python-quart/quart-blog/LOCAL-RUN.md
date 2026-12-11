# LOCAL-RUN: quart-blog

Quart 官方 Blog 教学示例的本地运行验证记录。所有命令与输出均在本机（macOS arm64，uv 管理的 CPython 3.12）实际执行。

## 项目来源

| 项 | 值 |
| --- | --- |
| 原始仓库 | <https://github.com/pallets/quart> |
| 示例路径 | <https://github.com/pallets/quart/tree/main/examples/blog> |
| 项目性质 | **官方示例**（框架主仓库 `examples/blog`，不是第三方 boilerplate） |
| Stars | 3,684（框架仓库，2026-12-11 查询） |
| License | MIT（`pallets/quart` 根目录 `LICENSE.txt`，已复制到本目录） |
| 最近提交 | `29d339c` 2026-09-12（框架仓库 HEAD；示例目录本身长期稳定） |
| 框架依赖确认 | 上游 `examples/blog/pyproject.toml` 声明 `quart = "*"` |

## 选择理由

- GitHub 上 Quart 第三方 boilerplate 生态非常薄弱：`gh search repos "quart boilerplate"` 的最高星标项目仅 2 stars（`serinth/python-quart-boilerplate`、`ValutaApp/quart-boilerplate`），`ValutaApp` 还未声明许可证；`robputt/quart-starter` 停留在 2019 年 Quart 0.9 时代。
- 星标较高的真实 Quart 应用不适合本地独立启动：`enchant97/web-portal`（261 stars）要求 Python >= 3.14 且默认 MySQL；`TheCaduceus/Microsoft-E5-Auto-Renewal`（246 stars）依赖 Microsoft Graph 凭据；`ChocoMeow/Vocard-Dashboard`（62 stars）依赖 Discord/Lavalink 服务。
- 因此按任务允许的方式，选取框架官方教学示例：真实可跑、无外部数据库（内置 SQLite + Jinja2 模板 + 表单）、MIT 许可、代码即多数 Quart 应用的起点形态（async 路由、`g` 上下文、`render_template`、表单处理）。

## 目录说明（相对本目录）

```
README.rst              # 上游示例说明（保留原样，Poetry 用法）
pyproject.toml          # 上游 Poetry 配置（保留原样）
requirements.txt        # 新增：本地运行用的 pin 依赖
run-local.sh            # 新增：一键本地启动
LICENSE.txt             # 从 pallets/quart 根目录复制（示例目录本身无 LICENSE）
src/blog/__init__.py    # 应用代码（未修改）
src/blog/schema.sql     # 建表脚本（未修改）
src/blog/templates/     # Jinja 模板（未修改）
tests/                  # 上游 pytest 用例（未修改）
```

## 修改文件与原因

| 文件 | 改动 | 原因 |
| --- | --- | --- |
| `requirements.txt` | 新增 `quart==0.22.0`、`hypercorn==0.17.3` | 上游用 Poetry 且依赖写 `quart="*"`；仓库 HEAD 的 Quart 0.23.x 要求 Python >= 3.13，本机为 3.12，故固定到最后一个支持 3.12 的版本 0.22.0（PyPI `requires_python >=3.11`）。应用代码未做任何改动 |
| `run-local.sh` | 新增 | 统一 `uv venv --python 3.12` + 依赖安装 + 首次建库 + Hypercorn 绑定 `0.0.0.0:$PORT` |
| `LICENSE.txt` | 复制自 `pallets/quart` 根目录 | 示例子目录未单独附带许可证文件 |
| `.gitignore` | 新增 | 忽略 `.venv/`、`blog.db`、`__pycache__/`，避免误提交运行产物 |

未修改：应用源码、模板、SQL schema、测试用例、`pyproject.toml`、`README.rst`。

## 启动命令

```bash
cd real-examples/python-quart/quart-blog
./run-local.sh              # 默认监听 0.0.0.0:8106
PORT=9000 ./run-local.sh    # 自定义端口
```

`run-local.sh` 等价于以下手工步骤：

```bash
uv venv --python 3.12 .venv
uv pip install --python .venv/bin/python -r requirements.txt
# 首次运行初始化 SQLite（文件缺失时）
PYTHONPATH=src .venv/bin/python -c "from blog import init_db; init_db()"
PYTHONPATH=src .venv/bin/hypercorn --bind 0.0.0.0:8106 blog:app
```

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `PORT` | `8106` | HTTP 监听端口 |
| `HOST` | `0.0.0.0` | 监听地址 |

无需数据库、Redis、邮件、OAuth 或任何外部服务；SQLite 文件落在 `src/blog/blog.db`。

## 真实测试输出

启动服务（后台）后在 1–2s 内就绪，`hypercorn` 日志：`Running on http://0.0.0.0:8106`。

| # | 命令 | 状态码 | 响应体（前 200 字符） |
| --- | --- | ---: | --- |
| 1 | `curl -s http://127.0.0.1:8106/` | 200 | `<main>` `…` `<p>No posts available</p>` `…` `</main>` |
| 2 | `curl -s http://127.0.0.1:8106/create/` | 200 | `<form method="POST" style="display: flex; flex-direction: column; gap: 8px">` `<label>Title: <input type="text" size="30" name="title" />` `…` |
| 3 | `curl -s -i -X POST -d "title=Hello ESA&text=Quart on 3.12" http://127.0.0.1:8106/create/` | 302 | `Location: http://127.0.0.1:8106/`（写入成功，重定向到列表页） |
| 4 | `curl -s http://127.0.0.1:8106/`（POST 之后） | 200 | `<main>` `…` `<article>` `<h2>Hello ESA</h2>` `<p>Quart on 3.12</p>` `</article>` |
| 5 | `curl -s http://127.0.0.1:8106/does-not-exist` | 404 | `<!doctype html>` `<html lang=en>` `<title>404 Not Found</title>` `<h1>Not Found</h1>` `…` |
| 6 | `curl -s -X DELETE http://127.0.0.1:8106/` | 405 | `<!doctype html>` `<html lang=en>` `<title>405 Method Not Allowed</title>` `<h1>Method Not Allowed</h1>` `…` |

验证后已 `kill` 进程并确认 8106 端口释放（`lsof -i tcp:8106` 无输出）。测试产生的 `src/blog/blog.db` 已删除，首次启动会重新建库。

## 遗留问题

- 上游示例无 `/health` 端点，健康检查只能用 `GET /`。
- `blog.db` 中的 SQLite 连接未显式关闭（上游代码如此），长连接累积时可能需要 `teardown_appcontext`；不影响本地验证。
- 数据库初始化只在 `src/blog/blog.db` 不存在时执行；删除该文件即可重置数据。
- 示例为单文件应用，无蓝图/分层，仅适合作为框架最小形态参考，不宜直接作为生产骨架。
- 固定 Quart 0.22.0 是为了兼容本机 Python 3.12；若运行环境提供 Python 3.13+，可放宽到上游 HEAD 的 0.23.x。
