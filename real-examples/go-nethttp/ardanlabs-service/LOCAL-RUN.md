# ardanlabs/service 本地运行说明（SQLite 改造）

## 项目信息

| 项 | 值 |
| --- | --- |
| 原始仓库 | <https://github.com/ardanlabs/service> |
| 定位 | "Ultimate Software Design with Kubernetes" 配套的生产级 Go 服务 starter kit（Sales 服务 + Auth 服务 + 管理 CLI） |
| Stars | 4,144（`gh api` 于 2026-12-11 查询） |
| Forks | 723 |
| License | Apache-2.0（仓库内 `LICENSE`） |
| 最近推送 | 2026-11-16T16:45:35Z，未归档 |
| 快照 HEAD | `1bb579cbba7d380ec1e92395da31e9f651f270f7`（`upgrading go`，2026-11-16） |
| 检出方式 | `git clone --depth=1`，删除 `.git`，并删除 `vendor/`（见下文） |
| Go | `go.mod` 要求 1.27.0，本机 1.27.3（darwin/arm64） |

## 选择理由

- HTTP 层是 **纯标准库 `net/http`**：`foundation/web/web.go` 的 `NewApp` 用 `http.NewServeMux()` 建路由（`app.HandlerFunc(version, "/path", ...)` 注册），`App` 直接实现 `http.Handler`；未使用 Gin/Echo/Chi/Fiber，也没有第三方 router。
- 主流且有代表性：4.1k stars、持续维护（2026-11 仍在推送）、Apache-2.0，是 Go 社区流传最广的 net/http 分层服务模板之一（domain / business / app / foundation 四层 + 中间件 + JWT + 事务 + OTel）。
- 具备可裁剪的数据库缝隙：`sqldb.Open` 集中创建连接，各 domain 的 store 实现 `Storer` 接口，`productbus/stores` 甚至自带 `productsqlite` 参考实现与 `dialect.SQLite` 分页方言，改造为 SQLite 的改动面可控。
- 缺点是重（pgx、OPA、OTel、gRPC、goth），因此本次只做"能独立启动 + HTTP 可调通"的最小改造，不裁剪依赖。

## 架构与入口速览

```
api/services/sales/      Sales 服务入口（main.go，默认 :3000，debug :3010）
api/services/auth/       Auth 服务入口（签发 JWT，默认 :6000，gRPC :6001）
api/services/metrics/    指标采集服务
api/tooling/admin/       管理 CLI（migrate / seed / migrate-seed / useradd / users ...）
app/                     HTTP 层：domain handlers、路由注册、middleware、API 测试
business/                业务层：domain（user/product/home/audit/vproduct）、store、迁移 SQL
foundation/              logger / web（net/http 框架）/ keystore / otel
```

## 改造清单

