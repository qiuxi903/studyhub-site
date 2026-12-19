<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { settings, updateSettings } from '../settings'
import { fmtTime } from '../utils'
import AppIcon from './AppIcon.vue'

const props = defineProps({
  src: { type: String, required: true },
  poster: { type: String, default: '' },
  title: { type: String, default: '' },
  startTime: { type: Number, default: 0 },
})

const emit = defineEmits(['progress', 'ready', 'play', 'pause', 'ended'])

const wrap = ref(null)
const video = ref(null)
const track = ref(null)
const surface = ref(null)

const playing = ref(false)
const ready = ref(false)
const buffering = ref(false)
const error = ref('')
const current = ref(0)
const duration = ref(0)
const buffered = ref(0)
const volume = ref(settings.volume)
const muted = ref(settings.muted)
const speed = ref(settings.speed)
const showControls = ref(true)
const seeking = ref(false)
const seekPreview = ref(0)
const hover = ref(null)
const fullscreen = ref(false)
const showSpeed = ref(false)
const pipSupported = ref(false)
const resumeHint = ref(false)
const ended = ref(false)
const brightness = ref(1)
const pill = ref('') // 手势提示（倍速 / 音量 / 亮度 / 滑动进度）
const flash = ref('') // 居中一闪而过的播放 / 暂停图标
const boost = ref(false) // 长按倍速进行中
const ripple = ref(null) // 双击快进的波纹
const isTouch = ref(false) // 最近一次手势是否来自触屏提示
const speeds = [0.5, 0.75, 1, 1.25, 1.5, 2]

let hideTimer = null
let resumeHintTimer = null
let clickTimer = null
let lastEmit = 0
let resumeApplied = false
let flashTimer = null
let pillTimer = null
let rippleSeq = 0

const skipSec = computed(() => Number(settings.skip) || 10)
const longPressSpeed = computed(() => Number(settings.longPressSpeed) || 2)

const playedPct = computed(() => {
  if (!duration.value || duration.value <= 0) return 0
  const t = seeking.value ? seekPreview.value * duration.value : current.value
  return Math.min(100, Math.max(0, (t / duration.value) * 100))
})
const bufferedPct = computed(() => {
  if (!duration.value || duration.value <= 0) return 0
  return Math.min(100, Math.max(playedPct.value, (buffered.value / duration.value) * 100))
})
const displayTime = computed(() => (seeking.value ? seekPreview.value * duration.value : current.value))
const controlsVisible = computed(() => showControls.value || !playing.value || seeking.value || showSpeed.value)
const tipPct = computed(() => (hover.value ? hover.value.ratio * 100 : 0))

function clamp(v, min, max) {
  return Math.min(max, Math.max(min, v))
}

function videoDuration() {
  const v = video.value
  if (duration.value && isFinite(duration.value) && duration.value > 0) return duration.value
  if (v && v.duration && isFinite(v.duration)) return v.duration
  return 0
}

// ---- 短暂提示 ----

function showPill(text, ms = 900) {
  pill.value = text
  if (pillTimer) clearTimeout(pillTimer)
  if (ms > 0) {
    pillTimer = setTimeout(() => {
      pill.value = ''
      pillTimer = null
    }, ms)
  }
}

function flashState(name) {
  flash.value = name
  if (flashTimer) clearTimeout(flashTimer)
  flashTimer = setTimeout(() => {
    flash.value = ''
    flashTimer = null
  }, 520)
}

function vibrate(ms) {
  try {
    if (navigator.vibrate) navigator.vibrate(ms)
  } catch {
    /* 不支持震动时忽略 */
  }
}

// ---- 进度上报 ----

function emitProgress(force = false) {
  const v = video.value
  if (!v || !ready.value) return
  const now = Date.now()
  if (!force && now - lastEmit < 4000) return
  lastEmit = now
  const pos = v.currentTime || 0
  const dur = videoDuration()
  if (dur <= 0 && pos <= 0) return
  emit('progress', { position: pos, duration: dur })
}

// ---- 控制栏显隐 ----

function showControlsTemporarily() {
  showControls.value = true
  if (hideTimer) clearTimeout(hideTimer)
  hideTimer = setTimeout(() => {
    hideTimer = null
    if (playing.value && !seeking.value && !showSpeed.value) showControls.value = false
  }, 2600)
}

