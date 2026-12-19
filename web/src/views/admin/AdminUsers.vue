<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../api'
import { state, toast, loadHome } from '../../store'
import AppIcon from '../../components/AppIcon.vue'
import { fmtDate, fmtDateTime, fmtTime } from '../../utils'

// 用户管理：搜索 / 筛选 / 排序 / 批量操作 / 导出 CSV；右侧抽屉是单个用户的完整档案。
const route = useRoute()
const router = useRouter()

const items = ref([])
const total = ref(0)
const page = ref(1)
const size = 20
const facets = ref({})
const me = ref('')
const loading = ref(false)
const error = ref('')
const filter = reactive({ q: '', role: '', status: '', vip: '', sort: 'new' })
const picked = reactive({})
const detail = ref(null)
const detailLoading = ref(false)
const detailTab = ref('history')
const working = ref(false)

const act = reactive({ days: 7, reason: '', password: '', vipDays: 30, note: '', title: '', content: '', purge: false, confirmDelete: false })
const batch = reactive({ action: '', days: 7, reason: '', title: '', content: '', purge: false, all: false, confirm: false })
const profile = reactive({ nickname: '', bio: '', grade: '', learning: [], goals: [] })

const grades = ['', '初三', '高一', '高二', '高三', '大学', '其他']
const sortOptions = [
  { value: 'new', label: '最近注册' },
  { value: 'old', label: '最早注册' },
  { value: 'lastseen', label: '最近活跃' },
  { value: 'focus', label: '专注时长' },
  { value: 'comments', label: '评论数' },
  { value: 'name', label: '昵称' },
]
const subjects = computed(() => (state.home && state.home.subjects) || [])
function subjectName(id) {
  const s = subjects.value.find((x) => x.id === id)
  return s ? s.name : id
}
const detailTabs = computed(() => {
  const d = detail.value || {}
  return [
    { key: 'sessions', label: '登录设备', count: (d.sessions || []).length },
    { key: 'history', label: '观看', count: (d.history || []).length },
    { key: 'favorites', label: '收藏', count: (d.favorites || []).length },
    { key: 'comments', label: '评论', count: (d.comments || []).length },
    { key: 'quiz', label: '答题', count: (d.quizAttempts || []).length },
    { key: 'pomo', label: '专注', count: (d.pomo || []).length },
    { key: 'notes', label: '笔记', count: (d.notes || []).length },
    { key: 'logins', label: '登录记录', count: (d.logins || []).length },
  ]
})
const isDetail = computed(() => route.name === 'admin-user')
const pickedIds = computed(() => Object.keys(picked).filter((k) => picked[k]))

function query(extra = {}) {
  const p = new URLSearchParams()
  for (const [k, v] of Object.entries({ ...filter, ...extra })) if (v) p.set(k, v)
  return p.toString()
}

