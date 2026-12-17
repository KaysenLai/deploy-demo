# 后端真实开源项目样例集

这里收录 13 个后端框架/分类目录、27 个 GitHub 开源项目源码快照，覆盖 Go 的 net/http、Gin、Echo、Chi、Fiber，以及 Python 的 FastAPI、Flask、Django、Starlette、Litestar、Quart、Bottle、Falcon（WSGI/ASGI 官方示例）。

2026-12-11 对每个框架至少 1 个项目做了本地启动与 HTTP 调用验证；2026-12-15 增补新一轮 8 个项目（FastAPI、Flask、Django、ASGI/WSGI 各 2 个），并全部完成本地启动与 HTTP 调用验证。全程不执行 Docker、不做生产构建、不依赖外部数据库或中间件；PostgreSQL / MySQL 改为 SQLite，Redis / Kafka / SMTP / OAuth / OTel 等改为禁用、桩或内存实现。13 个框架全部启动成功，逐项状态码、端口与遗留问题见 [TEST-CASES.md](TEST-CASES.md)。

## 分类入口

| 框架 | 目录 | 收录数 | 本轮实跑验证 | 主要覆盖特征 |
| --- | --- | ---: | --- | --- |
| Go net/http | [go-nethttp/](go-nethttp/README.md) | 1 | ✅ ardanlabs-service | 标准库 ServeMux、四层架构、JWT、SQLite 改造 |
| Go Gin | [go-gin/](go-gin/README.md) | 1 | ✅ go-gin-example | GORM、JWT、Swagger、业务 CRUD |
| Go Echo | [go-echo/](go-echo/README.md) | 1 | ✅ golang-echo-boilerplate | 分层工程、注册/登录、JWT、Swagger |
| Go Chi | [go-chi/](go-chi/README.md) | 4 | ✅ go-rest-template（其余 3 个未运行） | 生产样板、分层 starter、可裁剪模板、经典骨架 |
| Go Fiber | [go-fiber/](go-fiber/README.md) | 5 | ✅ gofiber-boilerplate（其余 4 个未运行） | 官方样板、生产模板、Clean Architecture、全栈页面 |
| Python FastAPI | [python-fastapi/](python-fastapi/README.md) | 3 | ✅ full-stack-fastapi-template、FastAPI-boilerplate、fastapi-nano | 官方全栈模板、模块化异步样板、极简 JWT 模板 |
| Python Flask | [python-flask/](python-flask/README.md) | 3 | ✅ flask-boilerplate、docker-flask-example、flask-app-blueprint | 教学样板、生产型 app factory/蓝图、蓝图式认证业务模板 |
| Python Django | [python-django/](python-django/README.md) | 3 | ✅ lithium、django-locallibrary-tutorial、docker-django-example | 单文件配置式 starter、MDN 教程应用、生产型 Docker 示例 |
| Python Starlette | [python-starlette/](python-starlette/README.md) | 1 | ✅ StarletteStarter | 应用工厂、中间件、异步 SQLAlchemy、SQLAdmin |
| Python Litestar | [python-litestar/](python-litestar/README.md) | 1 | ✅ litestar-fullstack | 官方全栈参考、Advanced Alchemy、OpenAPI、后台队列 |
| Python Quart | [python-quart/](python-quart/README.md) | 1 | ✅ quart-blog（官方示例） | 异步路由、Jinja2、SQLite 表单读写 |
| Python Bottle | [python-bottle/](python-bottle/README.md) | 1 | ✅ bottle-vue-kickstart | 单文件框架、bottle-sqlalchemy、Jinja2、REST |
| Python Falcon | [python-falcon/](python-falcon/README.md) | 2 | ✅ look（WSGI）、asgilook（ASGI） | 官方 WSGI/ASGI 双形态示例、图片存储 REST API、缩略图与缓存 |

补充说明：

- Starlette 官方没有可直接运行的主流 boilerplate，可用模板最高仅 6 stars，本组如实收录仍在维护的一个，并在分类 README 说明替代候选。
- Quart 第三方 boilerplate 生态很弱，本组采用 `pallets/quart` 官方 `examples/blog`，文档中明确标注为官方示例。
- Bottle 生态以库和插件为主，本组选择 90 stars、仍在维护的社区 kickstart。
- Falcon 同时支持 WSGI 与 ASGI，本组采用 `falconry/falcon` 官方仓库中的 `examples/look`（WSGI）与 `examples/asgilook`（ASGI）作为 ASGI/WSGI 标准/代表性框架补充，星标为整个框架仓库。
- 2026-12-15 增补的 8 个项目分别在 [python-fastapi/](python-fastapi/README.md)、[python-flask/](python-flask/README.md)、[python-django/](python-django/README.md) 各新增 2 个，并新建 [python-falcon/](python-falcon/README.md) 收录 2 个；被拒候选与取舍理由见各分类 README。
- Go Chi / Fiber 原有两个分类是静态快照；本轮未改动其源码，只额外启动验证了其中各 1 个项目。