function pokeControls() {
  if (playing.value) showControlsTemporarily()
  else showControls.value = true
}

function toggleControls() {
  showSpeed.value = false
  if (controlsVisible.value && playing.value) {
    showControls.value = false
    if (hideTimer) clearTimeout(hideTimer)
  } else {
    showControlsTemporarily()
  }
}

// ---- 播放控制 ----

function setRate(r) {
  speed.value = r
  const v = video.value
  if (v) v.playbackRate = r
}

async function play() {
  const v = video.value
  if (!v || error.value || !ready.value) return
  if (v.ended) {
    try {
      v.currentTime = 0
    } catch {
      /* ignore */
    }
  }
  try {
    await v.play()
  } catch {
    /* 浏览器可能因自动播放策略拒绝，忽略 */
  }
}

async function togglePlay() {
  const v = video.value
  if (!v || error.value || !ready.value) return
  showSpeed.value = false
  if (v.paused || v.ended) await play()
  else v.pause()
}

function onPlay() {
  playing.value = true
  buffering.value = false
  ended.value = false
  showControlsTemporarily()
  emit('play')
}

function onPause() {
  playing.value = false
  showControls.value = true
  if (hideTimer) {
    clearTimeout(hideTimer)
    hideTimer = null
  }
  emitProgress(true)
  emit('pause')
}

function onEnded() {
  playing.value = false
  ended.value = true
  showControls.value = true
  emitProgress(true)
  emit('ended')
}

function onLoadedMetadata() {
  const v = video.value
  if (!v) return
  const d = v.duration
  duration.value = d && isFinite(d) ? d : props.startTime || 0
  ready.value = true
  buffering.value = false
  if (!resumeApplied && props.startTime > 3 && duration.value > props.startTime + 3) {
    try {
      v.currentTime = props.startTime
      current.value = props.startTime
    } catch {
      /* ignore */
    }
    resumeApplied = true
    resumeHint.value = true
    if (resumeHintTimer) clearTimeout(resumeHintTimer)
    resumeHintTimer = setTimeout(() => {
      resumeHint.value = false
    }, 3400)
  }
  v.playbackRate = speed.value
  emit('ready', { duration: duration.value })
}

function onTimeUpdate() {
  const v = video.value
  if (!v) return
  if (!seeking.value) current.value = v.currentTime || 0
  emitProgress(false)
}

function onProgressEvt() {
  const v = video.value
  if (!v) return
  try {
    if (v.buffered && v.buffered.length) buffered.value = v.buffered.end(v.buffered.length - 1)
  } catch {
    /* ignore */
  }
}

function onError() {
  const v = video.value
  if (!v || !v.error) return
  ready.value = false
  buffering.value = false
  playing.value = false
  error.value = '视频加载失败，请检查网络后重试'
}

function retry() {
  const v = video.value
  if (!v) return
  error.value = ''
  ready.value = false
  buffering.value = true
  resumeApplied = false
  try {
    v.load()
  } catch {
    /* ignore */
  }
}

// ---- 进度条拖动 ----

function ratioFromEvent(e) {
  const rect = track.value.getBoundingClientRect()
  return clamp((e.clientX - rect.left) / rect.width, 0, 1)
}

function applyTime(target) {
  const v = video.value
  if (!v) return
  try {
    v.currentTime = target
    current.value = target
  } catch {
    /* ignore */
  }
  if (ended.value && target < videoDuration() - 1) ended.value = false
}

function onTrackDown(e) {
  if (!ready.value || !videoDuration()) return
  seeking.value = true
  seekPreview.value = ratioFromEvent(e)
  try {
    track.value.setPointerCapture(e.pointerId)
  } catch {
    /* ignore */
  }
}

function onTrackMove(e) {
  if (!track.value || !videoDuration()) return
  const ratio = ratioFromEvent(e)
  hover.value = { ratio, time: ratio * duration.value }
  if (seeking.value) seekPreview.value = ratio
}

function onTrackUp() {
  if (!seeking.value) return
  seeking.value = false
  const dur = videoDuration()
  if (dur > 0) applyTime(seekPreview.value * dur)
  emitProgress(true)
  pokeControls()
}

function onTrackLeave() {
  if (!seeking.value) hover.value = null
}

