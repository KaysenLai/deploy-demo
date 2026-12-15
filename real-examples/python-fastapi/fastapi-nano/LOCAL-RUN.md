# LOCAL-RUN: fastapi-nano

极简 FastAPI 模板项目的本地运行验证记录。所有命令与输出均在本机（macOS arm64，uv 管理的 CPython 3.13.14）实际执行。

## 项目来源

| 项 | 值 |
| --- | --- |
| 原始仓库 | <https://github.com/rednafi/fastapi-nano> |
| Stars | 1,030（2026-12-15 查询，`gh api`） |
| License | MIT（仓库根目录 `LICENSE`，已保留） |
| 是否归档 | 否（`archived=false`，最近 push 2026-12-07T16:41:38Z） |
| 检出提交 | `376b40fe86d6bf32bcbb4d59e664b6f61524510c`（2026-12-03，`--depth=1`，Merge PR #346） |
| 获取方式 | `clone-snapshot.sh rednafi/fastapi-nano`（浅克隆、删除 `.git`） |
| 框架依赖确认 | `pyproject.toml` 声明 `requires-python = ">=3.13"`，依赖仅 `fastapi[standard]>=0.138.1`、`pydantic-settings>=2.14.2`、`pwdlib[argon2]>=0.3.0`、`pyjwt>=2.13.0` |

## 选择理由

- 任务指定候选之一：1,030 stars、MIT、2026-12 仍有更新，是极简 Blueprint 风格 FastAPI 模板（`svc/apis/api_a`、`svc/apis/api_b` + `svc/routes/views.py`）。
- 无数据库、无 Redis/Celery/SMTP/OAuth，用户数据用进程内假用户 + JWT，依赖极轻，本地运行只需 Python + 4 个依赖包。

## 目录说明（相对本目录）

```
svc/main.py                 # 应用组装（已修改：挂载 static/、注册 stream router）
svc/core/config.py          # pydantic-settings 配置，读取环境变量或 .env（未修改）
svc/core/auth.py            # /token 登录、JWT 校验依赖（未修改）
svc/core/logger.py          # 日志配置（未修改）
svc/routes/views.py         # /、/api_a/{num}、/api_b/{num}（未修改）
svc/routes/stream.py        # 新增：GET /stream SSE 流式接口
svc/apis/api_a|api_b/       # 示例业务模块（未修改）
svc/tests/                  # 上游测试（未修改、未运行）
static/esa-static.txt       # 新增：应用侧静态文件（挂载于 /static）
public/static/esa-static.txt # 新增：ESA CDN assets 目录静态文件
esa.jsonc                   # 新增：ESA 部署配置
pyproject.toml / uv.lock    # 上游依赖配置（未修改）
.python-version             # 上游为 3.14，已改为 3.13
.env.example                # 由上游 `.env` 重命名而来（内容未改）
run-local.sh                # 新增：一键本地启动
LOCAL-RUN.md                # 新增：本文件
LICENSE / README.md         # 上游保留
```

## 修改文件与原因

| 文件 | 改动 | 原因 |
| --- | --- | --- |
| `.env` → `.env.example` | 重命名（内容未改） | 上游仓库提交了 `.env`（内容是占位值）；本地运行规范要求不留 `.env`（sanitize-scan 也会拒绝），改为示例模板，`run-local.sh` 通过环境变量注入占位值 |
| `.gitignore` | 追加 `.env` | 防止本地误建 `.env` 被提交 |
| `run-local.sh` | 新增 | `uv venv --python 3.13` → `uv pip install -e .` → `uvicorn svc.main:app --host 0.0.0.0 --port 8115` |
| `LOCAL-RUN.md` | 新增 | 本地运行与真实验证记录 |
| `svc/routes/stream.py` | 新增 | 提供可模拟/可部署的 `GET /stream` SSE 流式接口 |
| `svc/main.py` | 修改 | 注册 `stream` router，并把项目根 `static/` 挂载到 `/static` |
| `static/esa-static.txt`、`public/static/esa-static.txt` | 新增 | 分别用于应用侧静态路由与 ESA CDN `assets.directory="public"` 验证 |
| `esa.jsonc` | 新增 | ESA 部署配置（framework python、assets 目录 public、regionFunction 入口 `svc/main.py` / python3.13） |
| `.python-version` | `3.14` → `3.13` | 与部署/构建拉取的 Python 版本保持一致，避免拉取不兼容版本 |

未修改：`svc/core/*`、`svc/routes/views.py`、`svc/apis/*`、`svc/tests/*`、`pyproject.toml`（`requires-python = ">=3.13"` 保持不变）、`uv.lock`、`bin/`、`makefile`、`docker-compose.yml`、`Caddyfile`、`dockerfiles/`、`LICENSE`、`README.md`、`.github/`。

## 启动命令

```bash
cd real-examples/python-fastapi/fastapi-nano
./run-local.sh              # 默认监听 0.0.0.0:8115
PORT=9000 ./run-local.sh    # 自定义端口
```

