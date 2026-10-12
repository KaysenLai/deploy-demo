# deploy-demo

一个用 React、TypeScript 和 Vite 做的静态演示站点。推送到 `main` 后，GitHub Actions 会安装依赖、执行 lint、构建出同一份 `dist`，再并行部署到：

- 阿里云 ESA（Edge Security Acceleration）函数与 Pages
- Vercel
- Cloudflare Pages

页面上会显示应用名称、构建时间和 Git commit，并根据主机名或响应头判断当前是哪个平台在提供页面，用来核对这次发布是否生效。

## 技术版本

脚手架命令：

```bash
npm create vite@latest -- --template react-ts
```

2026-10-12 执行时的结果：

| 工具 | 版本 |
| --- | --- |
| create-vite | 9.2.1 |
| Vite | 8.3.4（当时 npm 上的最新版） |
| React | 19 |
| Node.js（CI） | 22 |
| 本地校验过的 CLI | Vercel CLI 63.1.2、Wrangler 4.149.0、esa-cli 1.0.13 |

CI 里三个 CLI 都安装 `@latest`，与官方文档一致。上表是写工作流时实际核对过命令行参数的版本。

## 本地开发

需要 Node.js 20 或更高版本，CI 使用 Node.js 22。

```bash
npm install
npm run dev
```

其他脚本：

```bash
npm run lint      # oxlint
npm run build     # tsc -b && vite build，产物在 dist/
npm run preview   # 预览 dist
```

构建时会注入三个常量：

| 常量 | 来源 |
| --- | --- |
| 应用名称 | 固定为 `deploy-demo` |
| 构建时间 | 环境变量 `BUILD_TIME`。CI 在执行 `npm run build` 前写成当前 UTC 时间；本地没设该变量时，用 Vite 开始构建的时间 |
| Git commit | `GITHUB_SHA`，否则 `GIT_COMMIT`，否则 `git rev-parse HEAD` |

三份部署共用同一次构建，所以平台不会写进构建产物，而是在浏览器里判断。

直接打开 `/check` 这类路径时，页面应仍然出现，地址栏路径保持不变。如果看到平台自己的 404，说明 SPA 回退没有生效。

## 平台是怎么识别的

按下面的顺序：

1. 主机名
   - `localhost` / `127.0.0.1`：本地开发
   - `*.vercel.app`、`*.now.sh`：Vercel
   - `*.pages.dev`：Cloudflare Pages
   - `*.workers.dev`：Cloudflare Workers
   - `*.esa.aliyun.com`、`*.erapp.run`、`*.alicdn.com`：阿里云 ESA
2. 同源响应头（先 `HEAD`，失败再 `GET`）
   - `x-vercel-id`、`x-vercel-cache` 或 `server: Vercel`
   - `cf-ray`、`cf-cache-status` 或 `server: cloudflare`（只能判断是 Cloudflare，区分不了 Pages 和 Workers）
   - `x-esa-request-id`、`x-esa-version`，或 `server` 中包含 `esa`

自定义域名如果对不上这些后缀、响应头也没有上述字段，页面会显示「未识别」。这是预期结果。ESA 公共预览域名的后缀以控制台实际分配的为准；社区示例里出现过 `*.esa.aliyun.com`。

## CI/CD

工作流文件：`.github/workflows/deploy.yml`。

```mermaid
flowchart TD
  pr[Pull Request] --> verify[安装依赖、lint、构建]
  push[push 到 main] --> verify
  verify --> artifact[上传 dist 产物]
  artifact --> vercel[Deploy to Vercel]
  artifact --> cf[Deploy to Cloudflare Pages]
  artifact --> esa[Deploy to Alibaba Cloud ESA]
```

- Pull Request 只跑 lint 和构建，不部署。
- push 到 `main` 时，`verify` 成功后三个部署任务并行执行，下载同一份 `dist`。
- 某个平台的密钥没配齐时，对应任务打印一条 notice 并跳过部署，任务本身成功，整个工作流保持绿色。密钥配错（例如 AccessKey 无效）时，部署步骤会失败，方便发现配置错误。