// p 为目标页码；翻到下一页时追加，其余情况替换列表
async function load(p = 1) {
  if (loading.value) return
  const append = p === page.value + 1 && items.value.length > 0
  loading.value = true
  error.value = ''
  try {
    const res = await api('/admin/users?' + query({ page: p, size }))
    items.value = append ? items.value.concat(res.items || []) : res.items || []
    page.value = res.page
    total.value = res.total
    facets.value = res.facets || {}
    me.value = res.me || ''
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

let searchTimer = null
watch(
  () => [filter.q, filter.role, filter.status, filter.vip, filter.sort],
  () => {
    if (searchTimer) clearTimeout(searchTimer)
    searchTimer = setTimeout(() => load(), filter.q ? 300 : 0)
    for (const k of Object.keys(picked)) delete picked[k]
  }
)

function togglePick(id) {
  picked[id] = !picked[id]
}

async function run(fn, okText) {
  if (working.value) return
  working.value = true
  try {
    const res = await fn()
    if (okText) toast(typeof okText === 'function' ? okText(res) : okText, 'ok')
    return res
  } catch (e) {
    toast(e.message || '操作失败', 'error')
  } finally {
    working.value = false
  }
}

// ---- 单个用户操作 ----
async function openDetail(id) {
  router.push('/admin/users/' + id)
}

async function loadDetail(id) {
  detailLoading.value = true
  detail.value = null
  try {
    const d = await api('/admin/users/' + id)
    detail.value = d
    act.note = (d.user && d.user.adminNote) || ''
    fillProfile(d.user)
  } catch (e) {
    toast(e.message || '用户不存在', 'error')
    router.replace('/admin/users')
  } finally {
    detailLoading.value = false
  }
}

function fillProfile(u) {
  if (!u) return
  profile.nickname = u.nickname || ''
  profile.bio = u.bio || ''
  profile.grade = u.grade || ''
  profile.learning = [...(u.learning || [])]
  profile.goals = [...(u.goals || [])]
}

function closeDetail() {
  router.push('/admin/users')
}

const u = computed(() => detail.value && detail.value.user)

async function setRole() {
  const next = u.value.role === 'admin' ? 'user' : 'admin'
  await run(() => api(`/admin/users/${u.value.id}/role`, { method: 'POST', body: { role: next } }), next === 'admin' ? '已设为管理员' : '已取消管理员')
  load()
  loadDetail(u.value.id)
}

async function toggleBan() {
  const banned = !u.value.banned
  const res = await run(() => api(`/admin/users/${u.value.id}/ban`, { method: 'POST', body: { banned, days: act.days, reason: act.reason } }))
  if (res) {
    act.reason = ''
    load()
    loadDetail(u.value.id)
  }
}

async function resetPassword() {
  if (act.password.length < 6) {
    toast('新密码至少 6 位')
    return
  }
  const res = await run(() => api(`/admin/users/${u.value.id}/password`, { method: 'POST', body: { password: act.password } }), '密码已重置，该用户全部设备已下线')
  if (res) act.password = ''
}

// days=0 表示取消；days=-1 表示永久
async function grantVip(days) {
  const body = days === 0 ? { revoke: true } : { days: days === -1 ? 36500 : days }
  const text = days === 0 ? '已取消 VIP' : days === -1 ? '已开通永久 VIP' : `已开通 VIP ${days} 天`
  const res = await run(() => api(`/admin/users/${u.value.id}/vip`, { method: 'POST', body }), text)
  if (res) loadDetail(u.value.id)
}

async function forceLogout() {
  const res = await run(() => api(`/admin/users/${u.value.id}/logout`, { method: 'POST' }), (r) => `已下线 ${r.count} 个会话`)
  if (res) loadDetail(u.value.id)
}

async function kick(sid) {
  await run(() => api('/admin/sessions/' + sid, { method: 'POST' }), '该设备已下线')
  loadDetail(u.value.id)
}

async function sendTo() {
  if (!act.title.trim() || !act.content.trim()) {
    toast('请填写站内信标题和内容')
    return
  }
  const res = await run(() => api('/admin/messages', { method: 'POST', body: { userIds: [u.value.id], title: act.title, content: act.content } }), '站内信已发送')
  if (res) {
    act.title = ''
    act.content = ''
  }
}

async function saveNote() {
  await run(() => api(`/admin/users/${u.value.id}/note`, { method: 'POST', body: { note: act.note } }), '备注已保存')
  load()
}

async function saveProfile() {
  const cur = u.value
  const res = await run(
    () =>
      api(`/admin/users/${cur.id}/profile`, {
        method: 'POST',
        body: { nickname: profile.nickname, bio: profile.bio, grade: profile.grade, learning: profile.learning, goals: profile.goals, avatarIcon: cur.avatarIcon, avatarColor: cur.avatarColor },
      }),
    '资料已保存'
  )
  if (res) loadDetail(cur.id)
}

async function deleteUser() {
  const cur = u.value
  const res = await run(() => api('/admin/users/' + cur.id, { method: 'DELETE', body: { purge: act.purge } }), '用户已删除')
  if (res) {
    closeDetail()
    load()
  }
}

// ---- 批量 ----
async function runBatch() {
  if (!batch.action) return
  if (batch.action === 'delete' && !batch.confirm) {
    batch.confirm = true
    return
  }
  const body = { action: batch.action, days: batch.days, reason: batch.reason, title: batch.title, content: batch.content, purge: batch.purge }
  if (batch.all) Object.assign(body, { all: true, q: filter.q, role: filter.role, status: filter.status, vip: filter.vip, grade: filter.grade })
  else body.ids = pickedIds.value
  const res = await run(() => api('/admin/users/batch', { method: 'POST', body }), (r) => `已处理 ${r.affected} 个用户`)
  if (res) {
    batch.confirm = false
    batch.action = ''
    for (const k of Object.keys(picked)) delete picked[k]
    load()
  }
}

const batchNeeds = computed(() => batch.all || pickedIds.value.length > 0)

function statusOf(x) {
  if (x.banned) return x.bannedUntil && !x.bannedUntil.startsWith('0001') ? `封禁至 ${fmtDate(x.bannedUntil)}` : '永久封禁'
  return '正常'
}

function uaText(ua) {
  const s = String(ua || '')
  if (/StudyHubApp/i.test(s)) return 'APP ' + ((s.match(/StudyHubApp\/([\d.]+)/) || [])[1] || '')
  if (/Android/i.test(s)) return '安卓浏览器'
  if (/iPhone|iPad|iOS/i.test(s)) return 'iOS 浏览器'
  if (/Windows/i.test(s)) return '电脑浏览器'
  return s ? '其他设备' : '未知设备'
}

onMounted(() => {
  if (!subjects.value.length) loadHome().catch(() => {})
  load()
  if (isDetail.value) loadDetail(route.params.id)
})

watch(
  () => route.params.id,
  (id) => {
    if (isDetail.value && id) loadDetail(id)
    else detail.value = null
  }
)

onBeforeUnmount(() => {
  if (searchTimer) clearTimeout(searchTimer)
})
</script>

<template>
  <div class="admin-users" :class="{ 'has-detail': isDetail && u }">
    <div class="adm-card">
      <div class="adm-toolbar wrap">
        <label class="adm-search">
          <AppIcon name="search" :size="15" />
          <input v-model="filter.q" type="search" placeholder="搜索用户名 / 昵称 / ID / 签名" aria-label="搜索用户" />
        </label>
        <select v-model="filter.role" class="input input-sm adm-select">
          <option value="">全部角色</option>
          <option value="admin">管理员</option>
          <option value="user">普通用户</option>
        </select>
        <select v-model="filter.status" class="input input-sm adm-select">
          <option value="">全部状态</option>
          <option value="normal">正常</option>
          <option value="banned">已封禁</option>
        </select>
        <select v-model="filter.vip" class="input input-sm adm-select">
          <option value="">VIP 不限</option>
          <option value="active">VIP 生效中</option>
          <option value="expired">VIP 已过期</option>
          <option value="none">从未开通</option>
        </select>
        <select v-model="filter.sort" class="input input-sm adm-select">
          <option v-for="s in sortOptions" :key="s.value" :value="s.value">{{ s.label }}</option>
        </select>
        <a class="btn btn-ghost btn-sm" :href="'/api/admin/users/export.csv?' + query()" download>
          <AppIcon name="download" :size="14" /> 导出 CSV
        </a>
      </div>

      <div class="adm-facets">
        <span>共 <b>{{ total }}</b> 人</span>
        <span>管理员 <b>{{ facets.admins || 0 }}</b></span>
        <span>封禁中 <b>{{ facets.banned || 0 }}</b></span>
        <span>VIP 生效 <b>{{ facets.vipActive || 0 }}</b></span>
        <label class="adm-check">
          <input v-model="batch.all" type="checkbox" @change="batch.all && Object.keys(picked).forEach((k) => delete picked[k])" />
          对当前筛选结果全部操作
        </label>
      </div>

      <div v-if="error" class="adm-empty"><AppIcon name="wifi" :size="26" /><p>{{ error }}</p><button class="btn btn-primary btn-sm" type="button" @click="load()">重试</button></div>
      <div v-else-if="!items.length && !loading" class="adm-empty"><AppIcon name="users" :size="26" /><p>没有符合条件的用户</p></div>

      <div v-else class="adm-table-wrap">
        <table class="adm-table">
          <thead>
            <tr>
              <th class="col-check"></th>
              <th>用户</th>
              <th>年级</th>
              <th>身份</th>
              <th>状态</th>
              <th>注册 / 最近活跃</th>
              <th class="num">专注</th>
              <th class="num">评论</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="x in items" :key="x.id" :class="{ picked: picked[x.id], current: x.id === me }">
              <td class="col-check">
                <button v-if="x.id !== me" type="button" class="pick-box" aria-label="选择用户" @click="togglePick(x.id)">
                  <AppIcon :name="picked[x.id] ? 'checkSquare' : 'square'" :size="18" />
                </button>
              </td>
              <td>
                <button type="button" class="adm-user" @click="openDetail(x.id)">
                  <span class="c-avatar" :style="{ background: x.avatarColor || '#5b8cff' }"><AppIcon :name="x.avatarIcon || 'user'" :size="17" :stroke-width="2" /></span>
                  <span class="adm-user-text">
                    <b>{{ x.nickname }}<i v-if="x.id === me">（我）</i></b>
                    <small>@{{ x.username }}<template v-if="x.adminNote"> · 备注：{{ x.adminNote }}</template></small>
                  </span>
                </button>
              </td>
              <td>{{ x.grade || '—' }}</td>
              <td>
                <span class="adm-badge" :class="{ accent: x.role === 'admin' }">{{ x.role === 'admin' ? '管理员' : '用户' }}</span>
                <span v-if="x.vipActive" class="adm-badge gold">VIP</span>
              </td>
              <td>
                <span class="adm-badge" :class="{ bad: x.banned, ok: !x.banned }">{{ statusOf(x) }}</span>
              </td>
              <td class="adm-time">
                <span>{{ fmtDate(x.createdAt) }} 注册</span>
                <small>{{ x.lastSeenAt && !x.lastSeenAt.startsWith('0001') ? fmtDateTime(x.lastSeenAt) + ' 活跃' : '从未活跃' }}</small>
              </td>
              <td class="num">{{ x.stats.focusMinutes }} 分</td>
              <td class="num">{{ x.stats.comments }}</td>
              <td class="col-actions">
                <button type="button" class="btn btn-ghost btn-sm" @click="openDetail(x.id)">详情</button>
              </td>
            </tr>
          </tbody>
        </table>
        <div class="adm-pager">
          <span>第 {{ page }} 页 · 共 {{ total }} 人</span>
          <button v-if="page > 1" type="button" class="btn btn-ghost btn-sm" :disabled="loading" @click="load(page - 1)">上一页</button>
          <button v-if="page * size < total" type="button" class="btn btn-ghost btn-sm" :disabled="loading" @click="load(page + 1)">下一页</button>
        </div>
      </div>
    </div>

    <!-- 批量操作条 -->
    <div class="adm-batch">
      <span class="adm-batch-count">{{ batch.all ? `将对筛选出的 ${total} 个用户` : `已选 ${pickedIds.length} 人` }}</span>
      <select v-model="batch.action" class="input input-sm adm-select">
        <option value="">选择批量操作…</option>
        <option value="ban">封禁</option>
        <option value="unban">解封</option>
        <option value="logout">强制下线</option>
        <option value="message">发送站内信</option>
        <option value="delete">删除用户</option>
      </select>
      <template v-if="batch.action === 'ban'">
        <input v-model.number="batch.days" type="number" min="0" max="3650" class="input input-sm adm-input-xs" aria-label="封禁天数" />
        <span class="muted-text">天（0 = 永久）</span>
        <input v-model="batch.reason" type="text" class="input input-sm adm-input-m" maxlength="100" placeholder="封禁原因" />
      </template>
      <template v-if="batch.action === 'message'">
        <input v-model="batch.title" type="text" class="input input-sm adm-input-m" maxlength="60" placeholder="站内信标题" />
        <input v-model="batch.content" type="text" class="input input-sm adm-input-l" maxlength="2000" placeholder="站内信内容" />
      </template>
      <label v-if="batch.action === 'delete'" class="adm-check">
        <input v-model="batch.purge" type="checkbox" /> 连同其评论、笔记一起删除（不勾选则评论匿名保留）
      </label>
      <button type="button" class="btn btn-danger btn-sm" :disabled="!batch.action || !batchNeeds || working" @click="runBatch">
        {{ batch.action === 'delete' && batch.confirm ? '确认删除' : '执行' }}
      </button>
    </div>

    <!-- 用户详情抽屉 -->
    <aside v-if="isDetail && u" class="adm-drawer">
      <div class="adm-drawer-head">
        <button type="button" class="icon-btn" aria-label="返回列表" @click="closeDetail"><AppIcon name="chevronLeft" :size="20" /></button>
        <span class="c-avatar lg" :style="{ background: u.avatarColor || '#5b8cff' }"><AppIcon :name="u.avatarIcon || 'user'" :size="26" :stroke-width="2" /></span>
        <div class="adm-drawer-title">
          <b>{{ u.nickname }}</b>
          <span>@{{ u.username }} · {{ u.id }}<template v-if="u.id === me"> · 这是你自己</template></span>
        </div>
      </div>

      <div class="adm-drawer-badges">
        <span class="adm-badge" :class="{ accent: u.role === 'admin' }">{{ u.role === 'admin' ? '管理员' : '普通用户' }}</span>
        <span class="adm-badge" :class="{ bad: u.banned, ok: !u.banned }">{{ statusOf(u) }}</span>
        <span v-if="u.banned && u.banReason" class="adm-badge bad">原因：{{ u.banReason }}</span>
        <span v-if="u.vipActive" class="adm-badge gold">VIP 至 {{ u.vipExpire && u.vipExpire.startsWith('9999') ? '永久' : fmtDate(u.vipExpire) }}</span>
        <span v-if="u.grade" class="adm-badge">{{ u.grade }}</span>
      </div>
      <p v-if="u.bio" class="adm-drawer-bio">{{ u.bio }}</p>
      <p v-if="u.lastIp || u.lastUa" class="muted-text" style="font-size: 12.5px">最近登录：{{ fmtDateTime(u.lastSeenAt) }} · {{ u.lastIp || '未知 IP' }} · {{ uaText(u.lastUa) }}</p>

      <div class="adm-mini-stats">
        <div><b>{{ u.stats.focusMinutes }}</b><span>专注分钟</span></div>
        <div><b>{{ u.stats.pomoCount }}</b><span>番茄钟</span></div>
        <div><b>{{ u.stats.streak }}</b><span>连续天数</span></div>
        <div><b>{{ u.stats.favorites }}</b><span>收藏</span></div>
        <div><b>{{ u.stats.comments }}</b><span>评论</span></div>
        <div><b>{{ u.stats.quizAttempts }}</b><span>答题</span></div>
        <div><b>{{ u.stats.avgScore }}</b><span>平均分</span></div>
        <div><b>{{ u.stats.wrongbook }}</b><span>错题</span></div>
      </div>

      <div v-if="detail.activity" class="adm-activity">
        <span v-for="d in detail.activity" :key="d.date" class="activity-cell" :class="'lv' + (d.count === 0 ? 0 : d.count < 3 ? 1 : d.count < 6 ? 2 : 3)" :title="`${d.date}：活跃 ${d.count} 次`"></span>
      </div>

      <section class="adm-actions">
        <h3>账号操作</h3>
        <div v-if="u.id !== me" class="adm-action-row">
          <button type="button" class="btn btn-ghost btn-sm" :disabled="working" @click="setRole">
            <AppIcon :name="u.role === 'admin' ? 'user' : 'shield'" :size="14" /> {{ u.role === 'admin' ? '取消管理员' : '设为管理员' }}
          </button>
          <button type="button" class="btn btn-ghost btn-sm" :disabled="working" @click="forceLogout"><AppIcon name="logout" :size="14" /> 强制下线</button>
        </div>

        <div v-if="u.id !== me" class="adm-action-block">
          <b>封禁</b>
          <div class="adm-action-row">
            <input v-model.number="act.days" type="number" min="0" max="3650" class="input input-sm adm-input-xs" aria-label="封禁天数" />
            <span class="muted-text">天（0 = 永久）</span>
            <input v-model="act.reason" type="text" class="input input-sm adm-input-m" maxlength="100" placeholder="原因（用户登录时可见）" />
            <button type="button" class="btn btn-danger btn-sm" :disabled="working" @click="toggleBan">{{ u.banned ? '解除封禁' : '封禁' }}</button>
          </div>
        </div>

        <div v-if="u.id !== me" class="adm-action-block">
          <b>重置密码</b>
          <div class="adm-action-row">
            <input v-model="act.password" type="text" class="input input-sm adm-input-m" maxlength="64" placeholder="输入新密码（6~64 位）" />
            <button type="button" class="btn btn-ghost btn-sm" :disabled="working || act.password.length < 6" @click="resetPassword">重置并下线全部设备</button>
          </div>
        </div>

        <div class="adm-action-block">
          <b>会员</b>
          <div class="adm-action-row">
            <input v-model.number="act.vipDays" type="number" min="1" max="36500" class="input input-sm adm-input-xs" aria-label="VIP 天数" />
            <span class="muted-text">天</span>
            <button type="button" class="btn btn-ghost btn-sm" :disabled="working" @click="grantVip(act.vipDays)">开通 VIP</button>
            <button type="button" class="btn btn-ghost btn-sm" :disabled="working" @click="grantVip(-1)">永久</button>
            <button v-if="u.vip" type="button" class="btn btn-ghost btn-sm" :disabled="working" @click="grantVip(0)"><AppIcon name="close" :size="14" /> 取消 VIP</button>
          </div>
        </div>

        <div class="adm-action-block">
          <b>发送站内信</b>
          <input v-model="act.title" type="text" class="input input-sm" maxlength="60" placeholder="标题" />
          <textarea v-model="act.content" class="input input-sm" rows="3" maxlength="2000" placeholder="内容"></textarea>
          <div class="adm-action-row"><button type="button" class="btn btn-primary btn-sm" :disabled="working" @click="sendTo"><AppIcon name="send" :size="14" /> 发送</button></div>
        </div>

        <div class="adm-action-block">
          <b>管理员备注</b>
          <textarea v-model="act.note" class="input input-sm" rows="2" maxlength="200" placeholder="仅管理员可见"></textarea>
          <div class="adm-action-row"><button type="button" class="btn btn-ghost btn-sm" :disabled="working" @click="saveNote">保存备注</button></div>
        </div>

        <div class="adm-action-block">
          <b>编辑资料</b>
          <div class="adm-two-col">
            <input v-model="profile.nickname" type="text" class="input input-sm" maxlength="20" placeholder="昵称" />
            <select v-model="profile.grade" class="input input-sm adm-select">
              <option v-for="g in grades" :key="g" :value="g">{{ g || '不设置年级' }}</option>
            </select>
          </div>
          <textarea v-model="profile.bio" class="input input-sm" rows="2" maxlength="80" placeholder="个性签名"></textarea>
          <div class="chip-row">
            <button v-for="s in subjects" :key="'l' + s.id" type="button" class="chip" :class="{ active: profile.learning.includes(s.id) }" @click="profile.learning.includes(s.id) ? profile.learning.splice(profile.learning.indexOf(s.id), 1) : profile.learning.push(s.id)">在学 · {{ s.name }}</button>
          </div>
          <div class="chip-row">
            <button v-for="s in subjects" :key="'g' + s.id" type="button" class="chip" :class="{ active: profile.goals.includes(s.id) }" @click="profile.goals.includes(s.id) ? profile.goals.splice(profile.goals.indexOf(s.id), 1) : profile.goals.push(s.id)">想学 · {{ s.name }}</button>
          </div>
          <div class="adm-action-row"><button type="button" class="btn btn-ghost btn-sm" :disabled="working" @click="saveProfile">保存资料</button></div>
        </div>

        <div v-if="u.id !== me && u.role !== 'admin'" class="adm-action-block danger">
          <b>删除用户</b>
          <label class="adm-check"><input v-model="act.purge" type="checkbox" /> 连同其评论、笔记一起删除</label>
          <div class="adm-action-row">
            <button type="button" class="btn btn-danger btn-sm" :disabled="working || !act.confirmDelete" @click="deleteUser">删除该用户</button>
            <button v-if="!act.confirmDelete" type="button" class="btn btn-ghost btn-sm" @click="act.confirmDelete = true">我确认要删除</button>
          </div>
        </div>
      </section>

      <div class="tabs tabs-scroll">
        <button v-for="t in detailTabs" :key="t.key" type="button" :class="{ active: detailTab === t.key }" @click="detailTab = t.key">{{ t.label }} <span class="tab-count">{{ t.count }}</span></button>
      </div>

      <section class="adm-card">
        <div v-if="detailTab === 'sessions'">
          <div v-if="!(detail.sessions || []).length" class="adm-empty small">没有登录中的会话</div>
          <div v-for="s in detail.sessions || []" :key="s.sid" class="adm-session">
            <AppIcon :name="s.kind === 'app' ? 'phone' : 'globe'" :size="18" />
            <div class="adm-session-main">
              <b>{{ s.kind === 'app' ? 'APP（永久会话）' : '网页（30 天滑动）' }}<i v-if="s.current">当前会话</i></b>
              <span>{{ uaText(s.ua) }} · {{ s.ip || '未知 IP' }}</span>
              <small>登录 {{ fmtDateTime(s.createdAt) }} · 最近活跃 {{ fmtDateTime(s.lastSeen) }}<template v-if="s.expiresAt && !s.expiresAt.startsWith('0001')"> · 到期 {{ fmtDate(s.expiresAt) }}</template></small>
            </div>
            <button v-if="!s.current && u.id !== me" type="button" class="btn btn-ghost btn-sm" @click="kick(s.sid)">下线</button>
          </div>
        </div>

        <div v-else-if="detailTab === 'logins'">
          <div v-if="!(detail.logins || []).length" class="adm-empty small">没有登录记录</div>
          <div v-for="(l, i) in detail.logins || []" :key="i" class="adm-session">
            <AppIcon :name="l.success ? 'checkCircle' : 'xCircle'" :size="18" :style="{ color: l.success ? '#7fe7cf' : '#ff7a8a' }" />
            <div class="adm-session-main">
              <b>{{ l.success ? '登录成功' : '登录失败' }}<i v-if="l.reason">{{ l.reason }}</i></b>
              <span>{{ uaText(l.ua) }} · {{ l.ip || '未知 IP' }}</span>
              <small>{{ fmtDateTime(l.time) }}</small>
            </div>
          </div>
        </div>

        <div v-else-if="detailTab === 'comments'">
          <div v-if="!(detail.comments || []).length" class="adm-empty small">没有发表过评论</div>
          <div v-for="c in detail.comments || []" :key="c.id" class="adm-feed">
            <div class="adm-feed-main">
              <div class="adm-feed-head"><span>{{ c.topicName || '知识点已删除' }}</span><span v-if="c.status === 'pending'" class="adm-badge warn">待审核</span><span v-else-if="c.status === 'hidden'" class="adm-badge bad">已隐藏</span><span class="muted-text">{{ fmtDateTime(c.createdAt) }}</span></div>
              <div class="adm-feed-text">{{ c.content }}</div>
            </div>
          </div>
        </div>

        <div v-else-if="detailTab === 'favorites'">
          <div v-if="!(detail.favorites || []).length" class="adm-empty small">没有收藏</div>
          <div v-for="f in detail.favorites || []" :key="f.topicId" class="adm-session compact">
            <span class="adm-session-main"><b>{{ f.topicName || '知识点已删除' }}</b><small>{{ f.folder ? '分组：' + f.folder + ' · ' : '' }}{{ fmtDate(f.addedAt) }}</small></span>
          </div>
        </div>

        <div v-else-if="detailTab === 'quiz'">
          <div v-if="!(detail.quizAttempts || []).length" class="adm-empty small">没有答题记录</div>
          <div v-for="a in detail.quizAttempts || []" :key="a.id" class="adm-session compact">
            <span class="adm-session-main"><b>{{ subjectName(a.subject) }} · {{ a.score }} 分</b><small>答对 {{ a.correct }} / {{ a.total }} · {{ fmtDateTime(a.createdAt) }}</small></span>
          </div>
        </div>

        <div v-else-if="detailTab === 'pomo'">
          <div v-if="!(detail.pomo || []).length" class="adm-empty small">没有专注记录</div>
          <div v-for="p in detail.pomo || []" :key="p.id" class="adm-session compact">
            <span class="adm-session-main"><b>{{ p.minutes }} 分钟<i>{{ p.source === 'app' ? 'APP' : '网页' }}</i></b><small>{{ fmtDateTime(p.startedAt) }} → {{ fmtDateTime(p.endedAt) }}</small></span>
          </div>
        </div>

        <div v-else-if="detailTab === 'notes'">
          <div v-if="!(detail.notes || []).length" class="adm-empty small">没有笔记</div>
          <div v-for="n in detail.notes || []" :key="n.topicId" class="adm-session compact">
            <span class="adm-session-main"><b>{{ n.topicName || '知识点已删除' }}</b><span class="adm-feed-text">{{ n.content }}</span><small>{{ fmtDateTime(n.updatedAt) }}</small></span>
          </div>
        </div>

        <div v-else>
          <div v-if="!(detail.history || []).length" class="adm-empty small">没有观看记录</div>
          <div v-for="h in detail.history || []" :key="h.topicId" class="adm-session compact">
            <span class="adm-session-main">
              <b>{{ h.topicName || '知识点已删除' }}</b>
              <span class="rate-bar"><i :style="{ width: Math.min(100, h.percent) + '%' }"></i></span>
              <small>看到 {{ fmtTime(h.position) }} / {{ fmtTime(h.duration) }}（{{ Math.min(100, h.percent) }}%）· {{ fmtDateTime(h.updatedAt) }}</small>
            </span>
          </div>
        </div>
      </section>
    </aside>
  </div>
</template>
