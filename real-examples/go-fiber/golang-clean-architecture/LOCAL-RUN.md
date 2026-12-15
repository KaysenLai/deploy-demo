# LOCAL-RUN

本地运行（无需数据库/Kafka 等外部服务）：

```bash
go build ./...
PORT=8324 go run ./cmd/web
curl http://127.0.0.1:8324/mock/sync
curl http://127.0.0.1:8324/mock/async
curl http://127.0.0.1:8324/mock/items/1
```

## Mock 接口与去依赖说明

- 去依赖：`internal/config/gorm.go` 不再连接 MySQL，直接返回 nil（无外部连接），`internal/config/kafka.go` 在未配置 `kafka.bootstrap.servers` 时不再创建 producer/consumer；`config.json` 移除 `database` 配置与 Kafka 地址（仅保留 `producer.enabled=false` 等非连接项）；`internal/config/viper.go` 缺少 `config.json` 不再 panic，提供内存默认值（`app.name`、`web.port=3000`、`log.level=6`），支持 `WEB_PORT` 与 `PORT` 覆盖；Guest/Auth 用例均增加 nil DB 防护，不会因 DB 为空 panic，业务接口在无 DB 时返回 503/401。
- Mock 接口（无鉴权，注册在 `SetupGuestRoute` 中，位于 `AuthMiddleware` 之前）：
  - `GET /mock/sync` → `{"mock":"ok","mode":"sync","framework":"fiber","items":[{"id":1,"name":"mock-item-1"},{"id":2,"name":"mock-item-2"},{"id":3,"name":"mock-item-3"}]}`
  - `GET /mock/async` → `{"mock":"ok","mode":"async","framework":"fiber","task":{"id":1,"status":"done"}}`（goroutine 计算并通过带缓冲 channel 回传结果）
  - `GET /mock/items/:id`（如 `/mock/items/1`）→ `{"mock":"ok","mode":"sync","framework":"fiber","item":{"id":1,"name":"mock-item-1"}}`
- 实现位置：`internal/delivery/http/route/mock_route.go`，在 `internal/delivery/http/route/route.go` 的 `SetupGuestRoute` 中通过 `c.setupMockRoute()` 注册。
- 运行期环境变量：仅端口可选（`WEB_PORT` 或 `PORT`，默认 3000，监听 `0.0.0.0`）；无需任何数据库/Kafka 环境变量。
- 验证：`go build ./...` 通过；本地启动 8324 端口后 curl 三个 mock 接口均返回 200 application/json。
