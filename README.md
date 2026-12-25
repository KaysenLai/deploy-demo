# deploy-demo

ESA 云函数 Python / Go 运行时的样例集，按《ESA 云函数支持 Python / Go 运行时技术方案》第九节设计。它覆盖 Python 和 Go 两种语言，每种语言都有 framework 模式和 functions 模式，同时用作 MVP 回归用例，以及 rwa-templates 模板的来源。

每个 `examples/<name>` 都是一个独立应用，`esa.jsonc` 是唯一的配置来源。

> `ci/` 下是上一轮 MVP 的构建脚本，只作参考，和本样例集不对齐，不能直接用来构建这里的示例。

## 样例清单

### Python · framework 模式

| 示例 | 预设 | 入口 | 协议 |
| --- | --- | --- | --- |
| `python-fastapi` | `fastapi` | 约定识别：`main.py` → `main:app` | ASGI |
| `python-flask` | `flask` | 约定识别：`app.py` → `app:app`（工厂函数在模块顶层执行） | WSGI |
| `python-django` | `django` | `manage.py` → settings，`ASGI_APPLICATION` 优先 | ASGI |
| `python-starlette` | `python`（通用 ASGI） | `entry: "app:app"` | ASGI |
| `python-litestar` | `python`（通用 ASGI） | `entry: "app:app"` | ASGI |
| `python-quart` | `python`（通用 ASGI） | `entry: "app:app"` | ASGI |
| `python-bottle` | `python`（通用 WSGI） | `entry: "app:app"` | WSGI |

这些示例的路由一致，方便统一回归：

| 请求 | 响应 |
| --- | --- |
| `GET /` | `{"example": ..., "mode": "framework", "protocol": ...}` |
| `GET /items/42` | `{"id": 42}`，路径参数由框架解析 |
| `POST /echo?x=1`，请求体 `{"a":1}` | 回显 method、path、query 和 body；请求体不是 JSON 时返回 400（FastAPI 返回 422） |
| `GET /stream` | 返回 3 条 SSE，每条间隔 0.2 秒，逐块输出 |

补充说明：

- `python-fastapi` 另有 `GET /items/{id}/slow`，演示“含阻塞调用的接口用普通 `def`”。
- `python-django` 带 admin。`collectstatic` 输出到 `public/static`，`assets.directory` 设为 `./public`，因此 `/static/admin/...` 可以直接由 CDN 命中。线上需要通过函数变量配置 `DJANGO_SECRET_KEY`、`DJANGO_ALLOWED_HOSTS` 和 `DJANGO_CSRF_TRUSTED_ORIGINS`，数据库也要换成外部 RDS。
- 所有示例只导出 `app` / `application`。本地启动服务器的代码都写在 `if __name__ == "__main__":` 中，平台导入时不会执行。

### Python · functions 模式（`framework: null`）

| 示例 | 文件 → 路由 | 演示点 |
| --- | --- | --- |
| `python-functions-handler` | `api/index.py` → `/api`<br>`api/hello.py` → `/api/hello` | 零依赖，导出 `BaseHTTPRequestHandler` 子类 `handler`；未实现的方法返回 501 |
| `python-functions-fastapi` | `api/users.py` → `/api/users`<br>`api/users/[id].py` → `/api/users/:id` | 每个文件一个 FastAPI `app`，框架路由写完整路径 |
| `python-functions-flask` | `api/hello.py` → `/api/hello`<br>`api/stream.py` → `/api/stream` | 每个文件一个 Flask `app`，含流式响应 |
| `python-functions-nested` | `api/index.py` → `/api`<br>`api/users/index.py` → `/api/users`<br>`api/users/me.py` → `/api/users/me`<br>`api/orders/list.py` → `/api/orders/list` | 多级目录；`_db.py`、`_lib/` 是共享模块，不生成路由，用 `from api._db import ...` 绝对导入；混用三种入口：`handler`、原生 ASGI `app`、原生 WSGI `application` |
| `python-functions-dynamic` | `api/users/me.py` → `/api/users/me`<br>`api/users/[id].py` → `/api/users/:id`<br>`api/users/[id]/posts.py` → `/api/users/:id/posts` | 单段动态路由，文件名和目录名都可以；路由参数注入 query；静态路由优先于 `[id]` |

### Go · framework 模式（`framework: "go"`）