// ---- 快进 / 快退 ----

function seekBy(delta) {
  const v = video.value
  if (!v || !ready.value) return
  const dur = videoDuration()
  if (dur <= 0) return
  applyTime(clamp(v.currentTime + delta, 0, dur - 0.05))
  showPill((delta > 0 ? '+' : '') + delta + ' 秒', 700)
  pokeControls()
}

// ---- 音量 / 倍速 ----

function setVolume(val, remember = true) {
  const v = video.value
  const next = clamp(Number(val) || 0, 0, 1)
  volume.value = next
  muted.value = next === 0
  if (v) {
    v.volume = next
    v.muted = next === 0
  }
  if (remember) updateSettings({ volume: next, muted: next === 0 })
  pokeControls()
}

function onVolumeInput(e) {
  setVolume(e.target.value)
}

function toggleMute() {
  const v = video.value
  if (!v) return
  v.muted = !v.muted
  muted.value = v.muted
  if (!v.muted && v.volume === 0) {
    v.volume = 0.6
    volume.value = 0.6
  }
  updateSettings({ volume: volume.value, muted: muted.value })
  pokeControls()
}

function onVolumeChange() {
  const v = video.value
  if (!v) return
  muted.value = v.muted
  if (v.volume > 0) volume.value = v.volume
}

function pickSpeed(s) {
  showSpeed.value = false
  if (boost.value) return
  setRate(s)
  updateSettings({ speed: s })
  pokeControls()
}

// ---- 画中画 / 全屏 ----

async function togglePip() {
  const v = video.value
  if (!v || !pipSupported.value) return
  try {
    if (document.pictureInPictureElement) await document.exitPictureInPicture()
    else await v.requestPictureInPicture()
  } catch {
    /* ignore */
  }
}

async function toggleFullscreen() {
  try {
    if (document.fullscreenElement) {
      await document.exitFullscreen()
    } else if (wrap.value && wrap.value.requestFullscreen) {
      await wrap.value.requestFullscreen()
    } else if (video.value && video.value.webkitEnterFullscreen) {
      video.value.webkitEnterFullscreen()
    }
  } catch {
    /* ignore */
  }
}

function onFullscreenChange() {
  fullscreen.value = !!wrap.value && document.fullscreenElement === wrap.value
}

// ---- 视频区域手势：单击 / 双击 / 长按倍速 / 滑动调节 ----
// 手势层是覆盖在视频上的一层透明元素，所有触控都落在这里：
// 视频本身不接收事件，浏览器因此不会在长按时选中之、弹出系统菜单（即「蓝色选中」的来源）。

const g = {
  active: false,
  id: null,
  startX: 0,
  startY: 0,
  startTime: 0,
  moved: false,
  mode: '', // seek | vol | bright
  anchorY: 0,
  baseCurrent: 0,
  baseVolume: 0,
  baseBright: 1,
  wasPlaying: false,
  speedBefore: 1,
  lpTimer: null,
  lastApply: 0,
}
const tap = { at: 0, x: 0, controlsBefore: true }

function cancelLongPress() {
  if (g.lpTimer) {
    clearTimeout(g.lpTimer)
    g.lpTimer = null
  }
}

function onSurfaceDown(e) {
  if (e.button !== undefined && e.button !== 0) return
  if (!ready.value || error.value) return
  const v = video.value
  const rect = surface.value.getBoundingClientRect()
  isTouch.value = e.pointerType !== 'mouse'
  g.active = true
  g.id = e.pointerId
  g.startX = e.clientX
  g.startY = e.clientY
  g.rect = rect
  g.startTime = performance.now()
  g.moved = false
  g.mode = ''
  g.baseCurrent = v.currentTime || 0
  g.baseVolume = muted.value ? 0 : volume.value
  g.baseBright = brightness.value
  g.wasPlaying = playing.value
  try {
    surface.value.setPointerCapture(e.pointerId)
  } catch {
    /* ignore */
  }
  // 长按（按住不动 380ms）：临时倍速播放
  if (isTouch.value || e.pointerType === 'pen') {
    cancelLongPress()
    g.lpTimer = setTimeout(() => {
      g.lpTimer = null
      if (!g.active || g.moved) return
      startBoost()
    }, 380)
  }
}

