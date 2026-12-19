<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { state, toast, requireLogin } from '../store'
import { settings } from '../settings'
import { localFav, localNote, localMastery, localVersion } from '../localdata'
import AppIcon from '../components/AppIcon.vue'
import VideoPlayer from '../components/VideoPlayer.vue'
import QuizRunner from '../components/QuizRunner.vue'
import SubjectIcon from '../components/SubjectIcon.vue'
import CommentSection from '../components/CommentSection.vue'
import { fmtTime, fmtCount, getLocalProgress, setLocalProgress } from '../utils'

const route = useRoute()
const router = useRouter()

const data = ref(null)
const loading = ref(true)
const error = ref('')
const tab = ref(route.query.tab === 'quiz' || route.query.tab === 'comments' ? route.query.tab : 'points')
const favoriting = ref(false)
const commentCount = ref(0)
const player = ref(null)

// 要点掌握 / 学习笔记
const mastered = ref([])
const note = ref('')
const noteState = ref('') // '' | saving | saved
let noteTimer = null
let noteLoaded = false

// 播放结束后的「下一个」
const nextTopic = ref(null)
const nextCountdown = ref(0)
let nextTimer = null

let saveTimer = null
let pendingProgress = null

const topic = computed(() => data.value?.topic)
const subject = computed(() => data.value?.subject)
const related = computed(() => data.value?.related || [])
const points = computed(() => (topic.value?.points || []).map((p) => (typeof p === 'string' ? { text: p } : p)))
const masteredSet = computed(() => new Set(mastered.value))
const masteryPct = computed(() => (points.value.length ? Math.round((mastered.value.length / points.value.length) * 100) : 0))
const isFav = computed(() => !!data.value?.favorited || (localVersion.n, localFav.has(route.params.id)))

const subjectStyle = computed(() => {
  if (!subject.value) return {}
  const c = subject.value.color || []
  return { background: c.length >= 2 ? c[1] : 'var(--card-3)', color: '#fff' }
})

const startTime = computed(() => {
  const p = data.value?.progress
  if (p && p.position > 5) return p.position
  const lp = getLocalProgress(route.params.id)
  if (lp && lp.position > 5) return lp.position
  return 0
})

const lastProgressText = computed(() => {
  const p = data.value?.progress || getLocalProgress(route.params.id)
  if (!p || !p.position || p.position < 5) return ''
  const dur = p.duration || topic.value?.duration || 0
  if (dur > 0 && p.position >= dur - 3) return '已学完'
  const pct = dur > 0 ? Math.min(100, Math.round((p.position / dur) * 100)) : 0
  return `上次看到 ${fmtTime(p.position)}${pct ? `（${pct}%）` : ''}`
})

const noteSavedText = computed(() => {
  if (!note.value) return ''
  if (noteState.value === 'saving') return '保存中…'
  return state.user ? '已同步到云端' : '未登录 · 已保存在本机'
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    const res = await api('/topics/' + route.params.id)
    data.value = res
    commentCount.value = res.commentCount || 0
    noteLoaded = true
    if (state.user) {
      note.value = res.note ? res.note.content : ''
      mastered.value = res.mastery || []
    } else {
      note.value = localNote.get(res.topic.id)?.content || ''
      mastered.value = localMastery.get(res.topic.id)
    }
    // 下一个知识点：优先学科主列表里的下一个，否则取相关推荐第一个
    const list = []
    if (res.subject) list.push(...(res.subject.topics || []), ...(res.subject.extra || []))
    let idx = list.findIndex((t) => t.id === res.topic.id)
    nextTopic.value = idx >= 0 && idx + 1 < list.length ? list[idx + 1] : (res.related || [])[0] || null
  } catch (e) {
    error.value = e.message || '加载失败'
    data.value = null
  } finally {
    loading.value = false
  }
}

function goBack() {
  if (window.history.length > 1) router.back()
  else router.push('/')
}

// ---- 进度 ----
function onProgress({ position, duration }) {
  setLocalProgress(route.params.id, position, duration)
  if (!state.user) return
  pendingProgress = { topicId: route.params.id, position, duration }
  if (saveTimer) return
  saveTimer = setTimeout(flushProgress, 1800)
}

