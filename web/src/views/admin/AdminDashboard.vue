<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../../api'
import AppIcon from '../../components/AppIcon.vue'
import SubjectIcon from '../../components/SubjectIcon.vue'
import { fmtCount, fmtDateTime, timeAgo } from '../../utils'

const data = ref(null)
const loading = ref(true)
const error = ref('')
const days = ref(14)
const metric = ref('active')

const metrics = [
  { key: 'active', label: '活跃用户' },
  { key: 'newUsers', label: '新增用户' },
  { key: 'views', label: '播放次数' },
  { key: 'comments', label: '新评论' },
  { key: 'quiz', label: '答题次数' },
  { key: 'focus', label: '专注分钟' },
  { key: 'logins', label: '登录次数' },
]

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await api('/admin/dashboard?days=' + days.value)
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

const totals = computed(() => (data.value && data.value.totals) || {})
const today = computed(() => (data.value && data.value.today) || {})
const system = computed(() => (data.value && data.value.system) || {})

const cards = computed(() => [
  { label: '注册用户', value: totals.value.users, sub: `今日 +${today.value.newUsers || 0}`, icon: 'users' },
  { label: '今日活跃', value: today.value.active, sub: `登录 ${today.value.logins || 0} 次`, icon: 'activity' },
  { label: '今日播放', value: today.value.views, sub: `评论 ${today.value.comments || 0} · 答题 ${today.value.quiz || 0}`, icon: 'play' },
  { label: '今日专注', value: today.value.focus, sub: `累计 ${totals.value.focusMinutes || 0} 分钟`, icon: 'timer' },
  { label: 'VIP / 封禁', value: `${totals.value.vipActive || 0} / ${totals.value.banned || 0}`, sub: `管理员 ${totals.value.admins || 0} 人`, icon: 'shield' },
  { label: '待处理', value: (totals.value.feedbackPending || 0) + (totals.value.reportsPending || 0), sub: `反馈 ${totals.value.feedbackPending || 0} · 举报 ${totals.value.reportsPending || 0}`, icon: 'warning' },
])

const chart = computed(() => {
  const rows = (data.value && data.value.trend) || []
  const max = Math.max(1, ...rows.map((r) => r[metric.value] || 0))
  const W = 720
  const H = 150
  const gap = 4
  const slot = (W - gap * (rows.length - 1)) / Math.max(1, rows.length)
  // 天数少时柱子不要变成大方块：限制最大宽度并在槽位居中
  const bw = Math.min(slot, 22)
  return {
    W,
    H,
    max,
    bars: rows.map((r, i) => {
      const v = r[metric.value] || 0
      const h = v ? Math.max(3, (v / max) * (H - 22)) : 0
      return { x: i * (slot + gap) + (slot - bw) / 2, y: H - 16 - h, w: bw, h, v, date: r.date.slice(5) }
    }),
  }
})

function pct(n, total) {
  if (!total) return 0
  return Math.round((n / total) * 100)
}

function distTotal(list) {
  return (list || []).reduce((a, b) => a + b.count, 0)
}

function uptime(sec) {
  const s = Number(sec) || 0
  const d = Math.floor(s / 86400)
  const h = Math.floor((s % 86400) / 3600)
  const m = Math.floor((s % 3600) / 60)
  return d ? `${d} 天 ${h} 小时` : h ? `${h} 小时 ${m} 分` : `${m} 分钟`
}

onMounted(load)
</script>

