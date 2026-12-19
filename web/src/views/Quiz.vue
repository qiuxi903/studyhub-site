<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { state, loadHome, toast } from '../store'
import AppIcon from '../components/AppIcon.vue'
import QuizRunner from '../components/QuizRunner.vue'
import SubjectIcon from '../components/SubjectIcon.vue'

const route = useRoute()
const router = useRouter()

const allQuizzes = ref([])
const loading = ref(true)
const error = ref('')
const selected = ref(String(route.query.subject || ''))
const practice = ref(null)
let practiceSeq = 0

const subjects = computed(() => state.home?.subjects || [])
const filtered = computed(() => {
  if (!selected.value) return allQuizzes.value
  return allQuizzes.value.filter((q) => q.subject === selected.value)
})
const selectedSubject = computed(() => subjects.value.find((s) => s.id === selected.value) || null)

function subjectName(id) {
  const s = subjects.value.find((x) => x.id === id)
  return s ? s.name : id
}

function shuffle(arr) {
  const a = arr.slice()
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[a[i], a[j]] = [a[j], a[i]]
  }
  return a
}

function startPractice(mode) {
  const pool = filtered.value
  if (!pool.length) {
    toast('当前分类下暂无题目')
    return
  }
  let list
  let title
  if (mode === 'random5') {
    list = shuffle(pool).slice(0, Math.min(5, pool.length))
    title = `随机 5 题${selectedSubject.value ? ' · ' + selectedSubject.value.name : ''}`
  } else if (mode === 'random10') {
    list = shuffle(pool).slice(0, Math.min(10, pool.length))
    title = `随机 10 题${selectedSubject.value ? ' · ' + selectedSubject.value.name : ''}`
  } else {
    list = pool.slice()
    title = `顺序练习${selectedSubject.value ? ' · ' + selectedSubject.value.name : ''}`
  }
  practiceSeq += 1
  practice.value = { key: 'p' + practiceSeq, title, list, subject: selected.value || list[0]?.subject || '' }
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function exitPractice() {
  practice.value = null
}

function selectSubject(id) {
  selected.value = id
  const query = { ...route.query }
  if (id) query.subject = id
  else delete query.subject
  router.replace({ path: '/quiz', query })
}

function onGraded(data) {
  if (data.score === 100) toast('全对！太厉害了', 'ok')
}

async function loadQuizzes() {
  loading.value = true
  error.value = ''
  try {
    const res = await api('/quizzes')
    allQuizzes.value = res.quizzes || []
  } catch (e) {
    error.value = e.message || '题库加载失败'
  } finally {
    loading.value = false
  }
}

watch(
  () => route.query.subject,
  (v) => {
    const next = String(v || '')
    if (next !== selected.value) {
      selected.value = next
      practice.value = null
    }
  }
)

onMounted(() => {
  loadHome().catch(() => {})
  loadQuizzes()
})
</script>

<template>
  <div class="page">
    <div class="container">
      <!-- 答题模式 -->
      <template v-if="practice">
        <div class="quiz-practice-head">
          <button class="back-btn" type="button" @click="exitPractice">
            <AppIcon name="chevronLeft" :size="16" /> 返回题库
          </button>
          <div class="quiz-practice-title">
            <b>{{ practice.title }}</b>
            <span>共 {{ practice.list.length }} 题 · 选完统一交卷，自动判分并给出解析</span>
          </div>
        </div>
        <div class="panel">
          <QuizRunner :key="practice.key" :quizzes="practice.list" :subject="practice.subject" @graded="onGraded">
            <template #result-actions>
              <button class="btn btn-ghost btn-sm" type="button" @click="exitPractice">返回题库</button>
              <button class="btn btn-ghost btn-sm" type="button" @click="startPractice('order')">换一组继续练</button>
            </template>
          </QuizRunner>
        </div>
      </template>

      <!-- 题库首页 -->
      <template v-else>
        <section class="page-hero">
          <div class="page-hero-inner">
            <span class="page-kicker"><AppIcon name="quiz" :size="13" /> 在线自测</span>
            <h1 class="page-title">题库</h1>
            <p class="page-desc">覆盖九大学科高频单选，选完统一交卷，自动判分 + 逐题解析；登录后自动记录成绩与平均分。</p>
          </div>
        </section>

        <div class="chip-row" style="margin-bottom: 18px">
          <button type="button" class="chip" :class="{ active: selected === '' }" @click="selectSubject('')">全部学科</button>
          <button
            v-for="s in subjects"
            :key="s.id"
            type="button"
            class="chip"
            :class="{ active: selected === s.id }"
            @click="selectSubject(s.id)"
          ><SubjectIcon :subject="s.id" :size="16" /> {{ s.name.replace('知识', '') }}</button>
        </div>

        <div v-if="loading" class="page-loading" style="min-height: 28vh"><span class="spinner"></span></div>

        <div v-else-if="error" class="empty-state">
          <div class="empty-icon"><AppIcon name="wifi" :size="28" /></div>
          <div class="empty-title">{{ error }}</div>
          <button class="btn btn-primary" type="button" @click="loadQuizzes">重试</button>
        </div>

        <template v-else>
          <div class="quiz-intro-grid">
            <button type="button" class="quiz-mode-card" :disabled="!filtered.length" @click="startPractice('order')">
              <b><AppIcon name="quiz" :size="18" style="color: #c4b5fd" /> 顺序练习</b>
              <span>按知识点顺序完成全部 {{ filtered.length }} 题，适合系统复习</span>
            </button>
            <button type="button" class="quiz-mode-card" :disabled="!filtered.length" @click="startPractice('random5')">
              <b><AppIcon name="retry" :size="18" style="color: #f5c451" /> 随机 5 题</b>
              <span>碎片时间快速自测，每次抽题都不一样</span>
            </button>
            <button type="button" class="quiz-mode-card" :disabled="!filtered.length" @click="startPractice('random10')">
              <b><AppIcon name="fire" :size="18" style="color: #ff7aa8" /> 随机 10 题</b>
              <span>一次小测验，检验这一阶段的掌握程度</span>
            </button>
          </div>

          <div class="section-head">
            <div>
              <h2 class="section-title">题目预览</h2>
              <p class="section-sub">{{ selectedSubject ? selectedSubject.name : '全部学科' }} · 共 {{ filtered.length }} 题</p>
            </div>
            <router-link to="/library" class="section-more">做完去资料库巩固 <AppIcon name="chevronRight" :size="14" /></router-link>
          </div>

          <div v-if="!filtered.length" class="empty-state">
            <div class="empty-icon"><AppIcon name="quiz" :size="28" /></div>
            <div class="empty-title">这个分类暂时没有题目，换一个学科试试</div>
          </div>

          <div v-else class="quiz-preview-list">
            <div v-for="(q, i) in filtered.slice(0, 8)" :key="q.id" class="quiz-preview-item">
              <b>Q{{ i + 1 }}.</b>{{ q.stem }}
              <span class="pill" style="margin-left: 8px"><SubjectIcon :subject="q.subject" :size="15" /> {{ subjectName(q.subject) }}</span>
            </div>
            <div v-if="filtered.length > 8" style="text-align: center; font-size: 13px; color: var(--muted); padding: 6px 0">
              还有 {{ filtered.length - 8 }} 题，点击上方任意模式开始练习即可查看全部
            </div>
          </div>
        </template>
      </template>
    </div>
  </div>
</template>

<style scoped>
.quiz-practice-head {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 14px;
  flex-wrap: wrap;
}
.quiz-practice-head .back-btn {
  margin-bottom: 0;
}
.quiz-practice-title {
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.quiz-practice-title b {
  font-size: 17px;
  font-weight: 800;
}
.quiz-practice-title span {
  font-size: 12.5px;
  color: var(--muted);
}
</style>
