<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { api } from '../../../api'
import { toast } from '../../../store'
import AppIcon from '../../../components/AppIcon.vue'
import SubjectIcon from '../../../components/SubjectIcon.vue'
import Modal from './Modal.vue'

// 知识点管理：新建 / 编辑（含要点与时间点、B 站视频解析）/ 隐藏 / 删除 / 恢复内置。
const emit = defineEmits(['changed'])
const grades = [
  { id: 'grade1', name: '高一' },
  { id: 'grade2', name: '高二' },
  { id: 'grade3', name: '高三' },
  { id: 'gaokao', name: '高考专题' },
]
const letters = ['A', 'B', 'C', 'D', 'E', 'F']

const items = ref([])
const total = ref(0)
const page = ref(1)
const subjects = ref([])
const loading = ref(true)
const error = ref('')
const filter = reactive({ q: '', subject: '' })

const editing = ref(null)
const saving = ref(false)
const resolving = ref(false)
const biliInfo = ref(null)
const form = reactive({
  id: '', subject: '', name: '', icon: '', brief: '', grades: [], featured: false, hot: false, hidden: false,
  points: [], bvid: '', video: '', duration: 0, list: 'extra',
})

const subjectName = computed(() => {
  const m = {}
  for (const s of subjects.value) m[s.id] = s.name
  return (id) => m[id] || id
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    const p = new URLSearchParams({ page: page.value, size: 50 })
    if (filter.q) p.set('q', filter.q)
    if (filter.subject) p.set('subject', filter.subject)
    const res = await api('/admin/topics?' + p.toString())
    items.value = res.items || []
    total.value = res.total
    if (!subjects.value.length) subjects.value = (await api('/admin/subjects')).items || []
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
    timer = setTimeout(() => {
      page.value = 1
      load()
    }, filter.q ? 300 : 0)
  }
)

function blank() {
  Object.assign(form, {
    id: '', subject: subjects.value[0] ? subjects.value[0].id : '', name: '', icon: '', brief: '', grades: [], featured: false, hot: false, hidden: false,
    points: [{ text: '', t: 0 }], bvid: '', video: '', duration: 0, list: 'extra', useBili: true,
  })
  biliInfo.value = null
}

function startNew() {
  blank()
  editing.value = { isNew: true }
}

async function startEdit(row) {
  try {
    const res = await api('/admin/topics/' + row.id)
    const t = res.topic
    Object.assign(form, {
      id: t.id, subject: t.subject, name: t.name, icon: t.icon || '', brief: t.brief || '', grades: [...(t.grades || [])],
      featured: !!t.featured, hot: !!t.hot, hidden: !!t.hidden,
      points: (t.points || []).map((p) => ({ text: p.text, t: p.t || 0 })),
      bvid: t.bvid || '', video: t.bvid ? '' : t.video || '', duration: t.duration || 0, list: 'extra', useBili: !!t.bvid || !t.video,
    })
    if (!form.points.length) form.points.push({ text: '', t: 0 })
    biliInfo.value = t.bvid && t.videoTitle ? { title: t.videoTitle, author: t.videoAuthor, pic: t.cover, duration: t.duration } : null
    editing.value = { ...row, base: res.base }
  } catch (e) {
    toast(e.message || '加载失败', 'error')
  }
}

function addPoint() {
  form.points.push({ text: '', t: 0 })
}

async function resolveBili() {
  if (!form.bvid.trim() || resolving.value) return
  resolving.value = true
  try {
    const res = await api('/admin/topics/bili', { method: 'POST', body: { bvid: form.bvid.trim() } })
    biliInfo.value = res.info
    if (res.info && res.info.duration && !form.duration) form.duration = res.info.duration
  } catch (e) {
    biliInfo.value = null
    toast(e.message || '解析失败', 'error')
  } finally {
    resolving.value = false
  }
}

