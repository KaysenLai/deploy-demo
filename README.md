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
