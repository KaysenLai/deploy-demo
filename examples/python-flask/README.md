# python-flask

Python Framework 示例，业务只导出 WSGI `app`，由适配器管理 Gunicorn 服务器。

## 配置与文件

- `esa.jsonc`：`framework: "flask"`，`runtime: "python3.12"`，`root: "."`，`entrypoint: "app:app"`。
- `app.py`：业务路由、请求回显、初始化标识与有限 SSE。
- `requirements.txt`：固定 Flask / Gunicorn 版本。

## 接口

| 接口 | 行为 |
| --- | --- |
| `GET /healthz` | `status: ok` |
| `GET /hello` | `demo`、`build_id`、`greeting`、`instance_id` |
| `POST /echo` | 回显 JSON、方法、path、原始 query/URI 与白名单头；非法 JSON 返回 400 |
| `GET /stream` | 三个 SSE 事件，间隔 0.2 秒，逐块返回 |

响应带 `Cache-Control: no-store`。WSGI 请求保留服务器提供的 RAW_URI；不回显授权/Cookie 等敏感头。运行标识读取源码根下的 `build_id.txt`，缺失时仅作本地示例回退。

## 检查与云构建

在仓库根执行只读检查：

```bash
python3 -B ci/python-build.py python-flask --inspect
```

获准的 Flow Linux Python 3.12 环境使用：

```bash
bash ci/build-python.sh python-flask
```

构建读取配置、准备依赖与启动适配器，输出 `code.zip`、`build-info.txt`、`deployment.json`，并执行干净解包和 HTTP/SSE 校验。包内包含 `vendor/`、`runtime.json`、`esa_runtime.py`；普通 FC 使用清单中的独立启动参数，显式保持 PORT 与 FC 端口一致。

当前仅代码与配置准备，不代表新版本已云构建或 FC 部署成功。运行环境核验、制品与操作边界见[仓库说明](../../README.md)。