| 文件 | 改动 | 原因 |
| --- | --- | --- |
| `go.mod` / `go.sum` | 新增 `modernc.org/sqlite v1.64.0`（纯 Go，无 cgo） | 本机不装 Postgres、不用 Docker |
| `vendor/` | 删除（约 48 MB） | 新增依赖后 vendor 与 go.mod 不一致，`go run` 会拒绝构建；删除后由 `go mod download` 拉取 |
| `business/sdk/sqldb/sqldb.go` | `Open` 识别 SQLite DSN（`.db` / `sqlite:` / `file:`）并改用 sqlite 驱动；`sqlx.BindDriver` + 单连接池；新增 `IsSQLite`；把 SQLite 的 UNIQUE/PRIMARY KEY/no such table 映射为既有 `ErrDBDuplicatedEntry` / `ErrUndefinedTable` | 一处切换驱动，业务层无感 |
| `business/sdk/migrate/migrate.go` | 新增 SQLite 分支：按语句逐条执行内嵌脚本（Postgres 仍走 darwin） | darwin 迁移器只带 postgres 方言 |
| `business/sdk/migrate/sql/migrate_sqlite.sql`（新增） | SQLite 版 schema：`roles` TEXT（Postgres 为 TEXT[]）、`cost` REAL、`audit.data` TEXT、`CREATE VIEW IF NOT EXISTS view_products` | 去掉 Postgres 专有类型，列名与业务代码保持一致 |
| `business/sdk/migrate/sql/seed_sqlite.sql`（新增） | `INSERT OR IGNORE` 两条种子用户（admin/user@example.com，密码均为 `gophers`，bcrypt 哈希沿用上游 seed） | 让 auth 服务可签发真实 JWT |
| `business/domain/userbus/stores/userdb/userdb.go`、`homebus/stores/homedb`、`auditbus/stores/auditdb`、`vproductbus/stores/vproductdb` | 分页 `OFFSET :offset ROWS FETCH NEXT :rows_per_page ROWS ONLY` → `LIMIT :rows_per_page OFFSET :offset`；`count(1)` → `count(1) AS count` | SQLite 不支持 FETCH NEXT；SQLite 返回的列名是 `count(1)`，sqlx 无法映射到 `db:"count"` |
| `business/domain/productbus/stores/productsqlite`、`productpg` | 仅 `count(1) AS count` | 同上 |
| `api/services/sales/main.go` | product store 按 `sqldb.IsSQLite(db)` 在 `productpg` / `productsqlite` 之间选择（其余 domain 复用同一套 store） | 复用上游已提供的 SQLite 实现 |
| `.gitignore` | 追加 `data/` | 本地 SQLite 文件不入库 |
| `run-local.sh` / `run-local-auth.sh`（新增） | 一键下载依赖、迁移+种子、启动服务 | 免 Docker Compose |

未改动：路由、middleware、JWT、OPA 授权规则、OTel 初始化、logger、admin CLI 逻辑。

## 启动

```bash
cd real-examples/go-nethttp/ardanlabs-service
./run-local.sh          # 依赖下载 + migrate-seed + 启动 Sales API
```

脚本做的事（等价命令）：

```bash
export GOPROXY=https://goproxy.cn,direct
export SALES_DB_HOST=$PWD/data/service.db
export SALES_WEB_API_HOST=0.0.0.0:8110
export SALES_WEB_DEBUG_HOST=0.0.0.0:8111
go mod download
go run ./api/tooling/admin migrate-seed
go run ./api/services/sales
```

需要调用带鉴权的 `/v1/*` 业务接口时，另开终端启动 auth 服务（共享同一个 SQLite 文件）：

```bash
./run-local-auth.sh     # 监听 0.0.0.0:6000，签发 JWT
```

### 环境变量

| 变量 | 默认值（脚本内） | 说明 |
| --- | --- | --- |
| `GOPROXY` | `https://goproxy.cn,direct` | 模块代理 |
| `SALES_DB_HOST` | `$PWD/data/service.db` | 以 `.db` 结尾即启用 SQLite；指向普通主机名则仍走 Postgres |
| `SALES_WEB_API_HOST` | `0.0.0.0:8110` | API 监听地址 |
| `SALES_WEB_DEBUG_HOST` | `0.0.0.0:8111` | debug 服务（`/debug/pprof/`、`/debug/vars`、`/debug/pprof/cmdline` 等） |
| `SALES_AUTH_HOST` | `http://127.0.0.1:6000` | Auth 服务地址（鉴权中间件调用） |
| `SALES_TEMPO_HOST` | `localhost:4317` | OTLP 地址；不存在也不影响启动 |
| `SALES_TEMPO_PROBABILITY` | `0` | 置 0 表示不采样，避免向不存在的 Tempo 导出 |
| `AUTH_DB_HOST` / `AUTH_WEB_API_HOST` / `AUTH_WEB_DEBUG_HOST` | `$PWD/data/service.db` / `0.0.0.0:6000` / `0.0.0.0:6010` | auth 服务同名配置（前缀为 `AUTH`） |

## 真实测试记录

