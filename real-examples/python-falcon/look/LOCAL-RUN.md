# LOCAL-RUN: look

Falcon 官方 `examples/look`（WSGI 图片存储 API）的本地运行验证记录。所有命令与输出均在本机（macOS arm64，uv 管理的 CPython 3.12.13）实际执行。

## 项目来源

| 项 | 值 |
| --- | --- |
| 原始仓库 | <https://github.com/falconry/falcon> |
| 示例路径 | <https://github.com/falconry/falcon/tree/master/examples/look> |
| 项目性质 | **官方示例**（`examples/look` 子目录快照，不是独立 Git 仓库或第三方 boilerplate） |
| Stars | 9,821（2026-12-15 通过 GitHub API 查询 `falconry/falcon`） |
| License | Apache-2.0（`falconry/falcon` 根目录 `LICENSE`，已复制到本目录） |
| 上游提交 | `826d95e8de58ebec0ef1179b7f7523a6ad0affc3`，2026-12-11 20:33:01 +0100，`fix(MANIFEST.in): add SECURITY.md to sdist (#2841)` |
| 框架依赖确认 | 上游 `examples/look/requirements/look` 声明 `falcon>=2.0.0`、`msgpack>=0.6.0`；`requirements/test` 含 `gunicorn>=20.0.1`；入口 `look/app.py` 使用 `falcon.App()`，为 WSGI 应用 |

## 选择理由

- Falcon 同时支持 WSGI 与 ASGI；`look` 和 `asgilook` 是其官方仓库中分别对应两种形态的完整图片 API 示例。本目录落地 WSGI 版 `look`，同组 `asgilook` 覆盖 ASGI 版。
- 示例自带图片上传/列表/读取接口，使用本地文件存储，不依赖数据库或外部服务；仅通过 `LOOK_STORAGE_PATH` 即可把存储指向可写目录，适合作为 WSGI 最小可调用样例。

## 目录说明（相对本目录）

```
README.rst              # 上游示例说明（保留原样）
LICENSE                 # 从 falconry/falcon 根目录复制（示例目录本身无 LICENSE）
look/app.py             # 上游 WSGI 应用工厂与路由（未修改）
look/images.py          # 上游图片资源与本地文件存储实现（未修改）
requirements/           # 上游依赖清单（未修改）
tests/                  # 上游 pytest 用例（未修改）
requirements.txt        # 新增：本地运行用 pin 依赖
wsgi.py                 # 新增：本地 WSGI 入口包装
run-local.sh            # 新增：一键本地启动
.gitignore              # 新增：忽略运行产物
LOCAL-RUN.md            # 本文档
```

## 修改文件与原因

| 文件 | 改动 | 原因 |
| --- | --- | --- |
| `LICENSE` | 从 `falconry/falcon` 根目录复制 | 上游示例目录未单独附带许可证文件 |
| `requirements.txt` | 新增 `falcon==4.4.0`、`gunicorn==27.0.1`、`msgpack==1.2.4` | 上游把运行依赖与测试/服务器依赖拆在 `requirements/look`、`requirements/test` 且未固定版本；这里固定为本机 Python 3.12 实测通过的版本 |
| `wsgi.py` | 新增本地 WSGI 包装：读取/创建 `LOOK_STORAGE_PATH`，并让 `ImageStore.open()` 的 `OSError` 转为 `falcon.HTTPNotFound` | 上游缺少图片或文件名非法时会抛裸 `OSError`，Falcon 默认返回 500；包装层不修改示例源码即可补齐本地验证所需的 404 行为 |
| `run-local.sh` | 新增：按需创建 Python 3.12 `.venv`、安装依赖、初始化存储目录、用 Gunicorn 启动 `wsgi:get_app()` | 提供可重复执行的一键启动，默认监听 8120 |
| `.gitignore` | 新增 | 忽略 `.venv/`、`runtime/`、`__pycache__/`、`.pytest_cache/` 等运行产物 |
| `LOCAL-RUN.md` | 新增 | 记录本地改造与真实验证输出 |

未修改：`look/app.py`、`look/images.py`、`look/__init__.py`、`tests/`、`requirements/look`、`requirements/test`、`README.rst`。

## 启动命令

```bash
cd real-examples/python-falcon/look
./run-local.sh              # 默认监听 0.0.0.0:8120
PORT=9000 ./run-local.sh    # 自定义端口
```

`run-local.sh` 在已有可用 `.venv` 时会复用（重复执行幂等），否则自动执行 `uv venv --python 3.12 .venv` 并安装依赖。等价的手工步骤：

```bash
uv venv --python 3.12 .venv
uv pip install --python .venv/bin/python -r requirements.txt
mkdir -p runtime/look
LOOK_STORAGE_PATH="$PWD/runtime/look" .venv/bin/gunicorn --bind 0.0.0.0:8120 'wsgi:get_app()'
```

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `PORT` | `8120` | HTTP 监听端口 |
| `HOST` | `0.0.0.0` | 监听地址 |
| `LOOK_STORAGE_PATH` | `$PWD/runtime/look` | 图片文件存储目录；`run-local.sh` 与 `wsgi.py` 都会在缺失时创建 |

无需数据库、Redis 或其他外部服务；上传文件直接落在 `LOOK_STORAGE_PATH` 下。

## 真实测试输出

在干净状态（先删除 `.venv/` 与 `runtime/`）执行 `./run-local.sh`：脚本自动创建 CPython 3.12.13 虚拟环境并安装 `falcon==4.4.0`、`gunicorn==27.0.1`、`msgpack==1.2.4`，1 秒内就绪，日志关键行：

