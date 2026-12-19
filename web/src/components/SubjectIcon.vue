<script setup>
import { computed } from 'vue'

const props = defineProps({
  subject: { type: String, required: true },
  size: { type: [Number, String], default: 40 },
})

// 与参考截图同款的圆角有机色块 + 白色图形（纯手绘 SVG，无渐变）
const BLOB =
  'M31.8 4.2c8.9-.5 17.2 1.9 22.6 6.8 4.5 5.3 6.2 13.3 6 21.1-.2 7.8-2.1 15.4-7 20.4-5.3 4.2-13.4 6.1-21.1 6.3-8.1.2-16.5-1.2-22.4-6.1C4.6 47.8 2.8 39.9 3.2 32.3 3.6 24.6 6.3 16.5 11.6 11.2 17 6 23.7 4.7 31.8 4.2Z'

const COLORS = {
  chinese: '#ff8ea0',
  math: '#45c9c0',
  physics: '#ffb866',
  chemistry: '#52c98a',
  biology: '#57b5f2',
  english: '#a98bfa',
  politics: '#f27a8a',
  history: '#e2a94c',
  geography: '#3dbfb2',
  method: '#7c93ff',
}

function glyph(key, color) {
  switch (key) {
    case 'chinese':
      // 白色盾牌 + 心形
      return `<path fill="#fff" d="M32 15.5 46.5 21v10.2c0 8.3-6.2 14.1-14.5 17.8-8.3-3.7-14.5-9.5-14.5-17.8V21L32 15.5Z"/><path fill="${color}" d="M32 41.6c-5.2-3.3-8.3-6-8.3-9.5 0-2.5 1.8-4.1 4-4.1 1.6 0 3 .8 4.3 2.5 1.3-1.7 2.7-2.5 4.3-2.5 2.2 0 4 1.6 4 4.1 0 3.5-3.1 6.2-8.3 9.5Z"/>`
    case 'math':
      // 双对勾 √√
      return `<path d="M13.5 33.5l5 8.8 7.6-16.6" fill="none" stroke="#fff" stroke-width="5.2" stroke-linecap="round" stroke-linejoin="round"/><path d="M29.5 36.5l4.6 7.4 10.8-19.4" fill="none" stroke="#fff" stroke-width="5.2" stroke-linecap="round" stroke-linejoin="round"/>`
    case 'physics':
      // 原子轨道
      return `<g fill="none" stroke="#fff" stroke-width="3.4"><ellipse cx="32" cy="32" rx="17.5" ry="7.2"/><ellipse cx="32" cy="32" rx="17.5" ry="7.2" transform="rotate(60 32 32)"/><ellipse cx="32" cy="32" rx="17.5" ry="7.2" transform="rotate(120 32 32)"/></g><circle cx="32" cy="32" r="4.2" fill="#fff"/>`
    case 'chemistry':
      // 锥形瓶
      return `<path d="M26 13.5h12M28.5 13.5v13L18.8 43a4.2 4.2 0 0 0 3.8 6.4h18.8a4.2 4.2 0 0 0 3.8-6.4L35.5 26.5v-13" fill="none" stroke="#fff" stroke-width="4.6" stroke-linecap="round" stroke-linejoin="round"/><path d="M23 39.5h18" stroke="#fff" stroke-width="4.6" stroke-linecap="round"/>`
    case 'biology':
      // 沙漏
      return `<path d="M19 13.5h26M19 50.5h26M22.5 13.5c0 10 10 12.5 10 18.5s-10 8.5-10 18.5M41.5 13.5c0 10-10 12.5-10 18.5s10 8.5 10 18.5" fill="none" stroke="#fff" stroke-width="4.6" stroke-linecap="round" stroke-linejoin="round"/>`
    case 'english':
      // 圆角方框 + 书签
      return `<rect x="16.5" y="16.5" width="31" height="31" rx="7" fill="none" stroke="#fff" stroke-width="4.6"/><path d="M26.5 25h11v16l-5.5-4.2L26.5 41V25Z" fill="#fff"/>`
    case 'politics':
      // 天平
      return `<path d="M32 13.5v37M21.5 50.5h21M17.5 21.5h29M17.5 21.5l-6.5 13h13l-6.5-13ZM46.5 21.5l-6.5 13h13l-6.5-13Z" fill="none" stroke="#fff" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>`
    case 'history':
      // 卷轴
      return `<path d="M22 13.5h20a4.5 4.5 0 0 1 4.5 4.5v24a4.5 4.5 0 0 0 4.5 4.5H22a4.5 4.5 0 0 1-4.5-4.5V18a4.5 4.5 0 0 1 4.5-4.5Z" fill="none" stroke="#fff" stroke-width="4.2" stroke-linejoin="round"/><path d="M24.5 25h15M24.5 33h15M24.5 41h8" stroke="#fff" stroke-width="4.2" stroke-linecap="round"/>`
    case 'geography':
      // 地球
      return `<circle cx="32" cy="32" r="17" fill="none" stroke="#fff" stroke-width="4.2"/><path d="M15 32h34M32 15c8.2 8.2 8.2 25.8 0 34M32 15c-8.2 8.2-8.2 25.8 0 34" fill="none" stroke="#fff" stroke-width="4.2"/>`
    case 'method':
    default:
      // 灯泡
      return `<path d="M25 44.5h14M27 51h10M32 13a13.5 13.5 0 0 0-8.3 24.1c1.7 1.4 2.7 3.1 2.7 5.4h11.2c0-2.3 1-4 2.7-5.4A13.5 13.5 0 0 0 32 13Z" fill="none" stroke="#fff" stroke-width="4.2" stroke-linecap="round" stroke-linejoin="round"/>`
  }
}

const color = computed(() => COLORS[props.subject] || COLORS.method)
const inner = computed(() => glyph(props.subject, color.value))
</script>

<template>
  <svg :width="size" :height="size" viewBox="0 0 64 64" class="subject-glyph" aria-hidden="true">
    <path :d="BLOB" :fill="color" />
    <g v-html="inner" />
  </svg>
</template>
