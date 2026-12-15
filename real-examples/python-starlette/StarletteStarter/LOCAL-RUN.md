# StarletteStarter 本地启动记录

## 选型说明

Starlette 官方定位是 "ASGI framework/toolkit"，生态里**没有**像 `djangox` / `cookiecutter-django` 那样形成共识的主流 boilerplate。核查过程（2026-12-11，`gh api` / `gh search repos`）：

| 候选 | Stars | 状态 | 结论 |
| --- | ---: | --- | --- |
| `Kludex/starlette`（原 `encode/starlette`，官方仓库） | 12,916 | BSD-3-Clause，活跃 | 仓库内只有框架本体与 `docs/`、`tests/`，**没有可直接运行的示例应用**，不满足"应用可启动"的样例需求 |
| `jordaneremieff/starlette-boilerplate` | — | 已 404（仓库删除或改名） | 不可用 |
| `nessshon/aiogram-starlette-template` | 36 | MIT | 实为 Telegram Bot 模板，需要 bot token，与 Web 应用场景不符 |
| `hethon/ptb-starlette-starter` | 6 | MIT | 同样是 Python Telegram Bot 模板 |
| `sinisaos/starlette-starter` | 4 | MIT，2023-04 停更 | Tortoise ORM + 单文件 `app.py`，功能过薄且代码较旧 |
| `alex-oleshkevich/starlette-template` | 1 | BSD-3 | 极简骨架，代表性不足 |
| **`jockerz/StarletteStarter`** | **6** | **MIT，2026-06 仍在更新** | **最终选用**：唯一结构完整、仍在维护的 Starlette Web 应用模板 |

因此本组样本选择 `jockerz/StarletteStarter`，并在下表中如实标注其体量（星标很低）。选择它的依据是工程完整度与可运行性，而不是星标：

| 项 | 值 |
| --- | --- |
| 原始仓库 | <https://github.com/jockerz/StarletteStarter> |
| Stars | 6（2026-12-11 快照；星标很低，仅为可用模板中的较优者） |
| License | MIT |
| 最近推送 | 2026-06-08 |
| 归档状态 | 未归档 |
| 克隆的提交 | `03ed536317b298f81fc13c949e11265f03a198d7`（"update github workflow"，2026-06-08） |
| 框架依赖证据 | `requirements/apps.txt` 显式列出 `starlette`（并用 `uvicorn` 运行 `main:application`），`apps/extensions/application.py` 中 `Starlette(debug=..., middleware=..., routes=..., lifespan=...)` 直接实例化 Starlette 应用 |
| 默认数据库 | `.env.example` 默认 `DATABASE_URL=sqlite+aiosqlite:///./sqlite.db`，无需外部数据库 |

## 原始工程形态

- 入口 `main.py` → `apps.extensions.application.create_application()`，组装 middleware、路由、SQLAdmin、Starlette-Login、OAuth2、secure headers。
- 分层：`apps/apps/{account,oauth2,main,template,errors}`（视图 + CRUD）、`apps/core/*`（configs / routes / middlewares / error_handlers / admin）、`apps/extensions/*`（db、login、mail、oauth2、saq、admin、template）。
- 数据层：SQLAlchemy 2.x async + `async_scoped_session`，`alembic.ini` 存在但 `alembic/versions/` 为空（且被 `.gitignore` 忽略），所以新检出**没有迁移历史**。
- 认证与业务：本地账号注册/登录/激活/找回密码（`passlib` + `starlette-wtf` CSRF + `Starlette-Login` session）、GitHub/Google OAuth2（未配置 client id 时不注册）、SQLAdmin 后台 `/admin`、i18n（`starlette-babel` + `locales/`）、后台任务（arq/saq + Redis，可选）。
- 依赖外部服务的部分：Redis（任务队列）、SMTP（发信）、OAuth2（第三方登录），均按需使用，未配置时不影响 Web 路由启动。

## 为本地运行所做的修改

| 文件 | 变更 | 原因 |
| --- | --- | --- |
| `run-local.sh` | 新增 | 一键：`uv venv --python 3.12 .venv` → 安装 `requirements/apps.txt` + `aiosqlite/bcrypt/httpx` → 建目录 → 生成 `.env` → 建表 → `uvicorn main:application --host 0.0.0.0:8104` |
| `scripts/init_db.py` | 新增 | 上游只有 `alembic.ini`、没有 revision，直接 `Base.metadata.create_all` 建 SQLite 表（`account_user`、`account_activation`、`account_reset`、`account_email_update`、`oauth2_account`、`oauth2_token`、模板演示表） |
| `.env.local.example` | 新增 | 可直接复制的本地环境样例：SQLite、`ENV=dev`、演示用 `SECRET_KEY`、`ADMIN_*`；Redis/SMTP/OAuth 开关全部留空（即禁用），不含任何真实凭据 |
| `.gitignore` | 追加 `.venv/` | 上游只忽略 `venv/`，避免 3.12 虚拟环境被误提交 |
| 运行期补充依赖 | `aiosqlite`、`bcrypt`、`httpx` | `requirements/apps.txt` 未声明：`aiosqlite` 是 SQLite 驱动；`bcrypt` 被 `apps/core/base/db.py` 的 `passlib.hash.bcrypt` 使用；`httpx` 是 authlib 1.9 的 httpx 集成所需（缺失时启动即 `ModuleNotFoundError`） |

