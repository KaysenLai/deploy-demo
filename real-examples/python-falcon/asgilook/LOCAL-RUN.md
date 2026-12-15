# LOCAL-RUN: asgilook

Falcon 官方 `examples/asgilook`（ASGI 图片 API + 缩略图 + 缓存）的本地运行验证记录。所有命令与输出均在本机（macOS arm64，uv 管理的 CPython 3.12.13）实际执行。

## 项目来源

| 项 | 值 |
| --- | --- |
| 原始仓库 | <https://github.com/falconry/falcon> |
| 示例路径 | <https://github.com/falconry/falcon/tree/master/examples/asgilook> |
| 项目性质 | **官方示例**（`examples/asgilook` 子目录快照，不是独立 Git 仓库或第三方 boilerplate） |
| Stars | 9,821（2026-12-15 通过 GitHub API 查询 `falconry/falcon`） |
| License | Apache-2.0（`falconry/falcon` 根目录 `LICENSE`，已复制到本目录） |
| 上游提交 | `826d95e8de58ebec0ef1179b7f7523a6ad0affc3`，2026-12-11 20:33:01 +0100，`fix(MANIFEST.in): add SECURITY.md to sdist (#2841)` |
| 框架依赖确认 | 入口 `asgilook/app.py` 使用 `falcon.asgi.App()`，`asgilook/asgi.py` 导出 `app`；上游 `examples/asgilook/requirements/asgilook` 列 `aiofiles>=0.4.0`、`redis>=5.0`、`msgpack`、`Pillow>=6.0.0`，`requirements/test` 列 `fakeredis` 等；上游依赖清单未显式列出 Falcon 本身，本地 `requirements.txt` 补齐 `falcon==4.4.0` |

## 选择理由

- 这是 Falcon 官方仓库中与 WSGI 示例 `look` 对应的 ASGI 版本，覆盖异步资源、Pillow 图像转换、缩略图按需生成和中间件响应缓存，适合作为 ASGI 形态的代表样例。
- 唯一外部服务是 Redis；上游测试本身已使用 `fakeredis`，因此可在不启动 Docker/Redis 的前提下用同等 mock 方案在本地运行。

## 目录说明（相对本目录）

```
LICENSE                 # 从 falconry/falcon 根目录复制（示例目录本身无 LICENSE）
asgilook/app.py         # 上游 ASGI 应用工厂与路由（未修改）
asgilook/asgi.py        # 上游默认 ASGI 入口（未修改；会连接真实 Redis）
asgilook/cache.py       # 上游 Redis 缓存中间件（未修改）
asgilook/config.py      # 上游配置，读取 ASGI_LOOK_STORAGE_PATH（未修改）
asgilook/images.py      # 上游 Images / Thumbnails 资源（未修改）
asgilook/store.py       # 上游图像存储与缩略图生成（未修改）
logging.yaml            # 上游日志配置（未修改）
requirements/           # 上游依赖清单（未修改）
tests/                  # 上游 pytest 用例（未修改）
requirements.txt        # 新增：本地运行用 pin 依赖
local_asgi.py           # 新增：本地 ASGI 入口包装（fakeredis）
run-local.sh            # 新增：一键本地启动
.gitignore              # 新增：忽略运行产物
LOCAL-RUN.md            # 本文档
```

上游 `examples/asgilook` 没有单独的 README 文件，本目录未额外伪造说明文档。

## 修改文件与原因

