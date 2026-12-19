<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { api } from '../api'
import { state, logout, toast, loadHome, refreshUnread } from '../store'
import { localFav, localWrong, localNote, localMastery, localVersion } from '../localdata'
import AppIcon from '../components/AppIcon.vue'
import LoginForm from '../components/LoginForm.vue'
import SettingsPanel from '../components/SettingsPanel.vue'
import SubjectIcon from '../components/SubjectIcon.vue'
import { fmtDate, fmtDateTime, fmtTime } from '../utils'

const overview = ref(null)
const notes = ref([])
const myComments = ref([])
const commentsTotal = ref(0)
const loading = ref(false)
const error = ref('')
const activeTab = ref('favorites')
const showSettings = ref(false)
const settingsTab = ref('account')
const rec = ref([]) // 按学习画像推荐的 6 个知识点

// 收藏夹工具
const favSearch = ref('')
const folder = ref('')
const manage = ref(false)
const picked = reactive({})
const editing = ref(null) // { id, folder, note }
const editForm = reactive({ folder: '', note: '' })
const moving = ref(false)
const moveFolder = ref('')

const tabs = computed(() => {
  const o = overview.value
  return [
    { key: 'favorites', label: '我的收藏', count: o?.favorites?.length || 0 },
    { key: 'history', label: '观看历史', count: o?.history?.length || 0 },
    { key: 'quiz', label: '答题记录', count: o?.quizAttempts?.length || 0 },
    { key: 'notes', label: '学习笔记', count: notes.value.length },
    { key: 'comments', label: '我的评论', count: commentsTotal.value },
    { key: 'downloads', label: '下载记录', count: o?.downloads?.length || 0 },
  ]
})

const stats = computed(
  () =>
    overview.value?.stats || {
      favoriteCount: 0,
      historyCount: 0,
      quizCount: 0,
      downloadCount: 0,
      avgScore: 0,
      streak: 0,
      focusMinutes: 0,
      wrongbook: 0,
      comments: 0,
    }
)

const folders = computed(() => overview.value?.folders || [])

const filteredFavs = computed(() => {
  let list = overview.value?.favorites || []
  if (folder.value === '__none') list = list.filter((f) => !f.folder)
  else if (folder.value) list = list.filter((f) => f.folder === folder.value)
  const kw = favSearch.value.trim().toLowerCase()
  if (kw) list = list.filter((f) => (f.topic.name + (f.note || '')).toLowerCase().includes(kw))
  return list
})

const pickedIds = computed(() => Object.keys(picked).filter((k) => picked[k]))

// 游客的本机收藏：从首页数据里补全知识点名称
const topicIndex = computed(() => {
  const m = {}
  for (const s of (state.home && state.home.subjects) || []) {
    for (const t of [...(s.topics || []), ...(s.extra || [])]) m[t.id] = { ...t, subjectName: s.name }
  }
  return m
})
const localFavorites = computed(() =>
  localVersion.n &&
  localFav
    .list()
    .map((f) => ({ ...f, topic: topicIndex.value[f.topicId] }))
    .filter((f) => f.topic)
)
const localSummary = computed(() => ({
  _v: localVersion.n,
  wrong: Object.keys(localWrong.counts()).length,
  notes: Object.keys(localNote.all()).length,
  mastery: Object.keys(localMastery.all()).length,
}))

function subjectLabel(id) {
  const sub = (state.home?.subjects || []).find((s) => s.id === id)
  return sub ? sub.name : id
}

async function loadOverview() {
  if (!state.user) {
    overview.value = null
    return
  }
  loading.value = true
  error.value = ''
  try {
    const [ov, ns, mc] = await Promise.all([api('/me/overview'), api('/me/notes'), api('/me/comments')])
    overview.value = ov
    notes.value = ns.items || []
    myComments.value = mc.items || []
    commentsTotal.value = mc.total || 0
  } catch (e) {
    error.value = e.message || '加载失败'
    overview.value = null
  } finally {
    loading.value = false
  }
}

function openSettings(tab) {
  settingsTab.value = tab || 'account'
  showSettings.value = true
}

async function removeFavorite(item) {
  try {
    await api('/favorites/' + item.topic.id, { method: 'DELETE' })
    overview.value.favorites = overview.value.favorites.filter((f) => f.topic.id !== item.topic.id)
    if (overview.value.stats) overview.value.stats.favoriteCount = overview.value.favorites.length
    toast('已取消收藏')
  } catch (e) {
    toast(e.message || '操作失败', 'error')
  }
}

