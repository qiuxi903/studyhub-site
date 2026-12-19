<script setup>
import { computed, nextTick, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { state, toast, requireLogin } from '../store'
import AppIcon from './AppIcon.vue'
import CommentItem from './CommentItem.vue'

// 评论区：楼中楼、点赞、举报、排序、分页。先审后发时自己的评论带「审核中」标记。
const props = defineProps({ topicId: { type: String, required: true } })
const emit = defineEmits(['count'])

const route = useRoute()
const router = useRouter()

const list = ref([])
const total = ref(0)
const page = ref(1)
const hasMore = ref(false)
const sort = ref('hot')
const loading = ref(false)
const error = ref('')
const text = ref('')
const submitting = ref(false)
const replyTo = ref(null) // { id, nickname }
const expanded = reactive({}) // rootId -> true
const replyBox = reactive({}) // rootId -> { items, hasMore, loading, page }
const editor = ref(null)

const reportTarget = ref(null)
const reportReason = ref('')
const reportDetail = ref('')
const reportSending = ref(false)
const reportReasons = ['垃圾广告', '人身攻击', '违法违规', '泄露答案', '其他']

const reviewMode = computed(() => !!(state.siteInfo && state.siteInfo.commentReview))
const placeholder = computed(() => {
  if (replyTo.value) return '回复 @' + replyTo.value.nickname + '…'
  return '说说你的理解、疑问或更简单的做法…'
})

function me() {
  return state.user
}

async function load(reset = true) {
  if (loading.value) return
  const p = reset ? 1 : page.value + 1
  loading.value = true
  error.value = ''
  try {
    const res = await api(`/topics/${props.topicId}/comments?sort=${sort.value}&page=${p}`)
    if (reset) {
      list.value = res.comments || []
    } else {
      const seen = new Set(list.value.map((c) => c.id))
      list.value = list.value.concat((res.comments || []).filter((c) => !seen.has(c.id)))
    }
    page.value = res.page
    hasMore.value = res.hasMore
    total.value = res.total
    emit('count', res.total)
  } catch (e) {
    error.value = e.message || '评论加载失败'
  } finally {
    loading.value = false
  }
}

function switchSort(key) {
  if (sort.value === key) return
  sort.value = key
  load()
}

watch(() => props.topicId, () => { list.value = []; load() }, { immediate: true })

async function submit() {
  const content = text.value.trim()
  if (!content || submitting.value) return
  submitting.value = true
  try {
    const body = { content }
    if (replyTo.value) body.parentId = replyTo.value.id
    const res = await api(`/topics/${props.topicId}/comments`, { method: 'POST', body })
    text.value = ''
    if (res.pending) {
      toast('评论已提交，审核通过后会显示', 'ok')
    }
    const c = res.comment
    if (replyTo.value) {
      await expand(replyTo.value.rootId, true)
      const box = replyBox[replyTo.value.rootId]
      if (box) box.items.push(c)
      const root = list.value.find((x) => x.id === replyTo.value.rootId)
      if (root) root.replyCount++
      replyTo.value = null
    } else if (sort.value === 'new' || res.pending) {
      list.value.unshift(c)
      total.value++
    } else {
      await load()
    }
    await nextTick()
    document.getElementById('c-' + c.id)?.scrollIntoView({ behavior: 'smooth', block: 'center' })
  } catch (e) {
    toast(e.message || '发表失败', 'error')
  } finally {
    submitting.value = false
  }
}

function startReply(c) {
  if (!requireLogin(router, route, '登录后即可回复')) return
  const rootId = c.rootId || c.id
  replyTo.value = { id: c.id, nickname: c.nickname, rootId }
  nextTick(() => editor.value?.focus())
}

async function expand(rootId, silent) {
  expanded[rootId] = true
  if (!replyBox[rootId] || replyBox[rootId].items._loaded !== true) {
    replyBox[rootId] = { items: [], page: 1, hasMore: false, loading: false }
    await moreReplies(rootId)
  }
  if (!silent && replyTo.value) nextTick(() => editor.value?.focus())
}

function toggleReplies(c) {
  if (expanded[c.id]) {
    expanded[c.id] = false
  } else {
    expand(c.id)
  }
}

async function moreReplies(rootId) {
  const box = replyBox[rootId]
  if (!box || box.loading) return
  box.loading = true
  try {
    const res = await api(`/comments/${rootId}/replies?page=${box.page}`)
    const seen = new Set(box.items.map((r) => r.id))
    box.items = box.items.concat((res.replies || []).filter((r) => !seen.has(r.id)))
    box.page = res.page
    box.hasMore = res.hasMore
    box.items._loaded = true
  } catch (e) {
    toast(e.message || '回复加载失败', 'error')
  } finally {
    box.loading = false
  }
}

async function toggleLike(c) {
  if (!requireLogin(router, route, '登录后即可点赞')) return
  try {
    const res = await api(`/comments/${c.id}/like`, { method: 'POST' })
    c.liked = res.liked
    c.likes = res.likes
  } catch (e) {
    toast(e.message || '操作失败', 'error')
  }
}

function applyChanged(updated) {
  const swap = (arr) => {
    const i = arr.findIndex((x) => x.id === updated.id)
    if (i >= 0) {
      // 保留展开状态等前端字段
      const keep = arr[i].replies
      arr[i] = Object.assign({}, updated, { replies: keep })
    }
  }
  swap(list.value)
  for (const k of Object.keys(replyBox)) swap(replyBox[k].items)
}

function applyRemoved(c) {
  toast('评论已删除', 'ok')
  if (c.rootId) {
    load()
  } else {
    // 顶层评论：没有回复的话直接移除，否则显示占位
    if (!c.replyCount) {
      list.value = list.value.filter((x) => x.id !== c.id)
      total.value = Math.max(0, total.value - 1)
      emit('count', total.value)
    } else {
      c.status = 'deleted'
      c.content = ''
    }
  }
}

async function togglePin(c) {
  try {
    await api(`/admin/comments/${c.id}/pin`, { method: 'POST' })
    await load()
  } catch (e) {
    toast(e.message || '操作失败', 'error')
  }
}

function openReport(c) {
  reportTarget.value = c
  reportReason.value = ''
  reportDetail.value = ''
}

async function sendReport() {
  if (!reportReason.value || reportSending.value) return
  reportSending.value = true
  try {
    const res = await api(`/comments/${reportTarget.value.id}/report`, {
      method: 'POST',
      body: { reason: reportReason.value, detail: reportDetail.value.trim() },
    })
    reportTarget.value = null
    toast(res.dup ? '你已经举报过这条评论，我们会尽快处理' : '已收到举报，我们会尽快处理', 'ok')
  } catch (e) {
    toast(e.message || '提交失败', 'error')
  } finally {
    reportSending.value = false
  }
}
</script>

<template>
  <section class="comment-section">
    <div class="comment-head">
      <h2 class="section-title">评论<span class="count-badge">{{ total }}</span></h2>
      <div class="segmented comment-sort">
        <button type="button" :class="{ active: sort === 'hot' }" @click="switchSort('hot')">热门</button>
        <button type="button" :class="{ active: sort === 'new' }" @click="switchSort('new')">最新</button>
      </div>
    </div>

    <div v-if="state.user" class="comment-form">
      <span class="c-avatar me" :style="{ background: state.user.avatarColor || '#5b8cff' }">
        <AppIcon :name="state.user.avatarIcon || 'user'" :size="18" :stroke-width="2" />
      </span>
      <div class="comment-form-main">
        <div v-if="replyTo" class="reply-quote">
          回复 @{{ replyTo.nickname }}
          <button type="button" class="reply-quote-cancel" aria-label="取消回复" @click="replyTo = null"><AppIcon name="close" :size="14" /></button>
        </div>
        <textarea ref="editor" v-model="text" rows="3" maxlength="500" :placeholder="placeholder" @keydown.ctrl.enter.prevent="submit" @keydown.meta.enter.prevent="submit"></textarea>
        <div class="comment-form-foot">
          <span class="comment-hint">{{ reviewMode ? '评论需审核后展示 · ' : '' }}Ctrl + Enter 发送 · {{ text.length }}/500</span>
          <button class="btn btn-primary btn-sm" type="button" :disabled="submitting || !text.trim()" @click="submit">{{ submitting ? '发送中…' : '发布' }}</button>
        </div>
      </div>
    </div>
    <router-link v-else :to="{ path: '/login', query: { redirect: route.fullPath } }" class="login-prompt">
      <AppIcon name="message" :size="18" />
      <span>登录后参与讨论，提问、分享你的解题思路</span>
      <span class="btn btn-ghost btn-sm">去登录</span>
    </router-link>

    <div v-if="loading && !list.length" class="page-loading" style="min-height: 120px"><span class="spinner"></span></div>
    <div v-else-if="error" class="empty-state">
      <p>{{ error }}</p>
      <button class="btn btn-ghost btn-sm" type="button" @click="load()">重试</button>
    </div>
    <div v-else-if="!list.length" class="empty-state comment-empty">
      <AppIcon name="message" :size="28" />
      <p>还没有评论，来说说你的想法吧</p>
    </div>

    <div v-else class="comment-list">
      <CommentItem
        v-for="c in list"
        :key="c.id"
        :comment="c"
        @reply="startReply"
        @like="toggleLike"
        @changed="applyChanged"
        @removed="applyRemoved"
        @report="openReport"
        @pin="togglePin"
      >
        <div v-if="c.replyCount" class="reply-box">
          <button type="button" class="reply-toggle" @click="toggleReplies(c)">
            {{ expanded[c.id] ? '收起回复' : `${c.replyCount} 条回复` }}
            <AppIcon name="chevronDown" :size="14" :class="{ flip: expanded[c.id] }" />
          </button>

          <div v-if="expanded[c.id]" class="reply-list">
            <CommentItem
              v-for="r in (replyBox[c.id] && replyBox[c.id].items) || []"
              :key="r.id"
              :comment="r"
              is-reply
              @reply="startReply"
              @like="toggleLike"
              @changed="applyChanged"
              @removed="applyRemoved"
              @report="openReport"
            />
            <button v-if="replyBox[c.id] && replyBox[c.id].hasMore" type="button" class="reply-more" :disabled="replyBox[c.id].loading" @click="moreReplies(c.id)">
              {{ replyBox[c.id].loading ? '加载中…' : '更多回复' }}
            </button>
          </div>
          <div v-else class="reply-preview">
            <p v-for="r in c.replies || []" :key="r.id" class="reply-preview-item">
              <b>{{ r.nickname }}</b><template v-if="r.replyTo"> 回复 <b>@{{ r.replyTo.nickname }}</b></template>：{{ r.content }}
            </p>
          </div>
        </div>
      </CommentItem>

      <button v-if="hasMore" class="btn btn-ghost btn-block" type="button" :disabled="loading" @click="load(false)">
        {{ loading ? '加载中…' : '更多评论' }}
      </button>
    </div>

    <div v-if="reportTarget" class="modal-mask" @click.self="reportTarget = null">
      <div class="modal report-dialog" role="dialog" aria-label="举报评论">
        <div class="modal-head">
          <h3>举报评论</h3>
          <button class="icon-btn" type="button" aria-label="关闭" @click="reportTarget = null"><AppIcon name="close" :size="18" /></button>
        </div>
        <p class="report-quote">{{ reportTarget.content }}</p>
        <div class="report-reasons">
          <label v-for="r in reportReasons" :key="r" class="report-reason" :class="{ checked: reportReason === r }">
            <input v-model="reportReason" type="radio" :value="r" />
            <span class="report-dot"></span>{{ r }}
          </label>
        </div>
        <textarea v-model="reportDetail" class="input" rows="3" maxlength="200" placeholder="补充说明（选填）"></textarea>
        <div class="modal-foot">
          <button class="btn btn-ghost" type="button" @click="reportTarget = null">取消</button>
          <button class="btn btn-primary" type="button" :disabled="!reportReason || reportSending" @click="sendReport">{{ reportSending ? '提交中…' : '提交举报' }}</button>
        </div>
      </div>
    </div>
  </section>
</template>
