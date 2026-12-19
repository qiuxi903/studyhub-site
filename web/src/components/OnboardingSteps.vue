<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import { state, setUser, loadHome, toast } from '../store'
import AppIcon from './AppIcon.vue'
import SubjectIcon from './SubjectIcon.vue'

// 注册时的 OOBE（也用于之后调整学习画像）：年级 → 正在学 → 想学什么。
// 父级负责页面外壳与跳转，这里只管三步选择本身。
const props = defineProps({
  initial: { type: Object, default: null },
  submitText: { type: String, default: '开始学习' },
})
const emit = defineEmits(['done', 'skip'])

const step = ref(0)
const grade = ref('')
const learning = ref([])
const goals = ref([])
const saving = ref(false)
const ready = ref(false)

const grades = [
  { id: '初三', desc: '中考冲刺，衔接高中' },
  { id: '高一', desc: '适应高中节奏，打牢基础' },
  { id: '高二', desc: '承上启下，补齐短板' },
  { id: '高三', desc: '高考冲刺，专题突破' },
  { id: '大学', desc: '自主学习，拓展视野' },
  { id: '其他', desc: '按兴趣自由学习' },
]
const steps = ['选择年级', '正在学', '想学什么']

const subjects = computed(() => (state.home && state.home.subjects) || [])
const canNext = computed(() => (step.value === 1 ? learning.value.length > 0 : true))

function pickGrade(id) {
  grade.value = id
  step.value = 1
}

function toggle(list, id) {
  const i = list.indexOf(id)
  if (i >= 0) list.splice(i, 1)
  else if (list.length < 6) list.push(id)
}

function next() {
  if (step.value < 2) step.value++
  else finish(false)
}

function back() {
  if (step.value > 0) step.value--
}

async function finish(skip) {
  if (saving.value) return
  saving.value = true
  try {
    const res = await api('/me/onboarding', {
      method: 'POST',
      body: { grade: skip ? '' : grade.value, learning: skip ? [] : learning.value, goals: skip ? [] : goals.value },
    })
    setUser(res.user)
    toast(skip ? '已跳过，之后可以在「我的 → 学习偏好」里补充' : '设置完成，已记住你的学习目标', 'ok')
    emit(skip ? 'skip' : 'done', res.user)
  } catch (e) {
    toast(e.message || '保存失败，请稍后重试', 'error')
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await loadHome().catch(() => {})
  const u = props.initial || state.user
  if (u) {
    grade.value = u.grade || ''
    learning.value = [...(u.learning || [])]
    goals.value = [...(u.goals || [])]
    if (u.grade) step.value = u.learning && u.learning.length ? 2 : 1
  }
  ready.value = true
})
</script>

<template>
  <div class="onboarding">
    <div v-if="!ready" class="page-loading" style="min-height: 200px"><span class="spinner"></span></div>

    <template v-else>
      <div class="welcome-steps" aria-label="进度">
        <div v-for="(s, i) in steps" :key="s" class="welcome-step" :class="{ active: i === step, done: i < step }" @click="i < step && (step = i)">
          <span class="welcome-step-no"><AppIcon v-if="i < step" name="check" :size="13" :stroke-width="2.8" /><template v-else>{{ i + 1 }}</template></span>{{ s }}
        </div>
      </div>

      <!-- 第 1 步：年级 -->
      <template v-if="step === 0">
        <h2 class="welcome-q">你现在是什么年级？</h2>
        <div class="welcome-grades">
          <button v-for="g in grades" :key="g.id" type="button" class="welcome-grade" :class="{ picked: grade === g.id }" @click="pickGrade(g.id)">
            <b>{{ g.id }}</b>
            <span>{{ g.desc }}</span>
          </button>
        </div>
        <div class="welcome-foot">
          <button type="button" class="btn btn-ghost" :disabled="saving" @click="finish(true)">先跳过</button>
          <button type="button" class="btn btn-primary" :disabled="!grade" @click="step = 1">下一步</button>
        </div>
      </template>

      <!-- 第 2 步：正在学 -->
      <template v-else-if="step === 1">
        <h2 class="welcome-q">你正在学哪些科目？</h2>
        <p class="welcome-sub">最多选 6 科</p>
        <div v-if="subjects.length" class="welcome-subjects">
          <button
            v-for="s in subjects"
            :key="s.id"
            type="button"
            class="welcome-subject"
            :class="{ picked: learning.includes(s.id) }"
            @click="toggle(learning, s.id)"
          >
            <SubjectIcon :subject="s.id" :size="26" />
            <span>{{ s.name }}</span>
          </button>
        </div>
        <div v-else class="empty-state" style="padding: 20px">学科列表加载中…</div>
        <div class="welcome-foot">
          <button type="button" class="btn btn-ghost" @click="back">上一步</button>
          <button type="button" class="btn btn-primary" :disabled="!canNext" @click="next">下一步</button>
        </div>
      </template>

      <!-- 第 3 步：想学 -->
      <template v-else>
        <h2 class="welcome-q">接下来想学好哪些科目？</h2>
        <p class="welcome-sub">可以和正在学的一样，也可以留空</p>
        <div v-if="subjects.length" class="welcome-subjects">
          <button
            v-for="s in subjects"
            :key="s.id"
            type="button"
            class="welcome-subject"
            :class="{ picked: goals.includes(s.id) }"
            @click="toggle(goals, s.id)"
          >
            <SubjectIcon :subject="s.id" :size="26" />
            <span>{{ s.name }}</span>
          </button>
        </div>
        <div v-else class="empty-state" style="padding: 20px">学科列表加载中…</div>
        <div class="welcome-foot">
          <button type="button" class="btn btn-ghost" :disabled="saving" @click="back">上一步</button>
          <button type="button" class="btn btn-primary" :disabled="saving" @click="finish(false)">
            <span v-if="saving" class="spinner" style="width: 15px; height: 15px; border-width: 2px"></span>
            {{ saving ? '保存中…' : submitText }}
          </button>
        </div>
      </template>
    </template>
  </div>
</template>
