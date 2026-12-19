<script setup>
import { useRoute } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import LoginForm from '../components/LoginForm.vue'

const route = useRoute()
const redirect = route.query.redirect ? String(route.query.redirect) : ''
</script>

<template>
  <div class="page">
    <div class="container">
      <div class="auth-wrap">
        <div class="auth-card">
          <div class="auth-head">
            <span class="auth-logo"><AppIcon name="book" :size="24" /></span>
            <h1>欢迎来到非正常学习</h1>
            <p>登录后收藏知识点、同步播放进度、保存答题成绩</p>
          </div>
          <LoginForm :redirect="redirect" />
        </div>
        <p style="text-align: center; margin-top: 16px; font-size: 13px; color: var(--muted)">
          <router-link to="/" style="color: #c4b5fd">← 先随便逛逛</router-link>
        </p>
      </div>
    </div>
  </div>
</template>