未改动任何上游 Python 源码；未配置 Redis/SMTP/OAuth，相关代码只在访问对应功能时才被调用。

## 启动

```sh
cd real-examples/python-starlette/StarletteStarter
./run-local.sh            # 默认 0.0.0.0:8104，可用 PORT=xxxx ./run-local.sh 覆盖
```

启动时会输出 `Admin created`（首次按 `ADMIN_*` 创建一个后台账号）和 `Application startup complete.`。等价手动命令：

```sh
uv venv --python 3.12 .venv
uv pip install --python .venv/bin/python -r requirements/apps.txt aiosqlite bcrypt httpx
mkdir -p files/logs files/pids media/account
cp .env.local.example .env
.venv/bin/python scripts/init_db.py
.venv/bin/python -m uvicorn main:application --host 0.0.0.0 --port 8104
```

## 环境变量

`run-local.sh` 在缺失时自动从 `.env.local.example` 生成 `.env`：

| 变量 | 本地取值 | 说明 |
| --- | --- | --- |
| `DATABASE_URL` | `sqlite+aiosqlite:///./sqlite.db` | SQLite 文件库，无外部数据库 |
| `ENV` | `dev` | 取 `dev` 时 `DEBUG=True` |
| `SECRET_KEY` | 本地演示字符串 | session 签名，勿用于生产 |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` / `ADMIN_EMAIL` | `admin` / `admin12345` / `admin@example.com` | 启动时自动创建/校验管理员，密码长度需 ≥8 |
| `REDIS_*` | 留空（`REDIS_HOST=127.0.0.1`） | 仅 saq 队列用到，队列对象为惰性创建，不连 Redis 也能启动 |
| `SMTP_*` | 留空（`localhost:1025`） | 仅发信时使用，未配置不影响启动 |
| `GITHUB_*` / `GOOGLE_*` | 留空 | client id/secret 为空即不注册 OAuth2 路由 |

`.env` 已被上游 `.gitignore` 忽略，仓库中只提交无凭据的 `.env.local.example`。

## 真实测试输出

测试环境：macOS arm64，CPython 3.12.13（uv 管理），关键依赖实际解析为 `starlette 1.10.0`、`sqlalchemy 2.1.10`、`sqladmin 0.33.0`、`uvicorn 0.56.0`、`starlette-login 1.0.4`、`saq 0.26.5`、`authlib 1.9.11`。`./run-local.sh` 后台启动，轮询 `/` 约 8 秒就绪。

```
$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8104/
200 7404
$ curl -s http://127.0.0.1:8104/ | head -c 200
<!DOCTYPE html>  <html> <head> 	<meta charset="utf-8"> 	<meta name="viewport" content="width=device-width, initial-scale=1">   <title>Home - Gok</title>    <link rel="icon" type="image/x-icon" href="ht

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8104/login
200 4411
$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8104/register
200 5842

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8104/admin/
200 4000
$ curl -s http://127.0.0.1:8104/admin/ | head -c 200
<!DOCTYPE html> <html lang="en">  <head>      <meta charset="UTF-8">   <meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover" />         <link rel="stylesheet" href="h

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8104/static/css/main.css
200 2

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8104/account
307                                     # 重定向到 /account/

$ curl -s -o /dev/null -w '%{http_code} %{size_download}\n' http://127.0.0.1:8104/no-such-route
404 2613
$ curl -s http://127.0.0.1:8104/no-such-route | head -c 200
<!DOCTYPE html> <html> <head> 	<meta charset="utf-8"> 	<meta name="viewport" content="width=device-width, initial-scale=1">   <title>404 - Not Found - Gok</title>    <link rel="icon" type="image/x-ico

# 方法校验
$ curl -s -o /dev/null -w '%{http_code}\n' -X DELETE http://127.0.0.1:8104/
405
# CSRF 校验（无 token 提交登录表单）
$ curl -s -o /dev/null -w '%{http_code}\n' -X POST http://127.0.0.1:8104/login
403

