# 真实 Boilerplate 本地启动测试用例

测试目标：验证每个框架至少一个真实开源 Boilerplate 能在**不做生产构建、不启动 Docker、不依赖外部数据库/中间件**的条件下独立启动，并通过 HTTP 调用。

测试时间：2026-12-11。环境：macOS arm64，Go 1.27.3，CPython 3.12.13（uv 管理），每个 Python 项目独立虚拟环境。

> 下表中的状态码均为 2026-12-11 主 agent 复跑结果；“启动耗时”是在依赖已安装、数据库已初始化的条件下测得，首次安装依赖会更久。

## 结果总览

| # | 框架 | 本地项目 | 上游 | Stars | License | 启动方式 | 端口 | 启动耗时 | 结果 |
| ---: | --- | --- | --- | ---: | --- | --- | ---: | ---: | --- |
| 1 | Go net/http | go-nethttp/ardanlabs-service | ardanlabs/service | 4,144 | Apache-2.0 | `./run-local.sh` + `./run-local-auth.sh` | 8110/8111/6000 | 3s | ✅ |
| 2 | Go Gin | go-gin/go-gin-example | eddycjy/go-gin-example | 7,198 | MIT | `./run-local.sh` | 8108 | 2s | ✅ |
| 3 | Go Echo | go-echo/golang-echo-boilerplate | nix-united/golang-echo-boilerplate | 337 | MIT | `./run-local.sh` | 8109 | 2s | ✅ |
| 4 | Go Chi | go-chi/go-rest-template | antoniopaya22/go-rest-template | 176 | MIT | `HTTP_PORT=8113 ADMIN_PORT=0 go run ./cmd/api` | 8113 | 10s | ✅ |
| 5 | Go Fiber | go-fiber/gofiber-boilerplate | gofiber/boilerplate | 502 | MIT | `go run app.go -port=:8112` | 8112 | 6s | ✅ |
| 6 | Python FastAPI | python-fastapi/full-stack-fastapi-template | fastapi/full-stack-fastapi-template | 46,457 | MIT | `./run-local.sh` | 8101 | 3s | ✅ |
| 7 | Python Flask | python-flask/flask-boilerplate | realpython/flask-boilerplate | 1,574 | Apache-2.0 | `./run-local.sh` | 8102 | 4s | ✅ |
| 8 | Python Django | python-django/lithium | wsvincent/lithium | 2,463 | NOASSERTION（MIT 风格） | `./run-local.sh` | 8103 | 5s | ✅ |
| 9 | Python Starlette | python-starlette/StarletteStarter | jockerz/StarletteStarter | 6 | MIT | `./run-local.sh` | 8104 | 8s | ✅ |
| 10 | Python Litestar | python-litestar/litestar-fullstack | litestar-org/litestar-fullstack | 629 | MIT | `./run-local.sh` | 8105 | 7s（冷启动约 20s） | ✅ |
| 11 | Python Quart | python-quart/quart-blog | pallets/quart `examples/blog` | 3,684（框架仓库） | MIT | `./run-local.sh` | 8106 | 3s | ✅ |
| 12 | Python Bottle | python-bottle/bottle-vue-kickstart | koddr/bottle-vue-kickstart | 90 | MIT | `./run-local.sh` | 8107 | 5s | ✅ |

结论：12/12 框架均有样例完成启动与 HTTP 调用；其中 Chi、Fiber 是原有静态快照，本轮未改源码，仅各选 1 个项目实跑复核。

## 详细用例

### 1. Go net/http — ardanlabs/service

- 改造：PostgreSQL → SQLite（modernc 驱动 + 迁移/种子脚本 + 分页 SQL 方言），OTel 采样概率置 0，Tempo 不连接；删除上游自带测试 RSA 私钥，`run-local-auth.sh` 首次运行自动生成 `zarf/keys/local-dev.pem`。
- 启动：`./run-local.sh`（Sales API），需要鉴权接口时另开终端 `./run-local-auth.sh`。
- 测试：

| # | 请求 | 状态码 | 结果摘要 |
| ---: | --- | ---: | --- |
| 1 | `GET /v1/liveness` | 200 | `{"status":"up",...}` |
| 2 | `GET /` | 200 | 内嵌静态首页 |
| 3 | `GET /v1/readiness` | 204 | SQLite ping 通过 |
| 4 | `GET :8111/debug/pprof/` | 200 | pprof 首页 |
| 5 | `GET /v1/products`（无 JWT） | 401 | 预期拒绝 |
| 6 | `GET /v1/does-not-exist` | 404 | 未知路由 |
| 7 | `POST /v1/liveness` | 405 | 方法不允许 |
| 8 | `GET :6000/v1/auth/token/local-dev`（Basic admin） | 200 | 返回本地密钥签发的 JWT |
| 9 | `GET /v1/products`（Bearer JWT） | 200 | `{"items":[],"total":0,...}` |
| 10 | `POST /v1/products`（Bearer JWT） | 200 | 写入成功 |
| 11 | `GET /v1/users`（Bearer JWT） | 200 | 返回种子用户 |

