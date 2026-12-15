# go-base 本地运行

## 构建与启动

```bash
go build ./...
PORT=8310 AUTH_JWT_SECRET='local-dev-secret-key-not-for-production-0123456789abcdef' go run . serve
```

- 运行期只需 `PORT`（默认 3000）与 `AUTH_JWT_SECRET`（>=32 字节且非默认弱密钥）；服务监听 `0.0.0.0`，不需要任何数据库或 SMTP 环境变量。
- ESA overlay：`sim/real-overlays/go-base`，entrypoint 为 `main.go`。

## Mock 接口与去依赖说明

- 已移除外部依赖：PostgreSQL 连接（`database/postgres.go` 已删除，迁移执行为 no-op）、SMTP 邮件发送（改为 `MockMailer`）。所有仓储改为进程内内存实现（`database/memory.go`，使用 `sync.RWMutex` 保护），无需 `DB_DSN`/`SMTP_*` 等环境变量；`.env.example` 已清理连接串。
- 新增公开 GET 接口（注册在根 router，位于 JWT/鉴权中间件之外，见 `api/api.go`）：
  - `GET /mock/sync`：返回 `{"mock":"ok","mode":"sync","framework":"chi","items":[{"id":1,"name":"mock-item-1"},{"id":2,"name":"mock-item-2"},{"id":3,"name":"mock-item-3"}]}`
  - `GET /mock/async`：返回 `{"mock":"ok","mode":"async","framework":"chi","task":{"id":1,"status":"done"}}`。异步写法为请求内创建缓冲 channel（容量 1），由 goroutine 计算结果并发送，handler 接收后响应，无共享可变状态。
  - `GET /mock/items/{id}`：使用 `chi.URLParam` 读取路径参数，`id=1` 返回 `{"mock":"ok","mode":"sync","framework":"chi","item":{"id":1,"name":"mock-item-1"}}`，其他 id 返回 404 JSON。
- 验证方式：上述启动后执行
  ```bash
  curl -i http://127.0.0.1:8310/mock/sync
  curl -i http://127.0.0.1:8310/mock/async
  curl -i http://127.0.0.1:8310/mock/items/1
  curl -i http://127.0.0.1:8310/healthz
  ```
  本地实测 `go build ./...` 通过；四个接口均返回 200（`/mock/*` 为 `application/json`，JSON 字段与预期一致）。
