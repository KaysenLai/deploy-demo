# Python Django 真实开源项目样例集

这里收录 1 个基于 Django 的开源项目模板，取自社区长期维护的 Django starter 项目，供后端工程形态研究、框架识别、构建与部署适配参考。

筛选以 GitHub 星标、开源许可、维护活跃度和生态代表性为准：任务指定的 `wsvincent/djangox` 已改名为 `wsvincent/lithium`（2,463 stars，2026-11 仍有提交），仍是同类单文件式 Django starter 中星标最高、维护最活跃的项目；`cookiecutter/cookiecutter-django`（13,642 stars，BSD-3-Clause）虽然更大，但属于 cookiecutter 生成器模板，需要先生成工程才能运行，且默认依赖 PostgreSQL，改造成本更高。本组因此选 `lithium`。

**本项目已在本机完成依赖安装、数据库迁移、启动与 HTTP 调用验证（详见项目内 `LOCAL-RUN.md` 的真实测试输出）。** 仓库名称中的 "starter" 不代表本样例集对其生产可用性作出保证。

## 项目清单

星标为 2026-12-11 查询时的快照，后续可能变化。

| 本地项目 | 原始 GitHub | Stars | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- |
| [lithium](lithium/) | [wsvincent/lithium](https://github.com/wsvincent/lithium)（原 `wsvincent/djangox`） | 2,463 | 单文件配置式 Django starter | Python ≥3.12（本地用 3.12）；Django 6.1.2；自定义用户模型 `accounts.CustomUser`；django-allauth 65.21（登录 / 注册 / 密码重置）；django-crispy-forms + crispy-bootstrap5；django-debug-toolbar；WhiteNoise（`ManifestStaticFilesStorage`）；默认 SQLite，邮件走 console backend；许可证为 MIT 风格自定义文本（GitHub 识别为 `NOASSERTION`） |

## 典型特征覆盖

| 维度 | 覆盖情况 | 说明 |
| --- | --- | --- |
| 工程组织 | 扁平多 app | `django_project/`（settings / urls / wsgi / asgi）+ `accounts`（认证）+ `pages`（模板页），无分层 service / repository |
| 配置方式 | 单 `settings.py` 写死开发态 | `SECRET_KEY`、`DEBUG=True`、`ALLOWED_HOSTS` 直接写在源码，不读环境变量；`pyproject.toml` 与 `requirements.txt` 双份声明依赖 |
| 数据持久化 | SQLite | `db.sqlite3`，`SITE_ID=1`，allauth 站点数据迁移时自动初始化 |
| 认证与权限 | django-allauth + Django Admin | `AUTH_USER_MODEL=accounts.CustomUser`；邮箱登录（`ACCOUNT_LOGIN_METHODS={"email"}`）、`ACCOUNT_SESSION_REMEMBER`；`/admin` 后台 |
| 接口形态 | 服务端模板渲染（无 API） | `TemplateView` 首页 / About；allauth 自带表单页；未引入 DRF / GraphQL |
| 静态资源 | WhiteNoise 哈希文件名 | 依赖 `collectstatic` 生成 `staticfiles/` manifest，否则渲染报错 |
| 外部服务 | 无 | 邮件为 console backend；无 Redis / Celery / OAuth / 第三方 HTTP 依赖 |

## 入口与工程布局参考

路径相对 `lithium/`。

| 关注点 | 路径 | 说明 |
| --- | --- | --- |
| 一键本地启动 | `run-local.sh` | `uv venv --python 3.12 .venv` → 安装 `requirements.txt` → `manage.py migrate` → `manage.py collectstatic` → `runserver 0.0.0.0:8103 --noreload` |
| 配置 | `django_project/settings.py` | 数据库、中间件（白噪声、debug toolbar、allauth）、`CRISPY_TEMPLATE_PACK`、`MAILERS` |
| 路由 | `django_project/urls.py` | `/admin/`、`/accounts/`（allauth）、`/`（pages）、`/__debug__/`（DEBUG 时） |
| 业务代码 | `accounts/`、`pages/` | 自定义用户模型、登录表单；`pages/views.py` 两个 `TemplateView` |
| 自带测试 | `accounts/tests.py`、`pages/tests.py` | 上游 pytest / Django 测试用例保留 |

## 使用边界

- 上游是开发态 starter：`DEBUG=True`、`SECRET_KEY` 硬编码、无 `settings/production.py` 拆分，不可直接上生产。
- 只有认证与静态页，没有领域业务、API、异步任务；作为框架最小可用形态参考，而非完整业务骨架。
- 依赖 Django 6.1 与 Python ≥3.12；降低 Python 版本需同步降级 Django / allauth，未在本目录验证。
- 未配置真实 SMTP：注册激活与密码重置邮件只打印到控制台。
- 许可证正文为 MIT 条款，但 GitHub API 识别为 `NOASSERTION`；复用前建议自行确认第三方组件声明。

## 本地检出与验证说明

- 项目以普通源码快照纳入父仓库，不包含上游 `.git`，也不是 Git submodule；浅克隆后已删除 `.git`，保留 `LICENSE`、`README.md`、`CONTRIBUTING.md`。
- 克隆的提交为 `063b54bd740750d5a46e2ede6c207eb93bd6e667`（"Remove Docker"，2026-11-02）；上游已移除 Dockerfile，本组不做容器化补充。
- 相对上游只新增 `run-local.sh` 与 `LOCAL-RUN.md`，未修改任何 Django 源码；`.venv/`、`db.sqlite3`、`staticfiles/` 均被上游 `.gitignore` 忽略，不随源码提交。
- 真实启动与接口验证输出（`GET /` 200、`GET /admin/` 302、`GET /accounts/login/` 200、静态资源 200、未知路径 404、`DELETE /` 403）见 [lithium/LOCAL-RUN.md](lithium/LOCAL-RUN.md)。
