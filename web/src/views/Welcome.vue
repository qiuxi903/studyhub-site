<script setup>
import { onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { state } from '../store'
import AppIcon from '../components/AppIcon.vue'
import OnboardingSteps from '../components/OnboardingSteps.vue'

// 学习画像调整页：注册时的 OOBE 在注册流程内完成，这里用于之后随时修改。
const route = useRoute()
const router = useRouter()

function target() {
  const r = route.query.redirect
  return typeof r === 'string' && r.startsWith('/') && !r.startsWith('/login') && !r.startsWith('/welcome') ? r : '/'
}

function done() {
  router.replace(target())
}

onMounted(() => {
  if (!state.user) router.replace({ path: '/login', query: { redirect: '/welcome' } })
})
</script>

<template>
  <div class="welcome-page">
    <div class="welcome-card">
      <div class="welcome-head">
        <span class="welcome-logo"><AppIcon name="cap" :size="22" /></span>
        <div>
          <h1>学习偏好</h1>
          <p>选择年级与科目，用来说明你正在学什么、想学什么</p>
        </div>
      </div>
      <OnboardingSteps v-if="state.user" @done="done" @skip="done" />
    </div>
  </div>
</template>
