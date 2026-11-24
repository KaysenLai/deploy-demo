# deploy-demo

Python / Go MVP 示例。Python 已提供配置驱动的 Framework 和 Functions 代码；部署产物必须由云效 Flow 从 GitHub 拉取源码后生成。代码准备完成不代表 ESA/EFC、Flow 或普通 FC 已通过运行验收。

## 示例与配置

每个 `examples` 子目录是独立应用，配置位于各自的 `esa.jsonc`。

| 示例 | 模式 | 入口 | 依赖清单 |
| --- | --- | --- | --- |
| `python-fastapi` | Framework，ASGI | `app:app` | `requirements.txt` |
| `python-flask` | Framework，WSGI | `app:app` | `requirements.txt` |
| `python-django` | Framework，ASGI | `project.asgi:application` | `requirements.txt` |
| `python-functions` | Functions，三个独立入口 | `backend/api/**/*.py` | `backend/requirements.txt` |
| `go-gin` / `go-echo` | 历史 Go HTTP 示例 | `main.go` | `go.mod` / `go.sum` |

Framework 配置示例：

```json
{
  "framework": "fastapi",
  "regionFunction": {
    "runtime": "python3.12",
    "root": ".",
    "entrypoint": "app:app"
  }
}
```

Functions 配置示例：

```json
{
  "framework": null,
  "regionFunction": {
    "runtime": "python3.12",
    "root": "./backend"
  }
}
```

`root` 相对配置目录；Functions 不配置 `entrypoint`，安装清单在 root 下，递归扫描 root/api。`framework: null` 是明确选择 Functions，不会被 FastAPI/Flask 依赖覆盖。没有 `mode`、`apiDirectory` 或第二套安装/构建配置。

MVP 支持上述字段及 `regionFunction.entry`、顶层 `installCommand`/`buildCommand`；其他未实现字段明确失败，不宣称完整平台 Schema 已支持。JSONC 由构建期固定版本的 JSON5 解析器读取，支持行/块注释、尾逗号，并拒绝重复键；示例自身使用标准 JSON 写法。

## HTTP 行为

Framework：
- `GET /healthz`：业务健康响应；适配器不占用此路径。
- `GET /hello`：`demo`、`build_id`、`greeting`、`instance_id`。
- `POST /echo`：回显 JSON 与方法、path、原始 query/URI、白名单请求头；非法 JSON 返回 400。
- FastAPI/Flask 的 `GET /stream`：三个 SSE 事件，间隔 0.2 秒，逐块返回。

Functions：

| 文件 | 导出 | 示例路径与行为 |
| --- | --- | --- |
| `backend/api/index.py` | ASGI `app` | `GET/POST /api`；`GET /api?stream=1` 输出三个 SSE 事件 |
| `backend/api/users/echo.py` | WSGI `application` | `GET/POST /api/users/echo` |
| `backend/api/hello.py` | `BaseHTTPRequestHandler` 子类 `handler` | `GET/POST /api/hello`；未实现方法保留标准 501 |

三入口回显 `entry`、`build_id`、`instance_id` 和请求信息；`_shared.py` 与 `__init__.py` 入包但不生成路由。正常 JSON 与流式响应带 `Cache-Control: no-store`，不回显授权/Cookie 等敏感头。handler 的 JSON 请求体上限为 1 MiB。

业务仅导出对象，服务器由启动适配器管理。Functions 不合并 dispatcher；同一代码包供三个独立函数使用，各进程仅导入其入口及依赖链。表中路径是目标 ESA 映射及样例业务路径，普通 FC 独立 URL 不代表 ESA 已实现统一 `/api` 路由。

Django 是无数据库、无 admin、无会话的最小 ASGI 应用，不自动迁移或 collectstatic。默认每实例生成签名密钥，仅适合无持久会话演示；生产使用时需配置 `DJANGO_SECRET_KEY` 并限制允许的 Host。

## 本地只读检查

