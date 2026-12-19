<script setup>
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../api'
import AppIcon from '../../components/AppIcon.vue'
import SubjectsPanel from './parts/SubjectsPanel.vue'
import TopicsPanel from './parts/TopicsPanel.vue'
import QuizzesPanel from './parts/QuizzesPanel.vue'
import FormulasPanel from './parts/FormulasPanel.vue'
import LibraryPanel from './parts/LibraryPanel.vue'
import AdsPanel from './parts/AdsPanel.vue'

// 内容管理：学科 / 知识点 / 题库 / 公式 / 资料 / 广告位。内置内容可改可删，都能一键恢复。
const route = useRoute()
const router = useRouter()

const tabs = [
  { key: 'subjects', label: '学科', icon: 'tag' },
  { key: 'topics', label: '知识点', icon: 'book' },
  { key: 'quizzes', label: '题库', icon: 'quiz' },
  { key: 'formulas', label: '公式速查', icon: 'sigma' },
  { key: 'library', label: '资料库', icon: 'folder' },
  { key: 'ads', label: '广告位', icon: 'image' },
]
const summary = ref(null)
const current = ref(tabs.some((t) => t.key === route.params.tab) ? route.params.tab : 'subjects')

watch(
  () => route.params.tab,
  (v) => {
    if (tabs.some((t) => t.key === v)) current.value = v
  }
)

function go(key) {
  if (key !== route.params.tab) router.replace('/admin/content/' + key)
}

async function loadSummary() {
  try {
    summary.value = await api('/admin/content/summary')
  } catch {
    /* 概览失败不影响管理 */
  }
}

onMounted(loadSummary)
</script>

<template>
  <div>
    <div v-if="summary" class="adm-summary">
      <span>学科 <b>{{ summary.subjects }}</b></span>
      <span>知识点 <b>{{ summary.topics }}</b></span>
      <span>题目 <b>{{ summary.quizzes }}</b></span>
      <span>公式 <b>{{ summary.formulas }}</b></span>
      <span>资料 <b>{{ summary.library }}</b></span>
      <span>广告位 <b>{{ summary.ads }}</b></span>
      <span class="muted-text">· 已修改 {{ Object.values(summary.edited || {}).reduce((a, b) => a + b, 0) }} 项，已隐藏 {{ (summary.hidden || {}).topics || 0 }} 个知识点 / {{ (summary.hidden || {}).quizzes || 0 }} 道题</span>
    </div>

    <div class="adm-tabs" role="tablist">
      <button v-for="t in tabs" :key="t.key" type="button" :class="{ active: current === t.key }" @click="go(t.key)">
        <AppIcon :name="t.icon" :size="15" /> {{ t.label }}
      </button>
    </div>

    <SubjectsPanel v-if="current === 'subjects'" @changed="loadSummary" />
    <TopicsPanel v-else-if="current === 'topics'" @changed="loadSummary" />
    <QuizzesPanel v-else-if="current === 'quizzes'" @changed="loadSummary" />
    <FormulasPanel v-else-if="current === 'formulas'" @changed="loadSummary" />
    <LibraryPanel v-else-if="current === 'library'" @changed="loadSummary" />
    <AdsPanel v-else-if="current === 'ads'" @changed="loadSummary" />
  </div>
</template>
