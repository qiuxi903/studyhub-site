<script setup>
import { onMounted, reactive, ref, watch } from 'vue'
import { api } from '../../api'
import AppIcon from '../../components/AppIcon.vue'
import { fmtDateTime } from '../../utils'

// 日志：管理员操作审计 + 登录记录（含失败）。
const kind = ref('audit')
const items = ref([])
const total = ref(0)
const page = ref(1)
const admins = ref({})
const loading = ref(false)
const error = ref('')
const filter = reactive({ admin: '', action: '', result: '' })

const actions = [
  { value: '', label: '全部操作' },
  { value: 'set_role', label: '设置角色' },
  { value: 'ban', label: '封禁' },
  { value: 'unban', label: '解封' },
  { value: 'reset_password', label: '重置密码' },
  { value: 'set_vip', label: '调整 VIP' },
  { value: 'force_logout', label: '强制下线' },
  { value: 'delete_user', label: '删除用户' },
  { value: 'batch_ban', label: '批量封禁' },
  { value: 'batch_delete', label: '批量删除' },
  { value: 'batch_message', label: '批量站内信' },
  { value: 'topic_create', label: '新建知识点' },
  { value: 'topic_update', label: '编辑知识点' },
  { value: 'topic_delete', label: '删除知识点' },
  { value: 'comment', label: '评论处理' },
  { value: 'announcement', label: '公告' },
  { value: 'send_message', label: '发送站内信' },
  { value: 'site_settings', label: '站点设置' },
  { value: 'backup', label: '数据备份' },
  { value: 'export_users', label: '导出用户' },
]
const results = [
  { value: '', label: '全部结果' },
  { value: 'ok', label: '成功' },
  { value: 'fail', label: '失败' },
]

async function load(p = 1) {
  if (loading.value) return
  loading.value = true
  error.value = ''
  try {
    const qs = new URLSearchParams({ kind: kind.value, page: p, size: 30 })
    if (kind.value === 'audit') {
      if (filter.admin) qs.set('admin', filter.admin)
      if (filter.action) qs.set('action', filter.action)
    } else if (filter.result) {
      qs.set('result', filter.result)
    }
    const res = await api('/admin/logs?' + qs.toString())
    items.value = p > 1 ? items.value.concat(res.items || []) : res.items || []
    total.value = res.total
    page.value = res.page
    if (res.admins) admins.value = res.admins
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

function switchKind(k) {
  kind.value = k
  filter.admin = ''
  filter.action = ''
  filter.result = ''
  load(1)
}

watch(
  () => [filter.admin, filter.action, filter.result],
  () => load(1)
)

function uaText(ua) {
  const s = String(ua || '')
  if (/StudyHubApp/i.test(s)) return 'APP'
  if (/Android/i.test(s)) return '安卓'
  if (/iPhone|iPad|iOS/i.test(s)) return 'iOS'
  if (/Windows/i.test(s)) return '电脑'
  return s ? '其他' : ''
}

function auditName(x) {
  if (x.adminName) return x.adminName
  if (x.adminId && admins.value[x.adminId]) return admins.value[x.adminId]
  return x.adminName || x.adminId || '系统'
}

onMounted(() => load(1))
</script>

<template>
  <div class="adm-card">
    <div class="adm-card-head">
      <h2>日志 <span class="muted-text">共 {{ total }} 条</span></h2>
      <div class="adm-toolbar wrap">
        <div class="segmented">
          <button type="button" :class="{ active: kind === 'audit' }" @click="switchKind('audit')">操作审计</button>
          <button type="button" :class="{ active: kind === 'login' }" @click="switchKind('login')">登录记录</button>
        </div>
        <template v-if="kind === 'audit'">
          <select v-model="filter.admin" class="input input-sm adm-select">
            <option value="">全部管理员</option>
            <option v-for="(name, id) in admins" :key="id" :value="id">{{ name }}</option>
          </select>
          <select v-model="filter.action" class="input input-sm adm-select">
            <option v-for="a in actions" :key="a.value" :value="a.value">{{ a.label }}</option>
          </select>
        </template>
        <select v-else v-model="filter.result" class="input input-sm adm-select">
          <option v-for="r in results" :key="r.value" :value="r.value">{{ r.label }}</option>
        </select>
      </div>
    </div>

    <div v-if="loading && !items.length" class="adm-empty small"><span class="spinner"></span></div>
    <div v-else-if="error" class="adm-empty"><AppIcon name="wifi" :size="26" /><p>{{ error }}</p><button class="btn btn-primary btn-sm" type="button" @click="load(1)">重试</button></div>
    <div v-else-if="!items.length" class="adm-empty"><AppIcon name="history" :size="26" /><p>没有记录</p></div>

    <div v-else-if="kind === 'audit'" class="adm-feed-list">
      <div v-for="x in items" :key="x.id" class="adm-feed">
        <span class="c-avatar" :style="{ background: 'rgba(91,140,255,0.16)', color: '#a9c1ff' }"><AppIcon name="shield" :size="16" /></span>
        <div class="adm-feed-main">
          <div class="adm-feed-head">
            <b>{{ auditName(x) }}</b>
            <span class="adm-badge">{{ x.action }}</span>
            <span v-if="x.target" class="adm-feed-topic">{{ x.target }}</span>
            <span class="muted-text">{{ fmtDateTime(x.createdAt) }}</span>
            <span v-if="x.ip" class="muted-text">{{ x.ip }}</span>
          </div>
          <div class="adm-feed-text">{{ x.detail || '—' }}</div>
        </div>
      </div>
      <div class="adm-pager">
        <span>已显示 {{ items.length }} / {{ total }}</span>
        <button v-if="items.length < total" type="button" class="btn btn-ghost btn-sm" :disabled="loading" @click="load(page + 1)">更多</button>
      </div>
    </div>

    <div v-else class="adm-feed-list">
      <div v-for="(x, i) in items" :key="i" class="adm-feed">
        <span class="c-avatar" :style="{ background: x.success ? 'rgba(45,212,167,0.16)' : 'rgba(255,95,126,0.16)', color: x.success ? '#7fe7cf' : '#ff8aa5' }">
          <AppIcon :name="x.success ? 'checkCircle' : 'xCircle'" :size="16" />
        </span>
        <div class="adm-feed-main">
          <div class="adm-feed-head">
            <b>{{ x.username || '未知用户' }}</b>
            <span class="adm-badge" :class="x.success ? 'ok' : 'bad'">{{ x.success ? '成功' : '失败' }}</span>
            <span v-if="x.reason" class="muted-text">{{ x.reason }}</span>
            <span class="muted-text">{{ fmtDateTime(x.time) }}</span>
            <span class="muted-text">{{ x.ip }}<template v-if="uaText(x.ua)"> · {{ uaText(x.ua) }}</template></span>
          </div>
        </div>
      </div>
      <div class="adm-pager">
        <span>已显示 {{ items.length }} / {{ total }}</span>
        <button v-if="items.length < total" type="button" class="btn btn-ghost btn-sm" :disabled="loading" @click="load(page + 1)">更多</button>
      </div>
    </div>
  </div>
</template>