| 文件 | 改动 | 原因 |
| --- | --- | --- |
| `LICENSE` | 从 `falconry/falcon` 根目录复制 | 上游示例目录未单独附带许可证文件 |
| `requirements.txt` | 新增 `aiofiles==25.1.0`、`falcon==4.4.0`、`fakeredis==2.41.0`、`msgpack==1.2.4`、`pillow==13.0.0`、`redis==8.2.1`、`uvicorn==0.57.0` | 上游把运行依赖拆在 `requirements/asgilook`、`requirements/test` 且未固定版本，且未列出 Falcon/ASGI 服务器；这里固定为本机 Python 3.12 实测组合，并用 `fakeredis` 替代外部 Redis |
| `local_asgi.py` | 新增本地 ASGI 入口：通过 `Config.redis_from_url` 注入内存 `fakeredis.aioredis.FakeRedis`，并将 `ASGI_LOOK_STORAGE_PATH` 默认指向 `runtime/asgilook`，导出 `app` | 上游 `RedisCache.process_startup()` 会 `ping()` 真实 Redis，无 Redis 时无法启动；沿用上游测试的 fakeredis 方案，不改应用代码 |
| `run-local.sh` | 新增：按需创建 Python 3.12 `.venv`、安装依赖、初始化存储目录、用 Uvicorn 启动 `local_asgi:app` | 提供可重复执行的一键启动，默认监听 8121 |
| `.gitignore` | 新增 | 忽略 `.venv/`、`runtime/`、`__pycache__/`、`.pytest_cache/` 等运行产物 |
| `LOCAL-RUN.md` | 新增 | 记录本地改造与真实验证输出 |

未修改：`asgilook/app.py`、`asgilook/asgi.py`、`asgilook/cache.py`、`asgilook/config.py`、`asgilook/images.py`、`asgilook/store.py`、`tests/`、`requirements/asgilook`、`requirements/test`、`logging.yaml`、`.coveragerc`。

## 启动命令

```bash
cd real-examples/python-falcon/asgilook
./run-local.sh              # 默认监听 0.0.0.0:8121
PORT=9000 ./run-local.sh    # 自定义端口
```

`run-local.sh` 在已有可用 `.venv` 时会复用（重复执行幂等），否则自动执行 `uv venv --python 3.12 .venv` 并安装依赖。等价的手工步骤：

```bash
uv venv --python 3.12 .venv
uv pip install --python .venv/bin/python -r requirements.txt
mkdir -p runtime/asgilook
ASGI_LOOK_STORAGE_PATH="$PWD/runtime/asgilook" .venv/bin/uvicorn local_asgi:app --host 0.0.0.0 --port 8121
```

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `PORT` | `8121` | HTTP 监听端口 |
| `HOST` | `0.0.0.0` | 监听地址 |
| `ASGI_LOOK_STORAGE_PATH` | `$PWD/runtime/asgilook` | 上传图像（JPEG）存储目录；`run-local.sh` 与 `local_asgi.py` 都会在缺失时创建 |

无需真实 Redis：`local_asgi.py` 为每个进程创建一个 `fakeredis.FakeServer`/`FakeRedis`，缓存为进程内内存状态。

## 真实测试输出

在干净状态（先删除 `.venv/` 与 `runtime/`）执行 `./run-local.sh`：脚本自动创建 CPython 3.12.13 虚拟环境并安装依赖（含 `falcon==4.4.0`、`fakeredis==2.41.0`、`uvicorn==0.57.0`、`pillow==13.0.0` 等 10 个包），约 3 秒内就绪，日志关键行：

```text
Starting Falcon asgilook (ASGI) app on 0.0.0.0:8121
Image storage: /Users/laichaokai/code/deploy-demo/real-examples/python-falcon/asgilook/runtime/asgilook (Redis mocked with fakeredis)
INFO:     Started server process [9366]
INFO:     Waiting for application startup.
INFO:     Application startup complete.
INFO:     Uvicorn running on http://0.0.0.0:8121 (Press CTRL+C to quit)
```

上传用测试图片是本机临时生成的 640x360 PNG（`/tmp/falcon-verify-640x360.png`，3078 字节，验证后删除）。就绪探测先请求了一次 `GET /images`；下表第 1 行是探测之后的请求，因此缓存头显示 `Hit`。真实 curl 记录：

