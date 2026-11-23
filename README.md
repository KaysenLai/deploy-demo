# deploy-demo

ESA Python / Go MVP 的最小部署 Demo。每个 Demo 是单进程 HTTP 服务，监听 `0.0.0.0:3000`，只依赖框架原生能力。

## 目录

```text
examples/
├── python-fastapi/    # app.py + requirements.txt
├── python-flask/      # app.py + requirements.txt
├── go-gin/            # main.go + go.mod + go.sum
└── go-echo/           # main.go + go.mod + go.sum
ci/
├── build-python.sh    # 在云效 Flow 中安装依赖、打包并做解包启动校验
└── build-go.sh        # 在云效 Flow 中编译、打包并做解包启动校验
```

## 接口

| 接口 | 行为 |
| --- | --- |
| `GET /healthz` | 返回 200 |
| `GET /hello` | 返回 `demo`、`build_id`、`greeting` |
| `POST /echo` | 返回收到的 JSON |

所有响应带 `Cache-Control: no-store`。`build_id` 读取运行目录下由构建脚本写入的 `build_id.txt`，本地手动运行时回退到环境变量 `BUILD_ID` 或 `local-dev`。

## 本地运行

```bash
# FastAPI
cd examples/python-fastapi && pip install -r requirements.txt
python -m uvicorn app:app --host 0.0.0.0 --port 3000

# Flask
cd examples/python-flask && pip install -r requirements.txt
python -m gunicorn --bind 0.0.0.0:3000 --workers 1 --access-logfile - app:app

# Gin / Echo
cd examples/go-gin && go run .
cd examples/go-echo && go run .
```

## 云端构建

脚本只允许在 Flow 托管 Linux 构建环境执行，非 Linux 直接失败。在仓库根目录运行：

```bash
bash ci/build-python.sh python-fastapi   # 或 python-flask
bash ci/build-go.sh go-gin               # 或 go-echo
```

环境变量：

| 变量 | 说明 |
| --- | --- |
| `CI_COMMIT_SHA` / `PIPELINE_ID` / `BUILD_NUMBER` | 由 Flow 提供，缺失即失败 |
| `GOARCH` | 可选，Go 目标架构，默认 `amd64` |

产物位于 `dist/`：

```text
dist/
├── code.zip
└── build-info.txt
```

`code.zip` 根目录内容：

```text
Python: app.py + vendor/ + build_id.txt
Go:     app + build_id.txt
```

包内不含 `conf.jsonc`；runtime、启动命令、工作目录 `/code`、`PYTHONPATH=vendor` 和端口 3000 在部署入口配置。

## Go MVP

| 示例 | 配置 | 入口与部署单元 |
| --- | --- | --- |
| `go-framework` | `framework: "go"`，`regionFunction.runtime: "go"` | net/http 完整应用，一个 ZIP、一个函数 |
| `go-functions` | `framework: null`，`regionFunction.runtime: "go"` | 三个非 main 包 handler，各一个 wrapper、ZIP 和函数 |
| `go-gin` | Go Framework | 首轮通过后复用 Framework 函数验证 |
| `go-echo` | Go Framework | 历史示例，保留可构建性，不代表 FC 实测 |

每个示例自己的 esa.jsonc 是唯一应用配置；Go 版本来自 root 下的 go.mod，不写成 `runtime: "go1.22"`。Framework 读取 PORT，本地缺省为 3000；Functions 由 wrapper 监听，业务不启动服务器。

```jsonc
{
  "framework": "go",
  "regionFunction": {
    "runtime": "go",
    "root": ".",
    "startTimeout": 30
  }
}
```

Functions 把 framework 改为 null；扫描 root/api，`api/index.go` → `/api`、`api/hello.go` → `/api/hello`、`api/users/echo.go` → `/api/users/echo`。Index、Handler、Echo 均为合法导出名，不要求全部命名 Handler。共享模块使用 internal/shared，不生成入口。逐入口隔离暂存模块，编译依赖不包含其他入口，避免同包初始化串联。

```bash
python3 -B ci/go-build.py go-framework --inspect
python3 -B ci/go-build.py go-functions --inspect
python3 -B ci/go-build.py go-framework --verify-local
python3 -B ci/go-build.py go-functions --verify-local
```

inspect 仅检查配置与文件映射，不宣称类型检查完成。verify-local 在临时目录使用本机 Go 编译并验证 HTTP，不写 build/dist、不生成部署 ZIP；本机工具链验证不能替代 Flow Linux 目标构建。

Flow 使用 Go 1.22.12、Python 3.12，并安装 ci/go-requirements.txt 固定版本/摘要的 JSONC 解析依赖后执行 `bash ci/build-go.sh "$DEMO"`。默认安装 go mod download；有 vendor/modules.txt 时跳过联网安装并使用 vendor。顶层命令在配置目录执行，空字符串跳过用户步骤，Functions wrapper 编译始终执行。自定义 Framework buildCommand 应输出到提供的绝对路径 ESA_OUTPUT_FILE，或声明 regionFunction.outputBinary；缺失/歧义产物阻断构建。

MVP 配置支持 root、Framework entry/outputBinary/startTimeout、includeFiles/excludeFiles 的字面、*、** 模式，不支持 brace/字符组 glob 或完整平台 Schema。includeFiles 优先于 excludeFiles，但不能补回秘密文件；不支持跨目录符号链接。构建不会为未实现能力静默兜底。

代码包只含 app、build_id.txt、runtime.json 与必要运行资源。Framework 输出 code.zip；Functions 输出三个 entry-<入口摘要>.zip。deployment.json 对应每个入口的代码包、摘要、目标路由、handler、编译依赖、架构和解包 HTTP/流式结果。只有全部入口验证成功才写入上传 dist，非空 dist 和已存在构建目录会拒绝覆盖。

net/http 和 Gin 提供 /healthz、/hello、/echo、/stream；Functions 在各自示例路径提供 GET/POST，/api?stream=1 输出 SSE。请求体上限 1 MiB，非法 JSON 返回 400，不支持方法返回 405；只回显安全请求头，带 no-store。初始化身份、共享模块身份、计数器与非敏感 MVP_REVISION 支持独立性/回滚验证。

普通 FC 使用各包 `/code/app`，显式 PORT=3000 与 customRuntimeConfig.port=3000。候选 custom.debian12、CPU 架构、合法 OSS 回读、鉴权入口及 project=python-go-mvp 标签必须实际核实；清单 fc_verified=false 不等于部署成功。独立 FC 地址验证不代表 ESA 已实现统一 /api 路由。
