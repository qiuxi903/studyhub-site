<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import { state, toast, loadHome } from '../store'
import { localWrong } from '../localdata'
import AppIcon from '../components/AppIcon.vue'
import QuizRunner from '../components/QuizRunner.vue'
import SubjectIcon from '../components/SubjectIcon.vue'
import { fmtDate } from '../utils'

// 错题本：随堂练习 / 题库里答错的题自动进入；重练答对后移入「已掌握」。
const letters = ['A', 'B', 'C', 'D', 'E', 'F']

const items = ref([])
const bySubject = ref({})
const tab = ref('active') // active | mastered
const subject = ref('')
const loading = ref(false)
const error = ref('')
const expanded = ref('')
const practice = ref(null) // { quizzes, subject }
const practicing = ref(false)

function subjectName(id) {
  const s = (state.home?.subjects || []).find((x) => x.id === id)
  return s ? s.name : id
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    if (state.user) {
      const res = await api('/me/wrongbook')
      items.value = res.items || []
      bySubject.value = res.bySubject || {}
    } else {
      // 游客：本机记录的错题 ID，从题库接口补全题目
      const counts = localWrong.counts()
      const res = await api('/quizzes')
      const list = []
      const by = {}
      for (const q of res.quizzes || []) {
        if (!counts[q.id]) continue
        list.push({ quiz: q, wrongCount: counts[q.id], lastChoice: -1, active: true, mastered: false })
        by[q.subject] = (by[q.subject] || 0) + 1
      }
      items.value = list
      bySubject.value = by
    }
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

const pool = computed(() => items.value.filter((it) => (tab.value === 'active' ? !it.mastered : it.mastered)))
const shown = computed(() => (subject.value ? pool.value.filter((it) => it.quiz.subject === subject.value) : pool.value))
const subjects = computed(() => {
  if (tab.value === 'active') return Object.entries(bySubject.value).map(([id, n]) => ({ id, n }))
  const m = {}
  for (const it of pool.value) m[it.quiz.subject] = (m[it.quiz.subject] || 0) + 1
  return Object.entries(m).map(([id, n]) => ({ id, n }))
})

function switchTab(t) {
  tab.value = t
  subject.value = ''
  expanded.value = ''
}

function startPractice() {
  const list = shown.value.slice(0, 10)
  if (!list.length) {
    toast('这个范围内没有错题')
    return
  }
  practice.value = {
    subject: subject.value || list[0].quiz.subject,
    quizzes: list.map((it) => ({ id: it.quiz.id, subject: it.quiz.subject, stem: it.quiz.stem, options: it.quiz.options })),
  }
  practicing.value = true
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function onGraded() {
  // 重练结束后刷新列表（服务端或本机已更新掌握状态）
  setTimeout(load, 600)
}

function toggle(it) {
  expanded.value = expanded.value === it.quiz.id ? '' : it.quiz.id
}

async function resolve(it) {
  try {
    if (state.user) await api('/me/wrongbook/resolve', { method: 'POST', body: { ids: [it.quiz.id] } })
    else localWrong.remove([it.quiz.id])
    it.mastered = true
    toast('已标记为掌握', 'ok')
  } catch (e) {
    toast(e.message || '操作失败', 'error')
  }
}

async function remove(it) {
  try {
    if (state.user) await api('/me/wrongbook/remove', { method: 'POST', body: { ids: [it.quiz.id] } })
    else localWrong.remove([it.quiz.id])
    items.value = items.value.filter((x) => x !== it)
    toast('已移出错题本')
  } catch (e) {
    toast(e.message || '操作失败', 'error')
  }
}

function optionClass(it, oi) {
  const d = it.quiz
  return {
    correct: oi === d.answer,
    wrong: oi === it.lastChoice && oi !== d.answer,
    disabled: true,
  }
}

onMounted(() => {
  if (!state.home) loadHome().catch(() => {})
  load()
})
</script>

<template>
  <div class="page">
    <div class="container container-narrow">
      <section class="page-hero">
        <div class="page-hero-inner">
          <span class="page-kicker"><AppIcon name="bookmark" :size="13" /> 错题本</span>
          <h1 class="page-title">错题本</h1>
          <p class="page-desc">
            做错的题会自动收进来。重练答对或手动标记后进入「已掌握」。
            <template v-if="!state.user">未登录的错题保存在本机，<router-link :to="{ path: '/login', query: { redirect: '/wrongbook' } }" style="color: #a9c1ff; font-weight: 700">登录后同步</router-link>。</template>
          </p>
        </div>
      </section>

      <!-- 重练 -->
      <section v-if="practice && practicing" class="panel">
        <div class="panel-head">
          <h2 class="panel-title"><AppIcon name="quiz" :size="18" style="color: #c4b5fd" /> 错题重练{{ subject ? ' · ' + subjectName(practice.subject) : '' }}</h2>
          <button class="btn btn-ghost btn-sm" type="button" @click="practice = null; practicing = false">退出重练</button>
        </div>
        <QuizRunner :quizzes="practice.quizzes" :subject="practice.subject" wrong-mode @graded="onGraded">
          <template #result-actions>
            <button class="btn btn-primary btn-sm" type="button" @click="practice = null; practicing = false; load()">返回错题本</button>
          </template>
        </QuizRunner>
      </section>

      <template v-else>
        <div class="tabs" role="tablist">
          <button type="button" :class="{ active: tab === 'active' }" @click="switchTab('active')">
            待复习 <span class="tab-count">{{ items.filter((i) => !i.mastered).length }}</span>
          </button>
          <button type="button" :class="{ active: tab === 'mastered' }" @click="switchTab('mastered')">
            已掌握 <span class="tab-count">{{ items.filter((i) => i.mastered).length }}</span>
          </button>
        </div>

        <div v-if="items.length" class="wrong-toolbar">
          <div class="chip-row">
            <button type="button" class="chip" :class="{ active: subject === '' }" @click="subject = ''">全部</button>
            <button v-for="s in subjects" :key="s.id" type="button" class="chip" :class="{ active: subject === s.id }" @click="subject = s.id">
              <SubjectIcon :subject="s.id" :size="14" /> {{ subjectName(s.id) }} {{ s.n }}
            </button>
          </div>
          <button v-if="tab === 'active' && shown.length" type="button" class="btn btn-primary btn-sm" @click="startPractice">
            <AppIcon name="play" :size="14" /> 重练{{ subject ? '本学科' : '' }}（最多 10 题）
          </button>
        </div>

        <div v-if="loading" class="page-loading" style="min-height: 200px"><span class="spinner"></span></div>
        <div v-else-if="error" class="empty-state">
          <div class="empty-icon"><AppIcon name="wifi" :size="26" /></div>
          <div class="empty-title">{{ error }}</div>
          <button class="btn btn-primary btn-sm" type="button" @click="load">重试</button>
        </div>
        <div v-else-if="!shown.length" class="empty-state panel">
          <div class="empty-icon"><AppIcon :name="tab === 'active' ? 'bookmark' : 'trophy'" :size="28" /></div>
          <div class="empty-title">{{ tab === 'active' ? (items.length ? '这个学科没有待复习的错题' : '错题本是空的，继续保持') : '还没有已掌握的错题' }}</div>
          <router-link to="/quiz" class="btn btn-primary btn-sm">去题库刷题</router-link>
        </div>

        <div v-else class="wrong-list">
          <article v-for="it in shown" :key="it.quiz.id" class="panel wrong-item" :class="{ open: expanded === it.quiz.id }">
            <button type="button" class="wrong-head" @click="toggle(it)">
              <SubjectIcon :subject="it.quiz.subject" :size="20" />
              <div class="wrong-main">
                <div class="wrong-stem">{{ it.quiz.stem }}</div>
                <div class="wrong-meta">
                  <span>{{ subjectName(it.quiz.subject) }}</span>
                  <span v-if="it.wrongCount > 1">错 {{ it.wrongCount }} 次</span>
                  <span v-if="it.lastChoice >= 0">上次选 {{ letters[it.lastChoice] }}</span>
                  <span v-if="it.mastered">掌握于 {{ fmtDate(it.masteredAt) }}</span>
                </div>
              </div>
              <AppIcon name="chevronDown" :size="16" class="wrong-chev" />
            </button>
            <div v-if="expanded === it.quiz.id" class="wrong-body">
              <div class="quiz-options">
                <div v-for="(opt, oi) in it.quiz.options" :key="oi" class="quiz-opt" :class="optionClass(it, oi)">
                  <span class="opt-letter">{{ letters[oi] }}</span>
                  <span>{{ opt }}</span>
                </div>
              </div>
              <div v-if="it.quiz.explain" class="quiz-explain"><b>解析：</b>{{ it.quiz.explain }}</div>
              <div class="wrong-actions">
                <router-link v-if="it.topicName" :to="'/topic/' + it.quiz.topic" class="btn btn-ghost btn-sm">去看讲解</router-link>
                <button v-if="!it.mastered" type="button" class="btn btn-primary btn-sm" @click="resolve(it)"><AppIcon name="check" :size="14" /> 标记已掌握</button>
                <button type="button" class="btn btn-danger btn-sm" @click="remove(it)">移出错题本</button>
              </div>
            </div>
          </article>
        </div>
      </template>
    </div>
  </div>
</template>