`run-local.sh` 等价于以下手工步骤（需先 export 下面表格中的 `API_*` 环境变量）：

```bash
uv venv --python 3.13 .venv
uv pip install --python .venv/bin/python -e .
.venv/bin/python -m uvicorn svc.main:app --host 0.0.0.0 --port 8115
```

重复执行幂等：`.venv` 已存在时跳过创建，重新 `uv pip install -e .` 很快返回，无数据库/文件需要初始化。

## 环境变量

| 变量 | `run-local.sh` 默认值 | 说明 |
| --- | --- | --- |
| `PORT` / `HOST` | `8115` / `0.0.0.0` | 监听地址（仅脚本使用） |
| `API_USERNAME` | `ubuntu` | 假用户用户名（上游 `.env.example` 占位值） |
| `API_PASSWORD` | `debian` | 假用户明文密码（上游 `.env.example` 占位值，仅内存校验） |
| `API_SECRET_KEY` | `local-dev-secret-key-not-for-production-0123456789abcdef` | JWT 签名密钥（本地占位，非真实密钥，可被环境变量覆盖） |
| `API_ALGORITHM` | `HS256` | JWT 算法 |
| `API_ACCESS_TOKEN_EXPIRE_MINUTES` | `30` | token 过期分钟数 |

无数据库、Redis、SMTP、OAuth 等外部依赖。`svc/core/config.py` 仍会在存在 `.env` 时读取它，但当前仓库只有 `.env.example`，脚本通过环境变量直接满足必填项。

## 真实测试输出

首次执行 `./run-local.sh` 耗时约 43s 完成 venv 创建、依赖安装与启动（网络安装 fastapi[standard] 等）；日志关键行：

```
[run-local] starting uvicorn on 0.0.0.0:8115
INFO:     Started server process [...]
INFO:     Application startup complete.
INFO:     Uvicorn running on http://0.0.0.0:8115 (Press CTRL+C to quit)
```

| # | 命令 | 状态码 | 响应体（前 200 字符） |
| --- | --- | ---: | --- |
| 1 | `curl -s http://127.0.0.1:8115/` | 200 | `{"info":"This is the index page of fastapi-nano. You probably want to go to 'http://<hostname:port>/docs'."}` |
| 2 | `curl -s http://127.0.0.1:8115/docs` | 200 | `<!DOCTYPE html><html><head><meta name="viewport" content="width=device-width, initial-scale=1.0">...` |
| 3 | `curl -s http://127.0.0.1:8115/openapi.json` | 200 | `{"openapi":"3.1.0","info":{"title":"FastAPI","version":"0.1.0"},"paths":{"/token":{"post":{"summary":"Login For Access Token"...` |
| 4 | `curl -s -X POST http://127.0.0.1:8115/token -H 'Content-Type: application/x-www-form-urlencoded' -d 'username=ubuntu&password=debian'` | 200 | `{"access_token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJ1YnVudHUiLCJleHAiOjE3OTcyNjY0Mjl9...","token_type":"bearer"}` |
| 5 | `curl -s -H "Authorization: Bearer $TOKEN" http://127.0.0.1:8115/api_a/5` | 200 | `{"seed":5,"random_first":3,"random_second":4}` |
| 6 | `curl -s -H "Authorization: Bearer $TOKEN" http://127.0.0.1:8115/api_b/7` | 200 | `{"seed":7,"random_first":0,"random_second":4}` |
| 7 | `curl -s http://127.0.0.1:8115/api_a/5`（无 token） | 401 | `{"detail":"Not authenticated"}` |
| 8 | `curl -s -X POST http://127.0.0.1:8115/token -H 'Content-Type: application/x-www-form-urlencoded' -d 'username=ubuntu&password=wrong'` | 401 | `{"detail":"Incorrect username or password"}` |
| 9 | `curl -s http://127.0.0.1:8115/nope` | 404 | `{"detail":"Not Found"}` |
| 10 | `curl -s -X POST http://127.0.0.1:8115/` | 405 | `{"detail":"Method Not Allowed"}` |

依赖解析结果（`uv pip install -e .`，未使用上游 `uv.lock`）：Python 3.13.14、fastapi 0.168.0、pydantic 2.14.4、pydantic-settings 2.16.4、pyjwt 2.15.1、uvicorn 0.57.0。

验证后已 `kill` 进程并确认 8115 端口释放（`lsof -nP -iTCP:8115 -sTCP:LISTEN` 无输出）；`.venv`、`*.egg-info`、`__pycache__` 已清理，`sanitize-scan.sh` 结果 `PASS`。

## 静态文件与流式接口验证