function startEdit(item) {
  editing.value = item.topic.id
  editForm.folder = item.folder || ''
  editForm.note = item.note || ''
}

async function saveEdit(item) {
  try {
    await api('/favorites/' + item.topic.id, { method: 'PUT', body: { folder: editForm.folder.trim(), note: editForm.note.trim() } })
    item.folder = editForm.folder.trim()
    item.note = editForm.note.trim()
    editing.value = null
    toast('已保存', 'ok')
    if (item.folder && !folders.value.includes(item.folder)) {
      const res = await api('/me/favorites')
      overview.value.folders = res.folders || []
    }
  } catch (e) {
    toast(e.message || '保存失败', 'error')
  }
}

function togglePick(id) {
  picked[id] = !picked[id]
}

function exitManage() {
  manage.value = false
  moving.value = false
  for (const k of Object.keys(picked)) delete picked[k]
}

async function movePicked() {
  const name = moveFolder.value.trim()
  if (!pickedIds.value.length) return
  try {
    for (const id of pickedIds.value) {
      const it = overview.value.favorites.find((f) => f.topic.id === id)
      await api('/favorites/' + id, { method: 'PUT', body: { folder: name, note: it ? it.note || '' : '' } })
      if (it) it.folder = name
    }
    if (name && !folders.value.includes(name)) folders.value.push(name)
    toast(name ? `已移入「${name}」` : '已移出分组', 'ok')
    exitManage()
  } catch (e) {
    toast(e.message || '移动失败', 'error')
  }
}

async function removePicked() {
  if (!pickedIds.value.length) return
  try {
    await api('/me/favorites/remove', { method: 'POST', body: { ids: pickedIds.value } })
    overview.value.favorites = overview.value.favorites.filter((f) => !picked[f.topic.id])
    if (overview.value.stats) overview.value.stats.favoriteCount = overview.value.favorites.length
    toast(`已取消 ${pickedIds.value.length} 个收藏`)
    exitManage()
  } catch (e) {
    toast(e.message || '操作失败', 'error')
  }
}

async function loadMoreComments() {
  try {
    const res = await api('/me/comments?page=' + Math.floor(myComments.value.length / 20) + 1)
    myComments.value = myComments.value.concat(res.items || [])
  } catch (e) {
    toast(e.message || '加载失败', 'error')
  }
}

const confirmClear = ref(false)
async function clearHistory() {
  try {
    await api('/me/history', { method: 'DELETE' })
    if (overview.value) {
      overview.value.history = []
      if (overview.value.stats) overview.value.stats.historyCount = 0
    }
    confirmClear.value = false
    toast('观看历史已清空', 'ok')
  } catch (e) {
    toast(e.message || '操作失败', 'error')
  }
}

async function doLogout() {
  await logout()
  overview.value = null
  notes.value = []
  myComments.value = []
  activeTab.value = 'favorites'
  toast('已退出登录')
}

function onLoginSuccess() {
  loadOverview()
  loadRec()
  refreshUnread(true)
}

// 学习画像（年级 / 在学 / 想学）决定推荐；没填过的用户不显示这块
async function loadRec() {
  if (!state.user || !((state.user.learning || []).length || (state.user.goals || []).length)) {
    rec.value = []
    return
  }
  try {
    const data = await api('/recommend')
    rec.value = (data.items || []).slice(0, 6)
  } catch {
    rec.value = []
  }
}

watch(
  () => (state.user ? [state.user.id, state.user.grade, (state.user.learning || []).join(','), (state.user.goals || []).join(',')].join('|') : ''),
  () => loadRec()
)

onMounted(() => {
  loadHome().catch(() => {})
  loadOverview()
  loadRec()
})
</script>