# 端到端登录（取 CSRF token 后携带 session cookie 提交）
$ curl -s -c ck.txt http://127.0.0.1:8104/login -o login.html      # 提取 csrf_token
$ curl -s -b ck.txt -c ck.txt -o /dev/null -w '%{http_code} %{redirect_url}\n' \
    -X POST http://127.0.0.1:8104/login \
    --data-urlencode "csrf_token=$TOK" \
    --data-urlencode "username=admin" --data-urlencode "password=admin12345"
302 http://127.0.0.1:8104/
$ curl -s -b ck.txt -w '%{http_code}\n' http://127.0.0.1:8104/account/
200                                     # <title>Profile - Gok</title>
```

启动日志片段：

```
AuthlibDeprecationWarning: The httpx module is deprecated; please use httpx2 instead.
INFO:     Started server process [...]
INFO:     Waiting for application startup.
INFO:     Admin created
INFO:     Application startup complete.
INFO:     Uvicorn running on http://0.0.0.0:8104 (Press Ctrl+C to quit)
```

验证结束后 `pkill -f "uvicorn main:application --host 0.0.0.0 --port 8104"`，`lsof -nP -iTCP:8104 -sTCP:LISTEN` 无输出，端口已释放。

## 遗留问题

- `requirements/apps.txt` 完全不带版本约束，本次在 2026-12-11 解析到 Starlette 1.10.0 可正常启动，但后续上游破坏性升级可能导致启动失败；建议长期使用时自行冻结版本。
- `alembic/versions/` 为空（上游 `.gitignore` 也忽略该目录），本地改用 `scripts/init_db.py` 直接 `create_all` 建表，不具备版本化迁移能力；接入生产前需补 alembic 迁移。
- `ADMIN_PASSWORD=admin12345` 这类演示凭据写在 `.env.local.example` 中，只可用于本地；生产必须替换。
- 启动时出现 `AuthlibDeprecationWarning: The httpx module is deprecated; please use httpx2 instead`，来自 authlib 1.9 的兼容层，不影响运行；将来 authlib 移除该路径时需改为 `httpx2`。
- Redis（saq 任务队列）、SMTP（激活/重置邮件）、GitHub/Google OAuth2 均未接入真实服务，相关链路未验证；未配置 OAuth client 时对应路由不会注册。
- 仅验证了启动与读路径（首页、登录页、注册页、SQLAdmin、静态资源、404、方法校验、登录后 `/account/`），未覆盖注册激活、改密、OAuth2 登录等完整业务流。

## Mock 接口与去依赖说明

- 去依赖：移除 `scripts/init_db.py`、`alembic.ini`、`alembic/`、运行期 `sqlite.db`；`apps/extensions/application.py` 不再创建 SQLAlchemy engine/session、不再启动时建管理员、不注册 SQLAdmin、不创建 saq/Redis 队列（`app.state.saq_queue = None`），用户加载器不查库；`apps/core/configs.py` 移除 `DATABASE_URL` 且其余配置均有默认值；`.env` / `.env.example` / `.env.local.example` 仅保留 `ENV`、`SECRET_KEY`。overlay `esa.jsonc` 去掉 `buildCommand`，overlay `requirements.txt` 去掉 `aiosqlite`（保留 `-r requirements/apps.txt`、`bcrypt`、`httpx`）。`run-local.sh` 不再安装 `aiosqlite`、不再执行建表脚本。
- Mock 接口（`apps/apps/mock/views.py`，在 `apps/core/routes.py` 注册为公开 GET 路由）：
  - `GET /mock/sync`：同步 `def mock_sync(request)`（Starlette 自动放到线程池执行）。
  - `GET /mock/async`：原生 `async def mock_async(request)`，内部 `await asyncio.sleep(0)`。
  - `GET /mock/items/{item_id:int}`：同步 `def mock_item(request)` 路径参数路由，`item_id=1` 返回 item，`9` 返回 404。
- 验证：`PORT=8370 .venv/bin/python -m uvicorn main:application --host 127.0.0.1 --port 8370`，实测 `/`、`/login`、`/register` 均 200 `text/html`；`/mock/sync`、`/mock/async`、`/mock/items/1` 均 200 `application/json`；`/mock/items/9` 404；已 kill 进程并确认端口释放。
- 运行时环境变量：不需要数据库/Redis/SMTP/OAuth 变量；仅端口由启动参数指定，`.env` 可选（有默认 `SECRET_KEY`/`ENV`）。
- 行为变化：登录/注册 POST、激活、找回密码、账户设置、`/admin` 等依赖数据库的写路径不可用（GET 页面正常渲染）；需要主 agent 在 `real-examples.cases.json` 中保持现有 requests，并可追加三个 mock 断言。