## 验证方式

- 环境：macOS arm64，Go 1.27.3，uv 管理的 CPython（3.11 / 3.12 / 3.13，按项目要求选择）。
- 每个 Python 项目使用 `uv venv` 创建独立虚拟环境（依赖优先按项目 `uv.lock`/`requirements.txt` 锁定安装）；Go 项目使用 `go run` 直接启动。
- 不做生产构建或打包：React/Vue 前端不构建，Docker 不启动；Django 的 `collectstatic` 仅用于生成 WhiteNoise 清单。
- 外部依赖处理：数据库统一改 SQLite/内存；Redis、Kafka、SMTP、OAuth、S3、OTel 等改为禁用或桩实现（如 Falcon `asgilook` 使用 fakeredis）。
- 判定标准是“应用能启动且 HTTP 可调用通”，不保证完整业务逻辑或生产配置正确性。

## 独立运行

每个新增项目都提供 `run-local.sh`，从项目目录执行即可：

```bash
cd python-fastapi/full-stack-fastapi-template && ./run-local.sh   # 8101
cd python-flask/flask-boilerplate && ./run-local.sh              # 8102
cd python-django/lithium && ./run-local.sh                       # 8103
cd python-starlette/StarletteStarter && ./run-local.sh           # 8104
cd python-litestar/litestar-fullstack && ./run-local.sh          # 8105
cd python-quart/quart-blog && ./run-local.sh                     # 8106
cd python-bottle/bottle-vue-kickstart && ./run-local.sh          # 8107
cd go-gin/go-gin-example && ./run-local.sh                       # 8108
cd go-echo/golang-echo-boilerplate && ./run-local.sh             # 8109
cd go-nethttp/ardanlabs-service && ./run-local.sh                # 8110（鉴权接口另开 run-local-auth.sh）

# 原有静态快照中已复核的两个：
cd go-fiber/gofiber-boilerplate && go run app.go -port=:8112
cd go-chi/go-rest-template && HTTP_PORT=8113 ADMIN_PORT=0 go run ./cmd/api

# 2026-12-15 新增 8 个：
cd python-fastapi/FastAPI-boilerplate && ./run-local.sh          # 8114
cd python-fastapi/fastapi-nano && ./run-local.sh                 # 8115
cd python-flask/docker-flask-example && ./run-local.sh           # 8116
cd python-flask/flask-app-blueprint && ./run-local.sh            # 8117
cd python-django/django-locallibrary-tutorial && ./run-local.sh  # 8118
cd python-django/docker-django-example && ./run-local.sh         # 8119
cd python-falcon/look && ./run-local.sh                          # 8120（WSGI）
cd python-falcon/asgilook && ./run-local.sh                      # 8121（ASGI）
```

端口可通过 `PORT` 环境变量（Python）或对应启动参数/环境变量（Go）覆盖。

## 目录约定

- 每个分类目录包含一个 `README.md`，记录项目来源、依赖、入口与验证状态。
- 每个新增项目包含 `LOCAL-RUN.md`，记录相对上游的修改、启动命令、环境变量、真实 curl 输出和遗留问题。
- 源码以普通文件快照纳入，不包含上游 `.git`，也不是 Git submodule。
- 生成物（`.venv/`、`node_modules/`、SQLite 文件、运行时目录、本地 `.env`）由 [.gitignore](.gitignore) 排除。

## 使用边界

- 所有项目保留上游许可证；Django 样例 `wsvincent/lithium` 的许可证被 GitHub 识别为 `NOASSERTION`（MIT 风格自定义文本），`mdn/django-locallibrary-tutorial` 为 CC0-1.0，Falcon 示例沿用框架仓库 Apache-2.0（已复制 `LICENSE` 到项目目录），复用前需自行核实。
- 改造目标是本地可独立启动和调用，不是生产可用性背书。JWT 密钥、管理员密码、SQLite 配置等均为本地开发值。
- 上游自带测试大多未运行：依赖 Docker/testcontainers 的集成测试、需要真实 PostgreSQL/Redis/Kafka 的用例不在本轮范围。
- 未构建前端资源，因此部分页面样式或 Vue/React/Tailwind 交互不可用；后端 API 与模板路由正常。
- 生产部署前应恢复真实数据库、缓存、鉴权与可观测性配置，并替换所有本地开发凭据。
