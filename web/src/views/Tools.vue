<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { state, loadHome, toast } from '../store'
import { settings } from '../settings'
import { pomo, pomoTotal, pomoRing, pomoStateText, pomoStart, pomoPause, pomoReset, pomoSkip, pomoSwitch } from '../pomodoro'
import AppIcon from '../components/AppIcon.vue'
import SettingsPanel from '../components/SettingsPanel.vue'
import { fmtTime } from '../utils'

const route = useRoute()
const router = useRouter()

const tabs = [
  { key: 'formulas', label: '公式速查', icon: 'sigma' },
  { key: 'pomo', label: '番茄专注', icon: 'timer' },
  { key: 'countdown', label: '高考倒计时', icon: 'calendar' },
]
const validTabs = ['formulas', 'pomo', 'countdown']
const tab = ref(validTabs.includes(String(route.query.tab)) ? String(route.query.tab) : 'formulas')

function switchTab(key) {
  tab.value = key
  router.replace({ path: '/tools', query: key === 'formulas' ? {} : { tab: key } })
}

watch(
  () => route.query.tab,
  (v) => {
    const next = validTabs.includes(String(v)) ? String(v) : 'formulas'
    if (next !== tab.value) tab.value = next
  }
)

// ---------------- 公式速查 ----------------
const formulas = ref([])
const categories = ref([])
const cat = ref('全部')
const kw = ref('')
const formulasLoading = ref(true)
const formulasError = ref('')

const filteredFormulas = computed(() => {
  const k = kw.value.trim().toLowerCase()
  return formulas.value.filter((f) => {
    if (cat.value !== '全部' && f.category !== cat.value) return false
    if (k && !`${f.name} ${f.expr} ${f.note} ${f.category}`.toLowerCase().includes(k)) return false
    return true
  })
})

async function loadFormulas() {
  formulasLoading.value = true
  formulasError.value = ''
  try {
    const res = await api('/formulas')
    formulas.value = res.formulas || []
    categories.value = ['全部', ...(res.categories || [])]
  } catch (e) {
    formulasError.value = e.message || '公式加载失败'
  } finally {
    formulasLoading.value = false
  }
}

async function copyFormula(f) {
  const text = `${f.name}：${f.expr}${f.note ? '（' + f.note + '）' : ''}`
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
      toast('已复制到剪贴板', 'ok')
      return
    }
  } catch {
    /* 降级到 execCommand */
  }
  try {
    const ta = document.createElement('textarea')
    ta.value = text
    ta.style.position = 'fixed'
    ta.style.opacity = '0'
    document.body.appendChild(ta)
    ta.select()
    const ok = document.execCommand('copy')
    ta.remove()
    toast(ok ? '已复制到剪贴板' : '复制失败，请手动选择复制', ok ? 'ok' : 'error')
  } catch {
    toast('复制失败，请手动选择复制', 'error')
  }
}

// ---------------- 番茄专注 ----------------
// 计时逻辑在 src/pomodoro.js（全局单例，切换页面不中断），这里只负责界面。
const showPomoSettings = ref(false)

// ---------------- 高考倒计时 ----------------
const now = ref(Date.now())
let clockTimer = null

const examTime = computed(() => {
  const t = new Date(state.site.countdown + 'T09:00:00')
  if (Number.isNaN(t.getTime())) return new Date(Date.now() + 86400000)
  if (t.getTime() <= now.value) t.setFullYear(t.getFullYear() + 1)
  return t
})
const cd = computed(() => {
  const diff = Math.max(0, examTime.value.getTime() - now.value)
  return {
    d: Math.floor(diff / 86400000),
    h: Math.floor((diff % 86400000) / 3600000),
    m: Math.floor((diff % 3600000) / 60000),
    s: Math.floor((diff % 60000) / 1000),
  }
})
const examDateText = computed(() => {
  const t = examTime.value
  return `${t.getFullYear()} 年 ${t.getMonth() + 1} 月 ${t.getDate()} 日 09:00`
})

onMounted(() => {
  loadHome().catch(() => {})
  loadFormulas()
  clockTimer = setInterval(() => {
    now.value = Date.now()
  }, 1000)
})

