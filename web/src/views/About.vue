<script setup>
import { computed } from 'vue'
import { state } from '../store'
import { renderMarkdown } from '../utils'
import AppIcon from '../components/AppIcon.vue'

// 管理后台「关于本站」填写了内容时，用它替换默认的网站简介
const aboutHtml = computed(() => {
  const md = state.siteInfo && state.siteInfo.aboutMd
  return md && md.trim() ? renderMarkdown(md) : ''
})
</script>

<template>
  <div class="page">
    <div class="container about-page">
      <router-link to="/me" class="back-link"><AppIcon name="chevronLeft" :size="16" /> 返回我的</router-link>

      <section class="page-hero">
        <div class="page-hero-inner">
          <span class="page-kicker"><AppIcon name="info" :size="13" /> 关于本站</span>
          <h1 class="page-title">关于「{{ state.site.name }}」</h1>
          <p class="page-desc">一个把高中全科知识点、视频精讲、题库判分与学习资料装进一个站点的个人学习演示项目。</p>
          <div class="about-tags">
            <span class="pill">版本 v2.0.0</span>
            <span class="pill">开发者 邱息</span>
            <span class="pill pill-accent">仅供学习与娱乐</span>
          </div>
        </div>
      </section>

      <section v-if="aboutHtml" class="about-card">
        <h2><AppIcon name="book" :size="18" /> 网站简介</h2>
        <div class="about-md" v-html="aboutHtml"></div>
      </section>

      <section v-else class="about-card">
        <h2><AppIcon name="book" :size="18" /> 网站简介</h2>
        <p>
          「非正常学习」是一个面向高中阶段的知识点学习演示网站，覆盖语文、数学、物理、化学、生物、英语、政治、历史、地理、学习方法共 10 个学科、101 个知识点。每个知识点提供精讲视频、要点总结与随堂练习，并配套题库判分、资料下载、公式速查、番茄钟、高考倒计时、收藏、观看历史、评论与 VIP 演示等功能。
        </p>
        <p>
          网站采用前后端分离结构：后端使用 Go 语言（标准库 + 纯 Go 的 SQLite 驱动，无 CGO，其余零第三方依赖），前端使用 Vue 3 + Vite；页面适配 PC 与手机双端，并支持「添加到桌面」以 PWA 方式使用。
        </p>
      </section>

      <section class="about-card">
        <h2><AppIcon name="video" :size="18" /> 视频与内容来源</h2>
        <ul>
          <li>
            站点内各知识点的精讲视频均来自 <b>哔哩哔哩（bilibili.com）</b> 的公开视频：后端解析视频流并由本站自研播放器代理播放（支持进度拖动、倍速、画中画与断点续播），每节视频下方均附「源视频地址」链接，可直接跳转到 B 站原页面。
          </li>
          <li>
            视频内容、标题、作者信息与封面版权归各 UP 主及哔哩哔哩所有；本站仅做学习聚合与演示，若原作者不希望内容被展示，可联系开发者移除。
          </li>
          <li>
            广告海报与备用示例短片来自公开的 CC0 / CC-BY 素材（MDN、Blender Foundation、test-videos.co.uk）；学科图标、底部导航图标、播放器封面与界面元素均为本站手绘 SVG 或纯 CSS，未使用第三方图标库与 UI 框架。
          </li>
          <li>题库、资料库文档（Markdown）、公式速查与页面文案均为本站整理编写的演示内容。</li>
        </ul>
      </section>

      <section class="about-card">
        <h2><AppIcon name="shield" :size="18" /> 免责声明</h2>
        <ul>
          <li>本站为个人非商业性质的学习与娱乐项目，<b>所有内容仅供学习、交流与娱乐使用</b>，不构成任何专业教学建议或商业用途。</li>
          <li>VIP 会员领取、下载 APP 等流程均为本地演示逻辑，不涉及真实支付与收费服务。</li>
          <li>用户发表的评论仅代表其个人观点；请文明发言，不得发布违法或侵权内容。</li>
          <li>因使用或依赖本站内容所产生的任何后果，由使用者自行承担。</li>
        </ul>
      </section>

      <section class="about-card">
        <h2><AppIcon name="tools" :size="18" /> 使用的开源项目</h2>
        <div class="about-stack">
          <div class="about-stack-item">
            <b>Go 标准库</b>
            <span>net/http · embed · encoding/json · crypto 等 — 后端服务</span>
          </div>
          <div class="about-stack-item">
            <b>modernc.org/sqlite</b>
            <span>纯 Go 的 SQLite 驱动（BSD-3-Clause）— 数据持久化，无需 CGO</span>
          </div>
          <div class="about-stack-item">
            <b>Vue 3</b>
            <span>前端框架（MIT License）</span>
          </div>
          <div class="about-stack-item">
            <b>Vue Router 4</b>
            <span>前端路由（MIT License）</span>
          </div>
          <div class="about-stack-item">
            <b>Vite 6</b>
            <span>前端构建工具（MIT License）</span>
          </div>
          <div class="about-stack-item">
            <b>@vitejs/plugin-vue</b>
            <span>Vue 单文件组件编译插件（MIT License）</span>
          </div>
        </div>
        <p class="about-note">
          <AppIcon name="info" :size="14" /> 视频播放器、图标、海报与页面组件均为本站手写实现，未使用第三方 UI 库或图标库。
        </p>
      </section>

      <section class="about-card about-dev">
        <div>
          <h2><AppIcon name="user" :size="18" /> 开发者</h2>
          <p style="margin: 0">邱息 · 个人学习项目</p>
        </div>
        <div class="about-dev-tags">
          <span class="pill">非正常学习 v2.0.0</span>
          <span class="pill pill-ok">仅供学习与娱乐</span>
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.about-page {
  max-width: 860px;
}
.about-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 14px;
}
.about-card {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 18px;
  padding: 20px 22px;
  margin-bottom: 14px;
}
.about-card h2 {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 17px;
  font-weight: 800;
  color: #fff;
  margin-bottom: 12px;
}
.about-card h2 :deep(svg) {
  color: #a9c1ff;
  flex-shrink: 0;
}
.about-card p {
  font-size: 14px;
  color: var(--text-2);
  line-height: 1.8;
  margin-bottom: 10px;
}
.about-card p:last-child {
  margin-bottom: 0;
}
.about-card ul {
  display: flex;
  flex-direction: column;
  gap: 9px;
}
.about-card li {
  position: relative;
  padding-left: 16px;
  font-size: 14px;
  color: var(--text-2);
  line-height: 1.75;
}
.about-card li::before {
  content: '';
  position: absolute;
  left: 2px;
  top: 9px;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--accent);
}
.about-card li b {
  color: #fff;
  font-weight: 800;
}
.about-stack {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 12px;
}
.about-stack-item {
  padding: 12px 14px;
  border-radius: 12px;
  background: var(--bg-2);
  border: 1px solid var(--line);
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.about-stack-item b {
  font-size: 14px;
  font-weight: 800;
  color: #fff;
}
.about-stack-item span {
  font-size: 12.5px;
  color: var(--muted);
  line-height: 1.55;
}
.about-note {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  font-size: 13px !important;
  color: var(--muted) !important;
}
.about-note :deep(svg) {
  flex-shrink: 0;
  margin-top: 4px;
}
.about-dev {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  flex-wrap: wrap;
}
.about-dev h2 {
  margin-bottom: 6px;
}
.about-dev p {
  color: var(--text-2);
}
.about-dev-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
@media (max-width: 900px) {
  .about-card {
    padding: 16px;
    border-radius: 14px;
  }
  .about-stack {
    grid-template-columns: 1fr;
  }
}
</style>
