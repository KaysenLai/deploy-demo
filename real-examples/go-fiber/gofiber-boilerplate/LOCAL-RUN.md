# 本地运行与验证说明

## 来源与本地启动

本样例来源于开源项目 [gofiber/boilerplate](https://github.com/gofiber/boilerplate)（Fiber v3 应用），数据库已替换为内存 stub，可直接本地运行。

- 启动方式：在样例根目录执行 `go run app.go`（或 `go run .`），默认监听 `:3000`。
- 说明：首次运行需要本地 Go module cache 或联网拉取依赖。

## 本次直接修改/新增文件

| 文件 | 说明 |
| --- | --- |
| `handlers/handlers.go` | 新增 `Stream` 处理器，按 `chunks` / `delay_ms` 输出 SSE `data:` 事件 |
| `app.go` | 在静态通配路由 `/*` 之前注册 `app.Get("/stream", handlers.Stream)`；用 `//go:embed static/public/esa-static.txt` 提供 `/esa-static.txt`（Go 构建器只打包二进制，静态文件需嵌入或走 CDN） |
| `static/public/esa-static.txt` | 应用静态路由提供的静态文件内容（`gofiber-boilerplate static ok`），同时被 `//go:embed` 编入二进制 |
| `public/esa-static.txt` | ESA CDN 资产目录 `public` 下的静态文件内容 |
| `esa.jsonc` | ESA 部署配置（`framework: go`、`assets.directory: public`、`regionFunction.entrypoint: app.go`） |
| `LOCAL-RUN.md` | 本说明文档 |

## 验证命令

### 1. 流式接口

```bash
curl -N 'http://127.0.0.1:3000/stream?chunks=5&delay_ms=250'
```

应看到 5 条 `data:` 事件逐步输出（每条形如 `data: {"index":1,"total":5}`，事件间间隔约 250ms），总耗时约 `(5-1)*250 = 1000ms`。响应头包含 `Content-Type: text/event-stream`、`Cache-Control: no-cache`、`X-Accel-Buffering: no`。

参数规则：`chunks` 默认 5，范围 1..20；`delay_ms` 默认 250，范围 0..1000；非法值回退默认，越界值夹紧到边界（最后一个事件后不 sleep）。

### 2. 应用静态路由

```bash
curl http://127.0.0.1:3000/esa-static.txt
```

应返回一行 `gofiber-boilerplate static ok`。

### 3. ESA CDN 资产

`public/esa-static.txt` 会随构建产物打包到 `index.zip/assets/esa-static.txt`，部署到 ESA 后通过同一路径访问：

```bash
curl https://<your-esa-domain>/esa-static.txt
```

同样应返回一行 `gofiber-boilerplate static ok`。
