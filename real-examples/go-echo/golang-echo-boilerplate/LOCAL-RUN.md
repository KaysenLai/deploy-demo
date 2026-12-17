# golang-echo-boilerplate 本地启动记录

## 项目信息

| 项 | 值 |
| --- | --- |
| 原始仓库 | https://github.com/nix-united/golang-echo-boilerplate |
| 星标 | 337（2026-12-11 查询快照） |
| 许可证 | MIT（仓库内 `LICENSE`） |
| 最近推送 | 2026-08-03；未归档 |
| 采集方式 | `git clone --depth=1`，已删除 `.git`，保留 `LICENSE` / `README.md` |
| 上游依赖（`go.mod`） | `github.com/labstack/echo/v4 v4.13.4`、`echo-jwt/v4 v4.4.0`、`gorm.io/gorm v1.31.1` + `gorm.io/driver/mysql`、`pressly/goose/v3`、`swaggo/echo-swagger`、`coreos/go-oidc/v3`（Google OIDC） |

## 选择理由

- 生产型 Echo API 骨架：分层结构清晰（handlers → services → repositories → models），自带注册 / 登录 / JWT 刷新 / posts CRUD / 参数校验 / Swagger / goose 迁移 / 环境变量配置，比官方示例更能代表 Echo 后端工程形态。
- 迁移、ORM、鉴权都集中在小文件里，把 MySQL 换成 SQLite 的改动面可控；对比同类候选（`dzungtran/echo-rest-api` 依赖 PostgreSQL + Firebase + OPA，`emarifer/go-echo-templ-htmx` 是 HTMX 全栈页面应用），本项目的 REST 形态与本样例集其他框架更可比。
- 仓库自带 GitHub Actions 与 Makefile 工具链，便于观察工程化约定。

## 改造内容（相对上游的最小改动）

| 文件 | 改动 | 原因 |
| --- | --- | --- |
| `internal/db/connection.go` | 增加 SQLite 分支：`DB_DRIVER=sqlite` 时用 `gorm.io/driver/sqlite` 打开 `DB_NAME` 指定的文件，并 `AutoMigrate(User, Post, OAuthProviders)`；MySQL 分支保持不变 | 上游只支持 MySQL；goose 迁移脚本 `migrations/*.sql` 是 MySQL 专用 DDL，本地改用 AutoMigrate 建表 |
| `internal/db/mysql.go` | 新增（把 `mysql.Open` 收拢成一个函数） | 让 SQLite 路径不直接依赖 MySQL 驱动符号，便于裁剪与阅读 |
| `internal/services/oauth/service.go` | `idTokenVerifier` 字段类型由 `*oidc.IDTokenVerifier` 改为本包定义的 `Verifier` 接口 | 允许注入桩实现，替换启动期对 Google OIDC 发现文档的联网请求 |
| `internal/services/oauth/disabled.go` | 新增 `DisabledVerifier`（`Verify` 直接返回 `ErrOAuthDisabled`） | 未配置 `OPEN_ID_CLIENT_ID` 时禁用 `/google-oauth`，不访问外网 |
| `cmd/service/main.go` | 仅当 `OPEN_ID_CLIENT_ID` 非空时才 `oidc.NewProvider("https://accounts.google.com")`，否则注入 `DisabledVerifier` | 上游启动时必须联网拉取 OIDC 发现文档，离线环境无法启动 |
| `internal/server/routes/routes.go` | 设置 `engine.HTTPErrorHandler`，先用 `errors.As` 还原 `*echo.HTTPError` 再交给 `DefaultHTTPErrorHandler` | 上游 `requestLogger` / `requestDebugger` 中间件用 `fmt.Errorf` 包装错误，Echo 默认 handler 只做类型断言，导致 401/404 被渲染成 500（实测复现） |
| `docs/docs.go` | 新增手写最小 Swagger 2.0 spec（`InfoInstanceName: "swagger"`，`paths` 为空） | 上游 `.gitignore` 忽略 `docs/`，仓库内没有该包却 `import` 了它，原样无法编译；用 `swag init` 生成需额外 CLI 且产出大文件，故提供最小替身 |
| `.gitignore` | 删除 `docs` 规则、新增 `runtime/` | 否则本地 `docs/docs.go` 与 SQLite 文件无法入库 |
| `go.mod` / `go.sum` | 新增 `gorm.io/driver/sqlite v1.6.0`；删除 `tool (...)` 段（golangci-lint / goose / mockgen），`go mod tidy` 后清理了 600+ 行 lint 工具链 indirect 依赖 | 本地只需构建运行；保留 lint 工具会让 `go mod download` 拉取数十个体积很大的无关模块 |
| `run-local.sh` | 新增启动脚本：设置 env、创建 `runtime/`、`go mod download` 后 `go run ./cmd/service` | 可复现一键启动 |

