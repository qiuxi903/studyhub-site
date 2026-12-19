import { reactive, computed, watch } from 'vue'
import { api } from './api'
import { state, toast } from './store'
import { settings } from './settings'

// 全局番茄钟：状态在模块级维护，切换页面不中断；时长来自个人设置；
// 计时以时间戳为准（后台标签页被节律、锁屏回来都不会走慢）。
// APP 内由原生前台服务 + 系统闹钟接管（熄屏也会响铃），原生通过 window.__shPomo 回调这里。
const POMO_KEY = 'sh_pomo_v1'

export const pomo = reactive({
  mode: 'focus', // focus | short | long
  running: false,
  left: 25 * 60, // 剩余秒数（运行中由 endAt 推算）
  endAt: 0, // 运行中：本阶段结束的时间戳
  startedAt: 0, // 本阶段开始时间（用于记录）
  cycle: 0, // 本轮已完成几个番茄钟（满 longEvery 后清零）
  todayDone: 0,
  todayMinutes: 0,
  todayKey: '',
})

let timer = null
let handledEnd = -1 // 已结算过的 endAt，避免原生与网页两边重复结算
let wakeLock = null
let titleTimer = null
let originTitle = ''
let soundOK = false

export const pomoTotal = computed(() => pomoDuration(pomo.mode))
export const pomoPct = computed(() => Math.min(1, Math.max(0, 1 - pomo.left / pomoTotal.value)))
export const pomoRing = computed(() => {
  const r = 100
  const c = 2 * Math.PI * r
  return { r, c, offset: c * (1 - pomoPct.value) }
})
export const pomoStateText = computed(() => {
  if (pomo.running) return pomo.mode === 'focus' ? '专注中…' : '休息中…'
  if (pomo.left <= 0) return '已完成'
  return pomo.left === pomoTotal.value ? '准备开始' : '已暂停'
})

function pomoDuration(mode) {
  const m = mode === 'focus' ? settings.pomoFocus : mode === 'short' ? settings.pomoShort : settings.pomoLong
  return Math.max(1, Number(m) || 25) * 60
}

function todayKey() {
  const d = new Date()
  return `${d.getFullYear()}-${d.getMonth() + 1}-${d.getDate()}`
}

function native() {
  const n = window.StudyHubAndroid
  return n && typeof n.pomoStart === 'function' ? n : null
}

function callNative(name, ...args) {
  const n = native()
  if (!n || typeof n[name] !== 'function') return null
  try {
    return n[name](...args)
  } catch {
    return null
  }
}

function persist() {
  try {
    localStorage.setItem(POMO_KEY, JSON.stringify({ ...pomo }))
  } catch {
    /* ignore */
  }
}

function restore() {
  try {
    const raw = JSON.parse(localStorage.getItem(POMO_KEY) || 'null')
    if (raw && raw.todayKey === todayKey()) {
      pomo.todayDone = raw.todayDone || 0
      pomo.todayMinutes = raw.todayMinutes || 0
    }
    if (raw && raw.mode) {
      pomo.mode = raw.mode
      pomo.cycle = raw.cycle || 0
      const total = pomoDuration(raw.mode)
      if (raw.running && raw.endAt) {
        // 刷新 / 回到站点：按时间戳续上（离开太久的情况由 finish 统一静默结算）
        pomo.startedAt = raw.startedAt || raw.endAt - total * 1000
        pomo.endAt = raw.endAt
        pomo.running = true
        syncLeft()
        ensureTimer()
      } else {
        pomo.left = raw.left > 0 ? Math.min(raw.left, total) : total
      }
    }
  } catch {
    /* ignore */
  }
  pomo.todayKey = todayKey()
  // APP 内：页面离线期间原生可能已到点结算、被用户结束，或原生仍在计时——先对齐
  pumpNative()
  syncNative()
  persist()
}

function syncLeft() {
  if (!pomo.running) return
  pomo.left = Math.max(0, Math.ceil((pomo.endAt - Date.now()) / 1000))
}

function ensureTimer() {
  if (!timer) timer = setInterval(tick, 250)
}

function stopTimer() {
  if (timer) clearInterval(timer)
  timer = null
}

