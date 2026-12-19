<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { state, toast, requireLogin, loadHome } from '../store'
import AppIcon from '../components/AppIcon.vue'
import SubjectIcon from '../components/SubjectIcon.vue'

// 学习报告：连续学习、近 30 天专注时长、近 14 天活跃、分学科正确率
const route = useRoute()
const router = useRouter()
const report = ref(null)
const loading = ref(true)
const error = ref('')

function subjectName(id) {
  const s = (state.home?.subjects || []).find((x) => x.id === id)
  return s ? s.name : id
}

const todayLabel = computed(() => {
  const d = new Date()
  return `${d.getMonth() + 1} 月 ${d.getDate()} 日`
})

// 近 30 天专注柱状图（SVG，高度按最大值归一）
const focusChart = computed(() => {
  const days = (report.value && report.value.focusDays) || []
  const max = Math.max(1, ...days.map((d) => d.minutes))
  const W = 600
  const H = 120
  const gap = 3
  const slot = (W - gap * (days.length - 1)) / Math.max(1, days.length)
  const bw = Math.min(slot, 18)
  const bars = days.map((d, i) => {
    const h = d.minutes ? Math.max(3, (d.minutes / max) * (H - 16)) : 0
    return { x: i * (slot + gap) + (slot - bw) / 2, y: H - 12 - h, w: bw, h, minutes: d.minutes, date: d.date.slice(5) }
  })
  return { W, H, bars, max }
})

const activityCells = computed(() => ((report.value && report.value.activityDays) || []).map((d) => ({ ...d, level: d.count === 0 ? 0 : d.count < 3 ? 1 : d.count < 6 ? 2 : 3 })))

const maxQuizRate = computed(() => Math.max(1, ...((report.value && report.value.quizBySubject) || []).map((q) => q.rate)))

