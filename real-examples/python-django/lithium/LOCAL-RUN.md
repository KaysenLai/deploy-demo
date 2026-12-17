# lithium（原 djangox）本地启动记录

## 来源与选型

| 项 | 值 |
| --- | --- |
| 原始仓库 | <https://github.com/wsvincent/lithium>（仓库已由 `wsvincent/djangox` 改名迁移） |
| 仓库说明 | Django starter project with 🔋 |
| Stars | 2,463（2026-12-11 通过 `gh api` 查询快照） |
| License | 自定义 MIT 风格许可（GitHub API 识别为 `NOASSERTION`，`LICENSE` 正文为 MIT 条款 + 第三方组件声明） |
| 最近推送 | 2026-11-02 |
| 归档状态 | 未归档 |
| 克隆的提交 | `063b54bd740750d5a46e2ede6c207eb93bd6e667`（"Remove Docker"，2026-11-02） |
| 框架依赖证据 | `requirements.txt` / `pyproject.toml` 均锁定 `django==6.1.2`（`django ~=6.1.2`）、`django-allauth==65.21.1`、`django-debug-toolbar`、`crispy-bootstrap5`、`whitenoise` |
| Python 要求 | `requires-python = ">=3.12"` |

选型理由：原任务指定的 `wsvincent/djangox` 就是本仓库改名后的延续，仍是同类中星标最高、维护活跃度最好的单文件式 Django starter；默认 `DATABASES` 即 SQLite，`MAILERS` 使用 console backend，全站无需 Redis/Celery/OAuth 等外部服务，改造与启动成本最低。

## 原始工程形态

- 单 `settings.py` 项目布局：`django_project/`（settings / urls / wsgi / asgi）+ `accounts`（自定义用户模型 `accounts.CustomUser`）+ `pages`（首页、About 静态模板页）。
- 路由：`/`（pages 首页）、`/about/`、`/admin/`（Django Admin）、`/accounts/...`（django-allauth 登录、注册、密码重置）、`/__debug__/`（DEBUG 时挂载 debug_toolbar）。
- 数据库：SQLite（`db.sqlite3`），`SITE_ID = 1`，allauth 站点表在 `migrate` 时自动初始化。
- 静态资源：`whitenoise` + `ManifestStaticFilesStorage`，需要 `collectstatic` 生成 manifest，否则页面渲染时查不到哈希文件名。
- 邮件：`MAILERS` 指向 `console.EmailBackend`，注册验证/密码重置邮件直接打印到终端，无需 SMTP。

## 为本地运行所做的修改

只新增文件，未修改任何上游源码（`git diff` 为空的前提是不含生成物）：

| 文件 | 变更 | 原因 |
| --- | --- | --- |
| `run-local.sh` | 新增 | `uv venv --python 3.12 .venv` → 安装 `requirements.txt` → `manage.py migrate` → `manage.py collectstatic` → `runserver 0.0.0.0:8103 --noreload`，一条命令可复现启动 |

其它说明：

- 未创建 `.env`，也不需要任何环境变量：`SECRET_KEY`、`DEBUG=True`、`ALLOWED_HOSTS=["localhost","0.0.0.0","127.0.0.1"]` 都写死在 `django_project/settings.py`（上游本身是开发态 starter）。
- `db.sqlite3`、`staticfiles/`、`.venv/` 均已加入上游 `.gitignore`，不随源码提交。
- 上游本来没有 Dockerfile（最近一次提交就是 "Remove Docker"），未做任何容器化改动。

## 启动

```sh
cd real-examples/python-django/lithium
./run-local.sh            # 默认 0.0.0.0:8103，可用 PORT=xxxx ./run-local.sh 覆盖
```

首次执行会用 `uv` 拉取 CPython 3.12 虚拟环境并安装依赖，随后自动迁移、收集静态文件并启动开发服务器。不使用系统自带的 Python 3.9。

## 环境变量

无必填项。可选：

| 变量 | 默认 | 说明 |
| --- | --- | --- |
| `PORT` | `8103` | `run-local.sh` 监听端口 |
| `PYTHON_VERSION` | `3.12` | 传给 `uv venv --python` |

## 真实测试输出

测试环境：macOS arm64，CPython 3.12.13（uv 管理），`./run-local.sh` 后台启动，轮询 `GET /` 约 4 秒后就绪。

