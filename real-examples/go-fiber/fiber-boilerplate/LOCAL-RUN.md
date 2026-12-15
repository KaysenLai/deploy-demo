# LOCAL-RUN

本地运行（无需数据库/Redis 等外部服务）：

```bash
go build ./...
FIBER_VIEWS=django APP_ADDR=:8322 go run .
curl http://127.0.0.1:8322/mock/sync
curl http://127.0.0.1:8322/mock/async
curl http://127.0.0.1:8322/mock/items/1
```

## Mock 接口与去依赖说明

- 去依赖：`database/database.go` 改为基于 `map + sync.RWMutex` 的内存 Store（角色、用户），`main.go` 不再执行任何数据库连接/迁移；`config/config.go` 移除 MySQL/Postgres/SQLServer 与 memcache/mysql/postgres/redis/sqlite3 会话存储配置，Session 固定使用 Fiber 内置内存存储；`.env.example`/`.env.full` 清理数据库与会话连接项；端口支持 `PORT`（回退）与 `APP_ADDR`，默认绑定 `0.0.0.0`；Web 登录/首页查找用户失败时安全降级，不再 `log.Fatal`。
- Mock 接口（无鉴权，注册在静态目录与 404 之前）：
  - `GET /mock/sync` → `{"mock":"ok","mode":"sync","framework":"fiber","items":[{"id":1,"name":"mock-item-1"},{"id":2,"name":"mock-item-2"},{"id":3,"name":"mock-item-3"}]}`
  - `GET /mock/async` → `{"mock":"ok","mode":"async","framework":"fiber","task":{"id":1,"status":"done"}}`（goroutine 计算并通过带缓冲 channel 回传结果）
  - `GET /mock/items/:id`（如 `/mock/items/1`）→ `{"mock":"ok","mode":"sync","framework":"fiber","item":{"id":1,"name":"mock-item-1"}}`
- 实现位置：`routes/mock.go`，在 `main.go` 中通过 `routes.RegisterMock(app.App)` 注册。
- 运行期环境变量：仅端口可选（`APP_ADDR` 或 `PORT`，默认 `:8080`）；视图引擎可用 `FIBER_VIEWS=django`；无需任何数据库/Redis 连接环境变量。
- 验证：`go build ./...` 通过；本地启动 8322 端口后 curl 三个 mock 接口均返回 200 application/json。