function flushProgress() {
  if (saveTimer) {
    clearTimeout(saveTimer)
    saveTimer = null
  }
  if (!pendingProgress || !state.user) return
  const body = {
    topicId: pendingProgress.topicId,
    position: Math.round(pendingProgress.position * 10) / 10,
    duration: Math.round((pendingProgress.duration || 0) * 10) / 10,
  }
  pendingProgress = null
  api('/history', { method: 'POST', body }).catch(() => {})
}

// ---- 收藏：游客存本机，登录存云端 ----
async function toggleFavorite() {
  if (!topic.value) return
  if (!state.user) {
    const on = localFav.toggle(topic.value.id)
    toast(on ? '已收藏到本机，登录后会自动同步' : '已取消收藏')
    return
  }
  if (favoriting.value) return
  favoriting.value = true
  try {
    if (data.value.favorited) {
      await api('/favorites/' + topic.value.id, { method: 'DELETE' })
      data.value.favorited = false
      toast('已取消收藏')
    } else {
      await api('/favorites/' + topic.value.id, { method: 'POST' })
      data.value.favorited = true
      toast('已收藏，可在「我的」查看', 'ok')
    }
  } catch (e) {
    toast(e.message || '操作失败', 'error')
  } finally {
    favoriting.value = false
  }
}

// ---- 要点掌握 ----
function toggleMastered(i) {
  const set = new Set(mastered.value)
  if (set.has(i)) set.delete(i)
  else set.add(i)
  mastered.value = [...set].sort((a, b) => a - b)
  if (state.user) {
    api(`/topics/${topic.value.id}/mastery`, { method: 'PUT', body: { indices: mastered.value } }).catch(() => toast('掌握状态保存失败', 'error'))
  } else {
    localMastery.set(topic.value.id, mastered.value)
  }
}

function jumpTo(t) {
  if (player.value) {
    player.value.seekTo(t)
  }
  window.scrollTo({ top: 0, behavior: settings.reduceMotion ? 'auto' : 'smooth' })
  toast('已跳转到 ' + fmtTime(t))
}

// ---- 学习笔记：输入后 1 秒自动保存 ----
function onNoteInput() {
  if (!noteLoaded) return
  noteState.value = 'saving'
  if (noteTimer) clearTimeout(noteTimer)
  noteTimer = setTimeout(saveNote, 1000)
}

function saveNote() {
  noteTimer = null
  const content = note.value
  const id = topic.value?.id
  if (!id) return
  if (!state.user) {
    localNote.set(id, content)
    noteState.value = 'saved'
    return
  }
  if (content.length > 5000) return
  api(`/topics/${id}/note`, { method: 'PUT', body: { content } })
    .then(() => { noteState.value = 'saved' })
    .catch(() => { noteState.value = ''; toast('笔记保存失败，请检查网络', 'error') })
}

async function copyNotes() {
  const lines = [`# ${subject.value?.name || ''} · ${topic.value.name}`, '']
  points.value.forEach((p, i) => lines.push(`${i + 1}. ${p.text}${p.t ? `（${fmtTime(p.t)}）` : ''}`))
  if (note.value.trim()) lines.push('', '## 我的笔记', note.value.trim())
  const textOut = lines.join('\n')
  try {
    await navigator.clipboard.writeText(textOut)
    toast('要点和笔记已复制', 'ok')
  } catch {
    toast('当前浏览器不支持一键复制，请手动选择文本')
  }
}