// 钟声：基音 + 五度泛音叠成的铃音，连续响 3 下
function chime(base) {
  try {
    const Ctx = window.AudioContext || window.webkitAudioContext
    if (!Ctx) return
    const ctx = new Ctx()
    for (let i = 0; i < 3; i++) {
      const at = ctx.currentTime + i * 0.9
      for (const [freq, vol] of [
        [base, 0.16],
        [base * 1.5, 0.07],
      ]) {
        const osc = ctx.createOscillator()
        const gain = ctx.createGain()
        osc.type = 'sine'
        osc.frequency.value = freq
        gain.gain.setValueAtTime(0.0001, at)
        gain.gain.exponentialRampToValueAtTime(vol, at + 0.02)
        gain.gain.exponentialRampToValueAtTime(0.0001, at + 0.75)
        osc.connect(gain)
        gain.connect(ctx.destination)
        osc.start(at)
        osc.stop(at + 0.8)
      }
    }
    setTimeout(() => ctx.close().catch(() => {}), 3200)
  } catch {
    /* 音频不可用时忽略 */
  }
}

// 移动端要求用户手势之后才能出声：点「开始」时先解锁音频
function primeAudio() {
  if (soundOK) return
  try {
    const Ctx = window.AudioContext || window.webkitAudioContext
    if (!Ctx) return
    const ctx = new Ctx()
    ctx.resume().finally(() => ctx.close().catch(() => {}))
    soundOK = true
  } catch {
    /* ignore */
  }
}

async function requestWakeLock() {
  try {
    if ('wakeLock' in navigator && pomo.running) wakeLock = await navigator.wakeLock.request('screen')
  } catch {
    /* 不支持或被拒绝时忽略 */
  }
}

function releaseWakeLock() {
  try {
    if (wakeLock) wakeLock.release()
  } catch {
    /* ignore */
  }
  wakeLock = null
}

// 标签页在后台时闪烁标题提醒，回到页面自动恢复
function flashTitle(text) {
  stopFlash()
  if (!document.hidden) return
  originTitle = document.title
  let on = false
  titleTimer = setInterval(() => {
    document.title = on ? originTitle : text
    on = !on
  }, 1100)
}

function stopFlash() {
  if (titleTimer) clearInterval(titleTimer)
  titleTimer = null
  if (originTitle) {
    document.title = originTitle
    originTitle = ''
  }
}

function notify(title, body) {
  if (!settings.desktopNotify || state.isApp || !('Notification' in window) || Notification.permission !== 'granted') return
  try {
    const n = new Notification(title, { body, tag: 'sh-pomo', renotify: true })
    n.onclick = () => {
      window.focus()
      n.close()
    }
  } catch {
    /* ignore */
  }
}

export function pomoStart() {
  if (pomo.running) return
  primeAudio()
  if (pomo.left <= 0) pomo.left = pomoTotal.value
  pomo.startedAt = Date.now() - (pomoTotal.value - pomo.left) * 1000
  pomo.endAt = Date.now() + pomo.left * 1000
  pomo.running = true
  stopFlash()
  ensureTimer()
  requestWakeLock()
  callNative('pomoStart', pomo.mode, pomoTotal.value, pomo.left)
  persist()
}

function tick() {
  if (!pomo.running) return
  syncLeft()
  if (Date.now() >= pomo.endAt) {
    // APP 熄屏时交给原生精确闹钟结算：后台网页的计时器会被节律甚至冻结，
    // 原生的闹钟才准时，也才能像闹钟一样响铃（事件由 pumpNative 取回）
    if (native() && document.hidden) return
    finish(true)
  } else if (Math.floor(Date.now() / 1000) % 5 === 0) persist()
}

