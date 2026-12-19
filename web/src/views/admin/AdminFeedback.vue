<script setup>
import { onMounted, reactive, ref } from 'vue'
import { api } from '../../api'
import { toast } from '../../store'
import Modal from './parts/Modal.vue'
import AppIcon from '../../components/AppIcon.vue'
import { fmtDateTime } from '../../utils'

// 反馈与举报：处理用户反馈（回复会以站内信送达）/ 处理评论举报（隐藏、恢复、驳回）。
const tab = ref('feedback')
const items = ref([])
const counts = ref({})
const status = ref('all')
const reports = ref([])
const reportStatus = ref('pending')
const loading = ref(false)
const error = ref('')
const working = ref(false)
const editing = ref(null)
const form = reactive({ status: 'done', reply: '', note: '' })

const fbStatuses = [
  { value: 'all', label: '全部' },
  { value: 'pending', label: '待处理' },
  { value: 'done', label: '已处理' },
  { value: 'ignored', label: '已忽略' },
]
const fbMeta = { pending: { label: '待处理', cls: 'warn' }, done: { label: '已处理', cls: 'ok' }, ignored: { label: '已忽略', cls: '' } }
const rpStatuses = [
  { value: 'pending', label: '待处理' },
  { value: 'resolved', label: '已处理' },
  { value: 'dismissed', label: '已驳回' },
]
const rpMeta = { pending: { label: '待处理', cls: 'warn' }, resolved: { label: '已处理', cls: 'ok' }, dismissed: { label: '已驳回', cls: '' } }

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [f, r] = await Promise.all([api('/admin/feedback?status=' + status.value), api('/admin/reports?status=' + reportStatus.value)])
    items.value = f.items || []
    counts.value = f.counts || {}
    reports.value = r.items || []
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

async function run(fn, ok) {
  if (working.value) return
  working.value = true
  try {
    await fn()
    toast(ok, 'ok')
    editing.value = null
    await load()
  } catch (e) {
    toast(e.message || '操作失败', 'error')
  } finally {
    working.value = false
  }
}

function startEdit(f) {
  Object.assign(form, { status: f.status === 'pending' ? 'done' : f.status, reply: f.reply || '', note: f.note || '' })
  editing.value = f
}

const saveFeedback = () => {
  const cur = editing.value
  const willReply = !!form.reply.trim() && !!cur.userId
  return run(() => api('/admin/feedback/' + cur.id, { method: 'PUT', body: { status: form.status, reply: form.reply.trim(), note: form.note.trim() } }), willReply ? '反馈已保存，回复已通过站内信送达' : '反馈已保存')
}

const quickStatus = (f, s) => run(() => api('/admin/feedback/' + f.id, { method: 'PUT', body: { status: s, reply: f.reply || '', note: f.note || '' } }), s === 'ignored' ? '已忽略' : '已标记为处理完成')
const removeFeedback = (f) => run(() => api('/admin/feedback/' + f.id, { method: 'DELETE' }), '反馈已删除')

function reportAction(rep, action) {
  const text = { hide: '评论已隐藏', unhide: '评论已恢复显示', dismiss: '举报已驳回', reopen: '举报已重新打开' }[action]
  return run(() => api('/admin/reports/' + rep.id, { method: 'PUT', body: { action } }), text)
}

onMounted(load)
</script>