function startBoost() {
  const v = video.value
  if (!v) return
  boost.value = true
  g.speedBefore = speed.value // 记住长按前的倍速，松手后还原
  setRate(longPressSpeed.value)
  showPill('倍速 ' + longPressSpeed.value + 'x 播放中', 0)
  vibrate(18)
  if (v.paused) play()
}

function endBoost() {
  if (!boost.value) return
  boost.value = false
  const back = g.speedBefore || 1
  setRate(back)
  if (pill.value.startsWith('倍速')) showPill('已恢复 ' + back + 'x', 800)
  // 长按前是暂停状态：松手后回到暂停
  if (!g.wasPlaying && video.value && !video.value.paused) video.value.pause()
}

function onSurfaceMove(e) {
  if (!g.active || e.pointerId !== g.id) return
  const dx = e.clientX - g.startX
  const dy = e.clientY - g.startY
  if (!g.moved && Math.hypot(dx, dy) > 12) {
    g.moved = true
    cancelLongPress()
    if (boost.value) endBoost()
  }
  if (!g.moved) return
  if (!g.mode) {
    const horizontal = Math.abs(dx) > Math.abs(dy) * 1.2 && Math.abs(dx) > 28
    const vertical = Math.abs(dy) > Math.abs(dx) * 1.2 && Math.abs(dy) > 22
    if (horizontal && settings.gestureSeek) {
      g.mode = 'seek'
      seeking.value = true
    } else if (vertical && isTouch.value) {
      g.mode = g.startX < g.rect.left + g.rect.width / 2 ? 'bright' : 'vol'
      g.anchorY = e.clientY
      g.baseVolume = muted.value ? 0 : volume.value
      g.baseBright = brightness.value
    } else {
      return
    }
  }
  if (g.mode === 'seek') {
    const dur = videoDuration()
    const target = clamp(g.baseCurrent + (dx / g.rect.width) * dur, 0, dur)
    seekPreview.value = dur > 0 ? target / dur : 0
    const delta = Math.round(target - g.baseCurrent)
    showPill(`${fmtTime(target)}${delta ? `  (${delta > 0 ? '+' : ''}${delta}秒)` : ''}`, 0)
    // 拖动过程中节流地真正跳转，松手时再落到最终位置
    const now = performance.now()
    if (now - g.lastApply > 260) {
      g.lastApply = now
      applyTime(target)
    }
  } else if (g.mode === 'vol') {
    const next = clamp(g.baseVolume - ((e.clientY - g.anchorY) / g.rect.height) * 1.6, 0, 1)
    setVolume(Math.round(next * 20) / 20)
    showPill(muted.value || next === 0 ? '已静音' : `音量 ${Math.round(next * 100)}%`, 0)
  } else if (g.mode === 'bright') {
    const next = clamp(g.baseBright - ((e.clientY - g.anchorY) / g.rect.height) * 2.2, 0.3, 1.6)
    brightness.value = Math.round(next * 20) / 20
    showPill(`亮度 ${Math.round((next / 1.6) * 100)}%`, 0)
  }
}

function onSurfaceUp(e) {
  if (!g.active || (e && e.pointerId !== g.id)) return
  const wasLongPress = boost.value
  cancelLongPress()
  if (wasLongPress) {
    endBoost()
    g.active = false
    return
  }
  if (g.mode === 'seek') {
    seeking.value = false
    applyTime(seekPreview.value * videoDuration())
    emitProgress(true)
    showPill(`已跳转到 ${fmtTime(current.value)}`, 900)
  } else if (g.mode) {
    showPill(pill.value, 700)
  } else if (!g.moved) {
    onTap(e)
  }
  g.mode = ''
  g.active = false
}

// 双击快进的波纹
function spawnRipple(x, y, forward) {
  ripple.value = { x, y, forward, key: ++rippleSeq }
}

