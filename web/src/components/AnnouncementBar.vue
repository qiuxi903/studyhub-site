<script setup>
import { computed, ref } from 'vue'
import { state } from '../store'
import AppIcon from './AppIcon.vue'

// 顶部公告条：显示第一条生效中的「横幅」公告；按 公告 id + 更新时间 记住「已关闭」，内容更新后会重新出现
const KEY = 'sh_ann_bar_dismiss_v1'
const dismissed = ref(read())
const stamp = (a) => String(a.updatedAt || a.createdAt || '')

function read() {
  try {
    const v = JSON.parse(localStorage.getItem(KEY) || '{}')
    return v && typeof v === 'object' ? v : {}
  } catch {
    return {}
  }
}

const item = computed(() => {
  const list = (state.siteInfo && state.siteInfo.announcements) || []
  return list.find((a) => a.mode === 'bar' && dismissed.value[a.id] !== stamp(a)) || null
})

function close() {
  if (!item.value) return
  dismissed.value = { ...dismissed.value, [item.value.id]: stamp(item.value) }
  try {
    localStorage.setItem(KEY, JSON.stringify(dismissed.value))
  } catch {
    /* ignore */
  }
}
</script>

<template>
  <div v-if="item" class="ann-bar" role="status">
    <span class="ann-bar-tag"><AppIcon name="megaphone" :size="14" /> 公告</span>
    <span class="ann-bar-main">
      <b>{{ item.title }}</b>
      <span v-if="item.content" class="ann-bar-text">{{ item.content }}</span>
    </span>
    <button class="ann-bar-close" type="button" aria-label="关闭公告" @click="close">
      <AppIcon name="close" :size="14" />
    </button>
  </div>
</template>
