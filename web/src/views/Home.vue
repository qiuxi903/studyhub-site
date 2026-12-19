<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { state, loadHome, pushSearchHistory } from '../store'
import { settings } from '../settings'
import { api } from '../api'
import AppIcon from '../components/AppIcon.vue'
import AdCard from '../components/AdCard.vue'
import SubjectIcon from '../components/SubjectIcon.vue'

const router = useRouter()
const q = ref('')
const activeTheme = ref('physics')
const closedSides = ref({ left: false, right: false })

const home = computed(() => state.home)
const subjects = computed(() => home.value?.subjects || [])
// 与截图一致：前六个学科展开词条流（物理 / 生物带专题突破），其余学科收成末尾一行文字入口
const mainSubjects = computed(() => subjects.value.slice(0, 6))
const moreSubjects = computed(() => subjects.value.slice(6))

const countdownDays = computed(() => {
  const target = new Date(state.site.countdown + 'T09:00:00')
  if (Number.isNaN(target.getTime())) return 0
  const now = new Date()
  let diff = target.getTime() - now.getTime()
  if (diff < 0) {
    target.setFullYear(target.getFullYear() + 1)
    diff = target.getTime() - now.getTime()
  }
  return Math.max(0, Math.ceil(diff / 86400000))
})

// 悬浮广告：左侧固定展示一条、右侧固定展示一条；随页面滚动切换对应学科的专题创意
function pickAd(side) {
  const list = (home.value?.ads || []).filter((a) => a.side === side)
  if (!list.length) return null
  return list.find((a) => a.subject === activeTheme.value) || list[0]
}
const leftAd = computed(() => pickAd('left'))
const rightAd = computed(() => pickAd('right'))

function persistClosed() {
  try {
    sessionStorage.setItem('sh_float_ads_closed_v1', JSON.stringify(closedSides.value))
  } catch {
    /* ignore */
  }
}

function restoreClosed() {
  try {
    const raw = JSON.parse(sessionStorage.getItem('sh_float_ads_closed_v1') || 'null')
    if (raw && typeof raw === 'object') {
      closedSides.value = { left: !!raw.left, right: !!raw.right }
    }
  } catch {
    /* ignore */
  }
}

function closeSide(side) {
  closedSides.value = { ...closedSides.value, [side]: true }
  persistClosed()
}

function updateActiveTheme() {
  const rows = document.querySelectorAll('.featured-row[data-subject]')
  if (!rows.length) return
  const mid = window.innerHeight / 2
  let best = ''
  let bestDist = Infinity
  rows.forEach((el) => {
    const r = el.getBoundingClientRect()
    const dist = Math.abs(r.top + r.height / 2 - mid)
    if (dist < bestDist) {
      bestDist = dist
      best = el.getAttribute('data-subject') || ''
    }
  })
  if (best && best !== activeTheme.value) activeTheme.value = best
}

function trackImpressions() {
  for (const ad of home.value?.ads || []) {
    const key = 'sh_ad_imp_' + ad.id
    try {
      if (sessionStorage.getItem(key)) continue
      sessionStorage.setItem(key, '1')
    } catch {
      /* ignore */
    }
    api(`/ads/${ad.id}/impression`, { method: 'POST' }).catch(() => {})
  }
}

function doSearch() {
  const kw = q.value.trim()
  if (!kw) return
  pushSearchHistory(kw)
  router.push({ path: '/search', query: { q: kw } })
}

async function init() {
  try {
    await loadHome()
    trackImpressions()
    await nextTick()
    updateActiveTheme()
  } catch {
    /* state.homeError 已记录 */
  }
}

onMounted(() => {
  restoreClosed()
  window.addEventListener('scroll', updateActiveTheme, { passive: true })
  window.addEventListener('resize', updateActiveTheme)
  init()
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', updateActiveTheme)
  window.removeEventListener('resize', updateActiveTheme)
})
</script>

