export type PlatformId =
  | 'vercel'
  | 'cloudflare-pages'
  | 'cloudflare-workers'
  | 'cloudflare'
  | 'alibaba-esa'
  | 'local'
  | 'unknown'

export interface PlatformInfo {
  id: PlatformId
  label: string
  detail: string
}

const UNKNOWN_PLATFORM: PlatformInfo = {
  id: 'unknown',
  label: '未识别',
  detail:
    '主机名不在已知平台后缀里，响应头也没有足够信息。绑定自定义域名时通常会看到这个结果。',
}

function endsWith(hostname: string, suffix: string): boolean {
  return hostname === suffix.slice(1) || hostname.endsWith(suffix)
}

export function detectPlatformFromHost(hostname: string): PlatformInfo | null {
  const host = hostname.toLowerCase().replace(/\.$/, '')

  if (host === 'localhost' || host === '127.0.0.1' || host === '[::1]') {
    return {
      id: 'local',
      label: '本地开发',
      detail: '当前页面由本地开发服务器提供。',
    }
  }

  if (endsWith(host, '.vercel.app') || endsWith(host, '.now.sh')) {
    return {
      id: 'vercel',
      label: 'Vercel',
      detail: '根据主机名识别为 Vercel。',
    }
  }

  if (endsWith(host, '.pages.dev')) {
    return {
      id: 'cloudflare-pages',
      label: 'Cloudflare Pages',
      detail: '根据主机名识别为 Cloudflare Pages。',
    }
  }

  if (endsWith(host, '.workers.dev')) {
    return {
      id: 'cloudflare-workers',
      label: 'Cloudflare Workers',
      detail: '根据主机名识别为 Cloudflare Workers 静态资源。',
    }
  }

  if (
    endsWith(host, '.esa.aliyun.com') ||
    endsWith(host, '.erapp.run') ||
    endsWith(host, '.alicdn.com')
  ) {
    return {
      id: 'alibaba-esa',
      label: '阿里云 ESA',
      detail: '根据主机名识别为阿里云 ESA Pages。',
    }
  }

  return null
}

export function detectPlatformFromHeaders(headers: Headers): PlatformInfo | null {
  const server = (headers.get('server') ?? '').toLowerCase()

  if (headers.has('x-vercel-id') || headers.has('x-vercel-cache') || server === 'vercel') {
    return {
      id: 'vercel',
      label: 'Vercel',
      detail: '根据响应头识别为 Vercel。',
    }
  }

  if (headers.has('cf-ray') || headers.has('cf-cache-status') || server === 'cloudflare') {
    return {
      id: 'cloudflare',
      label: 'Cloudflare',
      detail: '根据响应头识别为 Cloudflare（Pages 或 Workers）。自定义域名无法仅凭响应头区分具体产品。',
    }
  }

  if (
    headers.has('x-esa-request-id') ||
    headers.has('x-esa-version') ||
    server.includes('esa')
  ) {
    return {
      id: 'alibaba-esa',
      label: '阿里云 ESA',
      detail: '根据响应头识别为阿里云 ESA。',
    }
  }

  return null
}

async function readResponseHeaders(url: string): Promise<Headers | null> {
  for (const method of ['HEAD', 'GET'] as const) {
    try {
      const response = await fetch(url, { method, cache: 'no-store' })
      return response.headers
    } catch {
      // 某些静态托管不支持 HEAD，或浏览器拦截了这次探测。
    }
  }
  return null
}

export async function detectPlatform(
  locationLike: Pick<Location, 'hostname' | 'href'> = window.location,
): Promise<PlatformInfo> {
  const fromHost = detectPlatformFromHost(locationLike.hostname)
  if (fromHost) return fromHost

  const headers = await readResponseHeaders(locationLike.href)
  if (headers) {
    const fromHeaders = detectPlatformFromHeaders(headers)
    if (fromHeaders) return fromHeaders
  }

  return UNKNOWN_PLATFORM
}
