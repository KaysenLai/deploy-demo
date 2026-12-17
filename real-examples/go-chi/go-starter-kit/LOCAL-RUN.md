# go-starter-kit 本地运行

## 构建与启动

```bash
go build ./...
APP_PORT=:8312 go run ./cmd/main.go   # 也可使用 PORT=8312 兜底
```

- 运行期只需端口环境变量 `APP_PORT`（优先）或 `PORT`（默认 `:8080`）；服务监听所有网卡（`::`/`0.0.0.0`）。不需要任何 MySQL DSN 环境变量。
- ESA overlay：`sim/real-overlays/go-starter-kit`，entrypoint 为 `cmd/main.go`，`includeFiles` 保留 `config/**`。

## Mock 接口与去依赖说明

- 已移除外部依赖：`cmd/main.go` 不再导入 MySQL driver/sqlx 或调用 `sqlx.Connect`；`internal/user/repository.go` 改为内存仓储（种子用户 + `sync.RWMutex`），保留原有 `NewRepository` 签名；`config/local.yaml`、`config/test.yaml`、`sample.env` 已移除数据库连接配置；`cmd/entrypoint.sh` 不再执行 migrate/seed；overlay 同步更新。
- 新增公开 GET 接口（根 router，见 `cmd/server/route.go`）：
  - `GET /mock/sync`：返回 `{"mock":"ok","mode":"sync","framework":"chi","items":[{"id":1,"name":"mock-item-1"},{"id":2,"name":"mock-item-2"},{"id":3,"name":"mock-item-3"}]}`
  - `GET /mock/async`：返回 `{"mock":"ok","mode":"async","framework":"chi","task":{"id":1,"status":"done"}}`。使用 goroutine + 容量 1 的请求局部 channel 计算并回传结果。
  - `GET /mock/items/{id}`：使用 `chi.URLParam`，`id=1` 返回 `{"mock":"ok","mode":"sync","framework":"chi","item":{"id":1,"name":"mock-item-1"}}`，其他返回 404。
- 原有 `/` 与 `/health` 仍返回 200。
- 验证方式：上述启动后执行
  ```bash
  curl -i http://127.0.0.1:8312/mock/sync
  curl -i http://127.0.0.1:8312/mock/async
  curl -i http://127.0.0.1:8312/mock/items/1
  curl -i http://127.0.0.1:8312/health
  ```
  本地实测 `go build ./...` 通过；mock 接口与 `/`、`/health` 均为 200，JSON 与预期一致。