- 遗留：鉴权链路依赖单独的 Auth 服务；SQLite 为单连接；Tempo/OTel 未接；未跑上游 PostgreSQL 集成测试。

### 2. Go Gin — go-gin-example

- 改造：MySQL → SQLite（`mattn/go-sqlite3` + AutoMigrate + 种子账号），Redis 仅作可选缓存、缺失时降级读库；删除 vendor。
- 测试：

| # | 请求 | 状态码 | 结果摘要 |
| ---: | --- | ---: | --- |
| 1 | `GET /swagger/index.html` | 200 | Swagger UI |
| 2 | `POST /auth`（form `username=test&password=test123`） | 200 | 返回 JWT |
| 3 | `GET /api/v1/tags?token=JWT` | 200 | SQLite 查询成功 |
| 4 | `POST /api/v1/tags?token=JWT` | 200 | 写入成功 |
| 5 | `GET /api/v1/articles?tag_id=1&token=JWT` | 200 | 业务查询成功 |
| 6 | `GET /api/v1/tags`（无 token） | 401 | 鉴权拦截 |
| 7 | `GET /api/v1/tags?token=bad` | 401 | Token 鉴权失败 |
| 8 | `GET /not-exist` | 404 | 未知路由 |

- 遗留：上游依赖停在 2018 年（Gin 1.4 / jinzhu/gorm）；JWT 通过 query 参数传递；`/auth` 收表单而非 JSON；CGO SQLite 在无 CGO 环境需换驱动。

### 3. Go Echo — golang-echo-boilerplate

- 改造：MySQL → SQLite（GORM + AutoMigrate），Google OIDC 可禁用，补齐缺失的 `docs` 包（最小 Swagger 桩），修正中间件包装错误导致 401/404 变 500 的问题。
- 测试：

| # | 请求 | 状态码 | 结果摘要 |
| ---: | --- | ---: | --- |
| 1 | `GET /health` | 200 | 健康检查 |
| 2 | `GET /swagger/index.html` | 200 | Swagger UI |
| 3 | `GET /swagger/doc.json` | 200 | Swagger JSON |
| 4 | `POST /register`（JSON email/password/name） | 201 | 用户创建成功 |
| 5 | `POST /login`（JSON email/password） | 200 | 返回 accessToken |
| 6 | `POST /posts`（Bearer JWT） | 201 | 帖子创建成功 |
| 7 | `GET /posts`（Bearer JWT） | 200 | 返回列表 |
| 8 | `GET /posts`（无 JWT） | 401 | `missing or malformed jwt` |
| 9 | `GET /posts/999`（Bearer JWT） | 404 | 资源不存在 |

- 遗留：未带 token 时未匹配路由会被分组中间件统一返回 401；Swagger spec 为手写桩；集成测试依赖 Docker/testcontainers，未运行。

### 4. Go Chi — go-rest-template（原有快照，本轮复核）

- 改造：无源码修改；默认 SQLite（`data/app.db`），关闭 9090 管理端口。
- 测试：

| # | 请求 | 状态码 | 结果摘要 |
| ---: | --- | ---: | --- |
| 1 | `GET /docs` | 200 | OpenAPI 交互文档 |
| 2 | `GET /no-such` | 404 | 结构化错误响应 |
| 3 | `GET /healthz` | 404 | 该模板未定义此路由 |

- 说明：同一分类另外 3 个项目（go-base、go8、go-starter-kit）未启动，依赖 PostgreSQL/MySQL/Redis。

### 5. Go Fiber — gofiber/boilerplate（原有快照，本轮复核）

- 改造：无源码修改；内存切片存储，无数据库。
- 测试：

| # | 请求 | 状态码 | 结果摘要 |
| ---: | --- | ---: | --- |
| 1 | `GET /api/v1/users` | 200 | `{"success":true,"users":[]}` |
| 2 | `GET /` | 200 | 静态首页 |
| 3 | `GET /no-such` | 404 | 自定义 NotFound |

- 说明：同一分类另外 4 个项目未启动，依赖 PostgreSQL/MySQL/Redis/Kafka 或前端构建。