function exportNotes() {
  const lines = [`# ${subject.value?.name || ''} · ${topic.value.name}`, '', '## 本节要点']
  points.value.forEach((p, i) => lines.push(`- [${masteredSet.value.has(i) ? 'x' : ' '}] ${i + 1}. ${p.text}${p.t ? `（${fmtTime(p.t)}）` : ''}`))
  if (note.value.trim()) lines.push('', '## 我的笔记', '', note.value.trim())
  lines.push('', `来源：${state.site.name}`)
  const blob = new Blob([lines.join('\n')], { type: 'text/markdown;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${topic.value.name}-学习笔记.md`
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 2000)
}

// ---- 播放结束：自动连播 ----
function onEnded() {
  if (!nextTopic.value) return
  if (!settings.autoNext) return
  nextCountdown.value = 5
  clearInterval(nextTimer)
  nextTimer = setInterval(() => {
    nextCountdown.value--
    if (nextCountdown.value <= 0) {
      clearInterval(nextTimer)
      playNext()
    }
  }, 1000)
}

function playNext() {
  if (nextTimer) clearInterval(nextTimer)
  nextTimer = null
  if (nextTopic.value) router.push('/topic/' + nextTopic.value.id)
}

function cancelNext() {
  if (nextTimer) clearInterval(nextTimer)
  nextTimer = null
}

function seekTopic(t) {
  router.push('/topic/' + t.id)
}

function openSideAd(ad) {
  api(`/ads/${ad.id}/click`, { method: 'POST' }).catch(() => {})
  router.push(ad.link)
}

onMounted(load)
onBeforeUnmount(() => {
  flushProgress()
  if (noteTimer) {
    clearTimeout(noteTimer)
    noteTimer = null
    saveNote()
  }
  cancelNext()
})
</script>

<template>
  <div class="page topic-page">
    <div v-if="loading" class="page-loading"><span class="spinner"></span></div>

    <div v-else-if="error || !topic" class="container">
      <div class="empty-state">
        <div class="empty-icon"><AppIcon name="info" :size="28" /></div>
        <div class="empty-title">{{ error || '知识点不存在' }}</div>
        <div style="display: flex; gap: 10px">
          <button class="btn btn-ghost" type="button" @click="goBack">返回上一页</button>
          <router-link to="/" class="btn btn-primary">回首页</router-link>
        </div>
      </div>
    </div>

    <div v-else class="container">
      <div class="topic-crumbs">
        <button class="back-btn" type="button" @click="goBack">
          <AppIcon name="chevronLeft" :size="16" /> 返回
        </button>
        <span class="crumb-sep">/</span>
        <router-link :to="'/subject/' + subject.id" class="crumb-link">{{ subject.name }}</router-link>
        <span class="crumb-sep">/</span>
        <span class="crumb-cur">{{ topic.name }}</span>
      </div>

      <div class="topic-layout">
        <div class="topic-main">
          <div class="player-wrap">
            <VideoPlayer
              ref="player"
              :src="topic.video"
              :poster="topic.poster"
              :title="`${subject.name} · ${topic.name}`"
              :start-time="startTime"
              @progress="onProgress"
              @ended="onEnded"
            >
              <template #ended>
                <div v-if="nextTopic" class="next-card">
                  <SubjectIcon :subject="subject.id" :size="34" class="next-card-icon" />
                  <div class="next-card-main">
                    <span class="next-card-label">即将播放下一个知识点</span>
                    <span class="next-card-name">{{ nextTopic.name }}</span>
                  </div>
                  <div class="next-card-actions">
                    <button class="btn btn-sm next-btn" type="button" @click.stop="cancelNext">
                      <AppIcon name="close" :size="14" /> 取消
                    </button>
                    <button class="btn btn-primary btn-sm next-btn" type="button" @click.stop="playNext">
                      {{ nextCountdown ? `播放 (${nextCountdown}s)` : '立即播放' }}
                      <AppIcon name="next" :size="14" />
                    </button>
                    <button class="icon-btn next-btn" type="button" aria-label="重新播放" @click.stop="player && player.replay()">
                      <AppIcon name="retry" :size="18" />
                    </button>
                  </div>
                </div>
                <button v-else class="big-play" type="button" aria-label="重新播放" @click.stop="player && player.replay()">
                  <AppIcon name="retry" :size="30" />
                </button>
              </template>
            </VideoPlayer>
          </div>

          <!-- 哔哩哔哩视频来源信息 -->
          <div v-if="topic.videoSource === 'bilibili'" class="video-source">
            <span class="video-source-badge"><AppIcon name="video" :size="15" /> 哔哩哔哩</span>
            <div class="video-source-main">
              <div class="video-source-title">{{ topic.videoTitle || topic.name }}</div>
              <div class="video-source-sub">UP主：{{ topic.videoAuthor || '—' }} · 由本站播放器代理播放</div>
            </div>
            <a :href="topic.videoUrl" class="video-source-link" target="_blank" rel="noopener noreferrer" :title="topic.videoUrl">
              源视频地址 <AppIcon name="external" :size="14" />
            </a>
          </div>

          <div class="topic-head">
            <div class="topic-head-main">
              <div class="topic-tags">
                <span class="pill" :style="subjectStyle"><SubjectIcon :subject="subject.id" :size="16" /> {{ subject.name }}</span>
                <span v-if="topic.featured" class="pill pill-accent">专题精讲</span>
                <span v-if="topic.hot" class="pill pill-hot"><AppIcon name="fire" :size="12" /> 热门</span>
              </div>
              <h1 class="topic-title">{{ topic.name }}</h1>
              <p class="topic-brief">{{ topic.brief }}</p>
              <div class="topic-meta">
                <span><AppIcon name="eye" :size="15" /> {{ fmtCount(topic.views) }} 次学习</span>
                <span><AppIcon name="clock" :size="15" /> {{ fmtTime(topic.duration) }}</span>
                <span>共 {{ points.length }} 个要点</span>
                <span v-if="lastProgressText" style="color: #c4b5fd"><AppIcon name="timer" :size="15" /> {{ lastProgressText }}</span>
              </div>
            </div>
            <div class="topic-actions">
              <button
                class="btn"
                :class="isFav ? 'btn-fav-active' : 'btn-ghost'"
                type="button"
                :disabled="favoriting"
                @click="toggleFavorite"
              >
                <AppIcon :name="isFav ? 'heartFill' : 'heart'" :size="17" />
                {{ isFav ? '已收藏' : '收藏' }}
              </button>
            </div>
          </div>

          <div class="tabs" role="tablist">
            <button type="button" :class="{ active: tab === 'points' }" @click="tab = 'points'">
              知识点讲解<span v-if="points.length && mastered.length" class="tab-count">{{ mastered.length }}/{{ points.length }}</span>
            </button>
            <button type="button" :class="{ active: tab === 'quiz' }" @click="tab = 'quiz'">
              随堂练习 <span class="tab-count">{{ data.quizzes.length }}</span>
            </button>
            <button type="button" :class="{ active: tab === 'comments' }" @click="tab = 'comments'">
              评论 <span class="tab-count">{{ commentCount }}</span>
            </button>
          </div>

          <!-- 知识点讲解 + 学习笔记 -->
          <section v-if="tab === 'points'" class="study-grid">
            <div class="panel points-panel">
              <div class="panel-head">
                <h2 class="panel-title"><AppIcon name="bulb" :size="18" style="color: #f5c451" /> 本节要点</h2>
                <div class="mastery-summary">
                  <span>已掌握 {{ mastered.length }}/{{ points.length }}</span>
                  <span class="mastery-bar"><i :style="{ width: masteryPct + '%' }"></i></span>
                </div>
              </div>
              <ol class="points-list">
                <li v-for="(p, i) in points" :key="i" :class="{ done: masteredSet.has(i) }">
                  <button type="button" class="point-check" :aria-label="masteredSet.has(i) ? '标记为未掌握' : '标记为已掌握'" @click="toggleMastered(i)">
                    <AppIcon :name="masteredSet.has(i) ? 'checkSquare' : 'square'" :size="18" />
                  </button>
                  <div class="point-body">
                    <span class="point-text">{{ p.text }}</span>
                    <button v-if="p.t" type="button" class="point-jump" @click="jumpTo(p.t)">
                      <AppIcon name="play" :size="11" /> {{ fmtTime(p.t) }}
                    </button>
                  </div>
                </li>
              </ol>
              <p v-if="!points.length" class="muted-text">这个知识点暂时没有整理要点，看视频时可以自己记在右边的笔记里。</p>
              <div class="study-tip">
                <AppIcon name="bulb" :size="15" style="flex-shrink: 0; margin-top: 4px" />
                <span>看完一个要点就勾选一个；带时间的要点可以直接跳到视频对应片段复看。全部勾选后，这个知识点会在「学习报告」里计入已掌握。</span>
              </div>
            </div>

            <div class="panel note-panel">
              <div class="panel-head">
                <h2 class="panel-title"><AppIcon name="note" :size="18" style="color: #c4b5fd" /> 学习笔记</h2>
                <div class="note-actions">
                  <button class="c-act" type="button" @click="copyNotes"><AppIcon name="copy" :size="14" /> 复制</button>
                  <button class="c-act" type="button" @click="exportNotes"><AppIcon name="download" :size="14" /> 导出</button>
                </div>
              </div>
              <textarea
                v-model="note"
                class="note-editor"
                maxlength="5000"
                :placeholder="state.user ? '记下你的理解、易错点、老师补充的口诀…输入后自动保存' : '记下你的理解、易错点、老师补充的口诀…（未登录时保存在本机，登录后自动同步）'"
                @input="onNoteInput"
              ></textarea>
              <div class="note-foot">
                <span class="note-status" :class="{ ok: noteState === 'saved' }">
                  <template v-if="noteState === 'saving'">保存中…</template>
                  <template v-else>{{ noteSavedText }}</template>
                </span>
                <span>{{ note.length }} / 5000</span>
              </div>
            </div>
          </section>

          <!-- 随堂练习 -->
          <section v-else-if="tab === 'quiz'" class="panel">
            <h2 class="panel-title"><AppIcon name="quiz" :size="18" style="color: #c4b5fd" /> 随堂练习</h2>
            <QuizRunner :quizzes="data.quizzes" :subject="subject.id">
              <template #result-actions>
                <router-link to="/quiz" class="btn btn-ghost btn-sm">去题库刷更多</router-link>
                <router-link v-if="!state.user" :to="{ path: '/login', query: { redirect: route.fullPath } }" class="btn btn-ghost btn-sm">
                  登录保存成绩
                </router-link>
              </template>
            </QuizRunner>
          </section>

          <!-- 评论 -->
          <section v-else class="panel">
            <CommentSection :topic-id="topic.id" @count="commentCount = $event" />
          </section>
        </div>

        <!-- 侧栏 -->
        <aside class="topic-side">
          <div v-if="related.length" class="side-card">
            <div class="side-title"><AppIcon name="book" :size="16" style="color: #c4b5fd" /> 同学科知识点</div>
            <div class="side-list">
              <router-link v-for="t in related" :key="t.id" :to="'/topic/' + t.id" class="side-item">
                <span class="side-name">{{ t.icon ? t.icon + ' ' : '' }}{{ t.name }}</span>
                <span class="side-dur">{{ fmtTime(t.duration) }}</span>
              </router-link>
            </div>
          </div>

          <div v-if="data.ads && data.ads.length && settings.homeAds" class="side-card" style="padding: 12px">
            <div class="side-title" style="margin-bottom: 10px"><AppIcon name="target" :size="15" /> 精选专题</div>
            <div style="display: flex; flex-direction: column; gap: 10px">
              <button
                v-for="ad in data.ads.slice(0, 2)"
                :key="ad.id"
                type="button"
                class="promo-side"
                style="text-align: left; padding: 0; border: none"
                @click="openSideAd(ad)"
              >
                <span class="adm-tag">专题</span>
                <img :src="ad.poster" :alt="`${ad.title} ${ad.subtitle}`" loading="lazy" />
                <span class="promo-side-info">
                  <b>{{ ad.title }}</b>
                  <span>{{ ad.subtitle }} · 点击查看</span>
                </span>
              </button>
            </div>
          </div>

          <div class="side-card">
            <div class="side-title"><AppIcon name="folder" :size="16" style="color: #c4b5fd" /> 配套资料</div>
            <p style="font-size: 13px; color: var(--muted); line-height: 1.7; margin-bottom: 10px">
              想要可打印的公式、词汇与答题模板？去资料库看看，免费资料可直接下载。
            </p>
            <router-link to="/library" class="btn btn-ghost btn-sm btn-block">进入资料库 <AppIcon name="arrowRight" :size="14" /></router-link>
          </div>
        </aside>
      </div>
    </div>
  </div>
</template>
