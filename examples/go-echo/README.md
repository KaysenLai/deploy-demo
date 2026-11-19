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

在仓库根目录、Flow 托管 Linux 构建环境中执行：

```bash
export CI_COMMIT_SHA=<提交 SHA>
export PIPELINE_ID=<流水线 ID>
export BUILD_NUMBER=<运行编号>
export EFC_RUNTIME=<P0 确认的 EFC go runtime>
bash ci/build-go.sh go-echo
```

脚本以 `CGO_ENABLED=0 GOOS=linux GOARCH=${GOARCH:-amd64}` 交叉编译 `app`（计划确认目标架构后可改 `GOARCH`），生成 `build_id.txt` 与 `conf.jsonc`，打包后在临时目录解包启动，校验 `/healthz`、`/hello`、`/echo` 和 `Cache-Control: no-store`，最后输出：

```text
dist/go-echo-<build_id>.zip
dist/build-info.txt
```

包结构：

```text
go-echo-<build_id>.zip
└── fc/
    ├── code.zip     # app + build_id.txt
    └── conf.jsonc   # runtime / entrypoint ["./app"] / port 3000
```

注意：解包启动校验只在 Linux 上执行，macOS 等环境会跳过运行校验，仅产出 ZIP。

## 接口

| 接口 | 说明 |
| --- | --- |
| `GET /healthz` | 返回 `{"status":"ok"}` |
| `GET /hello` | 返回 `demo`、`build_id`、`greeting` |
| `POST /echo` | 返回 `{"received": <请求 JSON>}` |
