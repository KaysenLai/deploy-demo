# 本地运行与验证说明

## 模拟运行

```bash
# 监听端口可通过 SERVER_PORT 或 PORT 指定，默认 0.0.0.0:5000
PORT=8322 go run .
```

## Mock 接口与去依赖说明

- 移除的依赖：
  - PostgreSQL/MySQL 连接（删除 `platform/database/postgres.go`、`platform/database/mysql.go`），`platform/database/open_db_connection.go` 改为返回内存查询实现，`app/queries/*.go` 使用 `map + sync.RWMutex` 存储图书与用户数据。
  - Redis 连接：`platform/cache/redis.go` 改为进程内 `MemoryClient`（map 存储 refresh token）。
  - `.env.example` / `.env.test` 中 DB_* 与 REDIS_* 连接配置已删除；`pkg/utils/connection_url_builder.go` 仅保留 Fiber 监听地址构建。
  - JWT 密钥/过期时间未设置时使用本地默认值，无需任何连接类环境变量即可启动。
- Mock 接口（Fiber 路由，注册在 `pkg/routes/public_routes.go`，公开无需鉴权）：
  - `GET /mock/sync` → `{"mock":"ok","mode":"sync","framework":"fiber","items":[...3 条]}`（同步返回）
  - `GET /mock/async` → `{"mock":"ok","mode":"async","framework":"fiber","task":{"id":1,"status":"done"}}`（goroutine 计算结果后通过 channel 回传）
  - `GET /mock/items/:id` → `{"mock":"ok","mode":"sync","framework":"fiber","item":{"id":1,"name":"mock-item-1"}}`（Fiber 路由参数）
- 实现位置：`app/controllers/mock_controller.go`、`pkg/routes/public_routes.go`。
- 验证方式：`go build ./...` 通过后启动服务，`curl http://127.0.0.1:8322/mock/sync`、`/mock/async`、`/mock/items/1`。
