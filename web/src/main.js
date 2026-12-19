import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import { state, loadMe, loadSite, refreshUnread } from './store'
import './styles.css'

// 番茄钟是全局单例：在站点启动时就加载，切到别的页面计时与提醒也不会中断
import './pomodoro'

const app = createApp(App)
app.use(router)

// APP 内嵌模式：给根节点打标，CSS 据此隐藏网页专用的悬浮条等元素
if (state.isApp) document.documentElement.classList.add('in-app')

// 记录 PWA 安装事件，供「添加到桌面」按钮调用
window.addEventListener('beforeinstallprompt', (e) => {
  e.preventDefault()
  state.installEvent = e
})

// 切换页面时节流刷新未读消息数
router.afterEach(() => {
  refreshUnread()
})

// 新版本上线后，旧页面再去加载已被替换的按需 chunk 会 404：自动刷新一次拿到新版本
function reloadOnStaleChunk() {
  try {
    if (sessionStorage.getItem('sh_stale_reloaded') === Date.now().toString().slice(0, 8)) return
    sessionStorage.setItem('sh_stale_reloaded', Date.now().toString().slice(0, 8))
  } catch {
    /* ignore */
  }
  location.reload()
}
window.addEventListener('vite:preloadError', (e) => {
  e.preventDefault()
  reloadOnStaleChunk()
})
router.onError((err) => {
  if (err && /Failed to fetch dynamically imported module|Importing a module script failed|error loading dynamically imported module/i.test(String(err.message || err))) {
    reloadOnStaleChunk()
  }
})

loadMe()
loadSite().catch(() => {})
app.mount('#app')

// 网页版更新提醒：Service Worker 发现新版本并接管后，底部出现「刷新」提示条
if ('serviceWorker' in navigator && (location.protocol === 'https:' || location.hostname === 'localhost' || location.hostname === '127.0.0.1')) {
  window.addEventListener('load', async () => {
    const reg = await navigator.serviceWorker.register('/sw.js').catch(() => null)
    if (!reg) return
    // 页面加载时是否已有 Service Worker 接管：首次注册产生的接管不算「新版本」
    let controlled = !!navigator.serviceWorker.controller
    const mark = () => {
      if (controlled) state.webUpdated = true
      controlled = true
    }
    navigator.serviceWorker.addEventListener('controllerchange', mark)
    // 页面打开期间已经在等待的新版本
    if (reg.waiting && controlled) state.webUpdated = true
    reg.addEventListener('updatefound', () => {
      const worker = reg.installing
      if (!worker) return
      worker.addEventListener('statechange', () => {
        if (worker.state === 'installed' && controlled) state.webUpdated = true
      })
    })
    // 长时间开着的页面定期检查新版本
    setInterval(() => reg.update().catch(() => {}), 60 * 60 * 1000)
  })
}