环境：macOS arm64、Go 1.27.3，服务用 `./run-local.sh` 后台启动，5 秒内就绪（轮询 `GET /v1/liveness`，上限 90s）。Auth 服务用 `./run-local-auth.sh` 启动，3 秒就绪。

```text
$ curl -s -o /dev/null -w 'HTTP %{http_code}' http://127.0.0.1:8110/v1/liveness
HTTP 200
$ curl -s http://127.0.0.1:8110/v1/liveness
{"status":"up","build":"develop","host":"U-KNYG3W1H-1907.local","GOMAXPROCS":15}

$ curl -s -o /dev/null -w 'HTTP %{http_code} %{content_type}' http://127.0.0.1:8110/
HTTP 200 text/html; charset=utf-8
<!DOCTYPE html><html lang="en"><head><meta charset="utf-8" />...（内嵌 static/index.html）

$ curl -s -o /dev/null -w 'HTTP %{http_code}' http://127.0.0.1:8110/v1/readiness
HTTP 204        # 数据库 ping 通过（SQLite）

$ curl -s -o /dev/null -w 'HTTP %{http_code}' http://127.0.0.1:8111/debug/pprof/
HTTP 200 text/html; charset=utf-8
<html><head><title>/debug/pprof/</title>...

$ curl -s -o /dev/null -w 'HTTP %{http_code}' http://127.0.0.1:8110/v1/does-not-exist
HTTP 404
404 page not found

$ curl -s -o /dev/null -w 'HTTP %{http_code}' -X POST http://127.0.0.1:8110/v1/liveness
HTTP 405
Method Not Allowed

$ curl -s -o /dev/null -w 'HTTP %{http_code}' http://127.0.0.1:8110/v1/products
HTTP 401
{"code":"unauthenticated","message":"expected authorization header format: Bearer \u003ctoken\u003e"}
```

上游自带的测试 RSA 私钥未纳入本快照：`zarf/keys/*.pem` 已移出，源码内 `auth_test.go` / `apitest/keystore.go` 的硬编码私钥也替换为占位字符串。`run-local-auth.sh` 首次运行会在 `zarf/keys/local-dev.pem` 生成仅本地使用的密钥（文件名即 JWT kid），该文件已被根 `.gitignore` 忽略；上游那些依赖硬编码私钥的单元测试不在本地验证范围内。

带 JWT 的业务链路（`GET http://127.0.0.1:6000/v1/auth/token/local-dev`，Basic `admin@example.com:gophers` / `user@example.com:gophers`）：

```text
GET  /v1/products   (admin)  -> HTTP 200 {"items":[],"total":0,"page":1,"rowsPerPage":10}
POST /v1/products   (user)   -> HTTP 200 {"id":"af2e8732-0da6-4425-b7f4-411ef409ac1e","userID":"45b5fbd3-...","name":"Gopher Mug","cost":19.99,"quantity":3,...}
GET  /v1/products   (admin)  -> HTTP 200 {"items":[{"id":"af2e8732-...","name":"Gopher Mug",...}],"total":1,...}
GET  /v1/users      (admin)  -> HTTP 200 {"items":[{"id":"45b5fbd3-...","name":"User Gopher","email":"user@example.com","roles":["USER"],"enabled":true,...}],...}
```

验证后逐个端口停止进程并复查：

```bash
for p in 8110 8111 6000 6010; do lsof -ti tcp:$p | xargs -r kill; done
for p in 8110 8111 6000 6010; do lsof -ti tcp:$p >/dev/null || echo "$p free"; done
```

实测输出 `8110 free`、`8111 free`、`6000 free`、`6010 free`，无残留进程。

## 遗留问题