onBeforeUnmount(() => {
  if (clockTimer) clearInterval(clockTimer)
})
</script>

<template>
  <div class="page">
    <div class="container">
      <section class="page-hero">
        <div class="page-hero-inner">
          <span class="page-kicker"><AppIcon name="tools" :size="13" /> 学科工具</span>
          <h1 class="page-title">学科工具</h1>
          <p class="page-desc">公式速查、番茄专注计时器与高考倒计时——学习时需要的小工具都放在这里。</p>
        </div>
      </section>

      <div class="tabs" role="tablist">
        <button
          v-for="t in tabs"
          :key="t.key"
          type="button"
          :class="{ active: tab === t.key }"
          @click="switchTab(t.key)"
        >
          <AppIcon :name="t.icon" :size="16" /> {{ t.label }}
        </button>
      </div>

      <!-- 公式速查 -->
      <section v-if="tab === 'formulas'" class="panel tool-panel">
        <div class="formula-search">
          <AppIcon name="search" :size="16" />
          <input v-model="kw" type="search" placeholder="搜索公式名称或表达式，如：导数、sin、E = …" aria-label="搜索公式" />
        </div>
        <div class="chip-row">
          <button
            v-for="c in categories"
            :key="c"
            type="button"
            class="chip"
            :class="{ active: cat === c }"
            @click="cat = c"
          >{{ c }}</button>
        </div>

        <div v-if="formulasLoading" class="page-loading" style="min-height: 20vh"><span class="spinner"></span></div>
        <div v-else-if="formulasError" class="empty-state">
          <div class="empty-icon"><AppIcon name="wifi" :size="26" /></div>
          <div class="empty-title">{{ formulasError }}</div>
          <button class="btn btn-primary btn-sm" type="button" @click="loadFormulas">重试</button>
        </div>
        <div v-else-if="!filteredFormulas.length" class="empty-state">
          <div class="empty-icon"><AppIcon name="sigma" :size="26" /></div>
          <div class="empty-title">没有匹配的公式，换个关键词试试</div>
        </div>
        <div v-else class="formula-grid">
          <div v-for="f in filteredFormulas" :key="f.id" class="formula-card">
            <div class="formula-head">
              <span class="formula-name">{{ f.name }}</span>
              <button class="formula-copy" type="button" @click="copyFormula(f)">
                <AppIcon name="copy" :size="13" /> 复制
              </button>
            </div>
            <div class="formula-expr">{{ f.expr }}</div>
            <div class="formula-note">{{ f.category }} · {{ f.note }}</div>
          </div>
        </div>
      </section>

      <!-- 番茄专注 -->
      <section v-else-if="tab === 'pomo'" class="panel tool-panel">
        <div class="pomodoro">
          <div class="chip-row" style="justify-content: center">
            <button type="button" class="chip" :class="{ active: pomo.mode === 'focus' }" @click="pomoSwitch('focus')"><AppIcon name="timer" :size="14" /> 专注 {{ settings.pomoFocus }} 分钟</button>
            <button type="button" class="chip" :class="{ active: pomo.mode === 'short' }" @click="pomoSwitch('short')"><AppIcon name="coffee" :size="14" /> 休息 {{ settings.pomoShort }} 分钟</button>
            <button type="button" class="chip" :class="{ active: pomo.mode === 'long' }" @click="pomoSwitch('long')"><AppIcon name="coffee" :size="14" /> 长休息 {{ settings.pomoLong }} 分钟</button>
            <button type="button" class="chip chip-btn" aria-label="调整番茄钟设置" @click="showPomoSettings = true"><AppIcon name="settings" :size="14" /> 调整</button>
          </div>

          <div class="pomo-rounds" aria-label="本轮进度">
            <span v-for="i in Math.max(2, settings.longEvery)" :key="i" class="pomo-dot" :class="{ done: i <= pomo.cycle }"></span>
            <span class="pomo-rounds-text">每 {{ settings.longEvery }} 个番茄钟一次长休息</span>
          </div>

          <div class="pomo-ring" :class="pomo.mode">
            <svg viewBox="0 0 232 232">
              <circle class="ring-bg" cx="116" cy="116" :r="pomoRing.r" fill="none" stroke-width="12" />
              <circle
                class="ring-fg"
                cx="116"
                cy="116"
                :r="pomoRing.r"
                fill="none"
                stroke-width="12"
                :stroke-dasharray="pomoRing.c"
                :stroke-dashoffset="pomoRing.offset"
              />
            </svg>
            <div class="pomo-time">
              <b>{{ fmtTime(pomo.left) }}</b>
              <span>{{ pomoStateText }}</span>
            </div>
          </div>

          <div class="pomo-actions">
            <button v-if="!pomo.running" class="btn btn-primary btn-lg" type="button" @click="pomoStart">
              <AppIcon name="play" :size="17" /> {{ pomo.left === pomoTotal ? (pomo.mode === 'focus' ? '开始专注' : '开始休息') : '继续' }}
            </button>
            <button v-else class="btn btn-ghost btn-lg" type="button" @click="pomoPause">
              <AppIcon name="pause" :size="17" /> 暂停
            </button>
            <button class="btn btn-ghost btn-lg" type="button" @click="pomoReset">
              <AppIcon name="retry" :size="17" /> 重置
            </button>
            <button v-if="pomo.running || pomo.left < pomoTotal" class="btn btn-ghost btn-lg" type="button" @click="pomoSkip">
              <AppIcon name="skipForward" :size="17" /> 跳过
            </button>
          </div>

          <div class="pomo-meta">
            今日已完成 <b style="color: #c4b5fd">{{ pomo.todayDone }}</b> 个番茄钟 · 专注 <b style="color: #c4b5fd">{{ pomo.todayMinutes }}</b> 分钟
            <template v-if="state.user"> · 已同步到学习报告</template>
            <template v-else> · <router-link :to="{ path: '/login', query: { redirect: '/tools?tab=pomo' } }" class="pomo-login">登录后记录到学习报告</router-link></template>
          </div>
          <p class="pomo-tip">
            <AppIcon :name="state.isApp ? 'alarm' : 'bell'" :size="14" />
            <template v-if="state.isApp">APP 内由系统闹钟提醒：熄屏后到点也会响铃，并弹出全屏提示。</template>
            <template v-else>计时以真实时间为准，切到别的页面或锁屏回来依然准确；开启「设置 → 通知 → 桌面通知」可在页面外收到提醒。</template>
          </p>
        </div>
      </section>

      <!-- 高考倒计时 -->
      <section v-else class="panel tool-panel">
        <div style="text-align: center; padding: 14px 0 6px">
          <span class="page-kicker"><AppIcon name="target" :size="13" /> 高考倒计时</span>
          <h2 style="font-size: 22px; font-weight: 900; margin-top: 8px">距离 {{ examDateText }} 还有</h2>
          <div class="countdown-grid">
            <div class="countdown-cell"><b>{{ cd.d }}</b><span>天</span></div>
            <div class="countdown-cell"><b>{{ String(cd.h).padStart(2, '0') }}</b><span>时</span></div>
            <div class="countdown-cell"><b>{{ String(cd.m).padStart(2, '0') }}</b><span>分</span></div>
            <div class="countdown-cell"><b>{{ String(cd.s).padStart(2, '0') }}</b><span>秒</span></div>
          </div>
          <p style="font-size: 13.5px; color: var(--muted); max-width: 520px; margin: 14px auto 0; line-height: 1.7">
            每一天的坚持都算数：把大目标拆成今天能完成的小任务，先去专注 25 分钟吧。
          </p>
          <div style="display: flex; gap: 10px; justify-content: center; flex-wrap: wrap; margin-top: 18px">
            <button class="btn btn-primary" type="button" @click="switchTab('pomo')">
              <AppIcon name="timer" :size="16" /> 开始一个番茄钟
            </button>
            <router-link to="/c/gaokao" class="btn btn-ghost">
              <AppIcon name="fire" :size="16" /> 去刷高考专题
            </router-link>
          </div>
        </div>
      </section>
    </div>

    <SettingsPanel :open="showPomoSettings" initial="pomo" @close="showPomoSettings = false" />
  </div>
</template>