未改动：`internal/{config,models,repositories,requests,responses,services,server/handlers,server/middleware,slogx}`、`migrations/`（保留 MySQL 版脚本作参考）、`tests/`、Dockerfile / Compose。

## 启动

```bash
cd real-examples/go-echo/golang-echo-boilerplate
./run-local.sh            # 默认 0.0.0.0:8109
```

等价手工命令：

```bash
export GOPROXY=https://goproxy.cn,direct
export HOST=0.0.0.0 PORT=8109
export DB_DRIVER=sqlite DB_NAME=runtime/echo.db
export ACCESS_SECRET=local-access-secret REFRESH_SECRET=local-refresh-secret
export OPEN_ID_CLIENT_ID="" LOG_LEVEL=INFO
go mod download
go run ./cmd/service
```

`run-local.sh` 使用的环境变量（全部有默认值，无需 `.env`）：

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `GOPROXY` | `https://goproxy.cn,direct` | 依赖下载代理 |
| `HOST` / `PORT` | `0.0.0.0` / `8109` | 监听地址，同时写入 Swagger info.host |
| `DB_DRIVER` | `sqlite` | `sqlite`/`sqlite3` 走 SQLite，其余按 MySQL 处理 |
| `DB_NAME` | `runtime/echo.db` | SQLite 文件路径（MySQL 下为库名） |
| `ACCESS_SECRET` / `REFRESH_SECRET` | `local-access-secret` / `local-refresh-secret` | 仅供本地联调的 JWT 密钥，不可用于任何共享环境 |
| `OPEN_ID_CLIENT_ID` | 空 | 为空时禁用 Google OIDC，`/google-oauth` 返回 400 |
| `LOG_LEVEL` | `INFO` | `DEBUG` 会输出请求体/响应体，含敏感信息，慎用 |

## 实测输出

环境：macOS arm64、Go 1.27.3、`2026-12-11 12:07`。后台启动后轮询 `/health`，第 2–3 秒返回 200。

```
GET /health                                   => 200 | （空响应体）
GET /swagger/index.html                       => 200 | <!DOCTYPE html><html lang="en">... <title>Swagger UI</title>
GET /swagger/doc.json                         => 200 | {"swagger":"2.0","info":{...},"host":"0.0.0.0:8109","basePath":"/","paths":{}}
POST /register                                => 201 | {"message":"User successfully created"}
POST /login                                   => 200 | {"accessToken":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...","refreshToken":"..."}
POST /posts  (Bearer JWT)                     => 201 | {"message":"Post successfully created"}
GET  /posts  (Bearer JWT)                     => 200 | [{"title":"hello","content":"echo sqlite","username":"","id":1}]
GET  /posts  (无 JWT)                          => 401 | {"message":"missing or malformed jwt"}
GET  /posts/999 (Bearer JWT)                  => 404 | {"message":"Not Found"}
```

`GET /posts` 的 `username` 为空是上游行为：`PostRepository.GetPosts` 没有 `Preload("User")`，与本次改造无关。

验证后已停止进程，`lsof -nP -iTCP:8109 -sTCP:LISTEN` 无输出、`curl` 返回连接拒绝（000），端口已释放。

## 遗留问题

- **未匹配路由的 401**：Echo 的 `Group(prefix, middleware)` 会为带中间件的分组注册 `/*` 兜底路由，因此未登录访问不存在路径或错误方法时返回 401（JWT 校验失败），而不是 404/405；携带有效 JWT 才是 404。属上游路由组织方式，未改动。
- **Swagger 文档为空**：`docs/docs.go` 是手写桩，`paths` 为空，UI 能打开但无接口列表。要完整文档需执行 `swag init -g cmd/service/main.go -o docs`。
- **goose 迁移未执行**：`migrations/20250509100326_init.sql` 为 MySQL DDL，SQLite 下改用 GORM `AutoMigrate`；两者 schema 存在差异（如 MySQL 的 `ON UPDATE CURRENT_TIMESTAMP`、外键级联）。
- **Google OAuth 禁用**：`/google-oauth` 路由存在但恒返回 400；需要真实 OIDC 时设置 `OPEN_ID_CLIENT_ID` 并保证可访问 `accounts.google.com`。
- **测试与 lint**：`tests/integration` 依赖 testcontainers + Docker，未运行；`go.mod` 移除了 `tool` 段，`make lint`（`go tool golangci-lint`）已不可用，如需 lint 请自行 `go install`。
- 上游 CI 使用 MySQL 8 + Docker Compose，本样例未走该路径（已禁用 Docker）。