<template>
  <div>
    <div v-if="loading && !data" class="page-loading" style="min-height: 300px"><span class="spinner"></span></div>
    <div v-else-if="error" class="adm-empty">
      <AppIcon name="wifi" :size="28" />
      <p>{{ error }}</p>
      <button class="btn btn-primary btn-sm" type="button" @click="load">重试</button>
    </div>

    <template v-else-if="data">
      <div class="adm-stat-grid">
        <div v-for="c in cards" :key="c.label" class="adm-stat">
          <span class="adm-stat-icon"><AppIcon :name="c.icon" :size="19" /></span>
          <div class="adm-stat-main">
            <b>{{ fmtCount(c.value) }}</b>
            <span>{{ c.label }}</span>
          </div>
          <small>{{ c.sub }}</small>
        </div>
      </div>

      <section class="adm-card">
        <div class="adm-card-head">
          <h2>趋势</h2>
          <div class="adm-toolbar">
            <div class="segmented">
              <button v-for="m in metrics" :key="m.key" type="button" :class="{ active: metric === m.key }" @click="metric = m.key">{{ m.label }}</button>
            </div>
            <div class="segmented">
              <button v-for="d in [7, 14, 30]" :key="d" type="button" :class="{ active: days === d }" @click="days = d; load()">{{ d }} 天</button>
            </div>
          </div>
        </div>
        <svg class="report-chart" :viewBox="`0 0 ${chart.W} ${chart.H}`" preserveAspectRatio="none" role="img" :aria-label="`近 ${days} 天${metric}趋势`">
          <rect v-for="b in chart.bars" :key="b.date" :x="b.x" :y="b.y" :width="b.w" :height="b.h" rx="1.5" class="chart-bar" :class="{ zero: !b.v }">
            <title>{{ b.date }}：{{ b.v }}</title>
          </rect>
        </svg>
        <div class="report-axis"><span>{{ days }} 天前</span><span>峰值 {{ chart.max }}</span><span>今天</span></div>
      </section>

      <div class="adm-two">
        <section class="adm-card">
          <h2>用户年级分布</h2>
          <div v-if="!(data.gradeDist || []).length" class="adm-empty small">暂无数据</div>
          <div v-for="g in data.gradeDist || []" :key="g.id" class="rate-row">
            <span class="rate-name">{{ g.name }}</span>
            <span class="rate-bar"><i :style="{ width: pct(g.count, distTotal(data.gradeDist)) + '%' }"></i></span>
            <span class="rate-val">{{ g.count }}</span>
          </div>
        </section>
        <section class="adm-card">
          <h2>在学学科分布</h2>
          <div v-if="!(data.subjectDist || []).length" class="adm-empty small">暂无数据</div>
          <div v-for="s in data.subjectDist || []" :key="s.id" class="rate-row">
            <span class="rate-name"><SubjectIcon v-if="s.id !== '未设置'" :subject="s.id" :size="15" /> {{ s.name }}</span>
            <span class="rate-bar"><i :style="{ width: pct(s.count, distTotal(data.subjectDist)) + '%' }"></i></span>
            <span class="rate-val">{{ s.count }}</span>
          </div>
        </section>
      </div>

      <div class="adm-two">
        <section class="adm-card">
          <div class="adm-card-head">
            <h2>热门知识点</h2>
            <span class="muted-text">播放 + 收藏×5 + 评论×3</span>
          </div>
          <div v-if="!(data.popularity || []).length" class="adm-empty small">暂无数据</div>
          <router-link v-for="(p, i) in data.popularity || []" :key="p.id" :to="'/topic/' + p.id" class="adm-rank">
            <b class="adm-rank-no">{{ i + 1 }}</b>
            <span class="adm-rank-main">{{ p.name }}<small>{{ p.subject }}</small></span>
            <span class="adm-rank-meta">{{ p.views }} 播放 · {{ p.favorites }} 收藏 · {{ p.comments }} 评论</span>
          </router-link>
        </section>
        <section class="adm-card">
          <div class="adm-card-head">
            <h2>最近注册</h2>
            <router-link to="/admin/users" class="c-act">全部用户</router-link>
          </div>
          <div v-if="!(data.recentUsers || []).length" class="adm-empty small">暂无数据</div>
          <router-link v-for="u in data.recentUsers || []" :key="u.id" :to="'/admin/users/' + u.id" class="adm-rank">
            <span class="c-avatar" :style="{ background: u.avatarColor || '#5b8cff', width: 28, height: 28 }">
              <AppIcon :name="u.avatarIcon || 'user'" :size="14" :stroke-width="2" />
            </span>
            <span class="adm-rank-main">{{ u.nickname }}<small>@{{ u.username }}<template v-if="u.grade"> · {{ u.grade }}</template></small></span>
            <span class="adm-rank-meta">{{ timeAgo(u.createdAt) }}</span>
          </router-link>
        </section>
      </div>

      <section class="adm-card">
        <div class="adm-card-head">
          <h2>最近评论</h2>
          <router-link to="/admin/comments" class="c-act">评论管理</router-link>
        </div>
        <div v-if="!(data.recentComments || []).length" class="adm-empty small">暂无评论</div>
        <div v-for="c in data.recentComments || []" :key="c.id" class="adm-feed">
          <span class="c-avatar" :style="{ background: c.userColor || '#2b2b35', width: 28, height: 28 }">
            <AppIcon v-if="c.userIcon" :name="c.userIcon" :size="14" :stroke-width="2" />
            <template v-else>{{ (c.nickname || '学').slice(0, 1) }}</template>
          </span>
          <div class="adm-feed-main">
            <div class="adm-feed-head">
              <b>{{ c.nickname }}</b>
              <span>{{ c.topicName || '知识点已删除' }}</span>
              <span v-if="c.status === 'pending'" class="adm-badge warn">待审核</span>
              <span class="muted-text">{{ fmtDateTime(c.createdAt) }}</span>
            </div>
            <div class="adm-feed-text">{{ c.content }}</div>
          </div>
        </div>
      </section>

      <section class="adm-card">
        <h2>系统信息</h2>
        <div class="adm-kv">
          <div><span>版本</span><b>v{{ system.version }}</b></div>
          <div><span>运行时长</span><b>{{ uptime(system.uptimeSeconds) }}</b></div>
          <div><span>启动时间</span><b>{{ fmtDateTime(system.started) }}</b></div>
          <div><span>Go 版本</span><b>{{ system.goVersion }}</b></div>
          <div><span>数据文件</span><b>{{ (Number(system.dataBytes) / 1024).toFixed(1) }} KB</b></div>
          <div><span>知识点 / 题目</span><b>{{ system.topics }} / {{ system.quizzes }}</b></div>
          <div><span>资料 / 公式</span><b>{{ system.library }} / {{ system.formulas }}</b></div>
          <div><span>学科 / 广告位</span><b>{{ system.subjects }} / {{ system.ads }}</b></div>
        </div>
      </section>
    </template>
  </div>
</template>