function onTap(e) {
  const now = performance.now()
  const quick = now - tap.at < 300 && Math.abs(e.clientX - tap.x) < 80
  const zone = (e.clientX - g.rect.left) / g.rect.width
  if (quick) {
    tap.at = 0
    if (!isTouch.value || zone < 0.36 || zone > 0.64) {
      // 双击两侧：快退 / 快进
      const forward = zone >= 0.64
      seekBy(forward ? skipSec.value : -skipSec.value)
      spawnRipple(e.clientX - g.rect.left, e.clientY - g.rect.top, forward)
    } else {
      // 双击中间：切换全屏
      toggleFullscreen()
    }
    // 双击的第二下不再翻转控制栏 / 播放状态：恢复到双击前的状态
    if (clickTimer) {
      clearTimeout(clickTimer)
      clickTimer = null
    }
    if (tap.controlsBefore) {
      if (playing.value) showControlsTemporarily()
    } else {
      showControls.value = false
      if (hideTimer) clearTimeout(hideTimer)
    }
    return
  }
  tap.at = now
  tap.x = e.clientX
  tap.controlsBefore = showControls.value
  if (!isTouch.value) {
    // 鼠标：单击播放 / 暂停（留出双击窗口）
    if (clickTimer) clearTimeout(clickTimer)
    clickTimer = setTimeout(() => {
      clickTimer = null
      togglePlay()
      flashState(video.value && video.value.paused ? 'pause' : 'play')
    }, 240)
    return
  }
  // 触屏：单击切换控制栏，立即响应
  toggleControls()
}

// ---- 键盘 ----

function onKeydown(e) {
  const v = video.value
  if (!v) return
  const k = e.key.toLowerCase()
  if (k === ' ' || k === 'k') {
    e.preventDefault()
    togglePlay()
    flashState(v.paused ? 'pause' : 'play')
  } else if (k === 'arrowleft') {
    e.preventDefault()
    seekBy(-skipSec.value)
  } else if (k === 'arrowright') {
    e.preventDefault()
    seekBy(skipSec.value)
  } else if (k === 'j') {
    seekBy(-10)
  } else if (k === 'l') {
    seekBy(10)
  } else if (k === 'arrowup') {
    e.preventDefault()
    setVolume(volume.value + 0.1)
    showPill(muted.value ? '已静音' : `音量 ${Math.round(volume.value * 100)}%`, 900)
  } else if (k === 'arrowdown') {
    e.preventDefault()
    setVolume(volume.value - 0.1)
    showPill(muted.value || volume.value === 0 ? '已静音' : `音量 ${Math.round(volume.value * 100)}%`, 900)
  } else if (k === 'm') {
    toggleMute()
  } else if (k === 'f') {
    toggleFullscreen()
  } else if (k === 'escape') {
    showSpeed.value = false
  } else if (k >= '0' && k <= '9') {
    const dur = videoDuration()
    if (dur > 0 && ready.value) {
      applyTime(Math.min((dur * Number(k)) / 10, dur - 0.05))
      pokeControls()
    }
  }
}

function onVisibilityChange() {
  if (document.hidden) emitProgress(true)
}

watch(
  () => props.src,
  () => {
    error.value = ''
    ready.value = false
    playing.value = false
    ended.value = false
    buffering.value = true
    current.value = 0
    duration.value = 0
    buffered.value = 0
    hover.value = null
    seeking.value = false
    showSpeed.value = false
    resumeHint.value = false
    resumeApplied = false
    lastEmit = 0
    const v = video.value
    if (v) {
      try {
        v.load()
      } catch {
        /* ignore */
      }
      v.playbackRate = speed.value
    }
  }
)

onMounted(() => {
  const v = video.value
  pipSupported.value = !!(document.pictureInPictureEnabled && v && typeof v.requestPictureInPicture === 'function')
  document.addEventListener('fullscreenchange', onFullscreenChange)
  document.addEventListener('visibilitychange', onVisibilityChange)
  if (v) {
    v.volume = volume.value
    v.muted = muted.value
    v.playbackRate = speed.value
  }
})

onBeforeUnmount(() => {
  emitProgress(true)
  if (hideTimer) clearTimeout(hideTimer)
  if (resumeHintTimer) clearTimeout(resumeHintTimer)
  if (clickTimer) clearTimeout(clickTimer)
  if (flashTimer) clearTimeout(flashTimer)
  if (pillTimer) clearTimeout(pillTimer)
  cancelLongPress()
  document.removeEventListener('fullscreenchange', onFullscreenChange)
  document.removeEventListener('visibilitychange', onVisibilityChange)
})

