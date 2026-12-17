# Python Quart 真实开源项目样例集

这里收录 1 个基于 Quart（async Flask 风格 ASGI 微框架）的开源项目，取自框架官方仓库的教学示例，供后端工程形态研究、框架识别、构建与部署适配参考。

Quart 的第三方 boilerplate 生态非常薄弱（GitHub 上最高星标的 Quart boilerplate 仅 2 stars，且部分未声明许可证），因此本组选用官方示例并在文档中明确标注“官方示例”，而非包装成第三方 boilerplate。示例本身覆盖了 Quart 应用最典型的形态：async 路由、应用上下文 `g`、Jinja2 模板渲染、表单处理与内置 SQLite。

**本项目已在本机完成依赖安装、启动与 HTTP 调用验证（详见项目内 `LOCAL-RUN.md` 的真实测试输出）。** 仓库名称中的 "example" 不代表本样例集对其生产可用性作出保证。

## 项目清单

星标为 2026-12-11 查询时的快照，后续可能变化。项目采用 MIT 许可证。

| 本地项目 | 原始 GitHub | Stars | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- |
| [quart-blog](quart-blog/) | [pallets/quart › examples/blog](https://github.com/pallets/quart/tree/main/examples/blog) | 3,684（框架仓库） | **官方示例**：Blog 教学应用 | Quart 0.22（Python 3.12 下验证；框架 HEAD 0.23 需 Python 3.13）；Hypercorn ASGI 服务器；内置 `sqlite3`（`src/blog/blog.db`）+ `schema.sql` 建表；Jinja2 模板；`GET /` 列表、`GET/POST /create/` 表单；上游 pytest 用例保留；无 Redis / 邮件 / OAuth / 外部 HTTP 依赖 |

## 工程入口与验证状态

| 项目 | 入口 / 关键源码 | 本地启动 | 端口 | 验证结果 |
| --- | --- | --- | ---: | --- |
| quart-blog | `src/blog/__init__.py`（`app = Quart(__name__)`、`init_db()`、`run()`）；`run-local.sh` 用 Hypercorn 加载 `blog:app` | `./run-local.sh` | 8106 | `GET /` 200、`GET /create/` 200、`POST /create/` 302、写入后 `GET /` 200、未知路径 404、`DELETE /` 405 |

## 使用边界

- 示例为单文件应用（无蓝图、无分层、无 ORM、无认证），用于观察 Quart 的最小可用形态，不是生产骨架；扩展蓝图、配置分层、`quart-schema`、`quart-auth` 等需自行补充。
- 上游 `examples/blog/pyproject.toml` 使用 Poetry 且依赖写 `quart = "*"`；本目录新增 `requirements.txt` 固定 `quart==0.22.0`，原因是框架 HEAD 的 Quart 0.23.x 要求 Python >= 3.13，而本地验证环境为 Python 3.12。应用代码未修改。
- 同仓库的 `examples/api`（quart-schema / OpenAPI 示例）以及社区项目 `serinth/python-quart-boilerplate`、`enchant97/web-portal` 可作为形态补充，但分别存在“过于精简”“要求 Python 3.14 + MySQL”等限制，未纳入本组。

## 本地检出与验证说明

- 项目以普通源码快照纳入父仓库（取自 `pallets/quart` 的 `examples/blog` 子目录），不包含上游 `.git`，也不是 Git submodule；`LICENSE.txt` 复制自框架仓库根目录。
- 使用 `git clone --depth=1` 获取上游代码后拷贝示例目录，未保留上游 Git 历史。
- 已在 Python 3.12 虚拟环境中安装依赖、启动服务并完成 curl 验证；失败项与遗留问题见 [quart-blog/LOCAL-RUN.md](quart-blog/LOCAL-RUN.md)。
- 本文件介绍 `real-examples/python-quart/` 内的 Quart 样例；其他语言与框架分类见[上级 README](../README.md)。
