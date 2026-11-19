# python-fastapi

FastAPI Demo，单进程 ASGI 服务，监听 `0.0.0.0:3000`。

## 文件

- `app.py`：应用入口，启动时读取同目录 `build_id.txt`（缺失时读环境变量 `BUILD_ID`，再回退 `local-dev`）
- `requirements.txt`：fastapi 0.128.8、uvicorn 0.39.0

## 本地运行

```bash
pip install -r requirements.txt
python -m uvicorn app:app --host 0.0.0.0 --port 3000
```

或指定构建标识：

```bash
BUILD_ID=dev-1 python -m uvicorn app:app --host 0.0.0.0 --port 3000
```

## 云端构建

在仓库根目录、Flow 托管 Linux 构建环境中执行：

```bash
export CI_COMMIT_SHA=<提交 SHA>
export PIPELINE_ID=<流水线 ID>
export BUILD_NUMBER=<运行编号>
export EFC_RUNTIME=<P0 确认的 EFC python runtime>
bash ci/build-python.sh python-fastapi
```

可选：`EFC_SPEC`（默认 `1C2G`）、`EFC_PYTHON_ENTRY`（默认 `python3`）。

脚本会安装依赖到 `vendor/`、生成 `build_id.txt` 与 `conf.jsonc`，打包后在临时目录解包启动，校验 `/healthz`、`/hello`、`/echo` 和 `Cache-Control: no-store`，最后输出：

```text
dist/python-fastapi-<build_id>.zip
dist/build-info.txt
```

包结构：

```text
python-fastapi-<build_id>.zip
└── fc/
    ├── code.zip     # app.py + vendor/ + build_id.txt
    └── conf.jsonc   # runtime / entrypoint / port 3000
```

部署时解压到 `/code`，以 `PYTHONPATH=vendor` 启动。

## 接口

| 接口 | 说明 |
| --- | --- |
| `GET /healthz` | 返回 `{"status":"ok"}` |
| `GET /hello` | 返回 `demo`、`build_id`、`greeting` |
| `POST /echo` | 原样返回请求 JSON |