// 供父组件调用：知识点要点跳转到对应时间点并继续播放。
defineExpose({
  seekTo(t) {
    if (!ready.value) return
    applyTime(t)
    showControlsTemporarily()
    play()
  },
  replay() {
    applyTime(0)
    play()
  },
})
</script>

<template>
  <div
    ref="wrap"
    class="player"
    :class="{ 'is-fullscreen': fullscreen, 'controls-hidden': !controlsVisible, 'is-playing': playing, 'is-boosting': boost, 'is-touch': isTouch }"
    tabindex="0"
    role="region"
    :aria-label="title ? `视频播放器：${title}` : '视频播放器'"
    @pointermove="pokeControls"
    @keydown="onKeydown"
    @contextmenu.prevent
  >
    <video
      ref="video"
      class="player-video"
      :style="{ filter: brightness !== 1 ? `brightness(${brightness})` : '' }"
      :src="src"
      :poster="poster"
      playsinline
      preload="metadata"
      webkit-playsinline
      x5-playsinline
      @play="onPlay"
      @pause="onPause"
      @ended="onEnded"
      @waiting="buffering = true"
      @playing="buffering = false"
      @canplay="buffering = false"
      @loadedmetadata="onLoadedMetadata"
      @durationchange="duration = video && isFinite(video.duration) ? video.duration : duration"
      @timeupdate="onTimeUpdate"
      @progress="onProgressEvt"
      @error="onError"
      @volumechange="onVolumeChange"
    ></video>

    <!-- 手势层：接管视频区域的全部指针事件 -->
    <div
      ref="surface"
      class="player-surface"
      :class="{ 'is-inert': !ready || !!error }"
      @pointerdown="onSurfaceDown"
      @pointermove="onSurfaceMove"
      @pointerup="onSurfaceUp"
      @pointercancel="onSurfaceUp"
      @selectstart.prevent
    ></div>

    <div class="player-top-gradient"></div>

    <div v-if="title" class="player-top">
      <div class="player-title">{{ title }}</div>
    </div>

    <!-- 加载中 -->
    <div v-if="!ready && !error" class="player-spinner"><span class="spinner"></span></div>

    <!-- 缓冲中 -->
    <div v-if="buffering && playing && ready && !error" class="player-spinner"><span class="spinner"></span></div>

    <!-- 暂停时的大播放按钮 -->
    <div v-if="ready && !playing && !error && !ended" class="player-center" @pointerdown.stop @click.stop="togglePlay">
      <button class="big-play" type="button" aria-label="播放">
        <AppIcon name="play" :size="34" />
      </button>
    </div>

    <!-- 播放结束：下一个知识点 -->
    <div v-if="ended && !error" class="player-ended">
      <slot name="ended">
        <button class="big-play" type="button" aria-label="重新播放" @click.stop="togglePlay">
          <AppIcon name="retry" :size="30" />
        </button>
      </slot>
    </div>

    <!-- 错误态 -->
    <div v-if="error" class="player-error">
      <AppIcon name="info" :size="30" />
      <p>{{ error }}</p>
      <button class="btn btn-primary btn-sm" type="button" @click.stop="retry">
        <AppIcon name="retry" :size="15" /> 重新加载
      </button>
    </div>

    <!-- 续播提示 -->
    <transition name="fade">
      <div v-if="resumeHint" class="player-hint">已从上次观看位置继续播放</div>
    </transition>

    <!-- 手势提示 / 状态闪烁 / 双击波纹 -->
    <transition name="fade">
      <div v-if="pill" class="gesture-pill" :class="{ boost }">
        <AppIcon v-if="boost" name="fastForward" :size="18" />
        {{ pill }}
      </div>
    </transition>
    <span v-if="flash" :key="flash + current" class="state-flash">
        <AppIcon :name="flash" :size="38" />
      </span>
    <span v-if="ripple" :key="ripple.key" class="tap-ripple" :style="{ left: ripple.x + 'px', top: ripple.y + 'px' }">
        <AppIcon :name="ripple.forward ? 'fastForward' : 'rewind'" :size="34" />
        <b>{{ ripple.forward ? '' : '-' }}{{ skipSec }} 秒</b>
      </span>

    <!-- 底部控制栏 -->
    <div class="player-bottom-gradient"></div>
    <div class="player-controls" @pointerdown.stop @click.stop>
      <div
        ref="track"
        class="progress-track"
        :class="{ 'is-dragging': seeking }"
        role="slider"
        aria-label="播放进度"
        :aria-valuemin="0"
        :aria-valuemax="Math.round(duration)"
        :aria-valuenow="Math.round(displayTime)"
        @pointerdown="onTrackDown"
        @pointermove="onTrackMove"
        @pointerup="onTrackUp"
        @pointercancel="onTrackUp"
        @pointerleave="onTrackLeave"
      >
        <div class="progress-buffer" :style="{ width: bufferedPct + '%' }"></div>
        <div class="progress-played" :style="{ width: playedPct + '%' }"></div>
        <div class="progress-thumb" :style="{ left: playedPct + '%' }"></div>
        <div v-if="hover" class="progress-tip" :style="{ left: tipPct + '%' }">{{ fmtTime(hover.time) }}</div>
      </div>

      <div class="controls-row">
        <button class="ctrl-btn" type="button" :aria-label="playing ? '暂停' : '播放'" :title="playing ? '暂停 (空格)' : '播放 (空格)'" @click="togglePlay">
          <AppIcon :name="playing ? 'pause' : 'play'" :size="20" />
        </button>
        <button class="ctrl-btn ctrl-skip" type="button" :aria-label="`快退 ${skipSec} 秒`" @click="seekBy(-skipSec)">
          <AppIcon name="rewind" :size="19" />
        </button>
        <button class="ctrl-btn ctrl-skip" type="button" :aria-label="`快进 ${skipSec} 秒`" @click="seekBy(skipSec)">
          <AppIcon name="fastForward" :size="19" />
        </button>
        <span class="time-label">
          {{ fmtTime(displayTime) }}<span class="time-sep">/</span><span class="time-total">{{ fmtTime(duration) }}</span>
        </span>

        <div class="ctrl-spacer"></div>

        <div class="speed-wrap">
          <button class="ctrl-btn speed-btn" :class="{ boost }" type="button" aria-label="播放倍速" @click.stop="showSpeed = !showSpeed">
            {{ boost ? longPressSpeed : speed }}x
          </button>
          <transition name="fade">
            <div v-if="showSpeed" class="speed-menu" @click.stop>
              <button v-for="s in speeds" :key="s" type="button" :class="{ active: s === speed }" @click="pickSpeed(s)">
                <span>{{ s }}x</span>
                <AppIcon v-if="s === speed" name="check" :size="14" />
              </button>
            </div>
          </transition>
        </div>

        <div class="volume-wrap">
          <button class="ctrl-btn" type="button" :aria-label="muted || volume === 0 ? '取消静音' : '静音'" title="静音 (M)" @click="toggleMute">
            <AppIcon :name="muted || volume === 0 ? 'volumeMute' : 'volume'" :size="20" />
          </button>
          <input
            class="volume-slider"
            type="range"
            min="0"
            max="1"
            step="0.05"
            :value="muted ? 0 : volume"
            aria-label="音量"
            @input="onVolumeInput"
          />
        </div>

        <button v-if="pipSupported" class="ctrl-btn" type="button" aria-label="画中画" title="画中画" @click="togglePip">
          <AppIcon name="pip" :size="20" />
        </button>

        <button class="ctrl-btn" type="button" :aria-label="fullscreen ? '退出全屏' : '全屏'" :title="fullscreen ? '退出全屏 (F)' : '全屏 (F)'" @click="toggleFullscreen">
          <AppIcon :name="fullscreen ? 'exitFullscreen' : 'fullscreen'" :size="20" />
        </button>
      </div>
    </div>

    <!-- 控制栏隐藏时的细进度条 -->
    <div v-if="ready && !controlsVisible && !seeking" class="mini-progress">
      <i :style="{ width: bufferedPct + '%' }" class="mini-buffer"></i>
      <i :style="{ width: playedPct + '%' }" class="mini-played"></i>
    </div>
  </div>
</template>

<style scoped>
.player:fullscreen {
  width: 100vw;
  height: 100vh;
  aspect-ratio: auto;
  border-radius: 0;
  background: #000;
}
.player:fullscreen .player-video {
  width: 100%;
  height: 100%;
}
.player:focus-visible {
  box-shadow: 0 0 0 2px rgba(139, 92, 246, 0.75);
}
</style>