| # | 命令 | 状态码 | 响应片段 / 结果 |
| --- | --- | ---: | --- |
| 1 | `curl -sS -D - http://127.0.0.1:8121/images`（上传前复查） | 200 | `x-asgilook-cache: Hit`；响应体 `[]` |
| 2 | `curl -sS -D - -X POST http://127.0.0.1:8121/images -H 'Content-Type: image/png' --data-binary @/tmp/falcon-verify-640x360.png` | 201 | `location: /images/6e81a005-43cf-4ee6-86d8-1f2074ddcdb0.jpeg`；响应体 `{"id": "6e81a005-43cf-4ee6-86d8-1f2074ddcdb0", "image": "/images/6e81a005-43cf-4ee6-86d8-1f2074ddcdb0.jpeg", "modified": "Mon, 14 Dec 2026 16:11:28 GMT", "size": [640, 360], "thumbnails": ["/thumbnails/6e81a005-43cf-4ee6-86d8-1f2074ddcdb0/320x180.jpeg", "/thumbnails/6e81a005-43cf-4ee6-86d8-1f2074ddcdb0/160x90.jpeg"]}` |
| 3 | `curl -sS -D - http://127.0.0.1:8121/images`（上传后首次） | 200 | `x-asgilook-cache: Miss`；返回含上述图片对象的 JSON 数组，`size: [640, 360]` 与两条缩略图链接 |
| 4 | 再次 `curl -sS -D - http://127.0.0.1:8121/images` | 200 | `x-asgilook-cache: Hit`；响应体与第 3 行一致 |
| 5 | `curl -sS -D - http://127.0.0.1:8121/images/6e81a005-43cf-4ee6-86d8-1f2074ddcdb0.jpeg` | 200 | `content-type: image/jpeg`、`x-asgilook-cache: Miss`、12244 字节；Pillow 解析为 `JPEG (640, 360)` |
| 6 | `curl -sS -D - http://127.0.0.1:8121/thumbnails/6e81a005-43cf-4ee6-86d8-1f2074ddcdb0/320x180.jpeg`（首次） | 200 | `content-type: image/jpeg`、`x-asgilook-cache: Miss`、4709 字节；Pillow 解析为 `JPEG (320, 180)` |
| 7 | 再次请求同一缩略图 | 200 | `content-type: image/jpeg`、`x-asgilook-cache: Hit`、4709 字节；Pillow 解析为 `JPEG (320, 180)` |
| 8 | `curl -sS http://127.0.0.1:8121/images/00000000-0000-4000-8000-000000000000.jpeg`（未存储的合法 UUID） | 404 | `{"title": "404 Not Found"}` |
| 9 | `curl -sS http://127.0.0.1:8121/thumbnails/00000000-0000-4000-8000-000000000000/64x64.jpeg`（未存储图像） | 404 | `{"title": "404 Not Found"}` |
| 10 | `curl -sS http://127.0.0.1:8121/thumbnails/6e81a005-43cf-4ee6-86d8-1f2074ddcdb0/480x270.jpeg`（不支持的尺寸） | 404 | `{"title": "404 Not Found"}` |
| 11 | `curl -sS http://127.0.0.1:8121/does-not-exist` | 404 | `{"title": "404 Not Found"}` |
| 12 | `curl -sS -X POST http://127.0.0.1:8121/images -H 'Content-Type: image/png' --data-binary 'not-an-image'` | 500 | `{"title": "500 Internal Server Error"}`；服务日志为 `PIL.UnidentifiedImageError`（上游未把非法图片转为 400） |

验证后已停止 Uvicorn 进程，并确认 8121 端口无监听（`lsof -nP -iTCP:8121 -sTCP:LISTEN` 无输出）；验证产生的 `.venv/`、`runtime/` 中的测试 JPEG、`__pycache__/` 与 `/tmp` 临时文件已清理。

## 边界、未覆盖项与遗留问题

- 上游没有 `/health` 端点，健康检查使用 `GET /images`。
- 本地未启动真实 Redis，`RedisCache` 使用进程内 `fakeredis`；缓存不跨进程共享、重启即清空。`run-local.sh` 默认单 worker 的 Uvicorn；若改成多 worker，缓存与内存中的图片元数据都不一致。
- 上游 `Store._images` 元数据只保存在进程内存中；按代码逻辑，服务重启后之前写入磁盘的图像不会重新出现在 `GET /images` 中（未做跨重启持久化验证）。
- 上游 `asgilook/asgi.py` 保留原样，直接加载它仍会连接真实 Redis；本地必须使用 `local_asgi:app`（`run-local.sh` 已使用）。
- 非法/非图片请求体上传会触发未捕获的 `PIL.UnidentifiedImageError` 并返回 500，本次未改动上游代码来转换为 400。
- 上游示例没有认证、上传大小限制或缩略图缓存清理策略；上游 pytest 用例未执行，本轮以 `run-local.sh` 的真实 HTTP 调用为验证依据。