### 6. Python FastAPI — full-stack-fastapi-template

- 改造：PostgreSQL → SQLite（Alembic 迁移增加 SQLite 分支），关闭 SMTP，前端不构建并放置占位首页；适配 CPython 3.12。
- 测试：

| # | 请求 | 状态码 | 结果摘要 |
| ---: | --- | ---: | --- |
| 1 | `GET /` | 200 | 本地占位首页 |
| 2 | `GET /api/v1/utils/health-check/` | 200 | `true` |
| 3 | `GET /docs` | 200 | OpenAPI UI |
| 4 | `POST /api/v1/login/access-token` | 200 | 返回 JWT |
| 5 | `GET /api/v1/users/me`（Bearer） | 200 | 当前用户 |
| 6 | `GET /api/v1/items/`（Bearer） | 200 | 列表 |
| 7 | `POST /api/v1/items/`（Bearer） | 200 | 写入成功 |
| 8 | `GET /api/v1/users/me`（无 token） | 401 | 未认证 |
| 9 | `GET /api/v1/nope` | 404 | 未知路由 |
| 10 | `POST /api/v1/utils/health-check/` | 405 | 方法不允许 |

- 额外验证：删除根 `.env` 后 `./run-local.sh` 仍可启动（脚本显式导出本地配置），`GET /docs` 200。
- 遗留：前端 React 未构建；SQLite 迁移无 downgrade；邮件禁用。

### 7. Python Flask — flask-boilerplate

- 改造：依赖升级到 Flask 3.1 兼容组合，移除 Fabric 部署依赖，补齐 404/500 模板；默认 SQLite。
- 测试：

| # | 请求 | 状态码 | 结果摘要 |
| ---: | --- | ---: | --- |
| 1 | `GET /` | 200 | 首页模板 |
| 2 | `GET /login` | 200 | 登录页 |
| 3 | `GET /about` | 200 | 关于页 |
| 4 | `GET /static/css/main.css` | 200 | 静态资源 |
| 5 | `GET /nope-404` | 404 | 自定义错误页 |
| 6 | `POST /login` | 405 | 方法不允许 |

- 遗留：上游是教学样板，ORM 未接入 app，登录/注册无写入逻辑；仅验证页面与静态资源可访问。

### 8. Python Django — wsvincent/lithium

- 改造：仅新增 `run-local.sh`；使用项目自带 SQLite、console 邮件后端，执行 migrate 与 collectstatic。
- 测试：

| # | 请求 | 状态码 | 结果摘要 |
| ---: | --- | ---: | --- |
| 1 | `GET /` | 200 | 首页 |
| 2 | `GET /about/` | 200 | 关于页 |
| 3 | `GET /admin/` | 302 | 跳转登录 |
| 4 | `GET /admin/login/` | 200 | Django admin 登录页 |
| 5 | `GET /accounts/login/` | 200 | allauth 登录页 |
| 6 | `GET /static/css/base.css` | 200 | WhiteNoise 静态资源 |
| 7 | `GET /no-such-page` | 404 | 错误页 |
| 8 | `DELETE /` | 403 | CSRF 保护 |

- 遗留：开发态配置（`DEBUG`、`SECRET_KEY` 写死）；邮件只打印到终端；许可证被 GitHub 识别为 `NOASSERTION`。

### 9. Python Starlette — StarletteStarter

- 改造：SQLite（aiosqlite），补充 `scripts/init_db.py` 建表，生成本地 `.env`，禁用 Redis/SMTP/OAuth 等未接入能力。
- 测试：

| # | 请求 | 状态码 | 结果摘要 |
| ---: | --- | ---: | --- |
| 1 | `GET /` | 200 | 首页 |
| 2 | `GET /login` | 200 | 登录页 |
| 3 | `GET /register` | 200 | 注册页 |
| 4 | `GET /admin/` | 200 | SQLAdmin |
| 5 | `GET /account` | 307 | 重定向到 `/account/` |
| 6 | `GET /no-such-route` | 404 | 错误页 |
| 7 | `POST /login`（无 CSRF） | 403 | CSRF 拦截 |
| 8 | `POST /login`（带 CSRF + admin） | 302 | 登录成功跳转 |

- 遗留：Starlette 没有高星主流 boilerplate，本项目仅 6 stars；依赖未锁版本；alembic 为空，用 `create_all` 建表。

### 10. Python Litestar — litestar-fullstack

- 改造：PostgreSQL → SQLite（aiosqlite），队列改为 ASGI 进程内执行，邮件走 console，S3/OAuth 未配置即禁用；前端不构建。
- 测试：