| 文件 | 说明 |
| --- | --- |
| `svc/routes/stream.py` | 新增 `GET /stream`，返回 `text/event-stream`（`Cache-Control: no-cache`、`X-Accel-Buffering: no`）；参数 `chunks`（默认 5，范围 1..20）与 `delay_ms`（默认 250，范围 0..1000），非法值回退默认、越界值夹紧；每两个事件之间 `asyncio.sleep(delay_ms/1000)`，最后一个事件后不 sleep |
| `svc/main.py` | 注册 `stream` router；`StaticFiles` 将项目根 `static/` 挂载到 `/static` |
| `static/esa-static.txt` | 应用侧静态文件，内容 `fastapi-nano static ok` |
| `public/static/esa-static.txt` | ESA CDN 资产文件（`assets.directory="public"`），内容同上 |
| `esa.jsonc` | ESA 部署配置：`framework: python`、`assets.directory: public`、`regionFunction.entrypoint: svc/main.py`、`runtime: python3.13` |
| `.python-version` | 由 `3.14` 改为 `3.13` |

启动服务后（`./run-local.sh`）可用以下命令验证：

```bash
# 流式接口：约 1 秒内逐条输出 5 个事件，每条约间隔 250ms
curl -N 'http://127.0.0.1:8115/stream?chunks=5&delay_ms=250'
# 预期输出：
# data: {"index":1,"total":5}
#
# data: {"index":2,"total":5}
# ...（共 5 条)

# 应用侧静态文件：返回 fastapi-nano static ok
curl http://127.0.0.1:8115/static/esa-static.txt
```

CDN 资产说明：`public/static/esa-static.txt` 会随 `assets.directory="public"` 打包进 `index.zip/assets/static/esa-static.txt`，部署到 ESA 后通过同一 URL `/static/esa-static.txt` 访问 CDN 侧文件；本地/Func 运行时则由 `static/` 挂载的 `/static` 路由提供，内容一致。

## 遗留问题 / 边界与未覆盖项

- 无数据库：`svc/core/auth.py` 用 `get_fake_users_db` 在进程内存生成单个假用户（argon2 哈希在进程内 `lru_cache`），没有持久化；重启后一切重置。验证了 `/token` 登录与 JWT 访问 `/api_a`、`/api_b`。
- 仅单进程：用户、token 校验均无跨进程共享；多 worker 场景未验证。
- `.python-version` 已改为 `3.13`；`run-local.sh` 用 `uv venv --python 3.13 .venv` 创建环境（`pyproject.toml` 要求 `>=3.13`），两者一致。
- `run-local.sh` 未使用 `uv.lock`（`uv pip install -e .` 按 `pyproject.toml` 解析当前最新兼容版本），锁定版本的复现需改用 `uv sync --frozen`。
- 未运行上游测试 `svc/tests/`（run-local 不装 dev 依赖组 pytest/pytest-cov/ruff/mypy）。
- 未验证 `bin/update_deps.sh`、`bin/generate_dockerfile.sh`、`docker-compose.yml`、`dockerfiles/`、`Caddyfile`（涉及 Docker/生产构建，按规则不启动）。
- `.env.example` 中 `API_SECRET_KEY` 是上游示例值（来自 FastAPI 文档示例），`run-local.sh` 默认改用另一串明显的本地占位值，均不可用于真实部署。

## Mock 接口与去依赖说明

- 去依赖项：本项目原本仅使用进程内存假用户（`svc/core/auth.py` 的 `get_fake_users_db` + argon2）与 JWT，无数据库、Redis/Memcached、消息队列、SMTP、外部对象存储/OAuth/OTel 等连接配置；`.env.example` 仅保留 API 认证配置（`API_USERNAME`/`API_PASSWORD`/`API_SECRET_KEY`/`API_ALGORITHM`/`API_ACCESS_TOKEN_EXPIRE_MINUTES`），无需任何数据库或外部服务连接串。`run-local.sh` 已为纯内存零外部依赖启动（仅监听 `PORT`，默认 8115 / `0.0.0.0`，并导出占位 API 配置）。
- Mock 接口（公开、无需认证；实现于 `svc/routes/mock.py`，由 `svc/main.py` 注册到根路由；使用 FastAPI 原生 `APIRouter` + Pydantic `response_model`）：
  - `GET /mock/sync`：同步 `def` 路由（在线程池执行），返回 `application/json`，包含 `mock=ok`、`mode=sync`、`framework=fastapi` 与 3 条 `items`（`mock-item-1`~`mock-item-3`）。
  - `GET /mock/async`：原生 `async def` 路由（含 `await asyncio.sleep(0)`），返回 `mode=async`、`task={"id":1,"status":"done"}`。
  - `GET /mock/items/{item_id}`：同步 `def` 路由（路径参数），`/mock/items/1` 返回 `item={"id":1,"name":"mock-item-1"}`；不存在的 ID（如 `/mock/items/9`）返回 404。
- 本地验证：语法检查 `python -m py_compile svc/routes/mock.py svc/main.py`；启动 `PORT=8115 ./run-local.sh` 后 `curl` 三个 mock 接口及既有 `/`、`/static/esa-static.txt`、`/stream?chunks=5&delay_ms=250`、`/docs`、`/api_a/5`（401）、`/nope`（404），确认既有行为与 SSE 时序不变。