无需安装业务依赖或生成部署 ZIP：

```bash
python3 -B ci/python-build.py python-fastapi --inspect
python3 -B ci/python-build.py python-flask --inspect
python3 -B ci/python-build.py python-django --inspect
python3 -B ci/python-build.py python-functions --inspect
```

只检查配置、静态入口和路径，不代表实际协议导入、HTTP 或 FC 验证成功。示例配置是标准 JSON；如使用注释，检查环境需要构建期解析依赖。

## Flow 云构建

在已批准的 Flow Linux Python 3.12 环境中，由 `DEMO` 选择一个示例：

```bash
bash ci/build-python.sh "$DEMO"
```

必须提供 Flow 的 `CI_COMMIT_SHA`、`PIPELINE_ID`、`BUILD_NUMBER`，且源码 SHA 与检出的提交一致。脚本默认安装 root/requirements.txt，一次准备业务及服务器依赖；Python 没有默认用户构建。自定义命令在应用配置目录执行，空字符串跳过对应用户步骤；自定义安装应将可迁移依赖写入脚本提供的绝对路径 `ESA_VENDOR_DIR`，平台服务器依赖仍会准备。

默认 uv/pyproject/Pipfile 安装工作流未实现，遇到这些输入会要求显式自定义安装，不误判为没有依赖。构建后按独立入口隔离导入，在干净临时目录解包，逐入口启动验证请求、响应与流式行为；任一失败不输出成功上传制品。不复制本地虚拟环境，不覆盖已有非空 dist 或同一构建目录。

```text
dist/
├── code.zip
├── build-info.txt
└── deployment.json

code.zip/
├── 应用源码（以 regionFunction.root 为根）
├── vendor/
├── build_id.txt
├── runtime.json
└── esa_runtime.py
```

`deployment.json` 记录 SHA、Flow 身份、Python/ABI/架构、ZIP 摘要、入口、协议、目标路由、启动参数和解包校验结果。每次构建的运行标识来自包内 `build_id.txt`；本地源码读取缺失时仅用于示例回退为 `BUILD_ID` 或 `local-dev`。

## 普通 FC 候选启动

候选为 `custom.debian12` 的 ZIP 部署，显式设置 `PORT=3000` 与 `customRuntimeConfig.port=3000`。[FC 官方说明](https://help.aliyun.com/document_detail/2513499.html)列出的默认 `/usr/bin/python3` 是 3.11.2，Python 3.12.4 位于 `/opt/python3.12`，另注明需要 `Python312` 公共层版本 1。部署前必须核实杭州公共层可用性、实际解释器、ABI 和系统库；清单只记录前置要求，不自动配置层或改变 runtime。

以 `/code` 为候选工作目录，使用显式的 Python 3.12 解释器路径，运行参数见部署清单，例如：

```bash
/opt/python3.12/bin/python3 -I -S -B /code/esa_runtime.py serve --entry framework
/opt/python3.12/bin/python3 -I -S -B /code/esa_runtime.py serve --entry api/index.py
/opt/python3.12/bin/python3 -I -S -B /code/esa_runtime.py serve --entry api/users/echo.py
/opt/python3.12/bin/python3 -I -S -B /code/esa_runtime.py serve --entry api/hello.py
```

各命令对应独立函数，不在同一个函数同时运行全部入口。适配器按固化协议调用 Uvicorn、Gunicorn 或 ThreadingHTTPServer；隔离宿主 site-packages/PYTHONPATH，加载包内 vendor，不在部署或冷启动阶段联网安装。

FC 账号/地域、解释器路径、CPU/ABI/系统库和合法 OSS 读取方式仍须核实；清单中的目标兼容性、OSS 回读与 FC 验证默认标记 false。FC 不直接读取 esa.jsonc，不提交 EFC conf.jsonc 或 ESA index.zip。本轮未提交/推送 Git、触发新 Flow 或部署 FC；这些共享状态操作需要另行授权。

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
