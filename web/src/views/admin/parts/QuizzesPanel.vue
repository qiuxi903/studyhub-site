<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { api } from '../../../api'
import { toast } from '../../../store'
import AppIcon from '../../../components/AppIcon.vue'
import SubjectIcon from '../../../components/SubjectIcon.vue'
import Modal from './Modal.vue'

// 题库管理：新建 / 编辑 / 隐藏 / 删除 / 恢复内置。题目可挂在知识点下作为随堂练习。
const emit = defineEmits(['changed'])
const letters = ['A', 'B', 'C', 'D', 'E', 'F']
const items = ref([])
const subjects = ref([])
const topics = ref([])
const loading = ref(true)
const error = ref('')
const filter = reactive({ q: '', subject: '' })
const editing = ref(null)
const saving = ref(false)
const form = reactive({ id: '', subject: '', topic: '', stem: '', options: ['', '', '', ''], answer: 0, explain: '', hidden: false })

const filtered = computed(() => items.value)
const topicOptions = computed(() => topics.value.filter((t) => t.subject === form.subject))
const subjectName = computed(() => {
  const m = {}
  for (const s of subjects.value) m[s.id] = s.name
  return (id) => m[id] || id
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    const p = new URLSearchParams()
    if (filter.q) p.set('q', filter.q)
    if (filter.subject) p.set('subject', filter.subject)
    const res = await api('/admin/quizzes?' + p.toString())
    items.value = res.items || []
    if (!subjects.value.length) {
      subjects.value = (await api('/admin/subjects')).items || []
      topics.value = (await api('/admin/topics?size=200')).items || []
    }
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

let timer = null
watch(
  () => [filter.q, filter.subject],
  () => {
    if (timer) clearTimeout(timer)
    timer = setTimeout(load, filter.q ? 300 : 0)
  }
)

function startNew() {
  Object.assign(form, { id: '', subject: subjects.value[0] ? subjects.value[0].id : '', topic: '', stem: '', options: ['', '', '', ''], answer: 0, explain: '', hidden: false })
  editing.value = { isNew: true }
}

function startEdit(row) {
  const q = row.quiz
  Object.assign(form, {
    id: q.id, subject: q.subject, topic: q.topic || '', stem: q.stem, options: [...(q.options || [])], answer: q.answer, explain: q.explain || '', hidden: !!q.hidden,
  })
  while (form.options.length < 2) form.options.push('')
  editing.value = row
}

async function save() {
  if (saving.value) return
  // 丢弃空选项时保持正确答案的下标对应
  const options = []
  let answer = -1
  form.options.forEach((o, i) => {
    const v = o.trim()
    if (!v) return
    if (i === form.answer) answer = options.length
    options.push(v)
  })
  if (!form.stem.trim()) {
    toast('请填写题干')
    return
  }
  if (options.length < 2) {
    toast('至少需要 2 个选项')
    return
  }
  if (answer < 0) {
    toast('请选择正确的答案选项')
    return
  }
  saving.value = true
  try {
    const body = { id: form.id.trim(), subject: form.subject, topic: form.topic, stem: form.stem.trim(), options, answer, explain: form.explain.trim(), hidden: form.hidden }
    if (editing.value.isNew) {
      await api('/admin/quizzes', { method: 'POST', body })
      toast('题目已创建', 'ok')
    } else {
      await api('/admin/quizzes/' + form.id, { method: 'PUT', body })
      toast('题目已保存', 'ok')
    }
    editing.value = null
    await load()
    emit('changed')
  } catch (e) {
    toast(e.message || '保存失败', 'error')
  } finally {
    saving.value = false
  }
}

async function remove(row) {
  try {
    await api('/admin/quizzes/' + row.quiz.id, { method: 'DELETE' })
    toast('题目已删除', 'ok')
    await load()
    emit('changed')
  } catch (e) {
    toast(e.message || '删除失败', 'error')
  }
}

async function restore(row) {
  try {
    await api(`/admin/quizzes/${row.quiz.id}/restore`, { method: 'POST' })
    toast('已恢复为内置题目', 'ok')
    await load()
    emit('changed')
  } catch (e) {
    toast(e.message || '恢复失败', 'error')
  }
}

onMounted(load)
</script>

<template>
  <div class="adm-card">
    <div class="adm-card-head">
      <h2>题目 <span class="muted-text">共 {{ items.length }} 道</span></h2>
      <div class="adm-toolbar wrap">
        <label class="adm-search">
          <AppIcon name="search" :size="15" />
          <input v-model="filter.q" type="search" placeholder="搜索题干 / 选项 / ID" aria-label="搜索题目" />
        </label>
        <select v-model="filter.subject" class="input input-sm adm-select">
          <option value="">全部学科</option>
          <option v-for="s in subjects" :key="s.id" :value="s.id">{{ s.name }}</option>
        </select>
        <button type="button" class="btn btn-primary btn-sm" @click="startNew"><AppIcon name="plus" :size="15" /> 新建题目</button>
      </div>
    </div>

    <div v-if="loading && !items.length" class="adm-empty small"><span class="spinner"></span></div>
    <div v-else-if="error" class="adm-empty"><AppIcon name="wifi" :size="26" /><p>{{ error }}</p><button class="btn btn-primary btn-sm" type="button" @click="load">重试</button></div>
    <div v-else-if="!filtered.length" class="adm-empty"><AppIcon name="quiz" :size="26" /><p>没有匹配的题目</p></div>

    <div v-else class="adm-table-wrap">
      <table class="adm-table">
        <thead>
          <tr>
            <th>题目</th>
            <th>归属</th>
            <th>答案</th>
            <th>状态</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in filtered" :key="row.quiz.id">
            <td>
              <span class="adm-entity">
                <SubjectIcon :subject="row.quiz.subject" :size="24" />
                <b class="adm-clamp">{{ row.quiz.stem }}</b>
                <small class="adm-clamp">{{ row.quiz.id }} · {{ (row.quiz.options || []).length }} 个选项</small>
              </span>
            </td>
            <td>{{ subjectName(row.quiz.subject) }}<small class="adm-sub">{{ row.topicName || '未绑定知识点' }}</small></td>
            <td><span class="adm-badge ok">{{ letters[row.quiz.answer] }}</span></td>
            <td>
              <span v-if="row.quiz.hidden" class="adm-badge bad">已隐藏</span>
              <span v-if="row.edited" class="adm-badge warn">已修改</span>
              <span v-if="!row.inBase" class="adm-badge">新建</span>
            </td>
            <td class="col-actions">
              <button type="button" class="btn btn-ghost btn-sm" @click="startEdit(row)">编辑</button>
              <button v-if="row.edited && row.inBase" type="button" class="btn btn-ghost btn-sm" @click="restore(row)">恢复内置</button>
              <button type="button" class="btn btn-danger btn-sm" @click="remove(row)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Modal :open="!!editing" :title="editing && editing.isNew ? '新建题目' : '编辑题目'" @close="editing = null">
      <div class="adm-form">
        <div class="adm-two-col">
          <label class="adm-field"><span>学科</span>
            <select v-model="form.subject" class="input adm-select" @change="form.topic = ''">
              <option v-for="s in subjects" :key="s.id" :value="s.id">{{ s.name }}</option>
            </select>
          </label>
          <label class="adm-field"><span>绑定知识点（选填）</span>
            <select v-model="form.topic" class="input adm-select">
              <option value="">不绑定（仅出现在题库）</option>
              <option v-for="t in topicOptions" :key="t.id" :value="t.id">{{ t.name }}</option>
            </select>
          </label>
        </div>
        <label class="adm-field"><span>题干</span><textarea v-model="form.stem" class="input" rows="3" maxlength="500"></textarea></label>
        <div class="adm-field">
          <span>选项（点击左侧圆点设为正确答案）</span>
          <div v-for="(o, i) in form.options" :key="i" class="adm-point-row">
            <button type="button" class="adm-answer" :class="{ on: form.answer === i }" :aria-label="'设为正确答案 ' + letters[i]" @click="form.answer = i">{{ letters[i] }}</button>
            <input v-model="form.options[i]" class="input input-sm" type="text" maxlength="200" />
            <button type="button" class="icon-btn" aria-label="删除选项" :disabled="form.options.length <= 2" @click="form.options.splice(i, 1); form.answer = Math.min(form.answer, form.options.length - 1)"><AppIcon name="close" :size="15" /></button>
          </div>
          <button type="button" class="btn btn-ghost btn-sm" :disabled="form.options.length >= 6" @click="form.options.push('')"><AppIcon name="plus" :size="14" /> 添加选项</button>
        </div>
        <label class="adm-field"><span>解析</span><textarea v-model="form.explain" class="input" rows="3" maxlength="1000"></textarea></label>
        <label class="adm-check"><input v-model="form.hidden" type="checkbox" /> 隐藏该题（前台不可见）</label>
      </div>
      <template #foot>
        <button type="button" class="btn btn-ghost" @click="editing = null">取消</button>
        <button type="button" class="btn btn-primary" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
      </template>
    </Modal>
  </div>
</template>
