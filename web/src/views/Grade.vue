<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api'
import AppIcon from '../components/AppIcon.vue'
import SubjectIcon from '../components/SubjectIcon.vue'
import { fmtTime, fmtCount } from '../utils'

const route = useRoute()
const data = ref(null)
const loading = ref(true)
const error = ref('')

const gradeTabs = [
  { id: 'grade1', name: '高一', icon: 'sprout' },
  { id: 'grade2', name: '高二', icon: 'leaf' },
  { id: 'grade3', name: '高三', icon: 'tree' },
  { id: 'gaokao', name: '高考专题', icon: 'target' },
]

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await api('/grades/' + route.params.id)
  } catch (e) {
    error.value = e.message || '加载失败'
    data.value = null
  } finally {
    loading.value = false
  }
}

const grade = computed(() => data.value?.grade)
const groups = computed(() => data.value?.groups || [])

onMounted(load)
watch(() => route.params.id, load)
</script>

<template>
  <div class="page">
    <div class="container">
      <div class="chip-row" style="margin-bottom: 16px">
        <router-link
          v-for="g in gradeTabs"
          :key="g.id"
          :to="'/c/' + g.id"
          class="chip"
          :class="{ active: route.params.id === g.id }"
        ><AppIcon :name="g.icon" :size="14" /> {{ g.name }}</router-link>
      </div>

      <div v-if="loading" class="page-loading"><span class="spinner"></span></div>

      <div v-else-if="error || !grade" class="empty-state">
        <div class="empty-icon"><AppIcon name="info" :size="28" /></div>
        <div class="empty-title">{{ error || '专题不存在' }}</div>
        <router-link to="/" class="btn btn-primary">回首页</router-link>
      </div>

      <template v-else>
        <section class="page-hero">
          <div class="page-hero-inner">
            <span class="page-kicker"><AppIcon :name="grade.icon" :size="13" /> {{ grade.name }}</span>
            <h1 class="page-title">{{ grade.name }} · 知识点专题</h1>
            <p class="page-desc">{{ grade.desc }} · 共收录 {{ data.total }} 个知识点</p>
            <div class="grade-quick">
              <router-link to="/courses" class="btn btn-ghost btn-sm">按学科看课程</router-link>
              <router-link :to="{ path: '/quiz' }" class="btn btn-ghost btn-sm">去题库自测</router-link>
              <router-link to="/tools" class="btn btn-ghost btn-sm">公式速查</router-link>
            </div>
          </div>
        </section>

        <div v-if="!groups.length" class="empty-state">
          <div class="empty-icon"><AppIcon name="folder" :size="28" /></div>
          <div class="empty-title">该专题暂无内容</div>
        </div>

        <section v-for="grp in groups" :key="grp.subject.id" class="grade-group">
          <div class="section-head">
            <div class="grade-group-title">
              <SubjectIcon :subject="grp.subject.id" :size="34" class="grade-sub-icon" />
              <div>
                <h2 class="section-title" style="font-size: 17px">{{ grp.subject.name }}</h2>
                <p class="section-sub">{{ grp.topics.length }} 个知识点</p>
              </div>
            </div>
            <router-link :to="'/subject/' + grp.subject.id" class="section-more">
              查看学科 <AppIcon name="chevronRight" :size="14" />
            </router-link>
          </div>
          <div class="topic-cards">
            <router-link v-for="t in grp.topics" :key="t.id" :to="'/topic/' + t.id" class="topic-card">
              <div class="topic-card-top">
                <span class="topic-card-name">{{ t.name }}</span>
                <span v-if="t.hot" class="pill pill-hot"><AppIcon name="fire" :size="12" /> 热门</span>
              </div>
              <p class="topic-card-brief">{{ t.brief }}</p>
              <div class="topic-card-meta">
                <span><AppIcon name="play" :size="13" /> {{ fmtTime(t.duration) }}</span>
                <span><AppIcon name="eye" :size="13" /> {{ fmtCount(t.views) }}</span>
              </div>
            </router-link>
          </div>
        </section>
      </template>
    </div>
  </div>
</template>

<style scoped>
.grade-quick {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: 14px;
}
.grade-group {
  margin-bottom: 26px;
}
.grade-group-title {
  display: flex;
  align-items: center;
  gap: 10px;
}
.grade-sub-icon {
  width: 34px;
  height: 34px;
  flex-shrink: 0;
}
</style>
