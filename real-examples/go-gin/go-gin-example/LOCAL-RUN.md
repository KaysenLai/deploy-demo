# go-gin-example 本地启动记录

## 项目信息

| 项 | 值 |
| --- | --- |
| 原始仓库 | https://github.com/eddycjy/go-gin-example |
| 星标 | 7,198（2026-12-11 查询快照） |
| 许可证 | MIT（仓库内 `LICENSE`） |
| 最近推送 | 2026-03-13；未归档 |
| 采集方式 | `git clone --depth=1`，已删除 `.git`，保留 `LICENSE` / `README.md` / `README_ZH.md` |
| 上游依赖（`go.mod`） | `github.com/gin-gonic/gin v1.4.0`、`github.com/jinzhu/gorm`（2018-02 快照）、`gomodule/redigo`、`dgrijalva/jwt-go v3.1.0`、`astaxie/beego`（validation）、`swaggo/gin-swagger v1.2.0` |

## 选择理由

- Gin 生态中传播最广的示例工程之一（7k+ star、1.6k fork），完整覆盖 Gin 的路由分组、中间件（JWT）、参数绑定与表单校验、Swagger 文档、MySQL/Redis 组合，是识别 Gin 后端工程形态的典型样本。
- 自带 `docs/`（swag 生成）与 `/swagger/index.html` 路由，可直接验证文档路由。
- 数据库仅通过 GORM 单点打开，改造为 SQLite 的成本低；Redis 只在标签/文章列表缓存中使用，缺失时业务降级到直接读库，无需额外服务。

## 改造内容（相对上游的最小改动）

| 文件 | 改动 | 原因 |
| --- | --- | --- |
| `models/models.go` | 引入 `jinzhu/gorm/dialects/sqlite`；`Setup()` 增加 `Type == "sqlite3"` 分支，用 `gorm.Open("sqlite3", File)` 打开库；SQLite 分支执行 `AutoMigrate(&Tag{}, &Article{}, &Auth{})` 并按 `docs/sql/blog.sql` 预置 `test / test123` 账号 | 上游要求 MySQL + 手工建表；改为本地零依赖 SQLite 并自动建表 |
| `pkg/setting/setting.go` | `Database` 结构体新增 `File` 字段；`Setup()` 支持 `PORT` 环境变量覆盖 `[server] HttpPort` | SQLite 需要文件路径；方便指定 8108 端口而不改配置文件 |
| `conf/app.ini` | `[database]` 改为 `Type = sqlite3`、`File = runtime/blog.db`（MySQL 字段保留备选），其余保持上游默认 | 指向本地 SQLite |
| `go.mod` / `go.sum` | `go mod tidy` 后新增 `github.com/mattn/go-sqlite3 v1.11.0`（SQLite 驱动，CGO） | 编译需要；tidy 同时整理了旧依赖的 indirect 记录 |
| `run-local.sh` | 新增启动脚本：设置 `GOPROXY`、`PORT`，创建 `runtime/*` 目录，`go mod download` 后 `go run main.go` | 提供可复现的一键本地启动 |
| `vendor/`（删除） | 删除约 120MB 的 vendor 目录 | 该快照 `go.mod` 为 `go 1.13`，Go 默认走 module 模式，vendor 实际不参与构建；保留会让新增 sqlite 驱动无法生效 |

未改动：`main.go`、`routers/`、`middleware/jwt`、`service/`、`pkg/gredis`（Redis 保留但不强制依赖）、`docs/` 与 Dockerfile / Makefile（未使用）。

## 启动

```bash
cd real-examples/go-gin/go-gin-example
./run-local.sh            # 默认 0.0.0.0:8108
```

等价手工命令：

```bash
export GOPROXY=https://goproxy.cn,direct
export PORT=8108
mkdir -p runtime/export runtime/upload/images runtime/qrcode runtime/logs
go mod download
go run main.go
```

`run-local.sh` 实际使用的环境变量：

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `GOPROXY` | `https://goproxy.cn,direct` | 依赖下载代理 |
| `PORT` | `8108` | 覆盖 `conf/app.ini` 的 `[server] HttpPort`；服务监听所有网卡 |

其余配置（JWT Secret、分页大小、上传/导出路径、`[database]`、`[redis]`）来自 `conf/app.ini`，因此**必须在项目根目录启动**（配置按相对路径 `conf/app.ini` 读取）。数据库文件为 `runtime/blog.db`，首启自动建表并写入 `blog_auth` 的 `test / test123`。

## 实测输出

环境：macOS arm64、Go 1.27.3、`2026-12-11 12:07`。后台启动后轮询 `/swagger/index.html`，第 2 秒返回 200（`go run` 首次编译约 1–2 分钟，本次因模块已缓存，总耗时 < 10s）。

```
GET /swagger/index.html                       => 200 | <!DOCTYPE html><html lang="en">... <title>Swagger UI</title>
POST /auth (form username=test&password=test123) => 200 | {"code":200,"msg":"ok","data":{"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6...
GET /api/v1/tags?token=JWT                    => 200 | {"code":200,"msg":"ok","data":{"lists":[{"id":1,...,"name":"local","created_by":"tester","state":1}],"total":1}}
POST /api/v1/tags?token=JWT                   => 200 | {"code":200,"msg":"ok","data":null}
GET /api/v1/articles?tag_id=1&token=JWT       => 200 | {"code":200,"msg":"ok","data":{"lists":[{"id":1,...,"tag_id":1,"tag":{"id":1,...
GET /api/v1/articles/1?token=JWT              => 200 | {"code":200,"msg":"ok","data":{"id":1,...,"tag_id":1,...
GET /api/v1/tags (无 token)                    => 401 | {"code":400,"data":null,"msg":"请求参数错误"}
GET /api/v1/tags?token=bad                    => 401 | {"code":20001,"data":null,"msg":"Token鉴权失败"}
GET /not-exist                                => 404 | 404 page not found
GET /auth （方法不符）                          => 404 | 404 page not found
```

