<script setup>
import { onBeforeUnmount, onMounted, watch } from 'vue'
import AppIcon from '../../../components/AppIcon.vue'

// 管理后台通用弹窗：Esc 或点击遮罩关闭
const props = defineProps({
  open: { type: Boolean, default: false },
  title: { type: String, default: '' },
  wide: { type: Boolean, default: false },
})
const emit = defineEmits(['close'])

function onKey(e) {
  if (e.key === 'Escape' && props.open) emit('close')
}

watch(
  () => props.open,
  (v) => {
    document.body.style.overflow = v ? 'hidden' : ''
  }
)
onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKey)
  document.body.style.overflow = ''
})
</script>

<template>
  <teleport to="body">
    <transition name="fade">
      <div v-if="open" class="modal-mask" @click.self="emit('close')">
        <div class="modal" :class="{ wide }" role="dialog" aria-modal="true" :aria-label="title">
          <div class="modal-head">
            <h3>{{ title }}</h3>
            <button class="icon-btn" type="button" aria-label="关闭" @click="emit('close')"><AppIcon name="close" :size="18" /></button>
          </div>
          <div class="modal-body"><slot /></div>
          <div v-if="$slots.foot" class="modal-foot"><slot name="foot" /></div>
        </div>
      </div>
    </transition>
  </teleport>
</template>