## Mock 接口与去依赖说明（补充）

> 以下改造已取代上文历史记录中关于 `fakeredis`/真实 Redis 的描述。

- **移除的 Redis/外部依赖**：删除 `fakeredis` 与 `redis` 依赖；`asgilook/cache.py` 的 `RedisCache` 改为进程内内存实现 `MemoryCache`（dict 存储、TTL 过期、`X-ASGILook-Cache: Hit/Miss`、POST/PUT/DELETE 失效语义保持不变）；`asgilook/config.py` 移除 `redis.asyncio` 导入及 `redis_from_url`/`redis_host` 配置；`asgilook/app.py` 改用 `MemoryCache`；`local_asgi.py` 不再注入 fakeredis，仅创建默认 config 并导出 `app`（`ASGI_LOOK_STORAGE_PATH` 默认 `/tmp/asgilook`，适配只读 `/code`）；`tests/conftest.py` 移除 fakeredis 夹具。`requirements.txt`、overlay `requirements.txt`、`requirements/asgilook`、`requirements/test` 均移除 redis/fakeredis，项目与 overlay 统一 pin（`aiofiles==25.1.0`、`falcon==4.4.0`、`msgpack==1.2.4`、`pillow==13.0.0`、`uvicorn==0.56.0`）。`run-local.sh` 为零外部依赖启动（仅本地文件存储）。
- **Mock 接口**（新增 `asgilook/mocks.py`，在 `asgilook/app.py` 注册，公开 GET，无认证；`/images` 等原有中间件仅做缓存头，不拦截 mock 响应）：
  - `GET /mock/sync`：Falcon ASGI 4.4 要求所有 responder 为 `async def`（注册同步 `on_get` 会抛 `TypeError: ... responder must be a non-blocking async coroutine`），因此同步语义逻辑写成普通同步函数 `_sync_payload`，通过 Falcon 原生 `falcon.util.sync.wrap_sync_to_async`（默认线程池 `run_in_executor`）包装后由 `async def on_get` await，返回 `{"mock":"ok","mode":"sync","framework":"falcon-asgi","items":[{"id":1,"name":"mock-item-1"},{"id":2,"name":"mock-item-2"},{"id":3,"name":"mock-item-3"}]}`。
  - `GET /mock/async`：原生 `async def on_get` responder（内部 `await asyncio.sleep(0)` 模拟异步任务），返回 `{"mock":"ok","mode":"async","framework":"falcon-asgi","task":{"id":1,"status":"done"}}`。
  - `GET /mock/items/1`：原生路径参数路由 `/mock/items/{item_id:int}`，同步查找逻辑同样经 `wrap_sync_to_async` 在线程池执行，返回 `{"mock":"ok","mode":"sync","framework":"falcon-asgi","item":{"id":1,"name":"mock-item-1"}}`；`/mock/items/9` 返回 404 `{"title":"Mock item not found"}`。
- **运行期环境变量**：仅 `PORT`（默认 8121）、`HOST`（0.0.0.0）、`ASGI_LOOK_STORAGE_PATH`（本地图片目录，ESA 用 `/tmp/asgilook`）；无需 `REDIS_*` 等连接变量。
- **验证方式**（本机临时 venv，端口 8382）：`python -m py_compile asgilook/*.py local_asgi.py tests/conftest.py`、`bash -n run-local.sh` 通过；`ASGI_LOOK_STORAGE_PATH=/tmp/asgilook uvicorn local_asgi:app --host 0.0.0.0 --port 8382` 后 curl 验证：`/images` → 200 `application/json`（二次请求 `x-asgilook-cache: Hit`），`/nope` → 404，`/mock/sync`、`/mock/async`、`/mock/items/1` → 200 `application/json`，`/mock/items/9` → 404；另用 `falcon.testing.TestClient` 验证了图片上传 201、缓存 Miss/Hit 与 POST 后失效、mock 路由均通过。验证后已 kill 进程，端口无监听。