<template>
  <div class="page me-page">
    <div class="container">
      <!-- 未登录 -->
      <template v-if="state.userLoaded && !state.user">
        <div class="auth-wrap">
          <div class="auth-card">
            <div class="auth-head">
              <span class="auth-logo"><AppIcon name="user" :size="24" /></span>
              <h1>登录{{ state.site.name }}</h1>
              <p>登录后同步收藏、笔记、观看进度、错题本与设置，多设备通用</p>
            </div>
            <LoginForm @success="onLoginSuccess" />
          </div>
        </div>

        <section class="panel guest-panel">
          <div class="panel-head">
            <h2 class="panel-title"><AppIcon name="settings" :size="18" style="color: #c4b5fd" /> 本机设置</h2>
            <button class="btn btn-ghost btn-sm" type="button" @click="openSettings('player')">
              <AppIcon name="settings" :size="15" /> 打开设置
            </button>
          </div>
          <p class="muted-text">未登录时可以调整播放、显示、番茄钟等设置，保存在这台设备的浏览器里；登录后会自动同步到账号。</p>
          <div class="guest-stats">
            <div class="guest-stat"><b>{{ localFavorites.length }}</b><span>本机收藏</span></div>
            <div class="guest-stat"><b>{{ localSummary.notes }}</b><span>本机笔记</span></div>
            <div class="guest-stat"><b>{{ localSummary.wrong }}</b><span>本机错题</span></div>
            <div class="guest-stat"><b>{{ localSummary.mastery }}</b><span>已标记掌握</span></div>
          </div>
          <div v-if="localFavorites.length" class="me-list" style="margin-top: 14px">
            <div v-for="f in localFavorites" :key="f.topicId" class="me-item">
              <div class="me-item-main">
                <router-link :to="'/topic/' + f.topicId" class="me-item-title">
                  <SubjectIcon :subject="f.topic.subject" :size="17" /> {{ f.topic.name }}
                  <span class="pill">{{ f.topic.subjectName }}</span>
                </router-link>
                <div class="me-item-sub"><span>收藏于 {{ fmtDate(f.addedAt) }}</span></div>
              </div>
              <button class="btn btn-danger btn-sm" type="button" @click="localFav.remove(f.topicId)">取消收藏</button>
            </div>
          </div>
        </section>
      </template>

      <template v-else-if="state.user">
        <section class="profile-card">
          <div class="profile-avatar" :style="{ background: state.user.avatarColor || '#5b8cff' }">
            <AppIcon :name="state.user.avatarIcon || 'user'" :size="28" :stroke-width="1.9" />
          </div>
          <div class="profile-main">
            <div class="profile-name">
              {{ state.user.nickname }}
              <span v-if="state.user.role === 'admin'" class="pill pill-accent">管理员</span>
              <span v-if="state.user.vipActive" class="pill pill-gold"><AppIcon name="vip" :size="12" /> VIP</span>
              <span v-if="state.user.grade" class="pill">{{ state.user.grade }}</span>
            </div>
            <div class="profile-sub">@{{ state.user.username }} · {{ fmtDate(state.user.createdAt) }} 加入<template v-if="state.user.vipActive"> · VIP 至 {{ fmtDate(state.user.vipExpire) }}</template></div>
            <div v-if="state.user.bio" class="profile-bio">{{ state.user.bio }}</div>
            <div v-if="state.user.learning && state.user.learning.length" class="chip-row" style="margin-top: 8px">
              <span v-for="s in state.user.learning" :key="s" class="chip chip-static">{{ subjectLabel(s) }}</span>
            </div>
          </div>
          <div class="profile-actions">
            <button class="btn btn-ghost btn-sm" type="button" @click="openSettings('account')">
              <AppIcon name="edit" :size="15" /> 编辑资料
            </button>
            <button class="btn btn-primary btn-sm" type="button" @click="openSettings()">
              <AppIcon name="settings" :size="15" /> 设置
            </button>
            <button class="btn btn-ghost btn-sm" type="button" @click="doLogout">
              <AppIcon name="logout" :size="15" /> 退出
            </button>
          </div>
        </section>

        <div class="me-stats">
          <div class="me-stat"><b>{{ stats.streak || 0 }}</b><span>连续学习天数</span></div>
          <div class="me-stat"><b>{{ stats.focusMinutes || 0 }}</b><span>专注分钟</span></div>
          <div class="me-stat"><b>{{ stats.favoriteCount }}</b><span>收藏知识点</span></div>
          <div class="me-stat"><b>{{ stats.avgScore }}</b><span>平均得分</span></div>
          <div class="me-stat"><b>{{ stats.wrongbook || 0 }}</b><span>待复习错题</span></div>
        </div>

        <!-- 按注册时选的年级 / 在学 / 想学科目推荐（不放在首页，保持首页与设计图一致） -->
        <section v-if="rec.length" class="panel me-rec">
          <div class="panel-head">
            <h2 class="me-rec-title"><AppIcon name="star" :size="17" /> 为你推荐</h2>
            <router-link to="/welcome" class="section-more">调整偏好 <AppIcon name="chevronRight" :size="14" /></router-link>
          </div>
          <div class="me-rec-list">
            <router-link v-for="it in rec" :key="it.topic.id" :to="'/topic/' + it.topic.id" class="me-rec-item">
              <SubjectIcon :subject="it.topic.subject" :size="26" />
              <span class="me-rec-main">
                <b>{{ it.topic.name }}</b>
                <small>{{ it.reason }}</small>
              </span>
              <AppIcon name="chevronRight" :size="14" class="me-rec-arrow" />
            </router-link>
          </div>
        </section>

        <div class="quick-grid">
          <router-link to="/report" class="quick-item">
            <span class="quick-icon" style="background: rgba(91, 140, 255, 0.16); color: #a9c1ff"><AppIcon name="chart" :size="22" /></span>
            <b>学习报告</b><span>趋势与统计</span>
          </router-link>
          <router-link to="/wrongbook" class="quick-item">
            <span class="quick-icon" style="background: rgba(255, 95, 126, 0.16); color: #ff8aa5"><AppIcon name="bookmark" :size="22" /></span>
            <b>错题本</b><span>{{ stats.wrongbook || 0 }} 道待复习</span>
          </router-link>
          <router-link to="/messages" class="quick-item">
            <span class="quick-icon" style="background: rgba(245, 196, 81, 0.16); color: #f5c451"><AppIcon name="inbox" :size="22" /></span>
            <b>消息中心</b><span>{{ state.unread ? state.unread + ' 条未读' : '暂无未读' }}</span>
          </router-link>
          <button type="button" class="quick-item" @click="activeTab = 'notes'">
            <span class="quick-icon" style="background: rgba(196, 181, 253, 0.16); color: #c4b5fd"><AppIcon name="note" :size="22" /></span>
            <b>学习笔记</b><span>{{ notes.length }} 篇</span>
          </button>
          <router-link to="/welcome" class="quick-item">
            <span class="quick-icon" style="background: rgba(91, 140, 255, 0.16); color: #a9c1ff"><AppIcon name="cap" :size="22" /></span>
            <b>学习偏好</b><span>{{ state.user.grade || '未选择年级' }}</span>
          </router-link>
          <router-link v-if="state.isAdmin" to="/admin" class="quick-item">
            <span class="quick-icon" style="background: rgba(45, 212, 167, 0.16); color: #7fe7cf"><AppIcon name="shield" :size="22" /></span>
            <b>管理后台</b><span>站点与用户管理</span>
          </router-link>
        </div>

        <div class="tabs tabs-scroll" role="tablist">
          <button v-for="t in tabs" :key="t.key" type="button" :class="{ active: activeTab === t.key }" @click="activeTab = t.key">
            {{ t.label }} <span class="tab-count">{{ t.count }}</span>
          </button>
        </div>

        <div v-if="loading && !overview" class="page-loading" style="min-height: 24vh"><span class="spinner"></span></div>

        <div v-else-if="error" class="empty-state">
          <div class="empty-icon"><AppIcon name="wifi" :size="26" /></div>
          <div class="empty-title">{{ error }}</div>
          <button class="btn btn-primary btn-sm" type="button" @click="loadOverview">重试</button>
        </div>

        <div v-else-if="overview" class="panel">
          <!-- 收藏夹 -->
          <template v-if="activeTab === 'favorites'">
            <template v-if="overview.favorites.length">
            <div class="fav-toolbar">
              <div class="chip-row">
                <button type="button" class="chip" :class="{ active: folder === '' }" @click="folder = ''">全部</button>
                <button v-for="f in folders" :key="f" type="button" class="chip" :class="{ active: folder === f }" @click="folder = f">{{ f }}</button>
                <button v-if="overview.favorites.some((x) => !x.folder)" type="button" class="chip" :class="{ active: folder === '__none' }" @click="folder = '__none'">未分组</button>
              </div>
              <div class="fav-tools">
                <label class="fav-search">
                  <AppIcon name="search" :size="14" />
                  <input v-model="favSearch" type="search" placeholder="搜索收藏" aria-label="搜索收藏" />
                </label>
                <button type="button" class="btn btn-ghost btn-sm" @click="manage ? exitManage() : (manage = true)">
                  <AppIcon :name="manage ? 'close' : 'checkSquare'" :size="14" /> {{ manage ? '完成' : '管理' }}
                </button>
              </div>
            </div>

            <div v-if="manage" class="fav-batch">
              <span>已选 {{ pickedIds.length }} 项</span>
              <template v-if="!moving">
                <button type="button" class="btn btn-ghost btn-sm" :disabled="!pickedIds.length" @click="moving = true; moveFolder = ''">移入分组</button>
                <button type="button" class="btn btn-danger btn-sm" :disabled="!pickedIds.length" @click="removePicked">取消收藏</button>
              </template>
              <template v-else>
                <div class="chip-row">
                  <button v-for="f in folders" :key="'m' + f" type="button" class="chip" :class="{ active: moveFolder === f }" @click="moveFolder = f">{{ f }}</button>
                </div>
                <input v-model="moveFolder" class="input input-sm" type="text" maxlength="20" placeholder="新分组名称（留空 = 移出分组）" />
                <button type="button" class="btn btn-primary btn-sm" @click="movePicked">确定</button>
                <button type="button" class="btn btn-ghost btn-sm" @click="moving = false">取消</button>
              </template>
            </div>

            <div v-if="!filteredFavs.length" class="empty-state" style="padding: 30px 10px">
              <div class="empty-icon"><AppIcon name="heart" :size="26" /></div>
              <div class="empty-title">{{ favSearch || folder ? '没有符合条件的收藏' : '还没有收藏任何知识点' }}</div>
              <router-link to="/" class="btn btn-primary btn-sm">去逛逛</router-link>
            </div>
            <div v-else class="me-list">
              <div v-for="f in filteredFavs" :key="f.topic.id" class="me-item" :class="{ picked: picked[f.topic.id] }">
                <button v-if="manage" type="button" class="pick-box" :aria-label="'选择 ' + f.topic.name" @click="togglePick(f.topic.id)">
                  <AppIcon :name="picked[f.topic.id] ? 'checkSquare' : 'square'" :size="20" />
                </button>
                <div class="me-item-main">
                  <router-link :to="'/topic/' + f.topic.id" class="me-item-title">
                    <SubjectIcon :subject="f.topic.subject" :size="17" /> {{ f.topic.name }}
                    <span class="pill">{{ f.topic.subjectName }}</span>
                    <span v-if="f.folder" class="pill pill-accent">{{ f.folder }}</span>
                  </router-link>
                  <div class="me-item-sub">
                    <span v-if="f.percent">看到 {{ f.percent }}%</span>
                    <span>收藏于 {{ fmtDate(f.addedAt) }}</span>
                    <span v-if="f.note" class="fav-note"><AppIcon name="note" :size="12" /> {{ f.note }}</span>
                  </div>
                  <div v-if="editing === f.topic.id" class="fav-edit">
                    <input v-model="editForm.folder" class="input input-sm" type="text" maxlength="20" list="folder-list" placeholder="分组名称" />
                    <datalist id="folder-list">
                      <option v-for="x in folders" :key="x" :value="x" />
                    </datalist>
                    <input v-model="editForm.note" class="input input-sm" type="text" maxlength="100" placeholder="备注（选填）" />
                    <button type="button" class="btn btn-primary btn-sm" @click="saveEdit(f)">保存</button>
                    <button type="button" class="btn btn-ghost btn-sm" @click="editing = null">取消</button>
                  </div>
                </div>
                <router-link v-if="!manage" :to="'/topic/' + f.topic.id" class="btn btn-primary btn-sm">去学习</router-link>
                <button v-if="!manage && editing !== f.topic.id" type="button" class="btn btn-ghost btn-sm" @click="startEdit(f)">分组</button>
                <button v-if="!manage" type="button" class="btn btn-danger btn-sm" @click="removeFavorite(f)">取消收藏</button>
              </div>
            </div>
          </template>

          <div v-else class="empty-state" style="padding: 30px 10px">
            <div class="empty-icon"><AppIcon name="heart" :size="26" /></div>
            <div class="empty-title">还没有收藏任何知识点</div>
            <router-link to="/" class="btn btn-primary btn-sm">去逛逛</router-link>
          </div>
          </template>

          <!-- 历史 -->
          <template v-else-if="activeTab === 'history'">
            <div v-if="!overview.history.length" class="empty-state" style="padding: 30px 10px">
              <div class="empty-icon"><AppIcon name="clock" :size="26" /></div>
              <div class="empty-title">还没有观看记录</div>
              <router-link to="/" class="btn btn-primary btn-sm">去学习</router-link>
            </div>
            <template v-else>
              <div class="me-list">
                <div v-for="h in overview.history" :key="h.topic.id" class="me-item">
                  <div class="me-item-main">
                    <router-link :to="'/topic/' + h.topic.id" class="me-item-title">
                      <SubjectIcon :subject="h.topic.subject" :size="17" /> {{ h.topic.name }}
                      <span class="pill">{{ h.topic.subjectName }}</span>
                    </router-link>
                    <div class="me-item-sub">
                      <div class="progress-bar" style="flex: 0 0 140px">
                        <i :style="{ width: Math.min(100, Math.round(h.percent || 0)) + '%' }"></i>
                      </div>
                      <span>看到 {{ fmtTime(h.position) }} · {{ Math.min(100, Math.round(h.percent || 0)) }}%</span>
                      <span>{{ fmtDateTime(h.updatedAt) }}</span>
                    </div>
                  </div>
                  <router-link :to="'/topic/' + h.topic.id" class="btn btn-primary btn-sm">继续学习</router-link>
                </div>
              </div>
              <div class="panel-foot">
                <template v-if="!confirmClear">
                  <button type="button" class="btn btn-ghost btn-sm" @click="confirmClear = true">清空观看历史</button>
                </template>
                <template v-else>
                  <span class="muted-text" style="font-size: 13px">确定清空全部观看历史？收藏不受影响。</span>
                  <button type="button" class="btn btn-danger btn-sm" @click="clearHistory">确定清空</button>
                  <button type="button" class="btn btn-ghost btn-sm" @click="confirmClear = false">取消</button>
                </template>
              </div>
            </template>
          </template>

          <!-- 答题记录 -->
          <template v-else-if="activeTab === 'quiz'">
            <div v-if="!overview.quizAttempts.length" class="empty-state" style="padding: 30px 10px">
              <div class="empty-icon"><AppIcon name="quiz" :size="26" /></div>
              <div class="empty-title">还没有答题记录</div>
              <router-link to="/quiz" class="btn btn-primary btn-sm">去题库刷题</router-link>
            </div>
            <div v-else class="me-list">
              <div v-for="a in overview.quizAttempts" :key="a.id" class="me-item">
                <div class="me-item-main">
                  <div class="me-item-title">
                    <SubjectIcon :subject="a.subject" :size="17" /> {{ subjectLabel(a.subject) }}
                    <span class="pill" :class="a.score >= 80 ? 'pill-ok' : a.score >= 60 ? 'pill-accent' : 'pill-hot'">{{ a.score }} 分</span>
                  </div>
                  <div class="me-item-sub">
                    <span>答对 {{ a.correct }} / {{ a.total }} 题</span>
                    <span>{{ fmtDateTime(a.createdAt) }}</span>
                  </div>
                </div>
                <router-link :to="{ path: '/quiz', query: { subject: a.subject } }" class="btn btn-ghost btn-sm">再练一组</router-link>
              </div>
            </div>
          </template>

          <!-- 学习笔记 -->
          <template v-else-if="activeTab === 'notes'">
            <div v-if="!notes.length" class="empty-state" style="padding: 30px 10px">
              <div class="empty-icon"><AppIcon name="note" :size="26" /></div>
              <div class="empty-title">还没有学习笔记</div>
              <p class="muted-text">打开任意知识点，在视频下方的「学习笔记」里记录，自动保存到这里。</p>
              <router-link to="/" class="btn btn-primary btn-sm">去找知识点</router-link>
            </div>
            <div v-else class="note-grid">
              <div v-for="n in notes" :key="n.topic.id" class="note-card">
                <router-link :to="'/topic/' + n.topic.id" class="note-card-title">
                  <SubjectIcon :subject="n.topic.subject" :size="16" /> {{ n.topic.name }}
                </router-link>
                <div class="note-card-body">{{ n.content }}</div>
                <div class="note-card-foot">
                  <span>{{ fmtDateTime(n.updatedAt) }} · 掌握 {{ n.mastered }} 个要点</span>
                  <router-link :to="'/topic/' + n.topic.id" class="c-act">继续记 <AppIcon name="arrowRight" :size="13" /></router-link>
                </div>
              </div>
            </div>
          </template>

          <!-- 我的评论 -->
          <template v-else-if="activeTab === 'comments'">
            <div v-if="!myComments.length" class="empty-state" style="padding: 30px 10px">
              <div class="empty-icon"><AppIcon name="comment" :size="26" /></div>
              <div class="empty-title">你还没有发表过评论</div>
            </div>
            <div v-else class="me-list">
              <div v-for="c in myComments" :key="c.id" class="me-item">
                <div class="me-item-main">
                  <div class="me-item-title">
                    <router-link v-if="c.topicName" :to="{ path: '/topic/' + c.topicId, query: { tab: 'comments' } }">{{ c.topicName }}</router-link>
                    <span v-else>知识点已下架</span>
                    <span v-if="c.status === 'pending'" class="pill">审核中</span>
                    <span v-else-if="c.status === 'hidden'" class="pill pill-hot">已被隐藏</span>
                    <span v-else-if="c.status === 'deleted'" class="pill pill-muted">已删除</span>
                  </div>
                  <div class="my-comment-text">{{ c.content }}</div>
                  <div class="me-item-sub">
                    <span>{{ fmtDateTime(c.createdAt) }}</span>
                    <span><AppIcon name="heart" :size="12" /> {{ c.likes || 0 }}</span>
                    <span v-if="c.replyCount">{{ c.replyCount }} 回复</span>
                  </div>
                </div>
              </div>
            </div>
            <div v-if="myComments.length < commentsTotal" class="panel-foot">
              <button type="button" class="btn btn-ghost btn-sm" @click="loadMoreComments">更多评论</button>
            </div>
          </template>

          <!-- 下载记录 -->
          <template v-else>
            <div v-if="!overview.downloads.length" class="empty-state" style="padding: 30px 10px">
              <div class="empty-icon"><AppIcon name="download" :size="26" /></div>
              <div class="empty-title">还没有下载记录</div>
              <router-link to="/library" class="btn btn-primary btn-sm">去资料库</router-link>
            </div>
            <div v-else class="me-list">
              <div v-for="d in overview.downloads" :key="d.doc.id + d.downloadedAt" class="me-item">
                <div class="me-item-main">
                  <router-link :to="'/library/' + d.doc.id" class="me-item-title">
                    <SubjectIcon :subject="d.doc.subject" :size="17" /> {{ d.doc.title }}
                    <span v-if="d.doc.vip" class="pill pill-gold">VIP</span>
                  </router-link>
                  <div class="me-item-sub">
                    <span>{{ d.doc.subjectName }}</span>
                    <span>{{ fmtDateTime(d.downloadedAt) }}</span>
                  </div>
                </div>
                <router-link :to="'/library/' + d.doc.id" class="btn btn-ghost btn-sm">在线阅读</router-link>
              </div>
            </div>
          </template>
        </div>
      </template>

      <div v-else class="page-loading"><span class="spinner"></span></div>

      <div class="me-links">
        <router-link to="/about" class="about-entry">
          <span class="about-icon"><AppIcon name="info" :size="20" /></span>
          <span class="about-main">
            <b>关于本站</b>
            <span>{{ state.site.name }} · 开源项目 · 仅供学习与娱乐 · 开发者 邱息</span>
          </span>
          <AppIcon name="chevronRight" :size="16" style="color: var(--dim); flex-shrink: 0" />
        </router-link>
        <button type="button" class="about-entry" @click="openSettings('feedback')">
          <span class="about-icon" style="color: #9ff0dd"><AppIcon name="send" :size="20" /></span>
          <span class="about-main">
            <b>意见反馈</b>
            <span>发现问题或有建议，告诉开发者</span>
          </span>
          <AppIcon name="chevronRight" :size="16" style="color: var(--dim); flex-shrink: 0" />
        </button>
      </div>
    </div>

    <SettingsPanel :open="showSettings" :initial="settingsTab" @close="showSettings = false" @saved="loadOverview()" />
  </div>
</template>
