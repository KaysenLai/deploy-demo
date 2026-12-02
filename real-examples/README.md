# 后端真实开源项目样例集

这里登记 Fiber 5 个、Chi 4 个 Go 后端项目，包含项目模板、分层架构、最小化骨架与可裁剪模板，供后端工程形态研究、框架识别、构建与部署适配参考。

当前实际收录 9 个项目的源码快照：go8 未声明许可证，复用前需核实授权。所有项目均不包含上游 Git 历史，也不是 Git submodule。

## 分类入口

| 框架 | 目录与项目介绍 | 主要覆盖特征 |
| --- | --- | --- |
| Go Fiber | [go-fiber/README.md](go-fiber/README.md) | 官方 Fiber v3 最小样板、CLI 生产模板、Clean Architecture + Kafka、全栈 Web 模板、REST API 样板；PostgreSQL / MySQL / SQL Server / Redis、JWT / OAuth2 / Session、Docker / Compose |
| Go Chi | [go-chi/README.md](go-chi/README.md) | 生产级 REST 样板、分层 API starter kit、可裁剪 OpenAPI 模板、经典最小化骨架；PostgreSQL / MySQL / SQLite / Redis、JWT / Session / RBAC、Swagger / OpenAPI、Docker / Compose / Helm |

## 使用说明

- 项目来源、依赖、工程入口、部署环境及本地检出方式见各分类 README。
- **未安装依赖、运行应用或验证部署**；克隆成功不等于可直接启动，也不代表推荐的生产选型。
- 样例覆盖主要典型形态，不穷尽所有框架扩展、技术组合或部署平台；依赖外部服务和特殊运行时能力的项目需单独适配。
