# go-echo

Echo Demo，单二进制服务，监听 `0.0.0.0:3000`。

## 文件

- `main.go`：入口，启动时读取可执行文件同目录 `build_id.txt`（缺失时读环境变量 `BUILD_ID`，再回退 `local-dev`）
- `go.mod` / `go.sum`：echo v4.12.0 及固定传递依赖

## 本地运行

```bash
go run .
```

构建后再运行：

```bash
go build -o app .
./app
```

## 云端构建

脚本只允许在 Flow 托管 Linux 构建环境中执行，其他系统会直接失败。在仓库根目录执行：

```bash
export CI_COMMIT_SHA=<提交 SHA>
export PIPELINE_ID=<流水线 ID>
export BUILD_NUMBER=<运行编号>
bash ci/build-go.sh go-echo
```

脚本以 `CGO_ENABLED=0 GOOS=linux GOARCH=${GOARCH:-amd64}` 交叉编译 `app`（计划确认目标架构后可改 `GOARCH`），生成 `build_id.txt`，打包后在临时目录解包启动，校验 `/healthz`、`/hello`、`/echo` 和 `Cache-Control: no-store`，最后输出：

```text
dist/code.zip
dist/build-info.txt
```

`code.zip` 根目录内容：

```text
app
build_id.txt
```

启动命令（`./app`）、工作目录 `/code` 和端口 3000 在部署入口配置，包内不包含 `conf.jsonc`。

## 接口

| 接口 | 说明 |
| --- | --- |
| `GET /healthz` | 返回 `{"status":"ok"}` |
| `GET /hello` | 返回 `demo`、`build_id`、`greeting` |
| `POST /echo` | 返回 `{"received": <请求 JSON>}` |
