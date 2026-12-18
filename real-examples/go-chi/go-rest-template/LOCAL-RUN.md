# go-rest-template 本地运行

## 构建与启动

```bash
go build ./...
PORT=8311 ADMIN_PORT=0 go run ./cmd/api
```

- 按 Vercel 规范优先读取 `PORT`（平台注入），未设置时回退 `HTTP_PORT`（默认 8080，监听 `0.0.0.0`）；`ADMIN_PORT=0` 可关闭 admin 服务（默认 9090）。不需要 `DATABASE_URL`、`SQLITE_PATH`、`DATABASE_AUTO_MIGRATE` 或 OTel 环境变量。
- ESA overlay：`sim/real-overlays/go-rest-template`，entrypoint 为 `cmd/api/main.go`。

## Mock 接口与去依赖说明

- 已移除外部依赖：不再调用 `database.Open/Migrate`，users、tasks、refresh token 仓储全部改为进程内内存实现（`sync.RWMutex`/`sync.Mutex` 保护），并删除遗留 `data/app.db*` 运行时文件；tracing 改为 no-op，不再创建 OTLP exporter；config 默认 `SQLITE_PATH=:memory:`、`DATABASE_AUTO_MIGRATE=false`，并同步重新生成 `configs/env.example` 与 `docs/reference/configuration.md`。
- 新增公开 GET 接口（顶层 router，见 `internal/app/routes.go`，不在 `/api/v1` 鉴权范围）：
  - `GET /mock/sync`：返回 `{"mock":"ok","mode":"sync","framework":"chi","items":[{"id":1,"name":"mock-item-1"},{"id":2,"name":"mock-item-2"},{"id":3,"name":"mock-item-3"}]}`
  - `GET /mock/async`：返回 `{"mock":"ok","mode":"async","framework":"chi","task":{"id":1,"status":"done"}}`。使用请求局部容量 1 的 channel + goroutine 计算结果后响应，避免共享状态竞态。
  - `GET /mock/items/{id}`：使用 `chi.URLParam` + `strconv.Atoi`，`id=1` 返回 `{"mock":"ok","mode":"sync","framework":"chi","item":{"id":1,"name":"mock-item-1"}}`，其他返回 404。
- 现有接口保持：`/docs` 返回 200，`/no-such` 返回 404，`/health/live` 与 `/health/ready` 返回 200（ready 不再 ping 数据库）。
- 验证方式：上述启动后执行
  ```bash
  for p in /mock/sync /mock/async /mock/items/1 /docs /no-such /health/ready; do
    curl -sS -o /dev/null -w "$p %{http_code} %{content_type}\n" "http://127.0.0.1:8311$p"
  done
  ```
  本地实测 `go build ./...` 通过；`/mock/*`、`/docs`、`/health/ready` 均为 200，`/no-such` 为 404，mock JSON 与预期一致。