## 与上游的对应关系

- 完整上游代码：`cmd/`、`internal/`、`migrations/`、`tests/`、`deploy/`、`Dockerfile`、`Makefile`、`compose.yml`。
- 本地新增：`run-local.sh`、`docs/docs.go`、`internal/db/mysql.go`、`internal/services/oauth/disabled.go`、本文件；运行期产物 `runtime/echo.db` 已被 `.gitignore` 忽略。

## Mock 接口与去依赖说明

- **移除的 DB / 外部依赖**：`cmd/service/main.go` 不再导入 `internal/db`，启动与关闭流程不再调用 `db.NewGormDB`、`AutoMigrate` 或关闭数据库连接；运行期 SQLite 文件 `runtime/echo.db` 已删除。`internal/repositories` 的 User/Post 仓储改为 `sync.RWMutex + map` 内存实现，`NewUserRepository` / `NewPostRepository` 不再接收 GORM 连接。OIDC 初始化分支已删除，始终注入 `oauth.DisabledVerifier{}`，即使配置了 `OPEN_ID_CLIENT_ID` 也不会请求 `accounts.google.com` 发现文档；`Config` 不再包含 `DB` / `OAuth` 字段，不再解析 `DB_*` 与 `OPEN_ID_CLIENT_ID`。`run-local.sh`、`.env.dist`、`.env.testing` 中的 DB 连接串与 `EXPOSE_DB_PORT` 已清理。`internal/db/` 与 `migrations/` 仅作为上游/集成测试参考保留，运行入口不再引用。
- **内存替代实现**：`internal/repositories/user_repository.go` 支持 Create/GetByID/GetUserByEmail/CreateUserAndOAuthProvider；`internal/repositories/post_reposititory.go` 支持 Create/GetPosts/GetPost/Update/Delete；注册/登录/刷新、文章 CRUD 均基于内存用户与文章数据（无预置用户，先 `POST /register` 再 `POST /login`）。
- **新增公开 Mock 接口**（在 `internal/server/routes/routes.go` 以 Echo 原生 `engine.GET` 直接注册到 engine，未挂载 jwt 中间件，处理函数位于 `internal/server/handlers/mock_handler.go`）：
  - `GET /mock/sync`：200，`application/json`，返回 `mock/mode=sync/framework=echo/items`（1~3 号 mock item）。
  - `GET /mock/async`：200，`application/json`，在 handler 内启动 Go goroutine 计算任务结果，通过带缓冲 channel 回传后响应，`task={"id":1,"status":"done"}`；不共享可变状态，并发安全。
  - `GET /mock/items/:id`：200，`application/json`，使用 Echo 路径参数 `:id`，`/mock/items/1` 返回 `item={"id":1,"name":"mock-item-1"}`。
- **原有接口**：`/health` 200、`/swagger/index.html` 200 保持不变；`/posts` 无 token 仍由 JWT 中间件返回 401；`/google-oauth` 恒返回 400（OAuth 禁用，无外网请求）。
- **验证方式**：
  ```bash
  go build ./...
  HOST=0.0.0.0 PORT=8332 ACCESS_SECRET=dev REFRESH_SECRET=dev go run ./cmd/service &
  curl -s http://127.0.0.1:8332/mock/sync
  curl -s http://127.0.0.1:8332/mock/async
  curl -s http://127.0.0.1:8332/mock/items/1
  curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8332/health
  curl -s http://127.0.0.1:8332/swagger/index.html
  curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8332/posts
  curl -s -X POST -H 'Content-Type: application/json' -d '{"email":"demo@example.com","name":"demo","password":"password123"}' http://127.0.0.1:8332/register
  curl -s -X POST -H 'Content-Type: application/json' -d '{"email":"demo@example.com","password":"password123"}' http://127.0.0.1:8332/login
  ```
- **运行期仅需**：`PORT`（默认监听 `:port`，绑定所有网卡），可选 `HOST`（仅用于 Swagger host 展示）、`ACCESS_SECRET` / `REFRESH_SECRET`、`LOG_LEVEL`；无需 `DB_*`、`OPEN_ID_CLIENT_ID` 等连接类环境变量。