| 示例 | 框架 | 监听方式 |
| --- | --- | --- |
| `go-nethttp` | net/http（Go 1.22 `ServeMux` 路由语法） | `http.ListenAndServe(":"+PORT, mux)` |
| `go-gin` | Gin v1.10 | `r.Run()`，自动读取 `PORT`；构建器写入 `GIN_MODE=release` |
| `go-echo` | Echo v4 | `e.Start(":"+PORT)`；配置了 `IPExtractor` |
| `go-chi` | Chi v5 | `http.ListenAndServe(":"+PORT, r)` |
| `go-fiber` | Fiber v2 | `app.Listen(":"+PORT)`；不开启 Prefork，流式响应用 `SetBodyStreamWriter` |

路由与 Python framework 示例相同：`/`、`/items/:id`、`POST /echo`、`/stream`。所有示例都读取 `PORT`（本地默认 3000），并监听 `0.0.0.0`。

### Go · functions 模式（`framework: null`）

| 示例 | 文件 → 路由 | 演示点 |
| --- | --- | --- |
| `go-functions-nethttp` | `api/index.go` → `/api`<br>`api/hello.go` → `/api/hello`<br>`api/stream.go` → `/api/stream` | `index.go` 和 `hello.go` 在同一个包里，都叫 `Handler`，需要平台用 `go/ast` 改名后合并编译；`Stream` 说明入口函数名不受限制 |
| `go-functions-gin` | `api/users.go` → `/api/users`<br>`api/users/[id].go` → `/api/users/:id` | Handler 内调用 `engine.ServeHTTP`，Gin 路由写完整路径 |
| `go-functions-echo` | `api/hello.go` → `/api/hello` | Handler 内调用 `e.ServeHTTP` |
| `go-functions-chi` | `api/items/index.go` → `/api/items`<br>`api/items/[id].go` → `/api/items/:id` | Handler 内调用 `router.ServeHTTP`，Chi 路由写完整路径 |
| `go-functions-fiber` | `api/hello.go` → `/api/hello` | 经 `adaptor.FiberApp` 转成 net/http |
| `go-functions-nested` | `api/index.go` → `/api`<br>`api/users/index.go` → `/api/users`<br>`api/users/list.go` → `/api/users/list`<br>`api/orders/create.go` → `/api/orders/create` | 共享代码放在 `internal/store`；`api/users/response.go` 没有入口函数，是同包共享代码，不生成路由；入口名各不相同（`Index`、`List`、`Create`），源码可以直接 `go vet` |
| `go-functions-dynamic` | `api/users/me.go` → `/api/users/me`<br>`api/users/[id].go` → `/api/users/:id`<br>`api/posts/[slug].go` → `/api/posts/:slug` | 单段动态路由，只能写在文件名上；通过 `r.URL.Query().Get(...)` 读取参数 |

### Node.js · 即时日志探针

`node-http` 不属于 Python / Go 运行时样例，是零依赖的原生 `node:http` 应用，仅用于验证 ESA Node 运行时的即时日志（请求归属、级别、多行与异常堆栈）：

| 请求 | 行为 |
| --- | --- |
| `GET /` | 返回 `{"example": "node-http", "mode": "framework"}` |
| `GET /?log_probe=<value>` | 响应不变，额外输出 `[log-probe] INFO`、`[log-probe] WARNING` 和一次调用输出两行的 `[log-probe] MULTILINE` |
| `GET /?log_probe=error` | 额外输出带 `[log-probe] ERROR` 异常堆栈的 `[log-probe] EXC` |
| 其他路径 | 返回 404 |

## 约定

- **配置**：Python 的 `regionFunction.runtime` 为 `python3.12`。Go 统一写 `executable`，具体版本由 `go.mod` 决定（示例为 `go 1.22`，依赖也都兼容 1.22）。`regionFunction.entry` 是源码入口，取值与 Vercel 的 `entrypoint` 对齐：Python 统一写 `module:app`（如 `wsgi:app`、`src.blog:app`），入口必须是应用对象，工厂函数需在模块顶层写 `app = create_app()`；Go 写 main 包中的文件（如 `cmd/api/main.go`）。`regionFunction.entrypoint` 是产物中的启动命令，源码里填写会被忽略。
- **端口**：Python 由平台的 uvicorn 监听，用户代码不监听端口。Go framework 模式由用户进程监听 `PORT`；Go functions 模式由平台生成的 `main` 负责监听。
- **路径透传**：functions 模式不剥离 `/api` 前缀，文件里的框架路由要写完整路径。
- **动态路由**：与 Vercel 现状一致，只支持单段 `[id]`，参数注入 query。Python 通过 `query_params` / `QUERY_STRING` / `parse_qs(self.path)` 读取，Go 通过 `r.URL.Query()` 读取。不支持 `[...slug]`、`[[...slug]]`（构建期报错）；Go 不支持方括号目录（如 `[id]/`），只能用方括号文件名。