请求要点（与上游实现一致，非本轮改动）：

- `/auth` 使用 `form-urlencoded`（`username`、`password`），不是 JSON；账号为上游 `docs/sql/blog.sql` 中的 `test / test123`。
- JWT 通过 **query 参数 `?token=`** 传递（`middleware/jwt/jwt.go` 读 `c.Query("token")`），不读 `Authorization` 头。
- 新增文章必须带 `cover_image_url`（`AddArticleForm` 中 `Required`）。

验证后已停止进程，`lsof -nP -iTCP:8108 -sTCP:LISTEN` 无输出、`curl` 返回连接拒绝（000），端口已释放。

## 遗留问题

- 依赖停留在 2018–2019 年：`gin v1.4.0`、`jinzhu/gorm` 2018 快照、`dgrijalva/jwt-go v3.1.0`（该项目已停止维护，存在已知 CVE 线）。仅可作形态研究，不应作为生产起点。
- Redis 未启动时：`gredis.Exists` 失败返回 false，标签/文章查询直接回落数据库，功能可用但缓存路径未被执行；Redis 相关代码保留未删。
- `GET /auth` 等"路径存在但方法不符"的请求由 Gin 默认路由返回 404，而非 405（上游行为）。
- 上传图片、导出 Excel、生成二维码/海报依赖 `runtime/fonts` 字体与 `runtime/{upload,export,qrcode}` 目录，仅验证了目录创建与静态路由，未逐项调用。
- 使用了 CGO 的 `mattn/go-sqlite3`，交叉编译到无 CGO 环境需替换为纯 Go 驱动。

## 与上游的对应关系

- 完整上游代码：`main.go`、`routers/`、`middleware/`、`models/`、`service/`、`pkg/`、`docs/`、`conf/app.ini`。
- 本地新增：`run-local.sh`、本文件；运行期产物 `runtime/blog.db`、`runtime/logs/*` 已被 `.gitignore` 忽略。

## Mock 接口与去依赖说明

- **移除的 DB / 外部依赖**：`models` 不再引入 `jinzhu/gorm` 与 MySQL/SQLite 驱动，不再打开任何数据库连接、不再 AutoMigrate/seed，运行时文件 `runtime/blog.db` 已删除；`pkg/gredis` 改为进程内 `map + mutex + TTL` 缓存，不再连接 Redis；`pkg/setting` 与 `conf/app.ini`（含 overlay `sim/real-overlays/go-gin-example/conf/app.ini`）已移除 `[database]` 与 `[redis]` 配置段；`go.mod` 中历史 DB/Redis 依赖不再被任何源码导入。
- **内存替代实现**：`models/models.go`、`tag.go`、`article.go`、`auth.go` 用 `sync.RWMutex` + slice 实现原来的 Tag/Article/Auth 模型函数并预置 `local` 标签、示例文章与 `test / test123` 账号，保持 `/auth`、`/api/v1/tags`、`/api/v1/articles` 等接口语义；`pkg/gredis` 保留 `Set/Exists/Get/Delete/LikeDeletes` 签名供 service 缓存层使用。
- **新增公开 Mock 接口**（在 `routers/router.go` 直接通过 `r.GET` 注册到 Gin engine，不经过 `jwt.JWT()` 中间件，处理函数位于 `routers/mock.go`）：
  - `GET /mock/sync`：200，`application/json`，返回 `mock/mode=sync/framework=gin/items`（1~3 号 mock item）。
  - `GET /mock/async`：200，`application/json`，在 handler 中启动 Go goroutine 计算任务结果，经带缓冲 channel 返回后响应，`task={"id":1,"status":"done"}`；无共享可变状态，并发安全。
  - `GET /mock/items/:id`：200，`application/json`，使用 Gin 路径参数 `:id`，`/mock/items/1` 返回 `item={"id":1,"name":"mock-item-1"}`。
- **原有接口**：`/swagger/index.html` 200（含 Swagger UI）；`/api/v1/tags` 无 token 仍由 JWT 中间件返回 401；带有效 token（`POST /auth` 表单 `username=test&password=test123`）调用 `/api/v1/tags`、`/api/v1/articles` 改为返回内存 mock 数据（200）。
- **验证方式**：
  ```bash
  go build ./...
  PORT=8331 go run main.go &
  curl -s http://127.0.0.1:8331/mock/sync
  curl -s http://127.0.0.1:8331/mock/async
  curl -s http://127.0.0.1:8331/mock/items/1
  curl -s http://127.0.0.1:8331/swagger/index.html
  curl -s -o /dev/null -w '%{http_code}\n' 'http://127.0.0.1:8331/api/v1/tags'
  TOKEN=$(curl -s -X POST -d 'username=test&password=test123' http://127.0.0.1:8331/auth | sed -E 's/.*"token":"([^"]+)".*/\1/')
  curl -s "http://127.0.0.1:8331/api/v1/tags?token=$TOKEN"
  ```
- **运行期仅需**：`PORT`（可选，覆盖 `conf/app.ini` 的 `[server] HttpPort`）；无需任何 DB/Redis 环境变量。