<template>
  <div class="home">
    <!-- 桌面端 Hero（移动端隐藏，保持截图同构） -->
    <section class="home-hero">
      <div>
        <span class="hero-kicker"><AppIcon name="fire" :size="13" /> 高中全科 · 知识点精讲</span>
        <h1 class="hero-title">把不会的，<em>变成会的</em></h1>
        <p class="hero-desc">覆盖高一到高三九大学科，精讲视频 + 随堂练习 + 资料工具，一站搞定。</p>
        <form class="hero-search" role="search" @submit.prevent="doSearch">
          <AppIcon name="search" :size="18" style="color: var(--muted)" />
          <input v-model="q" type="search" placeholder="试试搜：导数、文言文、牛顿定律…" aria-label="搜索知识点" />
          <button type="submit" class="btn btn-primary btn-sm">搜索</button>
        </form>
      </div>
      <div class="hero-side">
        <div class="countdown-card">
          <div>
            <div class="countdown-label">距离高考还有</div>
            <div class="countdown-num">{{ countdownDays }}<small>天</small></div>
          </div>
          <router-link to="/c/gaokao" class="btn btn-ghost btn-sm">高考专题 <AppIcon name="chevronRight" :size="14" /></router-link>
        </div>
        <div class="hero-stats">
          <div class="hero-stat"><b>{{ home?.stats?.topics || '—' }}</b><span>精讲知识点</span></div>
          <div class="hero-stat"><b>{{ home?.stats?.quizzes || '—' }}</b><span>随堂练习</span></div>
          <div class="hero-stat"><b>{{ home?.stats?.library || '—' }}</b><span>学习资料</span></div>
        </div>
      </div>
    </section>

    <!-- 加载骨架 -->
    <div v-if="state.homeLoading && !home" class="home-skeleton">
      <div v-for="i in 5" :key="i" class="sk-row">
        <div class="skeleton sk-label"></div>
        <div class="sk-lines">
          <div class="skeleton sk-line" style="width: 92%"></div>
          <div class="skeleton sk-line" style="width: 78%"></div>
          <div class="skeleton sk-line" style="width: 60%"></div>
        </div>
      </div>
    </div>

    <!-- 加载失败 -->
    <div v-else-if="state.homeError && !home" class="empty-state">
      <div class="empty-icon"><AppIcon name="wifi" :size="28" /></div>
      <div class="empty-title">内容加载失败</div>
      <div>{{ state.homeError }}</div>
      <button class="btn btn-primary" type="button" @click="init">
        <AppIcon name="retry" :size="16" /> 重新加载
      </button>
    </div>

    <!-- 学科知识点流（与截图同构） -->
    <template v-if="home">
      <div class="subject-stream">
        <template v-for="sub in mainSubjects" :key="sub.id">
          <section class="subject-row">
            <router-link :to="'/subject/' + sub.id" class="sub-label" :aria-label="sub.name">
              <SubjectIcon :subject="sub.id" :size="44" class="sub-icon" />
              <span class="sub-name">{{ sub.name }}</span>
            </router-link>
            <div class="sub-content">
              <div class="topic-words">
                <router-link
                  v-for="t in sub.topics"
                  :key="t.id"
                  :to="'/topic/' + t.id"
                  class="topic-word"
                  :class="{ hot: t.hot }"
                >{{ t.name }}</router-link>
              </div>
            </div>
          </section>

          <section v-if="sub.extra && sub.extra.length" class="featured-row" :data-subject="sub.id">
            <div class="featured-grid">
              <router-link v-for="t in sub.extra" :key="t.id" :to="'/topic/' + t.id" class="featured-word">
                <span v-if="t.icon" class="featured-ico">{{ t.icon }}</span>
                <span>{{ t.name }}</span>
              </router-link>
            </div>
          </section>
        </template>

        <!-- 其余学科：一行纯文字入口（与截图一致） -->
        <div v-if="moreSubjects.length" class="subject-links">
          <router-link v-for="sub in moreSubjects" :key="sub.id" :to="'/subject/' + sub.id" class="subject-link">
            {{ sub.name }}
          </router-link>
        </div>
      </div>

      <!-- 两侧悬浮广告：固定在视口边缘，不随页面滚动离开；切换对应学科专题创意（可在设置里关闭） -->
      <template v-if="settings.homeAds">
        <AdCard v-if="leftAd && !closedSides.left" :key="'fl-' + leftAd.id" :ad="leftAd" class="float-promo float-left" @close="closeSide('left')" />
        <AdCard v-if="rightAd && !closedSides.right" :key="'fr-' + rightAd.id" :ad="rightAd" class="float-promo float-right" @close="closeSide('right')" />
      </template>
    </template>
  </div>
</template>