| # | 请求 | 状态码 | 结果摘要 |
| ---: | --- | ---: | --- |
| 1 | `GET /` | 200 | Vite 未构建时的兜底首页 |
| 2 | `GET /health` | 200 | `databaseStatus=online, queueStatus=online` |
| 3 | `GET /schema` | 200 | Scalar OpenAPI UI |
| 4 | `GET /schema/openapi.json` | 200 | OpenAPI 文档 |
| 5 | `GET /api/config/auth` | 200 | 功能开关 |
| 6 | `GET /api/tags` | 401 | 需认证 |
| 7 | `GET /api/does-not-exist` | 404 | 未知路由 |
| 8 | `DELETE /health` | 405 | 方法不允许 |

- 遗留：前端 SPA 未构建；OAuth/S3/真实邮件未联调；冷启动约 20s。

### 11. Python Quart — quart-blog（官方示例）

- 改造：固定 Quart 0.22 / Hypercorn 版本以兼容 Python 3.12；新增启动脚本；应用代码未改。
- 测试：

| # | 请求 | 状态码 | 结果摘要 |
| ---: | --- | ---: | --- |
| 1 | `GET /` | 200 | 文章列表 |
| 2 | `GET /create/` | 200 | 新建表单 |
| 3 | `POST /create/` | 302 | 写入成功并重定向 |
| 4 | `GET /`（写入后） | 200 | 显示新文章 |
| 5 | `GET /does-not-exist` | 404 | 未知路由 |
| 6 | `DELETE /` | 405 | 方法不允许 |

- 遗留：官方教学示例而非第三方 boilerplate；无 /health；仅单文件应用。

### 12. Python Bottle — bottle-vue-kickstart

- 改造：`run.py` 改为读取 `HOST`/`PORT` 环境变量并默认关闭 debug；补充固定版本 `requirements.txt`；SQLite 首次启动自动播种。
- 测试：

| # | 请求 | 状态码 | 结果摘要 |
| ---: | --- | ---: | --- |
| 1 | `GET /` | 200 | Jinja2 首页 |
| 2 | `GET /api/articles/` | 200 | 返回种子文章 JSON |
| 3 | `GET /static/images/...svg` | 200 | 静态资源 |
| 4 | `GET /static/css/style.min.css` | 404 | 前端构建产物未生成 |
| 5 | `GET /missing` | 404 | 未知路由 |
| 6 | `POST /` | 405 | 方法不允许 |

- 遗留：Vue/Webpack 前端未构建，页面无样式与交互；Bottle 内置开发服务器单线程；生态内成规模模板较少（90 stars）。

## 改造与 mock 汇总

| 项目 | 外部依赖处理 | 关键改动 |
| --- | --- | --- |
| FastAPI | PostgreSQL→SQLite，SMTP 关闭，前端占位 | SQLite 迁移分支、配置与依赖适配 Python 3.12、启动脚本 |
| Flask | 无外部依赖 | 依赖升级、错误模板、启动脚本 |
| Django | SQLite、console 邮件、WhiteNoise | 仅启动脚本 |
| Starlette | SQLite，Redis/SMTP/OAuth 未接入 | 建表脚本、依赖补齐、本地 `.env`、启动脚本 |
| Litestar | SQLite、进程内队列、console 邮件、S3/OAuth 禁用 | 本地 `.env`、启动脚本 |
| Quart | SQLite | 版本固定、启动脚本 |
| Bottle | SQLite | 环境变量端口、依赖固定、启动脚本 |
| Gin | MySQL→SQLite，Redis 可选 | 模型/配置/驱动、种子、启动脚本 |
| Echo | MySQL→SQLite，Google OIDC 禁用 | SQLite 连接、Swagger 桩、错误处理修复、启动脚本 |
| net/http | PostgreSQL→SQLite，OTel 关闭 | SQLite 驱动/迁移/分页、本地密钥生成、启动脚本 |
| Chi | SQLite（上游默认） | 无源码改动 |
| Fiber | 内存存储（上游默认） | 无源码改动 |

## 未覆盖范围

- 前端构建与浏览器交互：React/Vue 资源未构建，只验证了后端 API、模板页面与占位首页。
- Docker / Compose / Kubernetes / Helm：全部未执行。
- 上游集成测试：依赖 Docker/testcontainers、真实 PostgreSQL/MySQL/Redis/Kafka 的用例未运行。
- 完整业务链路：注册后邮件、OAuth、S3 上传、消息队列消费、可观测性上报等未联调。
- 生产安全性：本地开发密钥、管理员密码、SQLite、`DEBUG` 配置均不可直接用于生产。