- **Auth 服务需要单独启动**：`/v1/products`、`/v1/users` 等路由依赖 auth 服务的 `/v1/auth/authenticate`，只跑 `run-local.sh` 时这些路由返回 401（提示连接 127.0.0.1:6000 失败），属设计而非故障。
- **OTel/Tempo 未接**：`SALES_TEMPO_HOST` 指向不存在的 `localhost:4317`；采样概率置 0 后不会尝试导出。需要链路追踪时自行部署 Tempo。
- **SQLite 单连接**：为规避写锁，连接池固定为 1，仅供本地验证，不适合压测。
- **未裁剪依赖**：OPA、gRPC、goth、pgx 仍在 go.mod 中（`go build` 会编译 pgx/OPA 路径），因此首次下载/编译较慢；也意味着 Postgres 模式仍然可用。
- **`department` 返回 `"NULL"` 字符串**：上游 `name.Null.String()` 对未设置值的既有行为，与 SQLite 无关。
- 未运行上游 `make test`（需要 Docker/Postgres 的集成测试被跳过）；已验证的仅是"进程启动 + HTTP 路由可调通 + SQLite 读写"。
- 迁移脚本为一次性重放（`CREATE TABLE IF NOT EXISTS` + `INSERT OR IGNORE`），没有版本表，不适合作为生产迁移方案。

## Mock 接口与去依赖说明

- **移除的 DB / 外部依赖**：启动时不再调用 `sqldb.Open`，不再连接 SQLite/Postgres；移除 OAuth/auth 服务（`SALES_AUTH_HOST`）调用、Tempo/OTel exporter（不再调用 `otel.InitTracing`，改用 noop tracer）；不再需要执行 `migrate-seed`，活动 SQLite 文件 `data/service.db` 与配套 `run-local-auth.sh` 已删除。
- **内存替代实现**：`business/sdk/memstore` 提供 user/product/home/audit/vproduct 五个 `Storer` 的内存实现（种子含 `admin@example.com`、`user@example.com` 与一个 `Gopher Mug` 商品）；`app/sdk/authclient/mock` 提供始终认证为 admin 且全部放行的 mock `Authenticator`；`app/domain/checkapp` 在 DB 为 nil 时 readiness 直接返回 204，`app/domain/tranapp` 在 DB 为 nil 时跳过事务中间件。
- **新增公开 Mock 接口**（通过 `foundation/web` 新增的 `ServeMuxHandleFunc` 直接用原生 `http.ServeMux` 与 Go 1.22 方法模式注册，不经过鉴权中间件，实现在 `app/domain/mockapp/route.go`）：
  - `GET /mock/sync`：200，`application/json`，返回 `mock/mode=sync/framework=nethttp/items`（1~3 号 mock item）。
  - `GET /mock/async`：200，`application/json`，在 handler 内启动 Go goroutine 计算任务结果，通过带缓冲 channel 回传后响应，返回 `mock/mode=async/framework=nethttp/task={"id":1,"status":"done"}`；不共享可变状态，并发安全。
  - `GET /mock/items/{id}`：200，`application/json`，使用 ServeMux 路径参数 `r.PathValue("id")` 解析，`/mock/items/1` 返回 `item={"id":1,"name":"mock-item-1"}`。
- **原有接口**：`/v1/liveness` 200（含 `up`）、`/` 200 保持不变；`/v1/products` 无需连接外部服务，经 mock 鉴权后返回内存中的商品数据（200）。
- **验证方式**：
  ```bash
  go build ./...
  SALES_WEB_API_HOST=0.0.0.0:8330 SALES_WEB_DEBUG_HOST=0.0.0.0:0 go run ./api/services/sales &
  curl -s http://127.0.0.1:8330/mock/sync
  curl -s http://127.0.0.1:8330/mock/async
  curl -s http://127.0.0.1:8330/mock/items/1
  curl -s http://127.0.0.1:8330/v1/liveness
  curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8330/v1/products
  ```
- **运行期仅需**：`SALES_WEB_API_HOST`（可选，默认 `0.0.0.0:3000`）、`SALES_WEB_DEBUG_HOST`（可选）；所有 DB/Auth/Tempo 连接类环境变量均可忽略。