async function save() {
  if (saving.value) return
  if (!form.name.trim()) {
    toast('请填写知识点名称')
    return
  }
  if (!form.subject) {
    toast('请选择所属学科')
    return
  }
  const points = form.points.filter((p) => p.text.trim()).map((p) => ({ text: p.text.trim(), t: Number(p.t) || 0 }))
  saving.value = true
  try {
    const body = {
      id: form.id.trim(), subject: form.subject, name: form.name.trim(), icon: form.icon.trim(), brief: form.brief.trim(), grades: form.grades,
      featured: form.featured, hot: form.hot, hidden: form.hidden, points, bvid: form.bvid.trim(),
      video: form.bvid.trim() ? '' : form.video.trim(), duration: Number(form.duration) || 0, list: form.list,
    }
    if (editing.value.isNew) {
      await api('/admin/topics', { method: 'POST', body })
      toast('知识点已创建', 'ok')
    } else {
      await api('/admin/topics/' + form.id, { method: 'PUT', body })
      toast('知识点已保存，已立即生效', 'ok')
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
    await api('/admin/topics/' + row.id, { method: 'DELETE' })
    toast('知识点及其随堂练习已删除', 'ok')
    await load()
    emit('changed')
  } catch (e) {
    toast(e.message || '删除失败', 'error')
  }
}

async function restore(row) {
  try {
    await api(`/admin/topics/${row.id}/restore`, { method: 'POST' })
    toast('已恢复为内置内容', 'ok')
    await load()
    emit('changed')
  } catch (e) {
    toast(e.message || '恢复失败', 'error')
  }
}

function fmtDur(sec) {
  const s = Number(sec) || 0
  const m = Math.floor(s / 60)
  return `${m}:${String(s % 60).padStart(2, '0')}`
}

onMounted(load)
</script>

<template>
  <div class="adm-card">
    <div class="adm-card-head">
      <h2>知识点 <span class="muted-text">共 {{ total }} 个</span></h2>
      <div class="adm-toolbar wrap">
        <label class="adm-search">
          <AppIcon name="search" :size="15" />
          <input v-model="filter.q" type="search" placeholder="搜索名称 / 简介 / ID" aria-label="搜索知识点" />
        </label>
        <select v-model="filter.subject" class="input input-sm adm-select">
          <option value="">全部学科</option>
          <option v-for="s in subjects" :key="s.id" :value="s.id">{{ s.name }}</option>
        </select>
        <button type="button" class="btn btn-primary btn-sm" @click="startNew"><AppIcon name="plus" :size="15" /> 新建知识点</button>
      </div>
    </div>

    <div v-if="loading && !items.length" class="adm-empty small"><span class="spinner"></span></div>
    <div v-else-if="error" class="adm-empty"><AppIcon name="wifi" :size="26" /><p>{{ error }}</p><button class="btn btn-primary btn-sm" type="button" @click="load">重试</button></div>
    <div v-else-if="!items.length" class="adm-empty"><AppIcon name="book" :size="26" /><p>没有匹配的知识点</p></div>

    <div v-else class="adm-table-wrap">
      <table class="adm-table">
        <thead>
          <tr>
            <th>知识点</th>
            <th>时长</th>
            <th>数据</th>
            <th>状态</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="t in items" :key="t.id">
            <td>
              <span class="adm-entity">
                <SubjectIcon :subject="t.subject" :size="26" />
                <b>{{ t.icon ? t.icon + ' ' : '' }}{{ t.name }}</b>
                <small class="adm-clamp">{{ subjectName(t.subject) }} · {{ t.id }} · {{ t.grades && t.grades.length ? t.grades.join('/') : '未分年级' }} · {{ t.pointsCount }} 个要点</small>
              </span>
            </td>
            <td class="nowrap">{{ fmtDur(t.duration) }}<small class="adm-sub">{{ t.bvid || (t.videoSource === 'bilibili' ? 'B站' : '本地') }}</small></td>
            <td class="nowrap">{{ t.views }} 播放<small class="adm-sub">{{ t.favorites }} 收藏 · {{ t.comments }} 评论</small></td>
            <td>
              <span v-if="t.hidden" class="adm-badge bad">已隐藏</span>
              <span v-if="t.featured" class="adm-badge accent">专题</span>
              <span v-if="t.hot" class="adm-badge gold">热门</span>
              <span v-if="t.edited" class="adm-badge warn">已修改</span>
              <span v-if="!t.inBase" class="adm-badge">新建</span>
            </td>
            <td class="col-actions">
              <button type="button" class="btn btn-ghost btn-sm" @click="startEdit(t)">编辑</button>
              <button v-if="t.edited && t.inBase" type="button" class="btn btn-ghost btn-sm" @click="restore(t)">恢复内置</button>
              <button type="button" class="btn btn-danger btn-sm" @click="remove(t)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
      <div class="adm-pager">
        <span>第 {{ page }} 页 · 共 {{ total }} 个</span>
        <button v-if="page > 1" type="button" class="btn btn-ghost btn-sm" @click="page--; load()">上一页</button>
        <button v-if="page * 50 < total" type="button" class="btn btn-ghost btn-sm" @click="page++; load()">下一页</button>
      </div>
    </div>

    <Modal :open="!!editing" :title="editing && editing.isNew ? '新建知识点' : '编辑知识点'" wide @close="editing = null">
      <div class="adm-form">
        <div class="adm-two-col">
          <label class="adm-field"><span>所属学科</span>
            <select v-model="form.subject" class="input adm-select">
              <option v-for="s in subjects" :key="s.id" :value="s.id">{{ s.name }}</option>
            </select>
          </label>
          <label class="adm-field"><span>知识点 ID</span>
            <input v-model="form.id" class="input" type="text" maxlength="40" :disabled="editing && !editing.isNew" placeholder="留空自动生成" />
          </label>
        </div>
        <div class="adm-two-col">
          <label class="adm-field"><span>名称</span><input v-model="form.name" class="input" type="text" maxlength="40" /></label>
          <label class="adm-field"><span>名称前的符号（选填，如三角函数前的符号）</span><input v-model="form.icon" class="input" type="text" maxlength="8" /></label>
        </div>
        <label class="adm-field"><span>简介</span><textarea v-model="form.brief" class="input" rows="2" maxlength="200"></textarea></label>

        <div class="adm-field">
          <span>适用年级</span>
          <div class="chip-row">
            <button v-for="g in grades" :key="g.id" type="button" class="chip" :class="{ active: form.grades.includes(g.id) }" @click="form.grades.includes(g.id) ? form.grades.splice(form.grades.indexOf(g.id), 1) : form.grades.push(g.id)">{{ g.name }}</button>
          </div>
        </div>
        <div class="adm-check-row">
          <label class="adm-check"><input v-model="form.featured" type="checkbox" /> 专题精讲</label>
          <label class="adm-check"><input v-model="form.hot" type="checkbox" /> 热门</label>
          <label class="adm-check"><input v-model="form.hidden" type="checkbox" /> 隐藏（前台不可见）</label>
        </div>

        <div class="adm-field">
          <span>本节要点 <small class="muted-text">可填写视频时间点（秒），前台点击可跳转到对应片段</small></span>
          <div v-for="(p, i) in form.points" :key="i" class="adm-point-row">
            <b class="adm-point-no">{{ i + 1 }}</b>
            <input v-model="p.text" class="input input-sm" type="text" maxlength="300" placeholder="要点内容" />
            <input v-model.number="p.t" class="input input-sm adm-input-xs" type="number" min="0" placeholder="秒" aria-label="时间点（秒）" />
            <button type="button" class="icon-btn" aria-label="删除要点" :disabled="form.points.length <= 1" @click="form.points.splice(i, 1)"><AppIcon name="close" :size="15" /></button>
          </div>
          <button type="button" class="btn btn-ghost btn-sm" @click="addPoint"><AppIcon name="plus" :size="14" /> 添加要点</button>
        </div>

        <div class="adm-field">
          <span>视频来源</span>
          <div class="chip-row">
            <button type="button" class="chip" :class="{ active: form.useBili }" @click="form.useBili = true">哔哩哔哩视频（填 BV 号）</button>
            <button type="button" class="chip" :class="{ active: !form.useBili }" @click="form.useBili = false">本站视频地址</button>
          </div>
        </div>
        <div v-if="form.useBili" class="adm-action-row">
          <input v-model="form.bvid" class="input input-sm adm-input-m" type="text" maxlength="24" placeholder="BV 号，区分大小写，如 BV1xx411c7mD" @input="biliInfo = null" />
          <button type="button" class="btn btn-ghost btn-sm" :disabled="resolving || !form.bvid.trim()" @click="resolveBili">{{ resolving ? '解析中…' : '解析' }}</button>
        </div>
        <div v-if="form.useBili && biliInfo" class="adm-bili">
          <img v-if="biliInfo.pic" :src="biliInfo.pic" alt="" />
          <div><b>{{ biliInfo.title }}</b><span>UP主：{{ biliInfo.author }} · 时长 {{ fmtDur(biliInfo.duration) }}</span></div>
        </div>
        <div v-if="!form.useBili" class="adm-two-col">
          <input v-model="form.video" class="input input-sm" type="text" placeholder="/media/xxx.mp4 或完整 http 地址" />
          <input v-model.number="form.duration" class="input input-sm" type="number" min="0" placeholder="时长（秒）" />
        </div>
        <div v-if="editing && editing.isNew" class="adm-field">
          <span>加入学科的位置</span>
          <select v-model="form.list" class="input input-sm adm-select">
            <option value="topics">主词条（首页第一行）</option>
            <option value="extra">拓展词条（首页专题区）</option>
          </select>
        </div>
      </div>
      <template #foot>
        <button type="button" class="btn btn-ghost" @click="editing = null">取消</button>
        <button type="button" class="btn btn-primary" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
      </template>
    </Modal>
  </div>
</template>
