<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api'
import { state, loadHome } from '../store'
import AppIcon from '../components/AppIcon.vue'
import SubjectIcon from '../components/SubjectIcon.vue'
import { getLocalProgress } from '../utils'

const router = useRouter()
const overview = ref(null)
const loadingOverview = ref(false)

const subjects = computed(() => state.home?.subjects || [])

const topicById = computed(() => {
  const map = {}
  for (const sub of subjects.value) {
    for (const t of [...(sub.topics || []), ...(sub.extra || [])]) map[t.id] = { ...t, subjectId: sub.id, subjectName: sub.name }
  }
  return map
})

const watchedIds = computed(() => {
  const set = new Set()
  if (overview.value?.history) for (const h of overview.value.history) set.add(h.topic.id)
  return set
})

// 继续学习：登录用户用服务端历史，游客用本地进度
const continueItems = computed(() => {
  const items = []
  if (state.user && overview.value?.history?.length) {
    for (const h of overview.value.history.slice(0, 8)) {
      const t = topicById.value[h.topic.id]
      if (!t) continue
      items.push({ topic: t, percent: Math.round(h.percent || 0), position: h.position })
    }
    return items
  }
  if (state.home) {
    for (const sub of subjects.value) {
      for (const t of [...(sub.topics || []), ...(sub.extra || [])]) {
        const lp = getLocalProgress(t.id)
        if (lp && lp.position > 3) {
          const dur = lp.duration || t.duration || 0
          const percent = dur > 0 ? Math.min(100, Math.round((lp.position / dur) * 100)) : 0
          items.push({ topic: { ...t, subjectId: sub.id, subjectName: sub.name }, percent, position: lp.position })
        }
      }
    }
    return items.sort((a, b) => (getLocalProgress(b.topic.id)?.updatedAt || 0) - (getLocalProgress(a.topic.id)?.updatedAt || 0)).slice(0, 8)
  }
  return items
})

// 学习画像：正在学 > 想学 > 其他，把相关学科排在前面
const personalized = computed(() => !!(state.user && ((state.user.learning || []).length || (state.user.goals || []).length)))

const courses = computed(() => {
  const rank = (id) => {
    if (!state.user) return 0
    if ((state.user.learning || []).includes(id)) return 2
    if ((state.user.goals || []).includes(id)) return 1
    return 0
  }
  const list = subjects.value.map((sub) => {
    const all = [...(sub.topics || []), ...(sub.extra || [])]
    const watched = all.filter((t) => watchedIds.value.has(t.id)).length
    return {
      sub,
      all,
      total: all.length,
      watched,
      percent: all.length ? Math.round((watched / all.length) * 100) : 0,
      first: all[0],
      next: all.find((t) => !watchedIds.value.has(t.id)) || all[0],
    }
  })
  if (personalized.value) list.sort((a, b) => rank(b.sub.id) - rank(a.sub.id))
  return list
})

function openTopic(id) {
  if (id) router.push('/topic/' + id)
}

async function loadOverview() {
  if (!state.user) {
    overview.value = null
    return
  }
  loadingOverview.value = true
  try {
    overview.value = await api('/me/overview')
  } catch {
    overview.value = null
  } finally {
    loadingOverview.value = false
  }
}

onMounted(async () => {
  try {
    await loadHome()
  } catch {
    /* ignore */
  }
  loadOverview()
})
</script>