const streakHint = computed(() => {
  const r = report.value
  if (!r) return ''
  if (r.todayActive) return r.streak > 1 ? `已连续学习 ${r.streak} 天，继续保持` : '今天已经学习过了，明天继续'
  return r.streak ? `今天还没学习，连续 ${r.streak} 天的记录不要断哦` : '今天看一个知识点，就能开始你的连续记录'
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    report.value = await api('/me/stats')
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

async function share() {
  const r = report.value
  if (!r) return
  const text = `我在「${state.site.name}」已连续学习 ${r.streak} 天，累计专注 ${r.focusMinutes} 分钟，看完 ${r.videosCompleted} 个知识点，平均答题 ${r.avgScore} 分。`
  try {
    await navigator.clipboard.writeText(text)
    toast('报告摘要已复制', 'ok')
  } catch {
    toast('当前浏览器不支持一键复制')
  }
}

onMounted(() => {
  if (!state.home) loadHome().catch(() => {})
  if (requireLogin(router, route, '登录后查看学习报告')) load()
  else {
    loading.value = false
  }
})
</script>

<template>
  <div class="page">
    <div class="container container-narrow">
      <section class="page-hero">
        <div class="page-hero-inner">
          <span class="page-kicker"><AppIcon name="chart" :size="13" /> 学习报告</span>
          <h1 class="page-title">{{ state.user ? `${state.user.nickname} 的学习报告` : '学习报告' }}</h1>
          <p class="page-desc">统计截至 {{ todayLabel }}，每天的学习、答题和专注都会记在这里</p>
        </div>
      </section>

      <div v-if="loading" class="page-loading" style="min-height: 240px"><span class="spinner"></span></div>
      <div v-else-if="error" class="empty-state">
        <div class="empty-icon"><AppIcon name="wifi" :size="26" /></div>
        <div class="empty-title">{{ error }}</div>
        <button class="btn btn-primary btn-sm" type="button" @click="load">重试</button>
      </div>

      <template v-else-if="report">
        <section class="report-hero panel">
          <div class="report-streak">
            <span class="report-flame"><AppIcon name="fire" :size="30" /></span>
            <div>
              <div class="report-streak-num"><b>{{ report.streak }}</b> 天</div>
              <div class="report-streak-label">连续学习</div>
            </div>
          </div>
          <p class="report-hint">{{ streakHint }}</p>
          <div class="report-tiles">
            <div class="report-tile"><b>{{ report.activeDays }}</b><span>累计学习天数</span></div>
            <div class="report-tile"><b>{{ report.todayFocus }}</b><span>今日专注（分钟）</span></div>
            <div class="report-tile"><b>{{ report.weekFocus }}</b><span>本周专注（分钟）</span></div>
            <div class="report-tile"><b>{{ report.pomoCount }}</b><span>完成番茄钟</span></div>
          </div>
        </section>

        <section class="panel report-block">
          <div class="panel-head">
            <h2 class="panel-title"><AppIcon name="timer" :size="18" style="color: #c4b5fd" /> 近 30 天专注时长</h2>
            <span class="muted-text">最高 {{ focusChart.max }} 分钟 / 天</span>
          </div>
          <svg class="report-chart" :viewBox="`0 0 ${focusChart.W} ${focusChart.H}`" preserveAspectRatio="none" role="img" aria-label="近 30 天每日专注分钟柱状图">
            <rect v-for="b in focusChart.bars" :key="b.date" :x="b.x" :y="b.y" :width="b.w" :height="b.h" rx="1.5" class="chart-bar" :class="{ zero: !b.minutes }">
              <title>{{ b.date }}：{{ b.minutes }} 分钟</title>
            </rect>
          </svg>
          <div class="report-axis"><span>30 天前</span><span>今天</span></div>
        </section>

        <section class="panel report-block">
          <div class="panel-head">
            <h2 class="panel-title"><AppIcon name="activity" :size="18" style="color: #c4b5fd" /> 近 14 天活跃</h2>
            <span class="muted-text">看视频 / 答题 / 记笔记 / 专注 都算</span>
          </div>
          <div class="activity-grid">
            <div v-for="c in activityCells" :key="c.date" class="activity-cell" :class="'lv' + c.level" :title="`${c.date.slice(5)}：活跃 ${c.count} 次`">
              <span>{{ c.date.slice(8) }}</span>
            </div>
          </div>
        </section>

        <section class="panel report-block">
          <div class="panel-head">
            <h2 class="panel-title"><AppIcon name="quiz" :size="18" style="color: #c4b5fd" /> 分学科正确率</h2>
            <span class="muted-text">共答题 {{ report.quizAttempts }} 次 · 平均 {{ report.avgScore }} 分</span>
          </div>
          <div v-if="!report.quizBySubject.length" class="empty-state" style="padding: 20px">还没有答题记录，<router-link to="/quiz" class="c-act">去题库练两道</router-link></div>
          <div v-else class="rate-list">
            <div v-for="q in report.quizBySubject" :key="q.subject" class="rate-row">
              <span class="rate-name"><SubjectIcon :subject="q.subject" :size="16" /> {{ subjectName(q.subject) }}</span>
              <span class="rate-bar"><i :style="{ width: (q.rate / maxQuizRate) * 100 + '%' }"></i></span>
              <span class="rate-val">{{ q.rate }}%</span>
              <span class="rate-sub">{{ q.attempts }} 次</span>
            </div>
          </div>
        </section>

        <section class="panel report-block">
          <div class="panel-head">
            <h2 class="panel-title"><AppIcon name="database" :size="18" style="color: #c4b5fd" /> 学习积累</h2>
          </div>
          <div class="report-tiles four">
            <div class="report-tile"><b>{{ report.videosWatched }}</b><span>学过的知识点</span></div>
            <div class="report-tile"><b>{{ report.videosCompleted }}</b><span>看完的视频</span></div>
            <div class="report-tile"><b>{{ report.mastered }}</b><span>已掌握要点</span></div>
            <div class="report-tile"><b>{{ report.notes }}</b><span>学习笔记</span></div>
            <div class="report-tile"><b>{{ report.favorites }}</b><span>收藏</span></div>
            <div class="report-tile"><b>{{ report.comments }}</b><span>评论</span></div>
            <router-link to="/wrongbook" class="report-tile report-tile-link"><b>{{ report.wrongbook }}</b><span>待复习错题</span></router-link>
            <button type="button" class="report-tile report-tile-link" @click="share">
              <AppIcon name="copy" :size="18" /><span>复制报告摘要</span>
            </button>
          </div>
        </section>
      </template>
    </div>
  </div>
</template>
