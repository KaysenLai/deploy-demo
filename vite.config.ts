import { execSync } from 'node:child_process'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

const appName = 'deploy-demo'

function readBuildTime(): string {
  const fromEnv = process.env.BUILD_TIME?.trim()
  if (fromEnv) return fromEnv
  return new Date().toISOString()
}

function readGitCommit(): string {
  const fromEnv = process.env.GITHUB_SHA?.trim() || process.env.GIT_COMMIT?.trim()
  if (fromEnv) return fromEnv
  try {
    return execSync('git rev-parse HEAD', {
      stdio: ['ignore', 'pipe', 'ignore'],
    })
      .toString()
      .trim()
  } catch {
    return 'unknown'
  }
}

export default defineConfig({
  plugins: [react()],
  define: {
    __APP_NAME__: JSON.stringify(appName),
    __BUILD_TIME__: JSON.stringify(readBuildTime()),
    __GIT_COMMIT__: JSON.stringify(readGitCommit()),
  },
})
