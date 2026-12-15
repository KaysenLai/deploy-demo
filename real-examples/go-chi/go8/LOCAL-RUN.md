# go8 本地运行

## 构建与启动

```bash
go build ./...
NEWAPI_HOST=0.0.0.0 NEWAPI_PORT=8313 go run ./cmd/go8/main.go
```

- 运行期只需端口环境变量 `NEWAPI_PORT`（默认 3080；实际前缀为 `NEWAPI_`，`NEWAPI_HOST` 默认 `0.0.0.0`）。不需要 Postgres/Redis/OTLP 环境变量。
- ESA overlay：`sim/real-overlays/go8`，entrypoint 为 `cmd/go8/main.go`。

## Mock 接口与去依赖说明

- 已移除外部依赖：server 启动时不再创建数据库（Postgres/sqlx/ent）、Redis、OTLP exporter 或对应连接（`internal/server/server.go` 精简，移除 `newOpenTelemetry/newRedis/NewDatabase/newEnt/Migrate`）；book/author/health/authentication 仓储全部改为内存实现（`sync.RWMutex`/`sync.Mutex`），author search/redis pass-through 共享内存 store；`third_party/memorystore` 提供内存 scs session store；`env.example` 与 `e2e/.env` 已清理 DB/Redis/OTLP 连接项并修正为 `NEWAPI_*` 键名；overlay `internal/utility/database/db.go` 同步为 no-op。
- 新增公开 GET 接口（顶层 router，见 `internal/server/mock.go`，不经鉴权中间件）：
  - `GET /mock/sync`：返回 `{"mock":"ok","mode":"sync","framework":"chi","items":[{"id":1,"name":"mock-item-1"},{"id":2,"name":"mock-item-2"},{"id":3,"name":"mock-item-3"}]}`
  - `GET /mock/async`：返回 `{"mock":"ok","mode":"async","framework":"chi","task":{"id":1,"status":"done"}}`。使用请求局部容量 1 的 channel + goroutine 计算结果后响应。
  - `GET /mock/items/{id}`：使用 `chi.URLParam`，`id=1` 返回 `{"mock":"ok","mode":"sync","framework":"chi","item":{"id":1,"name":"mock-item-1"}}`，其他返回 404。
- 原有 `/version`、`/api/health/readiness` 仍返回 200。
- 验证方式：上述启动后执行
  ```bash
  curl -i http://127.0.0.1:8313/mock/sync
  curl -i http://127.0.0.1:8313/mock/async
  curl -i http://127.0.0.1:8313/mock/items/1
  curl -i http://127.0.0.1:8313/version
  curl -i http://127.0.0.1:8313/api/health/readiness
  ```
  本地实测 `go build ./...` 通过；mock、`/version`、`/api/health/readiness` 均为 200，JSON 与预期一致，启动日志无 DB/Redis/OTLP 连接。
