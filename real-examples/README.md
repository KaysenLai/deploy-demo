# 后端真实开源项目样例集

这里登记 11 个 Flask 项目、11 个 FastAPI 项目，以及 Gin、Echo、Fiber、Chi 各 5 个 Go 项目，包含真实应用、项目模板及教程／架构示例，供后端工程形态研究、框架识别、构建与部署适配参考。

当前实际收录 41 个项目的源码快照：Superset 目录为空，暂未收录源码；go8 未声明许可证，复用前需核实授权。所有项目均不包含上游 Git 历史，也不是 Git submodule。

## 分类入口

| 框架 | 目录与项目介绍 | 主要覆盖特征 |
| --- | --- | --- |
| Flask | [python-flask/README.md](python-flask/README.md) | REST API、应用工厂与蓝图、Jinja 页面与表单、SQLAlchemy / SQLite / PostgreSQL、SaaS 多租户、Celery、Socket.IO、文件与设备相关应用 |
| FastAPI | [python-fastapi/README.md](python-fastapi/README.md) | REST、同步／异步 ORM、MongoDB ODM、DDD / CQRS、RBAC、后台任务、GraphQL、原生 WebSocket / Socket.IO / SSE、Jinja2 / HTMX、静态资源、文件上传、AI 服务 |
| Go Gin | [go-gin/README.md](go-gin/README.md) | 全栈管理平台、模块化 API 框架、清洁架构、REST 样板、分层微服务；MySQL / MongoDB / PostgreSQL / Redis、JWT / RBAC、Docker / Compose / Kubernetes |
| Go Echo | [go-echo/README.md](go-echo/README.md) | 分层 Clean Architecture、事件驱动微服务 / Saga、全栈服务端渲染脚手架、经典 MVC 样例、JWT / Session 认证、MySQL / PostgreSQL / SQLite、gRPC / grpc-gateway、Swagger |
| Go Fiber | [go-fiber/README.md](go-fiber/README.md) | 官方 Fiber v3 最小样板、CLI 生产模板、Clean Architecture + Kafka、全栈 Web 模板、REST API 样板；PostgreSQL / MySQL / SQL Server / Redis、JWT / OAuth2 / Session、Docker / Compose |
| Go Chi | [go-chi/README.md](go-chi/README.md) | 生产级 REST 样板、分层 API starter kit、可裁剪 OpenAPI 模板、真实 Pastebin 应用、经典最小化骨架；PostgreSQL / MySQL / SQLite / Redis、JWT / Session / RBAC、Swagger / OpenAPI、Docker / Compose / Helm |

## 使用说明

- 项目来源、依赖、工程入口、部署环境及本地检出方式见各分类 README。
- **未安装依赖、运行应用或验证部署**；克隆成功不等于可直接启动，也不代表推荐的生产选型。
- 样例覆盖主要典型形态，不穷尽所有框架扩展、技术组合或部署平台；依赖外部服务和特殊运行时能力的项目需单独适配。
