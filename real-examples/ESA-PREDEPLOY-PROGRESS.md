# ESA 预发仿真部署测试进度

- 更新时间：2026-12-16 11:05（UTC+8）。
- 范围：`KaysenLai/deploy-demo` 的 `feat/mvp-demo` 分支，`real-examples/` 下的 27 个样例；盘点基线 `121af03c7429398fb435112ac40e6747521655b2`。
- 钉钉归档：[测试记录](https://alidocs.dingtalk.com/i/nodes/dpYLaezmVNRMGX56C522jzzrVrMqPxX6)。
- 进度：**19/27 已回读报告**（8 通过、2 部分通过、7 失败、1 运行态受 DNS 阻塞、1 仓库导入受阻）；8 尚无报告。构建失败待跟进：`ardanlabs-service` 2 次、`golang-clean-architecture` 和 `gofiber-boilerplate` 各 1 次。0 已确认按五次失败跳过。
- 已归档项目沿用钉钉最新报告的实际测试结论，并未在本次盘点中按基线重测。文件夹存在不等于报告已归档。2026-12-16 10:53—11:00 对 DNS 恢复后的 5 个样例复用现有已发布版本完成运行态复测，并新增 5 份钉钉复测报告且均已回读：3 通过、1 部分通过（`fastapi-nano` 缺少 `API_*` 必填环境变量导致 `/token` 500）、1 失败（`full-stack-fastapi-template` 全路由 503 Compute Unavailable）；未重建、未改业务代码或控制台环境变量。

## 项目清单

路径相对于 `real-examples/`。

| 项目路径 | 状态 | 最新钉钉报告或备注 |
| --- | --- | --- |
| `go-chi/go-base` | 失败 | [12-15 23:39](https://alidocs.dingtalk.com/i/nodes/XPwkYGxZV347LdvpHNbPrEZZJAgozOKL) |
| `go-chi/go-rest-template` | 失败 | [12-15 23:54](https://alidocs.dingtalk.com/i/nodes/XPwkYGxZV347LdvpHNbPKdO5JAgozOKL) |
| `go-chi/go-starter-kit` | 通过 | [12-16 00:02](https://alidocs.dingtalk.com/i/nodes/Y1OQX0akWmzdBowLFqZR40kGVGlDd3mE) |
| `go-chi/go8` | 失败 | [12-16 00:18](https://alidocs.dingtalk.com/i/nodes/Qnp9zOoBVBDEydnQU6bqD2xj81DK0g6l) |
| `go-echo/golang-echo-boilerplate` | 通过 | [12-15 23:36](https://alidocs.dingtalk.com/i/nodes/jb9Y4gmKWrx9eo4dCLY64mxvJGXn6lpz)，采用复测结论 |
| `go-fiber/fiber-boilerplate` | 部分通过 | [12-16 00:32](https://alidocs.dingtalk.com/i/nodes/QG53mjyd800agdlKHKo6mPGM86zbX04v) |
| `go-fiber/fiber-go-template` | 通过 | 复用现有部署：`cc5b8d6` 的[构建 194587834919188](https://pre-fg-esa.console.aliyun.com/edge/pages/deploy-demo-fiber-go-template/buildStatus/194587834919188)，版本 `1797361884124272236` 发布 100%；11 项接口/静态资源/鉴权用例全部通过，Playwright 真实渲染 Swagger UI 与控制台页面；[复测报告](https://alidocs.dingtalk.com/i/nodes/gwva2dxOW4vRkd9DULxQ4G1qJbkz3BRL)已回读，保留[原 DNS 阻塞报告](https://alidocs.dingtalk.com/i/nodes/MNDoBb60VLYDGNPyt5XLrza3JlemrZQ3) |
| `go-fiber/go-fiber-boilerplate` | 通过 | `cc5b8d6` 的[构建 194587835384084](https://pre-fg-esa.console.aliyun.com/edge/pages/deploy-demo-go-fiber-boilerplate/buildStatus/194587835384084)，版本 `1797361974833358564` 发布 100%；12 项接口/静态资源/鉴权用例全部通过，Playwright 真实渲染 Swagger UI 与控制台页面；[复测报告](https://alidocs.dingtalk.com/i/nodes/dpYLaezmVNRMGX56C526ZGmvVrMqPxX6)已回读，保留[原 DNS 阻塞报告](https://alidocs.dingtalk.com/i/nodes/ydxXB52LJqPvwoK0Io4X3do0VqjMp697)和[首次失败报告](https://alidocs.dingtalk.com/i/nodes/93NwLYZXWyxXroNzCDgPXg2L8kyEqBQm) |
| `go-fiber/gofiber-boilerplate` | 首次构建失败，未部署 | 10:32 复核：`cc5b8d6` 的[构建 194587947764000](https://pre-fg-esa.console.aliyun.com/edge/pages/deploy-demo-gofiber-boilerplate/buildStatus/194587947764000) 在构建历史显示「构建失败」，无版本。最后日志为 03:11:22 `Installing esa-builders@0.0.1-beta.3...`；具体失败原因未确认。计 1 次、不重建；[终态报告](https://alidocs.dingtalk.com/i/nodes/YMyQA2dXW7gYo6Mzc3a717EpWzlwrZgb)已回读，保留[阶段报告](https://alidocs.dingtalk.com/i/nodes/amweZ92PV6DbOdgzUok4r6eK8xEKBD6p) |
| `go-fiber/golang-clean-architecture` | 首次构建失败，待复测 | `cc5b8d6` 的[构建 194590339256624](https://pre-fg-esa.console.aliyun.com/edge/pages/deploy-demo-golang-clean-archite/buildStatus/194590339256624) 未识别 Go 入口，报 `Both assets and function js file are not found`，无部署版本。已本地新增 `esa.jsonc` 指向 `cmd/web/main.go`，未提交、未推送、未重建；[钉钉报告](https://alidocs.dingtalk.com/i/nodes/dQPGYqjpJYZnRbNYC07NRDol8akx1Z5N)已回读，计 1 次构建失败 |
| `go-gin/go-gin-example` | 通过 | [12-15 22:30](https://alidocs.dingtalk.com/i/nodes/93NwLYZXWyxXroNzCDgr7KD38kyEqBQm)，复测使用内存 mock；不代表早期 SQLite 版本通过 |
| `go-nethttp/ardanlabs-service` | 构建连续失败 2 次，待续测 | [12-15 22:44](https://alidocs.dingtalk.com/i/nodes/AR4GpnMqJzKpOoklFnw3GlkB8Ke0xjE3)：两次 `COMPILE_FAILED`，未部署。当前远端仍缺 `api/services/sales/build` 与 `api/services/auth/build` 的源码包；未达到五次，不计跳过。接手先核对控制台是否已有后续尝试 |
| `python-bottle/bottle-vue-kickstart` | 首轮导入受阻，已分派续测 | 首轮 ESA 未找到目标项目；两次 `ListRepositories` 超时，未提交创建，未生成构建或部署 ID，不计失败；[钉钉阶段记录](https://alidocs.dingtalk.com/i/nodes/N7dx2rn0JbxOaqnAClR9kbapWMGjLRb3)已回读。鉴于 Django 的同仓库导入成功，09:56 重新分派续测 |
| `python-django/django-locallibrary-tutorial` | 已打包，创建版本待终态 | GitHub 仓库导入请求返回 HTTP 200；创建向导虽显示 `network error`，但确认项目已创建且未重复提交。`cc5b8d6` 的[构建 194630861424932](https://pre-fg-esa.console.aliyun.com/edge/pages/deploy-demo-django-locallibrary/buildStatus/194630861424932) 于 09:17:21 仍停在「创建版本」，最后日志 09:01:09 `Checking version status.`；代码版本 `1797382868633871604`，未确认发布、不计失败，未进行访问验收；[钉钉阶段报告](https://alidocs.dingtalk.com/i/nodes/dQPGYqjpJYZnRbNYC07XkMR98akx1Z5N)已回读 |
| `python-django/docker-django-example` | 待测 | 未找到报告 |
| `python-django/lithium` | 待测 | 未找到报告 |
| `python-falcon/asgilook` | 待测 | 未找到报告 |
| `python-falcon/look` | 待测 | 未找到报告 |
| `python-fastapi/FastAPI-boilerplate` | 通过 | 复用现有部署：`cc5b8d6` 的[构建 194587835148564](https://pre-fg-esa.console.aliyun.com/edge/pages/deploy-demo-fastapi-boilerplate/buildStatus/194587835148564)，版本 `1797361879977548382` 发布 100%；13 项接口/鉴权用例全部通过，Playwright 真实渲染 Swagger UI 与控制台页面；[复测报告](https://alidocs.dingtalk.com/i/nodes/Y1OQX0akWmzdBowLFqZrYxLPVGlDd3mE)已回读，保留[原 DNS 阻塞报告](https://alidocs.dingtalk.com/i/nodes/gwva2dxOW4vRkd9DULxp5Yv9Jbkz3BRL) |
| `python-fastapi/fastapi-nano` | 部分通过 | 复用现有部署：`cc5b8d6` 的[构建 194587835021588](https://pre-fg-esa.console.aliyun.com/edge/pages/deploy-demo-fastapi-nano/buildStatus/194587835021588)，版本 `1797361865871003617` 发布 100%；12 项通过（根路径、Mock、Swagger、静态文件、SSE 流式、401/404），3 项失败（`POST /token` 正确/错误凭据及带 Bearer 的 `/api_a/5` 均 500，根因为 `Settings` 必填 `API_*` 环境变量未配置）；[复测报告](https://alidocs.dingtalk.com/i/nodes/AR4GpnMqJzKpOoklFnwOX3zY8Ke0xjE3)已回读，保留[原 DNS 阻塞报告](https://alidocs.dingtalk.com/i/nodes/jb9Y4gmKWrx9eo4dCLY2K40lJGXn6lpz) |
| `python-fastapi/full-stack-fastapi-template` | 失败 | 复用现有部署：`cc5b8d6` 的[构建 194587835255060](https://pre-fg-esa.console.aliyun.com/edge/pages/deploy-demo-full-stack-fastapi-t/buildStatus/194587835255060)，版本 `1797361868758921134` 发布 100%；DNS 已恢复且网关无 cookie 返回 401，但带 cookie 的 9 项业务路由全部返回 503 `ali-esa-efc-error-code: 572002`（Compute Unavailable），非数据库报错；[复测报告](https://alidocs.dingtalk.com/i/nodes/QG53mjyd800agdlKHKo5Q0EN86zbX04v)已回读，保留[原 DNS 阻塞报告](https://alidocs.dingtalk.com/i/nodes/a9E05BDRVQRkezKGCeOv7Mz0J63zgkYA) |
| `python-flask/docker-flask-example` | 待测 | 未找到报告 |
| `python-flask/flask-app-blueprint` | 通过 | [12-15 20:59](https://alidocs.dingtalk.com/i/nodes/a9E05BDRVQRkezKGCeOOnmP2J63zgkYA) |
| `python-flask/flask-boilerplate` | 通过 | [12-15 20:05](https://alidocs.dingtalk.com/i/nodes/gvNG4YZ7Jnxop15OCQjj6znAW2LD0oRE) |
| `python-litestar/litestar-fullstack` | 待测 | 未找到报告 |
| `python-quart/quart-blog` | 待测 | 未找到报告 |
| `python-starlette/StarletteStarter` | 待测 | 未找到报告 |

## 监督与更新规则

1. Qoder 盘点：最近一条相关监督会话的最后一轮已中断，没有活跃轮次、排队任务、后台 Agent 或后台进程；另一条旧监督会话最后一轮失败，也没有活跃任务。没有据此将任何项目计为失败或跳过。
2. 同一时间只允许一名测试 Agent 操作共享 Playwright。接手先读控制台现有项目与构建历史；确认 Agent 卡死或反复无进展时，停止旧执行后重开，或单独记录监督跳过原因，不把 Agent 中断算作构建失败。
3. 框架检测失败时可在样例根目录补最小 `esa.jsonc`，记录文件内容、选用框架和入口的理由；若未进入发布分支，不算已验证修复。
4. 逐次记录真实构建/部署结果：时间、项目、commit、构建或部署 ID、失败阶段、日志链接、根因和采取的动作。连续五次有效构建/部署失败才按阈值跳过；工具卡顿、未生成构建的操作和单纯运行期 HTTP 失败不计入该阈值；构建/部署成功中断连败计数。
5. 完成实测或确认跳过后，用 `dws` 写入钉钉并回读确认，再更新本表；跳过报告必须含五次尝试过程和原因。保留历史结果，不写访问 token 或 cookie。

## 接力日志

| 时间（UTC+8） | 动作 | 结果 |
| --- | --- | --- |
| 2026-12-16 02:26 | 首次盘点 GitHub、Qoder 与钉钉 | 确认远端共 27 个样例，回读 10 份最新报告；`FastAPI-boilerplate` 上轮中断，本次盘点未触发新构建 |
| 2026-12-16 02:30 | 核对 `FastAPI-boilerplate` 接力中断并重开 Agent | Qoder 服务错误不计入构建失败；控制台现有构建日志显示成功，新的 Agent 不重建，只接续部署验证和报告归档 |
| 2026-12-16 02:33 | 回读 `FastAPI-boilerplate` 报告、交接 `fastapi-nano` | 前者构建部署成功，测试域名 DNS 受阻，不计构建失败；后者已分派专用 Agent |
| 2026-12-16 02:37 | 核对 `fastapi-nano` 构建历史、验收实际测试域名、回读报告 | 复用成功构建 `194573777019180`（版本 `1797354983797687392`），历史构建 `194573322168608` 同为成功；实际测试域名 DNS 未解析，未取得 HTTP 响应，未重建、未新增失败计数。 |
| 2026-12-16 02:47 | 回读 `full-stack-fastapi-template` 报告，分派 Go Fiber 串行批次 | 现有项目新增一次构建，发布成功；实际测试域名 DNS 仍不通，未验证应用，不计构建失败。下一批为 `fiber-go-template`、`go-fiber-boilerplate` |
| 2026-12-16 02:54 | Go Fiber 批次因 Qoder 服务错误中断；改为单项目接力 | 控制台确认 `fiber-go-template` 新版本已发布，钉钉尚无报告；重开单项目 Agent 仅验证访问和归档。`go-fiber-boilerplate` 回到待测。服务错误不计入构建失败 |
| 2026-12-16 02:55 | 检查 Qoder 会话并用已通过的样例作 DNS 对照 | 未发现其他相关会话正在操作 Playwright；`fiber-go-template` 续测已分派，尚无回报。控制台域名可解析，但先前验收通过的 `go-starter-kit` 测试域名当前 DNS 查询也超时，提示问题可能不限于 FastAPI；仍应逐项目核对实际访问入口 |
| 2026-12-16 02:56 | 回读 `fiber-go-template` 报告，分派 `go-fiber-boilerplate` | 前者构建部署成功，实测入口 DNS 不通，未验证业务，不计构建失败；后者由单项目 Agent 串行接手 |
| 2026-12-16 03:06 | 回读 `go-fiber-boilerplate` 报告，分派 `gofiber-boilerplate` | 前者首次构建因未检测到 Go 入口失败；补了本地 `esa.jsonc`，未入远端，不作跳过；后者已提交配置，由单项目 Agent 接手 |
| 2026-12-16 03:08 | 单独提交并推送 `go-fiber-boilerplate` 的 `esa.jsonc` | `feat/mvp-demo` 已核对为 `cc5b8d6`；未纳入其他改动。复测排在当前 Agent 之后，先检查自动构建避免重复触发 |
| 2026-12-16 03:23 | 完成 `go-fiber-boilerplate` 构建复测，分派 `gofiber-boilerplate` 接力 | `cc5b8d6` 自动触发的构建已成功发布，DNS 阻塞运行态验收，未重复构建；另一项目从原构建 `194587947764000` 接续 |
| 2026-12-16 03:25 | 复查 `gofiber-boilerplate` 原构建并回读钉钉阶段报告 | 仍显示构建中，日志停在 03:11 的依赖安装，无版本记录；未重建，不计失败。后续继续核对原构建终态 |
| 2026-12-16 03:27 | 分派 `golang-clean-architecture` | 可见的相关会话没有活跃测试；专用 Agent 串行接手，先查已有项目和构建历史 |
| 2026-12-16 03:29 | 核对 Qoder 在途任务与后续样例配置 | 两条旧监督会话均无活跃任务；另有会话正在排查依赖安装停滞，未发现其在操作部署。按 `cc5b8d6` 预检 10 个待测 Python 样例；`docker-django-example`、`litestar-fullstack` 的依赖配置在样例根而应用源码在内层，后续不误填源码子目录作构建根。预检不计为实测。 |
| 2026-12-16 03:32 | 回读 `golang-clean-architecture` 报告，分派 `bottle-vue-kickstart` | 前者首次构建未识别 Go 入口，补了本地 `esa.jsonc`，未提交推送，计 1 次构建失败；后者由专用 Agent 串行接手。 |
| 2026-12-16 06:41 | 回读 `bottle-vue-kickstart` 阶段记录，分派 `django-locallibrary-tutorial` | Bottle 卡在仓库列表请求，未创建项目、未启动构建，不计失败。Django 接手先查已有项目并复核仓库导入是否可用；若同样阻塞，只做有限复查。 |
| 2026-12-16 09:56 | 回读 Django 阶段报告，分派 Bottle 续测 | Django 的仓库导入及打包成功，原构建停在创建版本，未确认发布；不重建。Bottle 已重新分派，尚无新的控制台结果。 |
| 2026-12-16 10:29 | Bottle 续测 Agent 异常退出 | Qoder 返回 `IP candidates exhausted`，没有可核对的新增构建结果；不计失败。再次执行前先查控制台，避免重复提交。 |
| 2026-12-16 11:05 | DNS 恢复后复用现有部署复测 5 个受阻样例并归档 | 未重建、未改代码或控制台环境变量。`fiber-go-template` 通过（11 项全过）、`go-fiber-boilerplate` 通过（12 项全过）、`FastAPI-boilerplate` 通过（13 项全过）、`fastapi-nano` 部分通过（`/token` 与带 Bearer 的 `/api_a/5` 因缺少 `Settings` 必填 `API_*` 环境变量返回 500）、`full-stack-fastapi-template` 失败（全部业务路由 503 `572002 Compute Unavailable`）。5 份复测报告已写入钉钉并回读（图片 2/2/1/2/2 张、页宽超宽），进度计数更新为 8 通过、2 部分通过、7 失败、1 DNS 受阻、1 仓库导入受阻。 |
