<script setup>
import { computed, ref, watch } from 'vue'
import { state } from '../store'
import AppIcon from './AppIcon.vue'

// 首页弹窗公告：每个版本（id + 更新时间）只弹一次，点「我知道了」后不再打扰
const KEY = 'sh_ann_popup_seen_v1'
const seen = ref(read())
const visible = ref(false)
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
  return list.find((a) => a.mode === 'popup' && seen.value[a.id] !== stamp(a)) || null
})

watch(
  item,
  (v) => {
    if (v && !sessionStorage.getItem('sh_ann_popup_shown')) {
      visible.value = true
      sessionStorage.setItem('sh_ann_popup_shown', '1')
    }
  },
  { immediate: true }
)

function dismiss() {
  if (item.value) {
    seen.value = { ...seen.value, [item.value.id]: stamp(item.value) }
    try {
      localStorage.setItem(KEY, JSON.stringify(seen.value))
    } catch {
      /* ignore */
    }
  }
  visible.value = false
}
</script>

<template>
  <teleport to="body">
    <transition name="fade">
      <div v-if="visible && item" class="modal-mask ann-pop-mask" @click.self="dismiss">
        <div class="ann-pop" role="dialog" aria-modal="true" aria-label="站点公告">
          <span class="ann-pop-icon"><AppIcon name="megaphone" :size="24" /></span>
          <h2>{{ item.title }}</h2>
          <div class="ann-pop-content">{{ item.content }}</div>
          <button class="btn btn-primary btn-block" type="button" @click="dismiss">我知道了</button>
        </div>
      </div>
    </transition>
  </teleport>
</template>