<template>
  <div>
    <div class="adm-tabs" role="tablist">
      <button type="button" :class="{ active: tab === 'feedback' }" @click="tab = 'feedback'"><AppIcon name="send" :size="15" /> 意见反馈 <span class="tab-count">{{ (counts.pending || 0) }}</span></button>
      <button type="button" :class="{ active: tab === 'reports' }" @click="tab = 'reports'"><AppIcon name="flag" :size="15" /> 评论举报</button>
    </div>

    <div v-if="loading && !items.length && !reports.length" class="adm-empty"><span class="spinner"></span></div>
    <div v-else-if="error" class="adm-empty"><AppIcon name="wifi" :size="26" /><p>{{ error }}</p><button class="btn btn-primary btn-sm" type="button" @click="load">重试</button></div>

    <!-- 反馈 -->
    <section v-else-if="tab === 'feedback'" class="adm-card">
      <div class="adm-card-head">
        <h2>意见反馈</h2>
        <div class="segmented">
          <button v-for="s in fbStatuses" :key="s.value" type="button" :class="{ active: status === s.value }" @click="status = s.value; load()">{{ s.label }}<template v-if="s.value !== 'all' && counts[s.value]"> {{ counts[s.value] }}</template></button>
        </div>
      </div>
      <div v-if="!items.length" class="adm-empty"><AppIcon name="send" :size="26" /><p>没有反馈</p></div>
      <article v-for="f in items" :key="f.id" class="adm-feed">
        <span class="c-avatar">{{ (f.nickname || '游').slice(0, 1) }}</span>
        <div class="adm-feed-main">
          <div class="adm-feed-head">
            <b>{{ f.nickname || '游客' }}</b>
            <span class="adm-badge" :class="(fbMeta[f.status] || {}).cls">{{ (fbMeta[f.status] || {}).label || f.status }}</span>
            <span class="muted-text">{{ fmtDateTime(f.createdAt) }}</span>
            <span v-if="f.contact" class="muted-text">联系方式：{{ f.contact }}</span>
            <span v-if="f.page" class="muted-text">来自 {{ f.page }}</span>
          </div>
          <div class="adm-feed-text">{{ f.content }}</div>
          <div v-if="f.reply" class="adm-reply"><b>回复：</b>{{ f.reply }}</div>
          <div v-if="f.note" class="adm-reply internal"><b>内部备注：</b>{{ f.note }}</div>
          <div class="adm-feed-actions">
            <button type="button" class="btn btn-ghost btn-sm" @click="startEdit(f)"><AppIcon name="edit" :size="13" /> {{ f.status === 'pending' ? '处理' : '编辑处理' }}</button>
            <button v-if="f.status === 'pending'" type="button" class="btn btn-ghost btn-sm" @click="quickStatus(f, 'done')"><AppIcon name="check" :size="13" /> 直接标记已处理</button>
            <button v-if="f.status !== 'ignored'" type="button" class="btn btn-ghost btn-sm" @click="quickStatus(f, 'ignored')">忽略</button>
            <button type="button" class="btn btn-danger btn-sm" @click="removeFeedback(f)">删除</button>
          </div>
        </div>
      </article>
    </section>

    <!-- 举报 -->
    <section v-else class="adm-card">
      <div class="adm-card-head">
        <h2>评论举报</h2>
        <div class="segmented">
          <button v-for="s in rpStatuses" :key="s.value" type="button" :class="{ active: reportStatus === s.value }" @click="reportStatus = s.value; load()">{{ s.label }}</button>
        </div>
      </div>
      <div v-if="!reports.length" class="adm-empty"><AppIcon name="flag" :size="26" /><p>没有{{ rpStatuses.find((s) => s.value === reportStatus).label }}的举报</p></div>
      <article v-for="rep in reports" :key="rep.id" class="adm-feed">
        <span class="c-avatar" :style="{ background: 'rgba(255,95,126,0.18)', color: '#ff8aa5' }"><AppIcon name="flag" :size="16" /></span>
        <div class="adm-feed-main">
          <div class="adm-feed-head">
            <b>{{ rep.nickname || '已注销用户' }}</b>
            <span class="adm-badge bad">举报：{{ rep.reason }}</span>
            <span class="adm-badge" :class="rpMeta[rep.status] ? rpMeta[rep.status].cls : ''">{{ (rpMeta[rep.status] || {}).label || rep.status }}</span>
            <span class="muted-text">{{ fmtDateTime(rep.createdAt) }}</span>
          </div>
          <div v-if="rep.detail" class="adm-feed-text">补充说明：{{ rep.detail }}</div>
          <div v-if="rep.comment" class="adm-reply">
            <b>被举报评论</b>
            <router-link :to="{ path: '/topic/' + rep.comment.topicId, query: { tab: 'comments' } }" class="adm-feed-topic">{{ rep.comment.topicName || '知识点已删除' }}</router-link>
            <span>{{ rep.comment.nickname }} · {{ fmtDateTime(rep.comment.createdAt) }}<template v-if="rep.comment.status === 'hidden'"> · 当前已隐藏</template></span>
            <div class="adm-feed-text">{{ rep.comment.content || '（内容已删除）' }}</div>
          </div>
          <div v-else class="muted-text">被举报的评论已被删除</div>
          <div v-if="rep.status === 'pending'" class="adm-feed-actions">
            <button v-if="rep.comment" type="button" class="btn btn-primary btn-sm" @click="reportAction(rep, 'hide')"><AppIcon name="eyeOff" :size="13" /> 隐藏评论并结案</button>
            <button type="button" class="btn btn-ghost btn-sm" @click="reportAction(rep, 'dismiss')"><AppIcon name="close" :size="13" /> 驳回举报</button>
          </div>
          <div v-else class="adm-feed-actions">
            <button v-if="rep.status === 'resolved' && rep.comment" type="button" class="btn btn-ghost btn-sm" @click="reportAction(rep, 'unhide')"><AppIcon name="retry" :size="13" /> 恢复评论显示</button>
            <button type="button" class="btn btn-ghost btn-sm" @click="reportAction(rep, 'reopen')"><AppIcon name="retry" :size="13" /> 重新打开</button>
          </div>
        </div>
      </article>
    </section>

    <Modal :open="!!editing" title="处理反馈" @close="editing = null">
      <div v-if="editing" class="adm-form">
        <blockquote class="adm-quote">{{ editing.content }}</blockquote>
        <div class="adm-field">
          <span>处理结果</span>
          <div class="chip-row">
            <button v-for="s in ['done', 'pending', 'ignored']" :key="s" type="button" class="chip" :class="{ active: form.status === s }" @click="form.status = s">{{ (fbMeta[s] || {}).label }}</button>
          </div>
        </div>
        <label class="adm-field">
          <span>回复用户{{ editing.userId ? '（会以站内信发送给 TA）' : '（该反馈来自游客，无法送达）' }}</span>
          <textarea v-model="form.reply" class="input" rows="3" maxlength="1000"></textarea>
        </label>
        <label class="adm-field"><span>内部备注（仅管理员可见）</span><input v-model="form.note" class="input" type="text" maxlength="300" /></label>
      </div>
      <template #foot>
        <button type="button" class="btn btn-ghost" @click="editing = null">取消</button>
        <button type="button" class="btn btn-primary" :disabled="working" @click="saveFeedback">保存</button>
      </template>
    </Modal>
  </div>
</template>
