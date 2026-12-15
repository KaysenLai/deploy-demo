# Python Django 真实开源项目样例集

这里收录 3 个基于 Django 的开源项目快照，覆盖单文件配置式 starter、MDN 官方教程应用与生产型 Docker 示例三种形态，供后端工程形态研究、框架识别、构建与部署适配参考。

筛选以 GitHub 星标、开源许可、维护活跃度和生态代表性为准：

| 候选 | Stars | 结论 |
| --- | ---: | --- |
| `wsvincent/lithium`（原 `wsvincent/djangox`） | 2,463 | 单文件配置式 Django starter，2026-12 仍有提交，已选 |
| `mdn/django-locallibrary-tutorial` | 1,691 | MDN 官方 Django 教程应用，CC0-1.0，默认 SQLite，标准经典工程形态，已选 |
| `nickjj/docker-django-example` | 1,529 | MIT，2026-12 仍在维护；Django 6.1 + Celery/Redis + WhiteNoise 生产型示例，已选 |
| `cookiecutter/cookiecutter-django` | 13,641 | cookiecutter 生成器模板，需先生成工程且默认 PostgreSQL，剔除 |
| `wemake-services/wemake-django-template` | 2,280 | cookiecutter 模板仓库，不可直接运行，剔除 |
| `liangliangyy/DjangoBlog` | 7,425 | 依赖 MySQL client、Elasticsearch、Redis、Celery、OpenAI 等，本地降级成本高，未选 |
| `vintasoftware/django-react-boilerplate` | 2,274 | 全栈 React + PostgreSQL/Webpack，改造成本更高，未选 |
| `agconti/cookiecutter-django-rest` | 1,603 | cookiecutter 模板仓库，剔除 |

**本目录 3 个项目均已在本机完成依赖安装、数据库迁移、应用启动与 HTTP 调用验证（详见各项目 `LOCAL-RUN.md` 的真实测试输出）。** 仓库名称中的 "starter" / "tutorial" 不代表本样例集对其生产可用性作出保证。

## 项目清单

星标为 2026-12-11 / 2026-12-15 查询时的快照，后续可能变化。

