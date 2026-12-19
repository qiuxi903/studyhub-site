import { reactive } from 'vue'
import { api, setToken, setApiErrorHandler } from './api'
import { loadSettings, setCloudSync, syncFromCloud, applySiteDefaults } from './settings'
import { localFav, localWrong, localNote, localMastery } from './localdata'

// APP 模式：Android 客户端 WebView 的 UA 含 StudyHubApp，或调试时带 ?inapp=1
export const isAppMode =
  /StudyHubApp/i.test(navigator.userAgent) || /(?:[?&])inapp=1(?:&|$)/.test(location.search)

// APP 版本号（UA 里的 StudyHubApp/x.y.z），用于和后台发布的最新版本比对，提示更新
export const appVersion = (navigator.userAgent.match(/StudyHubApp\/([\d.]+)/) || [])[1] || ''

export const state = reactive({
  user: null,
  userLoaded: false,
  oobeOpen: false, // 注册成功后的 OOBE 弹层（年级 / 在学 / 想学）
  isApp: isAppMode,
  isAdmin: false,
  site: { name: '非正常学习', slogan: '把不会的，变成会的', countdown: '2027-06-07', icp: '' },
  nav: [
    { key: 'home', label: '首页', to: '/' },
    { key: 'grade1', label: '高一', to: '/c/grade1' },
    { key: 'grade2', label: '高二', to: '/c/grade2' },
    { key: 'grade3', label: '高三', to: '/c/grade3' },
    { key: 'gaokao', label: '高考专题', to: '/c/gaokao' },
    { key: 'tools', label: '学科工具', to: '/tools' },
  ],
  home: null,
  homeLoading: false,
  homeError: '',
  siteInfo: null, // /api/site：公告、APP 版本、热搜、番茄钟默认值、维护状态
  siteLoading: null,
  unread: 0, // 未读站内信
  maintenance: '', // 维护模式下显示的提示（非空即进入维护页）
  toasts: [],
  appbarClosed: false,
  installEvent: null,
  searchHistory: [],
  webUpdated: false, // 网页有新版本（Service Worker 已接管），显示刷新提示条
})

try {
  state.appbarClosed = localStorage.getItem('sh_appbar_closed') === '1'
  const h = JSON.parse(localStorage.getItem('sh_search_history') || '[]')
  state.searchHistory = Array.isArray(h) ? h.slice(0, 10) : []
} catch {
  /* ignore */
}

let toastSeq = 0
export function toast(message, type = 'info', duration = 2400) {
  const id = ++toastSeq
  state.toasts.push({ id, message, type })
  setTimeout(() => {
    const i = state.toasts.findIndex((t) => t.id === id)
    if (i >= 0) state.toasts.splice(i, 1)
  }, duration)
}

export function pushSearchHistory(q) {
  const kw = String(q || '').trim()
  if (!kw) return
  state.searchHistory = [kw, ...state.searchHistory.filter((x) => x !== kw)].slice(0, 10)
  try {
    localStorage.setItem('sh_search_history', JSON.stringify(state.searchHistory))
  } catch {
    /* ignore */
  }
}

export function clearSearchHistory() {
  state.searchHistory = []
  try {
    localStorage.removeItem('sh_search_history')
  } catch {
    /* ignore */
  }
}

export function setUser(u) {
  state.user = u || null
  state.isAdmin = !!(u && u.role === 'admin')
  setCloudSync(!!u)
}

// loadSite 拉取站点公开设置（公告 / APP 版本 / 热搜 / 维护状态），整站只拉一次。
export async function loadSite(force = false) {
  if (state.siteInfo && !force) return state.siteInfo
  if (state.siteLoading) return state.siteLoading
  state.siteLoading = (async () => {
    try {
      const data = await api('/site')
      state.siteInfo = data
      if (data.site) {
        state.site = { ...state.site, ...data.site }
        document.title = `${data.site.name} · 高中知识点精讲`
      }
      // 管理后台设置的番茄钟默认时长：用户没自己改过时跟随
      applySiteDefaults(data.pomo)
      state.maintenance = data.maintenance && !(state.user && state.user.role === 'admin') ? data.maintenanceNotice || '站点维护中' : ''
      return data
    } catch (e) {
      if (e && e.status === 503) state.maintenance = (e.data && e.data.error) || '站点维护中，请稍后再来'
      throw e
    } finally {
      state.siteLoading = null
    }
  })()
  return state.siteLoading
}

let unreadAt = 0
export async function refreshUnread(force = false) {
  if (!state.user) {
    state.unread = 0
    return 0
  }
  const now = Date.now()
  if (!force && now - unreadAt < 60000) return state.unread
  unreadAt = now
  try {
    const data = await api('/me/messages/unread')
    state.unread = (data && data.unread) || 0
  } catch {
    /* ignore */
  }
  return state.unread
}

