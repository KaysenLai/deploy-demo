# Python Flask 真实开源项目样例集

这里收录 3 个基于 Flask 的开源项目快照，覆盖教学型最小样板、生产型 Docker 示例与蓝图式业务模板三种形态，供后端工程形态研究、框架识别、构建与部署适配参考。

选型以星标、许可证、维护活跃度、工程代表性与本地改造成本为依据：

| 候选 | Stars | 结论 |
| --- | ---: | --- |
| `realpython/flask-boilerplate` | 1,574 | Real Python 官方教学样板，默认 SQLite，最贴近最小可运行骨架，已选 |
| `nickjj/docker-flask-example` | 760 | MIT，2026-12 仍在维护；app factory + blueprints + SQLAlchemy/Alembic + Celery/Redis 生产型示例，已选 |
| `jelmerdejong/flask-app-blueprint` | 218 | MIT，2026-05 仍有更新；Flask 3.1 + 蓝图 + 认证/管理员/CRUD/迁移，结构完整，已选 |
| `cookiecutter-flask/cookiecutter-flask` | 4,717 | 模板生成器仓库不可直接运行，渲染后依赖 webpack + PostgreSQL + Redis + Celery，剔除 |
| `hack4impact/flask-base` | 3,051 | 已归档，依赖硬 pin 在 2019 年，剔除 |
| `imwilsonxu/fbone` | 1,696 | 许可证缺失，2022 年停更，剔除 |
| `dpgaspar/Flask-AppBuilder` | 4,961 | 基于 Flask 的应用框架而非独立应用，不纳入本分类 |
| `gouthambs/Flask-Blogging` | 699 | 以 Flask 扩展形式发布，非独立应用骨架 |

**本目录 3 个项目均已在本机完成依赖安装、应用启动与 HTTP 调用验证（详见各项目 `LOCAL-RUN.md` 的真实测试输出）。** 仓库名称中的 "boilerplate" / "blueprint" 不代表本样例集对其生产可用性作出保证。

## 项目清单

星标为 2026-12-11 / 2026-12-15 查询时的快照，后续可能变化。

