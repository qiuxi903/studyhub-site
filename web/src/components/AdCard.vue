<script setup>
import { useRouter } from 'vue-router'
import { api } from '../api'
import AppIcon from './AppIcon.vue'

const props = defineProps({
  ad: { type: Object, required: true },
})
const emit = defineEmits(['close'])
const router = useRouter()

function open() {
  api(`/ads/${props.ad.id}/click`, { method: 'POST' }).catch(() => {})
  router.push(props.ad.link)
}
</script>

<template>
  <div class="adm-card">
    <button class="adm-close" type="button" aria-label="关闭广告" @click.stop="emit('close')">
      <AppIcon name="close" :size="12" :stroke-width="2.6" />
    </button>
    <button class="adm-body" type="button" :aria-label="`${ad.title} · ${ad.subtitle}`" @click="open">
      <img class="adm-poster" :src="ad.poster" :alt="`${ad.title} ${ad.subtitle}`" loading="lazy" />
    </button>
  </div>
</template>