let mergedThisSession = false
// mergeLocalToCloud 把未登录时存在本机的学习数据并入账号，成功后清空本机副本。
async function mergeLocalToCloud() {
  if (mergedThisSession || !state.user) return
  mergedThisSession = true
  try {
    const favs = localFav.list()
    if (favs.length) {
      const res = await api('/me/favorites/merge', { method: 'POST', body: { items: favs } })
      if (res && res.added > 0) toast(`已把 ${res.added} 个本机收藏同步到账号`, 'ok')
      localFav.clear()
    }
    const wrong = localWrong.counts()
    if (Object.keys(wrong).length) {
      await api('/me/wrongbook/merge', { method: 'POST', body: { counts: wrong } })
      localWrong.clear()
    }
    const notes = localNote.all()
    for (const [topicId, n] of Object.entries(notes)) {
      await api(`/topics/${topicId}/note`, { method: 'PUT', body: { content: n.content } })
    }
    if (Object.keys(notes).length) localNote.clear()
    const mastery = localMastery.all()
    for (const [topicId, indices] of Object.entries(mastery)) {
      await api(`/topics/${topicId}/mastery`, { method: 'PUT', body: { indices } })
    }
    if (Object.keys(mastery).length) localMastery.clear()
  } catch {
    // 合并失败不影响使用，本机数据保留，下次登录再试
    mergedThisSession = false
  }
}

// afterLogin 登录后（或启动时发现已登录）执行：同步云端设置、合并本机数据、拉未读消息。
export async function afterLogin() {
  setCloudSync(true)
  refreshUnread(true)
  await syncFromCloud()
  mergeLocalToCloud()
}

export async function loadMe() {
  try {
    const data = await api('/auth/me')
    setUser((data && data.user) || null)
    // 本机残留的旧 token 已失效（服务端用 Cookie 会话认出了登录态）：清掉重新开始
    if (data && data.staleToken) setToken('')
    // 还没填过学习画像的用户（注册时没来得及弹 / 换设备登录）：补上 OOBE，完成或跳过后不再出现
    if (state.user && !state.user.onboarded) state.oobeOpen = true
  } catch (e) {
    setUser(null)
    if (e && e.status === 503) state.maintenance = (e.data && e.data.error) || '站点维护中，请稍后再来'
  } finally {
    state.userLoaded = true
  }
  if (state.user) afterLogin()
  return state.user
}

export async function login(username, password) {
  const data = await api('/auth/login', { method: 'POST', body: { username, password } })
  setToken(data.token)
  setUser(data.user)
  afterLogin()
  return data
}

export async function register(payload) {
  const data = await api('/auth/register', { method: 'POST', body: payload })
  setToken(data.token)
  setUser(data.user)
  afterLogin()
  // 新注册且还没填过学习画像：立刻弹出 OOBE 弹层（任何页面注册都能看到）
  state.oobeOpen = !(data.user && data.user.onboarded)
  return data
}

export async function logout() {
  try {
    await api('/auth/logout', { method: 'POST' })
  } catch {
    /* ignore */
  }
  setToken('')
  setUser(null)
  state.unread = 0
}

export async function loadHome(force = false) {
  if (state.home && !force) return state.home
  if (state.homeLoading) return state.home
  state.homeLoading = true
  state.homeError = ''
  try {
    const data = await api('/home')
    state.home = data
    if (data.site) state.site = data.site
    if (data.nav && data.nav.length) state.nav = data.nav
    // 以服务端为准刷新登录态（例如被管理员下线、资料在其它设备上被修改）
    if (data.user) setUser(data.user)
    else if (data.user === null && state.user) setUser(null)
    return data
  } catch (e) {
    if (e && e.status === 503) state.maintenance = (e.data && e.data.error) || '站点维护中，请稍后再来'
    state.homeError = e.message || '加载失败'
    throw e
  } finally {
    state.homeLoading = false
  }
}

export function dismissAppBar() {
  state.appbarClosed = true
  try {
    localStorage.setItem('sh_appbar_closed', '1')
  } catch {
    /* ignore */
  }
}

// requireLogin 未登录时跳到登录页并在登录后回到当前页面；返回是否已登录。
export function requireLogin(router, route, message = '登录后即可使用') {
  if (state.user) return true
  if (message) toast(message)
  router.push({ path: '/login', query: { redirect: route ? route.fullPath : '/' } })
  return false
}

// 全局接口错误处理：维护模式进入维护页；会话失效时回到未登录态。
setApiErrorHandler((err) => {
  if (!err) return
  if (err.status === 503 && err.code === 'maintenance') {
    state.maintenance = err.message || '站点维护中，请稍后再来'
  } else if (err.status === 401 && state.user) {
    setUser(null)
  }
})

loadSettings()
