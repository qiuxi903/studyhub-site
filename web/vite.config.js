import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import fs from 'node:fs'
import path from 'node:path'
import crypto from 'node:crypto'

const target = process.env.VITE_API_TARGET || 'http://127.0.0.1:18090'

// 构建前清空输出目录、构建后给 Service Worker 打上构建戳：
// 改写缓存名并追加需要预缓存的资源列表。新版本上线时 sw.js 内容随之变化，
// 浏览器据此发现更新并提示刷新。（显式清空是为了避免旧哈希文件残留在部署包里。）
function swBuildStamp() {
  let distDir = 'dist'
  return {
    name: 'studyhub-sw-stamp',
    apply: 'build',
    configResolved(config) {
      distDir = path.resolve(config.root, config.build.outDir)
    },
    buildStart() {
      try {
        fs.rmSync(distDir, { recursive: true, force: true })
      } catch {
        /* 文件被占用时交给 Vite 自己的 emptyOutDir 处理 */
      }
    },
    closeBundle() {
      const swPath = path.join(distDir, 'sw.js')
      if (!fs.existsSync(swPath)) return
      const assetsDir = path.join(distDir, 'assets')
      const assets = fs.existsSync(assetsDir) ? fs.readdirSync(assetsDir).map((f) => '/assets/' + f) : []
      const hash = crypto.createHash('sha1')
      hash.update(fs.readFileSync(path.join(distDir, 'index.html')))
      assets.forEach((a) => hash.update(a))
      const stamp = hash.digest('hex').slice(0, 10)
      let code = fs.readFileSync(swPath, 'utf8')
      code = code.replace(/studyhub-shell-[a-z0-9]+/, 'studyhub-shell-' + stamp)
      code += '\nself.__PRECACHE = ' + JSON.stringify(assets) + '\n'
      fs.writeFileSync(swPath, code)
    },
  }
}

export default defineConfig({
  plugins: [vue(), swBuildStamp()],
  server: {
    port: 5173,
    proxy: {
      '/api': { target, changeOrigin: true },
      '/media': { target, changeOrigin: true },
      '/poster': { target, changeOrigin: true },
    },
  },
  build: {
    outDir: 'dist',
    assetsDir: 'assets',
    emptyOutDir: true,
    chunkSizeWarningLimit: 900,
  },
})