<template>
  <div class="page">
    <div class="container">
      <section class="page-hero">
        <div class="page-hero-inner">
          <span class="page-kicker"><AppIcon name="course" :size="13" /> 系统课程</span>
          <h1 class="page-title">课程</h1>
          <p class="page-desc">按学科打包好的系统精讲：每个学科从基础词条到专题突破，跟着顺序学，不遗漏任何考点。</p>
          <div style="display: flex; gap: 8px; flex-wrap: wrap; margin-top: 14px">
            <router-link to="/c/gaokao" class="btn btn-primary btn-sm"><AppIcon name="target" :size="14" /> 高考专题冲刺</router-link>
            <router-link to="/c/grade1" class="btn btn-ghost btn-sm">高一同步</router-link>
            <router-link to="/c/grade2" class="btn btn-ghost btn-sm">高二重难点</router-link>
            <router-link to="/c/grade3" class="btn btn-ghost btn-sm">高三一轮复习</router-link>
          </div>
        </div>
      </section>

      <!-- 继续学习 -->
      <section v-if="continueItems.length" class="continue-section">
        <div class="section-head">
          <div>
            <h2 class="section-title">继续学习</h2>
            <p class="section-sub">{{ state.user ? '已同步你的观看记录' : '已记录在本机，登录后可跨设备同步' }}</p>
          </div>
          <router-link v-if="!state.user" :to="{ path: '/login', query: { redirect: '/courses' } }" class="section-more">登录同步 <AppIcon name="chevronRight" :size="14" /></router-link>
        </div>
        <div class="continue-scroller">
          <router-link v-for="item in continueItems" :key="item.topic.id" :to="'/topic/' + item.topic.id" class="continue-card">
            <div style="display: flex; align-items: center; gap: 8px">
              <SubjectIcon :subject="item.topic.subjectId" :size="19" />
              <span class="continue-sub">{{ item.topic.subjectName }}</span>
              <span v-if="item.percent >= 98" class="pill pill-ok" style="margin-left: auto">已学完</span>
            </div>
            <b>{{ item.topic.name }}</b>
            <div class="course-progress" style="margin-top: 2px">
              <div class="progress-bar"><i :style="{ width: Math.min(100, item.percent) + '%' }"></i></div>
              <span>{{ Math.min(100, item.percent) }}%</span>
            </div>
          </router-link>
        </div>
      </section>

      <div class="section-head">
        <div>
          <h2 class="section-title">全部学科课程</h2>
          <p class="section-sub">共 {{ courses.length }} 门学科 · 按学科知识点顺序编排<template v-if="personalized"> · 已优先显示你正在学 / 想学的科目</template></p>
        </div>
      </div>

      <div class="course-list">
        <article v-for="c in courses" :key="c.sub.id" class="course-card">
          <div
            class="course-cover"
            :style="{ background: c.sub.color[1] }"
          >
            <SubjectIcon :subject="c.sub.id" :size="52" class="course-cover-icon" />
            <span class="course-cover-title">{{ c.sub.name }}<br />系统精讲</span>
            <span class="course-cover-meta">{{ c.total }} 讲 · 视频精讲 + 随堂练习</span>
          </div>
          <div class="course-body">
            <div class="course-title-row">
              <h3 class="course-title">{{ c.sub.name }} · 系统精讲</h3>
              <span class="pill pill-accent">{{ c.total }} 讲</span>
            </div>
            <p class="course-desc">{{ c.sub.intro }}</p>
            <div class="course-lessons">
              <router-link v-for="t in c.all.slice(0, 6)" :key="t.id" :to="'/topic/' + t.id" class="course-lesson-chip">
                {{ t.icon ? t.icon + ' ' : '' }}{{ t.name }}
              </router-link>
              <span v-if="c.all.length > 6" class="course-lesson-chip" style="color: var(--muted)">+{{ c.all.length - 6 }}</span>
            </div>
            <div class="course-foot">
              <div class="course-progress">
                <template v-if="state.user">
                  <div class="progress-bar"><i :style="{ width: c.percent + '%' }"></i></div>
                  <span>{{ c.watched }}/{{ c.total }} 已学</span>
                </template>
                <template v-else>
                  <span>共 {{ c.total }} 个知识点，点击开始学习</span>
                </template>
              </div>
              <div style="display: flex; gap: 8px">
                <router-link :to="'/subject/' + c.sub.id" class="btn btn-ghost btn-sm">查看目录</router-link>
                <button class="btn btn-primary btn-sm" type="button" @click="openTopic((state.user ? c.next : c.first)?.id)">
                  <AppIcon name="play" :size="14" /> {{ c.watched > 0 && c.watched < c.total ? '继续学习' : '开始学习' }}
                </button>
              </div>
            </div>
          </div>
        </article>
      </div>
    </div>
  </div>
</template>