// complete=true 表示自然走完（计入记录）；false 表示手动跳过。silent=true 时不响铃不弹提示
// nativeEv：由原生到点结算时传入的事件；网页自己发现到点时也会先取一次原生事件，避免两边重复结算
function finish(complete, silent, nativeEv) {
  if (handledEnd === pomo.endAt) return
  let settled = nativeEv || null
  const rest = []
  if (!settled && native()) {
    for (const ev of takeNativeEvents()) {
      if (!settled && ev.event === 'finish' && samePhase(ev.endAt)) settled = ev
      else rest.push(ev)
    }
  }
  // 原生结算的阶段：响铃、震动由原生负责（用户点「我知道了」才停），上报归属见 owner
  const fromNative = !!settled
  handledEnd = pomo.endAt
  const wasMode = pomo.mode
  const wasEnd = pomo.endAt
  const startedAt = pomo.startedAt || wasEnd - pomoTotal.value * 1000
  // 离开太久（超过 1 小时）才结算：不再提醒，也不自动开始下一阶段
  const late = Date.now() - wasEnd > 3600000
  pomo.running = false
  pomo.left = 0
  stopTimer()
  releaseWakeLock()
  if (!fromNative) callNative('pomoStop')

  let nextAuto = false
  if (wasMode === 'focus') {
    const minutes = complete ? Math.round((wasEnd - startedAt) / 60000) : 0
    if (complete && minutes >= 1) {
      pomo.cycle += 1
      pomo.todayDone += 1
      pomo.todayMinutes += minutes
      // owner=native 表示页面不可见时原生已带着会话 Cookie 上报过了
      if (!(fromNative && settled.owner === 'native')) record(minutes, startedAt, wasEnd)
    }
    const long = pomo.cycle >= Math.max(2, Number(settings.longEvery) || 4)
    pomo.mode = long ? 'long' : 'short'
    if (long) pomo.cycle = 0
    nextAuto = !!settings.autoBreak
    if (!silent && !late) {
      const text = long ? `已连续完成 ${settings.longEvery} 个番茄钟，来个长休息` : '专注完成！休息一下'
      if (!fromNative) {
        chime(880)
        if (navigator.vibrate) navigator.vibrate([180, 120, 180, 120, 300])
      }
      flashTitle(`【专注完成】${text}`)
      notify('专注完成', `${text}（${Math.round(pomoDuration(pomo.mode) / 60)} 分钟）`)
      toast(text, 'ok', 3200)
    }
  } else {
    pomo.mode = 'focus'
    nextAuto = !!settings.autoFocus
    if (!silent && !late) {
      if (!fromNative) {
        chime(660)
        if (navigator.vibrate) navigator.vibrate([150, 100, 150])
      }
      flashTitle('【休息结束】开始下一个番茄钟')
      notify('休息结束', '准备好就开始下一个番茄钟吧')
      toast('休息结束，开始下一个番茄钟吧', 'ok', 3200)
    }
  }
  pomo.left = pomoDuration(pomo.mode)
  pomo.startedAt = 0
  persist()
  // 原生结算时，下一阶段等用户在响铃页点「我知道了」后再自动开始（见 dismiss 事件）
  if (nextAuto && !fromNative && !late) pomoStart()
  for (const ev of rest) applyNativeEvent(ev)
}

async function record(minutes, startedAt, endedAt) {
  if (!state.user) return
  try {
    await api('/me/pomodoro', {
      method: 'POST',
      body: { minutes, startedAt: new Date(startedAt).toISOString(), endedAt: new Date(endedAt).toISOString(), source: state.isApp ? 'app' : 'web' },
    })
  } catch {
    toast('本次专注未能同步到学习报告', 'error')
  }
}

export function pomoPause() {
  if (!pomo.running) return
  syncLeft()
  pomo.running = false
  handledEnd = pomo.endAt
  stopTimer()
  releaseWakeLock()
  callNative('pomoPause')
  persist()
}

export function pomoReset() {
  pomoPause()
  pomo.left = pomoTotal.value
  pomo.startedAt = 0
  stopFlash()
  persist()
}

export function pomoSkip() {
  if (pomo.left >= pomoTotal.value && !pomo.running) return
  finish(false)
}

export function pomoSwitch(mode) {
  if (pomo.running && pomo.left !== pomoTotal.value) {
    toast('先暂停或重置当前计时')
    return
  }
  pomoReset()
  pomo.mode = mode
  pomo.left = pomoDuration(mode)
  persist()
}

// 时长设置变化时，尚未开始的阶段跟随新时长
watch(
  () => [settings.pomoFocus, settings.pomoShort, settings.pomoLong],
  () => {
    if (!pomo.running && (pomo.left <= 0 || pomo.left === pomoTotal.value)) pomo.left = pomoDuration(pomo.mode)
  }
)