| 本地项目 | 原始 GitHub | Stars | License | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- | --- |
| [lithium](lithium/) | [wsvincent/lithium](https://github.com/wsvincent/lithium)（原 `wsvincent/djangox`） | 2,463 | NOASSERTION（MIT 风格） | 单文件配置式 Django starter | Django 6.1.2；自定义用户模型 `accounts.CustomUser`；django-allauth、crispy-forms、debug-toolbar；WhiteNoise；默认 SQLite，邮件 console backend |
| [django-locallibrary-tutorial](django-locallibrary-tutorial/) | [mdn/django-locallibrary-tutorial](https://github.com/mdn/django-locallibrary-tutorial) | 1,691 | CC0-1.0 | MDN 官方 LocalLibrary 教程应用 | Django 6.1.1；`catalog` app（Author/Book/BookInstance/Genre/Language 模型、Admin、表单、认证）；服务端模板渲染 + Bootstrap；WhiteNoise；SQLite（经 `dj-database-url`）；Python 3.13 |
| [docker-django-example](docker-django-example/) | [nickjj/docker-django-example](https://github.com/nickjj/docker-django-example) | 1,529 | MIT | 生产型 Django 示例（Docker 项目） | Django 6.1.4 + Gunicorn；`src/config`（settings/urls/wsgi/asgi/celery）+ `pages`/`up` app；Celery + Redis（本地禁用）、WhiteNoise、debug-toolbar（本地关闭）；PostgreSQL → SQLite；上游要求 Python >=3.13（本地 3.13.14） |

## 典型特征覆盖（原有 lithium）

| 维度 | 覆盖情况 | 说明 |
| --- | --- | --- |
| 工程组织 | 扁平多 app | `django_project/`（settings / urls / wsgi / asgi）+ `accounts` + `pages` |
| 配置方式 | 单 `settings.py` 写死开发态 | `SECRET_KEY`、`DEBUG=True`、`ALLOWED_HOSTS` 直接写在源码；`pyproject.toml` 与 `requirements.txt` 双份声明依赖 |
| 数据持久化 | SQLite | `db.sqlite3`，`SITE_ID=1`，allauth 站点数据迁移时自动初始化 |
| 认证与权限 | django-allauth + Django Admin | `AUTH_USER_MODEL=accounts.CustomUser`；邮箱登录；`/admin` 后台 |
| 接口形态 | 服务端模板渲染（无 API） | `TemplateView` 首页 / About + allauth 表单页 |
| 静态资源 | WhiteNoise 哈希文件名 | 依赖 `collectstatic` 生成 `staticfiles/` manifest |
| 外部服务 | 无 | 邮件 console backend，无 Redis/Celery/OAuth |

## 工程入口与验证状态

| 项目 | 入口 / 关键源码 | 本地启动 | 端口 | Python | 验证结果 |
| --- | --- | --- | ---: | --- | --- |
| lithium | `manage.py`、`django_project/settings.py`、`accounts/`、`pages/` | `./run-local.sh`（uv + CPython 3.12 + SQLite） | 8103 | 3.12 | `GET /` 200、`GET /admin/` 302、`GET /accounts/login/` 200、静态资源 200、未知路径 404、`DELETE /` 403 |
| django-locallibrary-tutorial | `manage.py`、`locallibrary/settings.py`、`catalog/`（models/admin/views/urls/forms） | `./run-local.sh`（uv + CPython 3.13 + SQLite + 幂等种子） | 8118 | 3.13 | `GET /` 301（跳转 `/catalog/`）、`GET /catalog/` 200（含种子数据 Books 2 / Copies 2 / Authors 2）、`GET /catalog/books/` 200、`GET /catalog/authors/` 200、`GET /catalog/book/1` 200、`GET /admin/` 302、`GET /admin/login/` 200、`GET /accounts/login/` 200、未登录 `/catalog/mybooks/` 与 `/catalog/book/create/` 302、`GET /static/css/styles.css` 200、未知路径 404、`DELETE /catalog/` 403 |
| docker-django-example | `src/manage.py`、`src/config/settings.py`、`src/config/urls.py`、`src/pages/`、`src/up/` | `./run-local.sh`（uv + CPython 3.13 + uv.lock + SQLite） | 8119 | 3.13 | `GET /` 200（显示 Django 6.1.4 / Python 3.13.14、DEBUG = True）、`GET /up/` 200（空响应体）、`GET /admin/` 302、`GET /admin/login/` 200、`GET /__debug__/` 404（debug toolbar 关闭）、`GET /up/databases` 500（Redis 未启动，预期失败）、`GET /no-such-page` 404、`DELETE /` 403、`GET /static/css/app.css` 404（前端未构建） |

## 本地改造摘要

- **lithium**：仅新增 `run-local.sh` 与 `LOCAL-RUN.md`，未修改任何 Django 源码；`.venv/`、`db.sqlite3`、`staticfiles/` 不随源码提交。
- **django-locallibrary-tutorial**：未修改任何源码；仅新增 `run-local.sh` 与 `LOCAL-RUN.md`；`run-local.sh` 使用 `DATABASE_URL=sqlite:///.../db.sqlite3`，执行 `migrate`、`collectstatic`，并用 Django shell 幂等写入 2 位作者、2 本书、2 册藏书的演示数据。
- **docker-django-example**：默认值均保持上游原行为，通过环境变量开关本地化：在 `src/config/settings.py` 新增/改用 `ENABLE_DEBUG_TOOLBAR`、`USE_SQLITE`/`SQLITE_DB_PATH`、`USE_LOCMEM_CACHE`、`STATICFILES_STORAGE_BACKEND`、`STATICFILES_DIRS`、`STATIC_ROOT`；`src/config/urls.py` 的 `__debug__/` 挂载联动 `ENABLE_DEBUG_TOOLBAR`；`run-local.sh` 执行 `uv sync --frozen --no-install-project`、`migrate`、`collectstatic` 后 `runserver` 启动；未改动 `pages`、`up`、模板、前端、`uv.lock`、Docker 相关文件。
- 三个项目均未引入真实 `.env` 或密钥。

详细改动清单、启动命令、环境变量、真实测试输出与遗留问题见各项目的 `LOCAL-RUN.md`。

## 使用边界

- **lithium**：上游是开发态 starter（`DEBUG=True`、`SECRET_KEY` 硬编码）；只有认证与静态页，没有领域业务、API、异步任务；依赖 Django 6.1 与 Python ≥3.12；未配置真实 SMTP（邮件只打印到控制台）；许可证正文为 MIT 条款但 GitHub API 识别为 `NOASSERTION`，复用前建议自行确认。
- **django-locallibrary-tutorial**：MDN 教程应用，业务仅为图书目录示例；演示数据由本地脚本写入；未验证登录后的写操作（借书、增删改）完整链路；上游测试未运行；许可证为 CC0-1.0。
- **docker-django-example**：`/up/databases` 依赖真实 Redis 未覆盖（本地返回 500）；前端资源（Tailwind/esbuild）未构建，`/static/css/app.css` 404；登录后写操作未验证；Docker Compose 与镜像构建未使用。
- 源码仅作研究参考；执行安装、启动或部署前应审查上游脚本、配置与示例凭据。

## 本地检出与验证说明

- 项目均以普通源码快照纳入父仓库，不包含上游 `.git`，也不是 Git submodule；`LICENSE`、`README.md` 等上游文件保留。
- 克隆提交：`lithium` `063b54bd740750d5a46e2ede6c207eb93bd6e667`（2026-11-02）；`django-locallibrary-tutorial` `d7dd231d35323ea43eb0ce53f3cb2a225939ec16`（2026-12-14）；`docker-django-example` `77bac24c106a2c6729c967ba176f5beff0345527`（2026-12-12）。
- 均已在本地独立虚拟环境中安装依赖、执行迁移/静态收集、启动服务并完成 curl 验证；改造细节与遗留问题见各项目 `LOCAL-RUN.md`。
- 本文件介绍 `real-examples/python-django/` 内的 Django 样例；其他语言与框架分类见[上级 README](../README.md)。
