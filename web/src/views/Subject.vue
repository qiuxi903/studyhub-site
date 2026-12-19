<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import AppIcon from '../components/AppIcon.vue'
import SubjectIcon from '../components/SubjectIcon.vue'
import { fmtTime, fmtCount } from '../utils'

const route = useRoute()
const router = useRouter()
const subject = ref(null)
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const res = await api('/subjects/' + route.params.id)
    subject.value = res.subject
  } catch (e) {
    error.value = e.message || '加载失败'
    subject.value = null
  } finally {
    loading.value = false
  }
}

const heroBg = computed(() => {
  const c = subject.value?.color || ['#5b8cff', '#5b8cff']
  return c[1]
})

const mainTopics = computed(() => subject.value?.topics || [])
const extraTopics = computed(() => subject.value?.extra || [])
const totalCount = computed(() => mainTopics.value.length + extraTopics.value.length)

function start() {
  const first = mainTopics.value[0] || extraTopics.value[0]
  if (first) router.push('/topic/' + first.id)
}

onMounted(load)
watch(() => route.params.id, load)
</script>

<template>
  <div class="page">
    <div class="container">
      <router-link to="/" class="back-link"><AppIcon name="chevronLeft" :size="16" /> 返回首页</router-link>

      <div v-if="loading" class="page-loading"><span class="spinner"></span></div>

      <div v-else-if="error || !subject" class="empty-state">
        <div class="empty-icon"><AppIcon name="info" :size="28" /></div>
        <div class="empty-title">{{ error || '学科不存在' }}</div>
        <router-link to="/" class="btn btn-primary">回首页</router-link>
      </div>

      <template v-else>
        <section class="subject-hero" :style="{ background: heroBg }">
          <div class="subject-hero-glow"></div>
          <div class="subject-hero-main">
            <SubjectIcon :subject="subject.id" :size="76" class="subject-hero-glyph" />
            <div>
              <h1>{{ subject.name }}</h1>
              <p>{{ subject.intro }}</p>
            </div>
          </div>
          <div class="subject-hero-side">
            <div class="subject-hero-num"><b>{{ totalCount }}</b><span>知识点</span></div>
            <div class="subject-hero-num"><b>{{ mainTopics.length }}</b><span>核心词条</span></div>
            <button class="btn btn-white" type="button" @click="start">
              <AppIcon name="play" :size="15" /> 开始学习
            </button>
          </div>
        </section>

        <section style="margin-bottom: 26px">
          <div class="section-head">
            <div>
              <h2 class="section-title">核心知识点</h2>
              <p class="section-sub">按高中教材顺序整理，点击进入视频精讲</p>
            </div>
          </div>
          <div class="topic-cards">
            <router-link v-for="t in mainTopics" :key="t.id" :to="'/topic/' + t.id" class="topic-card">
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

        <section v-if="extraTopics.length" style="margin-bottom: 26px">
          <div class="section-head">
            <div>
              <h2 class="section-title">专题突破</h2>
              <p class="section-sub">高频重难点单独成课，建议配合对应章节一起看</p>
            </div>
          </div>
          <div class="topic-cards">
            <router-link v-for="t in extraTopics" :key="t.id" :to="'/topic/' + t.id" class="topic-card">
              <div class="topic-card-top">
                <span class="topic-card-name">{{ t.icon ? t.icon + ' ' : '' }}{{ t.name }}</span>
                <span class="pill pill-accent">专题</span>
              </div>
              <p class="topic-card-brief">{{ t.brief }}</p>
              <div class="topic-card-meta">
                <span><AppIcon name="play" :size="13" /> {{ fmtTime(t.duration) }}</span>
                <span><AppIcon name="eye" :size="13" /> {{ fmtCount(t.views) }}</span>
              </div>
            </router-link>
          </div>
        </section>

        <section class="subject-cta card">
          <div>
            <b style="font-size: 16px; font-weight: 800">学完知识点，来题库检验一下</b>
            <p style="font-size: 13px; color: var(--muted); margin-top: 4px">「{{ subject.name }}」配套单选题，答完即出解析，登录自动记录成绩。</p>
          </div>
          <div style="display: flex; gap: 10px; flex-wrap: wrap">
            <router-link :to="{ path: '/quiz', query: { subject: subject.id } }" class="btn btn-primary">学科刷题</router-link>
            <router-link to="/library" class="btn btn-ghost">配套资料</router-link>
          </div>
        </section>
      </template>
    </div>
  </div>
</template>

<style scoped>
.subject-hero {
  position: relative;
  overflow: hidden;
  border-radius: 24px;
  padding: 30px;
  margin-bottom: 26px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  flex-wrap: wrap;
  color: #fff;
  box-shadow: 0 18px 40px rgba(0, 0, 0, 0.35);
}
.subject-hero-glow {
  position: absolute;
  inset: 0;
  background: rgba(0, 0, 0, 0.12);
  pointer-events: none;
}
.subject-hero-main {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  gap: 16px;
  min-width: 0;
}
.subject-hero-glyph {
  width: 76px;
  height: 76px;
  flex-shrink: 0;
  filter: drop-shadow(0 8px 16px rgba(0, 0, 0, 0.22));
}
.subject-hero h1 {
  font-size: 30px;
  font-weight: 900;
  letter-spacing: 0.5px;
  line-height: 1.25;
  text-shadow: 0 2px 10px rgba(0, 0, 0, 0.25);
}
.subject-hero p {
  font-size: 14px;
  opacity: 0.92;
  margin-top: 4px;
  max-width: 480px;
  line-height: 1.6;
}
.subject-hero-side {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  gap: 18px;
  flex-wrap: wrap;
}
.subject-hero-num {
  text-align: center;
  padding: 8px 14px;
  border-radius: 14px;
  background: rgba(0, 0, 0, 0.18);
  backdrop-filter: blur(6px);
}
.subject-hero-num b {
  display: block;
  font-size: 22px;
  font-weight: 900;
  line-height: 1.15;
}
.subject-hero-num span {
  font-size: 11.5px;
  opacity: 0.85;
}
.subject-cta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  padding: 20px 22px;
  margin-bottom: 10px;
}
@media (max-width: 900px) {
  .subject-hero {
    padding: 20px 18px;
    border-radius: 18px;
    margin-bottom: 18px;
  }
  .subject-hero h1 {
    font-size: 23px;
  }
  .subject-hero-glyph {
    width: 58px;
    height: 58px;
  }
  .subject-hero-num {
    padding: 6px 10px;
  }
  .subject-hero-num b {
    font-size: 18px;
  }
  .subject-cta {
    padding: 16px;
  }
}
</style>