// ---- APP 内原生番茄钟（PomoService）协作 ----
// 分工：网页负责「开始 / 暂停」；页面可见时由网页自己计时、结算、上报；
// 页面熄屏 / 被冻结 / 被关闭时由原生精确闹钟结算——原生把事件追加进待处理队列，
// 网页回来后整批取走。两边靠事件里的 endAt（对应哪个阶段）和 owner（谁上报）对齐，不会重复结算或重复上报。

function nativeState() {
  const raw = callNative('pomoState')
  if (!raw) return null
  try {
    return JSON.parse(raw)
  } catch {
    return null
  }
}

// 取走原生当前全部待处理事件（原生侧取走即清除）
function takeNativeEvents() {
  const raw = callNative('pomoTakeEvent')
  if (!raw) return []
  try {
    const list = JSON.parse(raw)
    return Array.isArray(list) ? list.filter((ev) => ev && typeof ev.event === 'string') : []
  } catch {
    return []
  }
}

// 是否同一阶段：网页与原生各自计算的结束时间最多相差 1 秒左右
function samePhase(endAt) {
  const t = Number(endAt)
  return t > 0 && Math.abs(pomo.endAt - t) < 15000
}

function applyNativeEvent(ev) {
  if (ev.event === 'finish') {
    // 只结算原生实际计时的那一阶段：网页已经自己走完、或已经开始了下一阶段时不重复处理
    if (!pomo.running || !samePhase(ev.endAt)) return
    if (ev.mode && pomo.mode !== ev.mode) pomo.mode = ev.mode
    pomo.endAt = Number(ev.endAt)
    finish(true, false, ev)
  } else if (ev.event === 'stop') {
    // 用户在通知栏点了「结束」：当前阶段归零
    if (pomo.running && samePhase(ev.endAt)) pomoReset()
  } else if (ev.event === 'dismiss') {
    // 用户在原生响铃页点了「我知道了」：按设置自动开始下一阶段（太久以前的就不补了）
    if (Date.now() - (Number(ev.at) || 0) > 3600000) return
    if (!pomo.running && pomo.left === pomoTotal.value) {
      const auto = pomo.mode === 'focus' ? !!settings.autoFocus : !!settings.autoBreak
      if (auto) pomoStart()
    }
  }
}

export function pumpNative() {
  if (!native()) return
  for (const ev of takeNativeEvents()) applyNativeEvent(ev)
}

// 回到页面 / 页面重新加载：以原生状态为准对齐
function syncNative() {
  if (!native()) return
  const st = nativeState()
  if (!st) return
  if (st.running && !pomo.running && st.mode !== 'remind') {
    // 原生仍在计时而网页状态丢失：按原生的结束时间续上
    pomo.running = true
    if (st.mode) pomo.mode = st.mode
    pomo.endAt = Number(st.endAt) || Date.now() + st.left * 1000
    pomo.startedAt = Number(st.startedAt) || Date.now() - Math.max(0, (pomoDuration(pomo.mode) - st.left) * 1000)
    syncLeft()
    ensureTimer()
    persist()
  } else if (!st.running && pomo.running && !st.ringing && pomo.endAt > Date.now()) {
    // 网页在计时但原生没有（应用被系统清理后闹钟丢失）：重新交给原生接管
    callNative('pomoStart', pomo.mode, pomoTotal.value, Math.max(1, pomo.left))
  }
}

function onVisible() {
  if (document.hidden) return
  stopFlash()
  // 页面在后台时原生可能已经到点：先把事件取回来
  pumpNative()
  if (pomo.running) {
    requestWakeLock()
    syncLeft()
  }
  syncNative()
}

document.addEventListener('visibilitychange', onVisible)
// 原生持有待处理事件时调用（MainActivity 在收到通知 / 回到前台时触发）
window.__shPomoPump = pumpNative
// 兼容直接推送事件的调用方式
window.__shPomo = (event, mode, endAt, recorded) => {
  if (typeof event === 'string') applyNativeEvent({ event, mode, endAt, owner: recorded ? 'native' : 'web' })
}
restore()
