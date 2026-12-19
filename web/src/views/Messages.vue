<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { state, refreshUnread, toast, requireLogin } from '../store'
import AppIcon from '../components/AppIcon.vue'
import { fmtDateTime } from '../utils'

// 消息中心：管理员通知 / 全体公告 / 回复与点赞提醒 / 反馈回复
const route = useRoute()
const router = useRouter()

const items = ref([])
const total = ref(0)
const unread = ref(0)
const page = ref(1)
const hasMore = ref(false)
const loading = ref(false)
const error = ref('')
const filter = ref('all') // all | unread | reply | like | admin | system
const expanded = reactive({})
const working = ref(false)

const typeMeta = {
  reply: { icon: 'message', label: '回复', color: '#a9c1ff', bg: 'rgba(91,140,255,0.16)' },
  like: { icon: 'heart', label: '点赞', color: '#ff7aa8', bg: 'rgba(255,95,126,0.16)' },
  admin: { icon: 'megaphone', label: '通知', color: '#f5c451', bg: 'rgba(245,196,81,0.16)' },
  system: { icon: 'inbox', label: '系统', color: '#7fe7cf', bg: 'rgba(45,212,167,0.16)' },
}

function metaOf(t) {
  return typeMeta[t] || typeMeta.system
}

const filters = computed(() => [
  { key: 'all', label: '全部' },
  { key: 'unread', label: '未读' },
  { key: 'admin', label: '通知' },
  { key: 'reply', label: '回复' },
  { key: 'like', label: '点赞' },
])

const shown = computed(() => {
  if (filter.value === 'all') return items.value
  if (filter.value === 'unread') return items.value.filter((m) => !m.read)
  return items.value.filter((m) => (filter.value === 'system' ? m.type === 'system' || !m.type : m.type === filter.value))
})

async function load(reset = true) {
  if (loading.value) return
  const p = reset ? 1 : page.value + 1
  loading.value = true
  error.value = ''
  try {
    const res = await api('/me/messages?page=' + p)
    items.value = reset ? res.items || [] : items.value.concat(res.items || [])
    page.value = res.page
    total.value = res.total
    unread.value = res.unread
    hasMore.value = res.hasMore
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

async function markRead(ids) {
  try {
    await api('/me/messages/read', { method: 'POST', body: { ids } })
    for (const m of items.value) {
      if (ids.includes(m.id) && !m.read) {
        m.read = true
        unread.value = Math.max(0, unread.value - 1)
      }
    }
    refreshUnread(true)
  } catch (e) {
    toast(e.message || '操作失败', 'error')
  }
}

async function openMessage(m) {
  expanded[m.id] = !expanded[m.id]
  if (!m.read) markRead([m.id])
}

async function readAll() {
  if (working.value || !unread.value) return
  working.value = true
  try {
    await api('/me/messages/read', { method: 'POST', body: { all: true } })
    items.value.forEach((m) => (m.read = true))
    unread.value = 0
    refreshUnread(true)
    toast('已全部标记为已读', 'ok')
  } catch (e) {
    toast(e.message || '操作失败', 'error')
  } finally {
    working.value = false
  }
}

onMounted(() => {
  if (!requireLogin(router, route, '登录后查看消息')) return
  load()
})
</script>

<template>
  <div class="page">
    <div class="container container-narrow">
      <section class="page-hero">
        <div class="page-hero-inner">
          <span class="page-kicker"><AppIcon name="bell" :size="13" /> 消息中心</span>
          <h1 class="page-title">消息</h1>
          <p class="page-desc">公告、管理员回复，以及你的评论收到的回复和点赞</p>
        </div>
      </section>

      <div class="msg-toolbar">
        <div class="chip-row">
          <button v-for="f in filters" :key="f.key" type="button" class="chip" :class="{ active: filter === f.key }" @click="filter = f.key">
            {{ f.label }}<template v-if="f.key === 'unread' && unread"> {{ unread }}</template>
          </button>
        </div>
        <button type="button" class="btn btn-ghost btn-sm" :disabled="!unread || working" @click="readAll">
          <AppIcon name="check" :size="14" /> 全部已读
        </button>
      </div>

      <div v-if="loading && !items.length" class="page-loading" style="min-height: 200px"><span class="spinner"></span></div>
      <div v-else-if="error" class="empty-state">
        <div class="empty-icon"><AppIcon name="wifi" :size="26" /></div>
        <div class="empty-title">{{ error }}</div>
        <button class="btn btn-primary btn-sm" type="button" @click="load()">重试</button>
      </div>
      <div v-else-if="!shown.length" class="empty-state panel">
        <div class="empty-icon"><AppIcon name="bellOff" :size="28" /></div>
        <div class="empty-title">{{ filter === 'all' ? '还没有收到消息' : '没有这类消息' }}</div>
      </div>

      <div v-else class="msg-list">
        <article v-for="m in shown" :key="m.id" class="msg-item" :class="{ unread: !m.read, open: expanded[m.id] }" @click="openMessage(m)">
          <span class="msg-icon" :style="{ background: metaOf(m.type).bg, color: metaOf(m.type).color }">
            <AppIcon :name="metaOf(m.type).icon" :size="18" />
          </span>
          <div class="msg-main">
            <div class="msg-head">
              <b class="msg-title">{{ m.title }}</b>
              <span v-if="!m.read" class="msg-dot" aria-label="未读"></span>
              <span class="msg-time">{{ fmtDateTime(m.createdAt) }}</span>
            </div>
            <div class="msg-content">{{ m.content }}</div>
            <div v-if="expanded[m.id] && m.link" class="msg-link">
              <router-link :to="m.link" class="c-act">查看原文 <AppIcon name="arrowRight" :size="13" /></router-link>
            </div>
          </div>
        </article>
        <button v-if="hasMore && filter === 'all'" type="button" class="btn btn-ghost btn-block" :disabled="loading" @click="load(false)">
          {{ loading ? '加载中…' : '更多消息' }}
        </button>
      </div>
    </div>
  </div>
</template>
