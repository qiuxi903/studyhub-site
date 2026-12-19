<script setup>
import { computed, reactive, ref } from 'vue'
import { api } from '../api'
import { state, toast } from '../store'
import { localWrong } from '../localdata'
import AppIcon from './AppIcon.vue'

const props = defineProps({
  quizzes: { type: Array, default: () => [] },
  subject: { type: String, default: '' },
  // 错题本重练模式：答对的题会从错题本移除
  wrongMode: { type: Boolean, default: false },
})

const emit = defineEmits(['graded', 'reset'])

const answers = reactive({})
const result = ref(null)
const submitting = ref(false)
const error = ref('')
const letters = ['A', 'B', 'C', 'D', 'E', 'F']

const answeredCount = computed(() => props.quizzes.filter((q) => answers[q.id] !== undefined).length)
const allAnswered = computed(() => props.quizzes.length > 0 && answeredCount.value === props.quizzes.length)

function choose(q, idx) {
  if (result.value) return
  answers[q.id] = idx
}

async function submit() {
  if (result.value || submitting.value) return
  if (!allAnswered.value) {
    toast('还有题目没有作答')
    return
  }
  submitting.value = true
  error.value = ''
  try {
    const payload = { answers: { ...answers } }
    const subject = props.subject || props.quizzes[0]?.subject || ''
    if (subject) payload.subject = subject
    if (props.wrongMode) payload.wrongMode = true
    const data = await api('/quizzes/grade', { method: 'POST', body: payload })
    result.value = data
    emit('graded', data)
    // 登录用户由服务端写错题本；游客记在本机，登录后合并
    if (!state.user) {
      if (props.wrongMode) localWrong.remove(data.correctIds || [])
      else localWrong.add(data.wrongIds || [])
    }
    if (props.wrongMode && data.correct) toast(`已移除 ${data.correct} 道错题`, 'ok')
    else if (data.attempt) toast(data.wrong ? '成绩已记录，错题已加入错题本' : '成绩已记录到「我的」', 'ok')
    else if (!state.user) toast('登录后可保存答题记录与平均分')
  } catch (e) {
    error.value = e.message || '交卷失败，请稍后重试'
    toast(error.value, 'error')
  } finally {
    submitting.value = false
  }
}

function reset() {
  for (const k of Object.keys(answers)) delete answers[k]
  result.value = null
  error.value = ''
  emit('reset')
}

const ring = computed(() => {
  const r = 40
  const c = 2 * Math.PI * r
  const score = (result.value && result.value.score) || 0
  return { r, c, offset: c * (1 - Math.max(0, Math.min(100, score)) / 100) }
})

function optionClass(q, idx, d) {
  if (!d) return { chosen: answers[q.id] === idx }
  const isAnswer = idx === d.answer
  const isChosen = idx === d.chosen
  return {
    correct: isAnswer,
    wrong: isChosen && !isAnswer,
    disabled: true,
  }
}
</script>

<template>
  <div class="quiz-runner">
    <div v-if="!quizzes.length" class="empty-state" style="padding: 28px 10px">
      <div class="empty-icon"><AppIcon name="quiz" :size="26" /></div>
      <div class="empty-title">本节暂无随堂练习</div>
      <router-link to="/quiz" class="btn btn-ghost btn-sm">去题库刷题</router-link>
    </div>

    <!-- 结果视图 -->
    <div v-else-if="result" class="quiz-result">
      <div class="quiz-score-card">
        <div class="score-ring">
          <svg viewBox="0 0 92 92">
            <circle class="ring-bg" cx="46" cy="46" :r="ring.r" fill="none" stroke-width="8" />
            <circle
              class="ring-fg"
              cx="46"
              cy="46"
              :r="ring.r"
              fill="none"
              stroke-width="8"
              :stroke-dasharray="ring.c"
              :stroke-dashoffset="ring.offset"
            />
          </svg>
          <div class="score-ring-num"><b>{{ result.score }}</b><span>得分</span></div>
        </div>
        <div class="quiz-score-info">
          <h3>{{ result.score >= 90 ? '太强了！' : result.score >= 60 ? '不错，继续加油' : '别灰心，看看解析再来一次' }}</h3>
          <p>共 {{ result.total }} 题，答对 {{ result.correct }} 题，答错 {{ result.wrong }} 题</p>
          <div class="quiz-score-actions">
            <button class="btn btn-primary btn-sm" type="button" @click="reset">
              <AppIcon name="retry" :size="15" /> 再做一次
            </button>
            <slot name="result-actions" />
          </div>
        </div>
      </div>

      <div v-for="(d, qi) in result.details" :key="d.id" class="quiz-q">
        <div class="quiz-q-head">
          <span class="quiz-q-no">第 {{ qi + 1 }} 题</span>
          <span class="pill" :class="d.correct ? 'pill-ok' : 'pill-hot'"><AppIcon :name="d.correct ? 'checkCircle' : 'xCircle'" :size="13" /> {{ d.correct ? '回答正确' : '回答错误' }}</span>
        </div>
        <div class="quiz-stem">{{ d.stem }}</div>
        <div class="quiz-options">
          <div
            v-for="(opt, oi) in d.options"
            :key="oi"
            class="quiz-opt disabled"
            :class="optionClass({ id: d.id }, oi, d)"
          >
            <span class="opt-letter">{{ letters[oi] }}</span>
            <span>{{ opt }}</span>
          </div>
        </div>
        <div class="quiz-explain">
          <b>正确答案：{{ letters[d.answer] }}.</b> {{ d.explain }}
        </div>
      </div>
    </div>

    <!-- 答题视图 -->
    <template v-else>
      <div v-for="(q, qi) in quizzes" :key="q.id" class="quiz-q">
        <div class="quiz-q-head">
          <span class="quiz-q-no">第 {{ qi + 1 }} 题</span>
          <span>单选题</span>
        </div>
        <div class="quiz-stem">{{ q.stem }}</div>
        <div class="quiz-options">
          <button
            v-for="(opt, oi) in q.options"
            :key="oi"
            type="button"
            class="quiz-opt"
            :class="{ chosen: answers[q.id] === oi }"
            @click="choose(q, oi)"
          >
            <span class="opt-letter">{{ letters[oi] }}</span>
            <span>{{ opt }}</span>
          </button>
        </div>
      </div>

      <div v-if="error" class="form-error">{{ error }}</div>

      <div class="quiz-footer">
        <span class="quiz-progress-text">已作答 {{ answeredCount }} / {{ quizzes.length }} 题</span>
        <button class="btn btn-primary" type="button" :disabled="submitting || !allAnswered" @click="submit">
          <span v-if="submitting" class="spinner" style="width: 15px; height: 15px; border-width: 2px"></span>
          {{ submitting ? '判分中…' : '交卷并查看解析' }}
        </button>
      </div>
    </template>
  </div>
</template>
