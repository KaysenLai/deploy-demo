# python-flask

Flask Demo，单进程 WSGI 服务，由 gunicorn 在 `0.0.0.0:3000` 启动。

## 文件

- `app.py`：应用入口，启动时读取同目录 `build_id.txt`（缺失时读环境变量 `BUILD_ID`，再回退 `local-dev`）
- `requirements.txt`：flask 3.1.3、gunicorn 23.0.0

## 本地运行

```bash
pip install -r requirements.txt
python -m gunicorn --bind 0.0.0.0:3000 --workers 1 --access-logfile - app:app
```

`--access-logfile -` 把访问日志输出到 stdout，便于在平台日志里看到每次请求。

或指定构建标识：

```bash
BUILD_ID=dev-1 python -m gunicorn --bind 0.0.0.0:3000 --workers 1 --access-logfile - app:app
```

## 云端构建

在仓库根目录、Flow 托管 Linux 构建环境中执行：

```bash
export CI_COMMIT_SHA=<提交 SHA>
export PIPELINE_ID=<流水线 ID>
export BUILD_NUMBER=<运行编号>
export EFC_RUNTIME=<P0 确认的 EFC python runtime>
bash ci/build-python.sh python-flask
```

可选：`EFC_SPEC`（默认 `1C2G`）、`EFC_PYTHON_ENTRY`（默认 `python3`）。

脚本会安装依赖到 `vendor/`、生成 `build_id.txt` 与 `conf.jsonc`，打包后在临时目录解包启动，校验 `/healthz`、`/hello`、`/echo` 和 `Cache-Control: no-store`，最后输出：

```text
dist/python-flask-<build_id>.zip
dist/build-info.txt
```

包结构：

```text
python-flask-<build_id>.zip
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
