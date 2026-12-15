# Python Falcon（WSGI / ASGI）真实开源项目样例集

这里收录 2 个来自 Falcon 官方仓库的示例应用，分别对应 WSGI 与 ASGI 两种接口形态，作为 ASGI/WSGI 标准与代表性框架的补充样例，供后端工程形态研究、框架识别、构建与部署适配参考。

选型依据：

- Falcon（`falconry/falcon`，9,821 stars，Apache-2.0，2026-12 仍在维护）是同时支持 WSGI 与 ASGI 的代表性 Python Web 框架，官方仓库自带同一业务（图片存储 API）的 WSGI 版本 `examples/look` 与 ASGI 版本 `examples/asgilook`，直接对应本轮“ASGI/WSGI 标准/代表性框架”的诉求。
- 与 `python-quart/quart-blog` 的官方示例先例一致：两个项目是 Falcon 主仓库 `examples/` 下的官方示例目录快照（不是独立 Git 仓库），从主仓库根复制 `LICENSE`（Apache-2.0）并保留示例自身 `README.rst`；记录上游 commit `826d95e8de58ebec0ef1179b7f7523a6ad0affc3`（2026-12-11）。
- 同分类已有 Starlette（ASGI 标准）、Litestar、Quart（ASGI）与 Bottle（WSGI）各 1 个样例；本组 2 个 Falcon 示例分别补齐 WSGI 与 ASGI 形态。

**本目录 2 个项目均已在本机完成依赖安装、应用启动与 HTTP 调用验证（详见项目内 `LOCAL-RUN.md` 的真实测试输出）。**

## 项目清单

星标为 2026-12-15 查询时的快照，后续可能变化。

| 本地项目 | 原始 GitHub | Stars | License | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- | --- |
| [look](look/) | [falconry/falcon `examples/look`](https://github.com/falconry/falcon/tree/master/examples/look) | 9,821（框架仓库） | Apache-2.0 | Falcon 官方 WSGI 示例（图片存储 REST API） | `falcon.App()` WSGI；`GET/POST /images`、`GET /images/{name}`；图片保存在本地文件系统（`LOOK_STORAGE_PATH`）；上游依赖 `falcon>=2.0.0`、`msgpack`、`gunicorn`；Python 3.12 |
| [asgilook](asgilook/) | [falconry/falcon `examples/asgilook`](https://github.com/falconry/falcon/tree/master/examples/asgilook) | 9,821（框架仓库） | Apache-2.0 | Falcon 官方 ASGI 示例（图片存储 + 缩略图 + 缓存） | `falcon.asgi.App()`；上传生成 JPEG 与多尺寸缩略图；Redis 缓存本地用 `fakeredis` 进程内 mock；上游依赖 `aiofiles`、`Pillow`、`msgpack`、`redis`、`fakeredis`；Uvicorn 启动；Python 3.12 |

## 工程入口与验证状态

| 项目 | 入口 / 关键源码 | 本地启动 | 端口 | 验证结果 |
| --- | --- | --- | ---: | --- |
| look | `look/app.py`（`create_app` / `get_app`）；`look/images.py`（`Collection` / `Item` / `ImageStore`）；本地包装 `wsgi.py` | `./run-local.sh`（uv + CPython 3.12 + Gunicorn `wsgi:get_app()`） | 8120 | `GET /images` 200（初始 `{"images":[]}`）、`POST /images`（image/png）201 返回 `Location`、随后 `GET /images/<uuid>.png` 200（`image/png`，下载文件 SHA-256 与原图一致）、不存在的有效 UUID 图片 404、未知路由 404 |
| asgilook | `asgilook/asgi.py`（`app`）；`asgilook/app.py`、`images.py`、`store.py`、`cache.py`、`config.py`；本地包装 `local_asgi.py`（fakeredis + `ASGI_LOOK_STORAGE_PATH`） | `./run-local.sh`（uv + CPython 3.12 + Uvicorn `local_asgi:app`） | 8121 | `GET /images` 200；`POST /images`（640x360 PNG）201 返回 JPEG 地址与 `320x180`/`160x90` 缩略图；`GET /images/<uuid>.jpeg` 200（Pillow 解析 640x360 JPEG）；`GET /thumbnails/<uuid>/320x180.jpeg` 200（320x180）；缓存头由 `Miss` 变 `Hit`；图片/缩略图不存在、不支持的尺寸、未知路由均 404；非图片请求体上传返回 500（上游未捕获 `PIL.UnidentifiedImageError`，已记录边界） |

## 本地改造摘要

- **look**：未改上游应用代码、测试与依赖清单；新增 `wsgi.py`（调用 `look.app.get_app()` 的生成本地 WSGI 入口）、`requirements.txt`、`run-local.sh`、`.gitignore`、`LOCAL-RUN.md`；从 Falcon 仓库根复制 `LICENSE`。默认存储目录 `runtime/look`（可通过 `LOOK_STORAGE_PATH` 覆盖）。
- **asgilook**：未改上游应用代码、测试与依赖清单；新增 `local_asgi.py`（使用 `fakeredis.aioredis.FakeRedis` 替换真实 Redis，并将 `ASGI_LOOK_STORAGE_PATH` 默认指向 `runtime/asgilook`，导出 `app`）、`requirements.txt`、`run-local.sh`、`.gitignore`、`LOCAL-RUN.md`；从 Falcon 仓库根复制 `LICENSE`。上游 `RedisCache.process_startup()` 会 `ping()` 真实 Redis，无 Redis 时无法启动，故沿用上游测试的 fakeredis 方案。
- 两个项目均未引入真实 `.env` 或密钥。

详细改动清单、启动命令、环境变量、真实测试输出与遗留问题见各项目的 `LOCAL-RUN.md`。

## 使用边界

- 两个项目是框架官方示例应用（官方仓库子目录快照），不是第三方 boilerplate；星标为整个 `falconry/falcon` 仓库，不代表示例目录本身的热度。
- `look` 使用本地文件存储，无鉴权、无图片格式校验；仅验证了图片上传/读取/404 基本路径；未运行上游测试。
- `asgilook` 使用 `fakeredis` 进程内缓存，重启即失效、多进程不共享；未接入真实 Redis；非图片上传会返回 500（上游未捕获异常）；缩略图最大尺寸等行为依赖 Pillow；未运行上游测试。
- 未构建任何前端（两个示例均无前端）；未使用 Docker。
- 源码仅作研究参考；执行安装、启动或部署前应审查上游脚本与配置。

## 本地检出与验证说明

- 两个目录是 Falcon 主仓库 `examples/look`、`examples/asgilook` 的源码快照，不包含上游 `.git`，也不是 Git submodule；保留示例内 `README.rst`、`tests/` 等文件并复制根 `LICENSE`。
- 上游 commit：`826d95e8de58ebec0ef1179b7f7523a6ad0affc3`（2026-12-11 20:33:01 +0100，`fix(MANIFEST.in): add SECURITY.md to sdist (#2841)`）。
- 均已在本地独立虚拟环境中安装依赖、启动服务并完成 curl 验证；改造细节与遗留问题见各项目 `LOCAL-RUN.md`。
- 本文件介绍 `real-examples/python-falcon/` 内的 Falcon 样例；其他语言与框架分类见[上级 README](../README.md)。