```text
Starting Falcon look (WSGI) app on 0.0.0.0:8120
Image storage: /Users/laichaokai/code/deploy-demo/real-examples/python-falcon/look/runtime/look
[INFO] Starting gunicorn 27.0.1
[INFO] Listening at: http://0.0.0.0:8120
[INFO] Using worker: sync
```

上传用测试图片是本机临时生成的 640x360 PNG（`/tmp/falcon-verify-640x360.png`，3078 字节，验证后删除）。真实 curl 记录：

| # | 命令 | 状态码 | 响应片段 / 结果 |
| --- | --- | ---: | --- |
| 1 | `curl -sS -w '\nHTTP %{http_code}\n' http://127.0.0.1:8120/images` | 200 | `{"images": []}` |
| 2 | `curl -sS -D - -X POST http://127.0.0.1:8120/images -H 'Content-Type: image/png' --data-binary @/tmp/falcon-verify-640x360.png` | 201 | 响应头 `location: /images/f7b12556-bb34-4ddd-b72a-800e3f8a2474.png` |
| 3 | `curl -sS http://127.0.0.1:8120/images`（上传后） | 200 | `{"images": [{"href": "/images/f7b12556-bb34-4ddd-b72a-800e3f8a2474.png"}]}` |
| 4 | `curl -sS -o /tmp/look-download.png -w 'HTTP %{http_code} content_type=%{content_type} size=%{size_download}\n' http://127.0.0.1:8120/images/f7b12556-bb34-4ddd-b72a-800e3f8a2474.png` | 200 | `HTTP 200 content_type=image/png size=3078`；下载文件与原测试图 SHA-256 均为 `e188cb5dce23e1219b918ff371b657c35dbb08fd216427e6b2ec660f79492045` |
| 5 | `curl -sS http://127.0.0.1:8120/images/00000000-0000-4000-8000-000000000000.png`（未存储的合法 UUID 文件名） | 404 | `{"title": "404 Not Found"}` |
| 6 | `curl -sS http://127.0.0.1:8120/images/not-a-valid-name` | 404 | `{"title": "404 Not Found"}` |
| 7 | `curl -sS http://127.0.0.1:8120/does-not-exist` | 404 | `{"title": "404 Not Found"}` |

验证后已停止 Gunicorn 进程，并确认 8120 端口无监听（`lsof -nP -iTCP:8120 -sTCP:LISTEN` 无输出）；验证产生的 `.venv/`、`runtime/` 测试图片、`__pycache__/` 与 `/tmp` 临时文件已清理。

## 边界、未覆盖项与遗留问题

- 上游示例没有 `/health` 端点，健康检查使用 `GET /images`。
- 本地包装层把 `ImageStore.open()` 的任意 `OSError` 统一映射为 404（包括权限等其他 IO 错误）；如果要求更精细的错误区分，需要按异常类型细化。该行为是本地包装层适配，不等于上游源码已修复。
- 上游 `ImageStore.save()` 只根据 `Content-Type` 推断扩展名并直接保存请求体，不校验内容是否为有效图片；本次仅验证 `image/png` 正常上传路径。
- 上游示例没有认证、并发锁、上传大小限制或生产级错误处理；`run-local.sh` 使用单 worker 同步 Gunicorn，仅用于本地验证。
- 上游 pytest 用例未执行（其集成 fixture 固定使用 8000 端口与 `/tmp` 存储）；本轮以 `run-local.sh` 的真实 HTTP 调用为验证依据。

## Mock 接口与去依赖说明（补充）

- **移除的外部依赖**：本项目原本无数据库/Redis 等外部服务连接，本轮确认无需清理连接串；图片仍使用本地文件存储（`LOOK_STORAGE_PATH`，ESA overlay `esa_app.py` 仅做 `LOOK_STORAGE_PATH=/tmp/look` 重定向，适配只读 `/code`）。`run-local.sh` 注释已更新为“零外部服务”启动。
- **Mock 接口**（新增 `look/mocks.py`，在 `look/app.py` 的 `create_app()` 中注册，公开 GET，无中间件/认证）：
  - `GET /mock/sync`：Falcon WSGI 原生同步 responder `MockSync.on_get(self, req, resp)`，返回 `{"mock":"ok","mode":"sync","framework":"falcon-wsgi","items":[{"id":1,"name":"mock-item-1"},{"id":2,"name":"mock-item-2"},{"id":3,"name":"mock-item-3"}]}`。
  - `GET /mock/async`：WSGI 无原生 async responder，使用 `concurrent.futures.ThreadPoolExecutor` + `Future` 在后台线程执行任务后取回结果，实现非阻塞异步语义，返回 `{"mock":"ok","mode":"async","framework":"falcon-wsgi","task":{"id":1,"status":"done"}}`。
  - `GET /mock/items/1`：原生路径参数路由 `/mock/items/{item_id:int}`（`MockItem.on_get`），返回 `{"mock":"ok","mode":"sync","framework":"falcon-wsgi","item":{"id":1,"name":"mock-item-1"}}`；`/mock/items/9` 返回 404 `{"title":"Mock item not found"}`。
- **运行期环境变量**：仅 `PORT`（默认 8120）、`HOST`（0.0.0.0）、`LOOK_STORAGE_PATH`（本地图片目录，ESA 用 `/tmp/look`）；无需任何外部服务连接变量。
- **验证方式**（本机临时 venv，端口 8381）：`python -m py_compile look/app.py look/mocks.py`、`bash -n run-local.sh` 通过；`LOOK_STORAGE_PATH=/tmp/look gunicorn --bind 0.0.0.0:8381 'wsgi:get_app()'` 后 curl 验证：`/images` → 200 `application/json` 含 `images`，`/nope` → 404，`/mock/sync`、`/mock/async`、`/mock/items/1` → 200 `application/json`，`/mock/items/9` → 404；验证后已 kill 进程，端口无监听。
