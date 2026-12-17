# Python Bottle 真实开源项目样例集

这里收录 1 个基于 Bottle（单文件 WSGI 微框架）的开源全栈模板，供后端工程形态研究、框架识别、构建与部署适配参考。

Bottle 生态以库和插件为主，成规模的应用模板稀少。本组选取一个仍在维护、许可证明确、工程结构完整的社区 kickstart kit：它同时覆盖 Bottle 的经典组合——`bottle-sqlalchemy` 插件注入数据库 session、Jinja2 模板、静态文件路由、REST JSON 接口，以及 Vue.js/Axios 前端演示。

**本项目已在本机完成依赖安装、启动与 HTTP 调用验证（详见项目内 `LOCAL-RUN.md` 的真实测试输出）。** 仓库名称中的 "kickstart" 不代表本样例集对其生产可用性作出保证。

## 项目清单

星标为 2026-12-11 查询时的快照，后续可能变化。项目采用 MIT 许可证。

| 本地项目 | 原始 GitHub | Stars | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- |
| [bottle-vue-kickstart](bottle-vue-kickstart/) | [koddr/bottle-vue-kickstart](https://github.com/koddr/bottle-vue-kickstart) | 90 | Bottle + Vue.js 全栈 kickstart | Bottle 0.13.5；`bottle-sqlalchemy` 0.4.3 插件 + SQLAlchemy 2.0（SQLite `articles.db`）；Jinja2 模板；`GET /` 页面、`GET /api/articles/` JSON、`/static/<path>` 静态路由；前端为 Vue 2 + Axios + Webpack 3 + Bulma（需 `npm run build` 生成 `static/css`、`static/js`）；Pipenv（Pipfile）、`_devtools/install_init_database.py` 播种数据 |

## 工程入口与验证状态

| 项目 | 入口 / 关键源码 | 本地启动 | 端口 | 验证结果 |
| --- | --- | --- | ---: | --- |
| bottle-vue-kickstart | 根目录 `run.py`（`bottle.default_app()`、`SQLAlchemyPlugin`、三个路由）；`_devtools/install_init_database.py` 建表并写入 3 条示例数据 | `./run-local.sh` | 8107 | `GET /` 200、`GET /api/articles/` 200（返回 3 条记录）、`GET /static/images/*.svg` 200、未知路径 404、`POST /` 405；前端构建产物 `/static/css/style.min.css` 404（未执行 npm 构建） |

## 使用边界

- 上游 `run.py` 硬编码 `localhost:8080` 且导入即启动；本目录改为读取 `HOST`/`PORT` 环境变量并在 `__main__` 中启动，默认关闭 debug。路由与数据模型逻辑未改动。
- 前端样式与 Vue 逻辑依赖 webpack 构建产物（`static/css/`、`static/js/` 被上游 `.gitignore` 排除）；按任务约束未执行前端构建，因此页面返回 200 但没有样式，Vue/Axios 演示不会挂载，后端 `/api/articles/` 不受影响。
- Bottle 内置服务器（`server='auto'`，实际为 wsgiref）仅适合本地验证；生产部署应置于 gunicorn/waitress 等 WSGI 服务器之后。
- `bottle-sqlalchemy` 自 2018 年后未更新，在 SQLAlchemy 2.0 下仍可用，但 `declarative_base` 导入方式会触发 `MovedIn20Warning`。
- 未纳入的候选：`bottlepy/bottle-boilerplate`（官方，但只是调用 cookiecutter 生成工程，自身不可运行）、`avelino/cookiecutter-bottle`（2015 年后未更新）、`pybites/pytip`（需 PostgreSQL 且未声明许可证）。

## 本地检出与验证说明

- 项目以普通源码快照纳入父仓库，不包含上游 `.git`，也不是 Git submodule；`LICENSE.md`、`README.md`、`Pipfile`、前端构建配置均保留原样。
- 使用 `git clone --depth=1` 获取上游代码，未保留上游 Git 历史。
- 已在 Python 3.12 虚拟环境中安装依赖、播种 SQLite、启动服务并完成 curl 验证；失败项与遗留问题见 [bottle-vue-kickstart/LOCAL-RUN.md](bottle-vue-kickstart/LOCAL-RUN.md)。
- 本文件介绍 `real-examples/python-bottle/` 内的 Bottle 样例；其他语言与框架分类见[上级 README](../README.md)。
