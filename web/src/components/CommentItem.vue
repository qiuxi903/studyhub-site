<script setup>
import { computed, ref } from 'vue'
import { api } from '../api'
import { state, toast } from '../store'
import AppIcon from './AppIcon.vue'
import { timeAgo } from '../utils'

// 单条评论（顶层或回复）。编辑状态放在组件内部，列表组件只负责数据与事件。
const props = defineProps({
  comment: { type: Object, required: true },
  isReply: { type: Boolean, default: false },
})
const emit = defineEmits(['reply', 'like', 'removed', 'changed'])

const editing = ref(false)
const editText = ref('')
const saving = ref(false)
const deleting = ref(false)

const mine = computed(() => !!state.user && props.comment.userId === state.user.id)
const isAdmin = computed(() => state.isAdmin)
const deleted = computed(() => props.comment.status === 'deleted')

async function save() {
  const content = editText.value.trim()
  if (!content || saving.value) return
  saving.value = true
  try {
    const res = await api('/comments/' + props.comment.id, { method: 'PUT', body: { content } })
    emit('changed', res.comment)
    editing.value = false
    toast('评论已更新', 'ok')
  } catch (e) {
    toast(e.message || '修改失败', 'error')
  } finally {
    saving.value = false
  }
}

async function remove() {
  if (deleting.value) return
  deleting.value = true
  try {
    await api('/comments/' + props.comment.id, { method: 'DELETE' })
    emit('removed', props.comment)
  } catch (e) {
    toast(e.message || '删除失败', 'error')
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <article class="comment-item" :class="{ reply: isReply, 'is-deleted': deleted }" :id="'c-' + comment.id">
    <span v-if="comment.userIcon" class="c-avatar" :style="{ background: comment.userColor || '#2b2b35' }">
      <AppIcon :name="comment.userIcon" :size="18" :stroke-width="2" />
    </span>
    <span v-else class="c-avatar c-avatar-text">{{ (comment.nickname || '学').slice(0, 1) }}</span>

    <div class="comment-main">
      <div class="comment-head">
        <span class="comment-nick" :class="{ 'is-me': mine }">{{ comment.nickname || '匿名同学' }}</span>
        <span v-if="comment.pinned" class="c-tag pin"><AppIcon name="pin" :size="11" /> 置顶</span>
        <span v-if="comment.vip" class="c-tag vip">VIP</span>
        <span v-if="comment.status === 'pending'" class="c-tag">审核中</span>
        <span v-if="comment.role === 'admin'" class="c-tag admin">管理员</span>
        <span class="comment-time">{{ timeAgo(comment.createdAt) }}<template v-if="comment.editedAt && comment.editedAt !== '0001-01-01T00:00:00Z'"> · 已编辑</template></span>
      </div>

      <div v-if="deleted" class="comment-text deleted">该评论已删除</div>

      <template v-else>
        <div v-if="comment.replyTo && !comment.replyTo.id.startsWith('c-deleted')" class="reply-to">回复 @{{ comment.replyTo.nickname }}</div>
        <div v-if="editing" class="comment-edit">
          <textarea v-model="editText" class="input" rows="3" maxlength="500"></textarea>
          <div class="comment-edit-actions">
            <span>{{ editText.length }} / 500</span>
            <button class="btn btn-ghost btn-sm" type="button" @click="editing = false">取消</button>
            <button class="btn btn-primary btn-sm" type="button" :disabled="saving || !editText.trim()" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
          </div>
        </div>
        <div v-else class="comment-text">{{ comment.content }}</div>

        <div class="comment-actions">
          <button class="like-btn" :class="{ liked: comment.liked }" type="button" @click="emit('like', comment)">
            <AppIcon :name="comment.liked ? 'heartFill' : 'heart'" :size="14" />
            <span v-if="comment.likes">{{ comment.likes }}</span>
          </button>
          <button class="c-act" type="button" @click="emit('reply', comment)">
            <AppIcon name="message" :size="14" /> 回复
          </button>
          <template v-if="mine">
            <button class="c-act" type="button" @click="editing = true; editText = comment.content">
              <AppIcon name="edit" :size="14" /> 编辑
            </button>
            <button class="c-act danger" type="button" :disabled="deleting" @click="remove">
              <AppIcon name="trash" :size="14" /> 删除
            </button>
          </template>
          <button v-else-if="state.user && comment.userId" class="c-act" type="button" @click="emit('report', comment)">
            <AppIcon name="flag" :size="14" /> 举报
          </button>
          <button v-if="isAdmin && !isReply" class="c-act" type="button" @click="emit('pin', comment)">
            <AppIcon name="pin" :size="14" /> {{ comment.pinned ? '取消置顶' : '置顶' }}
          </button>
        </div>
      </template>

      <slot />
    </div>
  </article>
</template>
