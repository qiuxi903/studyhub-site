<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { state, pushSearchHistory, clearSearchHistory } from '../store'
import AppIcon from '../components/AppIcon.vue'
import SubjectIcon from '../components/SubjectIcon.vue'
import { fmtCount, fmtTime } from '../utils'

const route = useRoute()
const router = useRouter()

const q = ref(String(route.query.q || ''))
const loading = ref(false)
const error = ref('')
const result = ref(null)
// 热搜词由管理后台「站点设置」维护，未配置时用默认词
const defaultHot = ['导数', '文言文', '牛顿定律', '光合作用', '数列', '电磁感应', '细胞结构', '英语语法']
const hotKeywords = computed(() => {
  const list = state.siteInfo && state.siteInfo.hotSearches
  return Array.isArray(list) && list.length ? list.filter((k) => typeof k === 'string' && k).slice(0, 10) : defaultHot
})

const hasQuery = computed(() => !!String(route.query.q || '').trim())
const hasResult = computed(() => {
  const r = result.value
  if (!r) return false
  return (r.topics?.length || 0) + (r.quizzes?.length || 0) + (r.library?.length || 0) + (r.formulas?.length || 0) > 0
})

async function fetchResults(kw) {
  if (!kw) {
    result.value = null
    return
  }
  loading.value = true
  error.value = ''
  try {
    result.value = await api('/search?q=' + encodeURIComponent(kw))
  } catch (e) {
    error.value = e.message || '搜索失败，请稍后重试'
    result.value = null
  } finally {
    loading.value = false
  }
}

function submit() {
  const kw = q.value.trim()
  if (!kw) return
  pushSearchHistory(kw)
  if (String(route.query.q || '') === kw) fetchResults(kw)
  else router.replace({ path: '/search', query: { q: kw } })
}

function pick(kw) {
  q.value = kw
  submit()
}

function removeHistory(kw) {
  const next = state.searchHistory.filter((x) => x !== kw)
  state.searchHistory = next
  try {
    localStorage.setItem('sh_search_history', JSON.stringify(next))
  } catch {
    /* ignore */
  }
}

watch(
  () => route.query.q,
  (v) => {
    q.value = String(v || '')
    fetchResults(q.value.trim())
  }
)

onMounted(() => {
  if (q.value.trim()) fetchResults(q.value.trim())
})
</script>

