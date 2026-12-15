# LOCAL-RUN

本地运行（无需数据库/外部服务）：

```bash
go build ./...
go run ./src        # 或 go build -o /tmp/go-fiber-boilerplate ./src && APP_PORT=8323 /tmp/go-fiber-boilerplate
curl http://127.0.0.1:8323/mock/sync
curl http://127.0.0.1:8323/mock/async
curl http://127.0.0.1:8323/mock/items/1
```

## Mock 接口与去依赖说明

- 去依赖：移除 GORM/Postgres 运行时依赖，`src/database/database.go` 改为基于 `map + sync.RWMutex` 的内存 Store（用户、Token）；`src/config/config.go` 移除 DB/SMTP 配置并默认监听 `0.0.0.0`，端口支持 `APP_PORT`/`PORT`/默认 3000；`src/service/email_service.go` 改为 no-op；`src/controller/auth_controller.go` 的 Google 登录/回调改为返回 501，不发外部请求。`.env.example`、`Makefile`、`docker-compose.yml`、`.github/workflows/build.yml` 中数据库连接串与外部服务配置已清理。
- Mock 接口（无鉴权）：
  - `GET /mock/sync` → `{"mock":"ok","mode":"sync","framework":"fiber","items":[{"id":1,"name":"mock-item-1"},{"id":2,"name":"mock-item-2"},{"id":3,"name":"mock-item-3"}]}`
  - `GET /mock/async` → `{"mock":"ok","mode":"async","framework":"fiber","task":{"id":1,"status":"done"}}`（goroutine 计算并通过带缓冲 channel 回传结果）
  - `GET /mock/items/:id`（如 `/mock/items/1`）→ `{"mock":"ok","mode":"sync","framework":"fiber","item":{"id":1,"name":"mock-item-1"}}`
- 实现位置：`src/router/mock_route.go`，在 `src/router/router.go` 的 `Routes` 中通过 `MockRoutes(app)` 注册，位于 `v1` 路由之外、不经过 JWT/API Key 中间件。
- 运行期环境变量：仅端口可选（`APP_PORT` 或 `PORT`，默认 3000）；JWT 密钥未设置时使用本地占位值；无需任何数据库/Redis/SMTP/OAuth 环境变量。
- 验证：`go build ./...` 通过；本地启动 8323 端口后 curl 三个 mock 接口均返回 200 application/json。