三个任务分别做这些事：

| 任务 | 命令 |
| --- | --- |
| Vercel | 把根目录的 `vercel.json` 复制进 `dist`，再用 Vercel CLI 执行 `vercel deploy ./dist --prod --yes` |
| Cloudflare Pages | `wrangler pages project create`（已存在则继续），然后 `wrangler pages deploy ./dist` |
| 阿里云 ESA | `esa-cli login` 读取环境变量，再 `esa-cli deploy --assets ./dist --environment production --no-preview` |

`--no-preview` 用来避免 ESA 把带有短期访问 token 的预览地址写进 Actions 日志。部署结果在 ESA 控制台查看。

可选的仓库变量（Settings → Secrets and variables → Actions → Variables，不是 Secrets）：

| 变量 | 默认值 | 作用 |
| --- | --- | --- |
| `CLOUDFLARE_PROJECT_NAME` | `deploy-demo` | Cloudflare Pages 项目名 |
| `ESA_PROJECT_NAME` | `deploy-demo` | ESA 函数与 Pages 项目名，对应 `esa.jsonc` 的 `name` |

## 平台配置与 SPA 回退

| 文件 | 作用 |
| --- | --- |
| `vercel.json` | 先按文件系统找静态资源，找不到再把请求交给 `/index.html`。部署前会复制到 `dist`，因为上传的是构建目录 |
| `wrangler.toml` | Pages 项目名、兼容日期，以及 `pages_build_output_dir = "./dist"` |
| `public/_redirects` | Cloudflare Pages 的 SPA 回退：`/* /index.html 200`。Vite 会把它复制到 `dist`，已有文件优先 |
| `esa.jsonc` | 静态目录 `./dist`，`notFoundStrategy` 为 `singlePageApplication` |

## 需要添加到 GitHub 的密钥

路径：仓库 **Settings → Secrets and variables → Actions → New repository secret**。

三个平台彼此独立。一个平台的密钥缺失只跳过该平台。

### Vercel

| Secret | 含义 |
| --- | --- |
| `VERCEL_TOKEN` | Vercel 访问令牌 |
| `VERCEL_ORG_ID` | 团队或个人账号 ID（`vercel link` 生成的 `orgId`） |
| `VERCEL_PROJECT_ID` | 项目 ID（`projectId`） |

建议新建一个**不关联本 Git 仓库**的 Vercel 项目。如果同时打开 Vercel 自带的 Git 集成，同一次 push 会被发布两次。

获取方式：

