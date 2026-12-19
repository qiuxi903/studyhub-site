<script setup>
import { onMounted, reactive, ref, watch } from 'vue'
import { api } from '../../api'
import { toast } from '../../store'
import AppIcon from '../../components/AppIcon.vue'
import { fmtDateTime } from '../../utils'

// 评论管理：跨知识点检索、先审后发的审核、隐藏 / 恢复 / 置顶 / 彻底删除。
const items = ref([])
const total = ref(0)
const page = ref(1)
const topics = ref([])
const loading = ref(false)
const error = ref('')
const filter = reactive({ q: '', status: 'all', topic: '' })

const statusMeta = {
  normal: { label: '正常', cls: 'ok' },
  pending: { label: '待审核', cls: 'warn' },
  hidden: { label: '已隐藏', cls: 'bad' },
  deleted: { label: '已删除', cls: '' },
}
const statuses = [
  { value: 'all', label: '全部' },
  { value: 'normal', label: '正常' },
  { value: 'pending', label: '待审核' },
  { value: 'hidden', label: '已隐藏' },
  { value: 'deleted', label: '已删除' },
]

async function load(p = 1) {
  if (loading.value) return
  loading.value = true
  error.value = ''
  try {
    const qs = new URLSearchParams({ page: p, size: 20 })
    if (filter.q) qs.set('q', filter.q)
    if (filter.status !== 'all') qs.set('status', filter.status)
    if (filter.topic) qs.set('topic', filter.topic)
    const res = await api('/admin/comments?' + qs.toString())
    items.value = p > 1 ? items.value.concat(res.items || []) : res.items || []
    total.value = res.total
    page.value = res.page
    topics.value = res.topics || []
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

let timer = null
watch(
  () => [filter.q, filter.status, filter.topic],
  () => {
    if (timer) clearTimeout(timer)
    timer = setTimeout(() => load(1), filter.q ? 300 : 0)
  }
)

async function act(fn, ok) {
  try {
    await fn()
    toast(ok, 'ok')
    await load(1)
  } catch (e) {
    toast(e.message || '操作失败', 'error')
  }
}

const setStatus = (c, status) => act(() => api(`/admin/comments/${c.id}/status`, { method: 'POST', body: { status } }), status === 'normal' ? '评论已设为正常显示' : status === 'hidden' ? '评论已隐藏' : '评论已删除')
const togglePin = (c) => act(() => api(`/admin/comments/${c.id}/pin`, { method: 'POST', body: { pinned: !c.pinned } }), c.pinned ? '已取消置顶' : '已置顶')
const purge = (c) => act(() => api(`/admin/comments/${c.id}`, { method: 'DELETE' }), '评论及其回复已彻底删除')

function metaOf(s) {
  return statusMeta[s || 'normal'] || statusMeta.normal
}

onMounted(() => load(1))
</script>

<template>
  <div class="adm-card">
    <div class="adm-card-head">
      <h2>评论 <span class="muted-text">共 {{ total }} 条</span></h2>
      <div class="adm-toolbar wrap">
        <label class="adm-search">
          <AppIcon name="search" :size="15" />
          <input v-model="filter.q" type="search" placeholder="搜索评论内容 / 昵称 / ID" aria-label="搜索评论" />
        </label>
        <div class="segmented">
          <button v-for="s in statuses" :key="s.value" type="button" :class="{ active: filter.status === s.value }" @click="filter.status = s.value">{{ s.label }}</button>
        </div>
        <select v-model="filter.topic" class="input input-sm adm-select">
          <option value="">全部知识点</option>
          <option v-for="t in topics" :key="t.id" :value="t.id">{{ t.subject }} · {{ t.name }}</option>
        </select>
      </div>
    </div>

    <div v-if="loading && !items.length" class="adm-empty small"><span class="spinner"></span></div>
    <div v-else-if="error" class="adm-empty"><AppIcon name="wifi" :size="26" /><p>{{ error }}</p><button class="btn btn-primary btn-sm" type="button" @click="load(1)">重试</button></div>
    <div v-else-if="!items.length" class="adm-empty"><AppIcon name="comment" :size="26" /><p>没有符合条件的评论</p></div>

    <div v-else class="adm-feed-list">
      <article v-for="c in items" :key="c.id" class="adm-feed" :class="{ dim: c.status === 'deleted' || c.status === 'hidden' }">
        <span class="c-avatar" :style="{ background: c.userColor || '#2b2b35' }">
          <AppIcon v-if="c.userIcon" :name="c.userIcon" :size="17" :stroke-width="2" />
          <template v-else>{{ (c.nickname || '学').slice(0, 1) }}</template>
        </span>
        <div class="adm-feed-main">
          <div class="adm-feed-head">
            <b>{{ c.nickname }}</b>
            <router-link :to="{ path: '/topic/' + c.topicId, query: { tab: 'comments' } }" class="adm-feed-topic">{{ c.topicName || '知识点已删除' }}</router-link>
            <span v-if="c.parentId" class="adm-badge">回复</span>
            <span v-if="c.pinned" class="adm-badge accent">置顶</span>
            <span class="adm-badge" :class="metaOf(c.status).cls">{{ metaOf(c.status).label }}</span>
            <span class="muted-text">{{ fmtDateTime(c.createdAt) }}</span>
            <span class="muted-text"><AppIcon name="heart" :size="12" /> {{ c.likes }}</span>
          </div>
          <div class="adm-feed-text">{{ c.content || '（内容已删除）' }}</div>
          <div v-if="c.status !== 'deleted'" class="adm-feed-actions">
            <button v-if="c.status === 'pending' || c.status === 'hidden'" type="button" class="btn btn-ghost btn-sm" @click="setStatus(c, 'normal')"><AppIcon name="check" :size="13" /> 通过显示</button>
            <button v-if="c.status === 'normal' || c.status === 'pending'" type="button" class="btn btn-ghost btn-sm" @click="setStatus(c, 'hidden')"><AppIcon name="eyeOff" :size="13" /> 隐藏</button>
            <button v-if="!c.parentId" type="button" class="btn btn-ghost btn-sm" @click="togglePin(c)"><AppIcon name="pin" :size="13" /> {{ c.pinned ? '取消置顶' : '置顶' }}</button>
            <button type="button" class="btn btn-danger btn-sm" @click="purge(c)">彻底删除</button>
          </div>
          <div v-else class="adm-feed-actions">
            <span class="muted-text" style="font-size: 12.5px">用户或管理员已删除（内容不可恢复）</span>
            <button type="button" class="btn btn-danger btn-sm" @click="purge(c)">彻底删除</button>
          </div>
        </div>
      </article>
      <div class="adm-pager">
        <span>已显示 {{ items.length }} / {{ total }} 条</span>
        <button v-if="items.length < total" type="button" class="btn btn-ghost btn-sm" :disabled="loading" @click="load(page + 1)">更多</button>
      </div>
    </div>
  </div>
</template>
