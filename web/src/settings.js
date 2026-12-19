import { reactive } from 'vue'
import { api } from './api'

// 个人设置：未登录时保存在本机 localStorage；登录后以云端为准，多端自动同步。
// 字段与后端 UserSettings 一一对应（扁平结构）。
export const DEFAULT_SETTINGS = Object.freeze({
  // 播放
  speed: 1, // 默认倍速
  autoNext: true, // 播完自动播下一个
  skip: 10, // 双击 / 按键快进秒数
  longPressSpeed: 2, // 长按视频的临时倍速
  volume: 1,
  muted: false,
  gestureSeek: true, // 触屏左右滑动调节进度
  // 显示
  compact: false, // 紧凑模式
  reduceMotion: false, // 减少动效
  fontScale: 'normal', // small | normal | large
  homeAds: true, // 首页悬浮广告
  // 通知
  pomoSound: true, // 番茄钟提示音
  desktopNotify: false, // 桌面通知
  updateRemind: true, // 新版本提醒
  // 番茄钟（分钟）
  pomoFocus: 25,
  pomoShort: 5,
  pomoLong: 15,
  longEvery: 4, // 每几个番茄钟一次长休息
  autoBreak: true, // 专注结束自动开始休息
  autoFocus: false, // 休息结束自动开始专注
})

const KEY = 'sh_settings_v1'
const CUSTOM_KEY = 'sh_settings_custom_v1'
// 这些字段有「站点默认值」（管理后台可改）：用户没主动改过时，始终跟随站点默认值
const SITE_KEYS = { pomoFocus: 'focus', pomoShort: 'short', pomoLong: 'long', longEvery: 'longEvery' }
export const settings = reactive({ ...DEFAULT_SETTINGS })

let custom = new Set()
try {
  const list = JSON.parse(localStorage.getItem(CUSTOM_KEY) || '[]')
  if (Array.isArray(list)) custom = new Set(list)
} catch {
  /* ignore */
}
function persistCustom() {
  try {
    localStorage.setItem(CUSTOM_KEY, JSON.stringify([...custom]))
  } catch {
    /* ignore */
  }
}

// applySiteDefaults 用站点默认值（/api/site 的 pomo）覆盖用户没改过的番茄钟时长
export function applySiteDefaults(pomo) {
  if (!pomo) return
  const patch = {}
  for (const [key, src] of Object.entries(SITE_KEYS)) {
    if (!custom.has(key) && Number(pomo[src]) > 0) patch[key] = Number(pomo[src])
  }
  if (Object.keys(patch).length) Object.assign(settings, patch)
}

const NUM_KEYS = ['speed', 'skip', 'longPressSpeed', 'volume', 'pomoFocus', 'pomoShort', 'pomoLong', 'longEvery']
const BOOL_KEYS = ['autoNext', 'muted', 'gestureSeek', 'compact', 'reduceMotion', 'homeAds', 'pomoSound', 'desktopNotify', 'updateRemind', 'autoBreak', 'autoFocus']

// normalize 丢弃未知字段并纠正类型，避免脏数据破坏页面。
export function normalize(raw) {
  const out = { ...DEFAULT_SETTINGS }
  if (!raw || typeof raw !== 'object') return out
  for (const k of NUM_KEYS) {
    const v = Number(raw[k])
    if (Number.isFinite(v)) out[k] = v
  }
  for (const k of BOOL_KEYS) out[k] = !!raw[k]
  if (['small', 'normal', 'large'].includes(raw.fontScale)) out.fontScale = raw.fontScale
  return out
}

function persist() {
  try {
    localStorage.setItem(KEY, JSON.stringify(settings))
  } catch {
    /* 存储不可用时忽略 */
  }
}

// applySettings 把显示类设置立刻作用到页面上。
export function applySettings(s = settings) {
  const html = document.documentElement
  html.dataset.font = s.fontScale || 'normal'
  html.classList.toggle('reduce-motion', !!s.reduceMotion)
  html.classList.toggle('compact', !!s.compact)
}

export function loadSettings() {
  let raw = null
  try {
    raw = JSON.parse(localStorage.getItem(KEY) || 'null')
  } catch {
    /* ignore */
  }
  Object.assign(settings, normalize(raw))
  applySettings()
  return settings
}

let cloud = false
let cloudTimer = null
let dirty = false

// setCloudSync 由登录状态驱动：登录后改动会自动同步到云端。
export function setCloudSync(on) {
  cloud = on
  if (on && dirty) scheduleCloudSave()
}

function scheduleCloudSave() {
  dirty = true
  if (!cloud) return
  if (cloudTimer) clearTimeout(cloudTimer)
  cloudTimer = setTimeout(() => {
    cloudTimer = null
    api('/me/settings', { method: 'PUT', body: { ...settings } })
      .then(() => {
        dirty = false
      })
      .catch(() => {
        /* 网络异常时保留脏标记，下次改动会重试 */
      })
  }, 600)
}

// updateSettings 修改设置：立即生效 + 本地保存 +（已登录）同步云端。
export function updateSettings(patch) {
  Object.assign(settings, normalize({ ...settings, ...patch }))
  let touched = false
  for (const key of Object.keys(SITE_KEYS)) {
    if (key in patch && !custom.has(key)) {
      custom.add(key)
      touched = true
    }
  }
  if (touched) persistCustom()
  applySettings()
  persist()
  scheduleCloudSave()
}

// syncFromCloud 登录后拉取云端设置。从未保存过时，把本机的个性化设置上传，作为该账号的初始设置。
export async function syncFromCloud() {
  if (!cloud) return
  try {
    const data = await api('/me/settings')
    if (!data) return
    if (data.saved) {
      // 没主动改过的番茄钟时长不跟云端走，继续跟随站点默认值
      const keep = {}
      for (const key of Object.keys(SITE_KEYS)) if (!custom.has(key)) keep[key] = settings[key]
      Object.assign(settings, normalize(data.settings))
      Object.assign(settings, keep)
      applySettings()
      persist()
    } else {
      scheduleCloudSave()
    }
  } catch {
    /* 拉取失败时继续使用本机设置 */
  }
}