## Go functions 源码不能直接 go build

这类示例遵循方案中的文件路由约定，因此直接对源码执行 `go build ./...` 会失败，需要平台在构建副本中预处理。原因有两个：

1. 同一个包中有多个 `Handler`（`go-functions-nethttp`）。方案中的处理方式是改名后合并编译。
2. 以 `[` 开头的文件名（如 `[id].go`）会被 Go 工具链拒绝，报 `invalid input file name`。与 Vercel 一样，平台在构建副本中给文件名加前缀（Vercel 为 `now-bracket[id].go`，ESA 为 `esa-bracket[id].go`）。

方括号目录（`[id]/`）会进入 import 路径并报 `malformed import path`。Vercel 没有处理这种情况，ESA 与其保持一致，不支持方括号目录。

`go-functions-echo`、`go-functions-fiber` 和 `go-functions-nested` 不涉及以上情况，可以直接运行 `go vet ./...`。

## 本地运行

```bash
# Python framework（以 FastAPI 为例）
cd examples/python-fastapi && pip install -r requirements.txt && python main.py

# Django
cd examples/python-django && pip install -r requirements.txt
python manage.py collectstatic --noinput && python manage.py runserver 3000

# Go framework
cd examples/go-gin && PORT=3000 go run .

# Node.js 即时日志探针
cd examples/node-http && PORT=3000 node server.js
```

functions 模式需要平台的 dispatcher（Python）或生成的 `main`（Go）才能运行，本地没有直接启动的方式。

## 验证记录

- **Go framework**：5 个示例都以 `GOOS=linux GOARCH=amd64 CGO_ENABLED=0` 编译通过并通过 `go vet`。在本机启动后，`/`、`/items/42`、`/echo`（包括非法 JSON 返回 400 的情况）和 `/stream` 的结果都符合预期。
- **Go functions**：在临时目录中把每个入口单独放进一个包（方括号文件名已改名），生成 `main` 后调用，所有路由、参数注入和 SSE 的结果都符合预期。
- **Python**：在 Python 3.12 中模拟 `esa_runtime` 的处理流程：ASGI 直接调用；WSGI 经 a2wsgi 调用；`handler` 用内存流驱动；functions 模式按文件路径加载并向 query 注入路由参数。12 个示例全部通过，其中新增的 Litestar、Quart 已按同样流程验证 `/`、`/items/42`、`/echo`（含非法 JSON 返回 400）和 `/stream`。Django 已验证 `collectstatic`，admin 登录页能正常引用 `/static/admin/css/...`。

以上都是本机验证，**不代表已经在云效 Flow 或 FC 上通过验收**。

## 真实开源 Boilerplate 样例集（real-examples）

`real-examples/` 是独立于上面最小示例的另一组样例：从 GitHub 挑选 27 个有代表性的开源 Boilerplate，覆盖 13 个 Python / Go 框架（FastAPI、Flask、Django、Starlette、Litestar、Quart、Bottle、Falcon、Gin、Echo、Chi、Fiber、net/http），全部在本地不构建前端、不启动 Docker 的前提下完成启动验证。

- 每个项目保留上游目录结构和 LICENSE，只做"去外部依赖"的最小改造：PostgreSQL/MySQL → SQLite，Redis/Kafka/SMTP/OAuth/S3 关闭或替换为内存实现，统一通过各自目录下的 `run-local.sh` 启动。
- 测试重点是"部署后能否被 HTTP 调用通"，不是业务完整性；具体命令、端口、mock 方式和实测状态码见 [`real-examples/TEST-CASES.md`](real-examples/TEST-CASES.md)。
- 框架/项目清单与端口分配见 [`real-examples/README.md`](real-examples/README.md)。
- 其中 `fastapi-nano`、`flask-boilerplate`、`gofiber-boilerplate`、`django-locallibrary-tutorial` 额外提供 ESA 静态文件（CDN `assets.directory` + 应用静态路由）与 SSE `/stream` 流式接口，已通过本地 RWA/esa-builders 模拟器验证。

| 语言 | 框架 | 数量 |
| --- | --- | --- |
| Python | FastAPI、Flask、Django、Starlette、Litestar、Quart、Bottle、Falcon | 8 |
| Go | Gin、Echo、Chi、Fiber、net/http | 5 |

> 注意：这些项目是上游代码快照，仅用于本地部署/网关联调验证，不等于上游的生产最佳实践。
