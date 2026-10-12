import { useEffect, useState } from 'react'
import { detectPlatform, type PlatformInfo } from './platform'
import './App.css'

const PENDING_PLATFORM: PlatformInfo = {
  id: 'unknown',
  label: '检测中',
  detail: '正在根据主机名和响应头判断当前页面由哪个平台提供。',
}

function formatBuildTime(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  const formatted = new Intl.DateTimeFormat('zh-CN', {
    dateStyle: 'medium',
    timeStyle: 'medium',
    timeZone: 'UTC',
    hour12: false,
  }).format(date)
  return `${formatted} UTC`
}

function App() {
  const [platform, setPlatform] = useState<PlatformInfo>(PENDING_PLATFORM)
  const pathname = window.location.pathname
  const hostname = window.location.hostname

  useEffect(() => {
    let cancelled = false
    detectPlatform().then((info) => {
      if (!cancelled) setPlatform(info)
    })
    return () => {
      cancelled = true
    }
  }, [])

  return (
    <main>
      <p className="eyebrow">三平台静态部署演示</p>
      <h1>{__APP_NAME__}</h1>
      <p className="lede">
        同一次构建的 dist 会发布到阿里云 ESA、Vercel 和 Cloudflare。用下面的信息确认这次发布已经生效。
      </p>

      <dl className="facts">
        <div>
          <dt>应用名称</dt>
          <dd>{__APP_NAME__}</dd>
        </div>
        <div>
          <dt>构建时间</dt>
          <dd>
            <time dateTime={__BUILD_TIME__}>{formatBuildTime(__BUILD_TIME__)}</time>
          </dd>
        </div>
        <div>
          <dt>Git Commit</dt>
          <dd>
            <code title={__GIT_COMMIT__}>{__GIT_COMMIT__}</code>
          </dd>
        </div>
        <div>
          <dt>部署平台</dt>
          <dd>
            <span className={`badge badge-${platform.id}`}>{platform.label}</span>
            <span className="detail">{platform.detail}</span>
          </dd>
        </div>
      </dl>

      <p className="meta">
        主机名 <code>{hostname}</code>
        <span aria-hidden="true"> · </span>
        路径 <code>{pathname}</code>
      </p>
      <p className="hint">
        直接打开任意路径（例如 /check）仍应显示本页。如果看到平台自己的 404，说明 SPA 回退没有生效。
      </p>
    </main>
  )
}

export default App
