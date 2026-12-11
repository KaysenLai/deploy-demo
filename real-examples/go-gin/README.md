# Go Gin 真实开源项目样例集

这里收录 1 个基于 `gin-gonic/gin` 的开源 Go 后端项目，作为 Gin 框架的典型工程形态样本，供框架识别、构建与云函数运行时适配参考。

与 `go-chi/`、`go-fiber/` 两个分类不同，本目录的项目**已完成本地改造与实际启动验证**：MySQL 改为 SQLite、Redis 退化为可选缓存，并通过真实 HTTP 请求验证了健康检查、Swagger 文档、JWT 登录和业务路由。

## 项目清单

星标为 2026-12-11 查询时的快照，后续可能变化。

| 本地项目 | 原始 GitHub | Stars | 项目定位 | 主要特征与依赖 |
| --- | --- | ---: | --- | --- | --- |
| [go-gin-example](go-gin-example/) | [eddycjy/go-gin-example](https://github.com/eddycjy/go-gin-example) | 7,198 | Gin 经典全功能示例 | Gin v1.4.0；jinzhu/gorm（2018 快照）；标签 / 文章 CRUD；JWT 中间件（token 走 query 参数）；beego validation 表单校验；Swagger UI；Redis 列表缓存（可缺省）；MySQL → 本地 SQLite |

## 典型特征覆盖

| 维度 | 已覆盖的形态 | 代表项目 |
| --- | --- | --- |
| 工程规模 | 单模块扁平工程（`routers` / `service` / `models` / `pkg` 四层切分） | go-gin-example |
| 数据访问 | GORM v1（`jinzhu/gorm`），回调自定义时间戳与软删 | go-gin-example |
| 数据持久化 | MySQL（上游）/ SQLite（本地改造）、Redis（可选缓存） | go-gin-example |
| 认证与权限 | JWT（`dgrijalva/jwt-go`），token 通过 `?token=` 传递 | go-gin-example |
| 接口形态 | REST、Swagger 2.0 文档、form-urlencoded 参数绑定 | go-gin-example |
| 配置方式 | INI 配置（`conf/app.ini`）+ `PORT` 环境变量覆盖 | go-gin-example |
| 部署配置 | Dockerfile、Makefile（本次未使用） | go-gin-example |
| 运行时能力 | 图片上传、Excel 导出/导入、二维码与海报生成（依赖 `runtime/` 字体与目录） | go-gin-example |

## 入口与工程布局

路径相对项目根目录；启动命令已在本地验证。

| 项目 | 入口 / 关键源码 | 识别与构建关注点 |
| --- | --- | --- |
| go-gin-example | 根目录 `main.go` → `routers.InitRouter()`；`models/models.go` 打开数据库；`conf/app.ini` 读取配置 | 默认端口 8000，本地脚本用 `PORT=8108` 覆盖；**必须在项目根目录启动**（`conf/app.ini` 按相对路径加载）；首启自动建表并写入 `test / test123` 账号；`/auth` 收 form 表单、JWT 走 `?token=` 查询参数 |

## 使用边界

- 依赖停留在 2018–2019 年（`gin v1.4.0`、`jinzhu/gorm`、`dgrijalva/jwt-go`），仅作形态研究，不建议作为生产起点。
- 已删除上游 `vendor/` 目录：该快照 `go.mod` 为 `go 1.13`，Go 按 module 模式构建，vendor 不参与编译；删除后新增的 SQLite 驱动才能生效。
- SQLite 驱动为 `mattn/go-sqlite3`（CGO），无 CGO 或交叉编译场景需替换为纯 Go 驱动。
- Redis 未启动不影响主流程；标签 / 文章查询会回落数据库，缓存代码路径未被实际执行。
- 图片上传、Excel 导出、二维码 / 海报生成依赖 `runtime/` 下字体与目录，只验证了目录创建与静态路由，未逐项调用业务。
- 详细改造清单、环境变量与真实测试输出见 [go-gin-example/LOCAL-RUN.md](go-gin-example/LOCAL-RUN.md)。

## 本地检出说明

- 以普通源码快照纳入父仓库，不包含上游 `.git`，也不是 Git submodule；最初使用 `--depth=1` 浅克隆。
- 真实 `.env` 与本地凭据不纳入提交；JWT 密钥仅存在于 `conf/app.ini` 的演示值（`233`）与本地脚本中，不可用于任何共享环境。
- `runtime/blog.db`、`runtime/logs/*` 为运行期产物，已被项目内 `.gitignore` 忽略。
- 本文件介绍 `real-examples/go-gin/` 内的 Gin 样例；其他框架分类见[上级 README](../README.md)。
