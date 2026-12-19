<script setup>
import { computed, ref, watch } from 'vue'
import { state, appVersion } from '../store'
import { settings } from '../settings'
import AppIcon from './AppIcon.vue'

// APP 更新提醒：用客户端 UA 里的版本号与后台发布的「最新版本 / 最低版本」比对。
// 低于最低版本 → 强制更新（不可关闭）；低于最新版本 → 每天最多提醒一次，可稍后再说。
const KEY = 'sh_update_snooze_v1'
const visible = ref(false)
const snoozed = ref(read())

function read() {
  try {
    return JSON.parse(localStorage.getItem(KEY) || '{}') || {}
  } catch {
    return {}
  }
}

function today() {
  const d = new Date()
  return `${d.getFullYear()}-${d.getMonth() + 1}-${d.getDate()}`
}

// 版本号比较：a<b 返回负数
function cmp(a, b) {
  const pa = String(a || '0').split('.').map(Number)
  const pb = String(b || '0').split('.').map(Number)
  for (let i = 0; i < Math.max(pa.length, pb.length); i++) {
    const x = pa[i] || 0
    const y = pb[i] || 0
    if (x !== y) return x - y
  }
  return 0
}

const app = computed(() => (state.siteInfo && state.siteInfo.app) || null)
const inApp = state.isApp && !!appVersion
const force = computed(() => !!(inApp && app.value && cmp(appVersion, app.value.min) < 0))
const hasUpdate = computed(() => !!(inApp && app.value && cmp(appVersion, app.value.latest) < 0))

watch(
  [app, hasUpdate, force],
  () => {
    if (force.value) {
      visible.value = true
      return
    }
    if (!hasUpdate.value || !settings.updateRemind) return
    const key = `${appVersion}→${app.value.latest}`
    visible.value = snoozed.value[key] !== today()
  },
  { immediate: true }
)

function later() {
  if (!app.value) return
  snoozed.value = { ...snoozed.value, [`${appVersion}→${app.value.latest}`]: today() }
  try {
    localStorage.setItem(KEY, JSON.stringify(snoozed.value))
  } catch {
    /* ignore */
  }
  visible.value = false
}

function download() {
  // APK 内：下载链接交给系统的 DownloadManager（原生侧下载完成后会提示安装）
  if (!state.isApp) visible.value = false
}
</script>

<template>
  <teleport to="body">
    <transition name="fade">
      <div v-if="visible && app" class="modal-mask" @click.self="!force && (visible = false)">
        <div class="ann-pop update-pop" role="dialog" aria-modal="true" aria-label="版本更新">
          <span class="ann-pop-icon"><AppIcon name="retry" :size="24" /></span>
          <h2>{{ force ? '需要更新到新版本' : '发现新版本 v' + app.latest }}</h2>
          <p class="update-pop-sub">
            当前版本 <b>v{{ appVersion }}</b>{{ force ? '，版本过旧，请更新后继续使用' : '，更新后体验更好' }}
          </p>
          <ul v-if="app.notes && app.notes.length" class="update-notes">
            <li v-for="n in app.notes" :key="n"><AppIcon name="check" :size="14" class="li-dot" /><span>{{ n }}</span></li>
          </ul>
          <a v-if="app.downloadUrl" class="btn btn-primary btn-block" :href="app.downloadUrl" @click="download">
            <AppIcon name="download" :size="17" /> 立即更新
          </a>
          <button v-if="!force" class="btn btn-ghost btn-block" type="button" @click="later">稍后再说</button>
        </div>
      </div>
    </transition>
  </teleport>
</template>