| 本地项目 | 原始 GitHub | Stars | License | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- | --- |
| [flask-boilerplate](flask-boilerplate/) | [realpython/flask-boilerplate](https://github.com/realpython/flask-boilerplate) | 1,574 | Apache-2.0 | 教学型 Flask 应用样板 | Flask 3.1 + Flask-SQLAlchemy 3.1 + Flask-WTF 1.2 + WTForms 3.2；SQLite（`database.db`）；Jinja2 模板 + Bootstrap 3；自定义 404/500 错误页 |
| [docker-flask-example](docker-flask-example/) | [nickjj/docker-flask-example](https://github.com/nickjj/docker-flask-example) | 760 | MIT | 生产型 Flask 示例（Docker 项目） | Flask 3.1.3 + Gunicorn；app factory + Blueprint（`hello/up`、`hello/page`）；Flask-SQLAlchemy 3.1 + Alembic；Celery + Redis（本地未启动）；Flask-DebugToolbar、Flask-Static-Digest；上游 pyproject 要求 Python >=3.13（本地 3.13.14），前端 Tailwind/esbuild 未构建 |
| [flask-app-blueprint](flask-app-blueprint/) | [jelmerdejong/flask-app-blueprint](https://github.com/jelmerdejong/flask-app-blueprint) | 218 | MIT | 蓝图式业务模板（认证 + 管理员 + CRUD） | Flask 3.1.3 + Flask-SQLAlchemy 3.1 + Flask-Migrate/Alembic；Flask-Login、Flask-Bcrypt、Flask-WTF、Flask-Mail（本地抑制发送）；`users` / `items` 蓝图；Gunicorn；SQLite；上游要求 Python 3.11 |

## 工程入口与验证状态

| 项目 | 入口 / 关键源码 | 本地启动 | 端口 | Python | 验证结果 |
| --- | --- | --- | ---: | --- | --- |
| flask-boilerplate | `app.py`（`app = Flask(__name__)`、路由、错误处理）；`config.py`；`forms.py` | `./run-local.sh`（uv + CPython 3.12 + Flask CLI） | 8102 | 3.12 | `GET /` 200、`GET /login` 200、`GET /about` 200、`GET /static/css/main.css` 200、未知路径 404、`POST /login` 405 |
| docker-flask-example | `hello/app.py`（`create_app()` app factory、`create_celery_app()`）；`hello/up/views.py`、`hello/page/views.py`；`config/settings.py`、`config/gunicorn.py` | `./run-local.sh`（uv + CPython 3.13 + uv.lock + Gunicorn + SQLite） | 8116 | 3.13 | `GET /` 200（页面显示 Flask 3.1.3 / Python 3.13.14、DEBUG = False）、`GET /up/` 200、`GET /up/databases` 500（依赖 Redis/PostgreSQL，本地禁用，预期失败）、`GET /nope` 404、`POST /` 405、`GET /css/app.css` 404（前端未构建） |
| flask-app-blueprint | `project/__init__.py`（`project:app`）；`project/users/`、`project/items/` 蓝图；`config.py`（`ProductionConfig`）；`migrations/` | `./run-local.sh`（uv + CPython 3.11 + uv.lock + Gunicorn + SQLite） | 8117 | 3.11 | `GET /login` 200、`GET /register` 200、未登录 `GET /` 302、`GET /user_profile` 302、`GET /nope` 404、无 CSRF `POST /` 400、`GET /logout` 405；带 CSRF 注册 302、登录 302 后 `GET /` 200、非管理员 `GET /admin_view_users` 403、`GET /add_item` 200 |

## 本地改造摘要

- **flask-boilerplate**：上游默认已是 SQLite，无外部服务；重写可在 CPython 3.12 安装的运行期依赖集合（原文件存为 `requirements.upstream.txt`）；兼容性补丁：`flask_wtf.Form` → `FlaskForm`、`wtforms.TextField` → `StringField`（新版本移除旧 API）；修复错误模板 `url_for('index')` → `url_for('home')`（上游 bug）。
- **docker-flask-example**：未改动任何 Python 源码；仅通过环境变量本地化：`DATABASE_URL=sqlite:////.../local.sqlite3`、`FLASK_DEBUG=false`、`WEB_CONCURRENCY=1`、`WEB_RELOAD=false`、`SECRET_KEY` 占位值；`run-local.sh` 执行 `uv sync --frozen`、`flask --app hello.app:create_app db migrate` 初始化 SQLite 后 Gunicorn 启动。Celery 与 Redis 为惰性连接，不启动 worker；`flask-static-digest` 在无 `cache_manifest.json` 时回退原始文件名。
- **flask-app-blueprint**：在 `config.py` 新增一行 `MAIL_SUPPRESS_SEND = _get_bool_env('MAIL_SUPPRESS_SEND', False)` 开关（默认行为不变）；`run-local.sh` 设置 `MAIL_SUPPRESS_SEND=true`、`MAIL_SEND_ASYNC=false` 避免连接 SMTP；其余文件（模型、视图、模板、迁移、`pyproject.toml`、`uv.lock`）未改动；`run-local.sh` 执行 `uv sync --locked`、`flask --app project:app db upgrade`（SQLite `app.db`）后 Gunicorn 启动。
- 三个项目均未引入真实 `.env` 或密钥。

详细改动清单、启动命令、环境变量、真实测试输出与遗留问题见各项目的 `LOCAL-RUN.md`。

## 使用边界

- **flask-boilerplate**：上游源码最后更新于 2018-01，页面均为占位模板，无真实业务逻辑、健康检查端点或 API 文档；`app.py` 未接线 SQLAlchemy；登录/注册表单仅前端校验；`Procfile`、`fabfile.py`、`Dockerfile` 未验证；`config.py` 中 `SECRET_KEY = 'my precious'` 为上游硬编码占位值。
- **docker-flask-example**：前端资源（Tailwind/esbuild）未构建，静态样式缺失；`/up/databases` 依赖真实 PostgreSQL/Redis 未验证（本地返回 500）；上游无业务模型/迁移版本，未运行 `test/`；Docker Compose 与镜像构建未使用。
- **flask-app-blueprint**：邮件确认与密码重置链接链路未覆盖（验证时直接更新 SQLite `email_confirmed=1` 完成登录）；管理员页面仅验证非管理员 403，未用 admin 账号验证 200；items 的 POST CRUD 未逐项提交；无种子数据脚本；上游 unittest 未运行。
- 源码仅作研究参考；执行安装、启动或部署前应审查上游脚本、配置与示例凭据。

## 本地检出与验证说明

- 项目均以普通源码快照纳入父仓库，不包含上游 `.git`，也不是 Git submodule；`LICENSE`、`README.md` 等上游文件保留。
- 克隆提交：`flask-boilerplate` `488e336`（2018-01-05）；`docker-flask-example` `28e6389901f3245999ce03be425050313f2a65d7`（2026-12-12）；`flask-app-blueprint` `f152e8d715e1330907087d78c4127d66ccdd2887`（2026-03-26）。
- 均已在本地独立虚拟环境中安装依赖、执行迁移、启动服务并完成 curl 验证；改造细节与遗留问题见各项目 `LOCAL-RUN.md`。
- 本文件介绍 `real-examples/python-flask/` 内的 Flask 样例；其他语言与框架分类见[上级 README](../README.md)。
