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

脚本只允许在 Flow 托管 Linux 构建环境中执行，其他系统会直接失败。在仓库根目录执行：

```bash
export CI_COMMIT_SHA=<提交 SHA>
export PIPELINE_ID=<流水线 ID>
export BUILD_NUMBER=<运行编号>
bash ci/build-python.sh python-flask
```

脚本会安装依赖到 `vendor/`、生成 `build_id.txt`，打包后在临时目录解包启动，校验 `/healthz`、`/hello`、`/echo` 和 `Cache-Control: no-store`，最后输出：

```text
dist/code.zip
dist/build-info.txt
```

`code.zip` 根目录内容：

```text
app.py
vendor/
build_id.txt
```

启动命令（`python3 -m gunicorn --bind 0.0.0.0:3000 --workers 1 --access-logfile - app:app`）、工作目录 `/code` 和 `PYTHONPATH=vendor` 在部署入口配置，包内不包含 `conf.jsonc`。

## 接口

| 接口 | 说明 |
| --- | --- |
| `GET /healthz` | 返回 `{"status":"ok"}` |
| `GET /hello` | 返回 `demo`、`build_id`、`greeting` |
| `POST /echo` | 原样返回请求 JSON |