<template>
  <div class="page">
    <div class="container" style="max-width: 880px">
      <form class="search-box" role="search" @submit.prevent="submit">
        <AppIcon name="search" :size="20" style="color: var(--muted)" />
        <input v-model="q" type="search" placeholder="搜索知识点、题目、资料、公式…" aria-label="搜索" autocomplete="off" />
        <button type="submit" class="btn btn-primary btn-sm">搜索</button>
      </form>

      <div v-if="!hasQuery" class="search-suggest">
        <span class="search-suggest-label">热门搜索</span>
        <button v-for="k in hotKeywords" :key="k" type="button" class="chip" @click="pick(k)">{{ k }}</button>
      </div>

      <div v-if="!hasQuery && state.searchHistory.length" class="search-section">
        <div class="search-section-title">
          <AppIcon name="clock" :size="16" style="color: var(--muted)" /> 搜索历史
          <button type="button" class="section-more" style="margin-left: auto" @click="clearSearchHistory">清空</button>
        </div>
        <div class="chip-row">
          <span v-for="h in state.searchHistory" :key="h" class="chip" style="display: inline-flex; align-items: center; gap: 6px">
            <button type="button" @click="pick(h)">{{ h }}</button>
            <button type="button" aria-label="删除" style="opacity: 0.5" @click="removeHistory(h)">×</button>
          </span>
        </div>
      </div>

      <div v-if="loading" class="page-loading" style="min-height: 30vh"><span class="spinner"></span></div>

      <div v-else-if="error" class="empty-state">
        <div class="empty-icon"><AppIcon name="wifi" :size="28" /></div>
        <div class="empty-title">{{ error }}</div>
        <button class="btn btn-primary" type="button" @click="fetchResults(q.trim())">重试</button>
      </div>

      <template v-else-if="hasQuery && result">
        <div v-if="!hasResult" class="empty-state">
          <div class="empty-icon"><AppIcon name="search" :size="28" /></div>
          <div class="empty-title">没有找到「{{ result.query }}」相关内容</div>
          <div style="font-size: 13px">换一个关键词试试，或者看看下面的热门搜索</div>
          <div class="chip-row" style="justify-content: center">
            <button v-for="k in hotKeywords.slice(0, 5)" :key="k" type="button" class="chip" @click="pick(k)">{{ k }}</button>
          </div>
        </div>

        <template v-else>
          <p style="font-size: 13px; color: var(--muted); margin-bottom: 16px">
            找到 {{ result.total }} 条与「{{ result.query }}」相关的结果
          </p>

          <section v-if="result.topics.length" class="search-section">
            <div class="search-section-title">
              <AppIcon name="book" :size="17" style="color: #c4b5fd" /> 知识点
              <span class="tab-count">{{ result.topics.length }}</span>
            </div>
            <div class="search-topic-list">
              <router-link v-for="t in result.topics" :key="t.id" :to="'/topic/' + t.id" class="search-topic-item">
                <div style="min-width: 0">
                  <div class="search-topic-name">
                    {{ t.name }}
                    <span class="pill"><SubjectIcon :subject="t.subject" :size="16" /> {{ t.subjectName }}</span>
                    <span v-if="t.hot" class="pill pill-hot"><AppIcon name="fire" :size="12" /> 热门</span>
                  </div>
                  <div class="search-topic-brief">{{ t.brief }}</div>
                </div>
                <div style="display: flex; align-items: center; gap: 10px; flex-shrink: 0">
                  <span style="font-size: 12px; color: var(--dim)">{{ fmtTime(t.duration) }} · {{ fmtCount(t.views) }} 次学习</span>
                  <AppIcon name="chevronRight" :size="16" class="search-topic-arrow" />
                </div>
              </router-link>
            </div>
          </section>

          <section v-if="result.quizzes.length" class="search-section">
            <div class="search-section-title">
              <AppIcon name="quiz" :size="17" style="color: #c4b5fd" /> 相关题目
              <span class="tab-count">{{ result.quizzes.length }}</span>
            </div>
            <div class="search-topic-list">
              <router-link v-for="qz in result.quizzes" :key="qz.id" :to="'/topic/' + qz.topic" class="search-topic-item">
                <div style="min-width: 0">
                  <div class="search-topic-name" style="font-weight: 600; font-size: 14px">{{ qz.stem }}</div>
                  <div class="search-topic-brief">{{ qz.options.map((o, i) => 'ABCD'[i] + '. ' + o).join('　') }}</div>
                </div>
                <AppIcon name="chevronRight" :size="16" class="search-topic-arrow" />
              </router-link>
            </div>
          </section>

          <section v-if="result.library.length" class="search-section">
            <div class="search-section-title">
              <AppIcon name="folder" :size="17" style="color: #c4b5fd" /> 学习资料
              <span class="tab-count">{{ result.library.length }}</span>
            </div>
            <div class="search-topic-list">
              <router-link v-for="d in result.library" :key="d.id" :to="'/library/' + d.id" class="search-topic-item">
                <div style="min-width: 0">
                  <div class="search-topic-name">
                    {{ d.title }}
                    <span v-if="d.vip" class="pill pill-gold">VIP</span>
                    <span v-else class="pill pill-ok">免费</span>
                  </div>
                  <div class="search-topic-brief">{{ d.desc }}</div>
                </div>
                <AppIcon name="chevronRight" :size="16" class="search-topic-arrow" />
              </router-link>
            </div>
          </section>

          <section v-if="result.formulas.length" class="search-section">
            <div class="search-section-title">
              <AppIcon name="sigma" :size="17" style="color: #c4b5fd" /> 公式
              <span class="tab-count">{{ result.formulas.length }}</span>
            </div>
            <div class="formula-grid" style="margin-top: 0">
              <div v-for="f in result.formulas" :key="f.id" class="formula-card">
                <div class="formula-head">
                  <span class="formula-name">{{ f.name }}</span>
                  <span class="pill">{{ f.category }}</span>
                </div>
                <div class="formula-expr">{{ f.expr }}</div>
                <div class="formula-note">{{ f.note }}</div>
              </div>
            </div>
          </section>
        </template>
      </template>
    </div>
  </div>
</template>