1. 打开 [Vercel Account Tokens](https://vercel.com/account/settings/tokens)，创建一个 token，复制到 `VERCEL_TOKEN`。令牌只显示一次。
2. 在本机安装 CLI 并关联项目（不要把 `.vercel` 提交进仓库）：

   ```bash
   npm install --global vercel@latest
   vercel login
   vercel link
   ```

3. 打开生成的 `.vercel/project.json`：
   - `orgId` → `VERCEL_ORG_ID`
   - `projectId` → `VERCEL_PROJECT_ID`
4. 也可以在控制台查看：项目 **Settings → General** 里的 Project ID；团队 **Settings → General** 里的 Team ID 就是 org ID。个人账号的 org ID 以 `project.json` 里的 `orgId` 为准。

### Cloudflare Pages

| Secret | 含义 |
| --- | --- |
| `CLOUDFLARE_API_TOKEN` | 具备 Pages 编辑权限的 API Token |
| `CLOUDFLARE_ACCOUNT_ID` | Cloudflare 账号 ID |

获取方式：

1. 账号 ID：登录 [Cloudflare Dashboard](https://dash.cloudflare.com)，在首页或 Workers & Pages 页面右侧可以看到 Account ID，也可以从地址栏 `https://dash.cloudflare.com/<account_id>` 复制。把它存为 `CLOUDFLARE_ACCOUNT_ID`。
2. API Token：打开 [API Tokens](https://dash.cloudflare.com/profile/api-tokens) → **Create Token** → **Create Custom Token**。
   - Permissions：**Account → Cloudflare Pages → Edit**
   - Account Resources：选中要部署的那个账号
3. 继续到摘要页，创建后立刻复制 token，存为 `CLOUDFLARE_API_TOKEN`。Token 只显示一次。
4. Pages 项目可以不事先创建。工作流会按 `CLOUDFLARE_PROJECT_NAME`（默认 `deploy-demo`）创建，生产分支是 `main`；如果同名项目已经存在，会继续上传 `dist`。

「Edit Cloudflare Workers」模板不包含 Pages 权限，不要拿它代替上面的自定义 token。

### 阿里云 ESA

| Secret | 含义 |
| --- | --- |
| `ALIBABA_CLOUD_ACCESS_KEY_ID` | RAM 用户的 AccessKey ID |
| `ALIBABA_CLOUD_ACCESS_KEY_SECRET` | RAM 用户的 AccessKey Secret |

`esa-cli` 也接受另一组名称。两组都配置时，CLI 优先使用 `ESA_*`：

| Secret | 含义 |
| --- | --- |
| `ESA_ACCESS_KEY_ID` | 与上面的 AccessKey ID 相同 |
| `ESA_ACCESS_KEY_SECRET` | 与上面的 AccessKey Secret 相同 |

只配置一组即可。工作流在任意一组 ID 和 Secret 都齐全时才会部署。

获取方式：

1. 用主账号或 RAM 管理员开通 ESA，并开通「函数和 Pages」。控制台：[ESA 控制台](https://esa.console.aliyun.com/)。
2. 打开 [RAM 用户](https://ram.console.aliyun.com/users)，创建专用用户（例如 `esa-deploy`）。不要使用主账号 AccessKey。
3. 访问方式选择 OpenAPI 调用，并创建 AccessKey。复制 AccessKey ID 和 AccessKey Secret。
4. 给该用户授予系统策略 **`AliyunESAFullAccess`**。官方 CI 文档使用的就是这个策略。
5. 把 AccessKey ID 存为 `ALIBABA_CLOUD_ACCESS_KEY_ID`，Secret 存为 `ALIBABA_CLOUD_ACCESS_KEY_SECRET`。

部署使用官方 npm 包 [`esa-cli`](https://github.com/aliyun/alibabacloud-esa-cli)（`npm i -g esa-cli@latest`）。`deploy` 本身只认 `esa-cli login` 写好的登录状态；`login` 会非交互读取上面的环境变量。这与[阿里云 ESA CLI CI 文档](https://www.alibabacloud.com/help/en/edge-security-acceleration/esa/use-cases/ci-cd-with-flow-esa-cli)一致，并额外加了 `--environment production`、`--description` 和 `--no-preview`，避免 CI 停在交互提示或把预览 token 打进日志。

公共预览域名只适合测试，访问时还要带有效期大约 60 分钟的 token。正式访问需要把已经接入并激活的 ESA 站点域名绑上来，例如：

```bash
npx esa-cli domain add pages.example.com
```

## 参考

- [esa-cli 命令说明](https://github.com/aliyun/alibabacloud-esa-cli/blob/master/docs/Commands_en.md)
- [esa.jsonc 配置](https://github.com/aliyun/alibabacloud-esa-cli/blob/master/docs/Config_en.md)
- [使用 CLI 创建 ESA Pages](https://help.aliyun.com/zh/edge-security-acceleration/esa/user-guide/create-pages-by-cli)
- [Cloudflare Pages Direct Upload](https://developers.cloudflare.com/pages/how-to/use-direct-upload-with-continuous-integration/)
- [在 GitHub Actions 中使用 Vercel CLI](https://vercel.com/kb/guide/how-can-i-use-github-actions-with-vercel)
