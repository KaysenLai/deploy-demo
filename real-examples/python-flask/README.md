# Python Flask 真实开源项目样例集

这里收录 1 个基于 Flask 的开源样板项目（`realpython/flask-boilerplate`），供后端工程形态研究、框架识别、构建与部署适配参考。

选择依据是知名度、许可证与改造/验证成本：该仓库是 Real Python 官方面向初学者的 Flask 样板（Flask-SQLAlchemy + Flask-WTF + Bootstrap 3 + 简单蓝图前的单文件结构），默认就使用 SQLite，无 Redis / Celery / SMTP / OAuth 依赖，最贴近“最小可运行的 Flask 应用骨架”这一形态。

未选用的候选：`cookiecutter-flask`（4,718 stars）是 cookiecutter 模板仓库本身不可直接运行，渲染后的项目依赖 PostgreSQL + Redis + Celery + webpack 构建；`hack4impact/flask-base`（3,054 stars）依赖全量硬 pin 在 2019 年（Flask 1.1.1 / Werkzeug 0.15.5 / psycopg2 2.8.3），在 CPython 3.12 上无法直接安装。

**本项目已在本机完成依赖安装、应用启动与 HTTP 调用验证（详见项目内 `LOCAL-RUN.md` 的真实测试输出）。** 仓库名称中的 "boilerplate" 不代表本样例集对其生产可用性作出保证。

## 项目清单

星标为 2026-12-11 查询时的快照，后续可能变化。项目采用 Apache-2.0 许可证。

| 本地项目 | 原始 GitHub | Stars | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- |
| [flask-boilerplate](flask-boilerplate/) | [realpython/flask-boilerplate](https://github.com/realpython/flask-boilerplate) | 1,574 | 教学型 Flask 应用样板 | Flask 3.1 + Flask-SQLAlchemy 3.1 + Flask-WTF 1.2 + WTForms 3.2；SQLite（`database.db`，默认配置）；Jinja2 模板 + Bootstrap 3 静态资源；路由 `/`、`/about`、`/login`、`/register`、`/forgot`；自定义 404/500 错误页；`Procfile` + Fabric 部署脚本（本地未使用） |

## 工程入口与验证状态

| 项目 | 入口 / 关键源码 | 本地启动 | 端口 | 验证结果 |
| --- | --- | --- | ---: | --- |
| flask-boilerplate | `app.py`（`app = Flask(__name__)`、全部路由、错误处理）；`config.py`（`sqlite:///database.db`）；`forms.py`（Flask-WTF 表单） | `./run-local.sh`（uv + CPython 3.12 + Flask CLI） | 8102 | `GET /` 200、`GET /login` 200、`GET /about` 200、`GET /static/css/main.css` 200、未知路径 404（渲染 `errors/404.html`）、`POST /login` 405 |

## 本地改造摘要

- 数据库：上游默认已是 SQLite，无需更换；未接入 Redis/SMTP/OAuth 等外部服务。
- 依赖：上游 `requirements.txt` 未锁版本且包含部署工具 `Fabric`，重写为可在 CPython 3.12 安装的运行期依赖集合，原文件存为 `requirements.upstream.txt`。
- 兼容性补丁：`flask_wtf.Form` → `FlaskForm`、`wtforms.TextField` → `StringField`（Flask-WTF / WTForms 新版本已移除旧 API）；`errors/404.html`、`errors/500.html` 中 `url_for('index')` 改为 `url_for('home')`（上游 bug，否则 404 会变成 500）。
- 未引入任何真实 `.env` 或密钥。

详细改动清单、启动命令、环境变量、真实测试输出与遗留问题见 [flask-boilerplate/LOCAL-RUN.md](flask-boilerplate/LOCAL-RUN.md)。

## 使用边界

- 上游源码最后更新于 2018-01（仓库 2023-11 有 push，但未归档），页面均为占位模板，没有真实业务逻辑，也没有健康检查端点或 API 文档。
- `app.py` 未接线 SQLAlchemy：`models.py` 会生成空的 `database.db`，但应用不使用 ORM；登录/注册表单只有前端校验，模板中的提交按钮是 `disabled` 状态。
- `Procfile`、`fabfile.py`、`Dockerfile` 属于部署路径，本地依赖已移除 `Fabric`，未验证。
- `config.py` 中 `SECRET_KEY = 'my precious'` 是上游硬编码占位值，仅用于 CSRF/session，不可用于任何真实环境。
- 源码仅作研究参考；执行安装、启动或部署前应审查上游脚本、配置与示例凭据。

## 本地检出与验证说明

- 项目以普通源码快照纳入父仓库，不包含上游 `.git`，也不是 Git submodule；`LICENSE`（Apache-2.0）、`README.md`、`screenshots/` 等上游文件保留。
- 使用 `git clone --depth=1` 获取 HEAD `488e336`（2018-01-05），未保留上游 Git 历史。
- 已在 CPython 3.12.13 虚拟环境中安装依赖、启动 Flask 开发服务器并完成 curl 验证；改造细节与遗留问题见 [flask-boilerplate/LOCAL-RUN.md](flask-boilerplate/LOCAL-RUN.md)。
- 本文件介绍 `real-examples/python-flask/` 内的 Flask 样例；其他语言与框架分类见[上级 README](../README.md)。
