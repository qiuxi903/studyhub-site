<script setup>
import AppIcon from '../components/AppIcon.vue'
</script>

<template>
  <div class="notfound container">
    <div class="notfound-code">404</div>
    <h1 style="font-size: 22px; font-weight: 900">这道题超纲了</h1>
    <p style="color: var(--muted); font-size: 14px">你访问的页面不存在，可能是链接写错了或者内容已下架。</p>
    <div style="display: flex; gap: 10px; margin-top: 8px; flex-wrap: wrap; justify-content: center">
      <router-link to="/" class="btn btn-primary"><AppIcon name="home" :size="16" /> 回首页</router-link>
      <router-link to="/search" class="btn btn-ghost"><AppIcon name="search" :size="16" /> 搜索知识点</router-link>
      <router-link to="/quiz" class="btn btn-ghost"><AppIcon name="quiz" :size="16" /> 去刷题</router-link>
    </div>
  </div>
</template>