```
$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8103/
200 32438
$ curl -s http://127.0.0.1:8103/ | head -c 200
 <!DOCTYPE html>  <html lang="en">  <head>   <meta charset="utf-8">   <meta http-equiv="X-UA-Compatible" content="IE=edge,chrome=1">   <meta name="viewport" content="width=device-width,minimum-scale=1,

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8103/about/
200 32243

$ curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8103/admin/
302                     # 未登录跳转 /admin/login/?next=/admin/
$ curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8103/admin/login/
200
$ curl -s http://127.0.0.1:8103/admin/login/ | head -c 200
<!DOCTYPE html>  <html lang="en-us" dir="ltr"> <head> <title>Log in | Django site admin</title>  <meta name="color-scheme" content="light dark" /><lin

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8103/accounts/login/
200 33305
$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8103/accounts/signup/
200 33513

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8103/static/css/base.css
200 573

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8103/no-such-page
404 32911
$ curl -s http://127.0.0.1:8103/no-such-page | head -c 200
<!DOCTYPE html> <html lang="en"> <head>   <meta http-equiv="content-type" content="text/html; charset=utf-8">   <title>Page not found at /no-such-page</title>   <meta name="color-scheme" content="ligh

# 方法校验：DELETE /（Django 全局 CSRF 保护）
$ curl -s -o /dev/null -w '%{http_code}\n' -X DELETE http://127.0.0.1:8103/
403
```

启动日志片段：

```
Applying sites.0002_alter_domain_unique... OK
[11/Dec/2026 04:03:57] "GET / HTTP/1.1" 200 32440
```

验证结束后 `pkill -f "manage.py runserver 0.0.0.0:8103"`，`lsof -nP -iTCP:8103 -sTCP:LISTEN` 无输出，端口已释放。

## 遗留问题

- `SECRET_KEY`、`DEBUG=True`、`ALLOWED_HOSTS` 均为上游写死的开发态配置，不能直接用于生产。
- allauth 的注册/改密邮件走 console backend，仅在终端可见；如需真实发信需自行配置 SMTP。
- 页面渲染依赖 `collectstatic` 产出的 manifest（`STATIC_ROOT=staticfiles/`），跳过该步骤首页会因 `ManifestStaticFilesStorage` 报错。
- `requirements.txt` 按上游锁定 `django==6.1.2`，仅支持 Python ≥ 3.12；升级 Django 需同步检查 allauth、crispy、debug-toolbar 兼容性。
- 未验证写操作（注册、登录、密码重置）的完整业务链路，仅确认页面与路由可达；本次目标是"可启动且 HTTP 可调用通"。

## Mock 接口与去依赖说明

- 移除的 DB/外部依赖：`DATABASES` 改为 `django.db.backends.dummy`（不再创建/连接 `db.sqlite3`，已删除项目内 `db.sqlite3`）；`SESSION_ENGINE` 改为签名 Cookie、`MESSAGE_STORAGE` 改为 Cookie 存储，admin/allauth 登录页不再访问数据库；移除 `django-debug-toolbar` 的 app/middleware/URL 接入，并移除 `django.contrib.sites`（allauth/admin 登录页使用 RequestSite，不再查询 Site 表）；邮件使用 console backend（无 SMTP），未配置 OAuth/social provider 连接。`run-local.sh` 与 ESA overlay `esa.jsonc` 均移除 `migrate`，仅保留 `collectstatic`（WhiteNoise manifest 行为不变，静态文件在只读 `/code` 下由 WhiteNoise 从 `STATIC_ROOT=staticfiles/` 提供）。
- 新增公开 GET mock 接口（`django_project/mock_views.py`，路由注册在 `django_project/urls.py`，无需登录、不查数据库）：
  - `GET /mock/sync`：同步函数视图 `def mock_sync(request)` + `JsonResponse`，返回 `{"mock":"ok","mode":"sync","framework":"django","items":[...]}`。
  - `GET /mock/async`：Django 原生异步视图 `async def mock_async(request)`（`await asyncio.sleep(0)`）+ `JsonResponse`，返回 `{"mock":"ok","mode":"async","framework":"django","task":{"id":1,"status":"done"}}`。
  - `GET /mock/items/1`：路径参数路由 `/mock/items/<int:pk>`，同步函数视图 `def mock_item(request, pk)`，返回 `{"mock":"ok","mode":"sync","framework":"django","item":{"id":1,"name":"mock-item-1"}}`；未知 id（如 `/mock/items/9`）返回 404 JSON。
- 验证方式：本地 `./run-local.sh`（无需环境变量，仅可选 `PORT`）或 `.venv/bin/python manage.py collectstatic --noinput && .venv/bin/python manage.py runserver 0.0.0.0:8352`，然后 `curl /mock/sync`、`/mock/async`、`/mock/items/1`、`/`、`/admin/login/`、`/static/css/base.css`。运行时无需任何 DB/Redis/Celery/SMTP/OAuth 环境变量。
